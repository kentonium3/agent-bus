package membership

import (
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/storage"
)

func TestCancelPending(t *testing.T) {
	for _, state := range []string{"available", "offered", "choosing_workspace", "awaiting_approval", "awaiting_acknowledgement"} {
		t.Run(state, func(t *testing.T) {
			s, store, p := joinStore(t)
			intent, _ := mustJoin(t, s, store, p, 1, joinRequest(""))
			mustUpdate(t, store, exampleTime.Add(2*time.Second), func(tx *storage.Tx) error {
				r := readIntent(t, s, tx, intent.Intent.ID)
				r.State = state
				return s.saveIntent(tx, &r)
			})
			live := seedSession(t, s, store, 20, "idle", "worker", exampleTime.Add(time.Minute))
			mustUpdate(t, store, exampleTime, func(tx *storage.Tx) error {
				r := readSession(t, s, tx, live)
				r.Agent, r.ConversationRef = p.AgentID, "another-conversation"
				return s.saveSession(tx, &r)
			})
			body := map[string]any{"schema_version": 1, "intent": intent.Intent.ID}
			other := p
			other.AgentID = exampleID('a', 91)
			refuseMembership(t, store, other, s.cancel, body, contract.CodeNotFound, "", false)
			result, err := callMembership(t, store, p, exampleTime.Add(3*time.Second), s.cancel, body)
			if err != nil || result.Data.(map[string]any)["intent"].(core.IntentView).State != "cancelled" {
				t.Fatalf("cancel = %#v, %v", result, err)
			}
			refuseMembership(t, store, p, s.cancel, body, contract.CodeStateConflict, "", false)
			mustView(t, store, func(tx *storage.Tx) error {
				r := readIntent(t, s, tx, intent.Intent.ID)
				if r.State != "cancelled" || r.Session != nil {
					t.Fatalf("cancelled record = %#v", r)
				}
				sessions, err := s.sessions(tx, func(r sessionRecord) bool { return r.Agent == p.AgentID })
				if err != nil {
					return err
				}
				if len(sessions) != 1 || sessions[0].ID != live || !sessions[0].live() {
					t.Fatalf("cancel changed the caller's sessions: %#v", sessions)
				}
				return checkDeadline(t, s, tx, core.RuleIntentDeadline, r.ID, r.Deadline, false)
			})
		})
	}
}
