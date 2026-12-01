package install

import (
	"bytes"
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
)

var rollbackTestCarry = []byte(`{"schema_version":1,"batch":"00000000000000000000000000000000","counts":{"server.starts":1,"example_future_counter":2}}`)

func rollbackApplyOptions(t *testing.T, root, bus, version string, format int) (map[string]string, digestedPlan) {
	t.Helper()
	binary := []byte("release " + version)
	manifest := releaseFixtureManifest(binary)
	manifest.Version, manifest.StoreFormat = version, format
	source := t.TempDir()
	raw := marshalReleaseFixture(t, manifest)
	writeReleaseFixtureFile(t, filepath.Join(source, releaseManifestName), raw)
	writeReleaseFixtureFile(t, filepath.Join(source, manifest.Artefacts[0].File), binary)
	options := map[string]string{
		"install-root": root, "source": source, "sha256": releaseDigest(raw), "root": bus, "yes": "true",
	}
	data, _, err := buildInstallPlan(t.Context(), options)
	maintenanceOK(t, err)
	options["approve"] = data.Plan.Digest
	return options, data.Plan
}

func rollbackFixture(t *testing.T, format, target int) (map[string]string, digestedPlan, string) {
	t.Helper()
	root, bus := tempInstallRoot(t), applyStore(t, format)
	old, plan := rollbackApplyOptions(t, root, "", "1.0.0", format)
	useApplyChild(t, applyFixtureChild)
	applyFixture(t, old, contract.CodeOK)
	options, next := rollbackApplyOptions(t, root, bus, "1.1.0", target)
	useApplyChild(t, func(ctx context.Context, executable string, args ...string) ([]byte, error) {
		if len(args) >= 3 && args[2] == "--plan" {
			active, err := readCurrentRelease(root)
			if err != nil {
				return nil, err
			}
			if active == plan.Release.ID {
				return fmt.Appendf(nil, `{"code":"unchanged","data":{"from_version":%d,"to_version":%d}}`, format, format), nil
			}
			return nil, os.ErrInvalid
		}
		return applyFixtureChild(ctx, executable, args...)
	})
	return options, next, plan.Release.ID
}

func applyRollbackAttempt(t *testing.T, opts map[string]string, want contract.Code) *contract.Refusal {
	t.Helper()
	_, err := applyRelease(t.Context(), opts, nil)
	return assertReleaseRefusal(t, err, want)
}

func writeRollbackCarry(t *testing.T, root string, data []byte) {
	t.Helper()
	maintenanceOK(t, platform.WriteAtomicStrict(filepath.Join(root, rollbackCarry), data, 0600))
}

func TestAutomaticRollbackRejectsStoreOutsideUpdateScope(t *testing.T) {
	root, bus := tempInstallRoot(t), applyStore(t, 3)
	old, _ := rollbackApplyOptions(t, root, bus, "1.0.0", 3)
	useApplyChild(t, applyFixtureChild)
	applyFixture(t, old, contract.CodeRestartRequired)

	options, next := rollbackApplyOptions(t, root, "", "1.1.0", 3)
	useApplyChild(t, func(ctx context.Context, executable string, args ...string) ([]byte, error) {
		if args[0] == "--help" {
			active, err := readCurrentRelease(root)
			if err != nil {
				return nil, err
			}
			if active == next.Release.ID {
				return nil, errors.New("new binary failed its health check")
			}
		}
		return applyFixtureChild(ctx, executable, args...)
	})

	_, err := applyRelease(t.Context(), options, nil)
	current, pointerErr := readCurrentRelease(root)
	maintenanceOK(t, pointerErr)
	if current != next.Release.ID {
		t.Errorf("current release = %q, want %q", current, next.Release.ID)
	}
	assertReleaseRefusal(t, err, contract.CodeRollbackUnverified)
}

func TestRollbackFlipKeepsStoreAndQuarantinesCarry(t *testing.T) {
	opts, _, old := rollbackFixture(t, 2, 2)
	bus, root := opts["root"], opts["install-root"]
	before, err := rollbackFileHash(bus, maintenanceDB)
	maintenanceOK(t, err)
	writeRollbackCarry(t, bus, rollbackTestCarry)

	stop := errors.New("pointer swap interrupted before publication")
	swap := swapApplyPointer
	t.Cleanup(func() { swapApplyPointer = swap })
	swapApplyPointer = func(root, name, target string) error {
		if filepath.Base(target) == old {
			return stop
		}
		return swap(root, name, target)
	}
	applyRollbackAttempt(t, opts, contract.CodeRollbackUnverified)
	entry, err := findOpenJournal(root)
	maintenanceOK(t, err)
	if entry == nil {
		t.Fatal("missing resumable operation")
	}
	newCarry := []byte("new carry")
	writeRollbackCarry(t, bus, newCarry)
	swapApplyPointer = swap
	applyRollbackAttempt(t, opts, contract.CodePostSwitchCheckFailed)

	assertApplyPointer(t, root, old)
	record, err := readPointerRecord(root)
	maintenanceOK(t, err)
	if record.Previous != nil || record.OperationID != entry.OperationID {
		t.Fatalf("unexpected rollback record: %+v", record)
	}
	after, err := rollbackFileHash(bus, maintenanceDB)
	maintenanceOK(t, err)
	if before != after {
		t.Fatal("case (a) changed the store")
	}
	base := rollbackCarry + ".rolled-back-" + entry.OperationID
	for name, want := range map[string][]byte{base: rollbackTestCarry, base + ".1": newCarry} {
		got, err := readOwnerFile(filepath.Join(bus, name))
		maintenanceOK(t, err)
		if string(got) != string(want) {
			t.Fatalf("incorrect quarantined carry in %s", name)
		}
	}
	if _, err := os.Lstat(filepath.Join(bus, rollbackCarry)); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("carry still visible to previous release: %v", err)
	}
}

func TestRollbackReconcilesPublishedPointerOnStrictError(t *testing.T) {
	opts, plan, old := rollbackFixture(t, 2, 2)
	swap := swapApplyPointer
	t.Cleanup(func() { swapApplyPointer = swap })
	swapApplyPointer = func(root, name, target string) error {
		err := swap(root, name, target)
		if err == nil && filepath.Base(target) == old {
			return errors.New("strict replacement reported a sync error")
		}
		return err
	}
	refusal := applyRollbackAttempt(t, opts, contract.CodeRollbackUnverified)
	assertApplyPointer(t, opts["install-root"], old)
	if len(refusal.Data.(map[string]any)["effects"].([]string)) != 0 {
		t.Fatal("rollback reported a live pointer effect after the flip")
	}
	record, err := readPointerRecord(opts["install-root"])
	maintenanceOK(t, err)
	if record.Current.ReleaseID != plan.Release.ID {
		t.Fatal("pointer record published before durability was confirmed")
	}
	swapApplyPointer = swap
	applyRollbackAttempt(t, opts, contract.CodePostSwitchCheckFailed)
}

var rollbackFormat2 = flag.String("rollback-format2", "", "pinned format-2 binary for the carry rollback rehearsal")

func TestRollbackPinnedFormat2RejectsMixedCarryUntilQuarantined(t *testing.T) {
	if *rollbackFormat2 == "" {
		t.Skip("supply -rollback-format2 with the pinned format-2 binary")
	}
	ctx := t.Context()
	root, bus := tempInstallRoot(t), filepath.Join(tempInstallRoot(t), "store")
	run := func(exe string, args ...string) *exec.Cmd {
		return exec.CommandContext(ctx, exe, args...)
	}
	// Configure a temporary root. The deliberately out-of-range port is
	// rejected after startup rules run and before any socket is opened.
	config := run(*rollbackFormat2, "controller", "configure", "--root", bus,
		"--hat", "example", "--origin", "https://bus.example.test", "--listen", "localhost:65536", "--json")
	if out, err := config.CombinedOutput(); err != nil {
		t.Fatalf("cannot configure the pinned controller: %v\n%s", err, out)
	}

	old, plan := rollbackApplyOptions(t, root, "", "1.0.0", 2)
	binary, err := os.ReadFile(*rollbackFormat2)
	maintenanceOK(t, err)
	manifest := releaseFixtureManifest(binary)
	manifest.Version, manifest.StoreFormat = "1.0.0", 2
	raw := marshalReleaseFixture(t, manifest)
	writeReleaseFixtureFile(t, filepath.Join(old["source"], releaseManifestName), raw)
	writeReleaseFixtureFile(t, filepath.Join(old["source"], manifest.Artefacts[0].File), binary)
	old["sha256"] = releaseDigest(raw)
	data, _, err := buildInstallPlan(ctx, old)
	maintenanceOK(t, err)
	old["approve"], plan = data.Plan.Digest, data.Plan
	applyFixture(t, old, contract.CodeOK)

	probe := func() []byte {
		t.Helper()
		exe := filepath.Join(root, currentPointer, installedBinaryName())
		cmd := run(exe, "controller", "run", "--root", bus, "--json")
		var log bytes.Buffer
		cmd.Stderr = &log
		err := cmd.Run()
		var exit *exec.ExitError
		if !errors.As(err, &exit) {
			t.Fatalf("startup did not stop at its offline boundary: %v", err)
		}
		return log.Bytes()
	}
	writeRollbackCarry(t, bus, rollbackTestCarry)
	if log := probe(); !bytes.Contains(log, []byte(`"event":"start"`)) || bytes.Contains(log, []byte(`"event":"shutdown"`)) {
		t.Fatal("pinned binary did not reject mixed carry during startup")
	}

	opts, next := rollbackApplyOptions(t, root, bus, "1.1.0", 2)
	useApplyChild(t, func(ctx context.Context, exe string, args ...string) ([]byte, error) {
		if active, err := readCurrentRelease(root); err == nil && active == next.Release.ID {
			return nil, os.ErrInvalid
		}
		return exec.CommandContext(ctx, exe, args...).Output()
	})
	applyRollbackAttempt(t, opts, contract.CodePostSwitchCheckFailed)
	assertApplyPointer(t, root, plan.Release.ID)
	if log := probe(); !bytes.Contains(log, []byte(`"event":"shutdown"`)) {
		t.Fatal("pinned binary did not finish startup after carry quarantine")
	}
}
