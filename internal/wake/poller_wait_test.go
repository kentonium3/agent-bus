package wake

import (
	"context"
	"encoding/json"
	"io"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/kentonium3/agent-bus/internal/cli"
	"github.com/kentonium3/agent-bus/internal/contract"
)

// waitInbox answers message.read as the server does: a read returns the items
// after its cursor, and is held for wait_seconds only while there are none.
type waitInbox struct {
	mu     sync.Mutex
	items  []object
	added  chan struct{}
	wake   string
	sweeps []time.Duration // when each read without a cursor was made
	reads  int
	start  time.Time
}

func (b *waitInbox) add(item object) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.items = append(b.items, item)
	slices.SortFunc(b.items, func(x, y object) int { return itemSequence(x) - itemSequence(y) })
	close(b.added)
	b.added = make(chan struct{})
}

func itemSequence(item object) int { return item["message"].(object)["sequence"].(int) }

func (b *waitInbox) call(ctx context.Context, req cli.Request) (cli.Reply, error) {
	reply := cli.Reply{Code: contract.CodeOK}
	switch req.Operation {
	case "wake.status":
		reply.Data, _ = json.Marshal(wakeStatusFixture("silent", b.wake, false, nil))
	case "message.read":
		b.mu.Lock()
		b.reads++
		if req.Query["after"] == "" {
			b.sweeps = append(b.sweeps, time.Since(b.start))
		}
		b.mu.Unlock()
		after, _ := strconv.Atoi(req.Query["after"])
		seconds, _ := strconv.Atoi(req.Query["wait_seconds"])
		expired := time.After(time.Duration(seconds) * time.Second)
		for done := false; ; {
			b.mu.Lock()
			page, added := []object{}, b.added
			for _, item := range b.items {
				if itemSequence(item) > after {
					page = append(page, item)
				}
			}
			b.mu.Unlock()
			if len(page) > 0 || done {
				reply.Data, _ = json.Marshal(object{"items": page, "more": false})
				return reply, nil
			}
			select {
			case <-added:
			case <-expired:
				done = true
			case <-ctx.Done():
				return cli.Reply{}, ctx.Err()
			}
		}
	}
	return reply, nil
}

// Risk: a seat with anything in its inbox, such as the request it is working
// on, notices a new message only at its next heartbeat (agent-bus#363).
func TestBusyInboxWakesAtOnce(t *testing.T) {
	const heartbeat = 30 * time.Second
	const third = "d-00000000000000000000000003"
	type arrival struct {
		at   time.Duration
		item object
	}
	for _, tc := range []struct {
		name     string
		wake     string
		arrivals []arrival
		want     map[string]time.Duration // when each delivery must be hinted, at the latest
		sweeps   int                      // the most full sweeps allowed in 95 s
	}{
		{"new message while a request is open", "on",
			[]arrival{{0, itemFixture(deliveryID, "leased", 1)}, {31 * time.Second, itemFixture(anotherDelivery, "pending", 2)}},
			map[string]time.Duration{anotherDelivery: 31 * time.Second}, 6},
		{"second message right after a wake", "on",
			[]arrival{{0, itemFixture(deliveryID, "pending", 1)}, {time.Second, itemFixture(anotherDelivery, "pending", 2)}},
			map[string]time.Duration{deliveryID: 0, anotherDelivery: time.Second}, 7},
		// Re-acknowledging a directive can reveal a lower sequence, which no
		// read after the last one returns.
		{"revealed lower sequence", "on",
			[]arrival{{0, itemFixture(deliveryID, "leased", 5)}, {time.Second, itemFixture(anotherDelivery, "pending", 2)},
				{20 * time.Second, itemFixture(third, "leased", 6)}},
			map[string]time.Duration{anotherDelivery: 30 * time.Second}, 7},
		{"suppressed items do not spin", "off",
			[]arrival{{0, itemFixture(deliveryID, "pending", 1)}, {time.Second, itemFixture(anotherDelivery, "pending", 2)}},
			nil, 5},
	} {
		t.Run(tc.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				inbox := &waitInbox{added: make(chan struct{}), wake: tc.wake, start: time.Now()}
				peer := mcpPeer{out: make(chan outputLine)}
				s := supervisor{client: wakeTestClient{call: inbox.call}, conversation: conversation, peer: peer,
					log: &diagnostic{out: io.Discard}, hinted: make(map[string]bool)}
				ctx, cancel := context.WithTimeout(t.Context(), 95*time.Second)
				defer cancel()
				if tc.arrivals[0].at == 0 {
					inbox.add(tc.arrivals[0].item)
					tc.arrivals = tc.arrivals[1:]
				}
				poller := startWorker(ctx, func(ctx context.Context) {
					s.poll(ctx, sessionView{ID: sessionID}, intervals{heartbeat: heartbeat}, nil, &preferenceCache{})
				})
				defer poller.stop()
				go func() {
					for _, next := range tc.arrivals {
						time.Sleep(next.at - time.Since(inbox.start))
						inbox.add(next.item)
					}
				}()
				hinted := map[string]time.Duration{}
				for ctx.Err() == nil {
					select {
					case line := <-peer.out:
						for _, id := range strings.Split(line.message.Params.(map[string]any)["meta"].(map[string]string)["deliveries"], ",") {
							hinted[id] = time.Since(inbox.start)
						}
						close(line.written)
					case <-ctx.Done():
					}
				}
				poller.stop()
				if len(hinted) != len(tc.want) {
					t.Fatalf("hinted %v, want %v", hinted, tc.want)
				}
				for id, latest := range tc.want {
					if at, ok := hinted[id]; !ok || at > latest {
						t.Errorf("%s hinted at %v (%v), want by %v", id, at, ok, latest)
					}
				}
				if len(inbox.sweeps) > tc.sweeps || inbox.reads > 2*tc.sweeps {
					t.Errorf("%d reads, full sweeps at %v, want at most %d sweeps", inbox.reads, inbox.sweeps, tc.sweeps)
				}
				for i, at := range append(slices.Clone(inbox.sweeps), 95*time.Second)[1:] {
					if at-inbox.sweeps[i] > heartbeat {
						t.Errorf("no full sweep between %v and %v", inbox.sweeps[i], at)
					}
				}
			})
		})
	}
}
