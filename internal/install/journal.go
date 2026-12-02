package install

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
)

const journalDir = "journal"

type journalApproval struct {
	Digest     string    `json:"digest"`
	ApprovedAt time.Time `json:"approved_at"`
	Approver   string    `json:"approver"`
}

type journalStep struct {
	Name      string         `json:"name"`
	At        time.Time      `json:"at"`
	Outcome   string         `json:"outcome"`
	Code      *contract.Code `json:"code"`
	From      *string        `json:"from,omitempty"`
	To        *string        `json:"to,omitempty"`
	PreStamp  *storeStamp    `json:"pre_stamp,omitempty"`
	Direction string         `json:"direction,omitempty"`
	Case      string         `json:"case,omitempty"`
}

func (a journalApproval) MarshalJSON() ([]byte, error) {
	type approvalFields journalApproval
	return json.Marshal(struct {
		approvalFields
		ApprovedAt string `json:"approved_at"`
	}{approvalFields(a), contract.FormatTime(a.ApprovedAt)})
}

func (s journalStep) MarshalJSON() ([]byte, error) {
	type stepFields journalStep
	type Fields struct {
		stepFields
		At string `json:"at"`
	}
	fields := Fields{stepFields(s), contract.FormatTime(s.At)}
	if s.Name != "switching" {
		return json.Marshal(fields)
	}
	// Explicit null targets describe adding or removing a first pointer.
	return json.Marshal(struct {
		Fields
		From *string `json:"from"`
		To   *string `json:"to"`
	}{fields, s.From, s.To})
}

type updateJournal struct {
	SchemaVersion int             `json:"schema_version"`
	OperationID   string          `json:"operation_id"`
	Operation     string          `json:"operation"`
	State         string          `json:"state"`
	Result        *contract.Code  `json:"result"`
	Resume        resumeCommand   `json:"resume"`
	Approval      journalApproval `json:"approval"`
	Plan          json.RawMessage `json:"plan"`
	Steps         []journalStep   `json:"steps"`
	// These are snapshots of observed effects supplied by the effect owner.
	Effects   []string           `json:"effects"`
	Migration *recordedMigration `json:"migration,omitempty"`
}

func (j updateJournal) valid() bool {
	return j.SchemaVersion == 1 && stageOperationID.MatchString(j.OperationID) &&
		(j.Operation == applyOperation || j.Operation == rollbackOperation) &&
		(j.State == "open" && j.Result == nil || j.State == "closed" && j.Result != nil) &&
		releaseDigestShape.Pattern.MatchString(j.Approval.Digest) && !j.Approval.ApprovedAt.IsZero() &&
		j.Approval.Approver == operatorApprover && j.Resume.Executable != "" &&
		len(j.Resume.Argv) > 0 && j.Resume.Command != "" && len(j.Plan) > 0 && len(j.Steps) > 0 &&
		(j.Migration == nil || j.Migration.valid())
}

// lockInstall serializes all journal writers and the effects the journals track.
// The caller supplies an existing, normalized owner-only root.
func lockInstall(root string) (func() error, error) {
	unlock, err := platform.LockWithin(filepath.Join(root, "install.lock"), false, 0)
	if errors.Is(err, platform.ErrLockTimeout) {
		refusal := contract.Refuse(contract.CodeBusy)
		refusal.RetryAfter = 1
		return nil, refusal
	}
	return unlock, err
}

func readJournal(root, operation string) (*updateJournal, error) {
	if !stageOperationID.MatchString(operation) {
		return nil, os.ErrInvalid
	}
	dir := filepath.Join(root, journalDir)
	if err := platform.CheckOwnerOnly(dir); err != nil {
		return nil, err
	}
	var entry updateJournal
	if err := readInstallRecord(filepath.Join(dir, operation+".json"), &entry); err != nil {
		return nil, err
	}
	if entry.OperationID != operation || !entry.valid() {
		return nil, os.ErrInvalid
	}
	return &entry, nil
}

// findOpenJournal reads without creating a directory or lock.
func findOpenJournal(root string) (*updateJournal, error) {
	dir := filepath.Join(root, journalDir)
	if err := platform.CheckOwnerOnly(dir); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, nil
		}
		return nil, err
	}
	files, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var open *updateJournal
	for _, file := range files {
		operation, ok := strings.CutSuffix(file.Name(), ".json")
		if !ok || !stageOperationID.MatchString(operation) {
			continue
		}
		entry, err := readJournal(root, operation)
		if err != nil {
			return nil, err
		}
		if entry.State == "open" {
			if open != nil {
				return nil, os.ErrInvalid
			}
			open = entry
		}
	}
	return open, nil
}

// writeJournal is called with install.lock held. Writers append completion
// steps after observing the effect and append intent steps before publishing it.
func writeJournal(root string, entry updateJournal) error {
	if !entry.valid() {
		return os.ErrInvalid
	}
	open, err := findOpenJournal(root)
	if err != nil {
		return err
	}
	if open != nil && open.OperationID != entry.OperationID {
		return contract.Refuse(contract.CodeBusy)
	}
	dir, err := platform.OpenPublicationDir(filepath.Join(root, journalDir))
	if err != nil {
		return err
	}
	defer dir.Close()
	if entry.Effects == nil {
		entry.Effects = []string{}
	}
	return writeInstallRecord(filepath.Join(dir.Name(), entry.OperationID+".json"), entry)
}

func validApplyStepNames(steps []journalStep) bool {
	for _, step := range steps {
		switch step.Name {
		case "approved", "staged", "switching", "switched", "migrating", "migrated", "checked",
			"rolling_back", "restoring_store", "rollback_store_restored", "rollback_switched",
			"rollback_verified", "current_removed", "pointer_record_removed",
			"controller_stopping", "controller_stopped", "finalizing", "controller_starting", "controller_started":
		default:
			return false
		}
	}
	return true
}
