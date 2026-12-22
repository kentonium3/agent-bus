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

// SettingsFile returns the basename of the settings member that m binds, or
// "" for a manifest below SettingsFormat. The name is the digest of the bytes,
// so the member belongs to every snapshot that carries those bytes and stays
// with a snapshot whose database and manifest are renamed.
func SettingsFile(m Manifest) string {
	if m.AdminSettings.SHA256 == "" {
		return ""
	}
	return "admin-settings-" + m.AdminSettings.SHA256 + ".json"
}

// ReadManifest verifies an offline snapshot like ReadSnapshot and returns
// its manifest alone.
func ReadManifest(dir, name string) (Manifest, error) {
	manifest, _, err := ReadSnapshot(dir, name)
	return manifest, err
}

// ReadSnapshot verifies an offline snapshot's files and strictly decodes its
// manifest. From SettingsFormat on it also returns the settings bytes, checked
// against the manifest's digest and size; a snapshot without them is invalid
// (ErrSnapshotSettings). Below SettingsFormat the bytes are nil. The database
// bytes are not hashed here: the caller checks its copy against m.SHA256.
func ReadSnapshot(dir, name string) (Manifest, []byte, error) {
	if !filepath.IsLocal(name) || name == "." || filepath.Base(name) != name ||
		strings.ContainsAny(name, "/\\:\x00") {
		return Manifest{}, nil, ErrSnapshotName
	}
	root, err := platform.OpenOwnerRoot(dir)
	if errors.Is(err, os.ErrNotExist) {
		return Manifest{}, nil, ErrSnapshotMissing
	}
	if err != nil {
		return Manifest{}, nil, ErrSnapshotUnsafe
	}
	defer root.Close()
	db, err := openSnapshotMember(root, name, ErrSnapshotMissing)
	if err != nil {
		return Manifest{}, nil, err
	}
	defer db.Close()
	file, err := openSnapshotMember(root, name+".manifest.json", ErrManifestInvalid)
	if err != nil {
		return Manifest{}, nil, err
	}
	defer file.Close()
	manifest, err := decodeManifest(file, name)
	member := SettingsFile(manifest)
	if err != nil || member == "" {
		return manifest, nil, err
	}
	stored, err := openSnapshotMember(root, member, ErrSnapshotSettings)
	if err != nil {
		return Manifest{}, nil, err
	}
	defer stored.Close()
	// One byte past the stated size shows a longer member without reading it all.
	settings, err := io.ReadAll(io.LimitReader(stored, manifest.AdminSettings.Size+1))
	if err != nil || int64(len(settings)) != manifest.AdminSettings.Size || digestHex(settings) != manifest.AdminSettings.SHA256 {
		return Manifest{}, nil, ErrSnapshotSettings
	}
	return manifest, settings, nil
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
	keys := []string{"format_version", "generation", "last_sequence", "sha256", "taken_at", "hat", "origin"}
	// The member is required from SettingsFormat and refused below it, so
	// its presence is checked against the format once that is decoded.
	bound, carries := obj.Get("admin_settings")
	if carries {
		keys = append(keys, "admin_settings")
		inner, ok := bound.(*contract.Object)
		if !ok || len(inner.Fields) != 2 {
			return Manifest{}, ErrManifestInvalid
		}
		for _, key := range []string{"sha256", "size"} {
			if member, exists := inner.Get(key); !exists || member == nil {
				return Manifest{}, ErrManifestInvalid
			}
		}
	}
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
	_, timeErr := contract.ParseTime(m.TakenAt)
	base, _ := SnapshotFiles(m)
	if timeErr != nil || !lowerDigest(m.SHA256) || base != name ||
		carries != (m.FormatVersion >= SettingsFormat) ||
		carries && (!lowerDigest(m.AdminSettings.SHA256) || m.AdminSettings.Size < 0) {
		return Manifest{}, ErrManifestInvalid
	}
	return m, nil
}

func lowerDigest(s string) bool {
	_, err := hex.DecodeString(s)
	return err == nil && len(s) == 64 && strings.ToLower(s) == s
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
