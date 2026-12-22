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
	// From SettingsFormat the name covers the store and its settings together:
	// the digest of the two lowercase hex digests joined by a newline.
	key := m.SHA256
	if m.AdminSettings.SHA256 != "" {
		key = digestHex([]byte(m.SHA256 + "\n" + m.AdminSettings.SHA256))
	}
	db = fmt.Sprintf("store-f%d-g%d-%s.db", m.FormatVersion, m.Generation, key[:12])
	return db, db + ".manifest.json"
}

// SettingsFile returns the basename of the settings member m binds, or ""
// below SettingsFormat. The name is the digest of the bytes, so snapshots that
// carry equal bytes share the member and no writer replaces another's.
func SettingsFile(m Manifest) string {
	if m.AdminSettings.SHA256 == "" {
		return ""
	}
	return "admin-settings-" + m.AdminSettings.SHA256 + ".json"
}

// ReadManifest verifies an offline snapshot's files and strictly decodes its
// manifest. It does not read the settings member; ReadSnapshot does.
func ReadManifest(dir, name string) (Manifest, error) {
	manifest, _, err := readSnapshot(dir, name, false)
	return manifest, err
}

// ReadSnapshot is ReadManifest and, from SettingsFormat on, the settings
// bytes, verified against the manifest's digest and size (ErrSnapshotSettings
// if absent or changed). Below SettingsFormat the bytes are nil. It does NOT
// hash the database, so a changed database is not detected here: the caller
// must check the bytes it copies against the manifest's sha256.
func ReadSnapshot(dir, name string) (Manifest, []byte, error) {
	return readSnapshot(dir, name, true)
}

func readSnapshot(dir, name string, withSettings bool) (Manifest, []byte, error) {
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
	if err != nil || member == "" || !withSettings {
		return manifest, nil, err
	}
	stored, err := openSnapshotMember(root, member, ErrSnapshotSettings)
	if err != nil {
		return Manifest{}, nil, err
	}
	defer stored.Close()
	// One byte past the stated size shows a longer member.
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
	// Required from SettingsFormat and refused below it, checked once the format is decoded.
	bound, carries := obj.Get("admin_settings")
	if inner, ok := bound.(*contract.Object); carries && (!ok || !hasExactly(inner, "sha256", "size")) {
		return Manifest{}, ErrManifestInvalid
	} else if carries {
		keys = append(keys, "admin_settings")
	}
	if !hasExactly(obj, keys...) {
		return Manifest{}, ErrManifestInvalid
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

// hasExactly reports whether obj has every key, non-null, and no other member.
func hasExactly(obj *contract.Object, keys ...string) bool {
	for _, key := range keys {
		if member, exists := obj.Get(key); !exists || member == nil {
			return false
		}
	}
	return len(obj.Fields) == len(keys)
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
