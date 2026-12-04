package roster

import (
	"encoding/json"
	"testing"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/storage"
	"github.com/kentonium3/agent-bus/internal/storage/storagetest"
)

func TestRosterSelectionPassThrough(t *testing.T) {
	caller := exampleSession(1, "idle")
	waiting := []WaitingSelection{
		{Agent: exampleAgent(exampleSession(3, "idle").Agent), WaitingSince: contract.FormatTime(rosterTime), Handle: "_-Z_middle-_"},
		{Agent: exampleAgent(exampleSession(2, "idle").Agent), WaitingSince: contract.FormatTime(rosterTime), Handle: "-A_"},
	}
	service := New(nil, nil, Deps{
		Roles: &fakeRoles{RoleFunc: func(*storage.Tx, string, string) (core.RoleEntry, bool, error) {
			return core.RoleEntry{}, true, nil
		}},
		Sessions: &fakeSessions{CandidatesFunc: func(*storage.Tx, string, string) ([]core.SessionView, error) {
			return nil, nil
		}},
		Selections: fakeSelections(func(*storage.Tx, string) ([]WaitingSelection, error) {
			return waiting, nil
		}),
	})
	store := storagetest.TempStore(t, nil, nil)
	schema := compileRosterResponse(t)
	read := func() []waitingEntry {
		t.Helper()
		var available []waitingEntry
		if err := store.View(func(tx *storage.Tx) error {
			result, err := service.roster(&op.Call{Tx: tx, Now: rosterTime, Renewed: &caller,
				Principal: op.Principal{Kind: op.Session, SessionID: caller.ID}, Query: map[string]string{"role": "worker"}})
			if err == nil {
				assertRosterResponse(t, schema, result)
				available = result.Data.(map[string]any)["available"].([]waitingEntry)
			}
			return err
		}); err != nil {
			t.Fatal(err)
		}
		return available
	}

	for range 2 {
		got := read()
		if len(got) != len(waiting) || got[0].Selection == got[1].Selection {
			t.Fatalf("waiting entries = %+v", got)
		}
		for i, want := range waiting {
			if got[i].Agent.ID != want.Agent.ID || got[i].WaitingSince != want.WaitingSince || got[i].Selection != want.Handle {
				t.Errorf("waiting entry %d = %+v, want %+v", i, got[i], want)
			}
		}
	}
	waiting = nil
	if raw, err := json.Marshal(read()); err != nil || string(raw) != "[]" {
		t.Fatalf("empty available = %s, %v", raw, err)
	}
}

func assertSelectionOnlyInAvailable(t *testing.T, result contract.Result) {
	t.Helper()
	raw := contract.Envelope("project.roster", result)
	var envelope struct {
		Data map[string]json.RawMessage
	}
	if err := json.Unmarshal(raw, &envelope); err != nil {
		t.Fatal(err)
	}
	for _, member := range []string{"eligible", "excluded"} {
		var entries []map[string]json.RawMessage
		if err := json.Unmarshal(envelope.Data[member], &entries); err != nil || len(entries) == 0 {
			t.Fatalf("%s entries missing: %v", member, err)
		}
		for _, entry := range entries {
			if _, found := entry["selection"]; found {
				t.Errorf("selection present in %s entry", member)
			}
		}
	}
}
