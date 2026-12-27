package migrate

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"

	"github.com/kentonium3/agent-bus/internal/adminsettings"
	"github.com/kentonium3/agent-bus/internal/adminsettings/settingstest"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/platform"
	"github.com/kentonium3/agent-bus/internal/storage"
	"github.com/kentonium3/agent-bus/internal/storage/stoppedstore"
	bolt "go.etcd.io/bbolt"
)

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func fixture(t *testing.T, first func(*storage.Store, *storage.Tx) error) string {
	t.Helper()
	return fixtureWithFamilies(t, Families(), first)
}

func fixtureWithFamilies(t *testing.T, families []storage.Family, first func(*storage.Store, *storage.Tx) error) string {
	t.Helper()
	parent, err := filepath.EvalSymlinks(t.TempDir())
	must(t, err)
	root := filepath.Join(parent, "controller")
	must(t, platform.CreateOwnerOnlyDir(root))
	store, err := storage.Create(root, storage.Meta{Hat: "example", BusOrigin: "https://bus.example.test"}, families, first)
	must(t, err)
	must(t, store.Close())
	return root
}

func refusal(t *testing.T, err error, code contract.Code) *contract.Refusal {
	t.Helper()
	var r *contract.Refusal
	if !errors.As(err, &r) || r.Code != code {
		t.Fatalf("got %v, want %s", err, code)
	}
	return r
}

func read(t *testing.T, path string) []byte {
	t.Helper()
	raw, err := os.ReadFile(path)
	must(t, err)
	return raw
}

func assertFormat(t *testing.T, root string, want int) {
	t.Helper()
	version, err := ReadFormat(root)
	must(t, err)
	if version != want {
		t.Fatalf("format = %d, want %d", version, want)
	}
}

func journal(t *testing.T, root string, count int) []storage.JournalRow {
	t.Helper()
	return journalStartingAt(t, root, 1, count)
}

func journalStartingAt(t *testing.T, root string, from, count int) []storage.JournalRow {
	t.Helper()
	db, err := stoppedstore.Open(root, stoppedstore.ReadOnly)
	must(t, err)
	defer func() { must(t, db.Close()) }()
	rows, err := db.Scan("storage", "migrations")
	must(t, err)
	if len(rows) != count {
		t.Fatalf("journal contains %d rows, want %d", len(rows), count)
	}
	decoded := make([]storage.JournalRow, count)
	for i, row := range rows {
		must(t, json.Unmarshal(row.Raw, &decoded[i]))
		key := from + i
		if !reflect.DeepEqual(row.Key, []any{uint64(key)}) || decoded[i].ID != fmt.Sprint(key) ||
			decoded[i].From != key || decoded[i].To != key+1 || decoded[i].Result != "applied" ||
			decoded[i].GenerationAfter != decoded[i].GenerationBefore+1 || decoded[i].StartedAt == "" || decoded[i].FinishedAt == "" {
			t.Fatalf("invalid migration row: %s", row.Raw)
		}
	}
	return decoded
}

func syntheticSteps(t *testing.T, steps ...Step) registry {
	t.Helper()
	var r registry
	for _, step := range steps {
		must(t, r.add(step))
	}
	return r
}

func noOp(from int) Step {
	return Step{From: from, To: from + 1, Name: fmt.Sprintf("synthetic-%d", from), Apply: func(*storage.Tx) error { return nil }}
}

// snapshotName states the naming rule apart from SnapshotFiles: the store
// digest alone below SettingsFormat, and with the settings digest from it.
func snapshotName(m Manifest) string {
	key := m.SHA256
	if m.FormatVersion >= SettingsFormat {
		sum := sha256.Sum256([]byte(m.SHA256 + "\n" + m.AdminSettings.SHA256))
		key = hex.EncodeToString(sum[:])
	}
	return fmt.Sprintf("store-f%d-g%d-%s.db", m.FormatVersion, m.Generation, key[:12])
}

func manifestFor(t *testing.T, db string) Manifest {
	t.Helper()
	var manifest Manifest
	must(t, json.Unmarshal(read(t, db+".manifest.json"), &manifest))
	digest := sha256.Sum256(read(t, db))
	if manifest.SHA256 != hex.EncodeToString(digest[:]) ||
		filepath.Base(db) != snapshotName(manifest) {
		t.Fatal("manifest does not match database bytes")
	}
	must(t, platform.CheckOwnerOnly(db))
	must(t, platform.CheckOwnerOnly(db+".manifest.json"))
	return manifest
}

func TestInterruptedMigration(t *testing.T) {
	stopped := errors.New("interrupted")
	stop := func() error { return stopped }
	for _, tc := range []struct {
		name                   string
		hooks                  checkpoints
		format, rows, complete int
	}{
		{"before manifest publication", checkpoints{afterDatabase: stop}, 1, 0, 0},
		{"before step commit", checkpoints{beforeCommit: stop}, 1, 0, 1},
		{"after commit before reply", checkpoints{afterCommit: stop}, 2, 1, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := format1Fixture(t, nil)
			dest := filepath.Join(root, "snapshots")
			// A crashed process may also have left a temporary file.
			must(t, platform.CreateOwnerOnlyDir(dest))
			temp := filepath.Join(dest, ".agent-bus-interrupted")
			must(t, platform.WriteAtomic(temp, []byte("partial"), 0600))
			r := syntheticSteps(t, noOp(1))
			first, err := migrate(t.Context(), root, 2, dest, 2, r, tc.hooks)
			var stepErr *StepError
			if errors.As(err, &stepErr) {
				err = stepErr.Err
			}
			if !errors.Is(err, stopped) {
				t.Fatalf("interruption = %v", err)
			}
			assertFormat(t, root, tc.format)
			journal(t, root, tc.rows)
			manifests, err := filepath.Glob(filepath.Join(dest, "*.manifest.json"))
			must(t, err)
			if len(manifests) != tc.complete {
				t.Fatalf("got %d manifests, want %d", len(manifests), tc.complete)
			}
			for _, manifest := range manifests {
				manifestFor(t, strings.TrimSuffix(manifest, ".manifest.json"))
			}
			databases, err := filepath.Glob(filepath.Join(dest, "*.db"))
			must(t, err)
			if len(databases) != 1 {
				t.Fatalf("database publication count = %d", len(databases))
			}
			original := read(t, databases[0])
			result, err := migrate(t.Context(), root, 2, dest, 2, r, checkpoints{})
			must(t, err)
			if tc.rows == 0 {
				if result.FromVersion != 1 || result.ToVersion != 2 || len(result.Steps) != 1 ||
					result.Snapshot == nil || *result.Snapshot != databases[0] {
					t.Fatalf("interrupted migration did not recover the same snapshot: %+v", result)
				}
				manifestFor(t, *result.Snapshot)
			} else if result.FromVersion != 2 || result.ToVersion != 2 || len(result.Steps) != 0 || result.Snapshot != nil || first.Snapshot == nil {
				t.Fatalf("committed migration did not replay as unchanged: %+v", result)
			}
			if !bytes.Equal(read(t, databases[0]), original) || string(read(t, temp)) != "partial" {
				t.Fatal("retry changed the original snapshot or partial file")
			}
			assertFormat(t, root, 2)
			journal(t, root, 1)
		})
	}
}

func TestExclusiveThroughSnapshotAndReopen(t *testing.T) {
	root := format1Fixture(t, nil)
	checks := 0
	busy := func() error {
		checks++
		other, err := storage.Open(root, Families(), storage.Options{ReadOnly: checks%2 == 0})
		if other != nil {
			must(t, other.Close())
		}
		if got := refusal(t, err, contract.CodeBusy).RetryAfter; got != 1 {
			t.Fatalf("retry_after = %d", got)
		}
		return nil
	}
	current := storage.CurrentFormat
	result, err := migrate(t.Context(), root, current, filepath.Join(root, "snapshots"), current, registered(),
		checkpoints{afterDatabase: busy, beforeCommit: busy, afterCommit: busy, beforeReopen: busy})
	must(t, err)
	if steps := current - 1; checks != 2+2*steps || len(result.Steps) != steps {
		t.Fatalf("got %d boundary checks and %d steps", checks, len(result.Steps))
	}
	journal(t, root, current-1)
}

func TestRegistryValidation(t *testing.T) {
	must(t, Validate())
	if steps := Steps(); len(steps) != 8 || steps[7].From != 8 || steps[7].To != 9 || steps[7].Name != "format-9" || steps[6].From != 7 || steps[6].To != 8 || steps[6].Name != "format-8" || steps[5].From != 6 || steps[5].To != 7 || steps[5].Name != "format-7" || steps[4].From != 5 || steps[4].To != 6 || steps[4].Name != "format-6" || steps[0].From != 1 || steps[0].To != 2 || steps[0].Name != "format-2" ||
		steps[1].From != 2 || steps[1].To != 3 || steps[1].Name != "format-3" ||
		steps[2].From != 3 || steps[2].To != 4 || steps[2].Name != "format-4" ||
		steps[3].From != 4 || steps[3].To != 5 || steps[3].Name != "format-5" {
		t.Fatalf("unexpected production registry: %+v", steps)
	}
	requireRegistry := func(err error) {
		t.Helper()
		var typed *RegistryError
		if !errors.As(err, &typed) {
			t.Fatalf("expected RegistryError, got %v", err)
		}
	}
	var bad registry
	requireRegistry(bad.add(Step{From: 1, To: 3}))
	requireRegistry(bad.validate(1))

	for _, r := range []registry{syntheticSteps(t, noOp(2)), syntheticSteps(t, noOp(1), noOp(3))} {
		requireRegistry(r.validate(3))
		_, err := migrate(t.Context(), "", 3, "", 3, r, checkpoints{})
		requireRegistry(err)
	}
	r := syntheticSteps(t, noOp(2), noOp(1))
	must(t, r.validate(3))
	requireRegistry(r.add(noOp(1)))
	requireRegistry(r.validate(3))
}

const (
	requestID  = "m-00000000000000000000000001"
	deliveryID = "d-00000000000000000000000001"
	assignee   = "s-00000000000000000000000001"
	requester  = "s-00000000000000000000000002"
	agent      = "a-00000000000000000000000001"
	sequence   = uint64(7)
)

func seedPending(store *storage.Store, tx *storage.Tx) error {
	b := store.Owner("messaging").In(tx)
	if err := b.PutRecord("messages", []any{sequence}, map[string]any{
		"id": requestID, "sequence": sequence, "conversation": "example", "kind": "request",
		"sender": core.MessageSender{Kind: "session", Agent: agent, Session: requester, Role: "lead"},
		"to":     []string{assignee}, "recipients": []string{assignee}, "subject": nil, "body": "Example request.",
		"reply_to": nil, "outcome": nil, "work_ref": nil, "alert": nil, "intent_sha256": nil,
	}); err != nil {
		return err
	}
	if err := b.PutRecord("deliveries", []any{deliveryID}, map[string]any{
		"id": deliveryID, "message": map[string]any{"id": requestID, "sequence": sequence},
		"recipient": assignee, "consumption": "pending", "handover": "not_handed", "effect_key": strings.Repeat("0", 64),
		"claim": nil, "claim_epoch": 0, "handover_lease": nil, "handover_epoch": 0, "evidence": []any{}, "external_effect": nil,
	}); err != nil {
		return err
	}
	if err := b.PutRecord("obligations", []any{requestID, assignee}, map[string]any{
		"id": requestID + "/" + assignee, "request": requestID, "assignee": assignee, "requester": requester,
		"state": "open", "delivery": deliveryID, "cancel_requested": false, "reply": nil,
	}); err != nil {
		return err
	}
	if err := b.PutIndex("message_ids", []any{requestID}, sequence); err != nil {
		return err
	}
	return b.PutIndex("inbox", []any{assignee, sequence, deliveryID}, nil)
}

func writeSnapshot(store *storage.MigrationStore, w io.Writer) (storage.Meta, uint64, error) {
	var meta storage.Meta
	var last uint64
	err := store.WithSnapshot(func(snapshotMeta storage.Meta, lastSequence uint64, write func(io.Writer) error) error {
		meta, last = snapshotMeta, lastSequence
		return write(w)
	})
	return meta, last, err
}

func copySnapshot(t *testing.T, from, to string) {
	t.Helper()
	source, err := platform.OpenOwnerOnly(from)
	must(t, err)
	defer source.Close()
	destination, err := os.OpenFile(to, os.O_WRONLY|os.O_TRUNC, 0600)
	must(t, err)
	_, err = io.Copy(destination, source)
	must(t, errors.Join(err, destination.Close()))
}

func TestFailureResumesAndSnapshotRestores(t *testing.T) {
	root := format1Fixture(t, seedPending)
	dest := filepath.Join(root, "snapshots")
	step := noOp(2)
	step.Apply = func(tx *storage.Tx) error {
		b, err := tx.MigrationBucket("messaging")
		if err != nil {
			return err
		}
		if err := b.Delete("obligations", []any{requestID, assignee}); err != nil {
			return err
		}
		return fmt.Errorf("wrapped: %w", contract.Refuse(contract.CodeStateConflict).Committing())
	}
	first, err := migrate(t.Context(), root, 3, dest, 3, syntheticSteps(t, noOp(1), step), checkpoints{})
	var typed *StepError
	r := refusal(t, err, contract.CodeStateConflict)
	if !errors.As(err, &typed) || r.Commit || !reflect.DeepEqual(r.Data, map[string]any{
		"from_version": 2, "to_version": 3, "step": step.Name,
	}) || first.ToVersion != 2 || len(first.Steps) != 1 || first.Snapshot == nil {
		t.Fatalf("failed step returned %+v, %v", first, err)
	}
	assertFormat(t, root, 2)
	rows := journal(t, root, 1)
	if rows[0].Snapshot != *first.Snapshot || rows[0].GenerationBefore != 1 || rows[0].GenerationAfter != 2 {
		t.Fatalf("journal = %+v", rows[0])
	}
	manifest := manifestFor(t, *first.Snapshot)
	if manifest.FormatVersion != 1 || manifest.Generation != 1 || manifest.LastSequence != sequence ||
		manifest.Hat != "example" || manifest.Origin != "https://bus.example.test" || manifest.TakenAt == "" {
		t.Fatalf("manifest = %+v", manifest)
	}

	step.Apply = func(tx *storage.Tx) error {
		if err := tx.SetIdentityEpoch(1); err != nil {
			return err
		}
		b, err := tx.MigrationBucket("messaging")
		if err != nil {
			return err
		}
		raw, exists, err := b.Get("obligations", []any{requestID, assignee})
		if err != nil || !exists {
			return errors.Join(err, errors.New("failed step removed obligation"))
		}
		var legacy map[string]json.RawMessage
		if err := json.Unmarshal(raw, &legacy); err != nil {
			return err
		}
		legacy["state"] = json.RawMessage(`"completed"`)
		return b.PutRecord("obligations", []any{requestID, assignee}, legacy)
	}
	retry, err := migrate(t.Context(), root, 3, dest, 3, syntheticSteps(t, noOp(1), step), checkpoints{})
	must(t, err)
	if retry.FromVersion != 2 || retry.ToVersion != 3 || len(retry.Steps) != 1 || retry.Steps[0].GenerationBefore != 2 ||
		retry.Steps[0].GenerationAfter != 3 || retry.Snapshot == nil || *retry.Snapshot == *first.Snapshot {
		t.Fatalf("resume = %+v", retry)
	}
	assertFormat(t, root, 3)
	rows = journal(t, root, 2)
	retryManifest := manifestFor(t, *retry.Snapshot)
	if retryManifest.FormatVersion != 2 || retryManifest.Generation != 2 ||
		rows[0].Snapshot != *first.Snapshot || rows[1].Snapshot != *retry.Snapshot {
		t.Fatalf("retry snapshot = %+v, journal = %+v", retryManifest, rows)
	}

	copySnapshot(t, *first.Snapshot, filepath.Join(root, "store.db"))
	strictReopenFormat1(t, root, Families())
	assertPendingRows(t, func(family string, key []any) []byte {
		return stoppedRow(t, root, "messaging", family, key)
	})
}

func assertPendingRows(t *testing.T, get func(string, []any) []byte) {
	t.Helper()
	for _, want := range []struct {
		family, id, field, value string
		key                      []any
	}{
		{"deliveries", deliveryID, "consumption", "pending", []any{deliveryID}},
		{"obligations", requestID + "/" + assignee, "state", "open", []any{requestID, assignee}},
	} {
		raw := get(want.family, want.key)
		var record map[string]json.RawMessage
		must(t, json.Unmarshal(raw, &record))
		if string(record["id"]) != fmt.Sprintf("%q", want.id) ||
			string(record[want.field]) != fmt.Sprintf("%q", want.value) {
			t.Fatalf("unexpected %s %s: %s", want.family, want.id, raw)
		}
	}
}

func assertAbsent(t *testing.T, path string) {
	t.Helper()
	if _, err := os.Lstat(path); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("expected %s to be absent, got %v", filepath.Base(path), err)
	}
}

// Risk: a step's catalogued refusal, with the data and command that repair it,
// reaches the admin as a state_conflict that names only the step.
func TestStepRefusalPassesThrough(t *testing.T) {
	root := format1Fixture(t, nil)
	step := noOp(1)
	want := contract.Refuse(contract.CodeAdminSettingsInvalid).WithData(map[string]any{"failures": "example"}).WithCommand("example command")
	step.Apply = func(*storage.Tx) error { return fmt.Errorf("wrapped: %w", want) }
	_, err := migrate(t.Context(), root, 2, filepath.Join(root, "snapshots"), 2, syntheticSteps(t, step), checkpoints{})
	if got := refusal(t, err, contract.CodeAdminSettingsInvalid); !reflect.DeepEqual(got, want) {
		t.Fatalf("refusal = %+v, want %+v", got, want)
	}
	assertFormat(t, root, 1)
}

func TestRefusalsAndCurrentDoNotWrite(t *testing.T) {
	root := fixture(t, nil)
	settingstest.Write(t, root, adminsettings.Default("example"))
	path, dest := filepath.Join(root, "store.db"), filepath.Join(root, "snapshots")
	original := read(t, path)
	current, err := Migrate(root, storage.CurrentFormat, dest)
	must(t, err)
	if current.FromVersion != storage.CurrentFormat || current.ToVersion != storage.CurrentFormat || current.Steps == nil || len(current.Steps) != 0 || current.Snapshot != nil {
		t.Fatalf("current = %+v", current)
	}
	assertAbsent(t, dest)
	if !bytes.Equal(read(t, path), original) {
		t.Fatal("current store was modified")
	}

	open, err := storage.Open(root, Families(), storage.Options{})
	must(t, err)
	locked := read(t, path)
	_, err = Migrate(root, storage.CurrentFormat, dest)
	refusal(t, err, contract.CodeBusy)
	if !errors.Is(err, ErrServerRunning) || !bytes.Equal(read(t, path), locked) {
		t.Fatal("busy refusal did not preserve the locked store")
	}
	assertAbsent(t, dest)
	must(t, open.Close())

	missing := filepath.Join(root, "missing")
	_, err = Migrate(missing, storage.CurrentFormat, filepath.Join(missing, "snapshots"))
	if !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("missing store = %v", err)
	}
	assertAbsent(t, missing)

	manifest, err := Snapshot(root, filepath.Join(root, "elsewhere"))
	must(t, err)
	snapshotName, _ := SnapshotFiles(manifest)
	snapshotPath := filepath.Join(root, "elsewhere", snapshotName)
	rewriteFormat(t, root, storage.CurrentFormat+1)
	// Restore the equivalent of a compact format-newer database, so a writable
	// probe could change the file size even without running a step on Windows.
	compact := filepath.Join(root, "compact.db")
	must(t, storage.WithMigrationStore(root, Families(), false, func(store *storage.MigrationStore, _ int) error {
		var out bytes.Buffer
		if _, _, err := writeSnapshot(store, &out); err != nil {
			return err
		}
		return platform.WriteAtomic(compact, out.Bytes(), 0600)
	}))
	copySnapshot(t, compact, path)
	original = read(t, path)
	_, err = Migrate(root, storage.CurrentFormat, dest)
	var typed *storage.FormatError
	if r := refusal(t, err, contract.CodeMigrationRequired); !errors.As(err, &typed) ||
		!reflect.DeepEqual(r.Data, map[string]any{"from_version": storage.CurrentFormat + 1}) {
		t.Fatalf("newer format = %v", err)
	}
	assertAbsent(t, dest)
	if !bytes.Equal(read(t, path), original) {
		t.Fatal("newer store was modified")
	}
	before := read(t, snapshotPath)
	_, err = Migrate(root, storage.CurrentFormat, filepath.Dir(snapshotPath))
	refusal(t, err, contract.CodeMigrationRequired)
	entries, err := os.ReadDir(filepath.Dir(snapshotPath))
	must(t, err)
	// The database, its manifest and the settings member it carries.
	if len(entries) != 3 || !bytes.Equal(read(t, snapshotPath), before) {
		t.Fatal("refusal changed an existing snapshot destination")
	}
}

func TestSnapshotsFromSeparateRootsReserveNames(t *testing.T) {
	a, b := settledFixture(t, nil), settledFixture(t, seedPending)
	dest := filepath.Join(filepath.Dir(a), "snapshots")
	start := make(chan struct{})
	done := make(chan error, 2)
	for _, root := range []string{a, b} {
		go func() {
			<-start
			_, err := Snapshot(root, dest)
			done <- err
		}()
	}
	close(start)
	for range 2 {
		must(t, <-done)
	}
	files, err := filepath.Glob(filepath.Join(dest, fmt.Sprintf("store-f%d-g1*.db", storage.CurrentFormat)))
	must(t, err)
	if len(files) != 2 {
		t.Fatalf("got %d snapshots", len(files))
	}
	one, two := manifestFor(t, files[0]), manifestFor(t, files[1])
	if one.SHA256 == two.SHA256 || one.LastSequence+two.LastSequence != sequence {
		t.Fatal("one root's snapshot was lost")
	}
}

func TestReadFormatCreatesLockForLegacyStore(t *testing.T) {
	root := fixture(t, nil)
	lock := filepath.Join(root, platform.StoreLockFile)
	must(t, os.Remove(lock))
	assertFormat(t, root, storage.CurrentFormat)
	must(t, platform.CheckOwnerOnly(lock))
}

func TestDestinationRotationDoesNotSplitPublication(t *testing.T) {
	root := format1Fixture(t, nil)
	dest, moved := filepath.Join(root, "snapshots"), filepath.Join(root, "moved")
	rotated := false
	result, err := migrate(t.Context(), root, 2, dest, 2, syntheticSteps(t, noOp(1)), checkpoints{
		afterDatabase: func() error {
			if err := os.Rename(dest, moved); err != nil {
				if runtime.GOOS == "windows" {
					return nil // The open directory handle may prevent the rename.
				}
				return err
			}
			rotated = true
			return platform.CreateOwnerOnlyDir(dest)
		},
	})
	if !rotated && runtime.GOOS == "windows" {
		must(t, err)
		if result.Snapshot == nil {
			t.Fatal("migration failed to record its snapshot after the OS refused the rotation")
		}
		manifestFor(t, *result.Snapshot)
		assertAbsent(t, moved)
		return
	}
	if !rotated || !errors.Is(err, fs.ErrPermission) || result.Snapshot != nil {
		t.Fatalf("rotation returned %+v, %v", result, err)
	}
	entries, err := os.ReadDir(dest)
	must(t, err)
	if len(entries) != 0 {
		t.Fatalf("replacement directory contains %v", entries)
	}
	entries, err = os.ReadDir(moved)
	must(t, err)
	if len(entries) != 1 || !strings.HasSuffix(entries[0].Name(), ".db") {
		t.Fatalf("original directory contents = %v", entries)
	}
	assertFormat(t, root, 1)
	journal(t, root, 0)
}

func TestSnapshotWriterFailureReturnsMetadataAndSequence(t *testing.T) {
	root := fixture(t, seedPending)
	wantMeta, err := storage.ReadMigrationMeta(root)
	must(t, err)

	writerErr := errors.New("snapshot data write failed")
	writer := &snapshotDataErrorWriter{err: writerErr}
	must(t, storage.WithMigrationStore(root, Families(), false, func(store *storage.MigrationStore, _ int) error {
		meta, last, err := writeSnapshot(store, writer)
		if writer.writes != 3 || !errors.Is(err, writerErr) {
			t.Fatalf("snapshot data write = %d writes, %v, want 3 writes and %v", writer.writes, err, writerErr)
		}
		if !reflect.DeepEqual(meta, wantMeta) || last != sequence {
			t.Fatalf("failed snapshot = (%+v, %d), want (%+v, %d)", meta, last, wantMeta, sequence)
		}
		return nil
	}))
}

type snapshotDataErrorWriter struct {
	writes int
	err    error
}

func (w *snapshotDataErrorWriter) Write(p []byte) (int, error) {
	w.writes++
	// bbolt writes two metadata pages before copying data. Its metadata
	// write errors lose the original error identity.
	if w.writes <= 2 {
		return len(p), nil
	}
	return 0, w.err
}

func TestFailedSnapshotLeavesCompactStoreUnmodified(t *testing.T) {
	root := format1Fixture(t, nil)
	compact := filepath.Join(root, "compact.db")
	dest := filepath.Join(root, "snapshots")
	storePath := filepath.Join(root, "store.db")
	must(t, storage.WithMigrationStore(root, Families(), false, func(store *storage.MigrationStore, _ int) error {
		var data bytes.Buffer
		if _, _, err := writeSnapshot(store, &data); err != nil {
			return err
		}
		return platform.WriteAtomic(compact, data.Bytes(), 0600)
	}))
	copySnapshot(t, compact, storePath)
	original := read(t, storePath)
	blocked := errors.New("cannot publish manifest")
	result, err := migrate(t.Context(), root, 2, dest, 2, syntheticSteps(t, noOp(1)), checkpoints{
		afterDatabase: func() error {
			if !bytes.Equal(read(t, storePath), original) {
				t.Error("source bytes changed before manifest publication")
			}
			return blocked
		},
	})
	if !errors.Is(err, blocked) || result.Snapshot != nil || !bytes.Equal(read(t, storePath), original) {
		t.Fatalf("snapshot failure changed the source: %+v, %v", result, err)
	}
	assertFormat(t, root, 1)
}

func TestMigrationCreatesMissingFamily(t *testing.T) {
	root := format1Fixture(t, seedPending)
	db, err := bolt.Open(filepath.Join(root, "store.db"), 0600, nil)
	must(t, err)
	must(t, db.Update(func(tx *bolt.Tx) error {
		return tx.Bucket([]byte("messaging")).DeleteBucket([]byte("message_ids"))
	}))
	must(t, db.Close())
	step := noOp(1)
	step.Apply = func(tx *storage.Tx) error {
		b, err := tx.MigrationBucket("messaging")
		if err != nil {
			return err
		}
		if _, found, err := b.Get("message_ids", []any{requestID}); err != nil || found {
			t.Fatalf("absent message_ids read: found=%t, err=%v", found, err)
		}
		if err := tx.CreateMigrationFamily("messaging", "message_ids"); err != nil {
			return err
		}
		return b.PutIndex("message_ids", []any{requestID}, sequence)
	}
	_, err = migrate(t.Context(), root, 2, filepath.Join(root, "snapshots"), 2, syntheticSteps(t, step), checkpoints{})
	must(t, err)
	stored, err := stoppedstore.Open(root, stoppedstore.ReadOnly)
	must(t, err)
	defer func() { must(t, stored.Close()) }()
	rows, err := stored.Scan("messaging", "message_ids")
	must(t, err)
	if len(rows) != 1 || !reflect.DeepEqual(rows[0].Key, []any{requestID}) || !bytes.Contains(rows[0].Raw, []byte(`"target":7`)) {
		t.Fatalf("new family = %+v", rows)
	}
}

func TestMigrationValidatesOnlyFinalStepAndRollsItBack(t *testing.T) {
	root := format1Fixture(t, seedPending)
	dest := filepath.Join(root, "snapshots")
	first, final := noOp(1), noOp(2)
	var original map[string]json.RawMessage
	first.Apply = func(tx *storage.Tx) error {
		b, err := tx.MigrationBucket("messaging")
		if err != nil {
			return err
		}
		raw, _, err := b.Get("messages", []any{sequence})
		if err != nil {
			return err
		}
		if err := json.Unmarshal(raw, &original); err != nil {
			return err
		}
		return b.PutRecord("messages", []any{sequence}, map[string]any{"id": requestID, "intermediate_body": "legacy"})
	}
	final.Apply = func(tx *storage.Tx) error {
		if err := tx.SetIdentityEpoch(1); err != nil {
			return err
		}
		b, err := tx.MigrationBucket("messaging")
		if err != nil {
			return err
		}
		return b.Delete("obligations", []any{requestID, assignee})
	}
	result, err := migrate(t.Context(), root, 3, dest, 3, syntheticSteps(t, first, final), checkpoints{})
	corruption := refusal(t, err, contract.CodeRecordCorrupt)
	if result.ToVersion != 2 || !reflect.DeepEqual(corruption.Data, map[string]any{"bucket": "messaging", "family": "messages"}) {
		t.Fatalf("validation did not roll back only final step: %+v, %v", result, err)
	}
	assertFormat(t, root, 2)
	journal(t, root, 1)

	final.Apply = func(tx *storage.Tx) error {
		if err := tx.SetIdentityEpoch(1); err != nil {
			return err
		}
		b, err := tx.MigrationBucket("messaging")
		if err != nil {
			return err
		}
		if _, found, err := b.Get("obligations", []any{requestID, assignee}); !found || err != nil {
			return fmt.Errorf("failed final step removed obligation: %v", err)
		}
		return b.PutRecord("messages", []any{sequence}, original)
	}
	_, err = migrate(t.Context(), root, 3, dest, 3, syntheticSteps(t, first, final), checkpoints{})
	must(t, err)
	assertFormat(t, root, 3)
	journal(t, root, 2)
}

func TestMigrationCommitErrorsAreUncertainAndResumable(t *testing.T) {
	fault := errors.New("injected commit error")
	for _, tc := range []struct {
		name      string
		committed bool
	}{{"before metadata committed", false}, {"after metadata committed", true}} {
		t.Run(tc.name, func(t *testing.T) {
			root := format1Fixture(t, nil)
			dest := filepath.Join(root, "snapshots")
			r := syntheticSteps(t, noOp(1))
			_, err := migrate(t.Context(), root, 2, dest, 2, r, checkpoints{commit: func(commit func() error) error {
				if tc.committed {
					if err := commit(); err != nil {
						return err
					}
				}
				return fault
			}})
			code := refusal(t, err, contract.CodeInternalError)
			var stepErr *StepError
			var engineErr *storage.MigrationCommitError
			if !errors.Is(err, fault) || errors.As(err, &stepErr) || !errors.As(err, &engineErr) ||
				contract.ExitCode(code.Code) != 3 || !strings.Contains(err.Error(), resume) {
				t.Fatalf("commit fault = %v", err)
			}
			from := 1
			if tc.committed {
				from = 2
			}
			assertFormat(t, root, from)
			result, err := migrate(t.Context(), root, 2, dest, 2, r, checkpoints{})
			must(t, err)
			if result.FromVersion != from || result.ToVersion != 2 {
				t.Fatalf("resume = %+v", result)
			}
			journal(t, root, 1)
		})
	}
}

func TestMigrationStopsBetweenStepsOnCancellation(t *testing.T) {
	root := format1Fixture(t, nil)
	dest := filepath.Join(root, "snapshots")
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	second := noOp(2)
	second.Apply = func(*storage.Tx) error {
		t.Fatal("second step started after cancellation")
		return nil
	}
	result, err := migrate(ctx, root, 3, dest, 3, syntheticSteps(t, noOp(1), second), checkpoints{
		afterCommit: func() error { cancel(); return nil },
	})
	refusal(t, err, contract.CodeInternalError)
	if !errors.Is(err, context.Canceled) || result.ToVersion != 2 || len(result.Steps) != 1 {
		t.Fatalf("cancellation returned %+v, %v", result, err)
	}
	assertFormat(t, root, 2)
	journal(t, root, 1)
}

func TestReadFormatSharesExistingRootLock(t *testing.T) {
	root := fixture(t, nil)
	st, err := storage.Open(root, Families(), storage.Options{ReadOnly: true})
	must(t, err)
	defer func() { must(t, st.Close()) }()
	assertFormat(t, root, storage.CurrentFormat)
}
