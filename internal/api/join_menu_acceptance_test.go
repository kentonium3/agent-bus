package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/storage"
)

type joinMenuReply struct {
	Code     contract.Code
	Replayed bool
	Data     struct {
		Intent  struct{ ID, State string }
		Choices []struct {
			Label   string
			Command *string
		}
		FullRoles []struct {
			Role           string
			Limit, Holders int
		} `json:"full_roles"`
	}
}

// joinMenuFixture has one worker slot, held by a session that can leave, and
// a second conversation of the same agent waiting on the menu.
type joinMenuFixture struct {
	*attachAcceptance
	holder string
}

const menuWaiting = "example-menu-waiting"

func newJoinMenuFixture(t *testing.T) joinMenuFixture {
	f := joinMenuFixture{attachAcceptance: newAttachAcceptance(t), holder: "example-menu-holder"}
	f.useLimit(1)
	f.publishRole(1, false)
	return f
}

func (f joinMenuFixture) fill() {
	f.t.Helper()
	f.mint(f.join(f.holder, "example-menu-workspace"), f.holder)
}

func (f joinMenuFixture) free() {
	f.t.Helper()
	f.ok(f.post("session/leave", f.holder, "menu-leave", map[string]any{}), http.StatusOK, nil)
}

func (f joinMenuFixture) waitingJoin(key string, members map[string]any) joinMenuReply {
	f.t.Helper()
	body := map[string]any{"conversation_ref": menuWaiting, "bearer_sha256": wiringHash(menuWaiting)}
	for name, value := range members {
		body[name] = value
	}
	return decodeJoinMenu(f.t, f.post("session/join", wiringBase, key, body))
}

func decodeJoinMenu(t *testing.T, w *httptest.ResponseRecorder) joinMenuReply {
	t.Helper()
	var reply joinMenuReply
	if err := json.Unmarshal(w.Body.Bytes(), &reply); err != nil {
		t.Fatalf("HTTP %d with an unreadable envelope: %v", w.Code, err)
	}
	return reply
}

func (reply joinMenuReply) requireMenu(t *testing.T, label string, code contract.Code, workerOpen bool) {
	t.Helper()
	labels := []string{"Wait to be assigned"}
	full := 1
	if workerOpen {
		labels, full = []string{"Join example-project as worker", "Wait to be assigned"}, 0
	}
	var got []string
	for _, choice := range reply.Data.Choices {
		got = append(got, choice.Label)
	}
	if reply.Code != code || reply.Data.Intent.State != "available" || !slices.Equal(got, labels) || reply.Data.FullRoles == nil ||
		len(reply.Data.FullRoles) != full || full == 1 && (reply.Data.FullRoles[0].Role != "worker" || reply.Data.FullRoles[0].Holders != 1 || reply.Data.FullRoles[0].Limit != 1) {
		t.Fatalf("%s: code %s, intent %s, choices %v, full roles %+v; want %s with worker open = %t",
			label, reply.Code, reply.Data.Intent.State, got, reply.Data.FullRoles, code, workerOpen)
	}
}

// Risk guarded: the three retry rules for a join menu are confused with one
// another (AD-7, R2-7). Through the real HTTP pipeline: an identical keyed
// retry replays its recorded reply, a read with a fresh key is current, and a
// retried committing refusal is evaluated again and is current.
func TestJoinMenuRetries(t *testing.T) {
	t.Run("identical key replays the recorded reply", func(t *testing.T) {
		f := newJoinMenuFixture(t)
		f.fill()
		first := f.waitingJoin("menu-read", nil)
		first.requireMenu(t, "first read", contract.CodeOK, false)
		f.free()
		again := f.waitingJoin("menu-read", nil)
		again.requireMenu(t, "identical retry", contract.CodeOK, false)
		if !again.Replayed || again.Data.Intent.ID != first.Data.Intent.ID {
			t.Fatalf("identical retry was not a replay of the recorded reply: replayed=%t", again.Replayed)
		}
	})
	t.Run("a fresh key is current", func(t *testing.T) {
		f := newJoinMenuFixture(t)
		f.fill()
		first := f.waitingJoin("menu-read", nil)
		first.requireMenu(t, "first read", contract.CodeOK, false)
		f.free()
		next := f.waitingJoin("menu-read-2", nil)
		next.requireMenu(t, "read with a fresh key", contract.CodeOK, true)
		if next.Replayed || next.Data.Intent.ID != first.Data.Intent.ID {
			t.Fatalf("fresh read: replayed=%t, intent changed=%t", next.Replayed, next.Data.Intent.ID != first.Data.Intent.ID)
		}
	})
	t.Run("a retried committing refusal is current", func(t *testing.T) {
		f := newJoinMenuFixture(t)
		menu := f.waitingJoin("menu-read", nil)
		menu.requireMenu(t, "first read", contract.CodeOK, true)
		var selection string
		attachMust(t, f.store.View(func(tx *storage.Tx) error {
			waiting, err := f.h.app.Membership.Waiting(tx, wiringProject)
			if err == nil && len(waiting) == 1 {
				selection = waiting[0].Handle
			}
			return err
		}))
		f.ok(f.post("session/offer", wiringOperator, "menu-offer", map[string]any{
			"selection": selection, "project": wiringProject, "role": "worker",
		}), http.StatusOK, nil)
		f.fill()
		accept := map[string]any{"from_intent": menu.Data.Intent.ID, "choice": "accept_offer", "project": wiringProject, "role": "worker"}
		lost := f.waitingJoin("menu-accept", accept)
		lost.requireMenu(t, "accepting an offer whose slot was taken", contract.CodeChoiceRequired, false)
		f.free()
		retried := f.waitingJoin("menu-accept", accept)
		retried.requireMenu(t, "the same request again", contract.CodeChoiceRequired, true)
		if retried.Replayed || retried.Data.Intent.ID != menu.Data.Intent.ID {
			t.Fatalf("retried refusal: replayed=%t, intent changed=%t", retried.Replayed, retried.Data.Intent.ID != menu.Data.Intent.ID)
		}
	})
}
