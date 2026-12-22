package manager

import (
	"fmt"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/adminsettings/settingstest"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/storage"
	"github.com/kentonium3/agent-bus/internal/storage/storagetest"
)

type stepClock struct{ at *time.Time }

func (c stepClock) Now() time.Time { return *c.at }

type recordingChannel struct{ steps []OperatorStep }

func (c *recordingChannel) Step(_ *storage.Tx, step OperatorStep) error {
	c.steps = append(c.steps, step)
	return nil
}

// Risk: the OperatorChannel seam silently drops or repeats steps, or the
// unresponsive deadline ignores the program floor on N (FR-011).
func TestOperatorChannelStep(t *testing.T) {
	const project, lead, id = "example-project", "s-00000000000000000000000020", "cm-00000000000000000000000001"
	store := storagetest.TempStore(t, Families(), nil)
	now, channel, published := testTime, &recordingChannel{}, 0
	service := New(store.Owner("manager"), stepClock{&now}, Deps{
		Publisher: &fakePublisher{PublishAlertFunc: func(_ *storage.Tx, _, _ string, _ core.AlertEvent, _ time.Time) (string, error) {
			published++
			return fmt.Sprintf("m-%026d", published), nil
		}},
		Leads: &fakeLeads{LiveLeadAtFunc: func(*storage.Tx, string, time.Time) (string, bool, error) { return lead, true, nil }},
		Members: &fakeMembers{OwnerSessionFunc: func(*storage.Tx, string, string, string, time.Time) (string, bool, bool, error) {
			return "", false, true, nil
		}},
		// Governance serves the thresholds with the program floor of 4 applied.
		Policy: &fakePolicy{ExpiryFunc: func(*storage.Tx, string) (core.Expiry, bool, error) {
			expiry := settingstest.BuiltIn()
			expiry.CommitmentUnresponsiveWindows = 4
			return expiry, true, nil
		}},
		Operator: channel,
	})
	none := &fakeRuleSource{DueFunc: func(*storage.Tx, time.Time) ([]core.Due, error) { return nil, nil }}
	sweeper := NewSweeper(store, service, none, none, nil, &fakeBroadcaster{BroadcastFunc: func() {}})
	if err := store.Update(func(tx *storage.Tx) error {
		tx.SetNow(now)
		tx.Change(storage.Change{By: "command", Name: "commitment.create"})
		r := commitmentRecord{commitmentFields: commitmentFields{Project: project, Owner: commitmentOwner{Role: "reviewer"},
			Statement: "Example statement.", Tracks: []string{}, CreatedBy: "operator", State: "active",
			Ladder: commitmentLadder{Stage: "none", ClockStart: contract.FormatTime(now)}}}
		r.ID = id
		return service.owned.In(tx).PutRecord(commitmentsFamily, []any{project, id}, r)
	}); err != nil {
		t.Fatal(err)
	}
	quiet := testTime.Add(time.Hour)
	for _, at := range []time.Time{quiet, quiet.Add(3 * time.Hour), quiet.Add(4 * time.Hour), quiet.Add(5 * time.Hour)} {
		now = at
		if err := sweeper.Sweep(at); err != nil {
			t.Fatal(err)
		}
		if want := map[bool]int{true: 1, false: 0}[!at.Before(quiet.Add(4*time.Hour))]; len(channel.steps) != want {
			t.Fatalf("at %s: %d steps, want %d (the floor raises N from 3 to 4)", at, len(channel.steps), want)
		}
	}
	var stored commitmentRecord
	var step OperatorStep
	if err := store.View(func(tx *storage.Tx) error {
		var err error
		if stored, err = findCommitment(service.owned.In(tx), project, id); err == nil {
			step, err = loadStep(service.owned.In(tx), project, *stored.Ladder.Step)
		}
		return err
	}); err != nil {
		t.Fatal(err)
	}
	got := channel.steps[0]
	if got.ID != step.ID || got.Project != project || got.Cause != core.RuleCommitmentUnresponsive || got.Subject != id ||
		got.Episode != 1 || got.CreatedAt != contract.FormatTime(quiet.Add(4*time.Hour)) || got.LeadMessage == nil ||
		*got.LeadMessage != *step.LeadMessage || stored.Ladder.Stage != "unresponsive" || published != 2 {
		t.Fatalf("channel step %+v, stored step %+v, ladder %+v, %d alerts", got, step, stored.Ladder, published)
	}
}
