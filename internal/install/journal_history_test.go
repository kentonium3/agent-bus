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

	"github.com/kentonium3/agent-bus/internal/cli"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
	"github.com/kentonium3/agent-bus/internal/service"
)

func journalFixture(t *testing.T, root string) updateJournal {
	t.Helper()
	now := time.Now().UTC()
	return updateJournal{
		SchemaVersion: 1, OperationID: stageTestOperation(t), Operation: applyOperation, State: "open",
		Resume:   newResumeCommand(filepath.Join(root, installedBinaryName()), []string{"install", "apply"}),
		Approval: journalApproval{strings.Repeat("a", 64), now, operatorApprover},
		Plan:     json.RawMessage(`{"operation":"install.apply"}`),
		Steps:    []journalStep{{Name: "approved", At: now, Outcome: "ok"}},
	}
}

func closedJournalFixture(t *testing.T, root string) updateJournal {
	t.Helper()
	entry := journalFixture(t, root)
	ok := contract.CodeOK
	entry.State, entry.Result = "closed", &ok
	return entry
}

func TestJournalCorruptClosedHistoryAllowsStatusAndReplay(t *testing.T) {
	opts, plan := approvedApply(t, "")
	root := opts["install-root"]
	closed := closedJournalFixture(t, root)
	maintenanceOK(t, writeJournal(root, closed))
	path := filepath.Join(root, journalDir, closed.OperationID+".json")
	raw, err := platform.ReadOwnerFile(path)
	maintenanceOK(t, err)
	header, _, ok := bytes.Cut(raw, []byte(`,"operation":`))
	if !ok {
		t.Fatal("missing closure header")
	}
	maintenanceOK(t, platform.WriteAtomicStrict(path, append(header, ','), 0600))
	maintenanceOK(t, walkJournalHistory(root, func(history journalHistory) error {
		if history.OperationID != closed.OperationID || history.Journal != nil ||
			!history.ClosedAt.Equal(closed.Steps[0].At.Truncate(time.Millisecond)) {
			t.Fatalf("wrong closure evidence: %+v", history)
		}
		return nil
	}))
	crash := errors.New("interrupted after approval")
	useApplyCheckpoint(t, func(point string) error {
		if point == "after approved" {
			return crash
		}
		return nil
	})
	_, err = applyRelease(t.Context(), opts, nil)
	if !errors.Is(err, crash) {
		t.Fatalf("open apply did not reach fault: %v", err)
	}
	entry, err := findOpenJournal(root)
	maintenanceOK(t, err)
	if entry == nil || entry.OperationID == closed.OperationID {
		t.Fatal("open apply was hidden by closed history")
	}
	priorLinger := readStatusLinger
	t.Cleanup(func() { readStatusLinger = priorLinger })
	readStatusLinger = func() (*service.LingerInfo, error) { return nil, nil }
	_, err = installStatus(t.Context(), opts, nil)
	refusal := assertReleaseRefusal(t, err, contract.CodeUpdateIncomplete)
	raw, err = json.Marshal(refusal.Data)
	maintenanceOK(t, err)
	var data struct {
		OperationID string        `json:"operation_id"`
		Resume      resumeCommand `json:"resume"`
	}
	maintenanceOK(t, json.Unmarshal(raw, &data))
	argv, err := applyArgs(root, opts)
	maintenanceOK(t, err)
	if data.OperationID != entry.OperationID || !reflect.DeepEqual(data.Resume, entry.Resume) ||
		!reflect.DeepEqual(data.Resume.Argv, argv) || data.Resume.Command == "" {
		t.Fatal("status lost the original resume command")
	}
	useApplyCheckpoint(t, func(string) error { return nil })
	useApplyChild(t, applyFixtureChild)
	applyFixture(t, opts, contract.CodeOK)
	assertApplyPointer(t, root, plan.Release.ID)
}

func TestJournalDamageFromFirstByteRefusesStatusAndKeepsHistory(t *testing.T) {
	root := tempInstallRoot(t)
	closed, open := closedJournalFixture(t, root), journalFixture(t, root)
	maintenanceOK(t, writeJournal(root, closed))
	maintenanceOK(t, writeJournal(root, open))
	path := filepath.Join(root, journalDir, closed.OperationID+".json")
	damaged := []byte("damaged from the first byte")
	maintenanceOK(t, platform.WriteAtomicStrict(path, damaged, 0600))

	// With no surviving in-record closure evidence, status treats the record
	// as potentially open and gives its normal internal-error advice.
	var out, stderr bytes.Buffer
	exit := cli.MainWithHandlers([]string{"install", "status", "--install-root", root, "--json"},
		nil, &out, &stderr, Handlers())
	var reply struct {
		Code     contract.Code `json:"code"`
		NextStep struct {
			Text string `json:"text"`
		} `json:"next_step"`
	}
	maintenanceOK(t, json.Unmarshal(out.Bytes(), &reply))
	if exit != contract.ExitCode(contract.CodeInternalError) || reply.Code != contract.CodeInternalError ||
		reply.NextStep.Text != "Inspect state before retrying any write; report with the operation." {
		t.Fatalf("unexpected status refusal: %s", out.Bytes())
	}
	raw, err := platform.ReadOwnerFile(path)
	maintenanceOK(t, err)
	files, err := os.ReadDir(filepath.Dir(path))
	maintenanceOK(t, err)
	if !bytes.Equal(raw, damaged) || len(files) != 2 {
		t.Fatal("status changed the journal history")
	}
	_, err = readJournal(root, open.OperationID)
	maintenanceOK(t, err)
}

func TestJournalHistoryRejectsUnclassifiedRecord(t *testing.T) {
	for _, name := range []string{"missing header", "wrong ID", "open header", "unsafe file", "invalid full record"} {
		t.Run(name, func(t *testing.T) {
			root := tempInstallRoot(t)
			entry := closedJournalFixture(t, root)
			if name == "open header" {
				entry.State, entry.Result = "open", nil
			}
			path := filepath.Join(root, journalDir, entry.OperationID+".json")
			maintenanceOK(t, writeJournal(root, entry))
			raw, err := platform.ReadOwnerFile(path)
			maintenanceOK(t, err)
			header, _, ok := bytes.Cut(raw, []byte(`,"operation":`))
			if !ok {
				t.Fatal("missing journal header")
			}
			bad := append(header, ',')
			switch name {
			case "missing header":
				bad = []byte("{")
			case "wrong ID":
				bad = bytes.Replace(bad, []byte(entry.OperationID), []byte(stageTestOperation(t)), 1)
			case "unsafe file":
				maintenanceOK(t, os.Remove(path))
				maintenanceOK(t, os.Mkdir(path, 0700))
			case "invalid full record":
				bad = append(bytes.TrimSuffix(raw, []byte("}")), []byte(`,"extra":true}`)...)
			}
			if name != "unsafe file" {
				maintenanceOK(t, platform.WriteAtomicStrict(path, bad, 0600))
			}
			if open, err := findOpenJournal(root); err == nil || open != nil {
				t.Fatal("unclassified history was accepted")
			}
		})
	}
}

func writeDecodedInvalidJournal(t *testing.T, root, defect string) {
	t.Helper()
	entry := closedJournalFixture(t, root)
	entry.OperationID = "o-00000000000000000000000000"
	filenameID := entry.OperationID
	if defect == "wrong filename" {
		entry.OperationID = stageTestOperation(t)
	} else {
		entry.SchemaVersion = 2
	}
	raw, err := json.Marshal(entry)
	maintenanceOK(t, err)
	var decoded updateJournal
	maintenanceOK(t, decodeJournal(raw, &decoded))
	if decoded.valid() != (defect == "wrong filename") {
		t.Fatal("fixture did not isolate filename identity from body validity")
	}
	dir := filepath.Join(root, journalDir)
	maintenanceOK(t, platform.CreateOwnerOnlyDir(dir))
	maintenanceOK(t, platform.WriteAtomicStrict(filepath.Join(dir, filenameID+".json"), raw, 0600))
}

func TestJournalHistoryRejectsDecodedInvalidEntries(t *testing.T) {
	for _, defect := range []string{"wrong filename", "invalid body"} {
		t.Run(defect, func(t *testing.T) {
			root := tempInstallRoot(t)
			writeDecodedInvalidJournal(t, root, defect)
			err := walkJournalHistory(root, func(journalHistory) error {
				t.Fatal("decoded invalid entry reached the visitor")
				return nil
			})
			if !errors.Is(err, os.ErrInvalid) {
				t.Fatalf("history error = %v, want os.ErrInvalid", err)
			}
		})
	}
}
