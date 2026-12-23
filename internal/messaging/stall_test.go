package messaging

import (
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/storage"
)

func seedClaim(t *testing.T, f *messagingTest, ref core.DeliveryRef, epoch uint64) {
	t.Helper()
	f.update(func(tx *storage.Tx) error {
		d, ok, err := f.service.loadDelivery(tx, ref.ID)
		if err != nil || !ok {
			t.Fatalf("load delivery: found=%v, err=%v", ok, err)
		}
		d.Consumption, d.ClaimEpoch = "leased", epoch
		d.Claim = &claimRecord{Holder: d.Recipient, ClaimEpoch: epoch}
		return f.service.saveDelivery(tx, &d)
	})
}

func TestStallHeldByCommitsWithExpiryRefusal(t *testing.T) {
	f := newMessagingTest(t)
	first := f.publish("request", workerID).Deliveries[0]
	pending := f.publish("request", workerID).Deliveries[0]
	second := f.publish("request", workerID).Deliveries[0]
	seedClaim(t, f, second, 3)
	seedClaim(t, f, first, 1)
	f.checkRequiredMessage(first.Sequence, false, func() error {
		return f.store.Update(func(tx *storage.Tx) error {
			stamp(tx)
			_, err := f.service.StallHeldBy(tx, workerID, exampleTime)
			return err
		})
	})
	start := f.generation()
	f.view(func(tx *storage.Tx) error {
		claims, err := f.service.HeldClaims(tx, workerID)
		want := []core.HeldClaim{{DeliveryID: first.ID, RequestSequence: first.Sequence},
			{DeliveryID: second.ID, RequestSequence: second.Sequence}}
		if err != nil || !reflect.DeepEqual(claims, want) {
			t.Fatalf("held claims = %+v, %v, want %+v", claims, err, want)
		}
		return nil
	})

	at := exampleTime.Add(-time.Second)
	var active *storage.Tx
	var alerts []string
	f.service.SetStallHook(&fakeStallHook{StalledFunc: func(tx *storage.Tx, ref core.DeliveryRef, rule string, when time.Time) error {
		if tx != active || rule != core.RuleDeliveryStalled || !when.Equal(at) {
			t.Fatalf("unexpected stall transaction, rule or time: %v, %s, %v", tx == active, rule, when)
		}
		state, err := f.service.DeliveryState(tx, ref.ID)
		if err != nil {
			return err
		}
		wantRef := []core.DeliveryRef{first, second}[len(alerts)]
		wantEpisode := []uint64{1, 3}[len(alerts)]
		if !reflect.DeepEqual(ref, wantRef) || state != (core.DeliveryState{
			Consumption: "stalled", Episode: wantEpisode, Project: exampleProject, Request: wantRef.MessageID,
		}) {
			t.Fatalf("expected stalled delivery before hook, got %+v and %+v", ref, state)
		}
		alertID, err := f.service.PublishAlert(tx, ref.Project, leadID, core.AlertEvent{
			Rule: rule, Delivery: ref.ID, Request: ref.Request, Episode: state.Episode,
		}, when)
		alerts = append(alerts, alertID)
		return err
	}})
	expired := contract.Refuse(contract.CodeSessionExpired).Committing()
	err := f.store.Update(func(tx *storage.Tx) error {
		stamp(tx)
		active = tx
		before := tx.CurrentChange()
		effects, err := f.service.StallHeldBy(tx, workerID, at)
		want := []contract.Effect{{Kind: "work_claim", Target: first.ID, Result: "applied"},
			{Kind: "work_claim", Target: second.ID, Result: "applied"}}
		if err != nil || !reflect.DeepEqual(effects, want) || tx.CurrentChange() != before {
			t.Fatalf("stall effects = %+v, %v, want %+v and restored change", effects, err, want)
		}
		return expired
	})
	if !errors.Is(err, expired) || f.generation() != start+1 || len(alerts) != 2 {
		t.Fatalf("expiry result = %v, generation advance = %d, alerts = %d", err, f.generation()-start, len(alerts))
	}

	f.view(func(tx *storage.Tx) error {
		for i, ref := range []core.DeliveryRef{first, second} {
			d, ok, err := f.service.loadDelivery(tx, ref.ID)
			if err != nil || !ok || d.Consumption != "stalled" || d.Claim == nil || d.Claim.Holder != workerID ||
				d.Claim.ClaimEpoch != d.ClaimEpoch || d.LastChange != (storage.Change{By: "rule", Name: core.RuleHolderGone}) {
				t.Fatalf("stalled delivery = %+v, %v", d, err)
			}
			if _, ok, err := f.service.owned.In(tx).Get("inbox", inboxKey(&d)); err != nil || !ok {
				t.Fatalf("stall lost inbox entry: found=%v, err=%v", ok, err)
			}
			m, ok, err := f.service.loadMessageByID(tx, alerts[i])
			if err != nil || !ok || m.Alert == nil || m.Alert.Delivery != ref.ID || m.Generation != d.Generation {
				t.Fatalf("atomic stall alert = %+v, %v", m, err)
			}
		}
		state, err := f.service.DeliveryState(tx, pending.ID)
		if err != nil || state != (core.DeliveryState{
			Consumption: "pending", Episode: 1, Project: exampleProject, Request: pending.MessageID,
		}) {
			t.Fatalf("pending state = %+v, %v", state, err)
		}
		return nil
	})
	f.update(func(tx *storage.Tx) error {
		effects, err := f.service.StallHeldBy(tx, workerID, at)
		if err != nil || effects == nil || len(effects) != 0 || tx.Generation() != start+1 {
			t.Fatalf("second stall changed state: %+v, %v", effects, err)
		}
		return nil
	})
}

func TestNotBegunDueBounds(t *testing.T) {
	f := newMessagingTest(t)
	before := exampleTime.Add(time.Second)
	bound := before.Add(time.Second)
	future := bound.Add(time.Millisecond)
	first := f.publish("request", workerID).Deliveries[0]
	second := f.publish("request", workerID).Deliveries[0]
	third := f.publish("request", workerID).Deliveries[0]
	f.update(func(tx *storage.Tx) error {
		if err := f.service.addNotBegun(tx, third.ID, future); err != nil {
			return err
		}
		if err := f.service.addNotBegun(tx, second.ID, bound); err != nil {
			return err
		}
		return f.service.addNotBegun(tx, first.ID, before)
	})
	f.view(func(tx *storage.Tx) error {
		due, err := f.service.Due(tx, bound)
		want := []core.Due{
			{Deadline: before, Rule: core.RuleNotBegun, Subject: first.ID, Owner: "messaging"},
			{Deadline: bound, Rule: core.RuleNotBegun, Subject: second.ID, Owner: "messaging"},
		}
		if err != nil || !reflect.DeepEqual(due, want) {
			t.Fatalf("due = %+v, %v, want %+v", due, err, want)
		}
		return nil
	})
	f.update(func(tx *storage.Tx) error {
		if err := f.service.deleteNotBegun(tx, second.ID); err != nil {
			return err
		}
		due, err := f.service.Due(tx, bound)
		if err != nil || len(due) != 1 || due[0].Subject != first.ID {
			t.Fatalf("due after deleting by subject = %+v, %v", due, err)
		}
		return nil
	})
}

func TestDeleteNotBegunUsesAllStoredDeadlinesAfterPolicyChange(t *testing.T) {
	f := newWorkTest(t)
	f.update(func(tx *storage.Tx) error {
		return f.service.deleteNotBegun(tx, "absent-delivery")
	})
	seconds := 42
	policyReads := 0
	f.service.deps.Policy.(*fakePolicy).ExpiryFunc = func(*storage.Tx, string) (core.Expiry, bool, error) {
		policyReads++
		return core.Expiry{StallNotBegunSeconds: seconds}, true, nil
	}
	_, delivery := f.assign(nil)
	_, otherDelivery := f.assign(nil)
	firstDeadline := exampleTime.Add(42 * time.Second)
	secondDeadline := firstDeadline.Add(time.Second)
	otherRule := []any{uint64(firstDeadline.UnixMilli()), core.RuleDeliveryStalled, delivery}
	otherSubject := []any{uint64(firstDeadline.UnixMilli()), "not_begun", otherDelivery}
	f.update(func(tx *storage.Tx) error {
		if err := f.service.addNotBegun(tx, delivery, secondDeadline); err != nil {
			return err
		}
		return f.service.owned.In(tx).PutIndex("deadlines", otherRule, nil)
	})
	seconds = 60
	readsBeforeDelete := policyReads
	f.update(func(tx *storage.Tx) error {
		bucket := f.service.owned.In(tx)
		for _, deadline := range []time.Time{firstDeadline, secondDeadline} {
			_, found, err := bucket.Get("deadlines", []any{uint64(deadline.UnixMilli()), "not_begun", delivery})
			if err != nil || !found {
				t.Fatalf("target deadline %v missing before delete: found=%v, error=%v", deadline, found, err)
			}
		}
		return f.service.deleteNotBegun(tx, delivery)
	})
	if policyReads == 0 || policyReads != readsBeforeDelete {
		t.Fatalf("expiry policy reads before delete = %d, after = %d", readsBeforeDelete, policyReads)
	}
	f.view(func(tx *storage.Tx) error {
		var remaining [][]any
		err := f.service.owned.In(tx).Scan("deadlines", nil, func(key []any, _ []byte) error {
			remaining = append(remaining, key)
			return nil
		})
		if err != nil {
			return err
		}
		want := [][]any{otherRule, otherSubject}
		if !reflect.DeepEqual(remaining, want) {
			t.Fatalf("deadlines after delete = %v, want %v", remaining, want)
		}
		return nil
	})
}

func TestNotBegunPolicyEligibility(t *testing.T) {
	f := newWorkTest(t)
	failure := errors.New("policy read failed")
	// Risk: a default at the use site overrides the served value.
	for _, tc := range []struct {
		want time.Duration
		err  error
	}{{900, nil}, {42, nil}, {0, failure}} {
		f.service.deps.Policy.(*fakePolicy).ExpiryFunc = func(*storage.Tx, string) (core.Expiry, bool, error) {
			return core.Expiry{StallNotBegunSeconds: int(tc.want)}, true, tc.err
		}
		f.view(func(tx *storage.Tx) error {
			deadline, err := f.service.notBegunDeadline(tx, exampleProject, exampleTime)
			if !errors.Is(err, tc.err) || err == nil && !deadline.Equal(exampleTime.Add(tc.want*time.Second)) {
				t.Fatalf("not-begun deadline with policy %+v = %v, %v", tc, deadline, err)
			}
			return nil
		})
	}
}

func TestNotBegunAppliesOnlyToLiveOpenPendingWork(t *testing.T) {
	for _, tc := range []struct {
		name, consumption, obligation, session string
		epoch                                  uint64
		unarmed, alert                         bool
	}{
		{"live pending", "pending", "open", "idle", 0, false, true},
		{"gone at deadline", "pending", "open", "gone", 0, false, false},
		{"begun", "leased", "open", "working", 1, false, false},
		{"pending again with armed index", "pending", "open", "idle", 1, false, true},
		{"pending again without armed index does not alert", "pending", "open", "idle", 1, true, false},
		{"cancelled", "withdrawn", "cancelled", "idle", 0, false, false},
		{"missing obligation", "pending", "", "idle", 0, false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newMessagingTest(t)
			ref := f.publish("request", workerID).Deliveries[0]
			member := f.sessions[workerID]
			member.State = tc.session
			f.sessions[workerID] = member
			at := exampleTime.Add(time.Second)
			f.update(func(tx *storage.Tx) error {
				d, ok, err := f.service.loadDelivery(tx, ref.ID)
				if err != nil || !ok {
					t.Fatalf("load delivery: found=%v, err=%v", ok, err)
				}
				d.Consumption, d.ClaimEpoch = tc.consumption, tc.epoch
				if err := f.service.saveDelivery(tx, &d); err != nil {
					return err
				}
				if tc.obligation != "" {
					o := obligationRecord{
						RecordMeta: storage.RecordMeta{ID: ref.MessageID + "/" + workerID},
						Request:    ref.MessageID, Requester: leadID, Assignee: workerID, State: tc.obligation, Delivery: ref.ID,
					}
					if err := f.service.saveObligation(tx, &o); err != nil {
						return err
					}
				}
				if tc.unarmed {
					return f.service.deleteNotBegun(tx, ref.ID)
				}
				return f.service.addNotBegun(tx, ref.ID, at)
			})

			calls := 0
			f.service.SetStallHook(&fakeStallHook{StalledFunc: func(tx *storage.Tx, got core.DeliveryRef, rule string, when time.Time) error {
				calls++
				due, err := f.service.Due(tx, at)
				if !reflect.DeepEqual(got, ref) || rule != core.RuleNotBegun || !when.Equal(at) || len(due) != 0 || err != nil {
					t.Fatalf("invalid hook arguments or deadline remained: %+v, %s, %v, %+v, %v", got, rule, when, due, err)
				}
				return nil
			}})
			due := core.Due{Deadline: at, Rule: core.RuleNotBegun, Subject: ref.ID, Owner: "messaging"}
			before := f.generation()
			f.update(func(tx *storage.Tx) error { return f.service.Apply(tx, due) })
			generation := f.generation()
			wantGeneration := before
			if !tc.unarmed {
				wantGeneration++
			}
			if generation != wantGeneration {
				t.Fatalf("first Apply did not remove deadline: generation %d, want %d", generation, wantGeneration)
			}
			f.update(func(tx *storage.Tx) error { return f.service.Apply(tx, due) })
			wantCalls := 0
			if tc.alert {
				wantCalls = 1
			}
			if calls != wantCalls || f.generation() != generation {
				t.Fatalf("after repeated Apply: hook calls = %d, want %d, generation = %d, want %d", calls, wantCalls, f.generation(), generation)
			}
		})
	}
}

type handoverHoldTestMembers struct{ Members }

func (handoverHoldTestMembers) HandoverSeatHold(*storage.Tx, string) (string, bool, error) {
	return "", false, nil
}

func TestHandoverExpiryRejectsSampledEpochAfterReplacement(t *testing.T) {
	readErr := errors.New("expiry read failed")
	shared := newWorkTest(t)
	shared.service.deps.Members = handoverHoldTestMembers{shared.service.deps.Members}
	var id string
	for _, tc := range []struct {
		found         bool
		seconds, want int
		err           error
	}{
		{false, 0, 0, readErr}, {true, 0, 0, nil},
		{true, 300, 300, nil}, {true, 42, 42, nil},
	} {
		f := shared
		if tc.want == 0 {
			// Keep the immediate deadline out of the later epoch sweep.
			f = newWorkTest(t)
			f.service.deps.Members = handoverHoldTestMembers{f.service.deps.Members}
		}
		id = f.publish("question", workerID).Deliveries[0].ID
		f.service.deps.Policy.(*fakePolicy).ExpiryFunc = func(*storage.Tx, string) (core.Expiry, bool, error) {
			return core.Expiry{HandoverLeaseSeconds: tc.seconds}, tc.found, tc.err
		}
		err := f.store.Update(func(tx *storage.Tx) error {
			stamp(tx)
			call := op.Call{Tx: tx, Now: tx.Now(), Principal: principal(workerID, "wake"), Body: []byte(`{"delivery":"` + id + `"}`)}
			got, err := f.service.handoverClaim(&call)
			if err != nil {
				return err
			}
			if got.Code != contract.CodeOK {
				t.Fatalf("claim with policy %+v: %s", tc, got.Code)
			}
			deadline := tx.Now().Add(time.Duration(tc.want) * time.Second)
			key := []any{uint64(deadline.UnixMilli()), "handover_uncertain", id}
			_, found, err := f.service.owned.In(tx).Get("deadlines", key)
			if err != nil || !found || got.Data.(data)["handover_lease"].(data)["deadline"] != contract.FormatTime(deadline) {
				t.Fatalf("claim with policy %+v did not index %v: %v", tc, key, err)
			}
			return nil
		})
		if !errors.Is(err, tc.err) {
			t.Fatalf("claim with policy %+v: got %v, want %v", tc, err, tc.err)
		}
	}
	f := shared
	at := exampleTime.Add(42 * time.Second)
	key := []any{uint64(at.UnixMilli()), "handover_uncertain", id}
	var sampled []core.Due
	f.view(func(tx *storage.Tx) error {
		var err error
		sampled, err = f.service.Due(tx, at)
		return err
	})
	if len(sampled) != 1 || sampled[0].Subject != id || !sampled[0].Deadline.Equal(at) || sampled[0].Rule != "handover_uncertain" || sampled[0].HandoverEpoch != 1 {
		t.Fatalf("missing indexed handover deadline: %+v", sampled)
	}
	f.update(func(tx *storage.Tx) error {
		d := mustLoadWP10Delivery(t, f, tx, id)
		d.HandoverEpoch, d.HandoverLease.HandoverEpoch = 2, 2
		return f.service.saveDelivery(tx, &d)
	})
	for _, epoch := range []uint64{1, 2} {
		sampled[0].HandoverEpoch = epoch
		stale := epoch == 1
		f.update(func(tx *storage.Tx) error {
			start := tx.Generation()
			if err := f.service.Apply(tx, sampled[0]); err != nil {
				return err
			}
			if stale && tx.Generation() != start {
				t.Fatal("stale sample wrote over the same-deadline replacement")
			}
			_, found, err := f.service.owned.In(tx).Get("deadlines", key)
			if err == nil && found != stale {
				t.Fatalf("deadline present = %v after expiry at epoch %d, want %v", found, epoch, stale)
			}
			return err
		})
	}
}

// awayWork seeds one leased claim and one pending assignment for the worker.
func awayWork(f *workTest) (leased, pending string) {
	f.t.Helper()
	_, leased = f.assign(nil)
	f.begin(leased)
	_, pending = f.assign(nil)
	return leased, pending
}

func (f *workTest) delivery(id string) deliveryRecord {
	f.t.Helper()
	var d deliveryRecord
	f.view(func(tx *storage.Tx) error {
		var err error
		d, _, err = f.service.loadDelivery(tx, id)
		return err
	})
	return d
}

func (f *workTest) due(upTo time.Time) []core.Due {
	f.t.Helper()
	var due []core.Due
	f.view(func(tx *storage.Tx) error {
		var err error
		due, err = f.service.Due(tx, upTo)
		return err
	})
	return due
}

// Risk: an away holder is blamed for its absence, or an alarm that opened
// before the lapse surfaces later (D109, R-14 finding 11). At the lapse both
// clocks stop and an active stall ends, the claim stays leased and no work
// progress is written. The inactive stall ends in a new episode, so its
// unpublished alert no longer matches; the pending episode is kept, because it
// numbers the assignee_gone alert raised at held_until (work-assignee-gone).
func TestHoldAwayStopsClocksAndEndsOpenStalls(t *testing.T) {
	for _, stalled := range []bool{false, true} {
		f := newWorkTest(t)
		f.service.SetStallHook(&fakeStallHook{StalledFunc: func(*storage.Tx, core.DeliveryRef, string, time.Time) error {
			t.Fatal("the lapse raised a stall")
			return nil
		}})
		leased, pending := awayWork(f)
		if stalled {
			f.update(func(tx *storage.Tx) error {
				for id, rule := range map[string]string{leased: core.RuleInactive, pending: core.RuleNotBegun} {
					d, _, err := f.service.loadDelivery(tx, id)
					if err != nil {
						return err
					}
					d.markStalled(rule, exampleTime)
					if err := f.service.saveDelivery(tx, &d); err != nil {
						return err
					}
				}
				return nil
			})
		}
		before := map[string]deliveryRecord{leased: f.delivery(leased), pending: f.delivery(pending)}
		f.update(func(tx *storage.Tx) error { return f.service.HoldAway(tx, workerID, exampleTime.Add(time.Minute)) })
		if due := f.due(exampleTime.Add(1000 * time.Hour)); len(due) != 0 {
			t.Fatalf("stalled=%t: clocks still armed for an away holder: %+v", stalled, due)
		}
		for id, was := range before {
			d := f.delivery(id)
			wantEpisode := was.episode()
			if stalled && id == leased {
				wantEpisode++
			}
			if d.Consumption != was.Consumption || d.Stall != nil || d.episode() != wantEpisode || d.LastActivityAt != was.LastActivityAt ||
				!reflect.DeepEqual(d.Claim, was.Claim) {
				t.Fatalf("stalled=%t: delivery after the lapse = %+v, was %+v, want episode %d and no stall", stalled, d, was, wantEpisode)
			}
		}
	}
}

// Risk: a request wait that ends while its holder is away blames the absent
// holder with an inactive stall and alert, or re-arms the inactivity timer
// inside the hold (D109). The end keeps its recorded progress and nothing
// else; the return re-arms (TestHoldReturnRearmsFromTheReturn).
func TestWaitEndWhileTheHolderIsAwayRaisesNoInactiveAlarm(t *testing.T) {
	f := newWorkTest(t)
	f.service.SetStallHook(&fakeStallHook{StalledFunc: func(*storage.Tx, core.DeliveryRef, string, time.Time) error {
		t.Fatal("a wait's end stalled an away holder's claim")
		return nil
	}})
	leased, _ := awayWork(f)
	f.update(func(tx *storage.Tx) error { return f.service.HoldAway(tx, workerID, exampleTime.Add(time.Minute)) })
	away := f.sessions[workerID]
	away.State = "away"
	f.sessions[workerID] = away
	before, met := f.delivery(leased), exampleTime.Add(2*time.Hour)
	f.update(func(tx *storage.Tx) error { // expired or failed, then cleared, then met
		if err := f.service.Raise(tx, leased, exampleTime.Add(time.Hour)); err != nil {
			return err
		}
		if err := f.service.Resume(tx, leased, exampleTime.Add(time.Hour), false); err != nil {
			return err
		}
		return f.service.Resume(tx, leased, met, true)
	})
	if due := f.due(exampleTime.Add(1000 * time.Hour)); len(due) != 0 {
		t.Fatalf("clocks armed for an away holder: %+v", due)
	}
	if d := f.delivery(leased); d.Stall != nil || d.Consumption != "leased" || d.LastActivityAt != contract.FormatTime(met) || d.episode() != before.episode()+1 {
		t.Fatalf("delivery after the wait ends = %+v, was %+v, want only the met wait's progress", d, before)
	}
}

// Risk: a claim stalls at once when its holder returns after sleeping longer
// than the inactive window (D-2). The return re-arms both clocks from the
// return time, in a new episode, and writes no work progress.
func TestHoldReturnRearmsFromTheReturn(t *testing.T) {
	f := newWorkTest(t)
	leased, pending := awayWork(f)
	returned := exampleTime.Add(10 * time.Hour)
	f.service.deps.Members.(*fakeMembers).ReturnedAtFunc = func(_ *storage.Tx, id string) (time.Time, bool, error) {
		return returned, id == workerID, nil
	}
	before := f.delivery(leased)
	f.update(func(tx *storage.Tx) error { return f.service.HoldAway(tx, workerID, exampleTime.Add(time.Minute)) })
	f.update(func(tx *storage.Tx) error {
		tx.SetNow(returned)
		return f.service.HoldReturn(tx, workerID, returned)
	})
	want := []core.Due{
		{Deadline: returned.Add(900 * time.Second), Rule: core.RuleNotBegun, Subject: pending, Owner: "messaging"},
		{Deadline: returned.Add(time.Hour), Rule: core.RuleInactive, Subject: leased, Owner: "messaging"},
	}
	if due := f.due(exampleTime.Add(1000 * time.Hour)); !reflect.DeepEqual(due, want) {
		t.Fatalf("clocks after the return = %+v, want %+v", due, want)
	}
	if d := f.delivery(leased); d.LastActivityAt != before.LastActivityAt || d.episode() != before.episode()+1 || d.Consumption != "leased" || d.Stall != nil {
		t.Fatalf("leased delivery after the return = %+v, was %+v", d, before)
	}
}

// Risk: rule application recomputes the inactivity deadline from stored work
// activity alone and stalls a returned holder's claim (D-2). The baseline is
// the later of the last work activity and the holder's return, in both orders.
func TestInactiveBaselineIsTheLaterOfActivityAndReturn(t *testing.T) {
	for _, tc := range []struct {
		name               string
		returned, activity time.Duration
	}{
		{"return after activity", 10 * time.Hour, 0},
		{"activity after return", 2 * time.Hour, 10 * time.Hour},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newWorkTest(t)
			leased, _ := awayWork(f)
			stalls := 0
			f.service.SetStallHook(&fakeStallHook{StalledFunc: func(_ *storage.Tx, _ core.DeliveryRef, rule string, _ time.Time) error {
				if rule != core.RuleInactive {
					t.Fatalf("stall rule = %s", rule)
				}
				stalls++
				return nil
			}})
			f.service.deps.Members.(*fakeMembers).ReturnedAtFunc = func(*storage.Tx, string) (time.Time, bool, error) {
				return exampleTime.Add(tc.returned), true, nil
			}
			stale := exampleTime.Add(time.Hour) // the deadline armed before the lapse
			baseline := exampleTime.Add(10 * time.Hour)
			apply := func(now time.Time, due core.Due) {
				f.update(func(tx *storage.Tx) error {
					tx.SetNow(now)
					return f.service.Apply(tx, due)
				})
			}
			f.update(func(tx *storage.Tx) error {
				d, _, err := f.service.loadDelivery(tx, leased)
				if err != nil {
					return err
				}
				d.LastActivityAt = contract.FormatTime(exampleTime.Add(tc.activity))
				return f.service.saveDelivery(tx, &d)
			})
			apply(baseline.Add(time.Hour-time.Millisecond), core.Due{Deadline: stale, Rule: core.RuleInactive, Subject: leased, Owner: "messaging"})
			rearmed := core.Due{Deadline: baseline.Add(time.Hour), Rule: core.RuleInactive, Subject: leased, Owner: "messaging"}
			if due := f.due(exampleTime.Add(1000 * time.Hour)); stalls != 0 || len(due) != 2 || due[1] != rearmed {
				t.Fatalf("before baseline + window: stalls = %d, due = %+v, want re-armed %+v", stalls, due, rearmed)
			}
			apply(rearmed.Deadline, rearmed)
			if d := f.delivery(leased); stalls != 1 || d.Stall == nil || d.Stall.Rule != core.RuleInactive {
				t.Fatalf("at baseline + window: stalls = %d, delivery = %+v", stalls, d)
			}
		})
	}
}

// Risk: a holder whose lease has lapsed but is not yet swept reads as live
// (D109, review r1). A request judges the holder at its own time: the holder's
// stalls are closed to publication and it is in no stalled-pending group. A
// transaction applying deadlines keeps the stored state, which is the state at
// the instant it applies. Neither read writes.
func TestStallStateObservesTheHolderAtTheTransactionTime(t *testing.T) {
	f := newWorkTest(t)
	leased, pending := awayWork(f)
	f.update(func(tx *storage.Tx) error {
		for id, rule := range map[string]string{leased: core.RuleInactive, pending: core.RuleNotBegun} {
			d, _, err := f.service.loadDelivery(tx, id)
			if err != nil {
				return err
			}
			d.markStalled(rule, exampleTime)
			if err := f.service.saveDelivery(tx, &d); err != nil {
				return err
			}
		}
		return nil
	})
	lapse := exampleTime.Add(time.Minute)
	members := f.service.deps.Members.(*fakeMembers)
	members.EffectiveFunc = func(tx *storage.Tx, id string, now time.Time) (core.SessionView, bool, error) {
		view, found, err := members.Session(tx, id)
		if id == workerID && !now.Before(lapse) {
			view.State = "away"
		}
		return view, found, err
	}
	episode := f.delivery(leased).episode()
	for _, tc := range []struct {
		name          string
		at            time.Time
		applying      bool
		live          bool
		leasedEpisode uint64
	}{
		{"request before the lapse", lapse.Add(-time.Millisecond), false, true, episode},
		{"request after the lapse", lapse, false, false, episode + 1},
		{"deadlines applied after the lapse", lapse, true, true, episode},
	} {
		before := f.generation()
		f.view(func(tx *storage.Tx) error {
			tx.SetNow(tc.at)
			if tc.applying {
				if _, err := f.service.Due(tx, exampleTime); err != nil {
					return err
				}
			}
			gotEpisode, live, _, err := f.service.WorkStallState(tx, leased)
			if err != nil || live != tc.live || gotEpisode != tc.leasedEpisode {
				t.Fatalf("%s: leased stall state = episode %d, live %t, %v; want episode %d, live %t", tc.name, gotEpisode, live, err, tc.leasedEpisode, tc.live)
			}
			_, live, notBegun, err := f.service.WorkStallState(tx, pending)
			if err != nil || live != tc.live || notBegun != tc.live {
				t.Fatalf("%s: pending stall state = live %t, not begun %t, %v; want both %t", tc.name, live, notBegun, err, tc.live)
			}
			groups, err := f.service.PendingBefore(tx, tc.at.Add(time.Hour))
			if err != nil || (len(groups) == 1) != tc.live {
				t.Fatalf("%s: stalled-pending groups = %+v, %v; want a group for the worker: %t", tc.name, groups, err, tc.live)
			}
			return nil
		})
		if f.generation() != before {
			t.Fatalf("%s: the read wrote", tc.name)
		}
	}
}
