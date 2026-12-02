package wake

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"reflect"
	"strings"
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
	p := f.startPeer(t, 80*time.Millisecond)
	p.handshake()
	confirmation(t, p.next())
	checkHint(t, p.next(), deliveryID)
	f.await("message.read", "", 2)
	if len(f.requestsFor("observation.report", "wake_notification")) != 1 {
		t.Fatal("duplicate deliveries generated an observation")
	}
	checkHint(t, p.next(), anotherDelivery)
	reports := f.await("observation.report", "wake_notification", 2)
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
	p := f.startPeer(t, 65*time.Millisecond)
	p.handshake()
	confirmation(t, p.next())
	checkHint(t, p.next(), deliveryID, anotherDelivery)
	read := f.await("message.read", "", 3)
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
	p := f.startPeer(t, 40*time.Millisecond)
	p.handshake()
	confirmation(t, p.next())
	checkHint(t, p.next(), deliveryID)
	f.await("observation.report", "wake_notification", 1)
	p.input.Close()
	if log := p.finish(0, f); strings.Count(log, "operator hold") != 1 {
		t.Fatal("slice-1 hold diagnostic was absent or repeated")
	}
}

type testHold struct {
	active atomic.Bool
}

func (h *testHold) held(context.Context, sessionView) bool { return h.active.Load() }

func TestHoldLeavesDeliveryPending(t *testing.T) {
	startLocal(t)
	ctx, cancel := testContext(t, t.Context())
	defer cancel()
	hold := &testHold{}
	nextRead, release := make(chan struct{}), make(chan struct{})
	reads := 0
	hold.active.Store(true)
	inbox, err := json.Marshal(object{"items": []object{itemFixture(deliveryID, "pending", 1)}})
	must(t, err)
	client := wakeTestClient{call: func(ctx context.Context, req cli.Request) (cli.Reply, error) {
		if req.Operation == "message.read" {
			reads++
			if reads == 2 {
				close(nextRead)
				select {
				case <-release:
				case <-ctx.Done():
					return cli.Reply{}, ctx.Err()
				}
			}
			return cli.Reply{Code: contract.CodeOK, Data: inbox}, nil
		}
		if req.Operation == "wake.status" {
			return cli.Reply{Code: contract.CodeOK, Data: json.RawMessage(`{"sessions":[{"session":"` + sessionID + `","preferences":{"wake":"on"}}]}`)}, nil
		}
		return cli.Reply{Code: contract.CodeOK}, nil
	}}
	peer := mcpPeer{out: make(chan outputLine)}
	s := supervisor{client: client, conversation: conversation, peer: peer, log: &diagnostic{out: io.Discard}, hold: hold, hinted: make(map[string]bool)}
	w := startWorker(ctx, func(ctx context.Context) {
		s.poll(ctx, sessionView{ID: sessionID}, intervals{25 * time.Millisecond, time.Second, 1}, make(chan contract.Code), &preferenceCache{})
	})
	defer w.stop()
	// Reaching the next read proves the previous decision completed while
	// held. An erroneous notification blocks the poller before that read.
	select {
	case <-peer.out:
		t.Fatal("held delivery was hinted")
	case <-nextRead:
	case <-ctx.Done():
		t.Fatal("held poll cycle did not complete")
	}
	hold.active.Store(false)
	close(release)
	line := awaitEvent(t, ctx, peer.out, "delivery hint after releasing the hold")
	defer close(line.written)
	meta := line.message.Params.(map[string]any)["meta"].(map[string]any)
	if !reflect.DeepEqual(meta["deliveries"], []string{deliveryID}) {
		t.Fatal("releasing the hold did not hint the pending delivery")
	}
}
