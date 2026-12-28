package cli

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"syscall"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
)

var (
	str               = &contract.Shape{Kind: contract.String}
	integer           = &contract.Shape{Kind: contract.Integer}
	boolean           = &contract.Shape{Kind: contract.Boolean}
	originShape       = contract.PatternedString(`^https://[a-z0-9]([a-z0-9.-]{0,251}[a-z0-9])?(:[0-9]{1,5})?$`)
	slugShape         = contract.PatternedString(`^[a-z][a-z0-9-]{0,47}$`)
	addressShape      = contract.PatternedString(`^[A-Za-z0-9.-]+:[0-9]{1,5}$`)
	clientConfigShape = versioned(object(
		contract.RequiredMember("origin", originShape), contract.RequiredMember("hat", slugShape), contract.RequiredMember("machine", slugShape),
		contract.RequiredMember("connect", nullable(addressShape)), contract.RequiredMember("trust_root_file", str),
		optional("terminal_program", str), contract.RequiredMember("provider_program", str),
		optional("launch_account", nullable(contract.PatternedString(`^[a-z_][a-z0-9_-]{0,31}$`))),
		optional("account_switch_program", &contract.Shape{
			Kind:      contract.String,
			HasMinLen: true,
			MinLen:    1,
			HasMaxLen: true,
			MaxLen:    4096,
		}),
		optional("response_timeout_seconds", &contract.Shape{
			Kind:   contract.Integer,
			HasMin: true,
			Min:    1,
			HasMax: true,
			Max:    3600,
		}),
	))
)

func versioned(s *contract.Shape) *contract.Shape { s.Version = true; return s }
func nullable(s *contract.Shape) *contract.Shape  { copy := *s; copy.Nullable = true; return &copy }
func object(members ...contract.Member) *contract.Shape {
	return &contract.Shape{Kind: contract.ObjectKind, Members: members}
}
func array(item *contract.Shape) *contract.Shape {
	return &contract.Shape{Kind: contract.Array, Items: item}
}
func optional(name string, shape *contract.Shape) contract.Member {
	return contract.Member{Name: name, Shape: shape}
}

func NewLocal(configDir, stateDir string) *Local {
	return &Local{configDir: configDir, stateDir: stateDir}
}

func DefaultLocal() (*Local, error) {
	config, err := platform.ClientConfigDir()
	if err != nil {
		return nil, unsafeLocation("config")
	}
	state, err := platform.ClientStateDir()
	if err != nil {
		return nil, unsafeLocation("config")
	}
	return NewLocal(config, state), nil
}

func unsafeLocation(role string) *contract.Refusal {
	return contract.Refuse(contract.CodeUnsafeLocation).WithData(map[string]string{"role": role})
}

// participantOperations are the operations whose Local is marked (D136).
var participantOperations = []string{"message.send", "message.reply", "message.ack", "message.reconcile",
	"work.assign", "work.begin", "work.defer", "work.finish", "work.cancel",
	"governance.acknowledge", "session.join", "enroll.advance"}

// markParticipant marks l when operation is a participant operation. Its two
// callers are invocation.call and enrollAdvance; every other Local stays unmarked.
func (l *Local) markParticipant(operation string) {
	l.participant = slices.Contains(participantOperations, operation)
}

// writeDenied reports whether err is the file system refusing one of the
// named mutating calls under a participant's Local (D136). It matches the
// errno, never fs.ErrPermission: the owner and mode checks wrap that value,
// and they mean the location is unsafe. The call name keeps a failed stat,
// fsync or unlink out. Windows never matches.
func (l *Local) writeDenied(err error, calls ...string) bool {
	if l == nil || !l.participant || runtime.GOOS == "windows" {
		return false
	}
	call := ""
	if failed, ok := errors.AsType[*os.PathError](err); ok {
		call = failed.Op
	} else if failed, ok := errors.AsType[*os.LinkError](err); ok {
		call = failed.Op
	}
	errno, ok := errors.AsType[syscall.Errno](err)
	return ok && slices.Contains(calls, call) &&
		(errno == syscall.EROFS || errno == syscall.EACCES || errno == syscall.EPERM)
}

func notWritable(role string) *contract.Refusal {
	return contract.Refuse(contract.CodeLocationNotWritable).WithData(map[string]string{"role": role})
}

// writeRefusal maps the error of a lock or file write at a participant leaf
// site, after every location check has passed: location_not_writable when
// the open, write or rename itself was denied, otherwise unsafe_location.
func writeRefusal(l *Local, role string, err error) error {
	if l.writeDenied(err, "open", "write", "rename") {
		return notWritable(role)
	}
	return unsafeLocation(role)
}

func checkLocation(path, role string) error {
	if err := platform.CheckOwnerOnly(path); err != nil {
		return unsafeLocation(role)
	}
	return nil
}

func checkProvisioningPath(path, role string, directory bool) error {
	return checkPath(path, role, directory, false)
}

// checkPath also accepts, when transient is set, a file removed between its two looks.
func checkPath(path, role string, directory, transient bool) error {
	info, err := os.Lstat(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil || directory && !info.IsDir() || !directory && !info.Mode().IsRegular() {
		return unsafeLocation(role)
	}
	if err := ownerCheck(path); err != nil && !(transient && errors.Is(err, os.ErrNotExist)) {
		return unsafeLocation(role)
	}
	return nil
}

// ownerCheck is replaced by tests that change the file between the two looks.
var ownerCheck = platform.CheckOwnerOnly

func ensureDirectory(path, role string) error {
	if err := createDirectories(path); err != nil {
		return unsafeLocation(role)
	}
	return checkProvisioningPath(path, role, true)
}

// ensureLeafDirectory is ensureDirectory for the participant leaf sites
// (D136). Only a denied mkdir is location_not_writable, reported under
// writeRole; a failed stat, fsync or check stays unsafe_location under role.
func (l *Local) ensureLeafDirectory(path, role, writeRole string) error {
	if err := createDirectories(path); err != nil {
		if l.writeDenied(err, "mkdir") {
			return notWritable(writeRole)
		}
		return unsafeLocation(role)
	}
	return checkProvisioningPath(path, role, true)
}

func createDirectories(path string) error {
	if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
		return err
	}
	if err := createDirectories(filepath.Dir(path)); err != nil {
		return err
	}
	return durableMkdir(path)
}

func decodeMachine(data []byte, shape *contract.Shape, dest any, failure *contract.Refusal) error {
	return DecodeMachine(data, shape, dest, failure)
}

// DecodeMachine validates the document before decoding it into dest.
func DecodeMachine(data []byte, shape *contract.Shape, dest any, failure *contract.Refusal) error {
	if _, refusal := contract.DecodeWithReport(
		data,
		shape,
		func(*contract.Refusal) *contract.Refusal { return failure },
	); refusal != nil {
		return refusal
	}
	if err := json.Unmarshal(data, dest); err != nil {
		return failure
	}
	return nil
}

func (l *Local) ConfigFile() string { return filepath.Join(l.configDir, "client.json") }

// ProtectedPaths inventories client paths without reading or creating them.
func (l *Local) ProtectedPaths() []string {
	return []string{l.configDir, l.stateDir, l.ConfigFile(), l.bearerFile(), l.bearerFile() + ".lock"}
}

func (l *Local) CheckProvisioningLocations() error {
	if err := checkProvisioningPath(l.configDir, "config", true); err != nil {
		return err
	}
	if err := checkProvisioningPath(l.ConfigFile(), "config", false); err != nil {
		return err
	}
	if err := checkProvisioningPath(l.bearerFile(), "bearer_store", false); err != nil {
		return err
	}
	return checkProvisioningPath(l.bearerFile()+".lock", "bearer_store", false)
}

func (l *Local) ReadConfig() (Config, error) {
	var cfg Config
	if err := checkProvisioningPath(l.configDir, "config", true); err != nil {
		return cfg, err
	}
	data, err := platform.ReadOwnerFile(l.ConfigFile())
	if errors.Is(err, os.ErrNotExist) {
		return cfg, contract.Refuse(contract.CodeCredentialMissing)
	}
	if err != nil {
		return cfg, unsafeLocation("config")
	}
	if err := decodeMachine(data, clientConfigShape, &cfg, unsafeLocation("config")); err != nil {
		return Config{}, err
	}
	if cfg.ResponseTimeoutSeconds == 0 {
		cfg.ResponseTimeoutSeconds = 30
	}
	return cfg, nil
}

func (l *Local) WriteConfig(cfg Config, trustRoot []byte) error {
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	if _, refusal := contract.Decode(data, clientConfigShape); refusal != nil {
		return unsafeLocation("config")
	}
	if trustRoot != nil {
		current, err := platform.ReadFile(cfg.TrustRootFile)
		if err != nil || sha256Hex(current) != sha256Hex(trustRoot) {
			return contract.Refuse(contract.CodeStateConflict)
		}
	}
	if err := ensureDirectory(l.configDir, "config"); err != nil {
		return err
	}
	if err := checkProvisioningPath(l.ConfigFile(), "config", false); err != nil {
		return err
	}
	return platform.WriteAtomic(l.ConfigFile(), append(data, '\n'), 0600)
}
