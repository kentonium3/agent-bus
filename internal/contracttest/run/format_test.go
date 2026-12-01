package run

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/contracttest/load"
	"github.com/kentonium3/agent-bus/internal/contracttest/match"
	"github.com/kentonium3/agent-bus/internal/contracttest/model"
)

func formatPackage(t *testing.T, format json.Number) *model.Package {
	t.Helper()
	pkg, findings := load.Load(filepath.Join("..", "..", "..", "docs", "design", "slice-5-contracts"))
	if len(findings) != 0 {
		t.Fatal(findings)
	}
	doc := pkg.Schemas[storeSchema("storage", "meta")].Doc.(map[string]any)
	doc["properties"].(map[string]any)["format_version"].(map[string]any)["const"] = format
	return pkg
}

func TestCurrentFormatProbeSetupErrors(t *testing.T) {
	for _, tc := range []struct {
		name, binary, reason string
		format               json.Number
	}{
		{"missing binary", filepath.Join(t.TempDir(), "missing"), "cannot start CLI", "3"},
		{"different format", fakeCLI, "differs from contract anchor 2", "2"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			pkg := formatPackage(t, tc.format)
			pkg.Suites = []*model.Suite{{Vectors: []model.Vector{
				registryVector(t, "pending", rehearsalStep),
				registryVector(t, "must-not-run", `{"harness":{"action":"count_steps"}}`),
			}}}
			steps := 0
			reg := defaultRegistry()
			reg.add(registration{name: "count_steps", handler: func(context.Context, *executor, model.Step, []byte, string) error {
				steps++
				return nil
			}})
			report := runWithRegistry(t.Context(), pkg, Options{CLI: tc.binary}, reg)
			if !strings.Contains(report.SetupError, tc.reason) || len(report.Results) != 0 ||
				report.Total != 0 || report.Passed != 0 || report.Pending != 0 || report.Failed != 0 || steps != 0 {
				t.Fatalf("expected a setup error with zero vector results and steps, got %+v and %d steps", report, steps)
			}
		})
	}
}

func TestCurrentFormatProbeNative(t *testing.T) {
	root, err := load.FindModuleRoot(".")
	if err != nil {
		t.Fatal(err)
	}
	pkg, findings := load.Load(filepath.Join(root, "docs", "design", "slice-1-contracts"))
	if len(findings) != 0 {
		t.Fatal(findings)
	}
	binary := filepath.Join(t.TempDir(), "agent-bus")
	if runtime.GOOS == "windows" {
		binary += ".exe"
	}
	build := exec.CommandContext(t.Context(), "go", "build", "-o", binary, "./cmd/agent-bus")
	build.Dir = root
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build native CLI: %v\n%s", err, output)
	}
	start := time.Now()
	format, err := setupRun(t.Context(), pkg, &Options{CLI: binary}, Managed)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("native probe confirmed format %s in %s", format, time.Since(start))
}

func TestCurrentFormatProbeCleanupError(t *testing.T) {
	for _, tc := range []struct {
		name, binary, want string
	}{
		{"failed probe", filepath.Join(t.TempDir(), "missing"), "cannot start CLI\ncannot remove probe workspace"},
		{"successful probe", fakeCLI, "cannot remove probe workspace"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := probeCurrentFormat(t.Context(), tc.binary, func(path string) error {
				// Let the test clean up normally while simulating a path-bearing failure.
				if err := os.RemoveAll(path); err != nil {
					t.Fatal(err)
				}
				return &os.PathError{Op: "remove", Path: filepath.Join(path, "example-credential"), Err: os.ErrPermission}
			})
			if err == nil || err.Error() != tc.want {
				t.Fatalf("probe error = %v, want %q", err, tc.want)
			}
		})
	}
}

func TestCurrentFormatProbeOnceForTwoVectors(t *testing.T) {
	requireLoopback(t)
	dir := t.TempDir()
	binary := filepath.Join(dir, "agent-bus")
	if runtime.GOOS == "windows" {
		binary += ".exe"
	}
	const counter = "format-probe-count"
	build := exec.CommandContext(t.Context(), "go", "build", "-o", binary,
		"-ldflags=-X main.probeCountFile="+counter, "./testdata/fakecli")
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build counting CLI: %v\n%s", err, output)
	}
	pkg := selfTestPackage(t)
	const step = `{"cli":{"actor":"operator","argv":["agent-bus","echo-arg","format"]},
		"subst":{"/cli/argv/2":"template:{current_format}"},"expect":{"exit":0,"body":{"value":"3"}}}`
	pkg.Suites = []*model.Suite{{Vectors: []model.Vector{
		registryVector(t, "one", step), registryVector(t, "two", step),
	}}}
	report := Run(t.Context(), pkg, Options{CLI: binary})
	assertResults(t, report, map[string]string{"one": "passed", "two": "passed"})
	if data, err := os.ReadFile(filepath.Join(dir, counter)); err != nil || string(data) != "probe\n" {
		t.Fatalf("expected one native configure invocation, got %q, %v", data, err)
	}
}

func TestCurrentFormatReserved(t *testing.T) {
	for _, tc := range []struct {
		name, steps, at string
	}{
		{"same step", `[
			{"http":{"method":"GET","path":"/number"},"expect":{"status":200,"body":{"capture":3,"value":3},
				"bind":{"/capture":"current_format"},"vars":{"/value":"current_format"}}}
		]`, "/steps/0"},
		{"store capture", `[
			{"store":{"bucket":"storage","family":"meta","count":1,
				"records":[{"body":{},"bind":{"/format_version":"current_format"}}]}}
		]`, "/steps/0"},
		{"later overwrite", `[
			{"http":{"method":"GET","path":"/number"},"expect":{"status":200,"body":{"value":0},
				"vars":{"/value":"current_format"}}},
			{"harness":{"action":"set_time","args":{"into":"current_format"}}}
		]`, "/steps/1"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			x := &executor{httpClient: &http.Client{Transport: transportFunc(func(*http.Request) (*http.Response, error) {
				return jsonResponse(`{"value":2}`), nil
			})}}
			x.vars.seed(nil)
			x.vars.currentFormat = "2"
			err := x.runSteps(t.Context(), testSteps(t, tc.steps), nil, "/vectors/0")
			if want := "/vectors/0" + tc.at + ": " + errReservedFormat.Error(); err == nil || err.Error() != want {
				t.Fatalf("reserved write: got %v, want %s", err, want)
			}
			if value, err := x.vars.Lookup(match.CurrentFormat); err != nil || value.V != json.Number("2") {
				t.Fatalf("anchor changed after rejected write: %+v, %v", value, err)
			}
		})
	}
}

func TestCurrentFormatStoppedStore(t *testing.T) {
	const body = `{"schema_version":1,"id":"meta","revision":1,"generation":1,
		"created_at":"2000-01-01T00:00:00.000Z","updated_at":"2000-01-01T00:00:00.000Z",
		"last_change":{"by":"command","name":"controller.configure","actor":null},
		"format_version":%s,"identity_epoch":1,"hat":"example-hat","bus_origin":"https://bus.example.test:8443"}`
	step := fmt.Sprintf(`[{"store":{"bucket":"storage","family":"meta","count":1,"records":[{
		"schema":"urn:agent-bus:contract:store.storage.meta:1","body":%s,
		"vars":{"/format_version":"current_format"}
	}]}}]`, fmt.Sprintf(body, "3"))
	for _, format := range []json.Number{"2", "3"} {
		t.Run(format.String(), func(t *testing.T) {
			pkg := formatPackage(t, format)
			x := workspaceExecutor(t, t.TempDir())
			root := filepath.Join(x.tmp, "root")
			if err := os.Mkdir(root, 0700); err != nil {
				t.Fatal(err)
			}
			x.vars.seed(map[string]match.Value{"root": {V: root}})
			var err error
			x.vars.currentFormat, err = setupRun(t.Context(), pkg, &Options{}, External)
			if err != nil {
				t.Fatal(err)
			}
			x.schemas = newSchemaCheck(pkg)
			seedTestStore(t, root, "storage", "meta", storedRecord{key: []any{"meta"}, raw: fmt.Appendf(nil, body, format)})
			if err := x.runSteps(t.Context(), testSteps(t, step), nil, "/vectors/0"); err != nil {
				t.Fatal(err)
			}
			other := "3"
			if format == "3" {
				other = "2"
			}
			seedTestStore(t, root, "storage", "meta", storedRecord{key: []any{"meta"}, raw: fmt.Appendf(nil, body, other)})
			if err := x.runSteps(t.Context(), testSteps(t, step), nil, "/vectors/0"); err == nil ||
				!strings.Contains(err.Error(), "failed at instance pointer \"/format_version\"") {
				t.Fatalf("expected actual-instance validation to fail, got %v", err)
			}
		})
	}
}

func TestCurrentFormatRecipes(t *testing.T) {
	for _, tc := range []struct {
		name, step, checks, mismatch string
	}{
		{"request body", `{"http":{"method":"POST","path":"/check","body":{"format_version":0}},
			"subst":{"/http/body/format_version":"current_format"},
			"expect":{"status":200,"body":{"ok":true}}}`, `{"format_version":3}`, "HTTP status differs"},
		{"argument", `{"cli":{"actor":"operator","argv":["agent-bus","echo-arg","format"]},
			"subst":{"/cli/argv/2":"template:{current_format}"},"expect":{"exit":0,"body":{"value":"3"}}}`,
			"", "string differs"},
		{"expected number", `{"http":{"method":"GET","path":"/number"},"expect":{"status":200,"body":{"data":{"format_version":0}},
			"vars":{"/data/format_version":"current_format"}}}`, "", "number differs"},
		{"expected filename", `{"http":{"method":"GET","path":"/filename"},"expect":{"status":200,"body":{"data":{"file":"placeholder"}},
			"templates":{"/data/file":"store-f{current_format}-g1-example.db"}}}`, "", "string differs"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			pkg := formatPackage(t, "3")
			format, err := setupRun(t.Context(), pkg, &Options{Server: "https://bus.example.test:8443"}, External)
			if err != nil {
				t.Fatal(err)
			}
			for _, wrong := range []bool{false, true} {
				x := workspaceExecutor(t, t.TempDir())
				x.cli = fakeCLI
				x.vars.seed(nil)
				x.vars.currentFormat = format
				x.httpClient = &http.Client{Transport: transportFunc(func(req *http.Request) (*http.Response, error) {
					actual := format
					if wrong {
						actual = "2"
					}
					switch req.URL.Path {
					case "/check":
						body, err := io.ReadAll(req.Body)
						if err != nil || string(body) != tc.checks {
							t.Errorf("expected numeric request substitution, got %s, %v", body, err)
						}
						response := jsonResponse(`{"ok":true}`)
						if string(body) != fmt.Sprintf(`{"format_version":%s}`, actual) {
							response.StatusCode = http.StatusConflict
						}
						return response, nil
					case "/number":
						return jsonResponse(fmt.Sprintf(`{"data":{"format_version":%s}}`, actual)), nil
					default:
						return jsonResponse(fmt.Sprintf(`{"data":{"file":"store-f%s-g1-example.db"}}`, actual)), nil
					}
				})}
				step := tc.step
				if tc.name == "argument" && wrong {
					step = strings.Replace(step, `"value":"3"`, `"value":"2"`, 1)
				}
				vector := registryVector(t, tc.name, step)
				err := x.runSteps(t.Context(), vector.Steps, nil, "/vectors/0")
				if wrong {
					if err == nil || !strings.Contains(err.Error(), "/vectors/0/steps/0: "+tc.mismatch) {
						t.Fatalf("expected product mismatch %q, got %v", tc.mismatch, err)
					}
				} else if err != nil {
					t.Fatal(err)
				}
			}
		})
	}
}
