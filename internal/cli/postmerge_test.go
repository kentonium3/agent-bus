package cli

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/platform"
)

func TestDelayedJoinKeepsOtherCandidate(t *testing.T) {
	other := "j-" + strings.Repeat("3", 26)
	var f tlsFixture
	f = wpFake(t, func(*http.Request) (int, []byte) {
		// The other candidate is stored while the join waits for its reply. Its
		// reply says nothing about an entry stored after the request (D117).
		if err := f.local.updateBearers(func(st *bearerStore) error {
			st.Pending = append(st.Pending, pendingEntry{Attempt: "otherjoin", Kind: "session", Intent: &other,
				ConversationRef: optionalString(wpConversation), Scope: &JoinScope{Project: "project", Role: "other"}, Bearer: "example-pending"})
			return nil
		}); err != nil {
			t.Error(err)
		}
		return 200, wpOK("session.join", wpJoinResult("awaiting_acknowledgement", nil, nil, nil))
	})
	wpSetBase(t, f.local, false)
	reply, err := NewClient(f.local, nil).Join(t.Context(), wpConversation, nil)
	st, loadErr := f.local.loadBearers()
	if err != nil || reply.Code != contract.CodeOK || loadErr != nil || st.pending("otherjoin") == nil {
		t.Fatal("delayed join discarded another intent's credential")
	}
}

func TestRegistrationReplayPreservesNewBase(t *testing.T) {
	for _, changed := range []bool{false, true} {
		t.Run(map[bool]string{false: "predecessor", true: "replacement"}[changed], func(t *testing.T) {
			requests := 0
			f := wpFake(t, func(*http.Request) (int, []byte) {
				requests++
				if requests == 1 {
					return 0, nil
				}
				return 201, wpOK("identity.register", map[string]any{
					"agent": core.AgentView{ID: wpAgent, CapabilitiesDeclared: []string{}},
					"base":  map[string]any{"id": wpBase, "audience": map[string]string{"origin": "example", "hat": "example"}},
				})
			})
			wpSetBase(t, f.local, false)
			path := filepath.Join(t.TempDir(), "registration")
			if err := platform.WriteAtomic(path, []byte(strings.Repeat("R", 43)), 0600); err != nil {
				t.Fatal(err)
			}
			if err := platform.CheckOwnerOnly(path); err != nil {
				t.Fatal("registration fixture is not owner-only")
			}
			exit, raw, _ := wpMain(t, "", "identity", "register", "--registration-secret-file", path, "--provider", "example", "--model", "example")
			a := wpAttempt(t, f.local, raw)
			if exit != 3 {
				t.Fatal("registration did not retain the attempt")
			}
			if changed {
				if err := f.local.updateBearers(func(st *bearerStore) error {
					st.Base.Bearer = "example-replacement"
					return nil
				}); err != nil {
					t.Fatal(err)
				}
			}
			reply, err := NewClient(f.local, nil).ReplayAttempt(t.Context(), a.Ref)
			st, loadErr := f.local.loadBearers()
			if err != nil || loadErr != nil || st.Base == nil {
				t.Fatal("failed to reconcile registration")
			}
			if changed && (reply.Code != contract.CodeOutcomeUnknown || st.Base.Bearer != "example-replacement" || st.pending(a.Ref) == nil) {
				t.Fatal("old receipt displaced the replacement credential")
			}
			if !changed && (reply.Code != contract.CodeOK || st.Base.Bearer == "example-base") {
				t.Fatal("old receipt could not replace its original predecessor")
			}
		})
	}
}

func TestAcknowledgeRejectsWrongConversationBeforeSend(t *testing.T) {
	requests := 0
	f := wpFake(t, func(*http.Request) (int, []byte) {
		requests++
		if requests == 1 {
			return 200, wpOK("session.join", wpJoinResult("awaiting_acknowledgement", nil, nil, nil))
		}
		return 200, wpOK("governance.acknowledge", wpAckResult(wpSessionView(wpSession, "idle")))
	})
	wpSetBase(t, f.local, false)
	c := NewClient(f.local, nil)
	if reply, err := c.Join(t.Context(), wpConversation, nil); err != nil || reply.Code != contract.CodeOK {
		t.Fatal("could not seed pending intent")
	}
	_, err := c.Acknowledge(t.Context(), "other-conversation", wpIntent, "example", nil)
	if err == nil || requests != 1 {
		t.Fatal("wrong conversation reached transport")
	}
	if reply, err := c.Acknowledge(t.Context(), wpConversation, wpIntent, "example", nil); err != nil || reply.Code != contract.CodeOK || requests != 2 {
		t.Fatal("matching acknowledgement did not promote")
	}
}

func TestDiscardWaitsForAttemptSend(t *testing.T) {
	sending, release, started := make(chan struct{}), make(chan struct{}), make(chan struct{})
	f := wpFake(t, func(*http.Request) (int, []byte) {
		close(sending)
		<-release
		return 0, nil
	})
	wpSetBase(t, f.local, false)
	c := NewClient(f.local, nil)
	sent, discarded := make(chan error, 1), make(chan error, 1)
	go func() {
		reply, err := c.Join(t.Context(), wpConversation, nil)
		if err == nil && reply.Code != contract.CodeOutcomeUnknown {
			err = errors.New("send did not retain uncertain result")
		}
		sent <- err
	}()
	<-sending
	a := wpSingleAttempt(t, f.local)
	go func() {
		close(started)
		_, err := c.replay(t.Context(), a.Ref, command{}, true, nil, sessionEntry{})
		discarded <- err
	}()
	<-started
	early := false
	select {
	case <-discarded:
		early = true
	case <-time.After(100 * time.Millisecond):
	}
	close(release)
	if err := <-sent; err != nil {
		t.Error(err)
	}
	if early {
		t.Error("discard finished while the attempt was being transmitted")
	} else if err := <-discarded; err != nil {
		t.Error(err)
	}
	st, err := f.local.loadBearers()
	if _, readErr := f.local.readAttempt(a.Ref); !errors.Is(readErr, os.ErrNotExist) || err != nil || st.pending(a.Ref) != nil {
		t.Fatal("discarded attempt or prospective credential remains")
	}
}

func TestJoinedReceiptRequiresMatchingSession(t *testing.T) {
	for _, kind := range []string{"null", "wrong-scope", "wrong-agent"} {
		t.Run(kind, func(t *testing.T) {
			view := wpSessionView(wpSession, "idle")
			switch kind {
			case "wrong-scope":
				view.Role = "other"
			case "wrong-agent":
				view.Agent = "a-" + strings.Repeat("5", 26)
			}
			var session *core.SessionView
			if kind != "null" {
				session = &view
			}
			f := wpFake(t, func(*http.Request) (int, []byte) {
				return 200, wpOK("session.join", wpJoinResult("joined", nil, session, nil))
			})
			wpSetBase(t, f.local, false)
			reply, err := NewClient(f.local, nil).Join(t.Context(), wpConversation, &JoinScope{Project: "project", Role: "worker"})
			st, loadErr := f.local.loadBearers()
			if err != nil || reply.Code != contract.CodeOutcomeUnknown || len(reply.Attempt) == 0 || loadErr != nil || len(st.Pending) != 1 || len(st.Sessions) != 0 {
				t.Fatal("unusable join receipt settled")
			}
		})
	}
}

func TestWriteEnvelopeRejectsForbiddenMembers(t *testing.T) {
	for _, member := range []string{`"unexpected":true`, `"replayed":false`} {
		t.Run(member, func(t *testing.T) {
			f := wpFake(t, func(*http.Request) (int, []byte) {
				raw := wpOK("session.refresh", map[string]any{"session": wpSessionView(wpSession, "idle"), "expiry": wpExpiry})
				return 200, append(bytes.TrimSpace(raw)[:len(bytes.TrimSpace(raw))-1], []byte(","+member+"}")...)
			})
			reply, err := NewClient(f.local, nil).Call(t.Context(), Request{Operation: "session.refresh", Conversation: wpConversation, Body: json.RawMessage(`{"schema_version":1}`)})
			if err != nil || reply.Code != contract.CodeOutcomeUnknown || len(reply.Attempt) == 0 {
				t.Fatal("forbidden envelope settled")
			}
		})
	}
}

func TestKeyedEmptyRootNeverDials(t *testing.T) {
	requests := 0
	wpFake(t, func(*http.Request) (int, []byte) {
		requests++
		return 0, nil
	})
	exit, raw, _ := wpMain(t, "", "session", "refresh", "--conversation", wpConversation, "--root=")
	if exit != 2 || !bytes.Contains(raw, []byte(`"code":"root_not_found"`)) || requests != 0 {
		t.Fatal("explicit empty root fell back to the configured bus")
	}
}

func TestConfirmRemoveRejectsUnknownEffect(t *testing.T) {
	for _, effect := range []removeEffect{
		{"unknown", wpSession, "will_apply"}, {"access", "invalid", "will_apply"}, {"addressed_mail", wpSession, "will_apply"},
	} {
		var output bytes.Buffer
		run := writeRun{stderr: &output}
		body := make(map[string]json.RawMessage)
		view := removeView{Effects: []removeEffect{effect}, Digest: "example"}
		view.Session.ID = wpSession
		if err := run.confirmRemove(body, view, true); err == nil || body["expected_effects_sha256"] != nil {
			t.Error("confirmed an unrecognized removal effect")
		}
	}
}

func TestReplayUnchangedSettles(t *testing.T) {
	requests := 0
	f := wpFake(t, func(*http.Request) (int, []byte) {
		requests++
		if requests == 1 {
			return 0, nil
		}
		return 200, contract.Envelope("session.refresh", contract.Result{Code: contract.CodeUnchanged, Replayed: true,
			Data: map[string]any{"session": wpSessionView(wpSession, "idle"), "expiry": wpExpiry}})
	})
	c := NewClient(f.local, nil)
	if reply, err := c.Call(t.Context(), Request{Operation: "session.refresh", Conversation: wpConversation, Body: json.RawMessage(`{"schema_version":1}`)}); err != nil || reply.Code != contract.CodeOutcomeUnknown {
		t.Fatal("first write did not retain attempt")
	}
	a := wpSingleAttempt(t, f.local)
	reply, err := c.ReplayAttempt(t.Context(), a.Ref)
	_, readErr := f.local.readAttempt(a.Ref)
	if err != nil || reply.Code != contract.CodeUnchanged || reply.Command != "" || !bytes.Contains(reply.Raw, []byte(`"next_step":null`)) || !errors.Is(readErr, os.ErrNotExist) {
		t.Fatal("replayed unchanged did not settle as a success")
	}
}

func TestReplayUnchangedJoinPromotesBeforeSettling(t *testing.T) {
	for _, state := range []string{"pending", "mismatching", "already promoted"} {
		t.Run(state, func(t *testing.T) {
			view := wpSessionView(wpSession, "idle")
			requests := 0
			f := wpFake(t, func(*http.Request) (int, []byte) {
				requests++
				if requests == 1 {
					return 0, nil
				}
				return 200, contract.Envelope("session.join", contract.Result{
					Code: contract.CodeUnchanged, Replayed: true, Data: wpJoinResult("joined", nil, &view, nil),
				})
			})
			wpSetBase(t, f.local, false)
			c := NewClient(f.local, nil)
			if reply, err := c.Join(t.Context(), wpConversation, nil); err != nil || reply.Code != contract.CodeOutcomeUnknown {
				t.Fatal("lost join reply did not retain the attempt")
			}
			a := wpSingleAttempt(t, f.local)
			var prospective string
			if err := f.local.mutateBearers(func(st *bearerStore) (bool, error) {
				p := st.pending(a.Ref)
				if p == nil {
					t.Fatal("join did not retain a prospective bearer")
				}
				prospective = p.Bearer
				switch state {
				case "mismatching":
					p.Bearer = "example-mismatch"
				case "already promoted":
					st.Sessions = append(st.Sessions, sessionEntry{wpConversation, view.ID, view.Project, view.Role, prospective, ""})
					st.dropPending(a.Ref)
				}
				return state != "pending", nil
			}); err != nil {
				t.Fatal(err)
			}
			reply, err := c.ReplayAttempt(t.Context(), a.Ref)
			st, loadErr := f.local.loadBearers()
			if err != nil || loadErr != nil || requests != 2 {
				t.Fatal("join replay did not reach the server or load the bearer store")
			}
			current, found := st.sessionFor(wpConversation)
			retained, readErr := f.local.readAttempt(a.Ref)
			if state == "mismatching" {
				if reply.Code != contract.CodeOutcomeUnknown || readErr != nil || retained.State != "pending_reconciliation" ||
					st.pending(a.Ref) == nil || found {
					t.Fatal("unusable credential did not keep the join attempt and prospective bearer")
				}
			} else if reply.Code != contract.CodeUnchanged || !errors.Is(readErr, os.ErrNotExist) ||
				!found || current.Bearer != prospective || st.pending(a.Ref) != nil {
				t.Fatal("usable credential did not become the active bearer and settle the join")
			}
		})
	}
}

func TestReplayReturnsUnreadableStoreError(t *testing.T) {
	f := wpFake(t, func(*http.Request) (int, []byte) { return 0, nil })
	c := NewClient(f.local, nil)
	if reply, err := c.Call(t.Context(), Request{Operation: "session.refresh", Conversation: wpConversation, Body: json.RawMessage(`{"schema_version":1}`)}); err != nil || reply.Code != contract.CodeOutcomeUnknown {
		t.Fatal("first write did not retain attempt")
	}
	a := wpSingleAttempt(t, f.local)
	if err := platform.WriteAtomic(f.local.bearerFile(), []byte("invalid store"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := platform.CheckOwnerOnly(f.local.bearerFile()); err != nil {
		t.Fatal("malformed store fixture is not owner-only")
	}
	_, err := c.ReplayAttempt(t.Context(), a.Ref)
	var refusal *contract.Refusal
	retained, readErr := f.local.readAttempt(a.Ref)
	if !errors.As(err, &refusal) || refusal.Code != contract.CodeUnsafeLocation || readErr != nil || retained.State != a.State {
		t.Fatal("replay misreported unreadable store as changed membership")
	}
}

type shortPreviewWriter struct{}

func (shortPreviewWriter) Write(p []byte) (int, error) { return len(p) - 1, nil }

func TestConfirmRemoveRequiresCompletePreviewWrite(t *testing.T) {
	run := writeRun{stderr: shortPreviewWriter{}}
	body := make(map[string]json.RawMessage)
	view := removeView{Effects: []removeEffect{{"addressed_mail", wpSession, "will_keep"}}, Digest: "example"}
	view.Session.ID = wpSession
	if err := run.confirmRemove(body, view, true); !errors.Is(err, io.ErrShortWrite) || body["expected_effects_sha256"] != nil {
		t.Fatal("confirmed removal after only part of the preview was written")
	}
}

func TestReregistrationDiscardsPendingSessionCandidates(t *testing.T) {
	joinRequests := 0
	var firstDigest string
	f := wpFake(t, func(r *http.Request) (int, []byte) {
		switch r.URL.Path {
		case "/v1/session/join":
			joinRequests++
			body := wpBody(t, r)
			digest := fieldString(body, "bearer_sha256")
			if joinRequests == 1 {
				firstDigest = digest
				return 0, nil
			}
			if digest == firstDigest {
				t.Error("join sent the old registration's candidate")
			}
			return 200, wpOK("session.join", wpJoinResult("awaiting_acknowledgement", nil, nil, nil))
		case "/v1/identity/register":
			return 201, wpOK("identity.register", map[string]any{
				"agent": core.AgentView{ID: wpAgent, CapabilitiesDeclared: []string{}},
				"base":  map[string]any{"id": wpBase, "audience": map[string]string{"origin": "example", "hat": "example"}},
			})
		default:
			t.Fatal("unexpected operation")
			return 0, nil
		}
	})
	wpSetBase(t, f.local, false)
	c := NewClient(f.local, nil)
	if reply, err := c.Join(t.Context(), wpConversation, nil); err != nil || reply.Code != contract.CodeOutcomeUnknown {
		t.Fatal("lost join did not retain the attempt")
	}
	old := wpSingleAttempt(t, f.local)
	path := filepath.Join(t.TempDir(), "registration.bearer")
	key, err := GenerateSecret()
	if err != nil {
		t.Fatal(err)
	}
	if err := platform.WriteAtomic(path, []byte(key), 0600); err != nil {
		t.Fatal(err)
	}
	exit, _, _ := wpMain(t, "", "identity", "register", "--registration-secret-file", path, "--provider", "example", "--model", "example")
	if exit != 0 {
		t.Fatal("re-registration failed")
	}
	if reply, err := c.ReplayAttempt(t.Context(), old.Ref); err != nil || reply.Code != contract.CodeNotMember {
		t.Error("the old join attempt remained replayable")
	}
	if reply, err := c.Join(t.Context(), wpConversation, nil); err != nil || reply.Code != contract.CodeOK {
		t.Error("could not join with the replacement registration")
	}
}
