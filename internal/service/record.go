package service

import (
	json "encoding/json/v2"
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
)

// Record stores native File and Exec paths and contract-encoded roots.
type Record struct {
	SchemaVersion int    `json:"schema_version"`
	Unit          string `json:"unit"`
	Manager       string `json:"manager"`
	BusRoot       string `json:"bus_root"`
	InstallRoot   string `json:"install_root"`
	File          string `json:"file"`
	Exec          string `json:"exec"`
	ContentSHA256 string `json:"content_sha256"`
	RegisteredAt  string `json:"registered_at"`
}

var (
	recordName     = regexp.MustCompile(`^agent-bus-(test-[a-z0-9]{6,16}-)?controller-[0-9a-f]{12}$`)
	recordDigest   = regexp.MustCompile(`^[0-9a-f]{64}$`)
	errRecord      = errors.New("invalid service unit record")
	errRecordRead  = errors.New("could not read service unit record")
	errRecordWrite = errors.New("could not write service unit record")
)

func (r Record) valid(root, unit string) bool {
	if r.SchemaVersion != 1 || !recordName.MatchString(unit) || r.Unit != unit ||
		!strings.HasSuffix(unit, "controller-"+Sha12(r.BusRoot)) ||
		r.InstallRoot != platform.ToContractPath(root) || !recordDigest.MatchString(r.ContentSHA256) {
		return false
	}
	bus, err := platform.FromContractPath(r.BusRoot)
	if err != nil || !filepath.IsAbs(bus) || platform.ToContractPath(bus) != r.BusRoot ||
		!filepath.IsAbs(r.File) || !filepath.IsAbs(r.Exec) || strings.ContainsRune(r.File, 0) || strings.ContainsRune(r.Exec, 0) {
		return false
	}
	_, err = contract.ParseTime(r.RegisteredAt)
	return err == nil && (r.Manager == "systemd" || r.Manager == "launchd" || r.Manager == "task_scheduler")
}

// PrepareRecordDir creates the owner-only units directory. Call it before
// registering a Windows task, whose XML copy is published into the same directory.
func PrepareRecordDir(installRoot string) (*platform.PublicationDir, error) {
	root, err := filepath.Abs(installRoot)
	if err != nil || installRoot == "" || strings.HasPrefix(filepath.ToSlash(root), "//") {
		return nil, errRecord
	}
	dir, err := platform.OpenPublicationDir(filepath.Join(root, "units"))
	if err != nil {
		return nil, errRecordWrite
	}
	return dir, nil
}

func WriteRecord(installRoot string, r Record) error {
	root, err := filepath.Abs(installRoot)
	if err != nil || !r.valid(root, r.Unit) {
		return errRecord
	}
	dir, err := PrepareRecordDir(installRoot)
	if err != nil {
		return err
	}
	defer dir.Close()
	raw, err := json.Marshal(r)
	if err != nil {
		return errRecordWrite
	}
	if err := dir.Verify(); err != nil {
		return errRecordWrite
	}
	if err := platform.WriteAtomicStrict(filepath.Join(dir.Name(), r.Unit+".json"), raw, 0600); err != nil {
		return errRecordWrite
	}
	return nil
}

func ReadRecord(installRoot, unit string) (*Record, error) {
	if !recordName.MatchString(unit) {
		return nil, errRecord
	}
	dir, err := platform.OpenOwnerRoot(filepath.Join(installRoot, "units"))
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, errRecordRead
	}
	defer dir.Close()
	return readRecord(dir, unit)
}

func readRecord(dir *os.Root, unit string) (*Record, error) {
	f, err := openRegular(dir, unit+".json")
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, errRecordRead
	}
	defer f.Close()
	var r Record
	if json.UnmarshalRead(f, &r, json.RejectUnknownMembers(true)) != nil {
		return nil, errRecord
	}
	// Earlier 6b Windows records stored the slash-rooted contract spelling.
	for _, path := range []*string{&r.File, &r.Exec} {
		if native, err := platform.FromContractPath(*path); err == nil && platform.ToContractPath(native) == *path {
			*path = native
		}
	}
	if !r.valid(filepath.Dir(dir.Name()), unit) {
		return nil, errRecord
	}
	return &r, nil
}

func Lookup(installRoot, busRoot string) (*Record, error) {
	unit, err := ResolveUnitName(installRoot, busRoot)
	if err != nil {
		return nil, err
	}
	return ReadRecord(installRoot, unit)
}

func List(installRoot string) ([]Record, error) {
	dir, err := platform.OpenOwnerRoot(filepath.Join(installRoot, "units"))
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, errRecordRead
	}
	defer dir.Close()
	file, err := dir.Open(".")
	if err != nil {
		return nil, errRecordRead
	}
	defer file.Close()
	entries, err := file.ReadDir(-1)
	if err != nil {
		return nil, errRecordRead
	}
	var records []Record
	for _, entry := range entries {
		if unit, ok := strings.CutSuffix(entry.Name(), ".json"); ok {
			record, err := readRecord(dir, unit)
			if err != nil {
				return nil, err
			}
			if record != nil {
				records = append(records, *record)
			}
		}
	}
	slices.SortFunc(records, func(a, b Record) int { return strings.Compare(a.Unit, b.Unit) })
	return records, nil
}
