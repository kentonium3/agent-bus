package buildgate

// The release program holds nothing of the catch-up of the contract harness
// (agent-bus#320), except the empty counterpart and its lines in run.go. One
// table of items drives the checks of the release build, the hostedintegration
// build and the contractclock build. The contractclock build is the control:
// each item must be found there, else the search for it proves nothing.

import (
	"bytes"
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"go/ast"
	"go/parser"
	"go/token"
	"io"
	"io/fs"
	"maps"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/contracttest/clockwire"
	"github.com/kentonium3/agent-bus/internal/platform"
)

// catchUpItem is one thing that only a contractclock build may have. An empty
// field is not checked.
type catchUpItem struct {
	name   string
	file   string // a source file that only the contractclock tag selects
	text   string // bytes in the program
	symbol string // part of a symbol name in the program, after the module path
}

var catchUpItems = []catchUpItem{
	{name: "route path", text: clockwire.CatchUpRoute},
	{name: "ready marker", text: clockwire.CatchUpReady},
	{name: "token file", text: clockwire.CatchUpKeyFile},
	{name: "token header", text: clockwire.CatchUpHeader},
	{name: "delayed flush hook", file: "internal/storage/defersync_contractclock.go",
		text: "internal/storage/defersync_contractclock.go", symbol: "internal/storage.(*Store).DeferSync"},
	{name: "hook refusal", text: "the store already runs with a delayed flush", symbol: "internal/storage.ErrSyncDeferred"},
	// The wrapper is inlined, so the program keeps its file name and no symbol.
	{name: "handler wrapper", file: "internal/api/catchup_contractclock.go", text: "internal/api/catchup_contractclock.go"},
	{name: "route handler", file: clock + "/catchup_contractclock.go", symbol: clock + ".(*catchUpRoute)"},
	{name: "process clock", file: clock + "/catchup_contractclock.go", symbol: clock + ".(*processClock)"},
	{name: "candidate wiring", file: clock + "/candidate.go", symbol: clock + ".Candidate"},
	{name: "clockwire package", text: clock, symbol: clock + "."},
}

// The names that may stay in a release program: the product's own restart
// catch-up of the sweeper, and the empty counterpart.
var catchUpSymbols = []string{
	"internal/manager.(*Sweeper).CatchUp",
	"internal/manager.(*Sweeper).CatchUp-fm",
	"internal/api.catchUpConfig.withCatchUp",
	"internal/api.(*catchUpConfig).withCatchUp",
}

var catchUpName = regexp.MustCompile(`(?i)catch_?up|defer_?sync|sync_?defer|process_?clock`)

func TestCatchUpIsolation(t *testing.T) {
	root := moduleRoot(t)
	dir := t.TempDir()
	// The compiler differs per target: what is a text on amd64 can become number
	// comparisons on arm64. So the files and the program are also checked for
	// the other targets of CI, by cross-build. Only the host's program is run.
	host := runtime.GOOS + "/" + runtime.GOARCH
	targets := []string{host}
	for _, target := range []string{"darwin/arm64", "windows/amd64"} {
		if target != host {
			targets = append(targets, target)
		}
	}
	for _, build := range []struct {
		name, tag string
		tagged    bool
	}{
		{"release", "", false},
		{"hostedintegration", "hostedintegration", false},
		{"contractclock", "contractclock", true},
	} {
		t.Run(build.name, func(t *testing.T) {
			for _, target := range targets {
				goos, goarch, _ := strings.Cut(target, "/")
				bin := filepath.Join(dir, strings.Join([]string{"agent-bus", build.name, goos, goarch}, "-"))
				if goos == "windows" {
					bin += ".exe"
				}
				// Only the listing and the build get the target; go tool nm runs
				// as a program of the host.
				var env []string
				if target != host {
					env = []string{"GOOS=" + goos, "GOARCH=" + goarch, "CGO_ENABLED=0"}
				}
				checks := func(t *testing.T) {
					t.Run("files", func(t *testing.T) {
						for _, v := range env {
							name, value, _ := strings.Cut(v, "=")
							t.Setenv(name, value)
						}
						checkCatchUpFiles(t, root, build.tag, build.tagged)
					})
					cmd := exec.Command("go", "build", "-mod=readonly", "-tags="+build.tag, "-o", bin, "./cmd/agent-bus")
					cmd.Dir, cmd.Env = root, append(os.Environ(), env...)
					if out, err := cmd.CombinedOutput(); err != nil {
						t.Fatalf("build for %s: %v\n%s", target, err, out)
					}
					t.Run("program", func(t *testing.T) { checkCatchUpProgram(t, root, bin, build.tagged) })
				}
				if target != host {
					t.Run(goos+"_"+goarch, checks)
					continue
				}
				checks(t)
				t.Run("behaviour", func(t *testing.T) { checkCatchUpBehaviour(t, bin, build.tagged) })
			}
		})
	}
}

// checkCatchUpFiles checks which sources the build selects. Only the tagged
// program may depend on clockwire.
func checkCatchUpFiles(t *testing.T, root, tag string, tagged bool) {
	selected := map[string]bool{}
	checkListed(t, runGo(t, root, "list", "-mod=readonly", "-deps", "-json", "-tags="+tag, "./cmd/agent-bus"), func(pkg listedPackage) error {
		if path, ok := strings.CutPrefix(pkg.ImportPath, module); ok {
			selected[path] = true
			for _, name := range slices.Concat(pkg.GoFiles, pkg.CgoFiles) {
				selected[path+"/"+name] = true
			}
		}
		return nil
	})
	// Controls: the listing has the files that every build selects.
	if !selected["internal/api/run.go"] || !selected["internal/storage/bolt.go"] {
		t.Fatal("the listing lacks run.go or bolt.go")
	}
	for _, item := range catchUpItems {
		if item.file != "" && selected[item.file] != tagged {
			t.Errorf("%s: %s selected = %t, want %t", item.name, item.file, selected[item.file], tagged)
		}
	}
	if selected[clock] != tagged {
		t.Errorf("clockwire is a dependency = %t, want %t", selected[clock], tagged)
	}
	if shipped := "internal/api/catchup_shipped.go"; selected[shipped] == tagged {
		t.Errorf("%s selected = %t, want %t", shipped, selected[shipped], !tagged)
	}
}

func checkCatchUpProgram(t *testing.T, root, bin string, tagged bool) {
	program, err := os.ReadFile(bin)
	if err != nil {
		t.Fatal(err)
	}
	var symbols []string
	for line := range strings.Lines(string(runGo(t, root, "tool", "nm", bin))) {
		// The module's symbols without its path, and those of package main.
		if i := strings.Index(line, module); i >= 0 {
			symbols = append(symbols, strings.TrimSpace(line[i+len(module):]))
		} else if i := strings.Index(line, " main."); i >= 0 {
			symbols = append(symbols, strings.TrimSpace(line[i:]))
		}
	}
	// Control: the program still has its symbols.
	if !slices.Contains(symbols, "internal/manager.(*Sweeper).CatchUp") {
		t.Fatal("the symbol table lacks the sweeper's catch-up")
	}
	for _, item := range catchUpItems {
		t.Run(item.name, func(t *testing.T) {
			if item.text != "" && bytes.Contains(program, []byte(item.text)) != tagged {
				t.Errorf("text %q in the program = %t, want %t", item.text, !tagged, tagged)
			}
			if item.symbol != "" && slices.ContainsFunc(symbols, func(s string) bool { return strings.Contains(s, item.symbol) }) != tagged {
				t.Errorf("symbol %q in the program = %t, want %t", item.symbol, !tagged, tagged)
			}
		})
	}
	if tagged {
		return
	}
	// The closed list: nothing else of the catch-up, also under a new name.
	t.Run("nothing else", func(t *testing.T) {
		for _, s := range symbols {
			if catchUpName.MatchString(s) && !slices.Contains(catchUpSymbols, s) {
				t.Errorf("symbol %s is not on the list %v", s, catchUpSymbols)
			}
		}
		for _, text := range []string{"/_contract/", "agent-bus-contract-", "X-Agent-Bus-Contract-"} {
			if bytes.Contains(program, []byte(text)) {
				t.Errorf("the program holds %q", text)
			}
		}
	})
}

// TestCatchUpShippedCounterpart pins what the release program has: the empty
// type and method, the embedded field and one call. No other source that a
// build without contractclock can select names them.
func TestCatchUpShippedCounterpart(t *testing.T) {
	const counterpart = `//go:build !contractclock

package api

import (
	"net/http"

	"github.com/kentonium3/agent-bus/internal/storage"
)

// catchUpConfig is empty: only a contractclock build can change the handler.
type catchUpConfig struct{}

func (catchUpConfig) withCatchUp(next http.Handler, _ *storage.Store) http.Handler { return next }
`
	root := moduleRoot(t)
	read := func(path string) string {
		data, err := os.ReadFile(filepath.Join(root, path))
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	if got := read("internal/api/catchup_shipped.go"); got != counterpart {
		t.Errorf("catchup_shipped.go is not the empty counterpart:\n%s", got)
	}
	run := read("internal/api/run.go")
	for _, line := range []string{
		"\n\tcatchUpConfig // empty without the build tag contractclock\n",
		"\n\tserver.Handler = cfg.withCatchUp(server.Handler, store)\n",
	} {
		if strings.Count(run, line) != 1 {
			t.Errorf("run.go lacks the line %q", strings.TrimSpace(line))
		}
	}
	got := map[string]int{}
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if name := d.Name(); path != root && (strings.HasPrefix(name, ".") || name == "vendor" || name == "node_modules") {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		if strings.HasPrefix(read(rel), "//go:build contractclock\n") {
			return nil
		}
		file, err := parser.ParseFile(token.NewFileSet(), path, nil, 0)
		if err != nil {
			return err
		}
		ast.Inspect(file, func(n ast.Node) bool {
			if ident, ok := n.(*ast.Ident); ok && (ident.Name == "catchUpConfig" || ident.Name == "withCatchUp") {
				got[filepath.ToSlash(rel)+": "+ident.Name]++
			}
			return true
		})
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]int{
		"internal/api/catchup_shipped.go: catchUpConfig": 2,
		"internal/api/catchup_shipped.go: withCatchUp":   1,
		"internal/api/run.go: catchUpConfig":             1,
		"internal/api/run.go: withCatchUp":               1,
	}
	if !maps.Equal(got, want) {
		t.Errorf("untagged uses = %v, want %v", got, want)
	}
}

const isolationToken = "example-isolation-token-0123456789"

// checkCatchUpBehaviour starts the program as a temporary controller with the
// clock variable, a clock directory and a valid token, the same for every
// build. The tagged one runs the plan and writes its marker. The others answer
// as for an unknown path and write nothing.
func checkCatchUpBehaviour(t *testing.T, bin string, tagged bool) {
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	busRoot, wire := filepath.Join(dir, "controller"), clockwire.Wire(filepath.Join(dir, "clock"))
	start := time.Now().UTC()
	for _, err := range []error{
		platform.CreateOwnerOnlyDir(string(wire)),
		wire.Mark(clockwire.Time, start),
		platform.WriteAtomic(filepath.Join(string(wire), clockwire.CatchUpKeyFile), []byte(isolationToken), 0600),
	} {
		if err != nil {
			t.Fatal(err)
		}
	}
	before := clockFiles(t, string(wire))
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	listen := listener.Addr().String()
	if err := listener.Close(); err != nil {
		t.Fatal(err)
	}
	// Nothing of the caller's own installation reaches the program.
	env := slices.DeleteFunc(os.Environ(), func(v string) bool { return strings.HasPrefix(v, "AGENT_BUS_") })
	for _, name := range []string{"HOME", "USERPROFILE", "XDG_CONFIG_HOME", "XDG_STATE_HOME", "APPDATA", "LOCALAPPDATA"} {
		env = append(env, name+"="+filepath.Join(dir, "home"))
	}
	env = append(env, clockwire.Env+"="+string(wire))
	const origin = "https://bus.example.test:8443"
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()
	command := func(args ...string) *exec.Cmd {
		cmd := exec.CommandContext(ctx, bin, args...)
		cmd.Env = env
		return cmd
	}
	if err := command("controller", "configure", "--root", busRoot, "--listen", listen,
		"--origin", origin, "--hat", "example-hat", "--json").Run(); err != nil {
		t.Fatalf("configure a temporary controller: %v", err)
	}
	server := command("controller", "run", "--root", busRoot)
	if err := server.Start(); err != nil {
		t.Fatal(err)
	}
	exited := make(chan struct{})
	go func() {
		_ = server.Wait()
		close(exited)
	}()
	stop := func() {
		_ = server.Process.Kill()
		<-exited
	}
	defer stop()

	trust, err := os.ReadFile(filepath.Join(busRoot, "trust-root.crt"))
	roots := x509.NewCertPool()
	if err != nil || !roots.AppendCertsFromPEM(trust) {
		t.Fatalf("no trust root: %v", err)
	}
	transport := &http.Transport{
		TLSClientConfig: &tls.Config{RootCAs: roots, MinVersion: tls.VersionTLS12},
		DialContext: func(ctx context.Context, network, _ string) (net.Conn, error) {
			return (&net.Dialer{}).DialContext(ctx, network, listen)
		},
	}
	defer transport.CloseIdleConnections()
	client := &http.Client{Transport: transport}
	send := func(method, path string, body []byte) (int, string, error) {
		req, err := http.NewRequestWithContext(ctx, method, origin+path, bytes.NewReader(body))
		if err != nil {
			return 0, "", err
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set(clockwire.CatchUpHeader, isolationToken)
		resp, err := client.Do(req)
		if err != nil {
			return 0, "", err
		}
		defer resp.Body.Close()
		raw, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
		return resp.StatusCode, string(raw), err
	}
	ticker := time.NewTicker(10 * time.Millisecond)
	defer ticker.Stop()
	for {
		if status, _, err := send(http.MethodGet, "/v1/health/ready", nil); err == nil && status == http.StatusOK {
			break
		}
		select {
		case <-exited:
			t.Fatal("the controller ended before it was ready")
		case <-ctx.Done():
			t.Fatal("the controller was not ready in time")
		case <-ticker.C:
		}
	}
	if tagged {
		if _, err := wire.Wait(ctx, clockwire.Controller, start); err != nil {
			t.Fatalf("no controller marker: %v", err)
		}
	}
	plan, err := json.Marshal(clockwire.CatchUpPlan{Bearers: []string{"example-bearer"},
		Beats: []clockwire.CatchUpBeat{{At: start.Add(time.Second).UnixNano(), Read: true}}})
	if err != nil {
		t.Fatal(err)
	}
	status, body, err := send(http.MethodPost, clockwire.CatchUpRoute, plan)
	if err != nil {
		t.Fatal(err)
	}
	unknownStatus, unknownBody, err := send(http.MethodPost, "/_contract/unknown", plan)
	if err != nil || unknownStatus != http.StatusNotFound {
		t.Fatalf("unknown path: status %d, %v", unknownStatus, err)
	}
	stop()
	if !tagged {
		if status != unknownStatus || body != unknownBody {
			t.Errorf("the route answers %d %s, an unknown path %d %s", status, body, unknownStatus, unknownBody)
		}
		if after := clockFiles(t, string(wire)); !maps.Equal(after, before) {
			t.Errorf("clock directory = %v, want it as before %v", slices.Sorted(maps.Keys(after)), slices.Sorted(maps.Keys(before)))
		}
		return
	}
	var answer clockwire.CatchUpAnswer
	if err := json.Unmarshal([]byte(body), &answer); err != nil || status != http.StatusOK || answer.Error != "" || len(answer.Results) != 1 {
		t.Errorf("a valid plan: status %d, %s", status, body)
	}
	if _, err := wire.Read(clockwire.CatchUpReady); err != nil {
		t.Errorf("no ready marker: %v", err)
	}
}

// clockFiles returns the content of each file of a clock directory.
func clockFiles(t *testing.T, dir string) map[string]string {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	files := map[string]string{}
	for _, entry := range entries {
		data, err := os.ReadFile(filepath.Join(dir, entry.Name()))
		if err != nil {
			t.Fatal(err)
		}
		files[entry.Name()] = string(data)
	}
	return files
}
