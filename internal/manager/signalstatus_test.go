package manager

import (
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/storage"
)

// A told session's role orders it in the status.
func (d *timerDeps) Session(_ *storage.Tx, id string) (core.SessionView, bool, error) {
	i := slices.IndexFunc(d.present, func(session core.SessionView) bool { return session.ID == id })
	if i < 0 {
		return core.SessionView{}, false, nil
	}
	return d.present[i], true, nil
}

// statusOf reads signal.status as JSON and decoded.
type statusData struct {
	Signals []struct {
		Level    string
		Episode  int
		Projects []struct {
			Project, Stage string
			LeadStepEnds   *string `json:"lead_step_ends"`
			Lead           *signalTold
			Told           []struct {
				Session, Delivery string
				Acknowledged      bool
			}
		}
	}
	Producers []string
	Types     []json.RawMessage
}

func (f *timerFixture) status() (string, statusData) {
	f.t.Helper()
	var raw []byte
	if err := f.store.View(func(tx *storage.Tx) error {
		result, err := f.service.signalStatus(&op.Call{Tx: tx, Now: f.clock.at})
		if err == nil && result.Code != contract.CodeOK {
			err = fmt.Errorf("code %s", result.Code)
		}
		if err == nil {
			raw, err = json.Marshal(result.Data)
		}
		return err
	}); err != nil {
		f.t.Fatal(err)
	}
	var data statusData
	if err := json.Unmarshal(raw, &data); err != nil {
		f.t.Fatal(err)
	}
	return string(raw), data
}

// matches fails unless the status names, for every session, exactly the last
// delivery it was sent and whether that delivery is acknowledged, in role
// then session order (lead, reviewer, worker), and nobody who was sent nothing.
func (f *timerFixture) matches(step, stage string, data statusData) {
	f.t.Helper()
	last := map[string]string{}
	for i, p := range f.deps.published {
		for j, session := range p.to {
			last[session] = fmt.Sprintf("d-%024d%02d", i+1, j)
		}
	}
	var want []string
	for _, session := range []string{sid(10), sid(13), sid(12), sid(11)} {
		if id, sent := last[session]; sent {
			want = append(want, fmt.Sprintf("%s %s %t", session, id, f.acked[id]))
		}
	}
	if len(data.Signals) != 1 || len(data.Signals[0].Projects) != 1 {
		f.t.Fatalf("%s: signals %+v", step, data.Signals)
	}
	var got []string
	for _, told := range data.Signals[0].Projects[0].Told {
		got = append(got, fmt.Sprintf("%s %s %t", told.Session, told.Delivery, told.Acknowledged))
	}
	if !slices.Equal(got, want) || data.Signals[0].Projects[0].Stage != stage {
		f.t.Fatalf("%s: stage %s, told\n%v\nwant %s and the messages sent\n%v", step, data.Signals[0].Projects[0].Stage, got, stage, want)
	}
}

// Risk (FR-022): the status shows a delivery other than the one a session
// holds, hides who acknowledged, lists a session that was sent nothing, or
// carries a store detail or a credential's hash.
func TestSignalStatusMatchesTheMessagesSent(t *testing.T) {
	f, deps := newTimerFixture(t)
	f.service.deps.Producers = func(*storage.Tx) (any, error) { return []string{"example-producer-view"}, nil }
	raw, data := f.status()
	if want := `{"producers":["example-producer-view"],"signals":[],"types":[{"notice":{"deliver":"leads"},"type":"power","urgent":{"deliver":"leads_then_seats","lead_step_seconds":120}}]}`; raw != want {
		t.Fatalf("with nothing reported:\n%s\nwant\n%s", raw, want)
	}

	f.must(f.report(0, core.SignalUrgent, 0, 900))
	raw, data = f.status()
	if want := `{"producers":["example-producer-view"],"signals":[{"type":"power","episode":1,"level":"urgent","reported":"urgent",` +
		`"observed_at":"` + at(0) + `","raised_at":"` + at(0) + `","deadline":"` + at(900) + `","sent_deadline":"` + at(900) + `","short_warning":false,` +
		`"expires_at":"` + at(1800) + `","settling":null,"projects":[{"project":"alpha","stage":"lead_told","lead_step_ends":"` + at(120) + `",` +
		`"lead":{"session":"` + sid(10) + `","delivery":"d-00000000000000000000000100"},` +
		`"told":[{"session":"` + sid(10) + `","delivery":"d-00000000000000000000000100","acknowledged":false}]}]}],` +
		`"types":[{"notice":{"deliver":"leads"},"type":"power","urgent":{"deliver":"leads_then_seats","lead_step_seconds":120}}]}`; raw != want {
		t.Fatalf("after the urgent report:\n%s\nwant\n%s", raw, want)
	}
	f.matches("the lead is told", stageLeadTold, data)

	// The lead step ends with the lead silent: the seats are told.
	f.sweep(120)
	_, data = f.status()
	f.matches("the seats are told", stageSeatsTold, data)
	if p := data.Signals[0].Projects[0]; p.LeadStepEnds != nil || len(p.Told) != 3 {
		t.Fatalf("after the lead step: %+v", p)
	}

	// The lead and one seat acknowledge. The status shows each.
	f.acked["d-00000000000000000000000100"], f.acked["d-00000000000000000000000201"] = true, true
	_, data = f.status()
	f.matches("two acknowledge", stageSeatsTold, data)

	// Expiry: everyone told holds a new delivery, not yet acknowledged.
	f.sweep(1800)
	_, data = f.status()
	f.matches("unknown", stageSeatsTold, data)
	if data.Signals[0].Level != core.SignalUnknown {
		t.Fatalf("level %s", data.Signals[0].Level)
	}

	// A new lead arrives and is listed first with the old lead, by role.
	deps.leads["alpha"] = sid(13)
	deps.present = append(deps.present, core.SessionView{ID: sid(13), Project: "alpha", Role: "lead", State: "idle"})
	if err := f.store.Update(func(tx *storage.Tx) error {
		tx.SetNow(testTime.Add(1900 * time.Second))
		tx.Change(storage.Change{By: "command", Name: "governance.acknowledge"})
		return f.service.LeadArrived(tx, "alpha", sid(13), tx.Now())
	}); err != nil {
		t.Fatal(err)
	}
	_, data = f.status()
	f.matches("a lead arrives", stageSeatsTold, data)
	if lead := data.Signals[0].Projects[0].Lead; lead == nil || lead.Session != sid(13) || len(data.Signals[0].Projects[0].Told) != 4 {
		t.Fatalf("after the arrival: %+v", data.Signals[0].Projects[0])
	}

	// The clear ends the episode: no project is left, and the record stays.
	f.must(f.report(2000, core.SignalClear, 2000, 0))
	f.sweep(2120)
	raw, data = f.status()
	if len(data.Signals) != 1 || data.Signals[0].Level != core.SignalClear || len(data.Signals[0].Projects) != 0 || !strings.Contains(raw, `"projects":[]`) {
		t.Fatalf("after the clear: %s", raw)
	}
	for _, word := range []string{"hash", "sha256", "secret", "bearer", "revision", "last_change", `"id"`} {
		if strings.Contains(raw, word) {
			t.Fatalf("the status carries %q: %s", word, raw)
		}
	}
}

// Risk (FR-022, C-001): signal.status is declared so that a producer or a
// session credential reaches it, or so that it takes a body or a retry key.
func TestSignalStatusDeclaration(t *testing.T) {
	f, _ := newTimerFixture(t)
	index := slices.IndexFunc(f.service.Ops(), func(o op.Op) bool { return o.Name == "signal.status" })
	if index < 0 {
		t.Fatal("signal.status is not declared")
	}
	status := f.service.Ops()[index]
	policy := status.Policy(nil, op.Principal{Kind: op.Operator})
	if status.Method != http.MethodGet || status.Bearers != op.Operator || status.LocalOnly || status.Owner != "manager" || status.OK != http.StatusOK ||
		status.Shape.Kind != contract.ObjectKind || len(status.Shape.Members) != 0 || policy.Header != op.HeaderForbidden || policy.Key != op.KeyNone {
		t.Fatalf("declared %+v with policy %+v", status, policy)
	}
	// A policy that is off lists no type.
	f.deps.off = true
	f.service.deps.Producers = func(*storage.Tx) (any, error) { return []string{}, nil }
	if raw, _ := f.status(); raw != `{"producers":[],"signals":[],"types":[]}` {
		t.Fatalf("with the type off: %s", raw)
	}
}
