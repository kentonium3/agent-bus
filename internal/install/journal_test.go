package install

import (
	"bytes"
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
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
