package service

import (
	"context"
	"crypto/sha256"
	json "encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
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
	File          string `json:"-"`
	Exec          string `json:"exec"`
	ContentSHA256 string `json:"-"`
	RegisteredAt  string `json:"registered_at"`
	// Autostart records only. Argv is the executable, "autostart", "run".
	Kind        Kind        `json:"kind,omitzero"`
	Argv        [3]string   `json:"argv,omitzero"`
	Environment Environment `json:"environment,omitzero"`
}

const NoManager = "none"

type recordFields Record
type recordWire struct {
	recordFields
	File   *string `json:"file"`
	Digest *string `json:"content_sha256"`
}

func (r Record) MarshalJSON() ([]byte, error) {
	w := recordWire{recordFields: recordFields(r)}
	if r.Manager != NoManager {
		w.File, w.Digest = &r.File, &r.ContentSHA256
	}
	return json.Marshal(w)
}

func (r *Record) UnmarshalJSON(raw []byte) error {
	// Seed non-nil fields so missing members differ from explicit nulls.
	w := recordWire{File: new(string), Digest: new(string)}
	if json.Unmarshal(raw, &w, json.RejectUnknownMembers(true)) != nil {
		return errRecord
	}
	*r = Record(w.recordFields)
	if r.Manager == NoManager && w.File == nil && w.Digest == nil {
		return nil
	}
	if r.Manager == NoManager || w.File == nil || w.Digest == nil {
		return errRecord
	}
	r.File, r.ContentSHA256 = *w.File, *w.Digest
	return nil
}

var (
	recordName     = regexp.MustCompile(`^agent-bus-(test-[a-z0-9]{6,16}-)?(controller|autostart)-[0-9a-f]{12}$`)
	recordDigest   = regexp.MustCompile(`^[0-9a-f]{64}$`)
	errRecord      = errors.New("invalid service unit record")
	errRecordRead  = errors.New("could not read service unit record")
	errRecordWrite = errors.New("could not write service unit record")
)

// registrationSwapHook is nil in production. This package's tests set it to
// replace the units directory at a named boundary of RegisteredBusRoots.
var registrationSwapHook func(boundary, path string)

const (
	registrationCaptured    = "captured"
	registrationOpened      = "opened"
	registrationUnprotected = "unprotected"
)

// IsRegistrationFile identifies a registration record by its filename.
func IsRegistrationFile(name string) bool {
	unit, ok := strings.CutSuffix(name, ".json")
	return ok && recordName.MatchString(unit)
}

func (r Record) valid(root, unit string) bool {
	// Only an autostart record carries argv and environment (AD-1).
	kind, kindErr := ParseKind(string(r.Kind))
	suffix, argv, env := "controller-"+Sha12(r.BusRoot), [3]string{}, Environment{}
	if kind == KindAutostart {
		suffix, argv, env = "autostart-"+Sha12(r.Environment.key()), [3]string{r.Exec, autostartArgs[0], autostartArgs[1]}, r.Environment
		if !env.absolute() || r.Manager != "systemd" && r.Manager != "launchd" {
			return false
		}
	}
	if kindErr != nil || r.Argv != argv || r.Environment != env ||
		r.SchemaVersion != 1 || !recordName.MatchString(unit) || r.Unit != unit ||
		!strings.HasSuffix(unit, suffix) ||
		!SameRecordPath(r.InstallRoot, platform.ToContractPath(root)) {
		return false
	}
	bus, err := platform.FromContractPath(r.BusRoot)
	if err != nil || !filepath.IsAbs(bus) || platform.ToContractPath(bus) != r.BusRoot ||
		!filepath.IsAbs(r.Exec) || strings.ContainsRune(r.Exec, 0) {
		return false
	}
	_, err = contract.ParseTime(r.RegisteredAt)
	if r.Manager == NoManager {
		return err == nil && r.File == "" && r.ContentSHA256 == ""
	}
	return err == nil && filepath.IsAbs(r.File) && !strings.ContainsRune(r.File, 0) &&
		recordDigest.MatchString(r.ContentSHA256) &&
		(r.Manager == "systemd" || r.Manager == "launchd" || r.Manager == "task_scheduler")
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
	if err != nil || !r.valid(root, r.Unit) || !r.allocated(root) {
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
	if dir.Verify() != nil || platform.WriteAtomicStrict(filepath.Join(dir.Name(), r.Unit+".json"), raw, 0600) != nil {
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

func SameRecordPath(a, b string) bool {
	return a == b || runtime.GOOS == "windows" && strings.EqualFold(a, b)
}

func (r Record) allocated(root string) bool {
	if r.Kind == KindAutostart {
		name, err := autostartName(root, r.Environment)
		return err == nil && name == r.Unit
	}
	bus, err := platform.FromContractPath(r.BusRoot)
	if err != nil {
		return false
	}
	name, err := ResolveUnitName(root, bus)
	return err == nil && name == r.Unit
}

func Lookup(installRoot, busRoot string) (*Record, error) {
	if physical, err := filepath.EvalSymlinks(busRoot); err == nil {
		busRoot = physical
	} else if !os.IsNotExist(err) {
		return nil, errRecord
	}
	unit, err := ResolveUnitName(installRoot, busRoot)
	if err != nil {
		return nil, err
	}
	bus := platform.ToContractPath(busRoot)
	r, err := ReadRecord(installRoot, unit)
	if r != nil && !SameRecordPath(r.BusRoot, bus) {
		return nil, errRecord
	}
	return r, err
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
	entries, err := fs.ReadDir(dir.FS(), ".")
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
			if record != nil && record.Kind != KindAutostart {
				records = append(records, *record)
			}
		}
	}
	return records, nil
}

// RegisteredBusRoots reads the exclusion inventory for repair and staging.
// The caller holds the install lock. Reporters receive untrusted registration paths.
func RegisteredBusRoots(installRoot string, reportUntrusted ...func(string)) ([]string, error) {
	path := filepath.Join(installRoot, "units")
	readError := func(path string) error {
		return &os.PathError{Op: "read registration", Path: path, Err: errRecordRead}
	}
	report := func(path string) {
		for _, untrusted := range reportUntrusted {
			untrusted(path)
		}
	}
	// A Windows units directory whose captured identity cannot be established
	// at either open invalidates the inventory, so the caller stops.
	unpinned := func() error {
		if runtime.GOOS == "windows" {
			report(path)
		}
		return readError(path)
	}
	before, err := platform.CaptureIdentity(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil || !before.IsDir() {
		return nil, readError(path)
	}
	if registrationSwapHook != nil {
		registrationSwapHook(registrationCaptured, path)
	}
	if runtime.GOOS == "windows" && platform.CheckOwnerOnly(path) != nil {
		report(path)
		if registrationSwapHook != nil {
			registrationSwapHook(registrationUnprotected, path)
		}
		// Never return an empty successful inventory for a replacement.
		if after, err := platform.CaptureIdentity(path); err != nil || !os.SameFile(before, after) {
			return nil, readError(path)
		}
		return nil, nil
	}
	owner, verified, err := platform.OpenVerifiedOwner(path, before)
	if err != nil {
		return nil, unpinned()
	}
	defer owner.Close()
	if runtime.GOOS != "windows" && verified.Mode().Perm()&0o022 != 0 {
		report(path)
		return nil, nil
	}
	if registrationSwapHook != nil {
		registrationSwapHook(registrationOpened, path)
	}
	dir, err := os.OpenRoot(path)
	if err != nil {
		return nil, unpinned()
	}
	defer dir.Close()
	opened, err := dir.Stat(".")
	if err != nil || !os.SameFile(verified, opened) {
		return nil, unpinned()
	}
	entries, err := fs.ReadDir(dir.FS(), ".")
	if err != nil {
		return nil, readError(path)
	}
	var roots []string
	for _, entry := range entries {
		if !IsRegistrationFile(entry.Name()) {
			continue
		}
		unit := strings.TrimSuffix(entry.Name(), ".json")
		recordPath := filepath.Join(path, entry.Name())
		info, err := dir.Lstat(entry.Name())
		if err != nil || !info.Mode().IsRegular() {
			return nil, readError(recordPath)
		}
		file, verified, err := platform.OpenVerifiedOwner(recordPath, info)
		var r Record
		if err == nil {
			if runtime.GOOS != "windows" && verified.Mode().Perm()&0o022 != 0 ||
				runtime.GOOS == "windows" && platform.CheckOwnerOnlyFile(file) != nil {
				err = os.ErrPermission
			} else if json.UnmarshalRead(file, &r) != nil {
				file.Close()
				return nil, readError(recordPath)
			}
			file.Close()
		} else if err != os.ErrPermission && (runtime.GOOS != "windows" || platform.CheckOwnerOnly(recordPath) == nil) {
			return nil, readError(recordPath)
		}
		// Accept the legacy Windows path spelling also supported by readRecord.
		for _, field := range []*string{&r.File, &r.Exec} {
			if native, err := platform.FromContractPath(*field); err == nil && platform.ToContractPath(native) == *field {
				*field = native
			}
		}
		bus, _ := platform.FromContractPath(r.BusRoot)
		if err != nil || !r.valid(installRoot, unit) || filepath.Clean(bus) != bus || strings.ContainsRune(bus, 0) {
			report(recordPath)
			continue
		}
		if r.Kind == KindAutostart {
			continue
		}
		roots = append(roots, bus)
	}
	return roots, nil
}

// RemoveRecord unlinks only the approved registration under the install lock.
func RemoveRecord(root string, expected Record) error {
	if !expected.valid(root, expected.Unit) || !expected.allocated(root) {
		return errRecord
	}
	path := filepath.Join(root, "units")
	dir, err := platform.OpenOwnerRoot(path)
	if os.IsNotExist(err) {
		if _, err := os.Lstat(path); os.IsNotExist(err) {
			return nil
		}
		return errRecord
	}
	if err != nil {
		return errRecordRead
	}
	defer dir.Close()
	name := expected.Unit + ".json"
	info, err := dir.Lstat(name)
	if os.IsNotExist(err) {
		return nil
	}
	actual, readErr := readRecord(dir, expected.Unit)
	if err != nil || readErr != nil || actual == nil || *actual != expected ||
		platform.MatchOwnerPath(filepath.Join(dir.Name(), name), info) != nil {
		return errRecord
	}
	return unlinkRecordFile(dir, name)
}

// CheckUnitSlot checks the file an unregistered controller would publish.
func CheckUnitSlot(ctx context.Context, m Manager, u Unit, ready bool) error {
	unavailable := false
	if !ready {
		status, err := m.Active(ctx, u.Name)
		unavailable = err != nil
		if err == nil && status.State != Absent ||
			unavailable && (ctx.Err() != nil || m.Available(ctx) == nil) {
			return errRecord
		}
	}
	file, err := unitFile(ctx, m, u.InstallRoot, u.Name)
	if _, linux := m.(*systemd); linux && err != nil && unavailable && ctx.Err() == nil {
		var config string
		config, err = os.UserConfigDir()
		file = filepath.Join(config, "systemd", "user", u.Name+".service")
	}
	_, statErr := os.Lstat(file)
	if err != nil || !filepath.IsAbs(file) || !os.IsNotExist(statErr) {
		return errRecord
	}
	return nil
}

func unitFile(ctx context.Context, m Manager, root, name string) (string, error) {
	switch m := m.(type) {
	case *systemd:
		return m.unitFile(ctx, name)
	case *launchd:
		return m.file(name), nil
	case *taskScheduler:
		return filepath.Join(root, "units", name+".xml"), nil
	}
	return "", errRecord
}

// RemoveUnit removes a verified, quiescent controller unit. The caller holds
// the install and store locks. A retry can finish unlinking an unloaded unit.
func RemoveUnit(ctx context.Context, m Manager, root string, r Record) error {
	if !r.valid(root, r.Unit) || !r.allocated(root) || r.Manager != m.Name() {
		return errRecord
	}
	file, err := unitFile(ctx, m, root, r.Unit)
	if err != nil || !SameRecordPath(file, r.File) {
		return errRecord
	}
	before, err := VerifyUnitFile(r)
	if err != nil {
		return err
	}
	status, err := m.Active(ctx, r.Unit)
	if err != nil || status.State != Absent && status.State != Inactive && status.State != Failed {
		return errRecord
	}
	if status.State != Absent {
		var exe string
		var args []string
		if system, ok := m.(*systemd); ok {
			exe, args, err = system.registered(ctx, r.Unit, r.File)
		} else {
			exe, args, err = m.Registered(ctx, r.Unit)
		}
		bus, _ := platform.FromContractPath(r.BusRoot)
		if err != nil || !SameCommand(exe, args, r.Exec, bus) || before == nil && r.Manager != "systemd" {
			return errRecord
		}
		switch m := m.(type) {
		case *launchd:
			err = m.action(ctx, "bootout", m.domain+"/"+r.Unit)
		case *taskScheduler:
			err = m.unregister(ctx, r.Unit)
		}
		if err != nil {
			return err
		}
	}
	if before != nil {
		if err := unlinkUnitFile(ctx, r, before); err != nil {
			return err
		}
	}
	if m, ok := m.(*systemd); ok && (before != nil || status.State != Absent) {
		return m.action(ctx, "daemon-reload")
	}
	return nil
}

// VerifyUnitFile checks that the owner-only unit file matches the recorded digest.
// It returns nil file info and no error when the file is absent or unregistered.
func VerifyUnitFile(r Record) (os.FileInfo, error) {
	if r.File == "" {
		return nil, nil
	}
	f, err := platform.OpenOwnerOnly(r.File)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, errRecord
	}
	defer f.Close()
	info, err := f.Stat()
	raw, readErr := io.ReadAll(io.LimitReader(f, 1<<20+1))
	if err != nil || readErr != nil || len(raw) > 1<<20 || platform.MatchOwnerPath(r.File, info) != nil {
		return nil, errRecord
	}
	if r.Manager == "task_scheduler" {
		raw = taskFileContent(raw)
	}
	if raw == nil || fmt.Sprintf("%x", sha256.Sum256(raw)) != r.ContentSHA256 {
		return nil, errRecord
	}
	return info, nil
}

func unlinkUnitFile(ctx context.Context, r Record, before os.FileInfo) error {
	dir, err := os.OpenRoot(filepath.Dir(r.File))
	if err != nil {
		return errRecord
	}
	defer dir.Close()
	after, err := VerifyUnitFile(r)
	name := filepath.Base(r.File)
	entry, statErr := dir.Lstat(name)
	if err != nil || statErr != nil || after == nil || !os.SameFile(before, after) ||
		!os.SameFile(after, entry) || ctx.Err() != nil {
		return errRecord
	}
	return unlinkRecordFile(dir, name)
}

func unlinkRecordFile(dir *os.Root, name string) error {
	if err := dir.Remove(name); err != nil && !os.IsNotExist(err) {
		return errRecordWrite
	}
	return nil
}

// CleanFailedRegistration removes a published file only when provisioning
// failed, the manager proves absence, and the published contents still match.
func CleanFailedRegistration(ctx context.Context, m Manager, name, file, digest string) {
	r := Record{Manager: m.Name(), File: file, ContentSHA256: digest}
	if before, err := VerifyUnitFile(r); err == nil && before != nil {
		if status, err := m.Active(ctx, name); err == nil && status.State == Absent {
			_ = unlinkUnitFile(ctx, r, before)
		}
	}
}
