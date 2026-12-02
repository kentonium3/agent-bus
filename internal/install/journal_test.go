package install

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
)

func TestInstallJournalSerializesOpenOperation(t *testing.T) {
	root := tempInstallRoot(t)
	unlock, err := lockInstall(root)
	if err != nil {
		t.Fatal(err)
	}
	defer unlock()
	_, err = lockInstall(root)
	assertReleaseRefusal(t, err, contract.CodeBusy)
	if open, err := findOpenJournal(root); open != nil || err != nil {
		t.Fatalf("initial open journal = %v, %v", open, err)
	}

	now := time.Now().UTC()
	entry := updateJournal{
		SchemaVersion: 1, OperationID: stageTestOperation(t), Operation: applyOperation, State: "open",
		Resume:   newResumeCommand(filepath.Join(root, "agent-bus"), []string{"install", "apply"}),
		Approval: journalApproval{strings.Repeat("a", 64), now, operatorApprover},
		Plan:     json.RawMessage(`{"operation":"install.apply"}`),
		Steps:    []journalStep{{Name: "approved", At: now, Outcome: "ok"}},
	}
	if err := writeJournal(root, entry); err != nil {
		t.Fatal(err)
	}
	second := entry
	second.OperationID = stageTestOperation(t)
	assertReleaseRefusal(t, writeJournal(root, second), contract.CodeBusy)

	target := "1.0.0-aaaaaaaaaaaa"
	entry.Steps = append(entry.Steps, journalStep{Name: "switching", At: now, Outcome: "intent", To: &target})
	if err := writeJournal(root, entry); err != nil {
		t.Fatal(err)
	}
	open, err := findOpenJournal(root)
	if err != nil || open == nil || len(open.Steps) != 2 || open.Steps[1].To == nil ||
		*open.Steps[1].To != target || open.Effects == nil || len(open.Effects) != 0 {
		t.Fatalf("journal intent = %+v, %v", open, err)
	}
	raw, err := readOwnerFile(filepath.Join(root, journalDir, entry.OperationID+".json"))
	if err != nil || !bytes.Contains(raw, []byte(`"from":null`)) {
		t.Fatalf("first-install switching record = %s, %v", raw, err)
	}

	code := contract.CodeOK
	entry.State, entry.Result = "closed", &code
	entry.Steps = append(entry.Steps, journalStep{Name: "switched", At: now, Outcome: "ok"})
	entry.Effects = []string{"pointer"}
	if err := writeJournal(root, entry); err != nil {
		t.Fatal(err)
	}
	if err := writeJournal(root, second); err != nil {
		t.Fatal(err)
	}
	open, err = findOpenJournal(root)
	if err != nil || open == nil || open.OperationID != second.OperationID {
		t.Fatalf("new open operation = %+v, %v", open, err)
	}
}

func TestJournalMachineReplayKeysAndDecision(t *testing.T) {
	root := tempInstallRoot(t)
	entry := journalFixture(t, root)
	busA := platform.ToContractPath(filepath.Join(root, "bus-a"))
	busB := platform.ToContractPath(filepath.Join(root, "bus-b"))
	raw, err := json.Marshal(map[string]any{
		"operation": applyOperation,
		"suites": []journalSuite{
			{BusRoot: busA, State: "running"}, {BusRoot: busB, State: "running"},
		},
	})
	maintenanceOK(t, err)
	entry.Plan = raw
	ok := contract.CodeOK
	at := entry.Approval.ApprovedAt
	maintenanceOK(t, writeJournal(root, entry))
	for _, bus := range []string{busA, busB} {
		entry.Steps = append(entry.Steps,
			journalStep{Name: "controller_stopping", At: at, Outcome: "running", BusRoot: bus},
			journalStep{Name: "controller_stopped", At: at, Outcome: "graceful", BusRoot: bus})
	}
	entry.Steps = append(entry.Steps,
		journalStep{Name: "finalizing", At: at, Code: &ok},
		journalStep{Name: "controller_starting", At: at, Outcome: "prior_run:r-first", BusRoot: busA},
		journalStep{Name: "controller_starting", At: at, Outcome: "prior_run:r-second", BusRoot: busB},
		journalStep{Name: "controller_started", At: at, Outcome: "ready", BusRoot: busA, Code: &ok},
		journalStep{Name: "controller_started", At: at, Outcome: "ready", BusRoot: busB, Code: &ok})
	maintenanceOK(t, writeJournal(root, entry))
	replay, err := readJournal(root, entry.OperationID)
	maintenanceOK(t, err)
	for bus, want := range map[string]string{busA: "prior_run:r-first", busB: "prior_run:r-second"} {
		start := replay.stepForBus("controller_starting", bus)
		if start == nil || start.Outcome != want || replay.stepForBus("controller_stopped", bus) == nil ||
			replay.stepForBus("controller_started", bus) == nil {
			t.Fatalf("machine replay lost the service evidence for %q", bus)
		}
	}
	decision := replay.stepForBus("finalizing", "")
	if decision == nil || decision.Code == nil || *decision.Code != ok {
		t.Fatal("machine replay lost the unkeyed decision")
	}
	for _, invalid := range []journalStep{
		{Name: "finalizing", At: at, Code: &ok},
		{Name: "finalizing", At: at, Code: &ok, BusRoot: busA},
		{Name: "migrating", At: at, Outcome: "ok"},
		{Name: "controller_stopped", At: at, Outcome: "graceful"},
	} {
		bad := entry
		bad.Steps = append(bad.Steps, invalid)
		if err := writeJournal(root, bad); !errors.Is(err, os.ErrInvalid) {
			t.Fatalf("writer accepted invalid %s: %v", invalid.Name, err)
		}
	}
}

func TestJournalRemovalScopes(t *testing.T) {
	for _, kind := range []string{"suite", "install"} {
		t.Run(kind, func(t *testing.T) {
			root := tempInstallRoot(t)
			entry := journalFixture(t, root)
			entry.Operation = removeOperation
			bus := platform.ToContractPath(filepath.Join(root, "bus"))
			unit := removalTarget{Kind: "unit", Path: platform.ToContractPath(filepath.Join(root, "unit"))}
			registration := removalTarget{Kind: "registration", Path: platform.ToContractPath(filepath.Join(root, "registration"))}
			remove := []removalTarget{unit, registration}
			suites := []any{map[string]any{"registration": map[string]string{"bus_root": bus}, "state": "running"}}
			scope := installScope{Kind: kind, BusRoot: &bus}
			entry.Resume = newResumeCommand(filepath.Join(root, installedBinaryName()), []string{"install", "remove", "--root", bus})
			at := entry.Approval.ApprovedAt
			entry.Steps = append(entry.Steps,
				journalStep{Name: "controller_stopping", At: at, Outcome: "pending", BusRoot: bus, Target: &unit},
				journalStep{Name: "controller_stopped", At: at, Outcome: "graceful", BusRoot: bus, Target: &unit},
				journalStep{Name: "unit_removing", At: at, Outcome: "pending", BusRoot: bus, Target: &unit},
				journalStep{Name: "unit_removed", At: at, Outcome: "ok", BusRoot: bus, Target: &unit},
				journalStep{Name: "registration_removing", At: at, Outcome: "pending", BusRoot: bus, Target: &registration},
				journalStep{Name: "registration_removed", At: at, Outcome: "absent", BusRoot: bus, Target: &registration})
			entry.Effects = []string{"controller", "unit", "registration"}
			if kind == "install" {
				entry.Resume, scope.BusRoot = resumeCommand{}, nil
				provider := removalTarget{Kind: "provider_skill", Path: platform.ToContractPath(filepath.Join(root, "skill")),
					ContentSHA256: strings.Repeat("d", 64)}
				remove = append(remove, provider)
				entry.Steps = append(entry.Steps,
					journalStep{Name: "asset_removing", At: at, Outcome: "pending", Target: &provider},
					journalStep{Name: "asset_removed", At: at, Outcome: "ok", Target: &provider})
				entry.Effects = append(entry.Effects, "provider_assets")
			}
			raw, err := json.Marshal(map[string]any{
				"operation": removeOperation, "install_root": platform.ToContractPath(root), "scope": scope,
				"suites": suites, "remove": remove, "keep": []map[string]string{{"kind": "bus_root", "path": bus}},
			})
			maintenanceOK(t, err)
			entry.Plan = raw
			maintenanceOK(t, writeJournal(root, entry))
			replay, err := findOpenJournal(root)
			maintenanceOK(t, err)
			if replay == nil || !reflect.DeepEqual(replay.Resume, entry.Resume) || !reflect.DeepEqual(replay.Effects, entry.Effects) {
				t.Fatal("removal replay lost the approved scope's resume or effects")
			}
			last := replay.Steps[len(replay.Steps)-1]
			if last.Target == nil || *last.Target != remove[len(remove)-1] {
				t.Fatal("removal replay lost the typed target")
			}
			path := filepath.Join(root, journalDir, entry.OperationID+".json")
			raw, err = readOwnerFile(path)
			maintenanceOK(t, err)
			if bytes.Contains(raw, []byte(`"resume":null`)) != (kind == "install") {
				t.Fatal("incorrect on-disk resume for removal scope")
			}
			if kind == "install" {
				empty := bytes.Replace(raw, []byte(`"resume":null`), []byte(`"resume":{}`), 1)
				maintenanceOK(t, platform.WriteAtomicStrict(path, empty, 0600))
				if _, err := readJournal(root, entry.OperationID); err == nil {
					t.Fatal("strict reader accepted an empty resume object for whole removal")
				}
				maintenanceOK(t, platform.WriteAtomicStrict(path, raw, 0600))
			}
			bad := entry
			bad.Resume = resumeCommand{}
			if kind == "install" {
				bad.Resume = newResumeCommand(filepath.Join(root, installedBinaryName()), []string{"install", "remove"})
			}
			if err := writeJournal(root, bad); !errors.Is(err, os.ErrInvalid) {
				t.Fatalf("writer accepted the wrong resume for %s: %v", kind, err)
			}
			unknown := bytes.Replace(raw, []byte(`"target":{"kind"`), []byte(`"target":{"unexpected":true,"kind"`), 1)
			maintenanceOK(t, platform.WriteAtomicStrict(path, unknown, 0600))
			if _, err := readJournal(root, entry.OperationID); err == nil {
				t.Fatal("strict reader accepted an unknown target member")
			}
			maintenanceOK(t, platform.WriteAtomicStrict(path, raw, 0600))
			ok := contract.CodeOK
			entry.State, entry.Result = "closed", &ok
			err = writeJournal(root, entry)
			if kind == "install" {
				if !errors.Is(err, os.ErrInvalid) {
					t.Fatalf("whole removal was allowed to close: %v", err)
				}
			} else {
				maintenanceOK(t, err)
				closed, err := readJournal(root, entry.OperationID)
				maintenanceOK(t, err)
				if closed.Result == nil || *closed.Result != ok {
					t.Fatal("scoped removal did not retain its closed journal")
				}
			}
		})
	}
}
