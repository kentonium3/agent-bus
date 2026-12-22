package messaging

import (
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/storage"
)

func TestPublishInstructionChanged(t *testing.T) {
	f := newMessagingTest(t)
	scope, digest := "project", strings.Repeat("a", 64)
	ids := make(map[string]string)
	recipients := []string{leadID, workerID, otherID}
	f.update(func(tx *storage.Tx) error {
		before := tx.CurrentChange()
		for _, recipient := range recipients {
			id, err := f.service.PublishInstructionChanged(tx, exampleProject, recipient, scope, digest)
			if err != nil {
				return err
			}
			ids[recipient] = id
			if tx.CurrentChange() != before {
				t.Fatal("publish did not restore the caller's change attribution")
			}
		}
		return nil
	})
	rows := f.storedRows()
	if len(rows["messages"]) != 3 || len(rows["deliveries"]) != 3 || len(rows["inbox"]) != 3 {
		t.Fatal("three publishes must create three messages, deliveries and inbox entries")
	}
	for _, recipient := range recipients {
		wantBody := `The instructions for project changed (digest ` + digest + `). Run "agent-bus governance inspect --conversation ` +
			f.sessions[recipient].ConversationRef + `" to read them, then acknowledge the digest that inspect shows.`
		result := f.ok("message.read", principal(recipient), nil, nil)
		items := result.Data.(data)["items"].([]inboxItem)
		if len(items) != 1 {
			t.Fatalf("inbox for %s has %d items, want one", recipient, len(items))
		}
		item := items[0]
		msg := item.Message
		if msg.ID != ids[recipient] || msg.Kind != "instruction_changed" ||
			msg.Sender != (core.MessageSender{Kind: "system", Component: "governance"}) ||
			!slices.Equal(msg.To, []string{recipient}) || msg.Subject == nil || *msg.Subject != "Instructions changed" ||
			msg.Body != wantBody || item.Delivery.Consumption != "pending" {
			t.Fatalf("instruction change = %+v", item)
		}
		raw, err := json.Marshal(item)
		if err != nil {
			t.Fatal(err)
		}
		for _, field := range []string{"bearer", "secret", "retry_key", "effect_key"} {
			if strings.Contains(string(raw), field) {
				t.Errorf("instruction change exposed %s", field)
			}
		}
		f.view(func(tx *storage.Tx) error {
			stored, found, err := f.service.loadMessageByID(tx, msg.ID)
			if err == nil && (!found || !slices.Equal(stored.Recipients, []string{recipient}) ||
				stored.LastChange != (storage.Change{By: "rule", Name: "instruction_changed"}) || stored.IntentSHA256 != nil) {
				t.Errorf("wrong stored notification for %s", recipient)
			}
			return err
		})
	}
	result := f.ok("message.read", principal(foreignID), nil, nil)
	if items := result.Data.(data)["items"].([]inboxItem); len(items) != 0 {
		t.Fatal("unaddressed session can read instruction changes")
	}
}

func TestInstructionChangedRepeatAndRollback(t *testing.T) {
	f := newMessagingTest(t)
	publish := func(tx *storage.Tx) (string, error) {
		return f.service.PublishInstructionChanged(tx, exampleProject, workerID, "project", strings.Repeat("b", 64))
	}
	f.update(func(tx *storage.Tx) error {
		first, err := publish(tx)
		if err != nil {
			return err
		}
		second, err := publish(tx)
		if err == nil && (first == "" || second == "" || first == second) {
			t.Fatal("repeated publication must produce distinct IDs")
		}
		return err
	})
	before := f.storedRows()
	if len(before["messages"]) != 2 || len(before["deliveries"]) != 2 {
		t.Fatal("repeated publication must produce two messages and deliveries")
	}
	abort := errors.New("abort publication")
	err := f.store.Update(func(tx *storage.Tx) error {
		stamp(tx)
		if _, err := publish(tx); err != nil {
			return err
		}
		return abort
	})
	if !errors.Is(err, abort) {
		t.Fatalf("transaction error = %v", err)
	}
	f.assertRowsUnchanged(before)
}

func TestInstructionChangedRejectsEmptyArguments(t *testing.T) {
	f := newMessagingTest(t)
	digest := strings.Repeat("c", 64)
	before := f.storedRows()
	f.update(func(tx *storage.Tx) error {
		for _, args := range [][3]string{{"", "project", digest}, {workerID, "", digest}, {workerID, "project", ""}} {
			if id, err := f.service.PublishInstructionChanged(tx, exampleProject, args[0], args[1], args[2]); err == nil || id != "" {
				t.Errorf("invalid call returned ID %q and error %v", id, err)
			}
		}
		return nil
	})
	f.assertRowsUnchanged(before)
}

func TestInstructionChangedRejectsSessionSendAndReply(t *testing.T) {
	f := newMessagingTest(t)
	var id string
	f.update(func(tx *storage.Tx) error {
		var err error
		id, err = f.service.PublishInstructionChanged(tx, exampleProject, workerID, "project", strings.Repeat("d", 64))
		return err
	})
	before := f.storedRows()
	f.refused("message.reply", principal(workerID, "respond"), data{"reply_to": id, "body": "Example reply."},
		nil, contract.CodeReplyTargetInvalid, nil, "")
	f.refused("message.send", principal(leadID, "send"), discussionBody("instruction_changed", workerID), nil,
		contract.CodeRequestInvalid, data{"pointer": "/kind", "reason": "kind_not_allowed", "valid_kinds": sendKinds}, "")
	f.assertRowsUnchanged(before)
}
