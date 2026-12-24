package install

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/adminsettings"
	"github.com/kentonium3/agent-bus/internal/adminsettings/settingstest"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
	"github.com/kentonium3/agent-bus/internal/service"
	"github.com/kentonium3/agent-bus/internal/storage"
	"github.com/kentonium3/agent-bus/internal/storage/migrate"
)

func approvedApply(t *testing.T, busRoot string) (map[string]string, digestedPlan) {
	t.Helper()
	source, raw := directoryReleaseFixture(t, []byte("release bytes"))
	options := map[string]string{
		"install-root": tempInstallRoot(t), "source": source, "sha256": releaseDigest(raw),
		"root": busRoot, "yes": "true",
	}
	data, _, err := buildInstallPlan(t.Context(), options)
	maintenanceOK(t, err)
	options["approve"] = data.Plan.Digest
	return options, data.Plan
}

func useApplyChild(t *testing.T, run func(context.Context, string, ...string) ([]byte, error)) {
	t.Helper()
	prior := runInstallChild
	runInstallChild = run
	t.Cleanup(func() { runInstallChild = prior })
}

func useApplyCheckpoint(t *testing.T, checkpoint func(string) error) {
	t.Helper()
	prior := applyCheckpoint
	applyCheckpoint = checkpoint
	t.Cleanup(func() { applyCheckpoint = prior })
}

// applyFixtureChild simulates the release binary at executable. Like a real
// binary, it supports only the store format its release manifest declares.
func applyFixtureChild(ctx context.Context, executable string, args ...string) ([]byte, error) {
	switch args[0] {
	case "--help":
		return nil, nil
	case "controller":
		if args[2] == "--journal" {
			return []byte(`{"code":"ok"}`), nil
		}
		raw, err := os.ReadFile(filepath.Join(filepath.Dir(executable), releaseManifestName))
		if err != nil {
			return nil, err
		}
		manifest, err := decodeReleaseManifest(raw)
		if err != nil {
			return nil, err
		}
		root := args[3] // controller migrate --root <root> or --plan --root <root>
		if args[2] == "--plan" {
			root = args[4]
		}
		format, err := migrate.ReadFormat(root)
		if err != nil {
			return nil, err
		}
		switch {
		case format > manifest.StoreFormat:
			return []byte(`{"code":"migration_required"}`), errors.New("store format is newer than the release")
		case args[2] == "--plan" && format == manifest.StoreFormat:
			return fmt.Appendf(nil, `{"code":"unchanged","data":{"from_version":%[1]d,"to_version":%[1]d}}`, format), nil
		case args[2] == "--plan":
			return fmt.Appendf(nil, `{"code":"ok","data":{"from_version":%d,"to_version":%d}}`, format, manifest.StoreFormat), nil
		case args[2] == "--root":
			_, err = migrate.MigrateContext(ctx, root, manifest.StoreFormat, filepath.Join(root, "snapshots"))
			return nil, err
		}
	}
	return nil, fmt.Errorf("unexpected child arguments: %q", args)
}

func applyFixture(t *testing.T, options map[string]string, want contract.Code) {
	t.Helper()
	got, err := applyRelease(t.Context(), options, nil)
	if want == contract.CodeRestartRequired {
		assertReleaseRefusal(t, err, want)
	} else {
		maintenanceOK(t, err)
	}
	if got.Code != want {
		t.Fatalf("apply result = %s, want %s", got.Code, want)
	}
}

func assertApplyPointer(t *testing.T, root, want string) {
	t.Helper()
	got, err := readCurrentRelease(root)
	if err != nil || got != want {
		t.Fatalf("current release = %q, %v, want %q", got, err, want)
	}
}

func TestApplyProcessInterruptions(t *testing.T) {
	for _, publication := range []string{
		"retain installer", "approved", "stage", "staged", "switching", "pointer", "pointer record",
		"switched", "migrating", "migrate child", "migrated", "migration pointer record", "checked", "close",
	} {
		for _, side := range []string{"before ", "after "} {
			point := side + publication
			t.Run(point, func(t *testing.T) {
				busRoot := applyStore(t, 2)
				options, plan := approvedApply(t, busRoot)
				root := options["install-root"]
				ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
				defer cancel()
				binary, err := os.Executable()
				maintenanceOK(t, err)
				cmd := exec.CommandContext(ctx, binary, "-test.run=^TestApplyInterruptedChild$", "--",
					root, options["source"], options["sha256"], busRoot, options["approve"], point)
				out, err := cmd.CombinedOutput()
				var exit *exec.ExitError
				if !errors.As(err, &exit) || exit.ExitCode() != 42 {
					t.Fatalf("missed checkpoint %q: %v\n%s", point, err, out)
				}

				published := slices.Contains([]string{"switched", "migrating", "migrate child", "migrated",
					"pointer record", "migration pointer record", "checked", "close"}, publication) || point == "after pointer"
				if published {
					assertApplyPointer(t, root, plan.Release.ID)
				} else {
					assertApplyPointer(t, root, "")
				}
				committed := slices.Contains([]string{"migrated", "migration pointer record", "checked", "close"}, publication) ||
					point == "after migrate child"
				wantFormat := 2
				if committed {
					wantFormat = 3
				}
				stamp, err := migrate.ReadStamp(busRoot)
				maintenanceOK(t, err)
				if stamp.Format != wantFormat {
					t.Fatalf("store format = %d, want %d", stamp.Format, wantFormat)
				}

				entry, err := findOpenJournal(root)
				maintenanceOK(t, err)
				wantOpen := publication != "retain installer" && point != "before approved" && point != "after close"
				if (entry != nil) != wantOpen {
					t.Fatalf("open journal present = %t, want %t", entry != nil, wantOpen)
				}
				useApplyChild(t, applyFixtureChild)
				if point == "after close" {
					data, _, err := buildInstallPlan(t.Context(), options)
					maintenanceOK(t, err)
					options["approve"] = data.Plan.Digest
					applyFixture(t, options, contract.CodeUnchanged)
				} else {
					applyFixture(t, options, contract.CodeRestartRequired)
				}
				assertApplyPointer(t, root, plan.Release.ID)
				record, err := readPointerRecord(root)
				maintenanceOK(t, err)
				if record == nil || record.Current.Migration == nil || record.Current.Migration.Evidence != evidenceChain {
					t.Fatal("retry failed to record the migration chain")
				}
				if wantOpen && record.OperationID != entry.OperationID {
					t.Fatal("retry created a different operation")
				}
				closed, err := readJournal(root, record.OperationID)
				maintenanceOK(t, err)
				if closed.State != "closed" || closed.Result == nil || *closed.Result != contract.CodeRestartRequired {
					t.Fatal("retry failed to preserve the closed journal result")
				}
				if seen := readApplyEvidence(t, busRoot); len(seen.Rows) != 1 || seen.Generation != 2 {
					t.Fatalf("retry changed the number of migrations: %+v", seen)
				}
			})
		}
	}
}

func TestApplyInterruptedChild(t *testing.T) {
	i := slices.Index(os.Args, "--")
	if i < 0 {
		t.Skip("apply subprocess only")
	}
	args := os.Args[i+1:]
	useApplyChild(t, applyFixtureChild)
	if len(args) > 6 {
		// A mispackaged release migrates only to format 3, below its declared format.
		useApplyChild(t, func(ctx context.Context, executable string, child ...string) ([]byte, error) {
			if len(child) > 3 && child[2] == "--root" {
				_, err := migrate.MigrateContext(ctx, child[3], 3, filepath.Join(child[3], "snapshots"))
				return nil, err
			}
			return applyFixtureChild(ctx, executable, child...)
		})
	}
	useApplyCheckpoint(t, func(point string) error {
		if point == args[5] {
			os.Exit(42)
		}
		return nil
	})
	_, err := applyRelease(t.Context(), map[string]string{
		"install-root": args[0], "source": args[1], "sha256": args[2],
		"root": args[3], "approve": args[4], "yes": "true",
	}, nil)
	t.Fatalf("missed checkpoint: %v", err)
}

func TestApplyPreflightBusy(t *testing.T) {
	busRoot := applyStore(t, 2)
	options, _ := approvedApply(t, busRoot)
	unlock, err := storage.LockRoot(busRoot)
	maintenanceOK(t, err)
	defer func() { maintenanceOK(t, unlock()) }()
	useApplyCheckpoint(t, func(point string) error {
		t.Fatalf("busy preflight reached %q", point)
		return nil
	})
	_, err = applyRelease(t.Context(), options, nil)
	refusal := assertReleaseRefusal(t, err, contract.CodeBusy)
	if refusal.RetryAfter != 1 || refusal.Data.(map[string]string)["reason"] != "controller_running" {
		t.Fatalf("busy response retry = %d, data = %v", refusal.RetryAfter, refusal.Data)
	}
	root := options["install-root"]
	assertApplyPointer(t, root, "")
	record, err := readPointerRecord(root)
	maintenanceOK(t, err)
	entry, err := findOpenJournal(root)
	maintenanceOK(t, err)
	if record != nil || entry != nil {
		t.Fatal("busy preflight published a record")
	}
}

func TestApplyRejectsUnknownJournalNames(t *testing.T) {
	for _, name := range []string{"unknown_step", "unknown_intent"} {
		t.Run(name, func(t *testing.T) {
			options, _ := approvedApply(t, "")
			stop := errors.New("stop after approval")
			useApplyCheckpoint(t, func(point string) error {
				if point == "after approved" {
					return stop
				}
				return nil
			})
			_, err := applyRelease(t.Context(), options, nil)
			if !errors.Is(err, stop) {
				t.Fatalf("apply stopped with %v, want checkpoint", err)
			}
			root := options["install-root"]
			entry, err := findOpenJournal(root)
			maintenanceOK(t, err)
			if entry == nil {
				t.Fatal("missing open journal")
			}
			outcome := "ok"
			if name == "unknown_intent" {
				outcome = "intent"
			}
			entry.Steps = append(entry.Steps, journalStep{Name: name, At: time.Now().UTC(), Outcome: outcome})
			maintenanceOK(t, writeJournal(root, *entry))
			_, err = applyRelease(t.Context(), options, nil)
			if !errors.Is(err, os.ErrInvalid) {
				t.Fatalf("resuming with %q returned %v", name, err)
			}
			assertApplyPointer(t, root, "")
		})
	}
}

func TestApplyReverifiesStagedDirectoryBeforeSwitch(t *testing.T) {
	for _, name := range []string{installedBinaryName(), "unexpected-file"} {
		t.Run(name, func(t *testing.T) {
			options, plan := approvedApply(t, "")
			root := options["install-root"]
			useApplyCheckpoint(t, func(point string) error {
				if point == "before pointer" {
					path := filepath.Join(root, "releases", plan.Release.ID, name)
					writeReleaseFixtureFile(t, path, []byte("changed"))
				}
				return nil
			})
			_, err := applyRelease(t.Context(), options, nil)
			assertReleaseRefusal(t, err, contract.CodeStagingFailed)
			assertApplyPointer(t, root, "")
		})
	}
}

func TestApplyStrictReplaceErrorMayHavePublished(t *testing.T) {
	options, plan := approvedApply(t, "")
	useApplyChild(t, applyFixtureChild)
	prior := swapApplyPointer
	t.Cleanup(func() { swapApplyPointer = prior })
	swapApplyPointer = func(root, name, target string) error {
		maintenanceOK(t, platform.SwapPointer(root, name, target))
		return errors.New("strict replacement reported a sync error")
	}
	_, err := applyRelease(t.Context(), options, nil)
	refusal := assertReleaseRefusal(t, err, contract.CodeRollbackUnverified)
	if effects := refusal.Data.(map[string]any)["effects"].([]string); !slices.Equal(effects, []string{"pointer"}) {
		t.Fatalf("strict replacement effects = %v", effects)
	}
	assertApplyPointer(t, options["install-root"], plan.Release.ID)
	swapApplyPointer = prior
	applyFixture(t, options, contract.CodeOK)
}

func TestApplyResumesAutomaticCompensation(t *testing.T) {
	root := tempInstallRoot(t)
	useApplyChild(t, applyFixtureChild)
	old, oldPlan := rollbackApplyOptions(t, root, "", "1.0.0", 3)
	applyFixture(t, old, contract.CodeOK)
	update, plan := rollbackApplyOptions(t, root, "", "1.1.0", 3)
	predecessor := filepath.Join(root, "releases", oldPlan.Release.ID, installedBinaryName())
	useApplyChild(t, func(ctx context.Context, exe string, args ...string) ([]byte, error) {
		if exe == predecessor {
			return applyFixtureChild(ctx, exe, args...)
		}
		current, err := readCurrentRelease(root)
		if err != nil {
			return nil, err
		}
		if current == plan.Release.ID {
			return nil, errors.New("unhealthy target release")
		}
		return applyFixtureChild(ctx, exe, args...)
	})
	pause := errors.New("interrupted before compensating pointer publication")
	useApplyCheckpoint(t, func(point string) error {
		if point == "before rollback pointer" {
			return pause
		}
		return nil
	})
	handler := Handlers()[applyOperation]
	if _, err := handler(t.Context(), update, nil); !errors.Is(err, pause) {
		t.Fatalf("apply did not reach compensation checkpoint: %v", err)
	}
	assertApplyPointer(t, root, plan.Release.ID)
	entry, err := findOpenJournal(root)
	maintenanceOK(t, err)
	if entry == nil {
		t.Fatal("interrupted compensation left no open journal")
	}
	session := applySession{journal: entry}
	if step := session.step("rolling_back"); step == nil || step.Direction != "automatic" {
		t.Fatal("apply did not record automatic rollback intent")
	}
	useApplyCheckpoint(t, func(string) error { return nil })
	_, err = handler(t.Context(), update, nil)
	requireRefusal(t, err, contract.CodePostSwitchCheckFailed, nil)
	assertApplyPointer(t, root, oldPlan.Release.ID)
	closed, err := readJournal(root, entry.OperationID)
	maintenanceOK(t, err)
	if closed.State != "closed" || closed.Result == nil || *closed.Result != contract.CodePostSwitchCheckFailed ||
		len(closed.Effects) != 0 {
		t.Fatal("resume did not close the original compensation journal without effects")
	}
}

func TestApplyPlanReleaseID(t *testing.T) {
	root := tempInstallRoot(t)
	const prefix = "0123456789ab"
	digest := prefix + strings.Repeat("c", 52)
	for _, tc := range []struct {
		name, id, digest string
		want             error
	}{
		{"match", "1.12.3-0123456789ab", digest, nil},
		{"mismatch", "1.12.3-0123456789ac", digest, os.ErrInvalid},
		{"short digest", "1.12.3-0123456789ab", prefix[:11], os.ErrInvalid},
		{"invalid digest tail", "1.12.3-0123456789ab", digest[:63] + "G", os.ErrInvalid},
	} {
		t.Run(tc.name, func(t *testing.T) {
			session := applySession{root: root, plan: digestedPlan{approvalPlan: approvalPlan{
				Operation: applyOperation, InstallRoot: platform.ToContractPath(root), Scope: installScope{Kind: "binary"},
				Release:      planRelease{ID: tc.id, Version: "1.12.3", ManifestSHA256: tc.digest, StoreFormat: 3},
				TargetFormat: 3,
			}}}
			if err := session.validatePlan(); err != tc.want {
				t.Errorf("validatePlan = %v, want %v", err, tc.want)
			}
		})
	}
}

func TestApplyLostMigrationReply(t *testing.T) {
	for _, separate := range []bool{false, true} {
		name := "previous-server-write"
		if separate {
			name = "separate-migration"
		}
		t.Run(name, func(t *testing.T) {
			busRoot := applyStore(t, 1)
			options, plan := approvedApply(t, busRoot)
			root := options["install-root"]
			stop := errors.New("installer stopped after losing the reply")
			useApplyCheckpoint(t, func(point string) error {
				if point == "after migrating" && !separate {
					editApplyStoreMeta(t, busRoot, func(meta *storage.Meta) {
						meta.Generation++
						meta.Revision++
					})
				}
				if point == "after migrate child" {
					return stop
				}
				return nil
			})
			calls := 0
			useApplyChild(t, func(ctx context.Context, exe string, args ...string) ([]byte, error) {
				if args[2] != "--root" {
					return applyFixtureChild(ctx, exe, args...)
				}
				calls++
				target := 3
				if separate {
					target = 2
				}
				return nil, killApplyMigrateChild(t, ctx, busRoot, target)
			})
			_, err := applyRelease(t.Context(), options, nil)
			if !errors.Is(err, stop) {
				t.Fatalf("apply stopped with %v, want lost reply checkpoint", err)
			}
			partial := readApplyEvidence(t, busRoot)
			if separate {
				if partial.Format != 2 || len(partial.Rows) != 1 {
					t.Fatalf("child did not commit exactly one migration: %+v", partial)
				}
				_, err := migrate.Migrate(busRoot, 3, filepath.Join(busRoot, "snapshots"))
				maintenanceOK(t, err)
			}
			seen := readApplyEvidence(t, busRoot)
			if len(seen.Rows) != 2 {
				t.Fatalf("migration rows = %v, want two rows", seen.Rows)
			}
			if separate && seen.Rows[0].Snapshot == seen.Rows[1].Snapshot {
				t.Fatal("separate invocation reused the first snapshot")
			}

			applyFixture(t, options, contract.CodeRestartRequired)
			if calls != 1 {
				t.Fatalf("migration child launched %d times, want once", calls)
			}
			record, err := readPointerRecord(root)
			maintenanceOK(t, err)
			entry, err := readJournal(root, record.OperationID)
			maintenanceOK(t, err)
			for _, proof := range []*recordedMigration{entry.Migration, record.Current.Migration} {
				if proof == nil || proof.PreStamp != *plan.Store || proof.IntentGeneration != plan.Store.Generation {
					t.Fatalf("missing migration intent evidence: %+v", proof)
				}
				if separate {
					if proof.Evidence != evidenceAmbiguous || proof.GenerationAfter != nil || proof.Snapshot != nil || proof.SnapshotSHA256 != nil {
						t.Fatalf("separate migration evidence = %+v, want ambiguous without a ceiling", proof)
					}
				} else {
					assertApplyChain(t, proof, seen, busRoot, plan.Store.Generation+1)
				}
			}
		})
	}
}

func killApplyMigrateChild(t *testing.T, ctx context.Context, root string, target int) error {
	t.Helper()
	binary, err := os.Executable()
	maintenanceOK(t, err)
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, binary, "-test.run=^TestApplyMigrateChild$", "--", root, strconv.Itoa(target))
	stdin, err := cmd.StdinPipe()
	maintenanceOK(t, err)
	defer stdin.Close()
	stdout, err := cmd.StdoutPipe()
	maintenanceOK(t, err)
	cmd.Stderr = os.Stderr
	maintenanceOK(t, cmd.Start())
	marker, readErr := bufio.NewReader(stdout).ReadString('\n')
	killErr := cmd.Process.Kill()
	waitErr := cmd.Wait()
	maintenanceOK(t, readErr)
	maintenanceOK(t, killErr)
	var exit *exec.ExitError
	if marker != "committed\n" || !errors.As(waitErr, &exit) || exit.ExitCode() == 0 {
		t.Fatalf("migration child marker = %q, wait = %v", marker, waitErr)
	}
	return waitErr
}

func TestApplyMigrateChild(t *testing.T) {
	i := slices.Index(os.Args, "--")
	if i < 0 {
		t.Skip("migration subprocess only")
	}
	root := os.Args[i+1]
	target, err := strconv.Atoi(os.Args[i+2])
	maintenanceOK(t, err)
	_, err = migrate.Migrate(root, target, filepath.Join(root, "snapshots"))
	maintenanceOK(t, err)
	_, err = fmt.Fprintln(os.Stdout, "committed")
	maintenanceOK(t, err)
	_, err = io.Copy(io.Discard, os.Stdin)
	maintenanceOK(t, err)
	t.Fatal("migration child reached its reply")
}

type stalledApplySource struct {
	releaseSource
	stall func() error
}

func (s stalledApplySource) open(ctx context.Context, name string) (io.ReadCloser, error) {
	if err := s.stall(); err != nil {
		return nil, err
	}
	return s.releaseSource.open(ctx, name)
}

func TestApplyStagesWithoutExclusiveStoreLock(t *testing.T) {
	busRoot := applyStore(t, 2)
	options, plan := approvedApply(t, busRoot)
	_, release, err := buildInstallPlan(t.Context(), options)
	maintenanceOK(t, err)
	release.source = stalledApplySource{release.source, func() error {
		unlock, err := storage.LockRoot(busRoot)
		if err != nil {
			t.Fatalf("stalled source could not acquire the store lock: %v", err)
		}
		return unlock()
	}}
	u := applySession{root: options["install-root"], plan: plan}
	maintenanceOK(t, u.validatePlan())
	maintenanceOK(t, u.stageAndSwitch(t.Context(), release, options))
	assertApplyPointer(t, u.root, plan.Release.ID)
}

func TestApplyMissingAssetClosesJournal(t *testing.T) {
	options, plan := approvedApply(t, "")
	useApplyChild(t, applyFixtureChild)
	release, err := loadRelease(t.Context(), options["source"], options["sha256"], nil)
	maintenanceOK(t, err)
	asset := filepath.Join(options["source"], release.Artefact.File)
	binary, err := os.ReadFile(asset)
	maintenanceOK(t, err)
	maintenanceOK(t, os.Remove(asset))
	_, err = applyRelease(t.Context(), options, nil)
	assertReleaseRefusal(t, err, contract.CodeSourceUnreachable)

	root := options["install-root"]
	assertApplyPointer(t, root, "")
	entries, err := os.ReadDir(filepath.Join(root, journalDir))
	maintenanceOK(t, err)
	if len(entries) != 1 {
		t.Fatalf("want one journal, got %d", len(entries))
	}
	entry, err := readJournal(root, strings.TrimSuffix(entries[0].Name(), ".json"))
	maintenanceOK(t, err)
	if entry.State != "closed" || entry.Result == nil || *entry.Result != contract.CodeSourceUnreachable || len(entry.Effects) != 0 {
		t.Fatalf("wrong journal state after staging refusal: %s, %v, %v", entry.State, entry.Result, entry.Effects)
	}

	source, raw := directoryReleaseFixture(t, binary)
	options["source"], options["sha256"] = source, releaseDigest(raw)
	data, _, err := buildInstallPlan(t.Context(), options)
	maintenanceOK(t, err)
	options["approve"] = data.Plan.Digest
	applyFixture(t, options, contract.CodeOK)
	assertApplyPointer(t, root, plan.Release.ID)
}

func TestApplyRejectsDamagedActiveRelease(t *testing.T) {
	options, plan := approvedApply(t, "")
	useApplyChild(t, applyFixtureChild)
	applyFixture(t, options, contract.CodeOK)
	data, _, err := buildInstallPlan(t.Context(), options)
	maintenanceOK(t, err)
	options["approve"] = data.Plan.Digest
	root := options["install-root"]
	path := filepath.Join(root, "releases", plan.Release.ID, installedBinaryName())
	tampered := []byte("altered bytes")
	maintenanceOK(t, os.WriteFile(path, tampered, 0700))

	_, err = applyRelease(t.Context(), options, nil)
	refusal := assertReleaseRefusal(t, err, contract.CodeStagingFailed)
	if got, ok := refusal.Data.(map[string]string); !ok || got["reason"] != "active_release_invalid" {
		t.Fatalf("wrong staging refusal data: %v", refusal.Data)
	}
	assertApplyPointer(t, root, plan.Release.ID)
	assertStageFile(t, path, tampered)
}

func TestApplyRejectsSameReleaseScopeMigration(t *testing.T) {
	options, plan := approvedApply(t, "")
	useApplyChild(t, applyFixtureChild)
	applyFixture(t, options, contract.CodeOK)
	root, bus := options["install-root"], applyStore(t, 2)
	options["root"] = bus
	data, _, err := buildInstallPlan(t.Context(), options)
	maintenanceOK(t, err)
	options["approve"] = data.Plan.Digest
	before, err := migrate.ReadStamp(bus)
	maintenanceOK(t, err)

	_, err = applyRelease(t.Context(), options, nil)
	assertReleaseRefusal(t, err, contract.CodeUsageInvalid)
	after, err := migrate.ReadStamp(bus)
	maintenanceOK(t, err)
	if after != before {
		t.Fatalf("store stamp changed from %+v to %+v", before, after)
	}
	record, err := readPointerRecord(root)
	maintenanceOK(t, err)
	if record.Current.Root != nil || record.Current.ReleaseID != plan.Release.ID {
		t.Fatal("active release or scope changed")
	}
	entry, err := findOpenJournal(root)
	maintenanceOK(t, err)
	if entry != nil {
		t.Fatal("refusal left an open journal")
	}
	_, err = verifyInstall(t.Context(), options, nil)
	maintenanceOK(t, err)
}

func TestApplyKeepsActiveReleaseDamagedDuringStaging(t *testing.T) {
	options, plan := approvedApply(t, "")
	useApplyChild(t, applyFixtureChild)
	applyFixture(t, options, contract.CodeOK)
	options["root"] = applyStore(t, 3)
	data, _, err := buildInstallPlan(t.Context(), options)
	maintenanceOK(t, err)
	options["approve"] = data.Plan.Digest
	root := options["install-root"]
	path := filepath.Join(root, "releases", plan.Release.ID, installedBinaryName())
	tampered := []byte("altered bytes")
	useApplyCheckpoint(t, func(point string) error {
		if point == "before stage" {
			return os.WriteFile(path, tampered, 0700)
		}
		return nil
	})

	_, err = applyRelease(t.Context(), options, nil)
	assertReleaseRefusal(t, err, contract.CodeStagingFailed)
	assertApplyPointer(t, root, plan.Release.ID)
	assertStageFile(t, path, tampered)
}

// Risk: the update goes back because the migration refused, and the admin is
// told only that a check failed (R-9). The refusal survives an interruption
// after the rollback began.
func TestApplyReportsTheMigrationRefusal(t *testing.T) {
	bus := applyStore(t, 1)
	options, _ := approvedApply(t, bus)
	refusal := contract.Refuse(contract.CodeRecordCorrupt).WithData(map[string]any{"bucket": "governance", "family": "policies"})
	useApplyChild(t, func(ctx context.Context, exe string, args ...string) ([]byte, error) {
		if args[2] == "--root" {
			return contract.RefusalEnvelope("controller.migrate", refusal.WithCommand("agent-bus example")), errors.New("exit status 2")
		}
		return applyFixtureChild(ctx, exe, args...)
	})
	stop := errors.New("installer stopped")
	useApplyCheckpoint(t, func(point string) error {
		if point == "after rolling_back" {
			return stop
		}
		return nil
	})
	if _, err := applyRelease(t.Context(), options, nil); !errors.Is(err, stop) {
		t.Fatalf("apply = %v, want the interruption", err)
	}
	useApplyCheckpoint(t, func(string) error { return nil })
	got := applyRollbackAttempt(t, options, contract.CodePostSwitchCheckFailed)
	raw := contract.RefusalEnvelope(applyOperation, got)
	validatedApplyResponse(t, raw)
	want := `"migration":{"code":"record_corrupt","data":{"bucket":"governance","family":"policies"},"command":"agent-bus example"}`
	if !strings.Contains(string(raw), want) {
		t.Fatalf("reply %s lacks %s", raw, want)
	}
	validatedApplyJournal(t, options["install-root"], contract.CodePostSwitchCheckFailed)
}

// Risk: a settings file the admin wrote before the cutover is moved aside by
// the migration inside an update, and nothing says where it went (AD-3).
func TestApplyReportsSupersededSettings(t *testing.T) {
	for _, live := range []bool{false, true} {
		t.Run(fmt.Sprintf("live=%v", live), func(t *testing.T) {
			var bus string
			var options map[string]string
			if live {
				_, f, opts, _ := newServiceApply(t, 1, service.Active, "systemd")
				bus, options = f.bus, opts
			} else {
				bus = applyStore(t, 1)
				options, _ = approvedApply(t, bus)
			}
			aside := filepath.Join(bus, "admin-settings.superseded-0123456789ab.json")
			useApplyChild(t, func(ctx context.Context, exe string, args ...string) ([]byte, error) {
				if args[2] == "--root" {
					maintenanceOK(t, os.WriteFile(aside, []byte("{}"), 0600))
				}
				return applyFixtureChild(ctx, exe, args...)
			})
			result, err := applyRelease(t.Context(), options, nil)
			raw := contract.Envelope(applyOperation, result)
			if !live {
				raw = contract.RefusalEnvelope(applyOperation, assertReleaseRefusal(t, err, contract.CodeRestartRequired))
			}
			validatedApplyResponse(t, raw)
			if want := fmt.Sprintf(`"superseded":[%q]`, platform.ToContractPath(aside)); !strings.Contains(string(raw), want) {
				t.Fatalf("reply %s lacks %s", raw, want)
			}
		})
	}
}

// Risk: an update stops a running controller that cannot start again, because
// its settings file is missing or broken, and so turns a file error into an
// outage. It must refuse with the repair before anything changes.
func TestApplyRefusesBrokenSettingsBeforeTheStop(t *testing.T) {
	refused := func(t *testing.T, m *updateManager, options map[string]string, bus string, code contract.Code, command string) {
		t.Helper()
		_, err := applyRelease(t.Context(), options, nil)
		refusal := assertReleaseRefusal(t, err, code)
		if refusal.Command != "agent-bus controller settings "+command+" --root "+bus {
			t.Errorf("command = %q", refusal.Command)
		}
		validatedApplyResponse(t, contract.RefusalEnvelope(applyOperation, refusal))
		if entry, err := findOpenJournal(options["install-root"]); err != nil || entry != nil || len(m.mutations) != 0 {
			t.Fatalf("the refused update began: %v, %v, %v", entry, err, m.mutations)
		}
	}
	t.Run("one bus", func(t *testing.T) {
		m, f, options, _ := newServiceApply(t, storage.CurrentFormat, service.Active, "systemd")
		refused(t, m, options, f.bus, contract.CodeAdminSettingsMissing, "init")
		maintenanceOK(t, adminsettings.Create(f.bus, []byte(`{"schema_version":1,"hat":"example","defaults":{"session_lease_seconds":0}}`)))
		refused(t, m, options, f.bus, contract.CodeAdminSettingsInvalid, "check")
	})
	// A store between the settings format and the target already runs on the
	// file, and no step of its migration writes one.
	t.Run("one bus below the target format", func(t *testing.T) {
		if migrate.SettingsFormat == storage.CurrentFormat {
			t.Skip("no format between the settings format and the current one")
		}
		m, f, _, _ := newServiceApply(t, migrate.SettingsFormat, service.Active, "systemd")
		// The fixture stamps a current store down with no identity epoch, which
		// this format requires: the real steps run on it.
		f.releaseStore()
		editApplyStoreMeta(t, f.bus, func(meta *storage.Meta) { meta.IdentityEpoch = 1 })
		f.holdStore(t)
		options, _ := rollbackApplyOptions(t, f.root, f.bus, "1.0.0", storage.CurrentFormat)
		refused(t, m, options, f.bus, contract.CodeAdminSettingsMissing, "init")
		maintenanceOK(t, adminsettings.Create(f.bus, []byte(`{"schema_version":1,"hat":"example","defaults":{"session_lease_seconds":0}}`)))
		refused(t, m, options, f.bus, contract.CodeAdminSettingsInvalid, "check")
		maintenanceOK(t, os.Remove(adminsettings.Path(f.bus)))
		settingstest.Write(t, f.bus, adminsettings.File{})
		applyFixture(t, options, contract.CodeOK)
		if !slices.Contains(m.mutations, "stop") || !slices.Contains(m.mutations, "start") {
			t.Fatalf("the update with a valid file did not restart the controller: %v", m.mutations)
		}
	})
	t.Run("every bus", func(t *testing.T) {
		root, m, fixtures := machineFixtures(t, "systemd")
		machineStatusFixture(t, fixtures[0], "test-suite-one-operator")
		machineStatusFixture(t, fixtures[1], "test-suite-two-operator")
		options, _ := rollbackApplyOptions(t, root, "", "1.0.0", storage.CurrentFormat)
		maintenanceOK(t, os.Remove(adminsettings.Path(fixtures[1].bus)))
		refused(t, m, options, fixtures[1].bus, contract.CodeAdminSettingsMissing, "init")
	})
}

// Risk: a resumed update stops a healthy controller that cannot start again,
// because its settings file broke while the update was interrupted.
func TestResumedApplyChecksSettingsBeforeAStop(t *testing.T) {
	pause := errors.New("installer stopped")
	pauseAt := func(at string) func(string) error {
		return func(point string) error {
			if point == at {
				return pause
			}
			return nil
		}
	}
	resume := func(t *testing.T, m *updateManager, options map[string]string, bus string, stops int, running ...string) {
		t.Helper()
		maintenanceOK(t, os.WriteFile(adminsettings.Path(bus), []byte("{}"), 0600))
		useApplyCheckpoint(t, func(string) error { return nil })
		_, err := applyRelease(t.Context(), options, nil)
		validatedApplyResponse(t, contract.RefusalEnvelope(applyOperation, assertReleaseRefusal(t, err, contract.CodeAdminSettingsInvalid)))
		for _, name := range running {
			if m.states[name] != service.Active || len(m.mutations) != stops {
				t.Fatalf("%s is %s after %v", name, m.states[name], m.mutations)
			}
		}
		maintenanceOK(t, os.Remove(adminsettings.Path(bus)))
		settingstest.Write(t, bus, adminsettings.File{})
		applyFixture(t, options, contract.CodeOK) // The repaired update completes.
	}
	t.Run("one bus", func(t *testing.T) {
		m, f, options, _ := newServiceApply(t, storage.CurrentFormat, service.Active, "systemd")
		settingstest.Write(t, f.bus, adminsettings.File{})
		useApplyCheckpoint(t, pauseAt("after staged"))
		if _, err := applyRelease(t.Context(), options, nil); !errors.Is(err, pause) {
			t.Fatalf("apply = %v, want the interruption", err)
		}
		resume(t, m, options, f.bus, 0, f.name)
	})
	// The second bus breaks, before any stop or after the first one's.
	for at, stops := range map[string]int{"after staged": 0, "after controller_stopped": 2} {
		t.Run("every bus "+at, func(t *testing.T) {
			root, m, fixtures := machineFixtures(t, "systemd")
			machineStatusFixture(t, fixtures[0], "test-suite-one-operator")
			machineStatusFixture(t, fixtures[1], "test-suite-two-operator")
			options, _ := rollbackApplyOptions(t, root, "", "1.0.0", storage.CurrentFormat)
			useApplyCheckpoint(t, pauseAt(at))
			if _, err := applyRelease(t.Context(), options, nil); !errors.Is(err, pause) {
				t.Fatalf("apply = %v, want the interruption", err)
			}
			running := []string{fixtures[1].name}
			if stops == 0 {
				running = append(running, fixtures[0].name)
			}
			resume(t, m, options, fixtures[1].bus, stops, running...)
		})
	}
}

// Risk: the migration commits a prefix and refuses, the installer dies before
// the rollback begins, and the resumed update no longer says why it went back.
func TestResumedApplyReportsThePartialMigrationRefusal(t *testing.T) {
	bus := applyStore(t, 1)
	options, _ := approvedApply(t, bus)
	refusal := contract.Refuse(contract.CodeRecordCorrupt).WithData(map[string]any{"bucket": "governance", "family": "policies"})
	useApplyChild(t, func(ctx context.Context, exe string, args ...string) ([]byte, error) {
		if args[2] == "--root" {
			if _, err := migrate.MigrateContext(ctx, bus, 2, filepath.Join(bus, "snapshots")); err != nil {
				return nil, err
			}
			return contract.RefusalEnvelope("controller.migrate", refusal), errors.New("exit status 2")
		}
		return applyFixtureChild(ctx, exe, args...)
	})
	stop := errors.New("installer stopped")
	useApplyCheckpoint(t, func(point string) error {
		if point == "after migrated" {
			return stop
		}
		return nil
	})
	if _, err := applyRelease(t.Context(), options, nil); !errors.Is(err, stop) {
		t.Fatalf("apply = %v, want the interruption", err)
	}
	useApplyCheckpoint(t, func(string) error { return nil })
	raw := contract.RefusalEnvelope(applyOperation, applyRollbackAttempt(t, options, contract.CodePostSwitchCheckFailed))
	validatedApplyResponse(t, raw)
	if want := `"migration":{"code":"record_corrupt","data":{"bucket":"governance","family":"policies"}`; !strings.Contains(string(raw), want) {
		t.Fatalf("reply %s lacks %s", raw, want)
	}
	validatedApplyJournal(t, options["install-root"], contract.CodePostSwitchCheckFailed)
}

// Risk: the settings file changed during the migration inside an update, and
// the update's report drops the file's path or the command that goes on. The
// child's reply is the one TestMigrationRefusesSettingsChangedBeforeTheCommit
// pins, and the published schema of controller migrate must accept it.
func TestApplyReportsSettingsChangedDuringTheMigration(t *testing.T) {
	for _, long := range []bool{false, true} {
		t.Run(fmt.Sprintf("long=%v", long), func(t *testing.T) {
			bus := applyStore(t, 1)
			options, _ := approvedApply(t, bus)
			data := map[string]any{"from_version": 6, "to_version": 7, "step": "format-7", "path": platform.ToContractPath(adminsettings.Path(bus))}
			child := contract.Refuse(contract.CodeStateConflict).WithData(data)
			var command any = "agent-bus controller migrate --root " + bus
			if long {
				data["command"], command = "agent-bus controller migrate --root /"+strings.Repeat("a", 300), nil
			} else {
				child = child.WithCommand(command.(string))
			}
			reply := contract.RefusalEnvelope("controller.migrate", child)
			validateDocument(t, "slice-5-contracts", "urn:agent-bus:contract:cli.controller.migrate.response:2", reply)
			useApplyChild(t, func(ctx context.Context, exe string, args ...string) ([]byte, error) {
				if args[2] == "--root" {
					return reply, errors.New("exit status 2")
				}
				return applyFixtureChild(ctx, exe, args...)
			})
			raw := contract.RefusalEnvelope(applyOperation, applyRollbackAttempt(t, options, contract.CodePostSwitchCheckFailed))
			validatedApplyResponse(t, raw)
			var got struct{ Data struct{ Migration any } }
			maintenanceOK(t, json.Unmarshal(raw, &got))
			want, err := json.Marshal(map[string]any{"code": "state_conflict", "data": data, "command": command})
			maintenanceOK(t, err)
			if report, err := json.Marshal(got.Data.Migration); err != nil || !bytes.Equal(report, want) {
				t.Fatalf("data.migration = %s, %v; want %s", report, err, want)
			}
		})
	}
}
