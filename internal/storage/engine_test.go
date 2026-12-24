package storage

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/platform"
)

func mustOK(t testing.TB, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func testEngine(t *testing.T) Engine {
	t.Helper()
	path := filepath.Join(t.TempDir(), storeFile)
	f, err := platform.CreateOwnerOnly(path)
	mustOK(t, err)
	mustOK(t, f.Close())
	// As Create does: no other open may start from an empty file.
	engine, err := openBoltOnce(path, time.Second, os.OpenFile, false)
	mustOK(t, err)
	t.Cleanup(func() { mustOK(t, engine.Close()) })
	return engine
}

func TestEngineTransactions(t *testing.T) {
	engine := testEngine(t)
	tx, err := engine.Begin(true)
	mustOK(t, err)
	defer tx.Rollback()
	mustOK(t, tx.CreateOwner("identity"))
	mustOK(t, tx.CreateFamily("identity", "credentials"))
	mustOK(t, tx.Put("identity", "credentials", []byte("example"), []byte("uncommitted")))
	mustOK(t, tx.Rollback())

	view, err := engine.Begin(false)
	mustOK(t, err)
	defer view.Rollback()
	if _, err := view.Get("identity", "credentials", []byte("example")); err == nil {
		t.Fatal("owner and family created in rolled-back transaction are visible")
	}
	if err := view.CreateOwner("identity"); err == nil {
		t.Fatal("read transaction created an owner")
	}
}
