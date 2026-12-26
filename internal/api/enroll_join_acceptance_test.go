package api

import (
	"bytes"
	"context"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"github.com/kentonium3/agent-bus/internal/platform"
	"io"
	"net/http"
	"path/filepath"
	"strings"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"sync"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/storage"
)

func TestEnrollAdvanceOneJoinPerConversation(t *testing.T) {
	t.Run("a_lost_join_reply_does_not_duplicate_membership", func(t *testing.T) {
		f := newAttachAcceptance(t)
		f.publishRole(1, false)
		var once sync.Once
		f.intercept = func(w http.ResponseWriter, r *http.Request, record attachRequest) bool {
			drop := false
			if record.path == "/v1/session/join" {
				once.Do(func() { drop = true })
			}
			if drop {
				w.WriteHeader(http.StatusOK)
				_, _ = w.Write([]byte("{"))
				return true
			}
			return false
		}
		// D134: a call that names nothing joins nothing. The first call names its
		// project and role, and the retry repeats what was remembered.
		lost := runEnrollAdvance(t, f, attachConversation, "--project", wiringProject, "--role", attachRole)
		if lost.Code != contract.CodeOutcomeUnknown {
			t.Fatalf("lost join returned %s", lost)
		}
		shown := runEnrollAdvance(t, f, attachConversation)
		requireEnrollBoundary(t, shown, "acknowledgement")
		enrollFinishOne(t, f, shown)
	})
	t.Run("b_attach_resumes_pending_enrollment_without_unpinned_join", func(t *testing.T) {
		f := newAttachAcceptance(t)
		f.publishRole(1, false)
		shown := runFirstEnroll(t, f)
		requireEnrollBoundary(t, shown, "acknowledgement")
		before := requestCount(f)
		p := f.start()
		p.instructions(shown.Data.Intent.ID, shown.Data.Instructions.Digest)
		for _, r := range requestWindow(f, before) {
			if r.path == "/v1/session/join" && r.body.Pin == "" {
				t.Fatal("attach sent a competing unpinned join")
			}
		}
		p.stop()
		enrollFinishOne(t, f, shown)
	})
	t.Run("c_enrollment_adopts_attach_menu_without_competing_join", func(t *testing.T) {
		f := newAttachAcceptance(t)
		f.publishRole(1, false)
		p := f.start()
		menu := p.joinRead(1)
		if menu.data.Intent.State != "available" {
			t.Fatal("attach did not start at menu")
		}
		// The server has answered, but attach may not have saved its join yet.
		// Once a join is known, a missing role is asked for, not defaulted (D107).
		f.until("attach to save its join", func() bool {
			state, err := f.local.ReadConversation(attachConversation)
			return err == nil && state.Intent == menu.data.Intent.ID
		})
		requireEnrollBoundary(t, runFirstEnroll(t, f), "role")
		shown := runEnrollAdvance(t, f, attachConversation, "--role", "worker")
		requireEnrollBoundary(t, shown, "acknowledgement")
		p.instructions(shown.Data.Intent.ID, shown.Data.Instructions.Digest)
		p.stop()
		enrollFinishOne(t, f, shown)
	})
	t.Run("d_overlapping_attach_and_enrollment_share_one_join", func(t *testing.T) {
		f := newAttachAcceptance(t)
		f.publishRole(1, false)
		type arrival struct {
			answer        bool
			release, done chan struct{}
		}
		first, second := make(chan arrival, 2), make(chan arrival, 2)
		abort := make(chan struct{})
		defer close(abort)
		var mu sync.Mutex
		firstCount, pollCount, answerCount := 0, 0, 0
		enrollDispatchGate(t, f, func(w http.ResponseWriter, r *http.Request) {
			var a *arrival
			var stage chan arrival
			if r.URL.Path == "/v1/session/join" {
				raw, err := io.ReadAll(r.Body)
				if err != nil {
					t.Error(err)
					return
				}
				r.Body = io.NopCloser(bytes.NewReader(raw))
				var body struct {
					Pin     string `json:"from_intent"`
					Project string
				}
				if err := json.Unmarshal(raw, &body); err != nil {
					t.Error(err)
					return
				}
				mu.Lock()
				if body.Pin == "" && body.Project == "" && firstCount < 2 {
					firstCount++
					stage = first
				} else if body.Pin != "" && body.Project == "" && pollCount == 0 {
					pollCount++
					stage = second
				} else if body.Pin != "" && body.Project != "" && answerCount == 0 {
					answerCount++
					stage = second
				}
				mu.Unlock()
				if stage != nil {
					a = &arrival{answer: body.Project != "", release: make(chan struct{}), done: make(chan struct{})}
					defer close(a.done)
					stage <- *a
					select {
					case <-a.release:
					case <-abort:
						return
					case <-time.After(30 * time.Second):
						t.Error("join dispatch barrier timed out")
						return
					}
				}
			}
			f.record(w, r)
		})
		complete := make(chan enrollOutput, 1)
		go func() {
			complete <- runEnrollAdvance(t, f, attachConversation, "--project", wiringProject, "--role", "worker")
		}()
		p := f.start()
		receive := func(ch <-chan arrival, label string) arrival {
			t.Helper()
			select {
			case a := <-ch:
				return a
			case <-time.After(30 * time.Second):
				t.Fatalf("missing %s barrier arrival", label)
				return arrival{}
			}
		}
		one, two := receive(first, "first join"), receive(first, "second join")
		checkPending := func() {
			t.Helper()
			_, pending, sessions := enrollStoredCounts(t, f.wiringFixture)
			if pending != 1 || sessions != 0 {
				t.Fatalf("pending/sessions=%d/%d, want 1/0", pending, sessions)
			}
		}
		// Reverse arrival order, with completed dispatch observed before each check.
		close(two.release)
		enrollAwait(t, two.done, "second first-join dispatch")
		checkPending()
		close(one.release)
		enrollAwait(t, one.done, "first first-join dispatch")
		checkPending()
		one, two = receive(second, "pinned poll or menu answer"), receive(second, "menu answer or pinned poll")
		if one.answer == two.answer {
			t.Fatal("second barrier must pair attach's pinned poll with the menu answer")
		}
		if !one.answer {
			one, two = two, one
		}
		close(one.release)
		enrollAwait(t, one.done, "menu answer")
		checkPending()
		close(two.release)
		enrollAwait(t, two.done, "attach pinned poll")
		checkPending()
		var shown enrollOutput
		select {
		case shown = <-complete:
		case <-time.After(30 * time.Second):
			t.Fatal("enrollment did not finish after dispatch barriers")
		}
		requireEnrollBoundary(t, shown, "acknowledgement")
		p.instructions(shown.Data.Intent.ID, shown.Data.Instructions.Digest)
		p.stop()
		enrollFinishOne(t, f, shown)
	})

	t.Run("e_lost_acknowledgement_recovers_same_session_without_join", func(t *testing.T) {
		f := newAttachAcceptance(t)
		f.publishRole(1, false)
		shown := runFirstEnroll(t, f)
		requireEnrollBoundary(t, shown, "acknowledgement")
		var session string
		var once sync.Once
		f.intercept = func(w http.ResponseWriter, r *http.Request, record attachRequest) bool {
			drop := false
			if record.path == acknowledgePath {
				once.Do(func() { drop = true; session = record.data.Session.ID })
			}
			if drop {
				w.WriteHeader(http.StatusOK)
				_, _ = w.Write([]byte("{"))
				return true
			}
			return false
		}
		lost := runEnrollAdvance(t, f, attachConversation, "--digest", shown.Data.Instructions.Digest)
		if lost.Code != contract.CodeOutcomeUnknown || session == "" {
			t.Fatalf("acknowledgement was not committed then lost: %s", lost)
		}
		before := requestCount(f)
		recovered := runEnrollAdvance(t, f, attachConversation)
		requireEnrollBoundary(t, recovered, "channel")
		if recovered.Data.Session == nil || *recovered.Data.Session != session {
			t.Fatal("replay did not recover the committed session")
		}
		window := requestWindow(f, before)
		if len(window) < 1 || window[0].path != acknowledgePath || !window[0].replay {
			t.Fatal("retained acknowledgement was not replayed first")
		}
		for _, r := range window {
			if r.path == "/v1/session/join" {
				t.Fatal("recovery sent a join")
			}
		}
		enrollAssertOne(t, f)
		if enrollSessionHash(t, f, attachConversation) != enrollJoinHash(t, f) {
			t.Fatal("recovered session has a different bearer")
		}
	})

	for _, tc := range []struct {
		name      string
		different bool
	}{
		{"d2_late_same_hash_cannot_supersede_scoped_join", false},
		{"d3_different_hash_cannot_adopt_another_writer", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			// No listener: exercise the real membership owner through the HTTP handler.
			f := newWiringFixture(t)
			hash := wiringHash("example-prospective")
			var menu, scoped, late attachResult
			f.ok(f.post("session/join", wiringBase, "menu", map[string]any{"conversation_ref": attachConversation, "bearer_sha256": hash}), 200, &menu)
			f.ok(f.post("session/join", wiringBase, "answer", map[string]any{"conversation_ref": attachConversation, "bearer_sha256": hash, "project": wiringProject, "role": "worker", "from_intent": menu.Intent.ID, "workspace_ref": "example-workspace"}), 200, &scoped)
			if tc.different {
				hash = wiringHash("example-other-writer")
			}
			f.ok(f.post("session/join", wiringBase, "late", map[string]any{"conversation_ref": attachConversation, "bearer_sha256": hash, "workspace_ref": "example-workspace"}), 200, &late)
			want := scoped.Intent.ID
			if tc.different {
				if late.Intent.ID == want {
					t.Fatal("different writer adopted scoped intent")
				}
			} else if late.Intent.ID != want {
				t.Fatal("same writer superseded scoped intent")
			}
			intents, pending, sessions := enrollStoredCounts(t, f)
			wantIntents := 2
			if tc.different {
				wantIntents++
			}
			if intents != wantIntents || pending != 1 || sessions != 0 {
				t.Fatalf("intents/pending/sessions=%d/%d/%d", intents, pending, sessions)
			}
			attachMust(t, f.store.View(func(tx *storage.Tx) error {
				current, found, err := f.h.app.Membership.Intent(tx, wiringProject, want)
				if err == nil && (!found || (current.State == "superseded") != tc.different) {
					t.Error("scoped intent current state changed incorrectly")
				}
				return err
			}))
		})
	}
}

func enrollStoredCounts(t *testing.T, f wiringFixture) (int, int, int) {
	t.Helper()
	intents, pending, sessions := 0, 0, 0
	var ids []string
	attachMust(t, f.store.View(func(tx *storage.Tx) error {
		page, err := tx.InspectRecords("membership/join_intents", "", 100)
		if err != nil {
			return err
		}
		for _, r := range page.Items {
			_, conversation, _, err := f.h.app.Membership.ConversationOfIntent(tx, r.ID)
			if err != nil {
				return err
			}
			if conversation == attachConversation {
				ids = append(ids, r.ID)
			}
		}
		summary, err := f.h.app.Membership.Summary(tx)
		sessions = summary.Idle + summary.Working + summary.Gone + summary.Left + summary.Retired
		return err
	}))
	for _, id := range ids {
		reply := f.post("session/join", wiringBase, "inspect-"+id, map[string]any{"conversation_ref": attachConversation, "from_intent": id, "bearer_sha256": wiringHash("example-prospective")})
		var envelope struct{ Data attachResult }
		attachMust(t, json.Unmarshal(reply.Body.Bytes(), &envelope))
		intents++
		if envelope.Data.Intent.ID != id {
			continue
		}
		switch envelope.Data.Intent.State {
		case "available", "offered", "choosing_workspace", "awaiting_approval", "awaiting_acknowledgement":
			pending++
		}
	}
	return intents, pending, sessions
}

func enrollJoinHash(t *testing.T, f *attachAcceptance) string {
	t.Helper()
	hash := ""
	for _, r := range requestWindow(f, 0) {
		if r.path != "/v1/session/join" || r.body.Hash == "" {
			continue
		}
		if hash != "" && r.body.Hash != hash {
			t.Fatal("join writers used different prospective bearers")
		}
		hash = r.body.Hash
	}
	if hash == "" {
		t.Fatal("no prospective join hash recorded")
	}
	return hash
}

func enrollFinishOne(t *testing.T, f *attachAcceptance, shown enrollOutput) {
	t.Helper()
	joined := runEnrollAdvance(t, f, attachConversation, "--digest", shown.Data.Instructions.Digest)
	requireEnrollBoundary(t, joined, "channel")
	enrollAssertOne(t, f)
	if enrollSessionHash(t, f, attachConversation) != enrollJoinHash(t, f) {
		t.Fatal("membership bearer differs from shared prospective bearer")
	}
}

func enrollAssertOne(t *testing.T, f *attachAcceptance) {
	t.Helper()
	intents, pending, sessions := enrollStoredCounts(t, f.wiringFixture)
	if intents != 2 || pending != 0 || sessions != 1 {
		t.Fatalf("intents/pending/sessions=%d/%d/%d, want 2/0/1 (superseded menu and joined scoped intent)", intents, pending, sessions)
	}
}

// enrollAwait bounds channel barriers without introducing timing-based ordering.
func enrollAwait(t *testing.T, done <-chan struct{}, label string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()
	select {
	case <-done:
	case <-ctx.Done():
		t.Fatalf("timed out waiting for %s", label)
	}
}

// enrollDispatchGate wraps the existing recorder before dispatch: its intercept
// runs after commit and cannot itself enforce request arrival ordering.
func enrollDispatchGate(t *testing.T, f *attachAcceptance, gate http.HandlerFunc) {
	t.Helper()
	cert := testCertificate(t)
	_, address, _, _ := startServer(t, gate, cert)
	root := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: cert.Certificate[0]})
	cfg, err := f.local.ReadConfig()
	attachMust(t, err)
	cfg.Connect = &address
	cfg.ResponseTimeoutSeconds = 60
	attachMust(t, platform.WriteAtomic(cfg.TrustRootFile, root, 0600))
	attachMust(t, f.local.WriteConfig(cfg, root))
	f.storeSeed["trust_root_sha256"] = wiringHash(string(root))
	f.seedPending()
}

// enrollJoins counts the joins that the bus has stored.
func enrollJoins(t *testing.T, f *attachAcceptance) int {
	t.Helper()
	n := 0
	attachMust(t, f.store.View(func(tx *storage.Tx) error {
		page, err := tx.InspectRecords("membership/join_intents", "", 100)
		n = len(page.Items)
		return err
	}))
	return n
}

// enrollEntries counts the client's pending entries.
func enrollEntries(t *testing.T, f *attachAcceptance) int {
	t.Helper()
	raw, err := platform.ReadFile(filepath.Join(filepath.Dir(f.local.ConfigFile()), "bearers.json"))
	attachMust(t, err)
	var store struct{ Pending []json.RawMessage }
	attachMust(t, json.Unmarshal(raw, &store))
	return len(store.Pending)
}

// Risk (agent-bus#298, D117): the bus names another open join than the one
// that enrolment asks about, and every run repeats the same refusal. The join
// may be this client's, after a lost reply, or another client's: then it must
// never be continued, replaced or cancelled.
func TestEnrollAdvanceFollowsTheCurrentJoin(t *testing.T) {
	const joinPath = "/v1/session/join"
	roles := func(x *enrollHold) {
		x.publishRoles(1, core.RoleEntry{Role: "lead", Limit: 2, Capacity: 1, Instructions: "Lead text.", Grants: []string{"send", "observe"}},
			core.RoleEntry{Role: attachRole, Limit: 4, Capacity: 1, Instructions: "Worker text.", Grants: []string{"send", "observe"}})
	}
	// other is a join that another client of this agent makes, with its own credential.
	type other struct{ id, state, hash string }
	read := func(x *enrollHold, key string, body map[string]any) other {
		x.t.Helper()
		body["conversation_ref"] = attachConversation
		var reply struct{ Data attachResult }
		attachMust(x.t, json.Unmarshal(x.post("session/join", wiringBase, key, body).Body.Bytes(), &reply))
		return other{reply.Data.Intent.ID, reply.Data.Intent.State, body["bearer_sha256"].(string)}
	}
	// lostJoin lets this client's join expire, and leaves a new one open on
	// the bus after a lost reply. With another scope, the new join has a new
	// credential.
	lostJoin := func(x *enrollHold, scope ...string) {
		x.t.Helper()
		x.clock.step.Add(61)
		attachMust(x.t, x.h.app.Sweeper.Sweep(x.clock.Now()))
		x.lose = joinPath
		if code := x.command(append([]string{"session", "join", "--conversation", attachConversation}, scope...)...); code != contract.CodeOutcomeUnknown {
			x.t.Fatalf("the join whose reply is lost returned %s", code)
		}
	}
	lostRejoin := func(x *enrollHold) {
		x.t.Helper()
		roles(x)
		requireEnrollBoundary(x.t, runEnrollAdvance(x.t, x.attachAcceptance, attachConversation, "--project", wiringProject, "--role", attachRole), "acknowledgement")
		lostJoin(x, "--project", wiringProject, "--role", attachRole)
	}
	lead := core.RoleEntry{Role: "lead", Limit: 2, Capacity: 1, Instructions: "Lead text.", Grants: []string{"send", "observe"}}
	// firstClone maps another clone as the project's first, so this client's
	// clone stops in the workspace step.
	firstClone := func(x *enrollHold) { x.wiringFixture.join("example-first-clone", "example-first-workspace") }
	// lostChoice leaves the role that this client chose from the menu open on the bus after a lost reply.
	lostChoice := func(x *enrollHold) {
		x.t.Helper()
		x.publishRoles(1, lead)
		requireEnrollBoundary(x.t, runFirstEnroll(x.t, x.attachAcceptance), "role")
		x.lose, x.pass = joinPath, 1
		if got := runEnrollAdvance(x.t, x.attachAcceptance, attachConversation, "--role", "lead"); got.Code != contract.CodeOutcomeUnknown {
			x.t.Fatalf("the role choice whose reply is lost returned %s", got)
		}
	}
	// theirs makes another client's join current, in the given open state.
	theirs := func(state string) func(*enrollHold) *other {
		return func(x *enrollHold) *other {
			x.t.Helper()
			firstClone(x)
			role := lead
			role.NeedsApproval = state == "awaiting_approval"
			x.publishRoles(1, role, core.RoleEntry{Role: attachRole, Limit: 4, Capacity: 1, Instructions: "Worker text.", Grants: []string{"send", "observe"}})
			requireEnrollBoundary(x.t, runEnrollAdvance(x.t, x.attachAcceptance, attachConversation, "--role", attachRole), "workspace")
			body := map[string]any{"bearer_sha256": wiringHash("example-other-client")}
			if state != "available" && state != "offered" {
				body["project"], body["role"] = wiringProject, "lead"
			}
			if state != "choosing_workspace" {
				body["workspace_ref"] = "example-first-workspace"
			}
			x.clock.step.Add(1)
			made := read(x, "enroll-other-client", body)
			if state == "offered" {
				attachMust(x.t, x.store.View(func(tx *storage.Tx) error {
					waiting, err := x.h.app.Membership.Waiting(tx, wiringProject)
					if err != nil || len(waiting) != 1 {
						return fmt.Errorf("%d agents wait for an offer: %w", len(waiting), err)
					}
					body = map[string]any{"selection": waiting[0].Handle, "project": wiringProject, "role": "lead"}
					return nil
				}))
				x.ok(x.post("session/offer", wiringOperator, "enroll-other-offer", body), 200, nil)
				made.state = state
			}
			if made.state != state {
				x.t.Fatalf("the other client's join is %s, want %s", made.state, state)
			}
			return &made
		}
	}
	// replaced lets another client replace the join after the bus named it and before the check.
	replaced := func(x *enrollHold) *other {
		var made other
		pinned := 0
		x.before = func(r *http.Request) {
			raw, _ := io.ReadAll(r.Body)
			r.Body = io.NopCloser(bytes.NewReader(raw))
			var body struct {
				Pin string `json:"from_intent"`
			}
			// The first pinned read asks about this client's older join. The second one is the check.
			if r.URL.Path != joinPath || json.Unmarshal(raw, &body) != nil || body.Pin == "" {
				return
			}
			if pinned++; pinned == 2 {
				// Without a scope it replaces a join of any role; with the same role the bus would refuse it.
				x.clock.step.Add(1)
				made = read(x, "enroll-other-client", map[string]any{"bearer_sha256": wiringHash("example-other-client")})
			}
		}
		return &made
	}
	for _, tc := range []struct {
		name     string
		setup    func(*enrollHold) *other
		boundary string // empty: the first refusal stays
		role     string
	}{
		{"a rejoin whose reply was lost", func(x *enrollHold) *other { lostRejoin(x); return nil }, "acknowledgement", attachRole},
		{"a role choice whose reply was lost", func(x *enrollHold) *other { lostChoice(x); return nil }, "acknowledgement", "lead"},
		{"a join in the workspace step", func(x *enrollHold) *other { firstClone(x); lostChoice(x); return nil }, "workspace", "lead"},
		// A lost join with another scope has a new credential, which only its own entry holds.
		{"a lost join without a role, with a new credential", func(x *enrollHold) *other {
			x.publishRoles(1, lead)
			x.command("session", "join", "--conversation", attachConversation, "--project", wiringProject, "--role", "lead")
			lostJoin(x)
			return nil
		}, "project", ""}, // D134: nothing named and nothing remembered, so the run asks for the project.
		{"a lost join for another role, with a new credential", func(x *enrollHold) *other {
			roles(x)
			x.command("session", "join", "--conversation", attachConversation, "--project", wiringProject, "--role", attachRole)
			lostJoin(x, "--project", wiringProject, "--role", "lead")
			return nil
		}, "acknowledgement", "lead"},
		// The newest unanswered join isn't the current one: its scope differs.
		{"a lost rejoin, and then a join for another role that never arrived", func(x *enrollHold) *other {
			lostRejoin(x)
			x.hold = joinPath
			if code := x.command("session", "join", "--conversation", attachConversation, "--project", wiringProject, "--role", "lead"); code != contract.CodeOutcomeUnknown {
				x.t.Fatalf("the join that never arrives returned %s", code)
			}
			return nil
		}, "acknowledgement", attachRole},
		// This client's own join waits in the workspace step, where a plain read is refused.
		{"this client's join in the workspace step", func(x *enrollHold) *other {
			firstClone(x)
			roles(x)
			requireEnrollBoundary(x.t, runEnrollAdvance(x.t, x.attachAcceptance, attachConversation, "--role", attachRole), "workspace")
			return nil
		}, "workspace", attachRole},
		{"another client's menu", theirs("available"), "", ""},
		{"another client's offer", theirs("offered"), "", ""},
		{"another client's join in the workspace step", theirs("choosing_workspace"), "", ""},
		{"another client's join that waits for approval", theirs("awaiting_approval"), "", ""},
		{"another client's join that waits for acknowledgement", theirs("awaiting_acknowledgement"), "", ""},
		{"the join was replaced between the refusal and the check", func(x *enrollHold) *other { lostRejoin(x); return replaced(x) }, "", ""},
		{"the join was replaced before the check in the workspace step", func(x *enrollHold) *other { firstClone(x); lostChoice(x); return replaced(x) }, "", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			x := newEnrollHold(t)
			made := tc.setup(x)
			joins, before := enrollJoins(t, x.attachAcceptance), requestCount(x.attachAcceptance)
			entries, unanswered := enrollEntries(t, x.attachAcceptance), len(enrollRecords(t, "session.join"))
			got := runEnrollAdvance(t, x.attachAcceptance, attachConversation)
			window := requestWindow(x.attachAcceptance, before)
			if len(window) == 0 || window[0].path != joinPath || window[0].code != contract.CodeChoiceRequired {
				t.Fatalf("the first read was not refused with choice_required (%d requests)", len(window))
			}
			named := window[0].data.Intent.ID
			if x.before != nil && made.id != "" {
				joins++ // the other client's join, made during the run
			}
			if tc.boundary == "" {
				// A join in another scope than the remembered one gets D107's refusal.
				want := contract.CodeChoiceRequired
				if made != nil && made.state != "available" && x.before == nil {
					want = contract.CodeStateConflict
				}
				// It never offers to cancel a join that isn't known to be ours.
				cancels := strings.Contains(got.stdout, "session cancel --intent "+named)
				if got.Code != want || want == contract.CodeStateConflict && cancels || want == contract.CodeChoiceRequired && !strings.Contains(got.stdout, named) {
					t.Fatalf("the run did not return the first refusal: %s", got)
				}
			} else {
				requireEnrollBoundary(t, got, tc.boundary)
				if scope := got.Data.Intent.Scope; got.Data.Intent.ID != named || (scope == nil) != (tc.role == "") || scope != nil && scope.Role != tc.role {
					t.Fatalf("the run did not continue the join that the bus named, for role %q: %s", tc.role, got)
				}
				state, err := x.local.ReadConversation(attachConversation)
				if err != nil || state.Intent != got.Data.Intent.ID {
					t.Fatalf("the client's entry doesn't name the join that the bus returned: %v", err)
				}
			}
			// NFR-004: one request more. It is pinned to the join that the bus named, so it can't start one.
			// A join in another scope than the remembered one isn't checked at all (D107).
			if got.Code == contract.CodeStateConflict && len(window) != 1 ||
				got.Code != contract.CodeStateConflict && (len(window) != 2 || window[1].path != joinPath || window[1].body.Pin != named) {
				t.Fatalf("the run sent %d requests, want the read and one check that is pinned to the current join", len(window))
			}
			if after := enrollJoins(t, x.attachAcceptance); after != joins {
				t.Fatalf("the bus has %d joins after the run, want %d: the run created or replaced one", after, joins)
			}
			if made != nil {
				now := read(x, "enroll-other-state", map[string]any{"from_intent": made.id, "bearer_sha256": made.hash})
				if after := enrollEntries(t, x.attachAcceptance); unanswered == 0 && after != entries {
					t.Fatalf("the client has %d entries after the refused check, want %d", after, entries)
				}
				if made.id == "" || now.id != made.id || now.state != made.state {
					t.Fatalf("the other client's join was %s and is %s, or another join is current", made.state, now.state)
				}
			}
		})
	}

	// Risk (D107, D117): the lost join is for another role than the one that the
	// agent named last, and the run continues it without being asked.
	t.Run("a lost join for another role than the named one", func(t *testing.T) {
		x := newEnrollHold(t)
		roles(x)
		requireEnrollBoundary(t, runEnrollAdvance(t, x.attachAcceptance, attachConversation, "--role", attachRole), "acknowledgement")
		lostJoin(x, "--project", wiringProject, "--role", "lead")
		before := requestCount(x.attachAcceptance)
		got := runEnrollAdvance(t, x.attachAcceptance, attachConversation)
		if n := requestCount(x.attachAcceptance) - before; got.Code != contract.CodeStateConflict || len(got.Data.Choices) == 0 || n != 1 {
			t.Fatalf("the run sent %d requests and ended with %s, want the read and a refusal with choices", n, got)
		}
		requireEnrollBoundary(t, runBusCommand(t, x.attachAcceptance, *got.Data.Choices[0].Command), "acknowledgement")
	})

	// The same, but the lost join never reached the bus: the older join is still
	// current, and naming the other role must not continue or replace it.
	t.Run("a join for another role that never arrived", func(t *testing.T) {
		x := newEnrollHold(t)
		roles(x)
		requireEnrollBoundary(t, runEnrollAdvance(t, x.attachAcceptance, attachConversation, "--role", attachRole), "acknowledgement")
		x.hold = joinPath
		x.command("session", "join", "--conversation", attachConversation, "--project", wiringProject, "--role", "lead")
		x.hold = ""
		joins := enrollJoins(t, x.attachAcceptance)
		got := runEnrollAdvance(t, x.attachAcceptance, attachConversation, "--role", "lead")
		if got.Code != contract.CodeStateConflict || len(got.Data.Choices) != 2 || !strings.HasSuffix(*got.Data.Choices[0].Command, " --role "+attachRole) || enrollJoins(t, x.attachAcceptance) != joins {
			t.Fatalf("naming the other role did not end with the older join's choices: %s", got)
		}
		requireEnrollBoundary(t, runBusCommand(t, x.attachAcceptance, *got.Data.Choices[0].Command), "acknowledgement")
	})

	// Risk (D107, D117): the replies to two joins for different roles are lost,
	// so no intent is saved. The run sends the older entry's role instead of the
	// named one, and replaces the join that the agent asked for last.
	t.Run("two lost joins for different roles", func(t *testing.T) {
		x := newEnrollHold(t)
		roles(x)
		for _, role := range []string{attachRole, "lead"} {
			x.clock.step.Add(1)
			x.lose = joinPath
			x.command("session", "join", "--conversation", attachConversation, "--project", wiringProject, "--role", role)
		}
		joins, before := enrollJoins(t, x.attachAcceptance), requestCount(x.attachAcceptance)
		got := runEnrollAdvance(t, x.attachAcceptance, attachConversation, "--role", "lead")
		for _, r := range requestWindow(x.attachAcceptance, before) {
			if r.path == joinPath && r.body.Role == attachRole {
				t.Fatalf("the run that named lead sent a join as %s: %s", attachRole, got)
			}
		}
		requireEnrollBoundary(t, got, "acknowledgement")
		if after := enrollJoins(t, x.attachAcceptance); after != joins {
			t.Fatalf("the bus has %d joins, want %d: the run replaced the lost join", after, joins)
		}
	})

	// Risk (D107): the agent named another project last. The guard compares only
	// the role that this run names, and the lost join goes out in its own project.
	t.Run("a lost join outside the last named project", func(t *testing.T) {
		x := newEnrollHold(t)
		roles(x)
		for _, role := range []string{attachRole, "lead"} {
			x.clock.step.Add(1)
			x.lose = joinPath
			x.command("session", "join", "--conversation", attachConversation, "--project", wiringProject, "--role", role)
		}
		runEnrollAdvance(t, x.attachAcceptance, attachConversation, "--project", "example-other")
		before := requestCount(x.attachAcceptance)
		got := runEnrollAdvance(t, x.attachAcceptance, attachConversation, "--role", "lead")
		if n := requestCount(x.attachAcceptance) - before; got.Code != contract.CodeStateConflict || len(got.Data.Choices) != 2 || n != 0 {
			t.Fatalf("the run sent %d requests, want the guard's refusal and none: %s", n, got)
		}
	})

	// Risk (D117): a run that names only the project doesn't find the lost join
	// there, and offers only the join in the other project.
	t.Run("a lost join in the only named project", func(t *testing.T) {
		x := newEnrollHold(t)
		roles(x)
		x.hold = joinPath
		x.command("session", "join", "--conversation", attachConversation, "--project", "example-other", "--role", attachRole)
		x.clock.step.Add(1)
		x.hold, x.lose = "", joinPath
		x.command("session", "join", "--conversation", attachConversation, "--project", wiringProject, "--role", attachRole)
		x.clock.step.Add(1)
		x.lose = joinPath
		x.command("session", "join", "--conversation", attachConversation, "--project", wiringProject, "--role", "lead")
		got := runEnrollAdvance(t, x.attachAcceptance, attachConversation, "--project", wiringProject)
		requireEnrollBoundary(t, got, "acknowledgement")
		if got.Data.Instructions.Role != "lead" {
			t.Fatalf("the run did not send the newest lost join: %s", got)
		}
	})

	// The longest run: the current join is this client's menu, and the agent
	// already has the digest of the role that enrolment then chooses.
	t.Run("a run that follows a menu stays within 5 requests", func(t *testing.T) {
		x := newEnrollHold(t)
		x.publishRoles(1, lead)
		requireEnrollBoundary(t, runFirstEnroll(t, x.attachAcceptance), "role")
		x.clock.step.Add(1801) // a menu lasts 30 minutes
		attachMust(t, x.h.app.Sweeper.Sweep(x.clock.Now()))
		digest := x.publishText(2, "Text one.", false)
		x.lose = joinPath
		if code := x.command("session", "join", "--conversation", attachConversation); code != contract.CodeOutcomeUnknown {
			t.Fatalf("the new menu whose reply is lost returned %s", code)
		}
		before := requestCount(x.attachAcceptance)
		requireEnrollBoundary(t, runEnrollAdvance(t, x.attachAcceptance, attachConversation, "--role", attachRole, "--digest", digest), "channel")
		if n := requestCount(x.attachAcceptance) - before; n != 5 {
			t.Fatalf("the run sent %d requests, want 5: two reads, the menu answer, the acknowledgement and the session read", n)
		}
	})

	// Risk: a refusal of the check that says nothing about the join, like busy,
	// is hidden behind the older refusal, and the agent doesn't retry.
	t.Run("the check is refused with busy", func(t *testing.T) {
		x := newEnrollHold(t)
		lostRejoin(x)
		pinned := 0
		x.intercept = func(w http.ResponseWriter, _ *http.Request, record attachRequest) bool {
			if record.path != joinPath || record.body.Pin == "" {
				return false
			}
			if pinned++; pinned != 2 {
				return false
			}
			refusal := &contract.Refusal{Code: contract.CodeBusy, RetryAfter: 1}
			w.Header().Set("Content-Type", "application/json")
			w.Header().Set("Retry-After", "1")
			w.WriteHeader(contract.HTTPStatus(refusal.Code, 0))
			_, _ = w.Write(contract.RefusalEnvelope("session.join", refusal))
			return true
		}
		if got := runEnrollAdvance(t, x.attachAcceptance, attachConversation); got.Code != contract.CodeBusy || pinned != 2 {
			t.Fatalf("the run did not return the check's own refusal (%d pinned reads): %s", pinned, got)
		}
	})

	// Risk: while this client's join waits in the workspace step, another
	// client opens a join. A workspace request that doesn't name our join
	// starts a new one, which replaces theirs.
	t.Run("another client's join opens during the wait for the workspace", func(t *testing.T) {
		x := newEnrollHold(t)
		firstClone(x)
		roles(x)
		var made other
		sleep := func(ctx context.Context, _ time.Duration) error {
			if x.clock.step.Add(1); made.id == "" {
				made = read(x, "enroll-other-client", map[string]any{"project": wiringProject, "role": "lead",
					"workspace_ref": "example-first-workspace", "bearer_sha256": wiringHash("example-other-client")})
			}
			return ctx.Err()
		}
		got := runEnrollAdvanceWithSleeper(t, x.attachAcceptance, attachConversation, sleep, "--role", attachRole, "--wait", "2")
		joins := enrollJoins(t, x.attachAcceptance)
		now := read(x, "enroll-other-state", map[string]any{"from_intent": made.id, "bearer_sha256": made.hash})
		if made.id == "" || now.id != made.id || now.state != made.state || got.Code == contract.CodeOK {
			t.Fatalf("the other client's join was %s and is %s, or another join is current: %s", made.state, now.state, got)
		}
		// The menu, this client's join and the other client's, besides the first clone's.
		if joins != 4 {
			t.Fatalf("the bus has %d joins, want 4: the run started one", joins)
		}
	})

	// Risk: the operator approves the clone while the run waits. The join moves
	// on, the bus refuses the workspace choice, and the run ends in that refusal
	// instead of the new step.
	t.Run("the operator approves the clone during the wait", func(t *testing.T) {
		x := newEnrollHold(t)
		firstClone(x)
		roles(x)
		approved, before := false, 0
		sleep := func(ctx context.Context, _ time.Duration) error {
			if x.clock.step.Add(1); !approved {
				state, err := x.local.ReadConversation(attachConversation)
				attachMust(t, err)
				x.approveWorkspace(core.IntentView{ID: state.Intent})
				approved, before = true, requestCount(x.attachAcceptance)
			}
			return ctx.Err()
		}
		requireEnrollBoundary(t, runEnrollAdvanceWithSleeper(t, x.attachAcceptance, attachConversation, sleep, "--role", attachRole, "--wait", "5"), "acknowledgement")
		// The refused workspace poll, and one read of the same join without the choice.
		if window := requestWindow(x.attachAcceptance, before); len(window) != 2 || window[1].body.Pin != window[0].body.Pin {
			t.Fatalf("the run sent %d requests after the approval, want the refused poll and one read of the same join", len(window))
		}
	})

	// The check itself can be lost. The bus may have carried it out, so the
	// run doesn't repeat the older refusal, and the next run follows the join.
	t.Run("the reply to the check is lost", func(t *testing.T) {
		x := newEnrollHold(t)
		lostRejoin(x)
		joins := enrollJoins(t, x.attachAcceptance)
		x.lose, x.pass = joinPath, 1
		lost := runEnrollAdvance(t, x.attachAcceptance, attachConversation)
		if lost.Code != contract.CodeOutcomeUnknown || lost.NextStep == nil || lost.NextStep.Command != "agent-bus enroll advance --conversation "+attachConversation+" --project "+wiringProject+" --role "+attachRole {
			t.Fatalf("the run whose check is lost did not name itself as the way on: %s", lost)
		}
		requireEnrollBoundary(t, runEnrollAdvance(t, x.attachAcceptance, attachConversation), "acknowledgement")
		if after := enrollJoins(t, x.attachAcceptance); after != joins {
			t.Fatalf("the bus has %d joins, want %d", after, joins)
		}
	})
}
