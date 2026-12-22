package cli

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"sync"
	"testing"

	"github.com/kentonium3/agent-bus/internal/contract"
)

// Risk (A-6, R-17 fix 5): a read got the session_retired refusal first, so the
// stale binding is still saved, and the printed enrol command loops on it.
// enroll advance clears exactly that binding and enrols fresh in the same run,
// unless the refusal says the conversation itself is held.
func TestEnrollAdvanceClearsRetiredBindingAndEnrolsFresh(t *testing.T) {
	const enrol = "agent-bus enroll advance --conversation " + wpConversation + " --project project --role worker"
	for _, c := range []struct {
		name  string
		fresh bool // the refusal says the conversation is held: a retry there cannot work
	}{{"conversation free", false}, {"conversation held", true}} {
		t.Run(c.name, func(t *testing.T) {
			var mu sync.Mutex
			var seen []string
			f := startTLSFixture(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				mu.Lock()
				defer mu.Unlock()
				seen = append(seen, r.Method+" "+r.URL.Path+" "+r.Header.Get("Authorization"))
				if r.URL.Path == "/v1/wake/status" {
					data := map[string]any{"reason": "session_retired"}
					if c.fresh {
						data["fresh_conversation"] = true
					}
					w.WriteHeader(http.StatusForbidden)
					w.Write(contract.RefusalEnvelope("wake.status", contract.Refuse(contract.CodeNotMember).WithData(data).WithCommand(enrol)))
					return
				}
				w.Write(wpOK("session.join", wpJoinResult("awaiting_approval", &JoinScope{Project: "project", Role: "worker"}, nil, nil)))
			}))
			wpSetBase(t, f.local, true)
			result, err := enrollAdvance(t.Context(), map[string]string{"conversation": wpConversation, "project": "project", "role": "worker"}, nil)
			mu.Lock()
			defer mu.Unlock()
			if c.fresh {
				// Codex r1 finding 3: the original refusal comes back and
				// the held conversation is not retried.
				refusal, _ := errors.AsType[*contract.Refusal](err)
				if refusal == nil || refusal.Code != contract.CodeNotMember || refusal.Command != enrol ||
					!strings.Contains(string(refusal.Data.(json.RawMessage)), `"fresh_conversation":true`) || len(seen) != 1 {
					t.Fatalf("refusal %#v (%v), requests %q", refusal, err, seen)
				}
			} else {
				data, _ := result.Data.(enrollData)
				if err != nil || data.Boundary != "approval" || len(seen) != 2 || seen[0] != "GET /v1/wake/status Bearer example-session" ||
					seen[1] != "POST /v1/session/join Bearer example-base" {
					t.Fatalf("result %#v, %v, requests %q", result.Data, err, seen)
				}
			}
			if st, err := f.local.loadBearers(); err != nil || len(st.Sessions) != 0 {
				t.Fatalf("the refused binding was kept: %d sessions, %v", len(st.Sessions), err)
			}
		})
	}
}
