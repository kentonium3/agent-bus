package wake

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"reflect"
	"sync/atomic"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/cli"
	"github.com/kentonium3/agent-bus/internal/contract"
)

func checkHint(t *testing.T, msg peerMessage, ids ...string) {
	t.Helper()
	want := make([]any, 0, len(ids))
	for _, id := range ids {
		want = append(want, id)
	}
	if msg.ID != nil || msg.Method != "notifications/claude/channel" ||
		msg.Params.Content != "agent-bus: new deliveries are pending; run agent-bus message read." ||
		!reflect.DeepEqual(msg.Params.Meta, object{"deliveries": want}) {
		t.Fatal("wake hint did not match the contract")
	}
}

func servePending(f *fakeBus) {
	f.setHandler(func(w http.ResponseWriter, r *http.Request, req busRequest) {
		if req.Operation == "message.read" {
			f.page(w, req, false, itemFixture(deliveryID, "pending", 1))
		} else {
			f.normal(w, r, req)
		}
	})
}

func TestHintOnce(t *testing.T) {
	f := startBus(t, true)
	f.policy(2, 4)
	var reads atomic.Int32
	f.setHandler(func(w http.ResponseWriter, r *http.Request, req busRequest) {
		if req.Operation != "message.read" {
			f.normal(w, r, req)
			return
		}
		items := []object{itemFixture(deliveryID, "pending", 1), itemFixture("d-00000000000000000000000003", "leased", 2),
			itemFixture("d-00000000000000000000000004", "stalled", 3)}
		if reads.Add(1) >= 3 {
			items = append(items, itemFixture(anotherDelivery, "pending", 4))
		}
		f.page(w, req, false, items...)
	})
	p := startPeer(t, 80*time.Millisecond)
	p.handshake()
	confirmation(t, p.next())
	checkHint(t, p.next(), deliveryID)
	f.await("message.read", "", 2, time.Second)
	if len(f.requestsFor("observation.report", "wake_notification")) != 1 {
		t.Fatal("duplicate deliveries generated an observation")
	}
	checkHint(t, p.next(), anotherDelivery)
	reports := f.await("observation.report", "wake_notification", 2, time.Second)
	read := f.requestsFor("message.read", "")
	if read[2].At.Sub(read[1].At) < 140*time.Millisecond {
		t.Fatal("hinted-only inbox was polled without a back-off")
	}
	p.input.Close()
	p.finish(0, f)
	if len(f.requestsFor("observation.report", "wake_notification")) != 2 {
		t.Fatal("duplicate hints generated additional observations")
	}
	for _, req := range reports {
		checkObservation(t, req, "wake_notification", "notified", 4)
	}
}

func TestPagingWithAfter(t *testing.T) {
	f := startBus(t, true)
	f.policy(2, 4)
	f.setHandler(func(w http.ResponseWriter, r *http.Request, req busRequest) {
		switch {
		case req.Operation != "message.read":
			f.normal(w, r, req)
		case req.Query.Get("after") == "":
			f.page(w, req, true, itemFixture(deliveryID, "pending", 7))
		default:
			f.page(w, req, false, itemFixture(anotherDelivery, "pending", 9))
		}
	})
	p := startPeer(t, 65*time.Millisecond)
	p.handshake()
	confirmation(t, p.next())
	checkHint(t, p.next(), deliveryID, anotherDelivery)
	read := f.await("message.read", "", 3, time.Second)
	if read[0].Query.Get("after") != "" || read[1].Query.Get("after") != "7" || read[2].Query.Get("after") != "" {
		t.Fatal("paging did not use the last message sequence or reset after the cycle")
	}
	for _, req := range read {
		if req.Query.Get("wait_seconds") != "30" || req.Query.Has("kind") || req.Query.Has("limit") || req.Key != "" || req.Bearer != sessionBearer {
			t.Fatal("read used incorrect timeout, filtering or credentials")
		}
	}
	p.input.Close()
	p.finish(0, f)
}

func TestSeatlessSessionNotifies(t *testing.T) {
	f := startBus(t, true)
	f.policy(2, 4)
	servePending(f)
	p := startPeer(t, 40*time.Millisecond)
	p.handshake()
	confirmation(t, p.next())
	checkHint(t, p.next(), deliveryID)
	f.await("observation.report", "wake_notification", 1, time.Second)
	p.input.Close()
	p.finish(0, f)
}

func TestHoldLeavesDeliveryPending(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	seat := "example-seat"
	requests := make(chan cli.Request)
	responses := make(chan cli.Reply)
	notified := make(chan struct{})
	inbox, err := json.Marshal(object{"items": []object{itemFixture(deliveryID, "pending", 1)}})
	must(t, err)
	client := wakeTestClient{call: func(ctx context.Context, req cli.Request) (cli.Reply, error) {
		switch req.Operation {
		case "message.read":
			return cli.Reply{Code: contract.CodeOK, Data: inbox}, nil
		case "wake.status":
			return cli.Reply{Code: contract.CodeBusUnreachable}, nil
		case "seat.status":
			select {
			case requests <- req:
			case <-ctx.Done():
				return cli.Reply{}, ctx.Err()
			}
			select {
			case reply := <-responses:
				return reply, nil
			case <-ctx.Done():
				return cli.Reply{}, ctx.Err()
			}
		case "observation.report":
			close(notified)
			return cli.Reply{Code: contract.CodeOK}, nil
		}
		return cli.Reply{}, nil
	}}
	peer := mcpPeer{out: make(chan outputLine)}
	s := supervisor{client: client, conversation: conversation, peer: peer, log: &diagnostic{out: io.Discard}, hinted: make(map[string]bool)}
	preferences := preferenceCache{last: notifyPreferences{Wake: "on"}}
	w := startWorker(ctx, func(ctx context.Context) {
		s.poll(ctx, sessionView{ID: sessionID, Seat: &seat, launch: testLaunch},
			intervals{time.Millisecond, time.Second, 1}, make(chan contract.Code), &preferences)
	})
	defer w.stop()
	scoped := func(hold json.RawMessage) cli.Reply {
		data, err := json.Marshal(object{"seat": object{"id": seat, "hold": hold, "bound_session": sessionID,
			"reservation": object{"launch_id": testLaunch, "conversation_ref": conversation}}})
		must(t, err)
		return cli.Reply{Code: contract.CodeOK, Data: data}
	}
	for _, reply := range []cli.Reply{scoped(json.RawMessage("true")), scoped(nil),
		{Code: contract.CodeBusUnreachable}, scoped(json.RawMessage("false"))} {
		select {
		case <-peer.out:
			t.Fatal("held or unreadable seat emitted a hint")
		case req := <-requests:
			if req.Conversation != conversation || req.Query["seat"] != seat {
				t.Fatal("hold read was not scoped to the binding")
			}
			responses <- reply
		case <-time.After(time.Second):
			t.Fatal("eligible pending delivery did not trigger a hold check")
		}
	}
	select {
	case line := <-peer.out:
		meta := line.message.Params.(map[string]any)["meta"].(map[string]any)
		if ids, ok := meta["deliveries"].([]string); !ok || len(ids) != 1 || ids[0] != deliveryID {
			t.Fatal("release did not hint the original delivery")
		}
		close(line.written)
	case <-time.After(time.Second):
		t.Fatal("releasing the hold did not hint the pending delivery")
	}
	awaitSignal(t, notified)
	w.stop()
	if !s.hinted[deliveryID] {
		t.Fatal("delivery was not recorded as hinted after release")
	}
}
