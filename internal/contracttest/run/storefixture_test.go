package run

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"testing"

	"github.com/kentonium3/agent-bus/internal/contracttest/match"
	"github.com/kentonium3/agent-bus/internal/contracttest/model"
)

const (
	tinyStoreSHA256  = "84ab0e6e659b2f30816d09d3124fa2f4791323d367402f4a4b49cf35aaf7a07c"
	wrongStoreSHA256 = "04ab0e6e659b2f30816d09d3124fa2f4791323d367402f4a4b49cf35aaf7a07c"
)

func TestLoadStoreFixture(t *testing.T) {
	pkgRoot, err := filepath.Abs(filepath.Join("testdata", "storefixture"))
	if err != nil {
		t.Fatal(err)
	}
	fixture, err := os.ReadFile(filepath.Join(pkgRoot, "vectors", "fixtures", "tiny.db"))
	if err != nil {
		t.Fatal(err)
	}

	for _, tc := range []struct {
		name, digest, previous, failure string
	}{
		{name: "match", digest: tinyStoreSHA256},
		{name: "match replaces an existing store.db", digest: tinyStoreSHA256, previous: "old store"},
		{name: "mismatch", digest: wrongStoreSHA256, failure: `store fixture "tiny.db" SHA-256 mismatch: got 84ab0e6e659b, want 04ab0e6e659b`},
		{name: "mismatch preserves an existing store.db", digest: wrongStoreSHA256, previous: "old store", failure: "SHA-256 mismatch"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			x, root := storeFixtureExecutor(t, pkgRoot)
			if tc.previous != "" {
				if err := os.WriteFile(filepath.Join(root, "store.db"), []byte(tc.previous), 0644); err != nil {
					t.Fatal(err)
				}
			}
			err := dispatchStoreFixture(t, x, storeFixtureStep("tiny.db", tc.digest))
			if tc.failure != "" {
				expectStoreFixtureFailure(t, err, tc.failure)
				if tc.previous == "" {
					assertStoreFixtureRoot(t, root, nil)
					return
				}
				assertStoreFixtureRoot(t, root, []byte(tc.previous))
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			assertStoreFixtureRoot(t, root, fixture)
			info, err := os.Lstat(filepath.Join(root, "store.db"))
			if err != nil {
				t.Fatal(err)
			}
			if !info.Mode().IsRegular() || (runtime.GOOS != "windows" && info.Mode().Perm() != 0600) {
				t.Fatalf("store.db mode = %v, want a regular owner-only file", info.Mode())
			}
		})
	}

	t.Run("path escapes", func(t *testing.T) {
		outside := filepath.Join(t.TempDir(), "tiny.db")
		if err := os.WriteFile(outside, fixture, 0600); err != nil {
			t.Fatal(err)
		}
		for _, tc := range []struct{ name, path, failure string }{
			{"parent", "../tiny.db", "invalid store fixture path"},
			{"ancestor", "../../outside", "invalid store fixture path"},
			{"absolute", outside, "invalid store fixture path"},
			{"backslash", `sub\tiny.db`, "invalid store fixture path"},
			{"empty", "", "invalid store fixture arguments"},
		} {
			t.Run(tc.name, func(t *testing.T) {
				x, root := storeFixtureExecutor(t, pkgRoot)
				err := dispatchStoreFixture(t, x, storeFixtureStep(tc.path, tinyStoreSHA256))
				expectStoreFixtureFailure(t, err, tc.failure)
				assertStoreFixtureRoot(t, root, nil)
			})
		}
		t.Run("symlink", func(t *testing.T) {
			tempPkg := t.TempDir()
			dir := filepath.Join(tempPkg, "vectors", "fixtures")
			if err := os.MkdirAll(dir, 0700); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(dir, "tiny.db"), fixture, 0600); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink(outside, filepath.Join(dir, "escape.db")); err != nil {
				if runtime.GOOS == "windows" {
					t.Skip("symlinks are unavailable")
				}
				t.Fatal(err)
			}
			x, root := storeFixtureExecutor(t, tempPkg)
			err := dispatchStoreFixture(t, x, storeFixtureStep("escape.db", tinyStoreSHA256))
			expectStoreFixtureFailure(t, err, "cannot inspect store fixture")
			assertStoreFixtureRoot(t, root, nil)
		})
	})

	t.Run("server running then stopped", func(t *testing.T) {
		x, root := storeFixtureExecutor(t, pkgRoot)
		x.server = &serverProcess{done: make(chan struct{})}
		step := storeFixtureStep("tiny.db", tinyStoreSHA256)
		expectStoreFixtureFailure(t, dispatchStoreFixture(t, x, step), "server is running")
		assertStoreFixtureRoot(t, root, nil)
		close(x.server.done)
		if err := dispatchStoreFixture(t, x, step); err != nil {
			t.Fatal(err)
		}
		assertStoreFixtureRoot(t, root, fixture)
	})

	t.Run("root outside the workspace", func(t *testing.T) {
		x, root := storeFixtureExecutor(t, pkgRoot)
		outside := t.TempDir()
		x.vars.seed(map[string]match.Value{"root": {V: outside}})
		err := dispatchStoreFixture(t, x, storeFixtureStep("tiny.db", tinyStoreSHA256))
		expectStoreFixtureFailure(t, err, "store root is outside the vector workspace")
		assertStoreFixtureRoot(t, root, nil)
		assertStoreFixtureRoot(t, outside, nil)
	})

	t.Run("non-regular and oversized fixtures", func(t *testing.T) {
		pkgRoot := t.TempDir()
		dir := filepath.Join(pkgRoot, "vectors", "fixtures")
		if err := os.MkdirAll(dir, 0700); err != nil {
			t.Fatal(err)
		}
		path := filepath.Join(dir, "large.db")
		if err := os.WriteFile(path, nil, 0600); err != nil {
			t.Fatal(err)
		}
		if err := os.Truncate(path, maxStoreFixtureBytes+1); err != nil {
			t.Fatal(err)
		}
		x, root := storeFixtureExecutor(t, pkgRoot)
		step := storeFixtureStep(".", tinyStoreSHA256)
		expectStoreFixtureFailure(t, dispatchStoreFixture(t, x, step), "store fixture is not a regular file")
		step = storeFixtureStep("large.db", tinyStoreSHA256)
		expectStoreFixtureFailure(t, dispatchStoreFixture(t, x, step), "store fixture exceeds 64 MiB")
		assertStoreFixtureRoot(t, root, nil)
	})

	for _, tc := range []struct{ name, args string }{
		{"unknown member", fmt.Sprintf(`{"fixture":"tiny.db","sha256":%q,"extra":true}`, tinyStoreSHA256)},
		{"wrong member case", fmt.Sprintf(`{"Fixture":"tiny.db","sha256":%q}`, tinyStoreSHA256)},
		{"missing digest", `{"fixture":"tiny.db"}`},
		{"uppercase digest", fmt.Sprintf(`{"fixture":"tiny.db","sha256":%q}`, strings.ToUpper(tinyStoreSHA256))},
		{"short digest", `{"fixture":"tiny.db","sha256":"84ab"}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			x, root := storeFixtureExecutor(t, pkgRoot)
			raw := `{"harness":{"action":"load_store_fixture","args":` + tc.args + `}}`
			expectStoreFixtureFailure(t, dispatchStoreFixture(t, x, raw), "invalid store fixture arguments")
			assertStoreFixtureRoot(t, root, nil)
		})
	}

	t.Run("mismatch fails the vector", func(t *testing.T) {
		listener, err := net.Listen("tcp", "127.0.0.1:0")
		if errors.Is(err, syscall.EPERM) || errors.Is(err, syscall.EACCES) {
			t.Skipf("loopback listener unavailable: %v", err)
		}
		if err != nil {
			t.Fatal(err)
		}
		listener.Close()
		vector := registryVector(t, "fixture-mismatch",
			`{"harness":{"action":"make_dir","args":{"path":"root"}}}`,
			storeFixtureStep("tiny.db", wrongStoreSHA256))
		pkg := &model.Package{Root: pkgRoot, Suites: []*model.Suite{{Vectors: []model.Vector{vector}}}}
		opts := Options{CLI: filepath.Join(t.TempDir(), "unused"), ListenHost: "127.0.0.1"}
		report := runWithRegistry(t.Context(), pkg, opts, builtinRegistry())
		if report.Failed != 1 || !strings.Contains(report.Results[0].Reason, "SHA-256 mismatch") {
			t.Fatalf("expected vector checksum failure, got %+v", report)
		}
		t.Logf("Expected failure: %s", report.Results[0].Reason)
	})
}

func TestLoadStoreFixtureManagedOnly(t *testing.T) {
	v := registryVector(t, "fixture-preflight", storeFixtureStep("tiny.db", tinyStoreSHA256))
	reg := defaultRegistry()
	if reason, pending := preflightWith(reg, nil, &v, External, runtime.GOOS); !pending || reason != "managed-only" {
		t.Fatalf("external preflight = %q, %t", reason, pending)
	}
	if reason, pending := preflightWith(reg, nil, &v, Managed, runtime.GOOS); pending || reason != "" {
		t.Fatalf("managed preflight = %q, %t", reason, pending)
	}
}

func storeFixtureExecutor(t *testing.T, pkgRoot string) (*executor, string) {
	t.Helper()
	dir := t.TempDir()
	x := workspaceExecutor(t, dir)
	x.pkgRoot = pkgRoot
	root := filepath.Join(dir, "root")
	if err := os.Mkdir(root, 0700); err != nil {
		t.Fatal(err)
	}
	x.vars.seed(map[string]match.Value{"root": {V: root}})
	return x, root
}

func storeFixtureStep(fixture, digest string) string {
	args, _ := json.Marshal(storeFixtureArgs{Fixture: fixture, SHA256: digest})
	return `{"harness":{"action":"load_store_fixture","args":` + string(args) + `}}`
}

func dispatchStoreFixture(t *testing.T, x *executor, raw string) error {
	t.Helper()
	var step model.Step
	if err := json.Unmarshal([]byte(raw), &step); err != nil {
		t.Fatal(err)
	}
	return x.runHarness(t.Context(), step, []byte(raw), "/steps/0")
}

func expectStoreFixtureFailure(t *testing.T, err error, want string) {
	t.Helper()
	if err == nil || !strings.Contains(err.Error(), want) {
		t.Fatalf("got %v, want error containing %q", err, want)
	}
	t.Logf("Expected failure: %s", err)
}

func assertStoreFixtureRoot(t *testing.T, root string, want []byte) {
	t.Helper()
	entries, err := os.ReadDir(root)
	if err != nil {
		t.Fatal(err)
	}
	if want == nil {
		if len(entries) != 0 {
			t.Fatalf("expected an untouched root, got %v", entries)
		}
		return
	}
	if len(entries) != 1 || entries[0].Name() != "store.db" {
		t.Fatalf("expected only store.db, got %v", entries)
	}
	got, err := os.ReadFile(filepath.Join(root, "store.db"))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Fatal("store.db contents differ")
	}
}
