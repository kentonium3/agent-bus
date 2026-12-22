package cli

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
)

type observedStdin struct {
	io.Reader
	reading chan struct{}
}

func (r observedStdin) Read(p []byte) (int, error) {
	close(r.reading)
	return r.Reader.Read(p)
}

func TestInterruptBlockedStdin(t *testing.T) {
	wpFake(t, func(*http.Request) (int, []byte) {
		t.Error("interrupted command transmitted a request")
		return 0, nil
	})
	for _, tc := range []struct {
		name string
		args []string
	}{
		{"body", []string{"message", "send", "--conversation", wpConversation, "--kind", "question", "--to", wpAgent, "--body-file", "-"}},
		{"retry key", []string{"session", "refresh", "--conversation", wpConversation, "--retry-key-file", "-"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			inv, refusal := parseArgs(tc.args)
			if refusal != nil {
				t.Fatal(refusal)
			}
			reader, writer := io.Pipe()
			defer writer.Close()
			defer reader.Close()
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			reading := make(chan struct{})
			done := make(chan error, 1)
			go func() {
				_, err := inv.call(ctx, observedStdin{reader, reading}, io.Discard, nil)
				done <- err
			}()
			select {
			case <-reading:
			case err := <-done:
				t.Fatalf("call ended before reading stdin: %v", err)
			case <-time.After(time.Second):
				t.Fatal("call did not read stdin")
			}
			cancel()
			select {
			case err := <-done:
				var out bytes.Buffer
				if exit := render(&out, inv.operation, Reply{}, err, true); exit != 2 ||
					!bytes.Contains(out.Bytes(), []byte(`"code":"interrupted"`)) {
					t.Errorf("exit %d: %s", exit, out.Bytes())
				}
			case <-time.After(time.Second):
				t.Fatal("call did not return with stdin still blocked")
			}
		})
	}
}

func TestUnwritableStdout(t *testing.T) {
	reader, writer := io.Pipe()
	reader.Close()
	defer writer.Close()
	for _, args := range [][]string{{"--help"}, {"unknown", "--json"}, {"unknown"}} {
		if exit := Main(args, nil, writer, io.Discard); exit != 1 {
			t.Errorf("exit = %d, want 1", exit)
		}
	}
}

func TestMissingInputFileIsUsageWithoutPath(t *testing.T) {
	path := filepath.Join(t.TempDir(), "unverified-path")
	var stdout, stderr bytes.Buffer
	args := []string{"governance", "plan", "--export-file", path, "--json"}
	if exit := Main(args, nil, &stdout, &stderr); exit != 2 ||
		!strings.Contains(stdout.String(), "agent-bus governance plan --help") ||
		strings.Contains(stdout.String()+stderr.String(), "unverified-path") {
		t.Fatal("missing file did not return a safe usage refusal")
	}
}

func TestKeyedStubUsesInternalError(t *testing.T) {
	var stdout bytes.Buffer
	if exit := render(&stdout, "session.refresh", Reply{}, contract.ErrNotBuilt, true); exit != 3 ||
		!bytes.Contains(stdout.Bytes(), []byte(`"code":"internal_error"`)) {
		t.Fatal("stub failure was not rendered as internal_error")
	}
}

func TestControllerMigrateRendering(t *testing.T) {
	for _, tc := range []struct {
		code contract.Code
		exit int
	}{
		{contract.CodeUnchanged, 0},
		{contract.CodeBusy, 2},
		{contract.CodeStateConflict, 2},
	} {
		t.Run(string(tc.code), func(t *testing.T) {
			handlers := LocalHandlers(nil, nil, nil, func(_ context.Context, opts map[string]string, _ io.Reader) (contract.Result, error) {
				root := opts["root"]
				if root != "example" {
					t.Errorf("migrate got root %q", root)
				}
				if tc.exit == 0 {
					return contract.Result{Code: tc.code, Data: map[string]any{
						"root": root, "from_version": 1, "to_version": 1, "steps": []any{}, "snapshot": nil,
					}}, nil
				}
				r := contract.Refuse(tc.code)
				if tc.code == contract.CodeBusy {
					r.RetryAfter = 1
				} else {
					r.WithData(map[string]any{"from_version": 1, "to_version": 2, "step": "example-step"})
				}
				return contract.Result{}, r
			}, nil, nil)
			var out bytes.Buffer
			exit := MainWithHandlers(strings.Fields("controller migrate --root example --json"), nil, &out, io.Discard, handlers)
			if exit != tc.exit || !strings.Contains(out.String(), `"operation":"controller.migrate"`) ||
				!strings.Contains(out.String(), `"code":"`+string(tc.code)+`"`) {
				t.Fatalf("migrate exit %d, stdout %s", exit, out.String())
			}
		})
	}
}

// The operator pastes launch print's stdout directly into a shell. Warning
// commands must follow their message on stderr without altering that output.
func TestTextOutputKeepsWarningCommandOnStderr(t *testing.T) {
	const launch = "example-provider --resume example"
	const inspect = "agent-bus governance inspect --conversation example"
	handlers := Handlers{
		"launch.print": func(context.Context, map[string]string, io.Reader) (contract.Result, error) {
			return contract.Result{Code: contract.CodeOK, Data: statusLineData{Line: launch},
				Warnings: []contract.Warning{{Code: contract.WarnAcknowledgementStale, Command: inspect}}}, nil
		},
	}
	var stdout, stderr bytes.Buffer
	exit := MainWithHandlers([]string{"launch", "print", "--wake-config", "example"}, nil, &stdout, &stderr, handlers)
	want := "agent-bus: acknowledgement_stale: " + contract.Message(contract.WarnAcknowledgementStale) + "\n" + inspect + "\n"
	if exit != 0 || stdout.String() != launch+"\n" || stderr.String() != want {
		t.Fatalf("exit %d, stdout %q, stderr %q", exit, stdout.String(), stderr.String())
	}
}
