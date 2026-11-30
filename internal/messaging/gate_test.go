package messaging

import (
	"reflect"
	"testing"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/storage"
)

type storedRow struct {
	key []any
	raw string
}

func (f *messagingTest) storedRows() map[string][]storedRow {
	f.t.Helper()
	rows := make(map[string][]storedRow)
	f.view(func(tx *storage.Tx) error {
		bucket := f.service.owned.In(tx)
		for _, family := range []string{"messages", "message_ids", "deliveries", "obligations", "inbox", "deadlines"} {
			if err := bucket.Scan(family, nil, func(key []any, value []byte) error {
				rows[family] = append(rows[family], storedRow{key: key, raw: string(value)})
				return nil
			}); err != nil {
				return err
			}
		}
		return nil
	})
	return rows
}

func (f *messagingTest) assertRowsUnchanged(before map[string][]storedRow) {
	f.t.Helper()
	for family, rows := range f.storedRows() {
		if !reflect.DeepEqual(rows, before[family]) {
			f.t.Errorf("%s rows changed", family)
		}
		delete(before, family)
	}
	for family := range before {
		f.t.Errorf("%s rows disappeared", family)
	}
}

func setCurrent(f *messagingTest, current bool) {
	f.service.SetStanding(&fakeStanding{StandingFunc: func(*storage.Tx, string) (SessionStanding, error) {
		return SessionStanding{Current: current}, nil
	}})
}

func discussionBody(kind string, to ...string) data {
	return data{"kind": kind, "to": to, "body": "Example message.", "session": leadID, "project": exampleProject}
}

func TestGatedWritesRequireCurrentStanding(t *testing.T) {
	for _, name := range []string{"message.send", "message.reply", "work.assign", "work.begin", "work.finish"} {
		t.Run(name, func(t *testing.T) {
			f := newWorkTest(t)
			question := f.publish("question", workerID)
			actor, grant := workerID, "respond"
			var body data
			switch name {
			case "message.send":
				actor, grant = leadID, "send"
				body = discussionBody("question", workerID)
			case "message.reply":
				body = data{"reply_to": question.ID, "body": "Example reply."}
			case "work.assign":
				actor = leadID
				body = data{"assignee": workerID, "subject": "Example task", "body": "Example request."}
			case "work.begin", "work.finish":
				request, delivery := f.assign(nil)
				body = data{"delivery": delivery}
				if name == "work.finish" {
					f.begin(delivery)
					body = data{"request": request.ID, "outcome": "completed", "body": "Example result."}
				}
			}

			before, activities := f.storedRows(), len(f.activities)
			setCurrent(f.messagingTest, false)
			switch name {
			case "message.send", "message.reply":
				f.messagingTest.refused(name, principal(actor, grant), body, nil, contract.CodeAcknowledgementRequired, nil, "")
			default:
				f.refuse(name, actor, body, contract.CodeAcknowledgementRequired, nil)
			}
			f.assertRowsUnchanged(before)
			if len(f.activities) != activities {
				t.Fatal("refused write renewed a lease")
			}

			setCurrent(f.messagingTest, true)
			switch name {
			case "message.send", "message.reply":
				f.messagingTest.ok(name, principal(actor, grant), body, nil)
			default:
				f.ok(name, actor, body)
			}
		})
	}
}

func TestStandingRecheckedAndReplyGatePrecedesTarget(t *testing.T) {
	f := newMessagingTest(t)
	current, checks := true, 0
	f.service.SetStanding(&fakeStanding{StandingFunc: func(tx *storage.Tx, session string) (SessionStanding, error) {
		checks++
		if tx.Now() != exampleTime || session != workerID {
			t.Fatalf("standing check for %q at %v", session, tx.Now())
		}
		return SessionStanding{Current: current}, nil
	}})
	p := principal(workerID, "respond")
	target := f.publish("question", workerID)
	f.ok("message.reply", p, data{"reply_to": target.ID, "body": "Example reply."}, nil)
	current = false
	f.refused("message.reply", p, data{"reply_to": exampleID('m', 1), "body": "Example reply."},
		nil, contract.CodeAcknowledgementRequired, nil, "")
	if checks != 2 {
		t.Fatalf("standing checked %d times, want 2", checks)
	}
}

func TestStaleStandingAllowsReads(t *testing.T) {
	f := newWorkTest(t)
	question := f.publish("question", workerID)
	setCurrent(f.messagingTest, false)
	p := principal(workerID, "send")
	f.messagingTest.ok("message.read", p, nil, nil)
	f.messagingTest.ok("message.plan", p, nil, map[string]string{"intent": "ask"})
	f.messagingTest.ok("message.delivery", p, nil, map[string]string{"message": question.ID})
	result, err := f.call("work.read", workerID, nil, map[string]string{"view": "assigned"})
	if err != nil || result.Code != contract.CodeOK {
		t.Fatalf("work.read = %+v, %v", result, err)
	}
}

func TestMessagingWithoutStandingFailsClosed(t *testing.T) {
	f := newMessagingTest(t)
	f.service.SetStanding(nil)
	before := f.storedRows()
	_, err := f.call("message.send", principal(leadID, "send"), discussionBody("question", workerID), nil)
	if err == nil || err.Error() != "standing not wired" {
		t.Fatalf("unwired standing error = %v", err)
	}
	f.assertRowsUnchanged(before)
}
