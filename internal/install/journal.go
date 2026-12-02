package install

import (
	"bytes"
	"encoding/json"
	jsonv2 "encoding/json/v2"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
)

const (
	journalDir      = "journal"
	removeOperation = "install.remove"
)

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
	BusRoot   string         `json:"bus_root,omitempty"`
	Target    *removalTarget `json:"target,omitempty"`
}

type removalTarget struct {
	Kind          string `json:"kind"`
	Path          string `json:"path"`
	ContentSHA256 string `json:"content_sha256,omitempty"`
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

// Keep identity, state and steps first so a closed journal can be classified
// when the remaining payload is damaged.
type updateJournal struct {
	SchemaVersion int             `json:"schema_version"`
	OperationID   string          `json:"operation_id"`
	State         string          `json:"state"`
	Steps         []journalStep   `json:"steps"`
	Operation     string          `json:"operation"`
	Result        *contract.Code  `json:"result"`
	Resume        resumeCommand   `json:"resume"`
	Approval      journalApproval `json:"approval"`
	Plan          json.RawMessage `json:"plan"`
	// These are snapshots of observed effects supplied by the effect owner.
	Effects   []string           `json:"effects"`
	Migration *recordedMigration `json:"migration,omitempty"`
}

func (j updateJournal) MarshalJSON() ([]byte, error) {
	type journalFields updateJournal
	if j.Operation != removeOperation || j.hasResume() {
		return json.Marshal(journalFields(j))
	}
	return json.Marshal(struct {
		journalFields
		Resume *resumeCommand `json:"resume"`
	}{journalFields: journalFields(j)})
}

func decodeJournal(raw []byte, j *updateJournal) error {
	if err := jsonv2.Unmarshal(raw, j, jsonv2.RejectUnknownMembers(true)); err != nil {
		return err
	}
	// The zero Go value models whole removal. Require explicit JSON null
	// so a missing or empty resume object cannot masquerade as that scope.
	if j.Operation == removeOperation && !j.hasResume() {
		var fields struct {
			Resume json.RawMessage `json:"resume"`
		}
		if json.Unmarshal(raw, &fields) != nil || !bytes.Equal(fields.Resume, []byte("null")) {
			return os.ErrInvalid
		}
	}
	return nil
}

func (j updateJournal) valid() bool {
	if !(j.SchemaVersion == 1 && stageOperationID.MatchString(j.OperationID) &&
		(j.State == "open" && j.Result == nil || j.State == "closed" && j.Result != nil) &&
		releaseDigestShape.Pattern.MatchString(j.Approval.Digest) && !j.Approval.ApprovedAt.IsZero() &&
		j.Approval.Approver == operatorApprover && json.Valid(j.Plan) && len(j.Steps) > 0 &&
		(j.Migration == nil || j.Migration.valid())) {
		return false
	}
	for i, effect := range j.Effects {
		if slices.Contains(j.Effects[:i], effect) {
			return false
		}
		switch effect {
		case "pointer", "store", "controller", "unit", "registration", "provider_assets", "releases", "journals", "installer":
		default:
			return false
		}
	}
	switch j.Operation {
	case removeOperation:
		return !slices.Contains(j.Effects, "store") && j.validRemoval()
	case applyOperation, rollbackOperation:
		suites := j.machineSuites()
		return j.hasResume() && (len(suites) == 0 || !slices.Contains(j.Effects, "store")) && j.validUpdateSteps(suites)
	default:
		return false
	}
}

func (j updateJournal) hasResume() bool {
	return j.Resume.Executable != "" && len(j.Resume.Argv) > 0 && j.Resume.Command != ""
}

type journalSuite struct {
	BusRoot string `json:"bus_root"`
	State   string `json:"state"`
}

func (j updateJournal) machineSuites() []journalSuite {
	var plan struct {
		Suites []journalSuite `json:"suites"`
	}
	if j.Operation != applyOperation || json.Unmarshal(j.Plan, &plan) != nil {
		return nil
	}
	return plan.Suites
}

func (j updateJournal) stepForBus(name, busRoot string) *journalStep {
	for i := len(j.Steps) - 1; i >= 0; i-- {
		if step := &j.Steps[i]; step.Name == name && step.BusRoot == busRoot {
			return step
		}
	}
	return nil
}

func (j updateJournal) validUpdateSteps(suites []journalSuite) bool {
	machine := len(suites) > 0
	if machine && (j.Migration != nil || !validApplyStepNames(j.Steps)) {
		return false
	}
	roots := make(map[string]bool, len(suites))
	for _, suite := range suites {
		if !journalPath(suite.BusRoot) || roots[suite.BusRoot] || suite.State != "running" && suite.State != "stopped" {
			return false
		}
		roots[suite.BusRoot] = true
	}
	seen := make(map[[2]string]bool)
	for _, step := range j.Steps {
		service := step.Name == "controller_stopping" || step.Name == "controller_stopped" ||
			step.Name == "controller_starting" || step.Name == "controller_started"
		if step.Target != nil || (step.BusRoot != "") != (machine && service) {
			return false
		}
		if !machine {
			continue
		}
		switch step.Name {
		case "migrating", "migrated", "restoring_store", "rollback_store_restored":
			return false
		case "finalizing":
			if step.Code == nil {
				return false
			}
		case "controller_starting":
			if prior, ok := strings.CutPrefix(step.Outcome, "prior_run:"); !ok || prior == "" {
				return false
			}
		}
		if service || step.Name == "finalizing" {
			key := [2]string{step.Name, step.BusRoot}
			if seen[key] || service && !roots[step.BusRoot] {
				return false
			}
			seen[key] = true
		}
	}
	return true
}

func (j updateJournal) validRemoval() bool {
	var plan struct {
		Operation   string            `json:"operation"`
		InstallRoot string            `json:"install_root"`
		Scope       installScope      `json:"scope"`
		Suites      []json.RawMessage `json:"suites"`
		Remove      []removalTarget   `json:"remove"`
		Keep        []json.RawMessage `json:"keep"`
	}
	if jsonv2.Unmarshal(j.Plan, &plan, jsonv2.RejectUnknownMembers(true)) != nil ||
		plan.Operation != removeOperation || !journalPath(plan.InstallRoot) ||
		plan.Remove == nil || plan.Keep == nil || plan.Suites == nil || j.Migration != nil ||
		j.Result != nil && *j.Result != contract.CodeOK {
		return false
	}
	switch plan.Scope.Kind {
	case "suite":
		if !journalPath(dereference(plan.Scope.BusRoot)) || !j.hasResume() || len(plan.Suites) != 1 {
			return false
		}
	case "install":
		if plan.Scope.BusRoot != nil || j.State != "open" ||
			j.Resume.Executable != "" || j.Resume.Argv != nil || j.Resume.Command != "" {
			return false
		}
	default:
		return false
	}
	for _, target := range plan.Remove {
		if !target.valid() {
			return false
		}
	}
	first := j.Steps[0]
	if first.Name != "approved" || first.Outcome != "ok" || first.BusRoot != "" || first.Target != nil {
		return false
	}
	for _, step := range j.Steps[1:] {
		if step.Target == nil || !slices.Contains(plan.Remove, *step.Target) || !step.validRemovalStep() ||
			plan.Scope.Kind == "suite" && step.BusRoot != *plan.Scope.BusRoot {
			return false
		}
	}
	return true
}

func journalPath(path string) bool {
	native, err := platform.FromContractPath(path)
	return err == nil && filepath.IsAbs(native) && !strings.ContainsRune(native, 0)
}

func (t removalTarget) valid() bool {
	if !journalPath(t.Path) {
		return false
	}
	switch t.Kind {
	case "provider_wake", "provider_skill":
		return releaseDigestShape.Pattern.MatchString(t.ContentSHA256)
	case "unit", "registration", "pointer", "release", "journal", "installer", "install_metadata", "install_root":
		return t.ContentSHA256 == ""
	}
	return false
}

func (s journalStep) validRemovalStep() bool {
	if s.From != nil || s.To != nil || s.PreStamp != nil || s.Direction != "" || s.Case != "" {
		return false
	}
	switch s.Name {
	case "controller_stopping", "controller_stopped", "unit_removing", "unit_removed":
		if s.Target.Kind != "unit" || !journalPath(s.BusRoot) {
			return false
		}
	case "registration_removing", "registration_removed":
		if s.Target.Kind != "registration" || !journalPath(s.BusRoot) {
			return false
		}
	case "asset_removing", "asset_removed":
		if s.BusRoot != "" || s.Target.Kind == "unit" || s.Target.Kind == "registration" {
			return false
		}
	default:
		return false
	}
	if strings.HasSuffix(s.Name, "ing") {
		return s.Outcome == "pending"
	}
	return s.Outcome == "ok" || s.Outcome == "absent" ||
		s.Name == "controller_stopped" && (s.Outcome == "graceful" || s.Outcome == "forced" || s.Outcome == "unverified")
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
	raw, err := readOwnerFile(filepath.Join(dir, operation+".json"))
	if err != nil {
		return nil, err
	}
	var entry updateJournal
	if err := decodeJournal(raw, &entry); err != nil {
		return nil, err
	}
	if entry.OperationID != operation || !entry.valid() {
		return nil, os.ErrInvalid
	}
	return &entry, nil
}

// findOpenJournal reads without creating a directory or lock.
func findOpenJournal(root string) (*updateJournal, error) {
	var open *updateJournal
	err := walkJournalHistory(root, func(history journalHistory) error {
		if entry := history.Journal; entry != nil && entry.State == "open" {
			if open != nil {
				return os.ErrInvalid
			}
			open = entry
		}
		return nil
	})
	if err != nil {
		return nil, err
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
	if open != nil && (open.Operation != entry.Operation || open.Approval.Digest != entry.Approval.Digest ||
		contract.FormatTime(open.Approval.ApprovedAt) != contract.FormatTime(entry.Approval.ApprovedAt) ||
		!sameJournalPlan(open.Plan, entry.Plan)) {
		return os.ErrInvalid
	}
	if open != nil && entry.Operation == removeOperation &&
		(open.Resume.Executable != entry.Resume.Executable || open.Resume.Command != entry.Resume.Command ||
			!slices.Equal(open.Resume.Argv, entry.Resume.Argv)) {
		return os.ErrInvalid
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

func sameJournalPlan(previous, next json.RawMessage) bool {
	var a, b bytes.Buffer
	return json.Compact(&a, previous) == nil && json.Compact(&b, next) == nil && bytes.Equal(a.Bytes(), b.Bytes())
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
