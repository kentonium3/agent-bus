package messaging

import (
	"bytes"
	"encoding/json"
	"errors"
	"reflect"
	"testing"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/storage"
)

func TestAckShape(t *testing.T) {
	assertRequestShape(t, "ack", ackShape)
}

func (f *messagingTest) replaceRow(family string, key []any, replacement []byte) func() {
	return f.editRow(family, key, func(bucket *storage.Bucket) error { return bucket.Put(family, key, replacement) })
}

// editRow changes an existing row and returns a function that restores its exact bytes.
func (f *messagingTest) editRow(family string, key []any, edit func(*storage.Bucket) error) func() {
	f.t.Helper()
	var original []byte
	f.update(func(tx *storage.Tx) error {
		bucket := f.service.owned.In(tx)
		raw, _, err := bucket.Get(family, key)
		if err != nil {
			return err
		}
		original = bytes.Clone(raw)
		return edit(bucket)
	})
	restore := func(tx *storage.Tx) error { return f.service.owned.In(tx).Put(family, key, original) }
	return func() { f.update(restore) }
}

func (f *messagingTest) checkRequiredMessage(sequence uint64, malformed bool, call func() error) {
	f.t.Helper()
	check := func(variant string, restore func(), matches func(error) bool) {
		defer restore()
		start := f.generation()
		err := call()
		if end := f.generation(); !matches(err) || end != start {
			f.t.Fatalf("required message (%s): error %v, generation %d -> %d", variant, err, start, end)
		}
	}
	key := []any{sequence}
	check("missing", f.editRow("messages", key, func(bucket *storage.Bucket) error { return bucket.Delete("messages", key) }),
		func(err error) bool { return err != nil && err.Error() == "delivery message missing" })
	if malformed {
		var syntax *json.SyntaxError
		check("malformed", f.replaceRow("messages", key, []byte("{")), func(err error) bool { return errors.As(err, &syntax) })
	}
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
		{work.ID, contract.CodeStateConflict, "agent-bus work begin --conversation example-conv-worker --delivery " + work.ID},
	} {
		f.refused("message.ack", worker, data{"deliveries": []string{discussion.ID, tc.id}, "cursor": 5},
			nil, tc.code, nil, tc.command)
	}

	cursorKey := []any{workerID}
	f.update(func(tx *storage.Tx) error {
		return f.service.owned.In(tx).Put("cursors", cursorKey, []byte(`{"sequence":"bad"}`))
	})
	f.checkRequiredMessage(discussion.Sequence, true, func() error {
		_, err := f.call("message.ack", worker, data{"deliveries": []string{discussion.ID}, "cursor": 5}, nil)
		return err
	})
	f.update(func(tx *storage.Tx) error { return f.service.owned.In(tx).Delete("cursors", cursorKey) })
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
