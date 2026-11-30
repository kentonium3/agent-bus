package membership

import (
	"encoding/json"
	"reflect"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/storage"
)

func TestStatusDisclosesOnlyOwnReadiness(t *testing.T) {
	s, store := sessionStore(t)
	first := seedSession(t, s, store, 1, "idle", "lead", exampleTime.Add(time.Minute))
	second := seedSession(t, s, store, 2, "gone", "worker", exampleTime)
	value, observed, received := "ready", "2000-01-01T00:00:00.000Z", "2000-01-01T00:00:01.000Z"
	known := core.ReadinessView{Value: &value, ObservedAt: &observed, ReceivedAt: &received, Fresh: true}
	for _, caller := range []string{first, second, ""} {
		t.Run(caller, func(t *testing.T) {
			calls := 0
			s.SetReadiness(fakeReadiness(func(_ *storage.Tx, id string, now time.Time) (core.ReadinessView, error) {
				calls++
				if id != caller || !now.Equal(exampleTime) {
					t.Fatalf("readiness requested for %q at %s", id, now)
				}
				if id == first {
					return known, nil
				}
				return core.ReadinessView{}, nil
			}))
			p := op.Principal{Kind: op.Session, SessionID: caller}
			wantCalls := 1
			if caller == "" {
				p.Kind, wantCalls = op.Operator, 0
			}
			mustView(t, store, func(tx *storage.Tx) error {
				result, err := s.status(&op.Call{Tx: tx, Now: exampleTime, Principal: p, Query: map[string]string{"project": exampleProject}})
				if err != nil {
					return err
				}
				raw, err := json.Marshal(result.Data)
				if err != nil {
					return err
				}
				var data struct{ Sessions []map[string]json.RawMessage }
				if err := json.Unmarshal(raw, &data); err != nil {
					return err
				}
				if len(data.Sessions) != 2 || calls != wantCalls {
					t.Fatalf("readiness calls=%d, status=%s", calls, raw)
				}
				for i, id := range []string{first, second} {
					view := data.Sessions[i]
					member, has := view["readiness"]
					if has != (id == caller) {
						t.Fatalf("readiness visibility = %s", raw)
					}
					if has {
						var got core.ReadinessView
						if err := json.Unmarshal(member, &got); err != nil {
							return err
						}
						want := core.ReadinessView{}
						if id == first {
							want = known
						}
						if !reflect.DeepEqual(got, want) {
							t.Fatalf("readiness = %s, want %#v", member, want)
						}
					}
					delete(view, "readiness")
					stored := readSession(t, s, tx, id)
					plain, err := s.sessionView(tx, &stored)
					if err != nil {
						return err
					}
					plainRaw, err := json.Marshal(plain)
					if err != nil {
						return err
					}
					var plainKeys map[string]json.RawMessage
					if err := json.Unmarshal(plainRaw, &plainKeys); err != nil {
						return err
					}
					if _, has := plainKeys["readiness"]; has || !reflect.DeepEqual(view, plainKeys) {
						t.Fatalf("session view changed: %s", raw)
					}
				}
				return nil
			})
		})
	}
}
