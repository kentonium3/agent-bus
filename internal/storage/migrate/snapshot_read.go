package migrate

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
)

var (
	ErrSnapshotName    = errors.New("invalid snapshot name")
	ErrSnapshotMissing = errors.New("snapshot missing")
	ErrManifestInvalid = errors.New("invalid snapshot manifest")
	ErrSnapshotUnsafe  = errors.New("unsafe snapshot location")
)

// SnapshotFiles returns the basenames Snapshot publishes for m.
func SnapshotFiles(m Manifest) (db, manifest string) {
	if len(m.SHA256) < 12 {
		return "", ""
	}
	// OP-8: snapshot.go defines these literals inline.
	db = fmt.Sprintf("store-f%d-g%d-%s.db", m.FormatVersion, m.Generation, m.SHA256[:12])
	return db, db + ".manifest.json"
}

// ReadManifest verifies an offline snapshot's files and strictly decodes its manifest.
func ReadManifest(dir, name string) (Manifest, error) {
	if !filepath.IsLocal(name) || name == "." || filepath.Base(name) != name ||
		strings.ContainsAny(name, "/\\:\x00") {
		return Manifest{}, ErrSnapshotName
	}
	root, err := platform.OpenOwnerRoot(dir)
	if errors.Is(err, os.ErrNotExist) {
		return Manifest{}, ErrSnapshotMissing
	}
	if err != nil {
		return Manifest{}, ErrSnapshotUnsafe
	}
	defer root.Close()
	db, err := openSnapshotMember(root, name, ErrSnapshotMissing)
	if err != nil {
		return Manifest{}, err
	}
	defer db.Close()
	file, err := openSnapshotMember(root, name+".manifest.json", ErrManifestInvalid)
	if err != nil {
		return Manifest{}, err
	}
	defer file.Close()
	return decodeManifest(file, name)
}

func decodeManifest(file io.Reader, name string) (Manifest, error) {
	raw, err := io.ReadAll(file)
	if err != nil {
		return Manifest{}, ErrManifestInvalid
	}
	// The contract decoder rejects duplicate keys and permits checking presence
	// separately from zero values (both sequence and generation can be zero).
	value, refusal := contract.Decode(raw, &contract.Shape{Kind: contract.ObjectKind, Open: true})
	if refusal != nil {
		return Manifest{}, ErrManifestInvalid
	}
	obj := value.(*contract.Object)
	keys := [...]string{"format_version", "generation", "last_sequence", "sha256", "taken_at", "hat", "origin"}
	if len(obj.Fields) != len(keys) {
		return Manifest{}, ErrManifestInvalid
	}
	for _, key := range keys {
		if member, exists := obj.Get(key); !exists || member == nil {
			return Manifest{}, ErrManifestInvalid
		}
	}
	var m Manifest
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&m); err != nil {
		return Manifest{}, ErrManifestInvalid
	}
	_, hexErr := hex.DecodeString(m.SHA256)
	_, timeErr := contract.ParseTime(m.TakenAt)
	base, _ := SnapshotFiles(m)
	if timeErr != nil || len(m.SHA256) != 64 ||
		hexErr != nil || strings.ToLower(m.SHA256) != m.SHA256 || base != name {
		return Manifest{}, ErrManifestInvalid
	}
	return m, nil
}

func openSnapshotMember(root *os.Root, name string, missing error) (*os.File, error) {
	info, err := root.Lstat(name)
	if errors.Is(err, os.ErrNotExist) {
		return nil, missing
	}
	if err != nil || !info.Mode().IsRegular() {
		return nil, ErrSnapshotUnsafe
	}
	file, err := platform.OpenOwnerOnly(filepath.Join(root.Name(), name))
	if err != nil {
		return nil, ErrSnapshotUnsafe
	}
	opened, err := file.Stat()
	if err != nil || !os.SameFile(info, opened) {
		file.Close()
		return nil, ErrSnapshotUnsafe
	}
	return file, nil
}
