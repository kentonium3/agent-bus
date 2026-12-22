package install

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/kentonium3/agent-bus/internal/adminsettings"
	"github.com/kentonium3/agent-bus/internal/adminsettings/settingstest"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
	"github.com/kentonium3/agent-bus/internal/service"
	"github.com/kentonium3/agent-bus/internal/storage"
	"github.com/kentonium3/agent-bus/internal/storage/migrate"
)

func TestInstallPlanPinNormalization(t *testing.T) {
	source, raw := directoryReleaseFixture(t, []byte("release bytes"))
	digest := releaseDigest(raw)
	options := map[string]string{
		"install-root": tempInstallRoot(t),
		"source":       source,
		"sha256":       strings.ToUpper(digest),
	}
	data, release, err := buildInstallPlan(t.Context(), options)
	if err != nil {
		t.Fatal(err)
	}
	if release.ManifestSHA256 != digest || data.Plan.Release.ManifestSHA256 != digest {
		t.Fatalf("release pin = %q, plan pin = %q, want %q", release.ManifestSHA256, data.Plan.Release.ManifestSHA256, digest)
	}

	for _, pin := range []string{digest[:63], ""} {
		options["sha256"] = pin
		_, _, err := buildInstallPlan(t.Context(), options)
		assertReleaseRefusal(t, err, contract.CodeUsageInvalid)
	}
}

func TestLivePlanApprovalBindsController(t *testing.T) {
	m, f, opts, live := newServiceApply(t, 3, service.Active, "systemd")
	if live.Controller == nil || live.Controller.Unit != f.name || live.Controller.Manager != m.Name() {
		t.Fatal("the live plan omitted the owned controller")
	}
	f.releaseStore()
	m.states[f.name] = service.Inactive
	refusal := applyRollbackAttempt(t, opts, contract.CodeApprovalStale)
	offline := refusal.Data.(planData).Plan
	if offline.Controller != nil || offline.Digest == live.Digest || *offline.Store != *live.Store {
		t.Fatal("losing the controller did not stale the approval over the same store")
	}
	entry, err := findOpenJournal(f.root)
	maintenanceOK(t, err)
	if entry != nil || len(m.mutations) != 0 {
		t.Fatal("stale approval opened an operation or mutated the unit")
	}
}

func TestLivePlanApprovalAcceptsWriteBeforeApply(t *testing.T) {
	_, f, opts, _ := newServiceApply(t, storage.CurrentFormat, service.Active, "systemd")
	settingstest.Write(t, f.bus, adminsettings.File{})
	original := probeRootStatus
	probeRootStatus = func(ctx context.Context, root string) (int, string, string, error) {
		stamp, _, _, err := readLiveStatus(ctx, root)
		return stamp.Format, stamp.Hat, stamp.BusOrigin, err
	}
	t.Cleanup(func() { probeRootStatus = original })
	result, err := planHandler(t.Context(), opts, nil)
	maintenanceOK(t, err)
	data := result.Data.(planData)
	_, suffix, found := strings.Cut(data.Choices[1].Command, "'--approve' '")
	approve, _, complete := strings.Cut(suffix, "'")
	if !found || !complete {
		t.Fatal("plan command is missing its approval argument")
	}
	opts["approve"] = approve

	f.releaseStore()
	store, err := storage.Open(f.bus, migrate.Families(), storage.Options{Clock: platform.SystemClock{}})
	maintenanceOK(t, err)
	bearer, err := contract.NewID('c')
	maintenanceOK(t, err)
	writeErr := store.Update(func(tx *storage.Tx) error {
		tx.Change(storage.Change{By: "command", Name: "identity.issue"})
		_, err := writeOperator(store, tx, bearer, data.Plan.Store.BusOrigin)
		return err
	})
	maintenanceOK(t, store.Close())
	maintenanceOK(t, writeErr)
	stamp := stampOf(readApplyEvidence(t, f.bus))
	if stamp.Generation <= data.Plan.Store.Generation {
		t.Fatal("write did not advance the store generation")
	}
	useLiveReply(t, f.bus, stamp)
	f.holdStore(t)

	applyFixture(t, opts, contract.CodeOK)
	entry := validatedApplyJournal(t, f.root, contract.CodeOK)
	var recorded approvalPlan
	maintenanceOK(t, json.Unmarshal(entry.Plan, &recorded))
	if entry.Approval.Digest != data.Plan.Digest || recorded.Store == nil || *recorded.Store != *data.Plan.Store {
		t.Fatal("journal did not preserve the approved digest and stamp")
	}
}
