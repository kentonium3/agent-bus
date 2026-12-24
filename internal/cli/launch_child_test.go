package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/launcher"
)

const authTestTitle = "project worker @example · seat"

func fixtureLaunchTools(t *testing.T) (terminal, provider string) {
	t.Helper()
	if runtime.GOOS != "linux" && runtime.GOOS != "darwin" {
		t.Skip("the launch helper requires a POSIX terminal")
	}
	dir := t.TempDir()
	terminal, provider = filepath.Join(dir, "tmux"), filepath.Join(dir, "claude")
	for name, contents := range map[string]string{
		terminal: "#!/bin/sh\nif [ \"$1\" = -V ]; then echo 'tmux 9.0'; fi\n",
		provider: "#!/bin/sh\ncase \"$1\" in --version) echo 9.0.0;; auth) echo '{\"loggedIn\":true}';; *) exit 1;; esac\n",
	} {
		if err := os.WriteFile(name, []byte(contents), 0700); err != nil {
			t.Fatal(err)
		}
	}
	return terminal, provider
}

// fixtureRefusingTools returns tools that record an invocation and fail at once.
func fixtureRefusingTools(t *testing.T) (terminal, provider string) {
	t.Helper()
	terminal, provider = fixtureLaunchTools(t)
	for _, name := range []string{terminal, provider} {
		if err := os.WriteFile(name, []byte("#!/bin/sh\n: >\"$0.invoked\"\nexit 1\n"), 0700); err != nil {
			t.Fatal(err)
		}
	}
	return terminal, provider
}

func runLaunchChildFixture(t *testing.T, mode string, input launcher.ChildInput) launcher.ChildResult {
	t.Helper()
	var stdout, stderr bytes.Buffer
	var result launcher.ChildResult
	if exit := LaunchChildMain([]string{mode}, bytes.NewReader(jsonValue(input)), &stdout, &stderr); exit != 0 ||
		json.Unmarshal(stdout.Bytes(), &result) != nil || stderr.Len() != 0 {
		t.Fatalf("launch child %s returned exit %d without a clean result", mode, exit)
	}
	return result
}

func TestLaunchAccountPreflightFencesReservation(t *testing.T) {
	for _, tc := range []struct {
		name, mode string
		want       contract.Code
		reserves   int
	}{
		{"matching registered account", "new", contract.CodeStateConflict, 1},
		{"operator only", "new", contract.CodePrerequisiteMissing, 0},
		{"invalid base", "new", contract.CodePrerequisiteMissing, 0},
		{"different origin", "new", contract.CodePrerequisiteMissing, 0},
		{"different hat", "new", contract.CodePrerequisiteMissing, 0},
		{"different trust root", "new", contract.CodePrerequisiteMissing, 0},
		{"resume without a seat session", "resume", contract.CodeStateConflict, 0},
		{"resume with the seat session", "resume", contract.CodeStateConflict, 1},
		{"operator only through the launch child", "new", contract.CodePrerequisiteMissing, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			// One row keeps the production wiring; the others run no external tool.
			realChild := tc.name == "operator only through the launch child"
			tools := fixtureRefusingTools
			if realChild {
				tools = fixtureLaunchTools
			}
			terminal, provider := tools(t)
			workspace := t.TempDir()
			reservations := 0
			fixture := wpFake(t, func(req *http.Request) (int, []byte) {
				switch req.URL.Path {
				case "/v1/seat/status":
					return 200, wpOK("seat.status", map[string]any{"seat": map[string]any{
						"id": "seat", "machine": "example", "project": "project", "role": "worker",
						"workspace": workspace, "state": "vacant", "hold_epoch": 0,
					}})
				case "/v1/seat/start":
					reservations++
					return 409, wpRefused("seat.start", contract.CodeStateConflict)
				default:
					t.Fatal("unexpected request during preflight")
					return 500, nil
				}
			})
			home := t.TempDir()
			if err := os.Chmod(home, 0700); err != nil {
				t.Fatal(err)
			}
			cfg := fixture.config
			cfg.TerminalProgram, cfg.ProviderProgram = terminal, provider
			trust := fixture.ca
			switch tc.name {
			case "different origin":
				cfg.Origin = "https://different.example.test"
			case "different hat":
				cfg.Hat = "different"
			case "different trust root":
				trust, _ = testCertificates(t)
				cfg.TrustRootFile = filepath.Join(home, "trust.crt")
				if err := os.WriteFile(cfg.TrustRootFile, trust, 0600); err != nil {
					t.Fatal(err)
				}
			}
			account := NewLocal(filepath.Join(home, "agent-bus"), filepath.Join(home, "agent-bus"))
			if err := account.WriteConfig(cfg, trust); err != nil {
				t.Fatal(err)
			}
			session := sessionEntry{wpConversation, wpSession, "project", "worker", strings.Repeat("S", 43), ""}
			store := bearerStore{Origin: cfg.Origin, Hat: cfg.Hat, TrustRootSHA256: sha256Hex(trust),
				Base: &baseEntry{wpBase, wpAgent, strings.Repeat("B", 43)}, Sessions: []sessionEntry{session}}
			switch tc.name {
			case "operator only", "operator only through the launch child":
				store.Base, store.Operator = nil, &operatorEntry{Bearer: strings.Repeat("O", 43)}
			case "invalid base":
				store.Base.Bearer = ""
			}
			if err := account.updateBearers(func(st *bearerStore) error { *st = store; return nil }); err != nil {
				t.Fatal(err)
			}
			if tc.name == "resume with the seat session" {
				term := launcher.Terminal{Socket: filepath.Join(home, ".ab-tmux", "bus")}
				profile := launchProfile(term, store.tuple(), authTestTitle)
				if err := profile.updateBearers(func(st *bearerStore) error { *st = store; return nil }); err != nil {
					t.Fatal(err)
				}
			}
			var child launcher.ChildResult
			previousRead, previousInvoke := readDial, invokeSeatChild
			readDial = writeDial
			invokeSeatChild = func(_ launcher.Child, _ context.Context, mode string, input launcher.ChildInput) launcher.ChildResult {
				t.Setenv("HOME", home)
				t.Setenv("XDG_CONFIG_HOME", home)
				t.Setenv("XDG_STATE_HOME", home)
				if realChild {
					child = runLaunchChildFixture(t, mode, input)
					return child
				}
				var account launchAccount
				term, err := launcher.TerminalForAccount(terminal)
				if _, _, configErr := account.programs(); mode != "--check" || configErr != nil || err != nil {
					t.Fatalf("launch child %s could not reach the account check", mode)
				}
				result := account.check(term, input)
				if result.Failure == "" {
					result.Endpoint = term.Socket
				}
				return result
			}
			t.Cleanup(func() { readDial, invokeSeatChild = previousRead, previousInvoke })
			request := writeCommand{Request: Request{Operation: "seat.start", RetryKey: "launch-authority-test-key"},
				Options: map[string]string{"seat": "seat", tc.mode: "true"}}
			reply, err := NewClient(fixture.local, nil).seatWrite(t.Context(), request)
			if realChild {
				if child.Failure != "prerequisite" || child.Program != "launch_account" {
					t.Fatalf("launch child reported failure %q for program %q, want prerequisite for launch_account", child.Failure, child.Program)
				}
			} else {
				for _, tool := range []string{terminal, provider} {
					if _, err := os.Stat(tool + ".invoked"); !errors.Is(err, os.ErrNotExist) {
						t.Errorf("preflight ran the %s tool", filepath.Base(tool))
					}
				}
			}
			code := reply.Code
			if refusal, ok := errors.AsType[*contract.Refusal](err); ok {
				code = refusal.Code
				data, _ := refusal.Data.(map[string]any)
				if code == contract.CodePrerequisiteMissing && data["program"] != "launch_account" {
					t.Fatalf("failure did not identify the launch account: %v", data)
				}
			} else if err != nil {
				t.Fatal(err)
			}
			if code != tc.want || reservations != tc.reserves {
				t.Fatalf("start returned %s after %d reservation requests, want %s after %d", code, reservations, tc.want, tc.reserves)
			}
		})
	}
}

func TestLaunchDispatchRequiresExactResumeContinuity(t *testing.T) {
	terminal, provider := fixtureLaunchTools(t)
	home := t.TempDir()
	if err := os.Chmod(home, 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", home)
	ca, _ := testCertificates(t)
	cfg := configFixture()
	cfg.TerminalProgram, cfg.ProviderProgram = terminal, provider
	fixture := fileFixture(t, cfg, ca)
	store := bearerStore{Origin: cfg.Origin, Hat: cfg.Hat, TrustRootSHA256: sha256Hex(ca),
		Base: &baseEntry{wpBase, wpAgent, strings.Repeat("B", 43)}, Operator: &operatorEntry{Bearer: strings.Repeat("O", 43)}}
	if err := fixture.local.updateBearers(func(st *bearerStore) error { *st = store; return nil }); err != nil {
		t.Fatal(err)
	}
	input := launcher.ChildInput{ID: "l-" + strings.Repeat("a", 26), Seat: "seat", Machine: cfg.Machine, Title: authTestTitle,
		Origin: cfg.Origin, Hat: cfg.Hat, TrustRootSHA256: sha256Hex(ca), Workspace: t.TempDir(), Proof: strings.Repeat("P", 43), Mode: "resume"}
	term, err := launcher.TerminalForAccount(terminal)
	if err != nil {
		t.Fatal(err)
	}
	profile := launchProfile(term, store.tuple(), input.Title)
	if result := runLaunchChildFixture(t, "--check", input); result.Failure != "continuity" {
		t.Fatalf("check before the saved session reported failure %q for program %q, want continuity", result.Failure, result.Program)
	}
	saved := sessionEntry{wpConversation, wpSession, "project", "worker", strings.Repeat("S", 43), ""}
	if err := profile.updateBearers(func(st *bearerStore) error {
		st.Origin, st.Hat, st.TrustRootSHA256 = store.Origin, store.Hat, store.TrustRootSHA256
		st.Base = &baseEntry{wpBase, wpAgent, strings.Repeat("A", 43)}
		st.Sessions = []sessionEntry{saved}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	preflight := runLaunchChildFixture(t, "--check", input)
	if preflight.Failure != "" || preflight.Endpoint == "" {
		t.Fatalf("saved continuity failed preflight: %+v", preflight)
	}
	input.Endpoint, input.Conversation = preflight.Endpoint, "different-conversation"
	proofPath := filepath.Join(launchMaterial(profile, input.ID), "proof")
	assertNoProof := func(result launcher.ChildResult) {
		t.Helper()
		if _, err := os.Stat(proofPath); result.Failure == "" || !errors.Is(err, os.ErrNotExist) {
			t.Fatal("refused launch had its proof installed")
		}
	}
	assertNoProof(runLaunchChildFixture(t, "--dispatch", input))
	input.Conversation, input.Hat = wpConversation, "different"
	assertNoProof(runLaunchChildFixture(t, "--dispatch", input))
	input.Hat = cfg.Hat
	if result := runLaunchChildFixture(t, "--dispatch", input); result.Failure != "" {
		t.Fatalf("valid resume failed: %+v", result)
	}
	child, err := profile.loadBearers()
	if err != nil || child.Base == nil || *child.Base != *store.Base || child.Operator != nil ||
		len(child.Sessions) != 1 || child.Sessions[0] != saved {
		t.Fatal("profile refresh lost the resumed session or copied operator authority")
	}
	if _, err := os.Stat(proofPath); err != nil {
		t.Fatal("valid resume did not install launch proof")
	}
}

// Risk guarded (post-merge review, finding 1; D121): a fresh start after a
// revoked base launches on a launch account whose base is for another agent
// than the ones the server named, or that has none, so the provider cannot
// enrol. The check compares agent ids only and says "identity".
func TestLaunchAccountIdentityCheck(t *testing.T) {
	const other = "a-00000000000000000000000009"
	for _, tc := range []struct {
		name    string
		agents  []string
		base    bool
		failure string
	}{
		{"the account's agent is named", []string{other, wpAgent}, true, ""},
		{"the account's base is for another agent", []string{other}, true, "identity"},
		{"the account has no base", []string{wpAgent}, false, "identity"},
		{"no agent is named", nil, true, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			terminal, _ := fixtureLaunchTools(t)
			fixture := wpFake(t, func(*http.Request) (int, []byte) { t.Fatal("the check sent a request"); return 500, nil })
			home := t.TempDir()
			if err := os.Chmod(home, 0700); err != nil {
				t.Fatal(err)
			}
			account := NewLocal(filepath.Join(home, "agent-bus"), filepath.Join(home, "agent-bus"))
			if err := account.WriteConfig(fixture.config, fixture.ca); err != nil {
				t.Fatal(err)
			}
			store := bearerStore{Origin: fixture.config.Origin, Hat: fixture.config.Hat, TrustRootSHA256: sha256Hex(fixture.ca),
				Base: &baseEntry{wpBase, wpAgent, strings.Repeat("B", 43)}}
			if !tc.base {
				store.Base, store.Operator = nil, &operatorEntry{Bearer: strings.Repeat("O", 43)}
			}
			if err := account.updateBearers(func(st *bearerStore) error { *st = store; return nil }); err != nil {
				t.Fatal(err)
			}
			t.Setenv("HOME", home)
			t.Setenv("XDG_CONFIG_HOME", home)
			t.Setenv("XDG_STATE_HOME", home)
			var launch launchAccount
			term, err := launcher.TerminalForAccount(terminal)
			if _, _, configErr := launch.programs(); configErr != nil || err != nil {
				t.Fatalf("the account check could not be reached: %v, %v", configErr, err)
			}
			result := launch.check(term, launcher.ChildInput{Seat: "seat", Machine: fixture.config.Machine, Mode: "new", Title: authTestTitle,
				Origin: store.Origin, Hat: store.Hat, TrustRootSHA256: store.TrustRootSHA256, Agents: tc.agents})
			if result.Failure != tc.failure {
				t.Fatalf("check = %+v, want failure %q", result, tc.failure)
			}
		})
	}
}

// Risk: a new-mode start wipes a staged adoption candidate (D122) with the
// profile's other pending entries, and the session's only usable credential is lost.
func TestInitializeProfileKeepsAdoptionCandidate(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	ca, _ := testCertificates(t)
	fixture := fileFixture(t, configFixture(), ca)
	store := bearerStore{Origin: fixture.config.Origin, Hat: fixture.config.Hat, TrustRootSHA256: sha256Hex(ca),
		Base: &baseEntry{wpBase, wpAgent, strings.Repeat("B", 43)}}
	dir := filepath.Join(t.TempDir(), "profile", "agent-bus")
	target := NewLocal(dir, dir)
	if err := target.updateBearers(func(st *bearerStore) error {
		st.Origin, st.Hat, st.TrustRootSHA256 = store.Origin, store.Hat, store.TrustRootSHA256
		st.Sessions = []sessionEntry{{"other-conversation", wpSession, "project", "worker", strings.Repeat("S", 43), ""}}
		st.Pending = []pendingEntry{{Attempt: "adoptionref", Kind: "adoption", Bearer: strings.Repeat("A", 43)}, {Attempt: "exampleref", Kind: "session", Bearer: strings.Repeat("P", 43)}}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	account := launchAccount{local: fixture.local, config: fixture.config}
	if err := account.initializeProfile(target, store, launcher.ChildInput{Mode: "new"}); err != nil {
		t.Fatal(err)
	}
	child, err := target.loadBearers()
	if err != nil || child.Base == nil || len(child.Sessions) != 0 || len(child.Pending) != 1 || child.Pending[0].Kind != "adoption" {
		t.Fatalf("a new-mode start did not keep exactly the adoption candidate (load error %v)", err)
	}
}
