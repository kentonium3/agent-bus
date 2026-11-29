package cli

import (
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"regexp"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
)

var (
	str               = &contract.Shape{Kind: contract.String}
	integer           = &contract.Shape{Kind: contract.Integer}
	boolean           = &contract.Shape{Kind: contract.Boolean}
	originShape       = pattern(`^https://[a-z0-9]([a-z0-9.-]{0,251}[a-z0-9])?(:[0-9]{1,5})?$`)
	slugShape         = pattern(`^[a-z][a-z0-9-]{0,47}$`)
	addressShape      = pattern(`^[A-Za-z0-9.-]+:[0-9]{1,5}$`)
	clientConfigShape = versioned(object(
		required("origin", originShape), required("hat", slugShape), required("machine", slugShape),
		required("connect", nullable(addressShape)), required("trust_root_file", str),
		optional("terminal_program", str), required("provider_program", str),
		optional("launch_account", nullable(pattern(`^[a-z_][a-z0-9_-]{0,31}$`))),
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

func pattern(expr string) *contract.Shape {
	return &contract.Shape{Kind: contract.String, Pattern: regexp.MustCompile(expr)}
}
func versioned(s *contract.Shape) *contract.Shape { s.Version = true; return s }
func nullable(s *contract.Shape) *contract.Shape  { copy := *s; copy.Nullable = true; return &copy }
func object(members ...contract.Member) *contract.Shape {
	return &contract.Shape{Kind: contract.ObjectKind, Members: members}
}
func array(item *contract.Shape) *contract.Shape {
	return &contract.Shape{Kind: contract.Array, Items: item}
}
func required(name string, shape *contract.Shape) contract.Member {
	return contract.Member{Name: name, Shape: shape, Required: true}
}
func optional(name string, shape *contract.Shape) contract.Member {
	return contract.Member{Name: name, Shape: shape}
}

func NewLocal(configDir, stateDir string) *Local {
	return &Local{configDir: configDir, stateDir: stateDir}
}

func DefaultLocal() (*Local, error) {
	config, state := os.Getenv("XDG_CONFIG_HOME"), os.Getenv("XDG_STATE_HOME")
	if config == "" || state == "" {
		home := os.Getenv("HOME")
		if home == "" {
			var err error
			home, err = os.UserHomeDir()
			if err != nil {
				return nil, unsafeLocation("config")
			}
		}
		if config == "" {
			config = filepath.Join(home, ".config")
		}
		if state == "" {
			state = filepath.Join(home, ".local", "state")
		}
	}
	return NewLocal(filepath.Join(config, "agent-bus"), filepath.Join(state, "agent-bus")), nil
}

func unsafeLocation(role string) *contract.Refusal {
	return contract.Refuse(contract.CodeUnsafeLocation).WithData(map[string]string{"role": role})
}

func checkLocation(path, role string) error {
	if err := platform.CheckOwnerOnly(path); err != nil {
		return unsafeLocation(role)
	}
	return nil
}

func checkProvisioningPath(path, role string, directory bool) error {
	info, err := os.Lstat(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil || directory && !info.IsDir() || !directory && !info.Mode().IsRegular() {
		return unsafeLocation(role)
	}
	return checkLocation(path, role)
}

func ensureDirectory(path, role string) error {
	if err := createDirectories(path); err != nil {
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

func readOwnerFile(path string) ([]byte, error) {
	f, err := platform.OpenOwnerOnly(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return io.ReadAll(f)
}

func decodeMachine(data []byte, shape *contract.Shape, dest any, failure *contract.Refusal) error {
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
	data, err := readOwnerFile(l.ConfigFile())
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
