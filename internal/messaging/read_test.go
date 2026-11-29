package messaging

import (
	"slices"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
)

func TestReadShape(t *testing.T) {
	assertRequestShape(t, "read", readShape)
}

func TestReadFilterPagesAndLimit(t *testing.T) {
	f := newMessagingTest(t)
	first := f.publish("question", workerID)
	second := f.publish("progress", workerID)
	third := f.publish("progress", workerID)
	f.publish("progress", otherID)
	generation := f.generation()
	read := func(query map[string]string, more bool, want ...string) {
		t.Helper()
		result := f.ok("message.read", principal(workerID), nil, query)
		body := result.Data.(data)
		items := body["items"].([]inboxItem)
		got := make([]string, 0, len(items))
		for _, item := range items {
			if item.Delivery.Consumption != "pending" || item.Delivery.Handover != "not_handed" {
				t.Fatalf("delivery = %+v", item.Delivery)
			}
			got = append(got, item.Message.ID)
		}
		if !slices.Equal(got, want) || body["more"] != more || body["cursor"] != uint64(0) ||
			*result.Scope != (contract.Scope{Project: exampleProject, Session: workerID}) {
			t.Fatalf("read %v = %+v, want %v, more=%v", query, result, want, more)
		}
	}
	read(map[string]string{"kind": "progress", "limit": "1"}, true, second.ID)
	read(map[string]string{"kind": "progress", "after": "2"}, false, third.ID)
	read(map[string]string{"kind": "progress", "after": "3"}, false)
	read(map[string]string{"limit": "1"}, true, first.ID)
	read(map[string]string{"after": "1"}, false, second.ID, third.ID)
	read(nil, false, first.ID, second.ID, third.ID)
	if f.generation() != generation {
		t.Fatal("read advanced generation")
	}
}

func TestReadEmptyAndWait(t *testing.T) {
	f := newMessagingTest(t)
	definition := f.operation("message.read")
	c := &op.Call{}
	if got := definition.Wait(c); got != 0 {
		t.Fatalf("default wait = %v", got)
	}
	c.Query = map[string]string{"wait_seconds": "60"}
	if got := definition.Wait(c); got != time.Minute {
		t.Fatalf("parsed wait = %v", got)
	}
	result := f.ok("message.read", principal(workerID), nil, c.Query)
	items := result.Data.(data)["items"].([]inboxItem)
	if items == nil || len(items) != 0 || result.Data.(data)["more"] != false {
		t.Fatalf("empty wait read = %+v", result)
	}
}
