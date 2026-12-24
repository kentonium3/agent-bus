package install

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/kentonium3/agent-bus/internal/cli"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/launcher"
	"github.com/kentonium3/agent-bus/internal/platform"
)

const (
	adoptConversation = "c-hand-joined"
	adoptSession      = "s-00000000000000000000000001"
	adoptAgent        = "a-00000000000000000000000001" // the fixture profile's base agent
)

// The hand session's bearer is named here and never printed.
var adoptSource = strings.Repeat("S", 43)

// adoptFake is the seat.adopt half of the scratch bus: the checks seat add
// depends on, and the session credential's move.
type adoptFake struct {
	workspaceRef string      // the reference the session's join recorded
	live         bool        // the session's provider is running
	moved        string      // the digest that authenticates the session after the move
	before       func(n int) // as the nth seat.adopt arrives
	after        func(n int) // once the nth seat.adopt has committed, before its reply
	seen         []string    // every candidate bearer and digest, for the secret scan
}

func digestOf(value string) string {
	sum := sha256.Sum256([]byte(value))
	return hex.EncodeToString(sum[:])
}

func (b *seatBus) serveAdopt(w http.ResponseWriter, r *http.Request) {
	var body map[string]any
	maintenanceOK(b.t, json.NewDecoder(r.Body).Decode(&body))
	b.adopts = append(b.adopts, seatWrite{r.Header.Get("Idempotency-Key"), body})
	f, n := &b.adopt, len(b.adopts)
	digest, _ := body["bearer_sha256"].(string)
	f.seen = append(f.seen, digest)
	if staged, found := b.held(b.seatProfile()); found {
		for _, pending := range staged.Pending {
			f.seen = append(f.seen, pending.Bearer)
		}
	}
	if f.before != nil {
		f.before(n)
	}
	refuse := func(refusal *contract.Refusal) {
		w.WriteHeader(contract.HTTPStatus(refusal.Code, 200))
		w.Write(contract.RefusalEnvelope("seat.adopt", refusal))
	}
	rerun := "agent-bus seat add --project sample --role worker --seat desk --conversation " + adoptConversation + " --workspace '<workspace>'"
	proof, _ := strings.CutPrefix(r.Header.Get(contract.SessionAuthorizationHeader), "Bearer ")
	switch held, _ := b.seat["conversation_ref"].(string); {
	case f.moved == "" && proof != adoptSource || f.moved != "" && digestOf(proof) != f.moved:
		refuse(contract.Refuse(contract.CodeUnauthenticated))
		return
	case held != "" && held != body["conversation_ref"] || f.moved != "" && digest != f.moved:
		refuse(contract.Refuse(contract.CodeStateConflict).WithCommand("agent-bus seat status --seat desk"))
		return
	case body["workspace_ref"] != f.workspaceRef:
		refuse(contract.Refuse(contract.CodeWorkspaceMismatch).WithData(map[string]string{"workspace_ref": f.workspaceRef}).WithCommand(rerun))
		return
	case f.live && body["provider_exited"] == true:
		refuse(contract.Refuse(contract.CodeSessionLive))
		return
	}
	credential, reason := "unchanged", any("provider_exit_unconfirmed")
	switch {
	case f.live:
		reason = "session_live"
	case f.moved != "" || body["provider_exited"] == true:
		credential, reason, f.moved = "moved", nil, digest
	}
	b.seat = map[string]any{"id": body["seat"], "state": "vacant", "hold_epoch": 0, "session_state": nil,
		"workspace": body["workspace"], "conversation_ref": body["conversation_ref"]}
	if f.after != nil {
		f.after(n)
	}
	w.Write(contract.Envelope("seat.adopt", contract.Result{Code: contract.CodeOK, Scope: &contract.Scope{Origin: b.cfg.Origin}, Data: map[string]any{
		"seat":     map[string]any{"id": body["seat"], "state": "vacant", "hold_epoch": 0},
		"adoption": map[string]any{"session": adoptSession, "credential": credential, "reason": reason, "candidate": digestOf("agent-bus seat.adopt candidate\x00" + digest)},
	}}))
}

// launchChildFixture stands in for the launch account's check, which needs a
// real terminal and provider. It accepts the fixture's agent and no other.
func launchChildFixture() int {
	var input launcher.ChildInput
	var result launcher.ChildResult
	if json.NewDecoder(os.Stdin).Decode(&input) != nil || input.Mode != "new" || !slices.Equal(input.Agents, []string{adoptAgent}) {
		result.Failure = "identity"
	}
	if json.NewEncoder(os.Stdout).Encode(result) != nil {
		return 1
	}
	return 0
}

type heldStore struct {
	Sessions []struct {
		Conversation          string `json:"conversation_ref"`
		Session, Bearer, Seat string
	}
	Pending []struct{ Kind, Bearer string }
}

func (b *seatBus) held(path string) (heldStore, bool) {
	var store heldStore
	raw, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return store, false
	}
	maintenanceOK(b.t, err)
	maintenanceOK(b.t, json.Unmarshal(raw, &store))
	return store, true
}

// seatProfile is the bearer store of the seat's launch profile.
func (b *seatBus) seatProfile() string {
	title := launcher.SeatTitle("sample", "worker", b.cfg.Machine, "desk")
	return filepath.Join(launcher.TerminalProfileDir(launcher.PrivateTerminalDir(b.home), b.cfg.Origin, b.cfg.Hat, title), "bearers.json")
}

// requireNoSecret guards C-003: nothing seat add prints or keeps for the seat
// holds a bearer or a bearer's digest. A failure names the place, never the value.
func (b *seatBus) requireNoSecret(where string, raw []byte) {
	b.t.Helper()
	secrets := append([]string{adoptSource, digestOf(adoptSource), "example-operator-bearer", "example-base"}, b.adopt.seen...)
	if slices.ContainsFunc(secrets, func(secret string) bool { return secret != "" && bytes.Contains(raw, []byte(secret)) }) {
		b.t.Errorf("%s holds a bearer or a bearer's digest", where)
	}
}

func (b *seatBus) requireSeatDirClean() {
	b.t.Helper()
	entries, err := os.ReadDir(b.local.SeatDir("desk"))
	maintenanceOK(b.t, err)
	for _, entry := range entries {
		raw, err := os.ReadFile(filepath.Join(b.local.SeatDir("desk"), entry.Name()))
		maintenanceOK(b.t, err)
		b.requireNoSecret("the seat's "+entry.Name(), raw)
	}
}

// requireNothingSent checks an argument refusal: no checkpoint and no request.
func (b *seatBus) requireNothingSent() {
	b.t.Helper()
	requireMissing(b.t, filepath.Join(b.local.SeatDir("desk"), "provision.json"))
	if sent := len(b.reads) + len(b.writes) + len(b.adopts); sent != 0 {
		b.t.Errorf("a refused command made %d bus requests", sent)
	}
}

// adoptFixture is a profile that joined adoptConversation by hand from the
// workspace, away from the bus, and the arguments that adopt it as seat desk.
func adoptFixture(t *testing.T) (bus *seatBus, workspace string, args []string) {
	t.Helper()
	bus = seatAddFixture(t)
	workspace, err := filepath.EvalSymlinks(t.TempDir())
	maintenanceOK(t, err)
	bus.adopt.workspaceRef, err = cli.WorkspaceReference(workspace)
	maintenanceOK(t, err)
	bus.editStore(func(store map[string]any) {
		store["sessions"] = []map[string]string{{"conversation_ref": adoptConversation, "session": adoptSession, "project": "sample", "role": "worker", "bearer": adoptSource}}
	})
	return bus, workspace, []string{"--project", "sample", "--role", "worker", "--seat", "desk", "--conversation", adoptConversation, "--workspace", workspace}
}

func (b *seatBus) operator(command string) string {
	return cli.OperatorCommand(b.local.OperatorProfile(), command)
}

func (b *seatBus) rerun(tail string) string {
	return b.operator("agent-bus seat add --project sample --role worker --seat desk --conversation " + adoptConversation + " --workspace " + tail)
}

func requireCommand(t *testing.T, reply seatAddReply, want string) {
	t.Helper()
	if reply.NextStep.Command == nil || *reply.NextStep.Command != want {
		t.Errorf("%s: its next step is not the command %q", reply.Code, want)
	}
}

// TestSeatAddAdoption drives vector adopt-seat-add (D122): seat add
// --conversation, its checkpoint and reruns, and the re-read before the final
// write of every resumed seat add.
func TestSeatAddAdoption(t *testing.T) {
	// Risk (FR-001): the one command does not make the seat, or leaves a usable
	// credential outside the seat's launch profile, or prints or keeps a secret.
	t.Run("adopt-moved", func(t *testing.T) {
		bus, workspace, args := adoptFixture(t)
		args = append(args, "--provider-exited")
		reply := bus.add(contract.CodeOK, args...)
		line := bus.operator("agent-bus start --seat desk")
		want := map[string]any{"seat": "desk", "workspace": workspace, "backend": "terminal", "autostart": false, "launch_line": line,
			"conversation": adoptConversation, "machine": "example-machine",
			"adoption": map[string]any{"session": adoptSession, "credential": "moved", "reason": nil, "source_entry": "deleted"}}
		if !reflect.DeepEqual(reply.Data, want) {
			t.Fatalf("seat add data %v, want %v", reply.Data, want)
		}
		saved, _ := bus.checkpoint("desk")
		if saved.Step != "approved" || saved.Mode != "adopt" || saved.AdoptSession != adoptSession || !saved.ProviderExited || saved.Workspace != workspace {
			t.Errorf("checkpoint %+v", saved.AdoptCheckpoint)
		}
		// seat.adopt creates the seat with its workspace and approval: no seat.configure is sent.
		profile := bus.local.OperatorProfile()
		form := map[string]any{"schema_version": 1.0, "seat": "desk", "conversation_ref": adoptConversation, "session": adoptSession, "agent": adoptAgent,
			"bearer_sha256": bus.adopt.moved, "provider_exited": true, "workspace_ref": bus.adopt.workspaceRef, "project": "sample", "role": "worker",
			"machine": "example-machine", "workspace": workspace, "backend": "terminal", "provider": "claude_code", "autostart": false, "role_approval": true,
			"operator_profile": map[string]any{"config_home": profile.ConfigHome, "state_home": profile.StateHome}}
		if len(bus.writes) != 0 || len(bus.adopts) != 1 || bus.adopts[0].key != saved.RetryKeys[0] || !reflect.DeepEqual(bus.adopts[0].body, form) {
			t.Fatalf("%d seat.configure and seat.adopt requests %+v, want the one add form under the first key", len(bus.writes), bus.adopts)
		}
		// Only the seat's launch profile holds a usable credential for the session.
		seat, _ := bus.held(bus.seatProfile())
		if hand, _ := bus.held(bus.store); len(hand.Sessions) != 0 || len(seat.Pending) != 0 || len(seat.Sessions) != 1 || seat.Sessions[0].Seat != "desk" ||
			seat.Sessions[0].Conversation != adoptConversation || seat.Sessions[0].Session != adoptSession || digestOf(seat.Sessions[0].Bearer) != bus.adopt.moved {
			t.Error("the session's credential is not held by the seat's launch profile alone")
		}
		raw, err := platform.ReadOwnerFile(filepath.Join(bus.local.SeatDir("desk"), "wake.json"))
		maintenanceOK(t, err)
		var wake wakeConfig
		maintenanceOK(t, json.Unmarshal(raw, &wake))
		if !reflect.DeepEqual(wake.Servers.AgentBus.Args, []string{"attach", "--conversation", adoptConversation}) {
			t.Errorf("wake config %s", raw)
		}
		bus.requireSeatDirClean()
		requireMissing(t, filepath.Join(bus.local.SeatDir("desk"), "adoption-source.sha256"))
		// The plain output is the one launch line.
		var out, stderr bytes.Buffer
		if exit := cli.MainWithHandlers(append([]string{"seat", "add"}, args...), nil, &out, &stderr, Handlers()); exit != 0 || out.String() != line+"\n" || stderr.Len() != 0 {
			t.Errorf("plain output: exit %d, %q, %q; want the one launch line", exit, &out, &stderr)
		}
	})

	// Risk (FR-006): a session whose exit nobody declared, or whose provider is
	// running, is cut off from its credential; or the declaration given to a
	// finished add moves the credential outside start.
	t.Run("adopt-pending", func(t *testing.T) {
		for _, tc := range []struct {
			name, reason, flag string
			live               bool
		}{{"away", "provider_exit_unconfirmed", " --provider-exited", false}, {"live", "session_live", "", true}} {
			t.Run(tc.name, func(t *testing.T) {
				bus, _, args := adoptFixture(t)
				bus.adopt.live = tc.live
				reply := bus.add(contract.CodeOK, args...)
				line := bus.operator("agent-bus start --seat desk") + tc.flag
				want := map[string]any{"session": adoptSession, "credential": "pending", "reason": tc.reason, "source_entry": nil}
				if !reflect.DeepEqual(reply.Data["adoption"], want) || reply.Data["launch_line"] != line {
					t.Fatalf("seat add data %v, want %v and the line %q", reply.Data, want, line)
				}
				hand, _ := bus.held(bus.store)
				if saved, _ := bus.checkpoint("desk"); saved.Step != "approved" || len(hand.Sessions) != 1 || hand.Sessions[0].Bearer != adoptSource || bus.adopt.moved != "" {
					t.Errorf("a pending adoption moved or dropped the hand profile's credential (step %s)", saved.Step)
				}
				// The staged copy is gone, and with it the profile made to hold it.
				requireMissing(t, filepath.Dir(filepath.Dir(bus.seatProfile())))
				bus.requireSeatDirClean()
				var out, stderr bytes.Buffer
				exit := cli.MainWithHandlers(append([]string{"seat", "add"}, args...), nil, &out, &stderr, Handlers())
				if first, rest, _ := strings.Cut(out.String(), "\n"); exit != 0 || first != line || (rest != "") != tc.live || tc.live && !strings.Contains(rest, "still running") {
					t.Errorf("plain output: exit %d, %q; want the launch line, and for a live session that its provider keeps running", exit, &out)
				}
				refused := bus.add(contract.CodeStateConflict, append(args, "--provider-exited")...)
				requireCommand(t, refused, bus.operator("agent-bus start --seat desk --provider-exited"))
				if len(bus.adopts) != 1 {
					t.Errorf("%d seat.adopt requests, want the first one only", len(bus.adopts))
				}
			})
		}
	})

	// Risk (FR-003): the seat starts in a workspace nobody named.
	t.Run("missing-workspace", func(t *testing.T) {
		bus, _, args := adoptFixture(t)
		reply := bus.add(contract.CodeChoiceRequired, append(args[:8:8], "--provider-exited")...)
		choices, _ := reply.Data["choices"].([]any)
		if len(choices) != 1 || choices[0].(map[string]any)["command"] != bus.rerun("'<workspace>' --provider-exited") {
			t.Errorf("choices %v, want the exact rerun naming --workspace", reply.Data)
		}
		bus.requireNothingSent()
	})

	// Risk (FR-003): a seat is recorded with a workspace that does not exist.
	t.Run("workspace-path-missing", func(t *testing.T) {
		bus, workspace, args := adoptFixture(t)
		absent := filepath.Join(workspace, "absent")
		reply := bus.add(contract.CodeWorkspaceMissing, append(args[:9:9], absent)...)
		if reply.Data["path"] != platform.ToContractPath(absent) {
			t.Errorf("refusal data %v, want the path", reply.Data)
		}
		requireCommand(t, reply, bus.rerun("'<workspace>'"))
		bus.requireNothingSent()
	})

	// Risk: a command that names two workspace sources picks one.
	t.Run("repo-with-conversation", func(t *testing.T) {
		bus, _, args := adoptFixture(t)
		bus.add(contract.CodeUsageInvalid, append(args[:8:8], "--repo", "owner/name")...)
		bus.requireNothingSent()
	})

	// Risk (FR-008): a refused adoption leaves a checkpoint, a credential copy or
	// a wake file behind, so the corrected command is refused as a changed recipe.
	t.Run("initial-refusal-clean", func(t *testing.T) {
		bus, workspace, args := adoptFixture(t)
		other, err := filepath.EvalSymlinks(t.TempDir())
		maintenanceOK(t, err)
		reply := bus.add(contract.CodeWorkspaceMismatch, append(args[:9:9], other, "--provider-exited")...)
		requireCommand(t, reply, "agent-bus seat add --project sample --role worker --seat desk --conversation "+adoptConversation+" --workspace '<workspace>'")
		dir := bus.local.SeatDir("desk")
		for _, left := range []string{filepath.Join(dir, "provision.json"), filepath.Join(dir, "wake.json"), filepath.Join(dir, "adoption-source.sha256"),
			filepath.Dir(filepath.Dir(bus.seatProfile()))} {
			requireMissing(t, left)
		}
		if attempts, _ := os.ReadDir(filepath.Join(filepath.Dir(filepath.Dir(dir)), "attempts")); bus.seat != nil || slices.ContainsFunc(attempts,
			func(entry os.DirEntry) bool { return strings.HasSuffix(entry.Name(), ".json") }) {
			t.Errorf("a refused adoption left a seat (%v) or an attempt record", bus.seat)
		}
		bus.add(contract.CodeOK, append(args, "--provider-exited")...)
		if saved, _ := bus.checkpoint("desk"); len(bus.adopts) != 2 || bus.adopts[0].key == bus.adopts[1].key || saved.Workspace != workspace || saved.Step != "approved" {
			t.Errorf("the corrected command: %d seat.adopt requests, checkpoint step %s", len(bus.adopts), saved.Step)
		}
	})

	// Risk (FR-008): an add interrupted after the bus committed makes a second
	// seat or a second credential, or a finished one asks the bus again.
	t.Run("rerun-same-seat", func(t *testing.T) {
		bus, _, args := adoptFixture(t)
		args = append(args, "--provider-exited")
		bus.adopt.after = func(n int) {
			if n == 1 { // The move committed and its reply is lost.
				panic(http.ErrAbortHandler)
			}
		}
		var out bytes.Buffer
		if exit := cli.MainWithHandlers(append([]string{"seat", "add", "--json"}, args...), nil, &out, &out, Handlers()); exit == 0 {
			t.Fatalf("a lost reply was reported as success: %s", &out)
		}
		bus.requireNoSecret("the interrupted add's output", out.Bytes())
		interrupted, _ := bus.checkpoint("desk")
		requireMissing(t, filepath.Join(bus.local.SeatDir("desk"), "wake.json"))
		first := bus.add(contract.CodeOK, args...)
		saved, _ := bus.checkpoint("desk")
		seat, _ := bus.held(bus.seatProfile())
		if hand, _ := bus.held(bus.store); interrupted.Step != "resolved" || saved.Step != "approved" || saved.RetryKeys != interrupted.RetryKeys ||
			len(bus.adopts) != 2 || bus.adopts[1].key != bus.adopts[0].key || !reflect.DeepEqual(bus.adopts[1].body, bus.adopts[0].body) ||
			len(hand.Sessions) != 0 || len(seat.Pending) != 0 || len(seat.Sessions) != 1 || digestOf(seat.Sessions[0].Bearer) != bus.adopt.moved {
			t.Fatalf("the rerun did not finish the same adoption: steps %s then %s, %d requests", interrupted.Step, saved.Step, len(bus.adopts))
		}
		if adoption, _ := first.Data["adoption"].(map[string]any); adoption["credential"] != "moved" || adoption["source_entry"] != "deleted" {
			t.Errorf("the recovered answer %v", first.Data)
		}
		// A finished add repeats its stored answer and sends nothing.
		reads, again := len(bus.reads), bus.add(contract.CodeUnchanged, args...)
		if !reflect.DeepEqual(again.Data, first.Data) || len(bus.adopts) != 2 || len(bus.reads) != reads {
			t.Errorf("repeat run: %v after %d seat.adopt requests", again.Data, len(bus.adopts))
		}
		bus.requireSeatDirClean()
	})

	// Risk (US3 scenario 4): adopting another conversation onto the seat returns
	// the first one's result, or re-points its checkpoint.
	t.Run("other-conversation-refused", func(t *testing.T) {
		bus, _, args := adoptFixture(t)
		bus.add(contract.CodeOK, args...)
		_, before := bus.checkpoint("desk")
		changed := slices.Clone(args)
		changed[7] = "c-another"
		reply := bus.add(contract.CodeStateConflict, changed...)
		if _, after := bus.checkpoint("desk"); !bytes.Equal(before, after) || reply.Data["adoption"] != nil || len(bus.adopts) != 1 ||
			reply.Data["path"] != platform.ToContractPath(filepath.Join(bus.local.SeatDir("desk"), "provision.json")) {
			t.Errorf("another conversation: data %v after %d seat.adopt requests", reply.Data, len(bus.adopts))
		}
	})

	// Risk (finding 10): a new-seat add begun before adoption existed cannot
	// resume, or a new-seat add starts writing the adoption members.
	t.Run("legacy-checkpoint", func(t *testing.T) {
		bus := seatAddFixture(t, "owner/name")
		interruptClone(t)
		bus.add(contract.CodeUnsafeLocation, seatDesk...)
		saved, raw := bus.checkpoint("desk")
		for _, member := range []string{"mode", "adopt_session", "provider_exited", "outcome", "seat_profile_created"} {
			if bytes.Contains(raw, []byte(`"`+member+`"`)) {
				t.Errorf("a new-seat checkpoint carries %s", member)
			}
		}
		provisionFault = func(string) error { return nil }
		bus.add(contract.CodeOK, seatDesk...)
		bus.requireSameIdentity(saved)
		if final := bus.writes[len(bus.writes)-1].body; final["if_conversation"] != saved.Conversation || final["workspace"] == nil {
			t.Errorf("the final seat.configure %v, want if_conversation naming the checkpoint's conversation", final)
		}
	})

	// Risk (FR-009, US3 scenario 5): a resumed add overwrites the conversation
	// another operator profile recorded on the seat meanwhile.
	t.Run("interleaved-profile-refused", func(t *testing.T) {
		const theirs = "c-another-profile"
		requireKept := func(t *testing.T, bus *seatBus, reply seatAddReply, command string) {
			t.Helper()
			requireCommand(t, reply, command)
			if bus.seat["conversation_ref"] != theirs {
				t.Errorf("the seat's conversation was replaced: %v", bus.seat)
			}
		}
		t.Run("new-read", func(t *testing.T) {
			bus := seatAddFixture(t, "owner/name")
			interruptClone(t)
			bus.add(contract.CodeUnsafeLocation, seatDesk...)
			provisionFault = func(string) error { return nil }
			bus.seat["conversation_ref"] = theirs
			requireKept(t, bus, bus.add(contract.CodeStateConflict, seatDesk...), bus.operator("agent-bus seat status --seat desk"))
			if slices.ContainsFunc(bus.writes, func(write seatWrite) bool { return write.body["workspace"] != nil }) {
				t.Error("the final write was sent after the read showed another conversation")
			}
		})
		// The other profile's write lands after the read: the final write's own check refuses.
		t.Run("new-write", func(t *testing.T) {
			bus := seatAddFixture(t, "owner/name")
			interruptClone(t)
			bus.add(contract.CodeUnsafeLocation, seatDesk...)
			provisionFault = func(string) error { return nil }
			bus.onWrite = func(_ int, body map[string]any) {
				if body["workspace"] != nil {
					bus.seat["conversation_ref"] = theirs
				}
			}
			reply := bus.add(contract.CodeStateConflict, seatDesk...)
			// The bus's refusal is forwarded as it came.
			if requireKept(t, bus, reply, "agent-bus seat status --seat desk"); reply.Data["reason"] != "conversation_changed" {
				t.Errorf("refusal data %v", reply.Data)
			}
		})
		t.Run("adoption", func(t *testing.T) {
			bus, _, args := adoptFixture(t)
			bus.adopt.before = func(int) { panic(http.ErrAbortHandler) } // Interrupted before the bus saw it.
			var out bytes.Buffer
			if exit := cli.MainWithHandlers(append([]string{"seat", "add", "--json"}, args...), nil, &out, &out, Handlers()); exit == 0 {
				t.Fatalf("an interrupted add was reported as success: %s", &out)
			}
			bus.adopt.before = nil
			bus.seat = map[string]any{"id": "desk", "state": "vacant", "hold_epoch": 0, "session_state": nil, "conversation_ref": theirs}
			requireKept(t, bus, bus.add(contract.CodeStateConflict, args...), bus.operator("agent-bus seat status --seat desk"))
			if len(bus.adopts) != 1 {
				t.Errorf("%d seat.adopt requests, want none after the read showed another conversation", len(bus.adopts))
			}
		})
	})

	// Risk: a wake file points at a conversation the seat never got.
	t.Run("wake-after-acceptance", func(t *testing.T) {
		bus, _, args := adoptFixture(t)
		wake := filepath.Join(bus.local.SeatDir("desk"), "wake.json")
		bus.adopt.before = func(int) {
			if _, err := os.Lstat(wake); !errors.Is(err, os.ErrNotExist) {
				t.Error("the wake file was published before seat.adopt was accepted")
			}
		}
		// The add is interrupted after acceptance, at the wake file: the step
		// records the move, and the rerun finishes without asking the bus again.
		bus.adopt.after = func(int) { maintenanceOK(t, os.Mkdir(wake, 0700)) }
		args = append(args, "--provider-exited")
		var out bytes.Buffer
		if exit := cli.MainWithHandlers(append([]string{"seat", "add", "--json"}, args...), nil, &out, &out, Handlers()); exit == 0 {
			t.Fatalf("an add that could not publish its wake file was reported as success: %s", &out)
		}
		if saved, _ := bus.checkpoint("desk"); saved.Step != "promoted" || saved.Outcome == nil || saved.Outcome.SourceEntry != "deleted" {
			t.Fatalf("the interrupted checkpoint: step %s, outcome %+v", saved.Step, saved.Outcome)
		}
		maintenanceOK(t, os.Remove(wake))
		reply := bus.add(contract.CodeOK, args...)
		if _, err := os.Lstat(wake); err != nil || len(bus.adopts) != 1 || reply.Data["adoption"].(map[string]any)["credential"] != "moved" {
			t.Errorf("after %d seat.adopt requests the wake file: %v; answer %v", len(bus.adopts), err, reply.Data)
		}
	})
}

// interruptClone stops a new-seat add after its workspace is renamed into place.
func interruptClone(t *testing.T) {
	t.Helper()
	provisionFault = func(step string) error {
		if step == "after_rename" {
			return errors.New("interrupted")
		}
		return nil
	}
	t.Cleanup(func() { provisionFault = func(string) error { return nil } })
}
