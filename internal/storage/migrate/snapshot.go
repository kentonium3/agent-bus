package migrate

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"path/filepath"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
	"github.com/kentonium3/agent-bus/internal/storage"
)

type Manifest struct {
	FormatVersion int    `json:"format_version"`
	Generation    uint64 `json:"generation"`
	LastSequence  uint64 `json:"last_sequence"`
	SHA256        string `json:"sha256"`
	TakenAt       string `json:"taken_at"`
	Hat           string `json:"hat"`
	Origin        string `json:"origin"`
}

// Snapshot takes a consistent copy of an offline store into dest.
func Snapshot(root, dest string) (manifest Manifest, err error) {
	err = offline(root, false, func(store *storage.MigrationStore, format int) error {
		if format < 1 || format > storage.CurrentFormat {
			return storage.FormatRequired(format)
		}
		var err error
		manifest, _, err = snapshot(store, dest, nil)
		return err
	})
	return manifest, err
}

// SnapshotStore takes a consistent copy of an open store into dest. The
// caller must hold the store open for the duration of the call. Only the
// process that owns the open store (the server) calls it. The CLI never opens
// a live store (principle 9.3).
func SnapshotStore(st *storage.Store, dest string) (Manifest, error) {
	manifest, _, err := snapshot(st, dest, nil)
	return manifest, err
}

func snapshot(store interface {
	WithSnapshot(func(storage.Meta, uint64, func(io.Writer) error) error) error
}, dest string, afterDatabase func() error) (Manifest, string, error) {
	var manifest Manifest
	var dir *platform.PublicationDir
	var name string
	defer func() {
		if dir != nil {
			dir.Close()
		}
	}()
	err := store.WithSnapshot(func(meta storage.Meta, last uint64, write func(io.Writer) error) error {
		var err error
		dir, err = platform.OpenPublicationDir(dest)
		if err != nil {
			return err
		}
		hash := sha256.New()
		return dir.Publish(func(w io.Writer) error {
			if err := write(io.MultiWriter(w, hash)); err != nil {
				return err
			}
			manifest = Manifest{
				FormatVersion: meta.FormatVersion, Generation: meta.Generation, LastSequence: last,
				SHA256: hex.EncodeToString(hash.Sum(nil)), TakenAt: contract.FormatTime(platform.SystemClock{}.Now()),
				Hat: meta.Hat, Origin: meta.BusOrigin,
			}
			name = fmt.Sprintf("store-f%d-g%d-%s.db", meta.FormatVersion, meta.Generation, manifest.SHA256[:12])
			return nil
		}, func() (string, error) {
			if _, err := dir.Lstat(name + ".manifest.json"); !errors.Is(err, fs.ErrNotExist) {
				if err == nil {
					err = fs.ErrExist
				}
				return "", err
			}
			return name, nil
		})
	})
	if errors.Is(err, fs.ErrExist) && name != "" {
		// A retry may find identical bytes, with or without their manifest.
		err = checkSnapshotBytes(dir, name, manifest.SHA256)
		if err == nil {
			err = dir.Sync()
		}
	}
	if err != nil {
		return Manifest{}, "", err
	}
	if afterDatabase != nil {
		if err := afterDatabase(); err != nil {
			return Manifest{}, "", err
		}
	}
	if err := dir.Verify(); err != nil {
		return Manifest{}, "", err
	}
	err = dir.Publish(func(w io.Writer) error {
		return json.NewEncoder(w).Encode(manifest)
	}, func() (string, error) { return name + ".manifest.json", nil })
	if errors.Is(err, fs.ErrExist) {
		manifest, err = existingManifest(dir, name+".manifest.json", manifest)
		if err == nil {
			err = dir.Sync()
		}
	}
	if err != nil {
		return Manifest{}, "", err
	}
	if err := dir.Verify(); err != nil {
		return Manifest{}, "", err
	}
	return manifest, filepath.Join(dir.Name(), name), nil
}

func checkSnapshotBytes(dir *platform.PublicationDir, name, want string) error {
	f, err := dir.OpenOwnerFile(name)
	if err != nil {
		return fmt.Errorf("snapshot name is occupied: %w", fs.ErrExist)
	}
	defer f.Close()
	hash := sha256.New()
	if _, err := io.Copy(hash, f); err != nil {
		return err
	}
	if hex.EncodeToString(hash.Sum(nil)) != want {
		return fmt.Errorf("snapshot bytes differ: %w", fs.ErrExist)
	}
	return nil
}

func existingManifest(dir *platform.PublicationDir, name string, want Manifest) (Manifest, error) {
	var existing Manifest
	f, err := dir.OpenOwnerFile(name)
	if err != nil {
		return existing, err
	}
	defer f.Close()
	if err := json.NewDecoder(f).Decode(&existing); err != nil {
		return existing, err
	}
	want.TakenAt = existing.TakenAt
	if existing != want || existing.TakenAt == "" {
		return existing, fmt.Errorf("snapshot manifest differs: %w", fs.ErrExist)
	}
	return existing, nil
}
