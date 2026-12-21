package e2e

import (
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
	"github.com/kentonium3/agent-bus/internal/storage"
	"github.com/kentonium3/agent-bus/internal/storage/migrate"
)

type installRehearsalWork struct {
	assignment rehearsalAssignment
	delivery   rehearsalDelivery
	key, body  string
	result     map[string]any
}

func (r *installRehearsal) seedWork(t *testing.T) installRehearsalWork {
	t.Helper()
	work := installRehearsalWork{assignment: r.assign(t)}
	work.delivery = r.delivery(t, work.assignment)
	if work.delivery.Consumption != "pending" {
		t.Fatal("expected a pending delivery before the update")
	}
	assertRollbackObligation(t, r.rehearsal, work.assignment, r.lead.id, r.worker.id, "pending")
	work.key = ownerRehearsalFile(t, "retry-key", []byte("example-pre-update-retry-key"))
	work.body = writeFile(t, "message.txt", []byte(noteBody))
	work.result = sendInstallRehearsalMessage(t, r.lead, work.key, work.body, false)
	return work
}

func (r *installRehearsal) assertWorkPreserved(t *testing.T, work installRehearsalWork) {
	t.Helper()
	// The original operator, lead and worker use their existing client homes.
	if r.delivery(t, work.assignment) != work.delivery {
		t.Fatal("the original pending delivery or its effect key changed")
	}
	assertRollbackObligation(t, r.rehearsal, work.assignment, r.lead.id, r.worker.id, "pending")
	assigned := r.readWork(t, r.worker, "assigned")
	if len(assigned) != 1 || assigned[0].Request != work.assignment.Message.ID ||
		assigned[0].State != "open" || assigned[0].Delivery.ID != work.delivery.ID ||
		assigned[0].Delivery.Consumption != "pending" {
		t.Fatal("the original worker could not read its pending assignment")
	}
	before := r.status(t).counts()["messaging/messages"]
	result := sendInstallRehearsalMessage(t, r.lead, work.key, work.body, true)
	if !reflect.DeepEqual(result, work.result) || r.status(t).counts()["messaging/messages"] != before {
		t.Fatal("the pre-update retry key did not replay the original result without a new message")
	}
}

func TestInstallRollbackRehearsal(t *testing.T) {
	format2, format3, moduleRoot := installRehearsalBinaries(t)
	t.Run("a", func(t *testing.T) {
		r := newInstallRehearsal(t, format2, format3, moduleRoot, 1, 2)
		work := r.seedWork(t)
		previous := r.installPrevious(t)
		before := r.storeHash(t)

		update := r.release(t, "0.5.0", 2, format3)
		args, digest := r.applyArgs(t, update)
		r.installer.run(t, "apply mispackaged release", contract.ExitCode(contract.CodePostSwitchCheckFailed), contract.CodePostSwitchCheckFailed, args...)
		journal := r.journal(t, digest, "install.apply", contract.CodePostSwitchCheckFailed)
		journal.requireSteps(t, "switched", "rolling_back", "rollback_switched", "rollback_verified")
		journal.requireAutomaticRollback(t, "a")
		if journal.Migration != nil || r.storeHash(t) != before {
			t.Fatal("the pointer-only rollback changed the store")
		}
		r.assertPointer(t, previous, format2)
		r.restartInstalled(t, format2)
		r.assertWorkPreserved(t, work)
		stopRehearsal(t, r.server)
	})

	t.Run("b", func(t *testing.T) {
		r := newInstallRehearsal(t, format2, format3, moduleRoot, 1, 2)
		work := r.seedWork(t)
		previous := r.installPrevious(t)

		args, digest := r.applyArgs(t, r.wrappedRelease(t))
		r.installer.run(t, "apply release with failing strict-open probe", contract.ExitCode(contract.CodePostSwitchCheckFailed), contract.CodePostSwitchCheckFailed, args...)
		journal := r.journal(t, digest, "install.apply", contract.CodePostSwitchCheckFailed)
		journal.requireMigration(t)
		// A committed migration precedes the failed check's rollback intent.
		journal.requireSteps(t, "switched", "migrating", "migrated", "rolling_back",
			"restoring_store", "rollback_store_restored", "rollback_switched", "rollback_verified")
		journal.requireAutomaticRollback(t, "b")
		if fmt.Sprintf("%x", r.storeHash(t)) != journal.Migration.SnapshotSHA256 {
			t.Fatal("the put-back did not match the journaled migration snapshot before restart")
		}
		r.assertPointer(t, previous, format2)
		r.restartInstalled(t, format2)
		r.assertWorkPreserved(t, work)
		stopRehearsal(t, r.server)
	})

	t.Run("negative_b", func(t *testing.T) {
		r := newInstallRehearsal(t, format2, format3, moduleRoot, 1, 2)
		work := r.seedWork(t)
		r.installPrevious(t)

		update := r.release(t, "0.5.0", storage.CurrentFormat, format3)
		args, digest := r.applyArgs(t, update)
		r.installer.run(t, "apply format-3 release", 0, contract.CodeRestartRequired, args...)
		journal := r.journal(t, digest, "install.apply", contract.CodeRestartRequired)
		journal.requireMigration(t)
		r.assertPointer(t, update, format3)
		r.restartInstalled(t, format3)
		newKey := ownerRehearsalFile(t, "retry-key", []byte("example-post-update-retry-key"))
		sendInstallRehearsalMessage(t, r.lead, newKey, work.body, false)
		stopRehearsal(t, r.server)
		stamp, err := migrate.ReadStamp(r.root)
		if err != nil || stamp.Format != storage.CurrentFormat || stamp.Generation <= journal.Migration.GenerationAfter {
			t.Fatal("expected a committed write after the migration")
		}

		r.ensureCarry(t)
		rootArgs := []string{"install", "rollback", "--install-root", r.rootDir}
		var approval struct {
			Plan    struct{ Case string }
			Choices []struct{ Digest string }
		}
		code := contract.CodeApprovalRequired
		decodeData(t, r.installer.run(t, "request rollback approval", contract.ExitCode(code), code, rootArgs...), &approval)
		if approval.Plan.Case != "b" || len(approval.Choices) != 1 || !digestPattern.MatchString(approval.Choices[0].Digest) {
			t.Fatal("expected approval for a snapshot rollback")
		}

		before := r.liveInstallFiles(t)
		rollbackDigest := approval.Choices[0].Digest
		code = contract.CodeRollbackUnverified
		var refusal struct{ Reason string }
		decodeData(t, r.installer.run(t, "refuse rollback after a write", contract.ExitCode(code), code,
			append(rootArgs, "--approve", rollbackDigest, "--yes")...), &refusal)
		if refusal.Reason != "store_written" {
			t.Fatal("expected rollback refusal reason store_written")
		}
		r.journal(t, rollbackDigest, "install.rollback", code).requireSteps(t, "approved", "rolling_back")
		after := r.liveInstallFiles(t)
		if before.target != after.target || !maps.Equal(before.files, after.files) {
			t.Fatal("refused rollback changed the pointer, store, carry, or releases")
		}
		r.assertPointer(t, update, format3)
		r.restartInstalled(t, format3)
		r.assertWorkPreserved(t, work)
		stopRehearsal(t, r.server)
	})
}

const installCarryFile = "counters.carry.json"

func (r *installRehearsal) ensureCarry(t *testing.T) {
	t.Helper()
	path := filepath.Join(r.root, installCarryFile)
	if _, err := os.Stat(path); os.IsNotExist(err) {
		// Windows stops the controller by PID, so it may not publish a carry batch.
		payload := []byte(`{"schema_version":1,"batch":"0123456789abcdef0123456789abcdef","counts":{"server.starts":1}}`)
		if err := platform.WriteAtomic(path, payload, 0600); err != nil {
			t.Fatal("could not seed the carry file")
		}
	} else if err != nil {
		t.Fatal("could not inspect the carry file")
	}
}

type liveInstallFiles struct {
	target string
	files  map[string][32]byte
}

func (r *installRehearsal) liveInstallFiles(t *testing.T) liveInstallFiles {
	t.Helper()
	state := liveInstallFiles{target: r.pointer(t), files: map[string][32]byte{
		"install-pointer.json": fileHash(t, filepath.Join(r.rootDir, "install-pointer.json")),
		"store.db":             r.storeHash(t),
	}}
	entries, err := os.ReadDir(r.root)
	if err != nil {
		t.Fatal("could not enumerate carry files")
	}
	for _, entry := range entries {
		if strings.HasPrefix(entry.Name(), installCarryFile) {
			state.files[entry.Name()] = fileHash(t, filepath.Join(r.root, entry.Name()))
		}
	}
	err = filepath.WalkDir(filepath.Join(r.rootDir, "releases"), func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			state.files[path+string(filepath.Separator)] = [32]byte{}
		} else if entry.Type().IsRegular() {
			state.files[path] = fileHash(t, path)
		} else {
			return fs.ErrInvalid
		}
		return nil
	})
	if err != nil {
		t.Fatal("could not inspect the installed releases")
	}
	return state
}
