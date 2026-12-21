package migrate

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"reflect"
	"runtime"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/cli"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/storage"
	"github.com/kentonium3/agent-bus/internal/storage/stoppedstore"
	bolt "go.etcd.io/bbolt"
)

const fixtureTime = "2000-01-01T00:00:00.000Z"

func format2Fixture(t *testing.T, seed func(*storage.Store, *storage.Tx) error) string {
	t.Helper()
	root := fixtureWithFamilies(t, frozenFamilies[2], seed)
	rewriteFormat(t, root, 2)
	return root
}

func TestFreshStoreHasEpochBeforeFirstCallback(t *testing.T) {
	root := fixture(t, func(_ *storage.Store, tx *storage.Tx) error {
		epoch, err := tx.IdentityEpoch()
		must(t, err)
		if epoch != 1 {
			t.Fatalf("epoch inside create callback = %d", epoch)
		}
		return nil
	})
	meta := migrationMeta(t, root)
	if meta.IdentityEpoch != 1 || meta.FormatVersion != storage.CurrentFormat || meta.Generation != 1 {
		t.Fatalf("fresh metadata = %+v", meta)
	}
}

func migrationMeta(t *testing.T, root string) storage.Meta {
	t.Helper()
	var meta storage.Meta
	must(t, json.Unmarshal(stoppedRow(t, root, "storage", "meta", []any{"meta"}), &meta))
	return meta
}

func TestFormat3ChainUsesSingleSourceSnapshot(t *testing.T) {
	root := pinnedFormat1Store(t)
	dest := filepath.Join(root, "snapshots")
	result, err := Migrate(root, 3, dest)
	must(t, err)
	manifest := assertMigrationSnapshot(t, result, 1)
	files, err := filepath.Glob(filepath.Join(dest, "*.db"))
	must(t, err)
	if len(files) != 1 || files[0] != *result.Snapshot {
		t.Fatalf("snapshot files = %v", files)
	}
	if result.FromVersion != 1 || result.ToVersion != 3 || len(result.Steps) != 2 {
		t.Fatalf("migration = %+v", result)
	}
	for i, row := range journal(t, root, 2) {
		if row.Snapshot != *result.Snapshot || row.GenerationBefore != manifest.Generation+uint64(i) {
			t.Fatalf("journal row = %+v", row)
		}
	}
}

func assertMigrationSnapshot(t *testing.T, result Result, source int) Manifest {
	t.Helper()
	if result.Snapshot == nil {
		t.Fatal("missing migration snapshot")
	}
	manifest := manifestFor(t, *result.Snapshot)
	if manifest.FormatVersion != source {
		t.Fatalf("snapshot = %+v, want format %d", manifest, source)
	}
	return manifest
}

func TestFormat3RetrySnapshotsCommittedFormat2(t *testing.T) {
	root := pinnedFormat1Store(t)
	dest := filepath.Join(root, "snapshots")
	fault := errors.New("injected second-step failure")
	commits := 0
	first, err := migrate(t.Context(), root, 3, dest, storage.CurrentFormat, registered(), checkpoints{beforeCommit: func() error {
		commits++
		if commits == 2 {
			return fault
		}
		return nil
	}})
	var step *StepError
	if !errors.As(err, &step) || step.Step.From != 2 || !errors.Is(step.Err, fault) ||
		first.ToVersion != 2 || len(first.Steps) != 1 {
		t.Fatalf("interrupted migration = %+v, %v", first, err)
	}
	firstSnapshot := assertMigrationSnapshot(t, first, 1)
	meta := migrationMeta(t, root)
	if meta.FormatVersion != 2 || meta.IdentityEpoch != 0 || meta.Generation != firstSnapshot.Generation+1 {
		t.Fatalf("checkpoint metadata = %+v", meta)
	}
	journal(t, root, 1)

	retry, err := Migrate(root, 3, dest)
	must(t, err)
	retrySnapshot := assertMigrationSnapshot(t, retry, 2)
	rows := journal(t, root, 2)
	if retry.FromVersion != 2 || retry.ToVersion != 3 || len(retry.Steps) != 1 ||
		retrySnapshot.Generation != meta.Generation || rows[0].Snapshot != *first.Snapshot ||
		rows[1].Snapshot != *retry.Snapshot || rows[1].GenerationBefore != rows[0].GenerationAfter {
		t.Fatalf("retry = %+v, snapshot = %+v, journal = %+v", retry, retrySnapshot, rows)
	}
}

func seedIdentityRows(bucket *storage.Bucket, count int) error {
	for n := 1; n <= count; n++ {
		id, hash := fmt.Sprintf("c-%026d", n), fmt.Sprintf("%064x", n)
		row := map[string]any{
			"id": id, "kind": "base", "subject": agent, "hash": hash, "capabilities": []string{},
			"audience":  map[string]string{"hat": "example", "origin": "https://bus.example.test"},
			"issued_at": fixtureTime, "expires_at": nil, "revoked_at": nil,
		}
		switch n % 3 {
		case 1:
			row["expires_at"] = fixtureTime
		case 2:
			row["revoked_at"], row["renewed_at"] = fixtureTime, fixtureTime
		}
		if err := bucket.PutRecord("credentials", []any{id}, row); err != nil {
			return err
		}
		if err := bucket.PutIndex("credential_by_hash", []any{hash}, id); err != nil {
			return err
		}
		id = fmt.Sprintf("r-%026d", n)
		status := "active"
		if n%2 == 0 {
			status = "revoked"
		}
		if err := bucket.PutRecord("registration_keys", []any{id}, map[string]any{
			"id": id, "hash": fmt.Sprintf("%064x", count+n), "expires_at": fixtureTime,
			"status": status, "max_registrations": 10, "uses": n % 10,
		}); err != nil {
			return err
		}
	}
	return bucket.PutIndex("credential_by_hash", []any{fmt.Sprintf("%064x", 0)}, "c-retiredcredentialmarker000")
}

func TestFormat3RewritesEveryIdentityRowAndPreservesIndexes(t *testing.T) {
	const count = 240
	root := format2Fixture(t, func(s *storage.Store, tx *storage.Tx) error {
		return seedIdentityRows(s.Owner("identity").In(tx), count)
	})
	db, err := bolt.Open(filepath.Join(root, "store.db"), 0600, &bolt.Options{ReadOnly: true})
	must(t, err)
	must(t, db.View(func(tx *bolt.Tx) error {
		for _, family := range []string{"credentials", "registration_keys"} {
			if pages := tx.Bucket([]byte("identity")).Bucket([]byte(family)).Stats().LeafPageN; pages < 2 {
				t.Fatalf("%s occupies %d leaf pages", family, pages)
			}
		}
		return nil
	}))
	must(t, db.Close())

	before := identityRows(t, root)
	result, err := Migrate(root, 3, filepath.Join(root, "snapshots"))
	must(t, err)
	manifest := assertMigrationSnapshot(t, result, 2)
	meta := migrationMeta(t, root)
	if result.FromVersion != 2 || result.ToVersion != 3 || len(result.Steps) != 1 ||
		manifest.Generation != 1 || meta.FormatVersion != 3 || meta.IdentityEpoch != 1 || meta.Generation != 2 {
		t.Fatalf("migration = %+v, manifest = %+v, metadata = %+v", result, manifest, meta)
	}
	row := journalStartingAt(t, root, 2, 1)[0]
	if row.Snapshot != *result.Snapshot || row.GenerationBefore != 1 || row.GenerationAfter != 2 {
		t.Fatalf("native format-2 journal row = %+v", row)
	}

	after := identityRows(t, root)
	for _, family := range []string{"credentials", "registration_keys"} {
		if len(before[family]) != count || len(after[family]) != count {
			t.Fatalf("%s row count before = %d, after = %d", family, len(before[family]), len(after[family]))
		}
		for i, row := range before[family] {
			got := after[family][i]
			if !reflect.DeepEqual(got.Key, row.Key) {
				t.Fatalf("%s row %d key = %v, want %v", family, i, got.Key, row.Key)
			}
			var oldFields, newFields map[string]any
			must(t, json.Unmarshal(row.Raw, &oldFields))
			must(t, json.Unmarshal(got.Raw, &newFields))
			oldFields["epoch"] = float64(1)
			if !reflect.DeepEqual(newFields, oldFields) {
				t.Fatalf("%s key %v changed more than its epoch", family, row.Key)
			}
		}
	}
	if len(before["credential_by_hash"]) != count+1 ||
		!reflect.DeepEqual(after["credential_by_hash"], before["credential_by_hash"]) {
		t.Fatal("credential hash index changed, including the retired reservation")
	}
	must(t, offline(root, false, func(store *storage.MigrationStore, format int) error {
		return store.StrictReopen(format, nil)
	}))
}

func identityRows(t *testing.T, root string) map[string][]stoppedstore.Record {
	t.Helper()
	db, err := stoppedstore.Open(root, stoppedstore.ReadOnly)
	must(t, err)
	defer func() { must(t, db.Close()) }()
	result := make(map[string][]stoppedstore.Record)
	for _, family := range []string{"credentials", "registration_keys", "credential_by_hash"} {
		rows, err := db.Scan("identity", family)
		must(t, err)
		result[family] = rows
	}
	return result
}

func TestFormat3CorruptionRollsBackRewrittenRowAndRendersCLIRefusal(t *testing.T) {
	root := format2Fixture(t, func(s *storage.Store, tx *storage.Tx) error {
		return seedIdentityRows(s.Owner("identity").In(tx), 2)
	})
	beforeRepair := identityRows(t, root)["credentials"]
	key := beforeRepair[1].Key
	db, err := stoppedstore.Open(root, stoppedstore.ReadWrite)
	must(t, err)
	must(t, db.Put("identity", "credentials", key, []byte("{}")))
	must(t, db.Close())
	sourceRows := identityRows(t, root)
	sourceMeta := stoppedRow(t, root, "storage", "meta", []any{"meta"})
	storePath := filepath.Join(root, "store.db")
	sourceBytes := read(t, storePath)

	steps := Steps()
	apply := steps[1].Apply
	steps[1].Apply = func(tx *storage.Tx) error {
		err := apply(tx)
		refusal(t, err, contract.CodeRecordCorrupt)
		bucket, bucketErr := tx.MigrationBucket("identity")
		must(t, bucketErr)
		first, found, getErr := bucket.Get("credentials", beforeRepair[0].Key)
		must(t, getErr)
		if !found || !bytes.Contains(first, []byte(`"epoch":1`)) {
			t.Fatal("the valid row was not rewritten before the corrupt row was found")
		}
		return err
	}

	var result Result
	var out bytes.Buffer
	dest := filepath.Join(root, "snapshots")
	exit := cli.MainWithHandlers([]string{"controller", "migrate", "--root", root, "--json"}, nil, &out, io.Discard, cli.Handlers{
		"controller.migrate": func(ctx context.Context, opts map[string]string, _ io.Reader) (contract.Result, error) {
			var err error
			result, err = migrate(ctx, opts["root"], 3, dest, 3, syntheticSteps(t, steps[:2]...), checkpoints{})
			return contract.Result{}, err
		},
	})
	var envelope struct {
		Operation string
		Status    string
		Code      contract.Code
		Data      map[string]string
	}
	must(t, json.Unmarshal(out.Bytes(), &envelope))
	if exit != 2 || envelope.Operation != "controller.migrate" || envelope.Status != "refused" ||
		envelope.Code != contract.CodeRecordCorrupt ||
		!reflect.DeepEqual(envelope.Data, map[string]string{"bucket": "identity", "family": "credentials"}) {
		t.Fatalf("CLI exit = %d, response = %s", exit, &out)
	}
	if result.ToVersion != 2 || len(result.Steps) != 0 || !bytes.Equal(read(t, storePath), sourceBytes) ||
		!bytes.Equal(stoppedRow(t, root, "storage", "meta", []any{"meta"}), sourceMeta) ||
		!reflect.DeepEqual(identityRows(t, root), sourceRows) {
		t.Fatalf("corrupt migration changed the source: %+v", result)
	}
	journal(t, root, 0)
	manifest := assertMigrationSnapshot(t, result, 2)
	if meta := migrationMeta(t, root); meta.FormatVersion != 2 || meta.Generation != manifest.Generation {
		t.Fatalf("source metadata = %+v, snapshot = %+v", meta, manifest)
	}
	snapshot, err := bolt.Open(*result.Snapshot, 0600, &bolt.Options{ReadOnly: true})
	must(t, err)
	must(t, snapshot.View(func(tx *bolt.Tx) error {
		rows := tx.Bucket([]byte("identity")).Bucket([]byte("credentials"))
		for _, row := range sourceRows["credentials"] {
			key, err := stoppedstore.EncodeKey("identity", "credentials", row.Key)
			must(t, err)
			if !bytes.Equal(rows.Get(key), row.Raw) {
				t.Fatalf("snapshot changed credential %v", row.Key)
			}
		}
		return nil
	}))
	must(t, snapshot.Close())

	db, err = stoppedstore.Open(root, stoppedstore.ReadWrite)
	must(t, err)
	must(t, db.Put("identity", "credentials", key, beforeRepair[1].Raw))
	must(t, db.Close())
	retry, err := Migrate(root, 3, dest)
	must(t, err)
	if retry.FromVersion != 2 || retry.ToVersion != 3 || assertMigrationSnapshot(t, retry, 2).Generation != manifest.Generation {
		t.Fatalf("repaired migration = %+v", retry)
	}
	journalStartingAt(t, root, 2, 1)
}

func TestFormat3OI56MigrationAndStrictReopen(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("OI-56 sets the timing bounds on Linux")
	}
	root := format2Fixture(t, seedOI56)
	dest := filepath.Join(root, "snapshots")
	start := time.Now()
	result, err := Migrate(root, storage.CurrentFormat, dest)
	elapsed := time.Since(start)
	must(t, err)
	if result.FromVersion != 2 || result.ToVersion != storage.CurrentFormat || assertMigrationSnapshot(t, result, 2).LastSequence != 5000 {
		t.Fatalf("migration = %+v", result)
	}

	store, err := storage.Open(root, Families(), storage.Options{ReadOnly: true})
	must(t, err)
	defer func() { must(t, store.Close()) }()
	reopen := store.ReopenTime()
	t.Logf("OI-56 snapshot through strict reopen = %s, strict reopen alone = %s (%s/%s)", elapsed, reopen, runtime.GOOS, runtime.GOARCH)
	if elapsed >= 5*time.Second || reopen >= time.Second {
		t.Fatalf("timing exceeded OI-56 limits of 5s and 1s")
	}
	owners := map[string]*storage.Owned{
		"membership": store.Owner("membership"), "messaging": store.Owner("messaging"), "status": store.Owner("status"),
	}
	for _, population := range []struct {
		owner, family string
		count         int
	}{
		{"membership", "sessions", 50}, {"messaging", "messages", 5000},
		{"messaging", "obligations", 500}, {"status", "observations", 100},
	} {
		b := owners[population.owner]
		count := 0
		must(t, store.View(func(tx *storage.Tx) error {
			return b.In(tx).Scan(population.family, nil, func(_ []any, _ []byte) error {
				count++
				return nil
			})
		}))
		if count != population.count {
			t.Errorf("%s/%s count = %d, want %d", population.owner, population.family, count, population.count)
		}
	}
}

func seedOI56(store *storage.Store, tx *storage.Tx) error {
	membership := store.Owner("membership").In(tx)
	status := store.Owner("status").In(tx)
	for n := 1; n <= 50; n++ {
		id := fmt.Sprintf("s-%026d", n)
		if err := membership.PutRecord("sessions", []any{id}, map[string]any{
			"id": id, "agent": agent, "conversation_ref": fmt.Sprintf("example-%d", n),
			"project": "example", "role": "worker", "state": "idle", "presence": "idle", "restriction": "none",
			"lease_deadline": fixtureTime, "retire_deadline": nil, "incarnation": 1, "seat": nil,
		}); err != nil {
			return err
		}
		for i, subjects := range [][2]string{{"wake_readiness", "ready"}, {"wake_notification", "notified"}} {
			subject, value := subjects[0], subjects[1]
			if err := status.PutRecord("observations", []any{id, subject}, map[string]any{
				"id": id + "/" + subject, "source": id, "subject": subject, "observation_id": fmt.Sprintf("o-%026d", 2*n+i),
				"observed_at": fixtureTime, "received_at": fixtureTime, "interval_seconds": 10, "value": value,
				"content_sha256": fmt.Sprintf("%064x", n),
			}); err != nil {
				return err
			}
		}
	}

	messaging := store.Owner("messaging").In(tx)
	for seq := uint64(1); seq <= 5000; seq++ {
		id := fmt.Sprintf("m-%026d", seq)
		if err := messaging.PutRecord("messages", []any{seq}, map[string]any{
			"id": id, "sequence": seq, "conversation": "example", "kind": "request",
			"sender": core.MessageSender{Kind: "session", Agent: agent, Session: requester, Role: "lead"},
			"to":     []string{assignee}, "recipients": []string{assignee}, "subject": nil, "body": "Example request.",
			"reply_to": nil, "outcome": nil, "work_ref": nil, "alert": nil, "intent_sha256": nil,
		}); err != nil {
			return err
		}
		if err := messaging.PutIndex("message_ids", []any{id}, seq); err != nil {
			return err
		}
		if seq > 500 {
			continue
		}
		if err := seedOI56Delivery(messaging, id, seq); err != nil {
			return err
		}
	}
	return seedIdentityRows(store.Owner("identity").In(tx), 50)
}

func seedOI56Delivery(b *storage.Bucket, request string, sequence uint64) error {
	id := fmt.Sprintf("d-%026d", sequence)
	if err := b.PutRecord("deliveries", []any{id}, map[string]any{
		"id": id, "message": map[string]any{"id": request, "sequence": sequence}, "recipient": assignee,
		"consumption": "pending", "handover": "not_handed", "effect_key": fmt.Sprintf("%064x", sequence),
		"claim": nil, "claim_epoch": 0, "handover_lease": nil, "handover_epoch": 0, "evidence": []any{}, "external_effect": nil,
	}); err != nil {
		return err
	}
	if err := b.PutIndex("inbox", []any{assignee, sequence, id}, nil); err != nil {
		return err
	}
	return b.PutRecord("obligations", []any{request, assignee}, map[string]any{
		"id": request + "/" + assignee, "request": request, "assignee": assignee, "requester": requester,
		"state": "open", "delivery": id, "cancel_requested": false, "reply": nil,
	})
}
