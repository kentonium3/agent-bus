package install

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/adminsettings"
	"github.com/kentonium3/agent-bus/internal/adminsettings/settingstest"
	"github.com/kentonium3/agent-bus/internal/api"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/contracttest/load"
	"github.com/kentonium3/agent-bus/internal/contracttest/match"
	"github.com/kentonium3/agent-bus/internal/platform"
	"github.com/kentonium3/agent-bus/internal/service"
	"github.com/kentonium3/agent-bus/internal/storage"
	"github.com/kentonium3/agent-bus/internal/storage/migrate"
	"github.com/kentonium3/agent-bus/internal/storage/stoppedstore"
)

const restoreRecordSchema = "urn:agent-bus:contract:local.restore-pending:1"

func sampleRestoreRecord() restoreRecord {
	digest := strings.Repeat("ab", 32)
	return restoreRecord{
		Snapshot: restoreSnapshot{Name: "store-f7-g12-0123456789ab.db", SHA256: digest, SettingsSHA256: &digest},
		Original: restoreOriginal{
			Store:    &restoreBackup{SHA256: digest, Backup: "store.db.replaced-12-2026-01-02T03-04-05.678Z"},
			Settings: &restoreBackup{SHA256: digest, Backup: "admin-settings.json.replaced-2026-01-02T03-04-05.678Z"},
		},
		Stage:  restoreStage{Directory: restoreStagePrefix + "ABCDEFGHIJKLMNOPQRSTUVWXYZ", Store: digest, Settings: digest, Bearer: digest},
		Result: restoreOutcome{Credentials: 3, RegistrationKeys: 1, Sessions: 2, StalledWork: 1, Alerts: 1},
	}
}

// Risk: the Go reader and the published schema drift apart, so that a record
// one of them accepts steers a restore the other would refuse (T054). Every
// record written validates against the schema, and each damaged record is
// refused by both, never read in part.
func TestRestoreRecordMatchesItsClosedSchema(t *testing.T) {
	pkg, findings := load.Load("../../docs/design/slice-1-contracts")
	if len(findings) != 0 {
		t.Fatal("could not load the slice-1 contracts")
	}
	schema, err := load.NewCompiler(pkg).Compile(restoreRecordSchema)
	maintenanceOK(t, err)
	valid := func(raw []byte) error {
		doc, err := match.Decode(raw)
		maintenanceOK(t, err)
		return schema.Validate(doc)
	}
	absent := sampleRestoreRecord()
	absent.Snapshot.SettingsSHA256, absent.Original = nil, restoreOriginal{}
	absent.Result.EpochFallback = true
	for _, record := range []restoreRecord{sampleRestoreRecord(), absent} {
		raw, err := encodeRestoreRecord(record)
		maintenanceOK(t, err)
		if err := valid(raw); err != nil {
			t.Fatalf("a written record does not match the schema: %v", err)
		}
		record.SchemaVersion = 1
		if read, err := decodeRestoreRecord(raw); err != nil || !reflect.DeepEqual(read, record) {
			t.Fatalf("a written record did not read back: %v", err)
		}
	}
	raw, err := encodeRestoreRecord(sampleRestoreRecord())
	maintenanceOK(t, err)
	text := string(raw)
	for name, damaged := range map[string]string{
		"unknown member":       strings.Replace(text, `"schema_version":1`, `"schema_version":1,"note":"x"`, 1),
		"unknown stage member": strings.Replace(text, `"directory":`, `"bearer":"x","directory":`, 1),
		"another version":      strings.Replace(text, `"schema_version":1`, `"schema_version":2`, 1),
		"no stage":             strings.Replace(text, `"stage":`, `"staged":`, 1),
		"stage outside root":   strings.Replace(text, restoreStagePrefix, "../"+restoreStagePrefix, 1),
		"backup outside root":  strings.Replace(text, `"backup":"store.db`, `"backup":"../store.db`, 1),
		"uppercase digest":     strings.Replace(text, `"bearer_sha256":"ab`, `"bearer_sha256":"AB`, 1),
		"negative count":       strings.Replace(text, `"sessions_retired":2`, `"sessions_retired":-2`, 1),
		"snapshot with a path": strings.Replace(text, `"name":"store-`, `"name":"snapshots/store-`, 1),
		"truncated":            text[:len(text)/2],
	} {
		if damaged == text {
			t.Fatalf("%s: the fixture did not change the record", name)
		}
		if _, err := decodeRestoreRecord([]byte(damaged)); err == nil {
			t.Errorf("%s: the reader accepted the record", name)
		}
		if doc, err := match.Decode([]byte(damaged)); err == nil && schema.Validate(doc) == nil {
			t.Errorf("%s: the schema accepted the record", name)
		}
	}
	// A record that does not match is not written either.
	root := t.TempDir()
	if err := publishRestoreRecord(root, restoreRecord{}); err == nil {
		t.Fatal("an empty record was published")
	}
	if _, err := os.Lstat(filepath.Join(root, restoreRecordFile)); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("a refused record left a file")
	}
}

// recoveryFixture is a root whose settings changed after the snapshot was
// taken, so a restore must replace all three files: store, settings, bearer.
func recoveryFixture(t *testing.T) restoreFixture {
	t.Helper()
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	f := newRestoreFixture(t)
	writeLiveSettings(t, f.root, 1200)
	return f
}

func writeLiveSettings(t *testing.T, root string, joinSeconds int) []byte {
	t.Helper()
	file := adminsettings.Default("example-hat")
	file.Defaults["join_intent_seconds"] = joinSeconds
	return settingstest.Write(t, root, file)
}

type liveFiles struct{ store, settings, bearer []byte }

func readLive(t *testing.T, root string) liveFiles {
	t.Helper()
	return liveFiles{snapshot(t, filepath.Join(root, maintenanceDB)).data, snapshot(t, adminsettings.Path(root)).data,
		snapshot(t, filepath.Join(root, operatorBearer)).data}
}

// crashRestore runs the restore in a child process that exits at step
// without running any cleanup, as a crash or a power cut would.
func crashRestore(t *testing.T, f restoreFixture, confirm string, step int) {
	t.Helper()
	binary, err := os.Executable()
	maintenanceOK(t, err)
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, binary, "-test.run=^TestRestoreInterruptedChild$", "--",
		f.root, f.name, confirm, strconv.Itoa(step))
	out, err := cmd.CombinedOutput()
	var interrupted *exec.ExitError
	if !errors.As(err, &interrupted) || interrupted.ExitCode() != 42 || len(out) != 0 {
		t.Fatalf("restore child did not stop silently at checkpoint %d: %v\n%s", step, err, out)
	}
}

func TestRestoreInterruptedChild(t *testing.T) {
	i := slices.Index(os.Args, "--")
	if i < 0 {
		t.Skip("restore subprocess only")
	}
	args := os.Args[i+1:]
	step, err := strconv.Atoi(args[3])
	maintenanceOK(t, err)
	restoreCheckpoint = func(current int) error {
		if current == step {
			os.Exit(42)
		}
		return nil
	}
	_, err = ControllerRestore(migrate.Families(), api.Reset)(t.Context(),
		map[string]string{"root": args[0], "snapshot": args[1], "confirm": args[2]}, nil)
	t.Fatalf("restore child missed checkpoint: %v", err)
}

// countedReset is the product's reset, counting its runs and keeping its input.
type countedReset struct {
	runs  int
	input ResetInput
	epoch uint64 // the epoch of input.Previous, read while it is open
}

func (c *countedReset) reset(st *storage.Store, input ResetInput) (ResetResult, error) {
	c.runs++
	c.input = input
	if input.Previous != nil {
		if err := input.Previous.View(func(tx *storage.Tx) (err error) {
			c.epoch, err = tx.IdentityEpoch()
			return err
		}); err != nil {
			return ResetResult{}, err
		}
	}
	return api.Reset(st, input)
}

func runRestore(t *testing.T, f restoreFixture, confirm string) (map[string]any, *countedReset, error) {
	t.Helper()
	counted := &countedReset{}
	result, err := ControllerRestore(migrate.Families(), counted.reset)(t.Context(), f.opts(confirm), nil)
	data, _ := result.Data.(map[string]any)
	return data, counted, err
}

// startsCleanly runs the controller's own start up to the point where it
// would serve: the store opens for writing at the current format, the
// settings file loads, and the rules that run at start are applied.
func startsCleanly(t *testing.T, root string) {
	t.Helper()
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if err := api.Run(ctx, api.Config{Root: root}); err != nil {
		t.Fatalf("the restored bus does not start: %v", err)
	}
}

// requireRestored checks the whole set: nothing of the restore is left in the
// root, the settings are the snapshot's bytes exactly, the published bearer
// is the operator of the live store at the wanted epoch, and the bus starts.
func requireRestored(t *testing.T, f restoreFixture, epoch uint64) {
	t.Helper()
	requireNoMaintenanceTemps(t, f.root)
	if member := migrate.SettingsFile(f.manifest); member != "" {
		if !bytes.Equal(snapshot(t, adminsettings.Path(f.root)).data, snapshot(t, filepath.Join(f.dir, member)).data) {
			t.Fatal("the live settings are not the snapshot's bytes")
		}
	}
	requireOwners(t, adminsettings.Path(f.root))
	requireOwners(t, filepath.Join(f.root, operatorBearer))
	assertOperatorEpoch(t, f.root, epoch)
	startsCleanly(t, f.root)
}

func pendingRestoreData() any { return map[string]any{"pending": "restore"} }

func restoreCommand(root, name string) string {
	return "agent-bus controller restore --root " + root + " --snapshot " + name
}

// requireBlocked checks that a command other than the pending restore is
// refused with the exact command that finishes it.
func requireBlocked(t *testing.T, root, name string, err error) {
	t.Helper()
	requireRefusal(t, err, contract.CodeStateConflict, pendingRestoreData())
	var refusal *contract.Refusal
	errors.As(err, &refusal)
	if want := restoreCommand(root, name); refusal.Command != want {
		t.Fatalf("command = %q, want %q", refusal.Command, want)
	}
}

// Risk (AD-7, SC-006): a restore that is interrupted leaves a store, settings
// and bearer that do not belong together, loses the settings or the bearer, or
// resets the store a second time when it is run again. Each row is one point
// of the recovery table. The child process dies there with no cleanup. Then:
// the live files are exactly what the row says, every other command is refused
// with the restore command once the record is durable, and the same command
// run again ends in a complete set and a bus that starts, with no manual edit.
// A resumed restore needs no confirmation and never resets or rotates again.
func TestRestoreRecoveryTable(t *testing.T) {
	for _, row := range []struct {
		name                              string
		step                              int
		recorded, store, settings, bearer bool
	}{
		{"staging, source copied", restoreSourceStaged, false, false, false, false},
		{"staging, backups made", restoreBackedUp, false, false, false, false},
		{"staging, bearer staged", restoreBearerStaged, false, false, false, false},
		{"writing the record", restoreStageDurable, false, false, false, false},
		{"record durable, store not replaced", restoreRecorded, true, false, false, false},
		{"store replaced", restoreDatabasePublished, true, true, false, false},
		{"store and settings replaced", restoreSettingsPublished, true, true, true, false},
		{"all replaced, record present", restoreBearerPublished, true, true, true, true},
	} {
		t.Run(row.name, func(t *testing.T) {
			f := recoveryFixture(t)
			before := readLive(t, f.root)
			confirm := expectedConfirmation(f, before.store)
			crashRestore(t, f, confirm, row.step)

			crashed := readLive(t, f.root)
			if bytes.Equal(crashed.store, before.store) == row.store || bytes.Equal(crashed.settings, before.settings) == row.settings ||
				bytes.Equal(crashed.bearer, before.bearer) == row.bearer {
				t.Fatal("the crash left other live files than the row states")
			}
			_, _, pending, err := readRestoreRecord(f.root)
			if err != nil || pending != row.recorded {
				t.Fatalf("record present = %v (%v), want %v", pending, err, row.recorded)
			}
			_, err = ControllerCompact(migrate.Families())(t.Context(), map[string]string{"root": f.root}, nil)
			if row.recorded {
				requireBlocked(t, f.root, f.name, err)
				if now := readLive(t, f.root); !reflect.DeepEqual(now, crashed) {
					t.Fatal("a blocked command changed a live file")
				}
			} else {
				// Nothing is in force: the restore starts again, with the
				// confirmation it had, and discards the abandoned stage.
				maintenanceOK(t, err)
				crashed = readLive(t, f.root)
				confirm = expectedConfirmation(f, crashed.store)
			}

			rerun := ""
			if !row.recorded {
				rerun = confirm
			}
			data, reset, err := runRestore(t, f, rerun)
			maintenanceOK(t, err)
			after := readLive(t, f.root)
			if row.recorded && reset.runs != 0 || !row.recorded && reset.runs != 1 {
				t.Fatalf("the rerun reset the store %d times", reset.runs)
			}
			if row.store && !bytes.Equal(after.store, crashed.store) || row.bearer && !bytes.Equal(after.bearer, crashed.bearer) {
				t.Fatal("the rerun replaced a file that was already in place")
			}
			backup, _ := data["backup"].(string)
			if backup == "" || !bytes.Equal(snapshot(t, filepath.Join(f.root, backup)).data, map[bool][]byte{true: before.store, false: crashed.store}[row.recorded]) {
				t.Fatal("the result does not name a backup of the store that was replaced")
			}
			if data["snapshot"] != f.name || data["sessions_retired"] == nil || len(data) != 9 {
				t.Fatalf("the resumed restore answered %v", data)
			}
			requireRestored(t, f, 2)
		})
	}
}

// Risk (AD-7, stage damaged): the staged store, settings or bearer is lost or
// changed after the record is durable. A rerun that went on would publish a
// store without its bearer, or bytes nobody verified. It must refuse and ask
// for a confirmation, leave the record in force, and with the confirmation
// rebuild a whole set from the snapshot and the original backup: the reset
// starts from the original store's epoch and join intents, not from the
// half-restored one, so the epoch moves once.
func TestRestoreDamagedStage(t *testing.T) {
	stagePath := func(t *testing.T, f restoreFixture, name string) string {
		record, _, _, err := readRestoreRecord(f.root)
		maintenanceOK(t, err)
		return filepath.Join(f.root, record.Stage.Directory, name)
	}
	for _, row := range []struct {
		name   string
		step   int
		damage func(*testing.T, restoreFixture)
	}{
		{"record durable, staged store changed", restoreRecorded, func(t *testing.T, f restoreFixture) {
			path := stagePath(t, f, stageStore)
			raw := snapshot(t, path).data
			raw[len(raw)-1] ^= 1
			maintenanceOK(t, platform.WriteAtomic(path, raw, 0600))
		}},
		{"store replaced, staged bearer gone", restoreDatabasePublished, func(t *testing.T, f restoreFixture) {
			maintenanceOK(t, os.Remove(stagePath(t, f, stageBearer)))
		}},
		{"settings replaced, stage gone", restoreSettingsPublished, func(t *testing.T, f restoreFixture) {
			maintenanceOK(t, os.RemoveAll(stagePath(t, f, "")))
		}},
	} {
		t.Run(row.name, func(t *testing.T) {
			f := recoveryFixture(t)
			original := readLive(t, f.root)
			first := expectedConfirmation(f, original.store)
			crashRestore(t, f, first, row.step)
			row.damage(t, f)
			crashed := readLive(t, f.root)
			record := snapshot(t, filepath.Join(f.root, restoreRecordFile))

			confirm := expectedConfirmation(f, crashed.store)
			for _, given := range []string{"", "incorrect"} {
				_, reset, err := runRestore(t, f, given)
				requireRefusal(t, err, contract.CodeConfirmationRequired, map[string]string{"expected_digest": confirm})
				if reset.runs != 0 {
					t.Fatal("a refused rebuild reset a store")
				}
			}
			// The old record stays in force until the new one replaces it.
			interruption := errors.New("interrupted before the new record")
			restoreCheckpoint = func(step int) error {
				if step == restoreStageDurable {
					return interruption
				}
				return nil
			}
			t.Cleanup(func() { restoreCheckpoint = func(int) error { return nil } })
			if _, _, err := runRestore(t, f, confirm); !errors.Is(err, interruption) {
				t.Fatalf("rebuild = %v, want the interruption", err)
			}
			restoreCheckpoint = func(int) error { return nil }
			requireUnchanged(t, filepath.Join(f.root, restoreRecordFile), record)
			if now := readLive(t, f.root); !reflect.DeepEqual(now, crashed) {
				t.Fatal("a refused or interrupted rebuild changed a live file")
			}
			_, err := ControllerCompact(migrate.Families())(t.Context(), map[string]string{"root": f.root}, nil)
			requireBlocked(t, f.root, f.name, err)

			data, reset, err := runRestore(t, f, confirm)
			maintenanceOK(t, err)
			if reset.runs != 1 || reset.input.LiveEpoch != 1 || reset.input.Previous == nil || reset.epoch != 1 {
				t.Fatalf("the rebuild reset %d times from epoch %d (previous store epoch %d)", reset.runs, reset.input.LiveEpoch, reset.epoch)
			}
			backup, _ := data["backup"].(string)
			if !bytes.Equal(snapshot(t, filepath.Join(f.root, backup)).data, original.store) {
				t.Fatal("the rebuilt restore does not name the backup of the original store")
			}
			requireRestored(t, f, 2)
		})
	}

	// The digests decide whether a staged file is still needed. The live
	// store already is the recorded one, so its staged copy is not needed: the
	// rerun finishes the set without asking and without a second reset. The
	// other side, a missing staged file whose live file does not match, is
	// the rows above.
	t.Run("store replaced, staged store gone", func(t *testing.T) {
		f := recoveryFixture(t)
		crashRestore(t, f, expectedConfirmation(f, readLive(t, f.root).store), restoreDatabasePublished)
		maintenanceOK(t, os.Remove(stagePath(t, f, stageStore)))
		crashed := readLive(t, f.root)
		_, reset, err := runRestore(t, f, "")
		maintenanceOK(t, err)
		if reset.runs != 0 || !bytes.Equal(readLive(t, f.root).store, crashed.store) {
			t.Fatal("finishing with the live store in place reset or replaced it")
		}
		requireRestored(t, f, 2)
	})

	// With all three live files in place the stage is no longer needed: a
	// rerun only verifies and clears, and asks for nothing.
	t.Run("all replaced, stage gone", func(t *testing.T) {
		f := recoveryFixture(t)
		crashRestore(t, f, expectedConfirmation(f, readLive(t, f.root).store), restoreBearerPublished)
		maintenanceOK(t, os.RemoveAll(stagePath(t, f, "")))
		crashed := readLive(t, f.root)
		_, reset, err := runRestore(t, f, "")
		maintenanceOK(t, err)
		if reset.runs != 0 || !reflect.DeepEqual(readLive(t, f.root), crashed) {
			t.Fatal("clearing a complete restore reset or replaced something")
		}
		requireRestored(t, f, 2)
	})
}

// Risk (AD-7): a rename can succeed before its directory sync reports an
// error, so a failure while writing or clearing the record says nothing about
// what was published. The next run reads the root: a record that is there is
// resumed, and one that is gone means the restore is complete.
func TestRestoreRecordWriteAndClearFailures(t *testing.T) {
	failure := errors.New("directory sync failed")
	publish, clearRecord := publishRestoreRecord, clearRestoreRecord
	t.Cleanup(func() { publishRestoreRecord, clearRestoreRecord = publish, clearRecord })

	t.Run("record published, failure reported", func(t *testing.T) {
		f := recoveryFixture(t)
		before := readLive(t, f.root)
		publishRestoreRecord = func(root string, record restoreRecord) error {
			return errors.Join(publish(root, record), failure)
		}
		_, _, err := runRestore(t, f, expectedConfirmation(f, before.store))
		publishRestoreRecord = publish
		if !errors.Is(err, failure) || !reflect.DeepEqual(readLive(t, f.root), before) {
			t.Fatalf("restore = %v, want the failure and untouched live files", err)
		}
		_, reset, err := runRestore(t, f, "")
		maintenanceOK(t, err)
		if reset.runs != 0 {
			t.Fatal("the published record was not resumed")
		}
		requireRestored(t, f, 2)
	})
	t.Run("record not written", func(t *testing.T) {
		f := recoveryFixture(t)
		before := readLive(t, f.root)
		confirm := expectedConfirmation(f, before.store)
		publishRestoreRecord = func(string, restoreRecord) error { return failure }
		_, _, err := runRestore(t, f, confirm)
		publishRestoreRecord = publish
		if !errors.Is(err, failure) || !reflect.DeepEqual(readLive(t, f.root), before) {
			t.Fatalf("restore = %v, want the failure and untouched live files", err)
		}
		requireNoMaintenanceTemps(t, f.root)
		_, reset, err := runRestore(t, f, confirm)
		maintenanceOK(t, err)
		if reset.runs != 1 {
			t.Fatal("the restore did not start again")
		}
		requireRestored(t, f, 2)
	})
	t.Run("record cleared, failure reported", func(t *testing.T) {
		f := recoveryFixture(t)
		clearRestoreRecord = func(root string) error { return errors.Join(clearRecord(root), failure) }
		_, _, err := runRestore(t, f, expectedConfirmation(f, readLive(t, f.root).store))
		clearRestoreRecord = clearRecord
		maintenanceOK(t, err)
		requireRestored(t, f, 2)
	})
	t.Run("record not cleared", func(t *testing.T) {
		f := recoveryFixture(t)
		clearRestoreRecord = func(string) error { return failure }
		_, _, err := runRestore(t, f, expectedConfirmation(f, readLive(t, f.root).store))
		clearRestoreRecord = clearRecord
		if !errors.Is(err, failure) {
			t.Fatalf("restore = %v, want the failure", err)
		}
		done := readLive(t, f.root)
		_, reset, err := runRestore(t, f, "")
		maintenanceOK(t, err)
		if reset.runs != 0 || !reflect.DeepEqual(readLive(t, f.root), done) {
			t.Fatal("clearing the record reset or replaced something")
		}
		requireRestored(t, f, 2)
	})
	// Risk: the record's name is gone from view but its removal is not
	// durable. After a power cut the record could come back beside a bus that
	// has taken new writes. The directory is synced again; if that fails too,
	// the restore reports the error and keeps the stage.
	t.Run("record cleared, removal not durable", func(t *testing.T) {
		f := recoveryFixture(t)
		sync := syncRestoreRoot
		t.Cleanup(func() { syncRestoreRoot = sync })
		clearRestoreRecord = func(root string) error { return errors.Join(clearRecord(root), failure) }
		syncRestoreRoot = func(string) error { return failure }
		_, _, err := runRestore(t, f, expectedConfirmation(f, readLive(t, f.root).store))
		clearRestoreRecord, syncRestoreRoot = clearRecord, sync
		if !errors.Is(err, failure) {
			t.Fatalf("restore = %v, want the failure of the directory sync", err)
		}
		if left := restoreLeftovers(t, f.root); len(left) != 1 || !strings.HasPrefix(left[0], restoreStagePrefix) {
			t.Fatalf("left in the root: %v, want only the stage", left)
		}
	})
	// A crash after the record is removed and before the stage is discarded:
	// nothing is pending, the bus starts, and the next restore removes the stage.
	t.Run("crash after the record is cleared", func(t *testing.T) {
		f := recoveryFixture(t)
		crashRestore(t, f, expectedConfirmation(f, readLive(t, f.root).store), restoreRecordCleared)
		if left := restoreLeftovers(t, f.root); len(left) != 1 || !strings.HasPrefix(left[0], restoreStagePrefix) {
			t.Fatalf("left in the root: %v, want only the stage", left)
		}
		assertOperatorEpoch(t, f.root, 2)
		startsCleanly(t, f.root)
		done := readLive(t, f.root)
		_, _, err := runRestore(t, f, "")
		requireRefusal(t, err, contract.CodeConfirmationRequired, map[string]string{"expected_digest": expectedConfirmation(f, done.store)})
		requireNoMaintenanceTemps(t, f.root)
	})
}

// Risk (T055): a rerun that names another snapshot mixes files of two
// restores, or throws the pending one away. It is refused with the command of
// the pending restore, which then still finishes.
func TestRestoreRefusesAnotherSnapshotWhileOneIsPending(t *testing.T) {
	f := recoveryFixture(t)
	other := takeRestoreFixture(t, f.root, f.root) // The live settings differ, so this is another snapshot.
	if other.name == f.name {
		t.Fatal("fixture: the second snapshot has the first one's name")
	}
	before := readLive(t, f.root)
	crashRestore(t, f, expectedConfirmation(f, before.store), restoreRecorded)
	record := snapshot(t, filepath.Join(f.root, restoreRecordFile))
	for _, name := range []string{other.name, "", "../" + f.name} {
		other.name = name
		_, reset, err := runRestore(t, other, expectedConfirmation(other, before.store))
		requireBlocked(t, f.root, f.name, err)
		var refusal *contract.Refusal
		errors.As(err, &refusal)
		validateDocument(t, "slice-5-contracts", "urn:agent-bus:contract:cli.controller.restore.response:1",
			contract.RefusalEnvelope("controller.restore", refusal))
		if reset.runs != 0 {
			t.Fatal("a refused restore reset a store")
		}
	}
	requireUnchanged(t, filepath.Join(f.root, restoreRecordFile), record)
	if !reflect.DeepEqual(readLive(t, f.root), before) {
		t.Fatal("the refused restore changed a live file")
	}
	_, reset, err := runRestore(t, f, "")
	maintenanceOK(t, err)
	if reset.runs != 0 {
		t.Fatal("the pending restore was rebuilt, not resumed")
	}
	requireRestored(t, f, 2)
}

// plantRestoreRecord puts a valid record into root and returns the snapshot it names.
func plantRestoreRecord(t *testing.T, root string) string {
	t.Helper()
	record := sampleRestoreRecord()
	maintenanceOK(t, publishRestoreRecord(root, record))
	return record.Snapshot.Name
}

// Risk (T058, AD-10): a command that runs between the replacements of an
// interrupted restore starts or rewrites a store that has the wrong settings
// or bearer, or answers with a refusal about the format or the settings file
// whose repair does not help. While the record exists each of them refuses
// with the exact restore command, whatever state the store and the settings
// are in, and changes nothing. A record that cannot be read blocks them too.
func TestPendingRestoreBlocksEveryCommandFirst(t *testing.T) {
	commands := map[string]struct {
		contracts, schema string
		run               func(*testing.T, string) error
	}{
		"controller.compact": {"slice-5-contracts", "cli.controller.compact.response", func(t *testing.T, root string) error {
			_, err := ControllerCompact(migrate.Families())(t.Context(), map[string]string{"root": root}, nil)
			return err
		}},
		"controller.migrate": {"slice-5-contracts", "cli.controller.migrate.response", func(t *testing.T, root string) error {
			_, err := ControllerMigrate(api.Migrate)(t.Context(), map[string]string{"root": root}, nil)
			return err
		}},
		"controller.settings.init": {"slice-5-contracts", "cli.controller.settings.init.response", func(t *testing.T, root string) error {
			_, err := settingsInit(t.Context(), map[string]string{"root": root}, nil)
			return err
		}},
		"controller.run": {"slice-1-contracts", "cli.controller.run.response", func(t *testing.T, root string) error {
			return api.Run(t.Context(), api.Config{Root: root})
		}},
	}
	states := map[string]func(*testing.T, string){
		"as it was": func(*testing.T, string) {},
		"store below the format": func(t *testing.T, root string) {
			editApplyStoreMeta(t, root, func(meta *storage.Meta) { meta.FormatVersion = 2 })
		},
		"no store":         func(t *testing.T, root string) { maintenanceOK(t, os.Remove(filepath.Join(root, maintenanceDB))) },
		"no settings file": func(t *testing.T, root string) { maintenanceOK(t, os.Remove(adminsettings.Path(root))) },
		"settings file not regular": func(t *testing.T, root string) {
			maintenanceOK(t, os.Remove(adminsettings.Path(root)))
			maintenanceOK(t, os.Mkdir(adminsettings.Path(root), 0700))
		},
	}
	for state, prepare := range states {
		for operation, command := range commands {
			t.Run(state+"/"+operation, func(t *testing.T) {
				root := maintenanceRoot(t, migrate.Families(), "example-hat", testOrigin)
				prepare(t, root)
				name := plantRestoreRecord(t, root)
				before, err := os.ReadDir(root)
				maintenanceOK(t, err)
				err = command.run(t, root)
				requireBlocked(t, root, name, err)
				var refusal *contract.Refusal
				errors.As(err, &refusal)
				validateDocument(t, command.contracts, "urn:agent-bus:contract:"+command.schema+":1", contract.RefusalEnvelope(operation, refusal))
				after, err := os.ReadDir(root)
				maintenanceOK(t, err)
				if !slices.EqualFunc(before, after, func(a, b os.DirEntry) bool { return a.Name() == b.Name() }) {
					t.Fatal("a blocked command added or removed a file")
				}
			})
		}
	}
	// A record nobody can read names no snapshot, so no command is offered.
	// The commands stay blocked: the root is not known to be a whole set.
	t.Run("unreadable record", func(t *testing.T) {
		root := maintenanceRoot(t, migrate.Families(), "example-hat", testOrigin)
		maintenanceOK(t, platform.WriteAtomic(filepath.Join(root, restoreRecordFile), []byte(`{"schema_version":1}`), 0600))
		for operation, command := range commands {
			requireRefusal(t, command.run(t, root), contract.CodeInternalError, nil)
			_ = operation
		}
		f := takeRestoreFixtureOffline(t, root)
		_, reset, err := runRestore(t, f, "")
		requireRefusal(t, err, contract.CodeInternalError, nil)
		if reset.runs != 0 {
			t.Fatal("a restore went on from a record it could not read")
		}
	})
	// The long form: a root whose command does not fit the next step.
	t.Run("long root", func(t *testing.T) {
		raw, err := encodeRestoreRecord(sampleRestoreRecord())
		maintenanceOK(t, err)
		var refusal *contract.Refusal
		if !errors.As(adminsettings.RestorePending(raw, "/srv/"+strings.Repeat("r", 300)), &refusal) || refusal.Command != "" {
			t.Fatal("a long command was put in the next step")
		}
		for operation, command := range commands {
			validateDocument(t, command.contracts, "urn:agent-bus:contract:"+command.schema+":1", contract.RefusalEnvelope(operation, refusal))
		}
		validateDocument(t, "slice-5-contracts", "urn:agent-bus:contract:cli.controller.restore.response:1", contract.RefusalEnvelope("controller.restore", refusal))
	})
}

// takeRestoreFixtureOffline describes a snapshot name for a root whose store
// cannot be opened for a snapshot: the restore is refused before it reads one.
func takeRestoreFixtureOffline(t *testing.T, root string) restoreFixture {
	t.Helper()
	return restoreFixture{root: root, dir: filepath.Join(root, "snapshots"), name: sampleRestoreRecord().Snapshot.Name}
}

// Risk (T058): controller start reaches a format or settings check, or
// touches the service, while a restore is unfinished. It refuses first and
// leaves the service as it was. Its refusal fits the start's response schema.
func TestControllerStartRefusesAnUnfinishedRestoreFirst(t *testing.T) {
	f := newControllerFixture(t, true)
	maintenanceOK(t, os.Remove(adminsettings.Path(f.bus)))
	editApplyStoreMeta(t, f.bus, func(meta *storage.Meta) { meta.FormatVersion = 2 })
	name := plantRestoreRecord(t, f.bus)
	_, err := controllerStart(t.Context(), f.opts, nil)
	requireBlocked(t, f.bus, name, err)
	var refusal *contract.Refusal
	errors.As(err, &refusal)
	if len(f.mutations) != 0 {
		t.Fatalf("a refused start changed the service: %v", f.mutations)
	}
	validateControllerServiceResponse(t, "start", contract.RefusalEnvelope("controller.start", refusal))
}

// Risk (T055): an admin edits the settings file between the confirmation and
// the replacement, which after an interruption can be days, and the restore
// overwrites the edit with no copy left. The edited file is moved to a new
// name, the confirmed original keeps its backup, and neither is deleted.
func TestRestoreKeepsASettingsFileEditedAfterTheConfirmation(t *testing.T) {
	backups := func(t *testing.T, root string) [][]byte {
		names, err := filepath.Glob(filepath.Join(root, settingsBackupPrefix+"*"))
		maintenanceOK(t, err)
		var found [][]byte
		for _, name := range names {
			raw, err := os.ReadFile(name) // A file that was moved aside keeps its mode.
			maintenanceOK(t, err)
			found = append(found, raw)
		}
		return found
	}
	holds := func(found [][]byte, want []byte) bool {
		return slices.ContainsFunc(found, func(data []byte) bool { return bytes.Equal(data, want) })
	}
	t.Run("edited", func(t *testing.T) {
		f := recoveryFixture(t)
		before := readLive(t, f.root)
		crashRestore(t, f, expectedConfirmation(f, before.store), restoreRecorded)
		edited := writeLiveSettings(t, f.root, 900)
		_, _, err := runRestore(t, f, "")
		maintenanceOK(t, err)
		if found := backups(t, f.root); len(found) != 2 || !holds(found, before.settings) || !holds(found, edited) {
			t.Fatalf("%d settings backups, want the confirmed file and the edited one", len(found))
		}
		requireRestored(t, f, 2)
	})
	// An editor that saves by replacing the file can leave a wider mode. The
	// file is read for the confirmation all the same, and moved aside as it is.
	t.Run("wider mode", func(t *testing.T) {
		if runtime.GOOS == "windows" {
			t.Skip("POSIX mode")
		}
		f := recoveryFixture(t)
		before := readLive(t, f.root)
		maintenanceOK(t, os.Chmod(adminsettings.Path(f.root), 0644))
		_, _, err := runRestore(t, f, expectedConfirmation(f, before.store))
		maintenanceOK(t, err)
		if found := backups(t, f.root); len(found) != 2 || !bytes.Equal(found[0], before.settings) || !bytes.Equal(found[1], before.settings) {
			t.Fatalf("%d settings backups, want the backup and the file that was moved aside", len(found))
		}
		requireRestored(t, f, 2)
	})
}

// Risk (AD-7): absent and unreadable are told apart. With no live store there
// is nothing to back up and nothing to confirm against: the confirmation
// states the absence, the result names no backup, and the reset says that it
// had no live epoch to start from.
func TestRestoreWithNoLiveStore(t *testing.T) {
	f := recoveryFixture(t)
	maintenanceOK(t, os.Remove(f.live()))
	confirm := expectedConfirmation(f, nil)
	_, _, err := runRestore(t, f, "")
	requireRefusal(t, err, contract.CodeConfirmationRequired, map[string]string{"expected_digest": confirm})
	data, reset, err := runRestore(t, f, confirm)
	maintenanceOK(t, err)
	if _, named := data["backup"]; named || data["identity_epoch_fallback"] != true || len(data) != 9 ||
		reset.input.Previous != nil || reset.input.LiveEpoch != 0 {
		t.Fatalf("restore over no store answered %v", data)
	}
	if found, err := filepath.Glob(filepath.Join(f.root, maintenanceDB+".replaced-*")); err != nil || len(found) != 0 {
		t.Fatalf("a store backup appeared without a store: %v", found)
	}
	validateDocument(t, "slice-5-contracts", "urn:agent-bus:contract:cli.controller.restore.response:1",
		contract.Envelope("controller.restore", contract.Result{Code: contract.CodeOK, Data: data}))
	requireRestored(t, f, 2)
}

// format6Root returns a root that holds the last format-6 store, written by
// the product before the settings left the store, and its identity.
func format6Root(t *testing.T) (string, migrate.Stamp) {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("..", "storage", "migrate", "testdata", "format6", "store.db"))
	maintenanceOK(t, err)
	parent, err := filepath.EvalSymlinks(t.TempDir())
	maintenanceOK(t, err)
	root := filepath.Join(parent, "format6")
	maintenanceOK(t, platform.CreateOwnerOnlyDir(root))
	maintenanceOK(t, platform.WriteAtomic(filepath.Join(root, maintenanceDB), raw, 0600))
	stamp, err := migrate.ReadStamp(root)
	maintenanceOK(t, err)
	if stamp.Format != migrate.SettingsFormat-1 {
		t.Fatalf("fixture format = %d", stamp.Format)
	}
	return root, stamp
}

// migratedCopy is what controller migrate makes of the format-6 store: its
// derived settings file and its identity epoch.
func migratedCopy(t *testing.T) ([]byte, uint64) {
	t.Helper()
	root, _ := format6Root(t)
	_, err := migrate.Migrate(root, storage.CurrentFormat, filepath.Join(root, "snapshots"))
	maintenanceOK(t, err)
	state, err := inspectMaintenanceDB(filepath.Join(root, maintenanceDB), migrate.Families(), false)
	maintenanceOK(t, err)
	return snapshot(t, adminsettings.Path(root)).data, state.identityEpoch
}

// Risk (FR-022, SC-006): a snapshot from before the cutover cannot be
// restored, or is restored with settings nobody derived from it, so the bus
// does not start or runs on other values. Its bytes are verified in its own
// format, a staged copy is migrated by the steps of controller migrate, the
// settings are the ones that migration derives, and each journal row names the
// snapshot. The live settings file is never the migration's target.
func TestRestorePreCutoverSnapshot(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	source, stamp := format6Root(t)
	root := maintenanceRoot(t, migrate.Families(), stamp.Hat, stamp.BusOrigin)
	f := takeRestoreFixture(t, root, source)
	if f.manifest.FormatVersion != stamp.Format || f.manifest.AdminSettings.SHA256 != "" {
		t.Fatalf("fixture manifest = %+v", f.manifest)
	}
	wantSettings, snapshotEpoch := migratedCopy(t)
	before := readLive(t, root)
	snapshots := directoryBytes(t, f.dir)
	confirm := expectedConfirmation(f, before.store)
	_, _, err := runRestore(t, f, "")
	requireRefusal(t, err, contract.CodeConfirmationRequired, map[string]string{"expected_digest": confirm})
	if !reflect.DeepEqual(readLive(t, root), before) {
		t.Fatal("the unconfirmed restore changed a live file")
	}
	requireNoMaintenanceTemps(t, root)

	_, _, err = runRestore(t, f, confirm)
	maintenanceOK(t, err)
	if !bytes.Equal(snapshot(t, adminsettings.Path(root)).data, wantSettings) {
		t.Fatal("the restored settings are not the ones the migration derives from the snapshot")
	}
	if !reflect.DeepEqual(snapshots, directoryBytes(t, f.dir)) {
		t.Fatal("the restore changed the snapshot")
	}
	store, err := stoppedstore.Open(root, stoppedstore.ReadOnly)
	maintenanceOK(t, err)
	rows, err := store.Scan("storage", "migrations")
	maintenanceOK(t, errors.Join(err, store.Close()))
	migrated := 0
	for _, row := range rows {
		var journal struct {
			Snapshot  string `json:"snapshot"`
			ToVersion int    `json:"to_version"`
		}
		maintenanceOK(t, json.Unmarshal(row.Raw, &journal))
		if journal.ToVersion <= stamp.Format {
			continue
		}
		migrated++
		if journal.Snapshot != f.db() {
			t.Fatalf("journal row names %q, want the source snapshot %q", journal.Snapshot, f.db())
		}
	}
	if migrated != storage.CurrentFormat-stamp.Format {
		t.Fatalf("%d journal rows for the restore's migration", migrated)
	}
	requireRestored(t, f, max(snapshotEpoch, 1)+1)
}

// Risk: a snapshot taken after the cutover but before this binary's format
// cannot be restored, or is restored with settings other than the ones it
// carries. No step of its migration makes a settings file, so the staged copy
// gets the snapshot's own, byte for byte, and they are the ones in force.
func TestRestoreASnapshotBetweenTheCutoverAndTheCurrentFormat(t *testing.T) {
	if migrate.SettingsFormat == storage.CurrentFormat {
		t.Skip("no format between the settings format and the current one")
	}
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	source, stamp := format6Root(t)
	_, err := migrate.Migrate(source, migrate.SettingsFormat, filepath.Join(source, "snapshots"))
	maintenanceOK(t, err)
	wantSettings := snapshot(t, adminsettings.Path(source)).data
	root := maintenanceRoot(t, migrate.Families(), stamp.Hat, stamp.BusOrigin)
	f := takeRestoreFixture(t, root, source)
	if f.manifest.FormatVersion != migrate.SettingsFormat || f.manifest.AdminSettings.SHA256 != fileSHA(wantSettings) {
		t.Fatalf("fixture manifest = %+v", f.manifest)
	}
	before := readLive(t, root)
	if bytes.Equal(before.settings, wantSettings) {
		t.Fatal("the live settings already are the snapshot's: the test premise is gone")
	}
	snapshots := directoryBytes(t, f.dir)
	_, _, err = runRestore(t, f, expectedConfirmation(f, before.store))
	maintenanceOK(t, err)
	if !bytes.Equal(snapshot(t, adminsettings.Path(root)).data, wantSettings) {
		t.Fatal("the restored settings are not the snapshot's own")
	}
	if !reflect.DeepEqual(snapshots, directoryBytes(t, f.dir)) {
		t.Fatal("the restore changed the snapshot")
	}
	if format, err := migrate.ReadFormat(root); err != nil || format != storage.CurrentFormat {
		t.Fatalf("the restored store is at format %d, %v", format, err)
	}
	_, snapshotEpoch := migratedCopy(t)
	requireRestored(t, f, max(snapshotEpoch, 1)+1)
}

// Risk (AD-7, epoch and join intents): the store being replaced is from
// before the cutover, the reset cannot read it with the current format, and
// so it starts from the snapshot's epoch and carries no join intent over. A
// credential or a join from the lost store could then be valid again. The live
// store is read with its own format: its epoch and its records reach the reset.
func TestRestoreReadsAPreCutoverLiveStoreWithItsOwnFormat(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	old, stamp := format6Root(t)
	root := maintenanceRoot(t, migrate.Families(), stamp.Hat, stamp.BusOrigin)
	f := takeRestoreFixture(t, root, root)
	// The root goes back to what it was before the cutover: an old store, no
	// file. Its epoch is ahead of the snapshot's, as after earlier restores.
	const liveEpoch = 5
	editApplyStoreMeta(t, old, func(meta *storage.Meta) { meta.IdentityEpoch = liveEpoch })
	raw := snapshot(t, filepath.Join(old, maintenanceDB)).data
	maintenanceOK(t, platform.WriteAtomic(f.live(), raw, 0600))
	maintenanceOK(t, os.Remove(adminsettings.Path(root)))
	data, reset, err := runRestore(t, f, expectedConfirmation(f, raw))
	maintenanceOK(t, err)
	if reset.runs != 1 || reset.input.LiveEpoch != liveEpoch || reset.input.Previous == nil || reset.epoch != liveEpoch {
		t.Fatalf("reset started from epoch %d with previous store epoch %d, want %d", reset.input.LiveEpoch, reset.epoch, liveEpoch)
	}
	backup, _ := data["backup"].(string)
	if _, fallback := data["identity_epoch_fallback"]; fallback || !bytes.Equal(snapshot(t, filepath.Join(root, backup)).data, raw) {
		t.Fatalf("restore over a pre-cutover store answered %v", data)
	}
	requireRestored(t, f, liveEpoch+1)
}

// Risk (review round 1, item 1): an admin saves the settings file between the
// restore's look at it and its replacement, and the save is overwritten with
// no copy left. The live file is never replaced in place: it is moved to a new
// name, whatever it holds at that moment, and the staged file is created. A
// save that lands between the two is moved aside in turn.
func TestRestoreNeverReplacesSettingsInPlace(t *testing.T) {
	f := recoveryFixture(t)
	before := readLive(t, f.root)
	var edited []byte
	restoreCheckpoint = func(step int) error {
		if step == restoreSettingsAside && edited == nil {
			edited = writeLiveSettings(t, f.root, 900)
		}
		return nil
	}
	t.Cleanup(func() { restoreCheckpoint = func(int) error { return nil } })
	_, _, err := runRestore(t, f, expectedConfirmation(f, before.store))
	maintenanceOK(t, err)
	names, err := filepath.Glob(filepath.Join(f.root, settingsBackupPrefix+"*"))
	maintenanceOK(t, err)
	kept := func(want []byte) bool {
		return slices.ContainsFunc(names, func(name string) bool { return bytes.Equal(snapshot(t, name).data, want) })
	}
	if edited == nil || !kept(edited) || !kept(before.settings) {
		t.Fatalf("%d settings backups: the confirmed file or the save made during the replacement is lost", len(names))
	}
	requireRestored(t, f, 2)
}

// Risk (item 2): a rebuild stages settings other than the ones the record
// was confirmed with. The snapshot's settings digest must equal the record's.
func TestRestoreRebuildKeepsTheRecordedSettingsDigest(t *testing.T) {
	f := recoveryFixture(t)
	crashRestore(t, f, expectedConfirmation(f, readLive(t, f.root).store), restoreRecorded)
	record, _, _, err := readRestoreRecord(f.root)
	maintenanceOK(t, err)
	maintenanceOK(t, os.RemoveAll(filepath.Join(f.root, record.Stage.Directory)))
	// The manifest reader refuses a manifest whose settings do not fit the
	// snapshot's name, so the two can only differ through the record.
	other := strings.Repeat("cd", 32)
	record.Snapshot.SettingsSHA256 = &other
	maintenanceOK(t, publishRestoreRecord(f.root, record))
	crashed := readLive(t, f.root)
	_, reset, err := runRestore(t, f, expectedConfirmation(f, crashed.store))
	requireRefusal(t, err, contract.CodeRecordCorrupt, map[string]string{"role": "snapshot", "member": "sha256"})
	if reset.runs != 0 || !reflect.DeepEqual(readLive(t, f.root), crashed) {
		t.Fatal("a refused rebuild reset a store or changed a live file")
	}
}

// Risk (item 4): the original store cannot be prepared for reading, for
// example on a full disk, and the restore treats it as unreadable. The reset
// would then start from the snapshot's epoch and cancel no join intent, so an
// old credential or join could be valid again. Only bytes that are not a store
// count as unreadable. Anything else aborts and changes nothing.
func TestRestoreAbortsWhenTheOriginalCannotBePrepared(t *testing.T) {
	if runtime.GOOS == "windows" || os.Geteuid() == 0 {
		t.Skip("fixture requires POSIX permission bits that bind the user")
	}
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	old, stamp := format6Root(t)
	root := maintenanceRoot(t, migrate.Families(), stamp.Hat, stamp.BusOrigin)
	f := takeRestoreFixture(t, root, root)
	raw := snapshot(t, filepath.Join(old, maintenanceDB)).data
	maintenanceOK(t, platform.WriteAtomic(f.live(), raw, 0600))
	maintenanceOK(t, os.Remove(adminsettings.Path(root)))
	restoreCheckpoint = func(step int) error {
		if step != restoreBackedUp {
			return nil
		}
		// No directory for the private copy of the original can be created.
		stages, err := filepath.Glob(filepath.Join(root, restoreStagePrefix+"*"))
		if err != nil || len(stages) != 1 {
			t.Fatalf("stages = %v", stages)
		}
		t.Cleanup(func() { _ = os.Chmod(stages[0], 0700) })
		return os.Chmod(stages[0], 0500)
	}
	t.Cleanup(func() { restoreCheckpoint = func(int) error { return nil } })
	bearer := snapshot(t, filepath.Join(root, operatorBearer))
	_, reset, err := runRestore(t, f, expectedConfirmation(f, raw))
	if err == nil || reset.runs != 0 {
		t.Fatalf("restore = %v after %d resets, want an error before any reset", err, reset.runs)
	}
	if _, _, pending, _ := readRestoreRecord(root); pending || !bytes.Equal(snapshot(t, f.live()).data, raw) {
		t.Fatal("an aborted restore published a record or changed the live store")
	}
	requireUnchanged(t, filepath.Join(root, operatorBearer), bearer)
}

// Risk (item 5): a command runs beside an unfinished restore because the root
// lock is taken, by a controller that is starting and will refuse, or by a
// service that keeps restarting. A held lock is not proof that no restore is
// pending: the record is read without the lock, and the lock is not taken from
// a starting controller.
func TestPendingRestoreIsSeenWhenTheLockIsHeld(t *testing.T) {
	t.Run("settings init", func(t *testing.T) {
		root := maintenanceRoot(t, migrate.Families(), "example-hat", testOrigin)
		name := plantRestoreRecord(t, root)
		unlock, err := storage.LockRoot(root)
		maintenanceOK(t, err)
		defer func() { maintenanceOK(t, unlock()) }()
		_, err = settingsInit(t.Context(), map[string]string{"root": root}, nil)
		requireBlocked(t, root, name, err)
	})
	t.Run("start of a service that is activating", func(t *testing.T) {
		f := newControllerFixture(t, true)
		maintenanceOK(t, writeServiceRun(f.bus, servicePriorRun))
		f.start = f.startRun(t, serviceNextRun)
		_, err := controllerStart(t.Context(), f.opts, nil) // The service is registered and has run.
		maintenanceOK(t, err)
		name := plantRestoreRecord(t, f.bus)
		f.state, f.enabled = service.Activating, true // The fixture's controller holds the root lock.
		f.mutations = nil
		_, err = controllerStart(t.Context(), f.opts, nil)
		requireBlocked(t, f.bus, name, err)
		if len(f.mutations) != 0 {
			t.Fatalf("a refused start changed the service: %v", f.mutations)
		}
		// The lock still belongs to its holder: the check did not wait for it or take it.
		if _, err := storage.LockRoot(f.bus); !errors.Is(err, storage.ErrServerRunning) {
			t.Fatalf("lock = %v, want it still held", err)
		}
	})
}

// Risk (item 6): the cleanup of abandoned stages deletes a folder an admin
// made, because its name starts like a stage. Only a real directory whose
// name has the generated form is a stage.
func TestRestoreLeavesFoldersThatAreNotItsStages(t *testing.T) {
	f := recoveryFixture(t)
	folder := filepath.Join(f.root, restoreStagePrefix+"backup")
	maintenanceOK(t, platform.CreateOwnerOnlyDir(folder))
	maintenanceOK(t, platform.WriteAtomic(filepath.Join(folder, "kept"), []byte("kept"), 0600))
	file := filepath.Join(f.root, restoreStagePrefix+strings.Repeat("A", 26))
	maintenanceOK(t, platform.WriteAtomic(file, []byte("kept"), 0600))
	abandoned := filepath.Join(f.root, restoreStagePrefix+strings.Repeat("B", 26))
	maintenanceOK(t, platform.CreateOwnerOnlyDir(abandoned))
	_, _, err := runRestore(t, f, expectedConfirmation(f, readLive(t, f.root).store))
	maintenanceOK(t, err)
	if _, err := os.Lstat(filepath.Join(folder, "kept")); err != nil {
		t.Fatalf("the restore removed a folder that is not a stage: %v", err)
	}
	if _, err := os.Lstat(file); err != nil {
		t.Fatalf("the restore removed a file with a stage's name: %v", err)
	}
	if _, err := os.Lstat(abandoned); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("an abandoned stage was kept")
	}
}

// Risk (item 9): a store the restore did not confirm, such as one that
// install rollback put in place while the restore was unfinished, is backed
// up under generation 0 and cannot be told from other backups. The backup
// states the generation of the store it holds.
func TestRestoreBacksUpAnUnconfirmedStoreUnderItsGeneration(t *testing.T) {
	f := recoveryFixture(t)
	crashRestore(t, f, expectedConfirmation(f, readLive(t, f.root).store), restoreRecorded)
	// Another valid store, at a generation of its own.
	const generation = 41
	parent, err := filepath.EvalSymlinks(t.TempDir())
	maintenanceOK(t, err)
	scratch := filepath.Join(parent, "other")
	maintenanceOK(t, platform.CreateOwnerOnlyDir(scratch))
	maintenanceOK(t, platform.WriteAtomic(filepath.Join(scratch, maintenanceDB), snapshot(t, f.db()).data, 0600))
	editApplyStoreMeta(t, scratch, func(meta *storage.Meta) { meta.Generation = generation })
	other := snapshot(t, filepath.Join(scratch, maintenanceDB)).data
	maintenanceOK(t, platform.WriteAtomic(f.live(), other, 0600))
	_, _, err = runRestore(t, f, "")
	maintenanceOK(t, err)
	names, err := filepath.Glob(filepath.Join(f.root, fmt.Sprintf("%s.replaced-%d-*", maintenanceDB, generation)))
	maintenanceOK(t, err)
	if !slices.ContainsFunc(names, func(name string) bool { return bytes.Equal(snapshot(t, name).data, other) }) {
		t.Fatalf("no backup of the unconfirmed store under generation %d", generation)
	}
	requireRestored(t, f, 2)
}

// Risk (review round 2): a live store that was cut short cannot be replaced.
// The engine's complaint about its size is not taken as damage, so every
// confirmed restore ends in internal_error; or the engine reads a mapped page
// past the end of the file and the process dies, which no recover catches. A
// restore replaces any damaged store: its bytes are backed up as they are. The
// store is cut at one byte, at every page boundary and 100 bytes past each. A
// cut above the store's own high-water mark leaves a whole store.
func TestRestoreReplacesATruncatedStore(t *testing.T) {
	const page = 4096
	whole := snapshot(t, recoveryFixture(t).live()).data
	if len(whole) < 8*page || len(whole)%page != 0 {
		t.Fatalf("fixture: the store has %d bytes", len(whole))
	}
	cuts := []int{1}
	for boundary := page; boundary < len(whole); boundary += page {
		cuts = append(cuts, boundary, boundary+100)
	}
	for _, length := range cuts {
		t.Run(strconv.Itoa(length), func(t *testing.T) {
			f := recoveryFixture(t)
			cut := snapshot(t, f.live()).data[:length]
			maintenanceOK(t, platform.WriteAtomic(f.live(), cut, 0600))
			data, reset, err := runRestore(t, f, expectedConfirmation(f, cut))
			maintenanceOK(t, err)
			backup, _ := data["backup"].(string)
			if reset.runs != 1 || !bytes.Equal(snapshot(t, filepath.Join(f.root, backup)).data, cut) {
				t.Fatalf("restore over a truncated store answered %v after %d resets", data, reset.runs)
			}
			requireRestored(t, f, 2)
		})
	}
}
