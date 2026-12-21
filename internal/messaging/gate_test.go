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
