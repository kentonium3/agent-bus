package messaging

import (
	"errors"
	"strconv"
	"testing"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/contract/shapetest"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/storage"
)

// TestProgramReadShape guards against drift between the query decoder and schema.
func TestProgramReadShape(t *testing.T) {
	shapetest.AssertMatches(t, programReadShape, "urn:agent-bus:contract:op.program.read.request:1")
}

// Each wake of a held program read can rescan the whole history (agent-bus#175).
// An advanced position must not bypass access.
func TestHeldProgramReadScansOnlyNewer(t *testing.T) {
	f := newProgramAccessFixture(t)
	conversation := "program:" + f.policy.ID
	publish := func(conversation, kind string) uint64 {
		t.Helper()
		var published core.Published
		f.update(func(tx *storage.Tx) error {
			var err error
			published, err = f.service.publish(tx, core.NewMessage{
				Project: conversation, Kind: kind, Sender: sessionSender(f.sessions[leadID]), Body: "Example message.",
			})
			return err
		})
		return published.Sequence
	}
	publish(conversation, "note")
	after := publish(conversation, "note")
	publish(exampleProject, "progress")
	position := publish("example-other", "progress")

	snapshot := func(held *op.HeldScan) (result contract.Result, err error) {
		f.view(func(tx *storage.Tx) error {
			result, err = f.service.programRead(&op.Call{
				Tx: tx, Now: exampleTime, Principal: principal(leadID), Held: held,
				Query: map[string]string{"program": f.policy.ID, "after": strconv.FormatUint(after, 10)},
			})
			return nil
		})
		return result, err
	}
	empty := func(held *op.HeldScan) {
		t.Helper()
		result, err := snapshot(held)
		page, _ := result.Data.(data)
		items, _ := page["items"].([]programHistoryItem)
		if err != nil || result.Code != contract.CodeOK || items == nil || len(items) != 0 || page["cursor"] != after || page["more"] != false {
			t.Fatalf("want empty page at cursor %d, got %+v, %v", after, result, err)
		}
	}

	held := &op.HeldScan{}
	empty(held)
	if held.Position != position || held.Examined != 2 {
		t.Fatalf("first scan = %+v, want position %d after 2 records", held, position)
	}
	const commits = 100
	for range commits / 2 {
		publish(exampleProject, "progress")
		position = publish("example-other", "progress")
	}
	empty(held)
	if held.Position != position || held.Examined != commits {
		t.Fatalf("second scan = %+v, want position %d after %d records", held, position, commits)
	}
	empty(nil)
	// A fresh position starts from the same cursor as the nil-Held path, with counting enabled.
	control := &op.HeldScan{}
	empty(control)
	if control.Position != position || control.Examined != commits+2 {
		t.Fatalf("full scan = %+v, want position %d after %d records", control, position, commits+2)
	}

	publish(conversation, "note")
	f.policy.Projects = []string{"example-other"}
	before := *held
	result, err := snapshot(held)
	refusal, _ := errors.AsType[*contract.Refusal](err)
	if refusal == nil || refusal.Code != contract.CodeNotMember || refusal.Data != nil || result.Data != nil || *held != before {
		t.Fatalf("revoked snapshot = %+v, %v, scan %+v, want not_member without data or a scan", result, err, held)
	}
}
