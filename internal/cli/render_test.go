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

// Risk: the plain-text reply to an unconfirmed restore tells the operator to
// review a preview with --dry-run, which restore does not have. It names the
// step that works, with the digest from the reply. The JSON reply is frozen
// and stays byte for byte what the catalogue gives.
func TestRestoreConfirmationText(t *testing.T) {
	digest := strings.Repeat("ab", 32)
	handlers := LocalHandlers(nil, nil, nil, nil, func(context.Context, map[string]string, io.Reader) (contract.Result, error) {
		return contract.Result{}, contract.Refuse(contract.CodeConfirmationRequired).WithData(map[string]string{"expected_digest": digest})
	}, nil)
	args := strings.Fields("controller restore --root example --snapshot store-f7-g1-0123456789ab.db")
	var text, asJSON bytes.Buffer
	if exit := MainWithHandlers(args, nil, &text, io.Discard, handlers); exit != 2 {
		t.Fatalf("restore exit %d, stdout %s", exit, text.String())
	}
	want := "Rerun the same restore command with --confirm " + digest + ".\n"
	if !strings.HasSuffix(text.String(), want) || strings.Contains(text.String(), "--dry-run") {
		t.Fatalf("text output:\n%s\nwant it to end in %q and not to name --dry-run", text.String(), want)
	}
	MainWithHandlers(append(args, "--json"), nil, &asJSON, io.Discard, handlers)
	refusal := contract.Refuse(contract.CodeConfirmationRequired).WithData(map[string]string{"expected_digest": digest})
	if frozen := contract.RefusalEnvelope("controller.restore", refusal); !bytes.Equal(bytes.TrimRight(asJSON.Bytes(), "\n"), bytes.TrimRight(frozen, "\n")) {
		t.Fatalf("the JSON reply changed:\n%s\nwant\n%s", asJSON.String(), frozen)
	}
	// Another command's confirmation keeps the catalogue's sentence.
	var other bytes.Buffer
	render(&other, "governance.publish", Reply{}, refusal, false)
	if !strings.Contains(other.String(), contract.NextStepText(contract.CodeConfirmationRequired)) {
		t.Fatalf("another command lost the catalogue's next step:\n%s", other.String())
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

// Risk: the text output of install configure --agents hides a skill, the
// registration state or the alias line, or says the alias was applied.
func TestInstallAgentsText(t *testing.T) {
	text := func(data map[string]any) string {
		var out bytes.Buffer
		result := contract.Result{Code: contract.CodeOK, Data: data}
		if exit := render(&out, "install.configure", resultReply("install.configure", result), nil, false); exit != 0 {
			t.Fatalf("exit = %d, want 0", exit)
		}
		_, lines, _ := strings.Cut(out.String(), "\n}\n")
		return lines
	}
	got := text(map[string]any{
		"registration": "registered",
		"skills": []map[string]string{
			{"provider": "claude", "file": "/example/.claude/skills/agent-bus/SKILL.md", "result": "created"},
			{"provider": "codex", "file": "/example/.agents/skills/agent-bus/SKILL.md", "result": "replaced", "backup": "/example/state/skill-backups/codex-0123456789ab.md"},
		},
		"alias": map[string]string{"state": "offered", "line": "alias claude=example", "rc_file": "/example/.zshrc"},
	})
	want := "agent: registered\n" +
		"claude skill: created /example/.claude/skills/agent-bus/SKILL.md\n" +
		"codex skill: replaced /example/.agents/skills/agent-bus/SKILL.md (backup: /example/state/skill-backups/codex-0123456789ab.md)\n" +
		"claude alias: not applied. To use it, add this line to /example/.zshrc, or run again with --alias:\n" +
		"  alias claude=example\n"
	if got != want {
		t.Errorf("text output:\n%s\nwant:\n%s", got, want)
	}
	// The Codex server entry is one line: the case, the file, the backup when there is one, the readback (D134).
	got = text(map[string]any{"registration": "present", "skills": []map[string]string{},
		"codex_config": map[string]string{"file": "/example/codex/config.toml", "case": "replaced_legacy",
			"backup": "/example/state/codex-config-backups/config.toml.20260101T000000Z", "readback": "could_not_check"}})
	if want := "agent: present\ncodex server entry: replaced_legacy /example/codex/config.toml " +
		"(backup: /example/state/codex-config-backups/config.toml.20260101T000000Z), readback: could_not_check\n"; got != want {
		t.Errorf("text output:\n%s\nwant:\n%s", got, want)
	}
	// A refused link says what the operator does instead.
	for role, want := range map[string]string{
		"rc_file": "add the alias line to the file the link points at",
		"skill":   "run again without CLAUDE_CONFIG_DIR",
	} {
		var out bytes.Buffer
		refusal := contract.Refuse(contract.CodeUnsafeLocation).WithData(map[string]string{"role": role})
		render(&out, "install.configure", Reply{}, refusal, false)
		if !strings.Contains(out.String(), want) {
			t.Errorf("refusal for role %s:\n%s\nwant it to say: %s", role, out.String(), want)
		}
	}
	// A refused Codex entry names the causes the one reason covers and says a re-run is safe. It does
	// not say the file is unchanged: a refusal can follow the write. It names the backup when there is one.
	codexRefused := func(data map[string]string) string {
		var out bytes.Buffer
		render(&out, "install.configure", Reply{}, contract.Refuse(contract.CodeUnsafeLocation).WithData(data), false)
		return out.String()
	}
	hint := codexRefused(map[string]string{"role": "codex_config", "reason": "unsupported_form"})
	for _, want := range []string{"config.toml is a link", "managed by dotfiles", "cannot be read", "backup could not be made", "changed during the install", "write failed",
		"may or may not have changed", "check it", "a re-run is safe"} {
		if !strings.Contains(hint, want) {
			t.Errorf("refusal for codex_config, unsupported_form:\n%s\nwant it to say: %s", hint, want)
		}
	}
	if strings.Contains(hint, "was not written") {
		t.Errorf("refusal for codex_config says the entry was not written:\n%s", hint)
	}
	if hint := codexRefused(map[string]string{"role": "codex_config", "reason": "readback_mismatch", "backup": "/example/state/codex-config-backups/config.toml.20260101T000000Z"}); !strings.Contains(hint, "before the write is /example/state/codex-config-backups/config.toml.20260101T000000Z") {
		t.Errorf("refusal for codex_config with a backup does not name it:\n%s", hint)
	}
	// Without --agents the text is what it was: the data and nothing after it.
	if got := text(map[string]any{"config_file": "/example/client.json"}); got != "" {
		t.Errorf("text output without --agents gained %q", got)
	}
}
