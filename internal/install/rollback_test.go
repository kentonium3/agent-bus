package install

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"runtime"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
	"github.com/kentonium3/agent-bus/internal/storage"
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
			if active == plan.Release.ID || filepath.Base(filepath.Dir(executable)) == plan.Release.ID {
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

func TestPreviousReleaseDamageClosesAndPermitsForwardApply(t *testing.T) {
	for _, failure := range []string{"missing", "corrupt", "failed probe", "timed out probe"} {
		t.Run(failure, func(t *testing.T) {
			opts, next, old := rollbackFixture(t, 2, 2)
			root, bus := opts["install-root"], opts["root"]
			writeRollbackCarry(t, bus, rollbackTestCarry)
			oldExe := filepath.Join(root, "releases", old, installedBinaryName())
			priorProbeCalls := 0
			switch failure {
			case "missing":
				maintenanceOK(t, os.Remove(oldExe))
			case "corrupt":
				bytes, err := os.ReadFile(oldExe)
				maintenanceOK(t, err)
				bytes[0] ^= 1 // Same size, different pinned bytes.
				writeReleaseFixtureFile(t, oldExe, bytes)
			case "failed probe", "timed out probe":
				fixture := runInstallChild
				exe, err := os.Executable()
				maintenanceOK(t, err)
				useApplyChild(t, func(ctx context.Context, executable string, args ...string) ([]byte, error) {
					if executable == oldExe {
						priorProbeCalls++
						if failure == "timed out probe" {
							return nil, context.DeadlineExceeded
						}
						return exec.CommandContext(ctx, exe, "-test.invalid-rollback-fixture-flag").Output()
					}
					return fixture(ctx, executable, args...)
				})
			}
			before, err := rollbackFileHash(bus, maintenanceDB)
			maintenanceOK(t, err)
			want := contract.CodePreviousReleaseIncomplete
			if failure == "timed out probe" {
				want = contract.CodeRollbackUnverified
			}
			refusal := applyRollbackAttempt(t, opts, want)
			assertApplyPointer(t, root, next.Release.ID)
			record, err := readPointerRecord(root)
			maintenanceOK(t, err)
			entry, err := readJournal(root, record.OperationID)
			maintenanceOK(t, err)
			u := applySession{journal: entry}
			after, err := rollbackFileHash(bus, maintenanceDB)
			maintenanceOK(t, err)
			carry, err := platform.ReadOwnerFile(filepath.Join(bus, rollbackCarry))
			maintenanceOK(t, err)
			if u.step("rollback_verified") != nil || u.step("rollback_switched") != nil ||
				before != after || !bytes.Equal(carry, rollbackTestCarry) {
				t.Fatal("prior failure changed the store or claimed compensation")
			}
			open, err := findOpenJournal(root)
			maintenanceOK(t, err)
			if failure == "timed out probe" {
				resume := refusal.Data.(map[string]any)["resume"].(resumeCommand)
				if open == nil || resume.Command == "" || priorProbeCalls != 1 {
					t.Fatal("interrupted prior probe lost its resume")
				}
				useApplyChild(t, func(ctx context.Context, executable string, args ...string) ([]byte, error) {
					if args[0] == "controller" && args[2] == "--plan" {
						return []byte(`{"code":"unchanged","data":{"from_version":2,"to_version":2}}`), nil
					}
					return applyFixtureChild(ctx, executable, args...)
				})
				applyRollbackAttempt(t, opts, contract.CodePostSwitchCheckFailed)
				assertApplyPointer(t, root, old)
				return
			}
			if open != nil || entry.Result == nil || *entry.Result != want ||
				failure == "failed probe" && priorProbeCalls != 2 {
				t.Fatal("definitive prior failure did not close")
			}
			forward, plan := rollbackApplyOptions(t, root, "", "1.3.0", 3)
			useApplyChild(t, applyFixtureChild)
			applyFixture(t, forward, contract.CodeOK)
			assertApplyPointer(t, root, plan.Release.ID)
		})
	}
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

func TestMachineRollbackRestoresScopedPredecessor(t *testing.T) {
	ctx := t.Context()
	root, bus, registered := tempInstallRoot(t), applyStore(t, 3), applyStore(t, 3)
	old, oldPlan := rollbackApplyOptions(t, root, bus, "1.0.0", 3)
	useApplyChild(t, applyFixtureChild)
	applyFixture(t, old, contract.CodeRestartRequired)
	prior, err := readPointerRecord(root)
	maintenanceOK(t, err)
	prior.Current.Migration = &recordedMigration{
		PreStamp:     storeStamp{Format: 2, Generation: 4, Hat: "example", BusOrigin: "https://bus.example.test"},
		TargetFormat: 3, IntentGeneration: 4, Evidence: evidenceAmbiguous,
	}
	maintenanceOK(t, writePointerRecord(root, *prior))
	writeRollbackCarry(t, bus, rollbackTestCarry)
	before, err := rollbackFileHash(bus, maintenanceDB)
	maintenanceOK(t, err)

	options, next := rollbackApplyOptions(t, root, "", "1.1.0", 3)
	release, err := loadRelease(ctx, options["source"], options["sha256"], nil)
	maintenanceOK(t, err)
	entry := journalFixture(t, root)
	entry.Plan, err = json.Marshal(struct {
		approvalPlan
		Suites []journalSuite `json:"suites"`
	}{next.approvalPlan, []journalSuite{{BusRoot: platform.ToContractPath(registered), State: "stopped"}}})
	maintenanceOK(t, err)
	unlock, err := lockInstall(root)
	maintenanceOK(t, err)
	defer unlock()
	maintenanceOK(t, writeJournal(root, entry))
	u := applySession{root: root, plan: next, journal: &entry}
	maintenanceOK(t, u.stageAndSwitch(ctx, release, options))

	verified := 0
	useApplyChild(t, func(_ context.Context, executable string, args ...string) ([]byte, error) {
		switch executable {
		case filepath.Join(root, "releases", oldPlan.Release.ID, installedBinaryName()):
			verified++
		case u.executable():
			current, err := readCurrentRelease(root)
			maintenanceOK(t, err)
			if current == next.Release.ID {
				return nil, errors.New("new binary failed its health check")
			}
			verified++
		default:
			t.Fatalf("unexpected probe of %q", executable)
		}
		if !reflect.DeepEqual(args, []string{"--help"}) {
			t.Fatalf("machine compensation ran a scoped probe: %v", args)
		}
		return nil, nil
	})
	if err := u.check(ctx); err == nil {
		t.Fatal("new binary passed its check")
	}
	held, err := lockRollbackStore(bus)
	maintenanceOK(t, err)
	_, err = rollbackFailedApply(ctx, &u)
	maintenanceOK(t, held.Unlock())
	assertReleaseRefusal(t, err, contract.CodeRollbackUnverified)
	assertApplyPointer(t, root, next.Release.ID)

	pause := errors.New("pause after compensation pointer publication")
	useApplyCheckpoint(t, func(point string) error {
		if point == "before rollback pointer" {
			for _, path := range []string{bus, registered} {
				if lock, err := lockRollbackStore(path); !errors.Is(err, storage.ErrServerRunning) {
					if err == nil {
						_ = lock.Unlock()
					}
					t.Fatalf("compensation did not hold the verified root lock: %v", err)
				}
			}
		}
		if point == "after rollback pointer" {
			return pause
		}
		return nil
	})
	_, err = rollbackFailedApply(ctx, &u)
	if !errors.Is(err, pause) {
		t.Fatalf("compensation did not reach the pointer checkpoint: %v", err)
	}
	useApplyCheckpoint(t, func(string) error { return nil })
	u.journal, err = readJournal(root, entry.OperationID)
	maintenanceOK(t, err)
	_, err = rollbackFailedApply(ctx, &u)
	assertReleaseRefusal(t, err, contract.CodePostSwitchCheckFailed)
	assertApplyPointer(t, root, oldPlan.Release.ID)
	restored, err := readPointerRecord(root)
	maintenanceOK(t, err)
	after, err := rollbackFileHash(bus, maintenanceDB)
	maintenanceOK(t, err)
	carry, err := platform.ReadOwnerFile(filepath.Join(bus, rollbackCarry))
	maintenanceOK(t, err)
	if !reflect.DeepEqual(restored.Current, prior.Current) || before != after || !bytes.Equal(carry, rollbackTestCarry) ||
		u.step("rollback_verified") == nil || verified < 2 {
		t.Fatal("compensation lost prior release metadata, modified the store, or skipped binary verification")
	}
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
		got, err := platform.ReadOwnerFile(filepath.Join(bus, name))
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
		if active, err := readCurrentRelease(root); err == nil && active == next.Release.ID &&
			filepath.Base(filepath.Dir(exe)) != plan.Release.ID {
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

func TestRollbackPointerReadFailuresAreInterrupted(t *testing.T) {
	for _, failPointer := range []bool{true, false} {
		name := "record read"
		if failPointer {
			name = "pointer read"
		}
		t.Run(name, func(t *testing.T) {
			root := tempInstallRoot(t)
			record := filepath.Join(root, pointerRecordFile)
			maintenanceOK(t, platform.WriteAtomic(record, []byte("bad record"), 0600))
			old := time.Unix(946684800, 0)
			maintenanceOK(t, os.Chtimes(record, old, old))
			if failPointer {
				maintenanceOK(t, platform.WriteAtomic(filepath.Join(root, currentPointer), []byte("not a pointer"), 0600))
				if _, err := readCurrentRelease(root); err == nil {
					t.Fatal("fixture did not fail the current pointer read")
				}
			} else {
				if _, err := readCurrentRelease(root); err != nil {
					t.Fatalf("fixture failed before reaching the pointer record: %v", err)
				}
			}
			u := applySession{root: root, journal: &updateJournal{OperationID: stageTestOperation(t)}}
			_, _, _, err := u.rollbackFiles(releaseRef{}, nil)
			refusal := assertReleaseRefusal(t, err, contract.CodeRollbackUnverified)
			if refusal.Data.(map[string]any)["reason"] != "interrupted" {
				t.Fatalf("rollback reason = %v", refusal.Data)
			}
			if runtime.GOOS == "linux" {
				// A record read updates atime on the test filesystem. The record
				// failure subtest is the positive control for this observation.
				info, err := os.Stat(record)
				maintenanceOK(t, err)
				atime := reflect.ValueOf(info.Sys()).Elem().FieldByName("Atim").FieldByName("Sec").Int()
				if (atime == old.Unix()) != failPointer {
					t.Fatalf("record atime = %d after %s", atime, name)
				}
			}
		})
	}
}
