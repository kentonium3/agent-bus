package storage

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
)

type failingMetaRead struct {
	EngineTx
}

func (failingMetaRead) Get(string, string, []byte) ([]byte, error) { return nil, io.ErrUnexpectedEOF }

func TestMetaPreservesEngineReadError(t *testing.T) {
	tx := &Tx{engine: failingMetaRead{}}
	_, err := tx.Meta()
	var refusal *contract.Refusal
	if !errors.Is(err, io.ErrUnexpectedEOF) || errors.As(err, &refusal) {
		t.Fatalf("Meta error = %v, want unclassified engine read error", err)
	}
}

func TestOpenPinned(t *testing.T) {
	root := t.TempDir()
	s, err := Create(root, exampleMeta(), nil, nil)
	mustOK(t, err)
	wantDigest, _ := digestAndGeneration(t, s)
	mustOK(t, s.Close())
	raw, err := os.ReadFile(filepath.Join(root, storeFile))
	mustOK(t, err)
	candidate := filepath.Join(root, storeFile+".candidate")
	mustOK(t, os.WriteFile(candidate, raw, 0600))
	raw, err = os.ReadFile(candidate)
	mustOK(t, err)

	unlock, err := LockRoot(root)
	mustOK(t, err)
	defer func() { mustOK(t, unlock()) }()
	if other, err := Open(root, nil, Options{}); !errors.Is(err, ErrServerRunning) {
		if other != nil {
			mustOK(t, other.Close())
		}
		t.Fatalf("Open under held root lock = %v, want busy", err)
	}
	var opened *os.File
	checkPinned := func(path string, opts Options) {
		t.Helper()
		pinned, hash, err := OpenPinned(path, nil, opts)
		mustOK(t, err)
		defer func() { mustOK(t, pinned.Close()) }()
		if want := fmt.Sprintf("%x", sha256.Sum256(raw)); hash != want {
			t.Errorf("pinned hash = %s, want %s", hash, want)
		}
		if digest, _ := digestAndGeneration(t, pinned); digest != wantDigest {
			t.Errorf("pinned content digest = %s, want %s", digest, wantDigest)
		}
		if !pinned.reopenRecorded || pinned.ReopenTime() < 0 {
			t.Errorf("pinned reopen time = %v, recorded = %t; want a recorded, non-negative duration",
				pinned.ReopenTime(), pinned.reopenRecorded)
		}
		if opened != nil {
			offset, err := opened.Seek(0, io.SeekCurrent)
			mustOK(t, err)
			if offset != 7 {
				t.Errorf("pinned file offset = %d, want 7", offset)
			}
		}
	}
	checkPinned(candidate, Options{})

	// A logical path with no file catches any separate open for hashing.
	logical := filepath.Join(root, "logical-candidate")
	calls := 0
	checkPinned(logical, Options{ReadOnly: true, OpenFile: func(path string, flags int, mode os.FileMode) (*os.File, error) {
		calls++
		if path != logical || flags != os.O_RDONLY {
			t.Errorf("unexpected custom opener arguments: path = %q, flags = %d", path, flags)
		}
		f, err := os.OpenFile(filepath.Join(root, storeFile), flags, mode)
		if err == nil {
			opened = f
			_, err = f.Seek(7, io.SeekStart)
			if err != nil {
				f.Close()
				return nil, err
			}
		}
		return f, err
	}})
	if calls != 1 {
		t.Errorf("custom opener called %d times, want once", calls)
	}

	if otherUnlock, err := LockRoot(root); !errors.Is(err, ErrServerRunning) {
		if otherUnlock != nil {
			mustOK(t, otherUnlock())
		}
		t.Fatalf("LockRoot after closing pinned store = %v, want busy", err)
	}
}

func TestOpenPinnedStrictRefusals(t *testing.T) {
	for _, badFormat := range []bool{true, false} {
		name := contract.CodeRecordCorrupt
		if badFormat {
			name = contract.CodeMigrationRequired
		}
		t.Run(string(name), func(t *testing.T) {
			root := t.TempDir()
			families := []Family{projectFamily()}
			s, err := Create(root, exampleMeta(), families, nil)
			mustOK(t, err)
			if badFormat {
				mustOK(t, setTestStoreFormat(s, CurrentFormat+1))
			} else {
				owner := s.Owner("governance")
				mustOK(t, s.Update(func(tx *Tx) error {
					stampTestTx(tx)
					return owner.In(tx).Put("projects", []any{"example"}, []byte("{"))
				}))
			}
			mustOK(t, s.Close())

			unlock, err := LockRoot(root)
			mustOK(t, err)
			defer func() { mustOK(t, unlock()) }()
			path := filepath.Join(root, storeFile)
			pinned, hash, err := OpenPinned(path, families, Options{})
			if pinned != nil {
				mustOK(t, pinned.Close())
			}
			var refusal *contract.Refusal
			if pinned != nil || hash != "" || !errors.As(err, &refusal) || refusal.Code != name {
				t.Fatalf("OpenPinned returned store = %t, hash = %q, error = %v, want %s", pinned != nil, hash, err, name)
			}
			if badFormat {
				var format *FormatError
				if !errors.As(err, &format) || format.Version != CurrentFormat+1 {
					t.Fatalf("OpenPinned format refusal = %v, want matching format error", err)
				}
			}
			mustOK(t, os.Remove(path))
		})
	}
}

func TestCompactTo(t *testing.T) {
	root := t.TempDir()
	family := projectFamily()
	family.Shape.Members = append(family.Shape.Members, contract.RequiredMember("padding", textShape))
	families := []Family{family}
	s, err := Create(root, exampleMeta(), families, nil)
	mustOK(t, err)
	owner := s.Owner("governance")
	padding := strings.Repeat("x", 1024)
	put := func(b *Bucket, id string) error {
		return b.PutRecord("projects", []any{id}, map[string]any{"id": id, "enabled": true, "padding": padding})
	}
	for batch := range 20 {
		mustOK(t, s.Update(func(tx *Tx) error {
			stampTestTx(tx)
			for i := range 100 {
				mustOK(t, put(owner.In(tx), fmt.Sprintf("project-%04d", batch*100+i)))
			}
			return nil
		}))
	}
	mustOK(t, s.Update(func(tx *Tx) error {
		stampTestTx(tx)
		b := owner.In(tx)
		for i := range 2000 {
			mustOK(t, b.Delete("projects", []any{fmt.Sprintf("project-%04d", i)}))
		}
		for i := range 5 {
			mustOK(t, put(b, fmt.Sprintf("survivor-%d", i)))
		}
		return nil
	}))
	mustOK(t, s.Close())

	s, err = Open(root, families, Options{})
	mustOK(t, err)
	defer func() { mustOK(t, s.Close()) }()
	wantDigest, wantGeneration := digestAndGeneration(t, s)
	originalSize, err := s.FileBytes()
	mustOK(t, err)
	path := filepath.Join(root, storeFile+".next")
	mustOK(t, s.CompactTo(path))
	info, err := os.Stat(path)
	mustOK(t, err)
	if info.Size() >= originalSize {
		t.Errorf("compacted size = %d, want less than %d", info.Size(), originalSize)
	}
	if runtime.GOOS != "windows" && info.Mode().Perm() != 0600 {
		t.Errorf("compacted mode = %o, want 600", info.Mode().Perm())
	}
	mustOK(t, platform.CheckOwnerOnly(path))

	before, err := os.ReadFile(path)
	mustOK(t, err)
	if err := s.CompactTo(path); !errors.Is(err, os.ErrExist) {
		t.Fatalf("CompactTo existing path = %v, want destination exists", err)
	}
	after, err := os.ReadFile(path)
	mustOK(t, err)
	if !bytes.Equal(before, after) {
		t.Error("CompactTo changed an existing destination")
	}

	// The source still holds the root lock.
	pinned, _, err := OpenPinned(path, families, Options{ReadOnly: true})
	mustOK(t, err)
	defer func() { mustOK(t, pinned.Close()) }()
	if digest, generation := digestAndGeneration(t, pinned); digest != wantDigest || generation != wantGeneration {
		t.Errorf("compacted digest and generation = %s, %d, want %s, %d", digest, generation, wantDigest, wantGeneration)
	}
}
