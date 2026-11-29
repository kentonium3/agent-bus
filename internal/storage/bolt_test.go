package storage

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

func TestBoltNestedBucketsAndCursorCopies(t *testing.T) {
	engine := testEngine(t)
	write, err := engine.Begin(true)
	mustOK(t, err)
	defer write.Rollback()
	for _, owner := range []string{"identity", "governance"} {
		mustOK(t, write.CreateOwner(owner))
		mustOK(t, write.CreateFamily(owner, "example"))
		mustOK(t, write.Put(owner, "example", []byte("b"), []byte(owner)))
	}
	input := []byte("retained")
	mustOK(t, write.Put("identity", "example", []byte("d"), input))
	input[0] = 'X'
	mustOK(t, write.Put("identity", "example", []byte("a"), []byte("first")))
	mustOK(t, write.Put("identity", "example", []byte("c"), []byte("deleted")))
	mustOK(t, write.Delete("identity", "example", []byte("c")))
	mustOK(t, write.Commit())

	view, err := engine.Begin(false)
	mustOK(t, err)
	defer view.Rollback()
	read, err := view.Get("governance", "example", []byte("b"))
	mustOK(t, err)
	if gone, err := view.Get("identity", "example", []byte("c")); err != nil || gone != nil {
		t.Fatalf("deleted key = %q, %v", gone, err)
	}
	var keys, values [][]byte
	mustOK(t, view.Scan("identity", "example", []byte("b"), func(key, value []byte) (bool, error) {
		keys, values = append(keys, key), append(values, value)
		return true, nil
	}))
	calls := 0
	mustOK(t, view.Scan("identity", "example", nil, func(_, _ []byte) (bool, error) {
		calls++
		return false, nil
	}))
	if calls != 1 {
		t.Fatalf("early-stop scan called back %d times", calls)
	}
	mustOK(t, view.Rollback())
	mustOK(t, engine.Close()) // Unmap the database before examining the returned bytes.
	got := []string{string(read)}
	for i := range keys {
		got = append(got, string(keys[i]), string(values[i]))
	}
	if want := []string{"governance", "b", "identity", "d", "retained"}; !slices.Equal(got, want) {
		t.Fatalf("get and seek results = %q, want %q", got, want)
	}
}

func TestOpenBoltDoesNotCreateMissingFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), storeFile)
	engine, err := OpenBolt(path, time.Second)
	if engine != nil {
		mustOK(t, engine.Close())
	}
	if !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("OpenBolt = %v, want missing file", err)
	}
	if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("stat after OpenBolt = %v, want missing file", err)
	}
}
