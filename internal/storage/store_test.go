package storage

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/kentonium3/agent-bus/internal/platform"
)

func exampleMeta() Meta {
	return Meta{Hat: "example", BusOrigin: "https://bus.example.test"}
}

func TestCreateFailureRemovesFileAndAllowsRetry(t *testing.T) {
	root := t.TempDir()
	failure := errors.New("bootstrap failed")
	s, err := Create(root, exampleMeta(), nil, func(*Store, *Tx) error { return failure })
	if s != nil || !errors.Is(err, failure) {
		t.Fatalf("Create returned store = %t, error = %v", s != nil, err)
	}
	path := filepath.Join(root, storeFile)
	if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("stat after failed Create = %v, want missing file", err)
	}
	s, err = Create(root, exampleMeta(), nil, nil)
	mustOK(t, err)
	mustOK(t, s.Close())
	mustOK(t, platform.CheckOwnerOnly(path))
	if runtime.GOOS != "windows" {
		info, err := os.Stat(path)
		mustOK(t, err)
		if got := info.Mode().Perm(); got != 0600 {
			t.Fatalf("store mode = %o, want 600", got)
		}
	}

	called := false
	s, err = Create(root, Meta{}, nil, func(*Store, *Tx) error {
		called = true
		return nil
	})
	if s != nil || !errors.Is(err, os.ErrExist) || called {
		t.Fatalf("second Create returned store = %t, error = %v, callback ran = %t", s != nil, err, called)
	}
	s, err = Open(root, nil, Options{})
	mustOK(t, err)
	defer s.Close()
	assertGeneration(t, s, 1)
}

func mustPanic(t *testing.T, fn func()) {
	t.Helper()
	defer func() {
		if recover() == nil {
			t.Error("expected a panic")
		}
	}()
	fn()
}

func TestStoreOwnerIsolation(t *testing.T) {
	s := tempStore(t, []Family{projectFamily()}, nil)
	identity := s.Owner("identity")
	mustPanic(t, func() { s.Owner("identity") })
	mustPanic(t, func() { s.Owner("example-unknown") })
	mustOK(t, s.View(func(tx *Tx) error {
		if _, _, err := identity.In(tx).Get("projects", []any{"example"}); err == nil {
			t.Error("identity handle reached governance/projects")
		}
		return nil
	}))
	other := tempStore(t, nil, nil)
	mustOK(t, other.View(func(tx *Tx) error {
		mustPanic(t, func() { identity.In(tx) })
		return nil
	}))
}
