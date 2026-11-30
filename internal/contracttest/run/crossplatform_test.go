package run

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/kentonium3/agent-bus/internal/contracttest/match"
	"github.com/kentonium3/agent-bus/internal/platform"
)

func TestGracefulServerStop(t *testing.T) {
	for _, tc := range []struct {
		name    string
		exits   bool
		sendErr error
		elapsed time.Duration
	}{
		{name: "graceful exit", exits: true, elapsed: time.Second},
		{name: "signal error", sendErr: errors.New("cannot signal")},
		{name: "grace timeout", elapsed: 10 * time.Second},
	} {
		t.Run(tc.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				done := make(chan struct{})
				sent, killed := false, false
				started := time.Now()
				err := gracefulStop(func() error {
					sent = true
					if tc.exits {
						time.AfterFunc(time.Second, func() { close(done) })
					}
					return tc.sendErr
				}, func() { killed = true }, done, 10*time.Second)
				if elapsed := time.Since(started); !sent || killed == tc.exits || elapsed != tc.elapsed {
					t.Fatalf("signal sent = %t, hard kill = %t, elapsed = %v", sent, killed, elapsed)
				}
				if tc.exits && err != nil {
					t.Fatalf("graceful stop failed: %v", err)
				}
				if !tc.exits && (err == nil || !strings.Contains(err.Error(), "server_stop: graceful stop failed; fell back to kill")) {
					t.Fatalf("fallback stop returned %v, want a visible server_stop failure", err)
				}
			})
		})
	}
}

func TestVectorWorkspacePhysicalPath(t *testing.T) {
	alias := filepath.Join(t.TempDir(), "alias")
	if err := os.Symlink(t.TempDir(), alias); err != nil {
		t.Skipf("symlink unavailable: %v", err)
	}
	for _, name := range []string{"TMPDIR", "TMP", "TEMP"} {
		t.Setenv(name, alias)
	}
	tmp, err := makeWorkspace()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(tmp) })
	physical, err := filepath.EvalSymlinks(tmp)
	if err != nil || tmp != physical {
		t.Fatal("vector workspace path is not physical")
	}
}

func TestVarsContractPath(t *testing.T) {
	const native = `C:\Users\x\bus`
	env := match.MapEnv{"root": {V: native}, "ordinary": {V: native}}
	x := executor{pathVars: map[string]bool{"root": true}}
	opt := x.matchOptions(func(value string) string { return platform.ContractPathFor(value, true) })
	for _, tc := range []struct {
		name, variable, body string
		passes               bool
	}{
		{"contract spelling", "root", `{"data":{"root":"/C:/Users/x/bus"}}`, true},
		{"native spelling", "root", `{"data":{"root":"C:\\Users\\x\\bus"}}`, true},
		{"different path", "root", `{"data":{"root":"/C:/Users/x/other"}}`, false},
		{"ordinary variable", "ordinary", `{"data":{"root":"/C:/Users/x/bus"}}`, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			exp := match.Expectation{
				Body: []byte(`{"data":{"root":""}}`),
				Vars: map[string]string{"/data/root": tc.variable},
			}
			_, err := match.MatchBody(exp, []byte(tc.body), env, opt)
			if (err == nil) != tc.passes {
				t.Fatalf("pass = %t, want %t: %v", err == nil, tc.passes, err)
			}
		})
	}
}
