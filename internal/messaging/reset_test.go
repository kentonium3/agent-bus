package messaging

import (
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/storage"
)

func (f *fakeStallHook) RestoreStalled(tx *storage.Tx, ref core.DeliveryRef, at time.Time) error {
	return f.Stalled(tx, ref, core.RuleDeliveryStalled, at)
}

func mustLoadWP10Delivery(t *testing.T, f *workTest, tx *storage.Tx, id string) deliveryRecord {
	t.Helper()
	d, found, err := f.service.loadDelivery(tx, id)
	if err != nil || !found {
		t.Fatalf("load delivery %s: found %t, error %v", id, found, err)
	}
	return d
}

func TestStallOpenWork(t *testing.T) {
	f := newWorkTest(t)
	stalledRequest, stalled := f.assign(nil)
	f.begin(stalled)
	f.stall()
	closedRequest, closed := f.assign(nil)
	f.begin(closed)
	f.finish(closedRequest.ID)
	pendingRequest, pending := f.assign(nil)
	leasedRequest, leased := f.assign(nil)
	f.begin(leased)

	cases := []struct {
		request, delivery string
		writes            uint64
	}{
		{pendingRequest.ID, pending, 2},
		{leasedRequest.ID, leased, 1},
		{stalledRequest.ID, stalled, 1},
		{closedRequest.ID, closed, 0},
	}
	beforeDeliveries := map[string]deliveryRecord{}
	beforeObligations := map[string]obligationRecord{}
	deadline := deadlineKey(exampleTime.Add(900*time.Second), core.RuleNotBegun, pending)
	f.view(func(tx *storage.Tx) error {
		for _, tc := range cases {
			beforeDeliveries[tc.delivery] = mustLoadWP10Delivery(t, f, tx, tc.delivery)
			o, found, err := f.service.loadObligation(tx, tc.request, workerID)
			if err != nil || !found {
				t.Fatalf("load obligation: found %t, error %v", found, err)
			}
			beforeObligations[tc.request] = o
		}
		_, found, err := f.service.owned.In(tx).Get("deadlines", deadline)
		if err != nil || !found {
			t.Fatalf("pending deadline: found %t, error %v", found, err)
		}
		return nil
	})

	now := exampleTime.Add(time.Minute)
	alerts := map[string]uint64{}
	// WP13's Reset integration test covers manager publication with no live lead.
	f.service.SetStallHook(&fakeStallHook{StalledFunc: func(tx *storage.Tx, ref core.DeliveryRef, rule string, at time.Time) error {
		before, found := beforeDeliveries[ref.ID]
		if !found || ref.Recipient != workerID || ref.Request == nil || *ref.Request != before.Message.ID ||
			ref.MessageID != before.Message.ID || ref.Sequence != before.Message.Sequence || ref.Project != exampleProject ||
			rule != core.RuleDeliveryStalled || !at.Equal(now) || alerts[ref.ID] != 0 {
			t.Fatalf("unexpected stall hook call: %+v, %q, %v", ref, rule, at)
		}
		state, err := f.service.DeliveryState(tx, ref.ID)
		if err != nil || state.Consumption != "stalled" {
			t.Fatalf("delivery state in stall hook: %+v, %v", state, err)
		}
		alerts[ref.ID] = state.Episode
		return nil
	}})
	restore := func(want int) {
		t.Helper()
		f.update(func(tx *storage.Tx) error {
			tx.SetNow(now)
			before := tx.CurrentChange()
			got, err := f.service.StallOpenWork(tx, now)
			if err != nil || got != want || tx.CurrentChange() != before {
				t.Fatalf("StallOpenWork = %d, %v, want %d and prior attribution restored", got, err, want)
			}
			return nil
		})
	}
	restore(3)
	generation := f.generation()
	if len(alerts) != 3 || alerts[stalled] != beforeDeliveries[stalled].ClaimEpoch ||
		alerts[pending] != beforeDeliveries[pending].ClaimEpoch+1 || alerts[leased] != beforeDeliveries[leased].ClaimEpoch {
		t.Fatalf("unexpected restore stall episodes: %v", alerts)
	}

	// The same session still has inbox history but cannot obtain either claim.
	inbox := f.messagingTest.ok("message.read", principal(workerID), nil, map[string]string{"kind": "request"})
	items := inbox.Data.(data)["items"].([]inboxItem)
	if len(items) != 3 {
		t.Fatalf("got %d open inbox items, want 3", len(items))
	}
	for _, item := range items {
		if item.Delivery.Consumption != "stalled" {
			t.Fatalf("recipient was offered work after restore: %+v", item.Delivery)
		}
	}
	for _, id := range []string{pending, leased} {
		f.refuse("work.begin", workerID, data{"delivery": id}, contract.CodeStateConflict, nil)
	}

	f.view(func(tx *storage.Tx) error {
		for _, tc := range cases {
			want := beforeDeliveries[tc.delivery]
			if tc.writes != 0 {
				want.Consumption = "stalled"
				want.Revision += tc.writes
				want.Generation = generation
				want.UpdatedAt = contract.FormatTime(now)
				want.LastChange = storage.Change{By: "rule", Name: "restore"}
				want.Stall = &stallRecord{Rule: core.RuleDeliveryStalled, Since: contract.FormatTime(now)}
				if tc.delivery == pending {
					want.ClaimEpoch++
					want.Claim = &claimRecord{Holder: workerID, ClaimEpoch: want.ClaimEpoch}
				}
			}
			raw, found, err := f.service.owned.In(tx).Get("deliveries", []any{tc.delivery})
			if err != nil || !found {
				t.Fatalf("delivery after restore: found %t, error %v", found, err)
			}
			if _, refusal := contract.Decode(raw, deliveryStoreShape); refusal != nil {
				t.Fatalf("delivery after restore fails the registered shape: %+v", refusal)
			}
			d := mustLoadWP10Delivery(t, f, tx, tc.delivery)
			if !reflect.DeepEqual(d, want) {
				t.Fatalf("delivery after restore: %+v, want %+v", d, want)
			}
			o, found, err := f.service.loadObligation(tx, tc.request, workerID)
			if err != nil || !found || !reflect.DeepEqual(o, beforeObligations[tc.request]) {
				t.Fatalf("obligation changed: %+v, %t, %v", o, found, err)
			}
		}
		_, found, err := f.service.owned.In(tx).Get("deadlines", deadline)
		if err != nil || found {
			t.Fatalf("deadline after restore: found %t, error %v", found, err)
		}
		claims, err := f.service.HeldClaims(tx, workerID)
		if err != nil || len(claims) != 0 {
			t.Fatalf("claims after restore: %v, %v", claims, err)
		}
		return nil
	})
}

func TestStallOpenWorkRejectsInconsistentDelivery(t *testing.T) {
	for _, state := range []string{"missing", "acknowledged", "withdrawn"} {
		t.Run(state, func(t *testing.T) {
			f := newWorkTest(t)
			_, id := f.assign(nil)
			f.update(func(tx *storage.Tx) error {
				if state == "missing" {
					return f.service.owned.In(tx).Delete("deliveries", []any{id})
				}
				d := mustLoadWP10Delivery(t, f, tx, id)
				d.Consumption = state
				return f.service.saveDelivery(tx, &d)
			})
			generation := f.generation()
			err := f.store.Update(func(tx *storage.Tx) error {
				stamp(tx)
				_, err := f.service.StallOpenWork(tx, exampleTime)
				return err
			})
			if err == nil || !strings.Contains(err.Error(), id) || f.generation() != generation {
				t.Fatalf("inconsistent delivery restore: error %v, want delivery ID and unchanged generation", err)
			}
		})
	}
}
