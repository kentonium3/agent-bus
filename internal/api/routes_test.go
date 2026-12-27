package api

import (
	"fmt"
	"testing"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/platform"
	"github.com/kentonium3/agent-bus/internal/storage/storagetest"
)

func TestTransportTable(t *testing.T) {
	store := storagetest.TempStore(t, Families(), nil)
	app := wire(store, store.Owner("membership"), platform.SystemClock{}, testOrigin, "example", nil, t.TempDir(), Config{settings: settingsWith(t, nil)})
	table := routes(append(healthOps(), app.Ops...))
	if len(table) != 72 {
		t.Errorf("registered %d routes, want 72", len(table))
	}
	for _, row := range []struct {
		name, method, path string
		ok                 int
	}{
		{"controller.status", "GET", "/v1/controller/status", 200},
		{"controller.snapshot", "POST", "/v1/controller/snapshot", 200},
		{"health.live", "GET", "/v1/health/live", 200},
		{"health.ready", "GET", "/v1/health/ready", 200},
		{"identity.issue", "POST", "/v1/identity/issue", 201},
		{"identity.register", "POST", "/v1/identity/register", 201},
		{"identity.revoke", "POST", "/v1/identity/revoke", 200},
		{"governance.plan", "POST", "/v1/governance/plan", 200},
		{"governance.publish", "POST", "/v1/governance/publish", 200},
		{"project.configure", "POST", "/v1/project/configure", 200},
		{"seat.configure", "POST", "/v1/seat/configure", 200},
		{"seat.start", "POST", "/v1/seat/start", 200},
		{"seat.report", "POST", "/v1/seat/report", 200},
		{"seat.renew", "POST", "/v1/seat/renew", 200},
		{"seat.pause", "POST", "/v1/seat/pause", 200},
		{"seat.status", "GET", "/v1/seat/status", 200},
		{"seat.questions", "GET", "/v1/seat/questions", 200},
		{"session.stop", "POST", "/v1/session/stop", 200},
		{"session.join", "POST", "/v1/session/join", 200},
		{"governance.acknowledge", "POST", "/v1/governance/acknowledge", 200},
		{"join.choices", "GET", "/v1/join/choices", 200},
		{"commitment.create", "POST", "/v1/commitment/create", 201},
		{"commitment.read", "GET", "/v1/commitment/read", 200},
		{"commitment.keep", "POST", "/v1/commitment/keep", 200},
		{"commitment.withdraw", "POST", "/v1/commitment/withdraw", 200},
		{"commitment.pause", "POST", "/v1/commitment/pause", 200},
		{"commitment.resume", "POST", "/v1/commitment/resume", 200},
		{"wait.declare", "POST", "/v1/wait/declare", 201},
		{"wait.renew", "POST", "/v1/wait/renew", 200},
		{"wait.clear", "POST", "/v1/wait/clear", 200},
		{"event.report", "POST", "/v1/event/report", 200},
		{"wait.list", "GET", "/v1/wait/list", 200},
		{"session.refresh", "POST", "/v1/session/refresh", 200},
		{"session.leave", "POST", "/v1/session/leave", 200},
		{"session.status", "GET", "/v1/session/status", 200},
		{"session.remove", "POST", "/v1/session/remove", 200},
		{"wake.configure", "POST", "/v1/wake/configure", 200},
		{"wake.handover_claim", "POST", "/v1/wake/handover-claim", 200},
		{"wake.handover_confirm", "POST", "/v1/wake/handover-confirm", 200},
		{"wake.status", "GET", "/v1/wake/status", 200},
		{"wake.self", "GET", "/v1/wake/self", 200},
		{"observation.report", "POST", "/v1/observation/report", 200},
		{"message.send", "POST", "/v1/message/send", 201},
		{"message.reply", "POST", "/v1/message/reply", 201},
		{"message.read", "GET", "/v1/message/read", 200},
		{"message.ack", "POST", "/v1/message/ack", 200},
		{"message.plan", "GET", "/v1/message/plan", 200},
		{"message.delivery", "GET", "/v1/message/delivery", 200},
		{"message.reconcile", "POST", "/v1/message/reconcile", 200},
		{"work.assign", "POST", "/v1/work/assign", 201},
		{"work.begin", "POST", "/v1/work/begin", 200},
		{"work.defer", "POST", "/v1/work/defer", 200},
		{"work.finish", "POST", "/v1/work/finish", 201},
		{"work.cancel", "POST", "/v1/work/cancel", 200},
		{"work.read", "GET", "/v1/work/read", 200},
		{"capacity.request", "POST", "/v1/capacity/request", 200},
		{"capacity.read", "GET", "/v1/capacity/read", 200},
		{"project.roster", "GET", "/v1/project/roster", 200},
		{"identity.renew", "POST", "/v1/identity/renew", 200},
		{"identity.list", "GET", "/v1/identity/list", 200},
		{"signal.issue", "POST", "/v1/signal/issue", 201},
		{"signal.revoke", "POST", "/v1/signal/revoke", 200},
		{"signal.emit", "POST", "/v1/signal/emit", 200},
		{"signal.status", "GET", "/v1/signal/status", 200},
		{"project.limits", "GET", "/v1/project/limits", 200},
		{"governance.inspect", "GET", "/v1/governance/inspect", 200},
		{"governance.status", "GET", "/v1/governance/status", 200},
		{"program.configure", "POST", "/v1/program/configure", 200},
		{"program.read", "GET", "/v1/program/read", 200},
		{"program.status", "GET", "/v1/program/status", 200},
		{"session.offer", "POST", "/v1/session/offer", 200},
		{"session.cancel", "POST", "/v1/session/cancel", 200},
	} {
		got, exists := table[row.path]
		if !exists {
			t.Fatalf("route %s is missing", row.path)
		}
		if got.Name != row.name || got.Method != row.method || got.OK != row.ok {
			t.Errorf("%s: got %s %s %d", row.path, got.Name, got.Method, got.OK)
		}
		delete(table, row.path)
	}
	if len(table) != 0 {
		t.Fatal("a registered route does not match the Transport table")
	}
}

// Risk: a route added later takes a producer credential together with another
// kind, which would put it in another lockout class, or takes one from another
// host. Every registered route is read, so the emit route is covered when it
// arrives. The producer tests cover the refusals themselves.
func TestProducerRoutesAreExclusiveAndLocal(t *testing.T) {
	store := storagetest.TempStore(t, Families(), nil)
	app := wire(store, store.Owner("membership"), platform.SystemClock{}, testOrigin, "example", nil, t.TempDir(), Config{settings: settingsWith(t, nil)})
	for _, operation := range append(healthOps(), app.Ops...) {
		if err := checkProducerRoute(operation); err != nil {
			t.Error(err)
		}
	}
	emit := testOp("test.producer", "POST", op.Producer)
	emit.LocalOnly = true
	if err := checkProducerRoute(emit); err != nil {
		t.Error(err)
	}
	for name, mutate := range map[string]func(*op.Op){
		"not local":     func(o *op.Op) { o.LocalOnly = false },
		"with operator": func(o *op.Op) { o.Bearers |= op.Operator },
		"with session":  func(o *op.Op) { o.Bearers |= op.Session },
	} {
		candidate := emit
		mutate(&candidate)
		if checkProducerRoute(candidate) == nil {
			t.Errorf("%s: a faulty producer route was accepted", name)
		}
	}
}

func checkProducerRoute(operation op.Op) error {
	if operation.Bearers&op.Producer != 0 && (operation.Bearers != op.Producer || !operation.LocalOnly) {
		return fmt.Errorf("%s takes a producer credential but is not producer-only and local-only", operation.Name)
	}
	return nil
}

func TestInvalidRouteDescriptors(t *testing.T) {
	valid := testOp("example.some_verb", "POST", op.Operator)
	if got := routes([]op.Op{valid})["/v1/example/some-verb"]; got.Name != valid.Name {
		t.Fatal("verb underscore was not translated")
	}
	for name, mutate := range map[string]func(*op.Op){
		"duplicate": func(*op.Op) {},
		"method":    func(o *op.Op) { o.Method = "" },
		"shape":     func(o *op.Op) { o.Shape = nil },
		"handler":   func(o *op.Op) { o.Handle = nil },
		"both":      func(o *op.Op) { o.Outside = o.Handle },
		"outside bearer": func(o *op.Op) {
			o.Outside, o.Handle, o.Bearers = o.Handle, nil, op.Base
		},
		"outside policy": func(o *op.Op) {
			o.Outside, o.Handle, o.Policy = o.Handle, nil, keyedPolicy(op.RenewNever)
		},
	} {
		t.Run(name, func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Fatal("invalid descriptor accepted")
				}
			}()
			candidate := valid
			mutate(&candidate)
			routes([]op.Op{valid, candidate})
		})
	}
}
