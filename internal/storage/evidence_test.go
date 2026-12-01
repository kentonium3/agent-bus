package storage

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/kentonium3/agent-bus/internal/platform"
)

func TestLockedRootEvidenceReadsOpenRecordsAndClosesDatabase(t *testing.T) {
	parent, err := filepath.EvalSymlinks(t.TempDir())
	mustOK(t, err)
	root := filepath.Join(parent, "controller")
	mustOK(t, platform.CreateOwnerOnlyDir(root))
	store, err := Create(root, exampleMeta(), nil, nil)
	mustOK(t, err)
	mustOK(t, store.Close())

	locked, err := LockRootForEvidence(root)
	mustOK(t, err)
	defer func() { mustOK(t, locked.Unlock()) }()
	if locked.Path() != filepath.Join(root, storeFile) {
		t.Fatal("evidence handle has the wrong database path")
	}
	openWritable := func() *Bolt {
		t.Helper()
		engine, err := openBolt(locked.Path(), openTimeout, os.OpenFile, false)
		mustOK(t, err)
		return engine
	}
	engine := openWritable()
	tx, err := engine.Begin(true)
	mustOK(t, err)
	mustOK(t, tx.Put("storage", "meta", []byte("meta"), []byte(
		`{"format_version":4,"generation":5,"hat":"example","bus_origin":"https://bus.example.test","future_meta":{"enabled":true}}`)))
	mustOK(t, tx.Put("storage", "migrations", []byte("example"), []byte(
		`{"from_version":3,"to_version":4,"snapshot":"example.db","generation_before":4,"generation_after":5,"future_row":true}`)))
	mustOK(t, tx.Commit())
	mustOK(t, engine.Close())

	got, err := locked.Evidence()
	mustOK(t, err)
	if got.Format != 4 || got.Generation != 5 || got.Hat != "example" || got.BusOrigin != "https://bus.example.test" {
		t.Fatal("evidence returned the wrong store stamp")
	}
	if len(got.Rows) != 1 || got.Rows[0].Snapshot != "example.db" || got.Rows[0].GenerationAfter != 5 {
		t.Fatal("evidence did not preserve the raw migration row")
	}
	if second, err := LockRootForEvidence(root); !errors.Is(err, ErrServerRunning) {
		if second != nil {
			mustOK(t, second.Unlock())
		}
		t.Fatalf("second lock returned %v, want busy", err)
	}
	// A Bolt writer can reopen while our stable root lock is still held.
	mustOK(t, openWritable().Close())
}
