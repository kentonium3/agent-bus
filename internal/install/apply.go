package install

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/kentonium3/agent-bus/internal/adminsettings"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
	"github.com/kentonium3/agent-bus/internal/service"
	"github.com/kentonium3/agent-bus/internal/storage"
	"github.com/kentonium3/agent-bus/internal/storage/migrate"
)

const currentPointer = "current"

type applySession struct {
	root, busRoot string
	plan          digestedPlan
	journal       *updateJournal
	refused       *migrationRefusal // By the migrate child of this run.
}

var (
	applyCheckpoint  = func(string) error { return nil }
	swapApplyPointer = platform.SwapPointer
)

func applyRelease(ctx context.Context, options map[string]string, _ io.Reader) (contract.Result, error) {
	var result contract.Result
	root, err := normalizedInstallRoot(options["install-root"])
	if err != nil {
		return result, err
	}
	if _, err := os.Lstat(root); errors.Is(err, os.ErrNotExist) {
		data, _, err := buildInstallPlan(ctx, options)
		if err != nil {
			return result, err
		}
		if _, err := checkPlanApproval(data, options["approve"], options["yes"] != ""); err != nil {
			return result, err
		}
	}
	if err := os.MkdirAll(filepath.Dir(root), 0700); err != nil {
		return result, stagingIOFailed()
	}
	dir, err := platform.OpenPublicationDir(root)
	if err != nil {
		return result, stagingIOFailed()
	}
	defer dir.Close()
	unlock, err := lockInstall(root)
	if err != nil {
		return result, err
	}
	defer unlock()

	entry, err := findOpenJournal(root)
	if err != nil {
		return result, err
	}
	update := applySession{root: root, journal: entry}
	if entry != nil {
		if !validApplyStepNames(entry.Steps) {
			return result, os.ErrInvalid
		}
		if entry.Operation != applyOperation {
			return result, incompleteUpdate(entry.OperationID, update.observedEffects(), entry.Resume)
		}
		if err := json.Unmarshal(entry.Plan, &update.plan); err != nil {
			return result, err
		}
		if err := update.validatePlan(); err != nil {
			return result, err
		}
		argv, err := applyArgs(root, options)
		if err != nil || !slices.Equal(entry.Resume.Argv, argv) {
			return result, incompleteUpdate(entry.OperationID, update.observedEffects(), entry.Resume)
		}
		if step := update.step("finalizing"); step != nil {
			if step.Code == nil || len(update.plan.Suites) == 0 &&
				(update.plan.Controller == nil || update.step("controller_stopping") == nil ||
					*step.Code == contract.CodeApprovalStale && step.PreStamp == nil) {
				return result, os.ErrInvalid
			}
			return update.finish(ctx, terminalDecision{code: *step.Code, reason: step.Outcome, stamp: step.PreStamp})
		}
		if update.step("rolling_back") != nil {
			return rollbackFailedApply(ctx, &update)
		}
		return update.forward(ctx, trustedRelease{}, nil)
	}

	data, release, err := buildInstallPlan(ctx, options)
	if err != nil {
		return result, err
	}
	update.plan, err = checkPlanApproval(data, options["approve"], options["yes"] != "")
	if err != nil {
		return result, err
	}
	previous, err := readPointerRecord(root)
	if err != nil {
		return result, err
	}
	if err := update.validatePlan(); err != nil {
		return result, err
	}
	if current, err := readCurrentRelease(root); err != nil || current != update.fromID() {
		return result, os.ErrInvalid
	}
	if previous != nil && compareReleaseVersions(release.Manifest.Version, previous.Current.Version) < 0 {
		return result, downgradeRefusal(previous.Current.Version)
	}
	if data.Plan.Store != nil && data.Plan.Store.Format > data.Plan.TargetFormat {
		return result, downgradeRefusal(data.Plan.Store.Format)
	}
	if previous != nil && previous.Current.ReleaseID == release.ID() {
		sameScope := equalScopeRoot(previous.Current.Root, data.Plan.Scope.BusRoot)
		if !sameScope && update.needsMigration() {
			// usage_invalid fits an unsupported scope request even with a valid approval.
			return result, contract.Refuse(contract.CodeUsageInvalid)
		}
		if !update.verifyCurrent(ctx) {
			return result, activeReleaseInvalid()
		}
		if len(update.plan.Suites) > 0 || sameScope && !update.needsMigration() {
			return contract.Result{Code: contract.CodeUnchanged}, nil
		}
	}
	if err := update.requireSettings(); err != nil {
		return result, err
	}
	return update.forward(ctx, release, options)
}

// requireSettings refuses, before anything stops, an update whose controller
// could not start again because its settings file is missing or invalid. A
// store below the settings format is left out: its migration writes the file.
// A later store already runs on the file, also when it is below the target
// format, and no step of its migration writes one. A controller this update
// has already stopped is left out too.
func (u *applySession) requireSettings() error {
	if u.plan.TargetFormat < migrate.SettingsFormat {
		return nil
	}
	var roots []string
	running := func(unit suiteUpdate) bool { return u.journal == nil || unit.step("controller_stopped") == nil }
	if u.plan.Controller != nil && (u.plan.Store == nil || u.plan.Store.Format >= migrate.SettingsFormat) && running(u.scopedUnit()) {
		roots = append(roots, u.busRoot)
	}
	for i := range u.plan.Suites {
		suite := &u.plan.Suites[i]
		if unit := u.machineUnit(suite); suite.State == "running" && suite.Store.Format == u.plan.TargetFormat && running(unit) {
			roots = append(roots, unit.bus)
		}
	}
	for _, root := range roots {
		hat, err := endpointHat(root)
		if err != nil {
			return err
		}
		if _, err := adminsettings.Require(root, hat, root); err != nil {
			return err
		}
	}
	return nil
}

func (u *applySession) validatePlan() error {
	p := u.plan
	if p.Operation != applyOperation || p.InstallRoot != platform.ToContractPath(u.root) ||
		!validReleaseVersion(p.Release.Version) || !releaseDigestShape.Pattern.MatchString(p.Release.ManifestSHA256) ||
		p.Release.ID != releaseID(p.Release.Version, p.Release.ManifestSHA256) || p.TargetFormat != p.Release.StoreFormat ||
		p.TargetFormat < 1 {
		return os.ErrInvalid
	}
	switch {
	case p.Scope.Kind == "binary" && p.Scope.BusRoot == nil && p.Store == nil && p.Controller == nil:
	case p.Scope.Kind == "binary+store" && p.Scope.BusRoot != nil && p.Store != nil && len(p.Suites) == 0:
		root, err := platform.FromContractPath(*p.Scope.BusRoot)
		if err != nil || !filepath.IsAbs(root) || p.Store.Format < 1 {
			return os.ErrInvalid
		}
		u.busRoot = root
	default:
		return os.ErrInvalid
	}
	if u.journal != nil {
		digest, err := digestPlan(p.approvalPlan)
		if err != nil || p.Digest != "" && digest != p.Digest || digest != u.journal.Approval.Digest {
			return os.ErrInvalid
		}
		u.plan.Digest = digest
		switching := u.step("switching")
		if switching != nil && (switching.To == nil || *switching.To != p.Release.ID || dereference(switching.From) != u.fromID()) {
			return os.ErrInvalid
		}
		migrating := u.step("migrating")
		if migrating != nil && (!u.needsMigration() || migrating.PreStamp == nil || !u.approvedStore(*migrating.PreStamp)) {
			return os.ErrInvalid
		}
	}
	return nil
}

func applyArgs(root string, options map[string]string) ([]string, error) {
	var busRoot string
	if options["root"] != "" {
		var err error
		busRoot, err = absoluteInstallPath(options["root"])
		if err != nil {
			return nil, err
		}
	}
	argv := installSourceArgs("apply", root, options["source"], strings.ToLower(options["sha256"]), busRoot)
	argv = append(argv, "--approve", options["approve"])
	if options["yes"] != "" {
		argv = append(argv, "--yes")
	}
	return argv, nil
}

func equalScopeRoot(a, b *string) bool { return dereference(a) == dereference(b) }

func dereference(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}

func downgradeRefusal(floor any) error {
	return contract.Refuse(contract.CodeDowngradeRefused).WithData(map[string]any{"floor": floor})
}

func (u *applySession) fromID() string {
	if u.plan.From == nil {
		return ""
	}
	return u.plan.From.ReleaseID
}

func (u *applySession) needsMigration() bool {
	return u.plan.Store != nil && u.plan.Store.Format < u.plan.TargetFormat
}

func readCurrentRelease(root string) (string, error) {
	target, err := platform.ReadPointer(filepath.Join(root, currentPointer))
	if errors.Is(err, os.ErrNotExist) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	if !filepath.IsAbs(target) {
		target = filepath.Join(root, target)
	}
	parent := filepath.Join(root, "releases")
	relative, err := filepath.Rel(parent, target)
	if err != nil || relative == "." || !filepath.IsLocal(relative) || filepath.Base(relative) != relative {
		return "", os.ErrInvalid
	}
	return relative, nil
}

func (u *applySession) step(name string) *journalStep {
	for i := len(u.journal.Steps) - 1; i >= 0; i-- {
		if u.journal.Steps[i].Name == name {
			return &u.journal.Steps[i]
		}
	}
	return nil
}

func (u *applySession) saveStep(step journalStep) error {
	step.At = time.Now().UTC()
	if step.Outcome == "" && step.Name != "finalizing" {
		step.Outcome = "ok"
	}
	u.journal.Steps = append(u.journal.Steps, step)
	return u.publishJournal(step.Name)
}

func (u *applySession) publishJournal(point string) error {
	if err := applyCheckpoint("before " + point); err != nil {
		return err
	}
	if len(u.plan.Suites) > 0 {
		// Keep the aggregate effect while any suite has an unmatched stop intent.
		u.journal.Effects = slices.DeleteFunc(u.journal.Effects, func(effect string) bool { return effect == "controller" })
		if u.journal.State == "open" {
			u.journal.Effects = append(u.withControllerEffect(nil), u.journal.Effects...)
		}
	}
	if err := writeJournal(u.root, *u.journal); err != nil {
		return err
	}
	return applyCheckpoint("after " + point)
}

func (u *applySession) close(code contract.Code) error {
	u.journal.State, u.journal.Result = "closed", &code
	return u.publishJournal("close")
}

func (u *applySession) begin(options map[string]string) error {
	argv, err := applyArgs(u.root, options)
	if err != nil {
		return err
	}
	id, err := contract.NewID('o')
	if err != nil {
		return err
	}
	plan, err := json.Marshal(u.plan.approvalPlan)
	if err != nil {
		return err
	}
	if err := applyCheckpoint("before retain installer"); err != nil {
		return err
	}
	executable, err := retainInstaller(u.root)
	if err != nil {
		return stagingIOFailed()
	}
	if err := applyCheckpoint("after retain installer"); err != nil {
		return err
	}
	u.journal = &updateJournal{
		SchemaVersion: 1, OperationID: id, Operation: applyOperation, State: "open",
		Resume: newResumeCommand(executable, argv), Plan: plan,
		Approval: journalApproval{u.plan.Digest, time.Now().UTC(), operatorApprover},
	}
	return u.saveStep(journalStep{Name: "approved"})
}

func (u *applySession) forward(ctx context.Context, release trustedRelease, options map[string]string) (contract.Result, error) {
	var result contract.Result
	fresh := u.journal == nil
	if fresh || u.step("switched") == nil {
		if err := u.stageAndSwitch(ctx, release, options); err != nil {
			var decision *terminalDecision
			if errors.As(err, &decision) {
				return u.finish(ctx, *decision)
			}
			return result, err
		}
	}
	if u.needsMigration() {
		healthy, err := u.migrateStore(ctx)
		if err != nil {
			return result, err
		}
		if !healthy {
			return rollbackFailedApply(ctx, u)
		}
	}
	if err := u.check(ctx); err != nil {
		if errors.Is(err, storage.ErrServerRunning) {
			return result, u.interrupted("store_busy")
		}
		if ctx.Err() != nil {
			return result, u.interrupted("interrupted")
		}
		return rollbackFailedApply(ctx, u)
	}
	if u.journal.Migration != nil && u.step("checked") == nil {
		if err := u.syncMigrationRecord(); err != nil {
			return result, err
		}
	}
	if u.step("checked") == nil {
		if err := u.saveStep(journalStep{Name: "checked"}); err != nil {
			return result, err
		}
	}
	return u.finish(ctx, terminalDecision{code: contract.CodeOK})
}

func (u *applySession) stageAndSwitch(ctx context.Context, release trustedRelease, options map[string]string) (resultErr error) {
	fresh := u.journal == nil
	current, err := readCurrentRelease(u.root)
	if err != nil {
		return err
	}
	published := !fresh && u.step("switching") != nil && current == u.plan.Release.ID && current != u.fromID()
	if current != u.fromID() && !published {
		if fresh {
			return os.ErrInvalid
		}
		return u.interrupted("interrupted")
	}
	if published {
		u.setApplyEffects("pointer")
	}
	target := filepath.Join("releases", u.plan.Release.ID)
	path := filepath.Join(u.root, target)
	if fresh {
		if err := u.begin(options); err != nil {
			return err
		}
	}
	if u.step("staged") == nil {
		if u.plan.Controller != nil {
			managerCtx, cancel := context.WithTimeout(ctx, serviceStepTimeout)
			m, _, state := u.scopedUnit().updateUnit(managerCtx)
			cancel()
			if m == nil || state == service.Unknown {
				return &terminalDecision{code: contract.CodeServiceUnverified, reason: "stop"}
			}
		}
		if err := u.stage(ctx, path, release); err != nil {
			return err
		}
	}
	if !published && len(u.plan.Suites) == 0 && !u.verifyRelease(ctx, path) {
		return u.failStaging(contract.Refuse(contract.CodeStagingFailed))
	}
	// Staging, or an interruption after it, left time for a file to break.
	if err := u.requireSettings(); err != nil {
		return err
	}
	if u.plan.Controller != nil {
		if err := u.stopOurController(ctx); err != nil {
			return err
		}
	}
	if len(u.plan.Suites) != 0 && !published {
		unlock, err := u.quiesceMachine(ctx)
		if err != nil {
			return err
		}
		defer func() {
			if err := unlock(); err != nil {
				resultErr = u.evidenceUnavailable(err)
			}
		}()
	}
	switched := journalStep{Name: "switched"}
	if u.busRoot != "" {
		lock, err := storage.LockRootForEvidence(u.busRoot)
		if err != nil {
			if published || u.step("controller_stopping") != nil {
				return u.evidenceUnavailable(err)
			}
			if fresh && errors.Is(err, storage.ErrServerRunning) {
				return &terminalDecision{code: contract.CodeBusy}
			}
			return err
		}
		defer func() {
			if err := lock.Unlock(); err != nil {
				resultErr = u.evidenceUnavailable(err)
			}
		}()
		seen, err := lock.Evidence()
		if err != nil {
			if published || u.step("controller_stopping") != nil {
				return u.evidenceUnavailable(err)
			}
			return err
		}
		stamp := stampOf(seen)
		matches := u.approvedStore(stamp)
		if u.plan.Controller == nil {
			observed := u.plan.approvalPlan
			observed.Store = &stamp
			digest, err := digestPlan(observed)
			if err != nil {
				return err
			}
			matches = digest == u.plan.Digest
		}
		if !matches && !published {
			if fresh || u.plan.Controller != nil {
				return &terminalDecision{code: contract.CodeApprovalStale, stamp: &stamp}
			}
			return u.failStaging(contract.Refuse(contract.CodeStagingFailed))
		}
		if u.plan.Controller != nil && u.needsMigration() {
			switched.PreStamp = &stamp
		}
		if seen.Hat != u.plan.Store.Hat || seen.BusOrigin != u.plan.Store.BusOrigin {
			return u.interrupted("interrupted")
		}
	}
	if err := platform.RemoveStalePointerTemps(u.root, currentPointer); err != nil {
		if published {
			return u.interrupted("interrupted")
		}
		return u.failStaging(stagingIOFailed())
	}

	if u.step("switching") == nil {
		var from *string
		if prior := u.fromID(); prior != "" {
			from = &prior
		}
		if err := u.saveStep(journalStep{Name: "switching", From: from, To: &u.plan.Release.ID}); err != nil {
			return err
		}
	}
	if err := applyCheckpoint("before pointer"); err != nil {
		return err
	}
	verified := u.verifyRelease(ctx, path)
	if !verified && !published {
		return u.failStaging(contract.Refuse(contract.CodeStagingFailed))
	}
	// The strict pointer record publication also syncs the install directory
	// when replay finds a pointer that was already swapped.
	if verified && !(len(u.plan.Suites) > 0 && published) {
		swapErr := swapApplyPointer(u.root, currentPointer, target)
		if err := applyCheckpoint("after pointer"); err != nil {
			return err
		}
		current, err = readCurrentRelease(u.root)
		if err != nil || current != u.plan.Release.ID {
			if err == nil && current == u.fromID() {
				return u.failStaging(stagingIOFailed())
			}
			return u.interrupted("interrupted")
		}
		u.setApplyEffects("pointer")
		if swapErr != nil {
			// Even a plain strict-replace error can follow a successful rename.
			// Keep switching open so a retry confirms durability before migration.
			return u.interrupted("interrupted")
		}
	}
	record, err := readPointerRecord(u.root)
	if err != nil {
		return u.interrupted("interrupted")
	}
	if record == nil || record.OperationID != u.journal.OperationID {
		var previous *recordedRelease
		if record != nil {
			previous = &record.Current
		}
		record = &pointerRecord{
			SchemaVersion: 1, Previous: previous, OperationID: u.journal.OperationID, UpdatedAt: time.Now().UTC(),
			Current: recordedRelease{
				releaseRef: releaseRef{u.plan.Release.ID, u.plan.Release.ManifestSHA256},
				Version:    u.plan.Release.Version, StoreFormat: u.plan.TargetFormat, Root: u.plan.Scope.BusRoot,
			},
		}
	}
	if err := u.publishPointerRecord("pointer record", *record); err != nil {
		return err
	}
	return u.saveStep(switched)
}

func (u *applySession) publishPointerRecord(point string, record pointerRecord) error {
	if err := applyCheckpoint("before " + point); err != nil {
		return err
	}
	if err := writePointerRecord(u.root, record); err != nil {
		return u.interrupted("interrupted")
	}
	return applyCheckpoint("after " + point)
}

func (u *applySession) stage(ctx context.Context, path string, release trustedRelease) error {
	if err := applyCheckpoint("before stage"); err != nil {
		return err
	}
	dir, err := platform.OpenPublicationDir(filepath.Dir(path))
	if err != nil {
		return u.failStaging(stagingIOFailed())
	}
	defer dir.Close()
	if !u.verifyRelease(ctx, path) {
		// Staging can discard a damaged directory. The active release must
		// remain in place even if it changed after the initial apply check.
		if u.fromID() == u.plan.Release.ID {
			return u.failStaging(activeReleaseInvalid())
		}
		if release.raw == nil {
			release, err = loadRelease(ctx, u.plan.Release.Source, u.plan.Release.ManifestSHA256, nil)
			if err != nil {
				return u.failStaging(err)
			}
		}
		if _, err := stageRelease(ctx, u.root, u.journal.OperationID, release); err != nil {
			return u.failStaging(err)
		}
	} else if err := dir.Sync(); err != nil {
		return u.failStaging(stagingIOFailed())
	}
	if err := applyCheckpoint("after stage"); err != nil {
		return err
	}
	return u.saveStep(journalStep{Name: "staged"})
}

func (u *applySession) failStaging(err error) error {
	var refusal *contract.Refusal
	if !errors.As(err, &refusal) {
		return err
	}
	switch refusal.Code {
	case contract.CodeStagingFailed, contract.CodeStagingIOFailed:
		return stagingDecision(refusal)
	case contract.CodeSourceUnreachable:
		current, readErr := readCurrentRelease(u.root)
		if readErr == nil && current == u.fromID() && len(u.journal.Effects) == 0 &&
			u.step("switching") == nil && u.step("migrating") == nil {
			return stagingDecision(refusal)
		}
	}
	return err
}

func stagingDecision(refusal *contract.Refusal) error {
	data, _ := refusal.Data.(map[string]string)
	return &terminalDecision{code: refusal.Code, reason: data["reason"]}
}

func (u *applySession) approvedStore(stamp storeStamp) bool {
	approved := *u.plan.Store
	if u.plan.Controller != nil && stamp.Generation >= approved.Generation {
		approved.Generation = stamp.Generation
	}
	return stamp == approved
}

func activeReleaseInvalid() error {
	return contract.Refuse(contract.CodeStagingFailed).WithData(map[string]string{"reason": "active_release_invalid"})
}

func stampOf(seen storage.Evidence) storeStamp {
	return storeStamp{seen.Format, seen.Generation, seen.Hat, seen.BusOrigin}
}

func (u *applySession) interrupted(reason string) error {
	return contract.Refuse(contract.CodeRollbackUnverified).WithData(map[string]any{
		"reason": reason, "operation_id": u.journal.OperationID,
		"effects": u.withControllerEffect(append([]string{}, u.journal.Effects...)), "resume": u.journal.Resume,
	}).WithCommand(u.journal.Resume.nextStepCommand())
}

func (u *applySession) evidenceUnavailable(err error) error {
	if errors.Is(err, storage.ErrServerRunning) {
		return u.interrupted("store_busy")
	}
	return u.interrupted("interrupted")
}

func (u *applySession) observedEffects() []string {
	effects := u.withControllerEffect([]string{})
	current, err := readCurrentRelease(u.root)
	if u.journal.Operation == rollbackOperation {
		var plan struct {
			From releaseRef `json:"from"`
			To   releaseRef `json:"to"`
		}
		if err == nil && json.Unmarshal(u.journal.Plan, &plan) == nil && current == plan.To.ReleaseID {
			effects = append(effects, "pointer")
		}
		return appendObservedStoreEffect(effects, u.journal.Effects)
	}
	if err == nil && current == u.plan.Release.ID &&
		(u.fromID() != current || u.step("switched") != nil) {
		effects = append(effects, "pointer")
	}
	intent := u.step("migrating")
	if intent != nil {
		lock, err := storage.LockRootForEvidence(u.busRoot)
		if err == nil {
			defer lock.Unlock()
			seen, err := lock.Evidence()
			if err == nil {
				if migrationObserved(*intent.PreStamp, seen) {
					effects = append(effects, "store")
				}
				return effects
			}
		}
	}
	return appendObservedStoreEffect(effects, u.journal.Effects)
}

func (u *applySession) setApplyEffects(effects ...string) {
	u.journal.Effects = append([]string{}, effects...)
	if len(u.plan.Suites) == 0 {
		u.journal.Effects = u.withControllerEffect(u.journal.Effects)
	}
}

func (u *applySession) withControllerEffect(effects []string) []string {
	pending := u.step("controller_stopping") != nil && u.step("controller_started") == nil
	if len(u.plan.Suites) > 0 {
		pending = slices.ContainsFunc(u.plan.Suites, func(s machineSuite) bool {
			return u.journal.stepForBus("controller_stopping", s.BusRoot) != nil &&
				u.journal.stepForBus("controller_started", s.BusRoot) == nil
		})
	}
	if pending && !slices.Contains(effects, "controller") {
		return append(effects, "controller")
	}
	return effects
}

func appendObservedStoreEffect(effects, recorded []string) []string {
	if slices.Contains(recorded, "store") {
		return append(effects, "store")
	}
	return effects
}
