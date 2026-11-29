package messaging

import (
	"reflect"
	"testing"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/storage"
)

func TestAckShape(t *testing.T) {
	assertRequestShape(t, "ack", ackShape)
}

func TestAckIsAtomicAndCursorNeverLowers(t *testing.T) {
	f := newMessagingTest(t)
	discussion := f.publish("question", workerID).Deliveries[0]
	work := f.publish("request", workerID).Deliveries[0]
	other := f.publish("question", otherID).Deliveries[0]
	worker := principal(workerID)
	for _, tc := range []struct {
		id      string
		code    contract.Code
		command string
	}{
		{other.ID, contract.CodeNotFound, ""},
		{exampleID('d', 99), contract.CodeNotFound, ""},
		{work.ID, contract.CodeStateConflict, "agent-bus work begin"},
	} {
		f.refused("message.ack", worker, data{"deliveries": []string{discussion.ID, tc.id}, "cursor": 5},
			nil, tc.code, nil, tc.command)
	}

	before := f.ok("message.read", worker, nil, nil).Data.(data)
	if len(before["items"].([]inboxItem)) != 2 || before["cursor"] != uint64(0) {
		t.Fatalf("read before ack = %+v", before)
	}
	ack := f.ok("message.ack", worker, data{"deliveries": []string{discussion.ID}, "cursor": 5}, nil)
	want := data{"effects": []contract.Effect{{Kind: "delivery", Target: discussion.ID, Result: "applied"}}, "cursor": uint64(5)}
	if !reflect.DeepEqual(ack.Data, want) {
		t.Fatalf("ack = %+v, want %+v", ack.Data, want)
	}
	f.view(func(tx *storage.Tx) error {
		bucket := f.service.owned.In(tx)
		_, ok, err := bucket.Get("inbox", []any{workerID, discussion.Sequence, discussion.ID})
		if err != nil || ok {
			t.Fatalf("acknowledged inbox entry present: %v, %v", ok, err)
		}
		return nil
	})
	generation := f.generation()
	ack, err := f.call("message.ack", worker, data{"deliveries": []string{discussion.ID}, "cursor": 3}, nil)
	want["effects"] = []contract.Effect{{Kind: "delivery", Target: discussion.ID, Result: "kept"}}
	if err != nil || ack.Code != contract.CodeUnchanged || !reflect.DeepEqual(ack.Data, want) || f.generation() != generation {
		t.Fatalf("lower cursor ack = %+v, %v", ack, err)
	}
	after := f.ok("message.read", worker, nil, nil).Data.(data)
	items := after["items"].([]inboxItem)
	if len(items) != 1 || items[0].Delivery.ID != work.ID || after["cursor"] != uint64(5) {
		t.Fatalf("read after ack = %+v", after)
	}
}
