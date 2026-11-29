package migrate

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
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
		manifest, _, err = snapshot(store, dest, format, nil)
		return err
	})
	return manifest, err
}

func snapshot(store *storage.MigrationStore, dest string, format int, afterDatabase func() error) (Manifest, string, error) {
	generation, err := store.SnapshotGeneration()
	if err != nil {
		return Manifest{}, "", err
	}
	dest, err = platform.EnsurePublicationDir(dest)
	if err != nil {
		return Manifest{}, "", err
	}
	path, release, err := reserve(dest, format, generation)
	if err != nil {
		return Manifest{}, "", err
	}
	defer release()

	hash := sha256.New()
	var manifest Manifest
	err = platform.PublishAtomic(path, func(w io.Writer) error {
		meta, last, err := store.WriteSnapshot(io.MultiWriter(w, hash))
		if err != nil {
			return err
		}
		manifest = Manifest{
			FormatVersion: meta.FormatVersion, Generation: meta.Generation, LastSequence: last,
			SHA256: hex.EncodeToString(hash.Sum(nil)), TakenAt: contract.FormatTime(platform.SystemClock{}.Now()),
			Hat: meta.Hat, Origin: meta.BusOrigin,
		}
		return nil
	})
	if err != nil {
		return Manifest{}, "", err
	}
	if afterDatabase != nil {
		if err := afterDatabase(); err != nil {
			return Manifest{}, "", err
		}
	}
	err = platform.PublishAtomic(path+".manifest.json", func(w io.Writer) error {
		return json.NewEncoder(w).Encode(manifest)
	})
	if err != nil {
		return Manifest{}, "", err
	}
	return manifest, path, nil
}

func reserve(dest string, format int, generation uint64) (string, func(), error) {
	base := fmt.Sprintf("store-f%d-g%d", format, generation)
	for suffix := 0; ; suffix++ {
		name := base
		if suffix != 0 {
			name = fmt.Sprintf("%s-%d", base, suffix)
		}
		path := filepath.Join(dest, name+".db")
		marker := path + ".reserve"
		file, err := platform.CreateOwnerOnly(marker)
		if errors.Is(err, fs.ErrExist) {
			continue
		}
		if err != nil {
			return "", nil, err
		}
		release := func() { _ = os.Remove(marker) }
		if err := file.Close(); err != nil {
			release()
			return "", nil, err
		}
		free, err := available(path)
		if err == nil && free {
			return path, release, nil
		}
		release()
		if err != nil {
			return "", nil, err
		}
	}
}

func available(path string) (bool, error) {
	for _, candidate := range []string{path, path + ".manifest.json"} {
		if _, err := os.Lstat(candidate); !errors.Is(err, fs.ErrNotExist) {
			return false, err
		}
	}
	return true, nil
}
