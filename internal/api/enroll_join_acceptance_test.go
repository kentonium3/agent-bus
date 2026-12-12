package api

import (
	"bytes"
	"context"
	"encoding/json"
	"encoding/pem"
	"github.com/kentonium3/agent-bus/internal/platform"
	"io"
	"net/http"

	"github.com/kentonium3/agent-bus/internal/contract"
	"sync"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/storage"
)

func TestEnrollAdvanceOneJoinPerConversation(t *testing.T) {
	t.Run("a_lost_join_reply_does_not_duplicate_membership", func(t *testing.T) {
		f := newAttachAcceptance(t)
		f.publishRole(1, 4, false)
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
		lost := runEnrollAdvance(t, f, attachConversation)
		if lost.Code != contract.CodeOutcomeUnknown {
			t.Fatalf("lost join returned %s", lost)
		}
		shown := runEnrollAdvance(t, f, attachConversation)
		requireEnrollBoundary(t, shown, "acknowledgement")
		enrollFinishOne(t, f, shown)
	})
	t.Run("b_attach_resumes_pending_enrollment_without_unpinned_join", func(t *testing.T) {
		f := newAttachAcceptance(t)
		f.publishRole(1, 4, false)
		shown := runEnrollAdvance(t, f, attachConversation)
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
		f.publishRole(1, 4, false)
		p := f.start()
		menu := p.joinRead(1)
		if menu.data.Intent.State != "available" {
			t.Fatal("attach did not start at menu")
		}
		shown := runEnrollAdvance(t, f, attachConversation)
		requireEnrollBoundary(t, shown, "acknowledgement")
		p.instructions(shown.Data.Intent.ID, shown.Data.Instructions.Digest)
		p.stop()
		enrollFinishOne(t, f, shown)
	})
	t.Run("d_overlapping_attach_and_enrollment_share_one_join", func(t *testing.T) {
		f := newAttachAcceptance(t)
		f.publishRole(1, 4, false)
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
		f.publishRole(1, 4, false)
		shown := runEnrollAdvance(t, f, attachConversation)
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
