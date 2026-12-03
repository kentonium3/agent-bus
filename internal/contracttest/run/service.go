package run

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/kentonium3/agent-bus/internal/contracttest/model"
	"github.com/kentonium3/agent-bus/internal/platform"
)

const (
	CapabilityAbsent = "capability_absent"
	serviceMarker    = ".agent-bus-test-allocation"
	prefixVariable   = "AGENT_BUS_TEST_UNIT_PREFIX"
	runtimeVariable  = "XDG_RUNTIME_DIR"
)

var errServiceAllocation = errors.New("harness error: invalid service allocation")

type managerRun func(context.Context, bool, []string, string, ...string) ([]byte, error)

func runManager(ctx context.Context, capture bool, env []string, program string, args ...string) ([]byte, error) {
	powerShell := filepath.Base(program) == "powershell.exe"
	timeout := 20 * time.Second
	if powerShell {
		timeout = platform.PowerShellTimeout
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, program, args...)
	cmd.Env, cmd.WaitDelay = env, 2*time.Second
	if powerShell {
		out, err := platform.PowerShellOutput(ctx, cmd)
		if !capture {
			return nil, err
		}
		return out, err
	}
	if capture {
		// Set stderr explicitly so Output does not attach it to an ExitError.
		cmd.Stderr = io.Discard
		return cmd.Output()
	}
	return nil, cmd.Run()
}

type serviceRun struct {
	goos, prefix, runtimeDir string
	run                      managerRun
	probe                    func() string
	finish                   []func() error
}

func newServiceRun(ctx context.Context, goos string, run managerRun) *serviceRun {
	service := &serviceRun{goos: goos, run: run}
	service.probe = sync.OnceValue(func() string {
		if os.Getenv("AGENT_BUS_SERVICE_SMOKE") != "1" || os.Getenv("GITHUB_ACTIONS") != "true" {
			return "opt-in"
		}
		if goos == "linux" {
			service.runtimeDir = os.Getenv(runtimeVariable)
		}
		if reason := service.prerequisite(ctx); reason != "" {
			return reason
		}
		var random [5]byte
		rand.Read(random[:])
		service.prefix = fmt.Sprintf("agent-bus-test-%x-", random)
		return ""
	})
	return service
}

func (s *serviceRun) prerequisite(ctx context.Context) string {
	switch s.goos {
	case "linux":
		if _, err := s.systemd(ctx, false, "show-environment"); err == nil {
			return ""
		}
		return "no_user_manager"
	case "darwin":
		if _, err := s.run(ctx, false, nil, "launchctl", "print", guiDomain()); err == nil {
			return ""
		}
		return "gui_domain"
	case "windows":
		if _, err := s.scheduler(ctx, false, "", `Get-ScheduledTask -TaskPath '\' | Out-Null`); err != nil {
			return "scheduler_unavailable: " + err.Error()
		}
		return ""
	}
	return "scheduler_unavailable"
}

func (s *serviceRun) allocate() (*serviceAllocation, string, string) {
	if reason := s.probe(); reason != "" {
		return nil, CapabilityAbsent, reason
	}
	return &serviceAllocation{serviceRun: s, roots: make(map[string]os.FileInfo), units: make(map[serviceUnit]bool)}, "", ""
}

func guiDomain() string { return fmt.Sprintf("gui/%d", os.Getuid()) }

func (s *serviceRun) systemd(ctx context.Context, capture bool, args ...string) ([]byte, error) {
	env := []string{"PATH=" + os.Getenv("PATH"), runtimeVariable + "=" + s.runtimeDir}
	return s.run(ctx, capture, env, "systemctl", append([]string{"--user"}, args...)...)
}

func (s *serviceRun) scheduler(ctx context.Context, capture bool, name, script string) ([]byte, error) {
	systemRoot := os.Getenv("SystemRoot")
	if s.goos == runtime.GOOS && !filepath.IsAbs(systemRoot) {
		return nil, errors.New("powershell.exe exit -1 (manager_missing)")
	}
	env := append(os.Environ(), "AGENT_BUS_TASK_NAME="+name)
	out, err := s.run(ctx, capture, env, platform.PowerShellPath(systemRoot),
		"-NoProfile", "-NonInteractive", "-Command", `$ErrorActionPreference = 'Stop'; `+script)
	if err != nil {
		if _, ok := err.(*platform.PowerShellError); ok {
			return nil, err
		}
		return nil, errors.New("powershell.exe exit -1 (launch_failed)")
	}
	return out, nil
}

type serviceUnit struct {
	name, bus, install string
}

type serviceAllocation struct {
	*serviceRun
	mu    sync.Mutex
	roots map[string]os.FileInfo
	units map[serviceUnit]bool
}

func (a *serviceAllocation) root(x *executor, path string) (string, error) {
	rel, err := x.installPath(path)
	if err != nil || rel == "." || path == "" || (!filepath.IsAbs(path) && !(runtime.GOOS == "windows" && strings.HasPrefix(path, "/"))) {
		return "", errServiceAllocation
	}
	native := filepath.Join(x.tmp, rel)
	if _, err := x.workspace.Lstat(rel); errors.Is(err, os.ErrNotExist) {
		// Resolve the parent inside the workspace before publishing an owner-only root.
		parent := filepath.Dir(rel)
		if x.workspace.MkdirAll(parent, 0700) != nil {
			return "", errServiceAllocation
		}
		physical, err := filepath.EvalSymlinks(filepath.Dir(native))
		if err != nil {
			return "", errServiceAllocation
		}
		if _, err := x.workspacePath(physical); err != nil || platform.CreateOwnerOnlyDir(filepath.Join(physical, filepath.Base(native))) != nil {
			return "", errServiceAllocation
		}
		native = filepath.Join(physical, filepath.Base(native))
		info, err := os.Lstat(native)
		if err != nil {
			return "", errServiceAllocation
		}
		a.roots[native] = info
	}
	canonical, err := filepath.EvalSymlinks(native)
	if err != nil || !a.ownsRoot(canonical) {
		return "", errServiceAllocation
	}
	return canonical, nil
}

func (a *serviceAllocation) ownsRoot(path string) bool {
	original := a.roots[path]
	if original == nil {
		return false
	}
	canonical, err := filepath.EvalSymlinks(path)
	if err != nil || canonical != path {
		return false
	}
	now, err := os.Lstat(path)
	return err == nil && os.SameFile(original, now) && platform.CheckOwnerOnly(path) == nil
}

func (a *serviceAllocation) mark(root string) error {
	if a.hasMarker(root) {
		return nil
	}
	file, err := platform.CreateOwnerOnly(filepath.Join(root, serviceMarker))
	if err != nil {
		return errServiceAllocation
	}
	_, err = io.WriteString(file, a.prefix)
	if errors.Join(err, file.Close()) != nil {
		return errServiceAllocation
	}
	return nil
}

func (a *serviceAllocation) hasMarker(root string) bool {
	if !a.ownsRoot(root) {
		return false
	}
	file, err := platform.OpenOwnerOnly(filepath.Join(root, serviceMarker))
	if err != nil {
		return false
	}
	defer file.Close()
	value, err := io.ReadAll(io.LimitReader(file, int64(len(a.prefix)+1)))
	return err == nil && string(value) == a.prefix
}

func (a *serviceAllocation) unitName(bus string) string {
	digest := sha256.Sum256([]byte(platform.ToContractPath(bus)))
	return fmt.Sprintf("%scontroller-%x", a.prefix, digest[:6])
}

func (a *serviceAllocation) allocatedUnit(bus, install string) serviceUnit {
	return serviceUnit{a.unitName(bus), bus, install}
}

func (a *serviceAllocation) ownsUnit(unit serviceUnit) bool {
	return a.prefix != "" && strings.HasPrefix(unit.name, a.prefix) &&
		unit.name == a.unitName(unit.bus) && a.hasMarker(unit.bus) && a.hasMarker(unit.install)
}

func cliOption(args []string, name string) string {
	for i, arg := range args {
		if value, ok := strings.CutPrefix(arg, name+"="); ok {
			return value
		}
		if arg == name && i+1 < len(args) {
			return args[i+1]
		}
	}
	return ""
}

func (a *serviceAllocation) prepare(x *executor, cmd *exec.Cmd, dirs actorDirs, args []string) error {
	if a.prefix == "" || !slices.Contains(cmd.Env, prefixVariable+"="+a.prefix) {
		return errors.New("harness error: missing child service prefix")
	}
	if len(args) < 2 || (args[0] != "controller" && args[0] != "install") || args[0] == "install" && args[1] == "configure" {
		return nil
	}

	a.mu.Lock()
	defer a.mu.Unlock()
	var bus string
	if root := cliOption(args[2:], "--root"); root != "" {
		var err error
		bus, err = a.root(x, root)
		if err != nil {
			return err
		}
	}
	if args[0] == "controller" && args[1] != "start" && args[1] != "stop" {
		// Configure requires an empty root. Reserve it now and mark it
		// before the first command that can use the service manager.
		return nil
	}
	install := cliOption(args[2:], "--install-root")
	if install == "" {
		install = filepath.Join(dirs.state, "agent-bus", "install")
	}
	install, err := a.root(x, install)
	if err != nil {
		return err
	}
	if bus == "" {
		if args[0] == "controller" {
			return errServiceAllocation
		}
		// Rootless machine operations may discover several records.
		return a.verifyRegistry(x, install)
	}
	if bus == install || a.mark(bus) != nil || a.mark(install) != nil {
		return errServiceAllocation
	}
	unit := a.allocatedUnit(bus, install)
	if !a.ownsUnit(unit) {
		return errServiceAllocation
	}
	a.units[unit] = true
	return nil
}

func (a *serviceAllocation) verifyRegistry(x *executor, install string) error {
	dir, err := x.installPath(filepath.Join(install, "units"))
	if err != nil {
		return errServiceAllocation
	}
	entries, err := fs.ReadDir(x.workspace.FS(), filepath.ToSlash(dir))
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return errServiceAllocation
	}
	for _, entry := range entries {
		name, ok := strings.CutSuffix(entry.Name(), ".json")
		if !ok {
			continue
		}
		path, err := x.installPath(filepath.Join(dir, entry.Name()))
		if err != nil {
			return errServiceAllocation
		}
		record, err := inspectJSON(x.workspace, path)
		if err != nil || record["unit"] != name || record["install_root"] != platform.ToContractPath(install) {
			return errServiceAllocation
		}
		bus, _ := record["bus_root"].(string)
		relative, err := x.installPath(bus)
		if err != nil {
			return errServiceAllocation
		}
		unit := serviceUnit{name, filepath.Join(x.tmp, relative), install}
		if !a.units[unit] || !a.ownsUnit(unit) {
			return errServiceAllocation
		}
	}
	return nil
}

func (a *serviceAllocation) cleanup(ctx context.Context) error {
	timeout := 20 * time.Second
	if a.goos == "windows" {
		// Each unit can need a state query and a removal command.
		timeout = 2 * (platform.PowerShellTimeout + 2*time.Second) * time.Duration(len(a.units))
	}
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), timeout)
	defer cancel()
	var err error
	for unit := range a.units {
		if removeErr := a.remove(ctx, unit); removeErr != nil {
			err = errors.Join(err, removeErr)
		} else {
			delete(a.units, unit)
		}
	}
	return err
}

func (a *serviceAllocation) remove(ctx context.Context, unit serviceUnit) error {
	if !a.ownsUnit(unit) {
		return errServiceAllocation
	}
	state, err := a.state(ctx, unit.name)
	// Either no unit was ever registered or an earlier cleanup removed it.
	file, fileErr := a.unitFile(ctx, unit)
	if fileErr != nil {
		return fileErr
	}
	_, statErr := os.Lstat(file)
	if err == nil && state == "absent" && errors.Is(statErr, os.ErrNotExist) {
		return nil
	}
	if statErr != nil && !errors.Is(statErr, os.ErrNotExist) {
		return errors.New("cannot inspect allocated service file")
	}
	if !a.ownsUnit(unit) {
		return errServiceAllocation
	}
	switch a.goos {
	case "linux":
		name := unit.name + ".service"
		_, disableErr := a.systemd(ctx, false, "disable", name)
		if !a.ownsUnit(unit) {
			return errServiceAllocation
		}
		_, stopErr := a.systemd(ctx, false, "stop", name)
		err = errors.Join(disableErr, stopErr)
	case "darwin":
		target := guiDomain() + "/" + unit.name
		if state != "absent" {
			_, disableErr := a.run(ctx, false, nil, "launchctl", "disable", target)
			if !a.ownsUnit(unit) {
				return errServiceAllocation
			}
			_, stopErr := a.run(ctx, false, nil, "launchctl", "bootout", target)
			err = errors.Join(disableErr, stopErr)
		}
	case "windows":
		if state == "absent" {
			break
		}
		_, err = a.scheduler(ctx, false, unit.name, `
$t = Get-ScheduledTask -TaskPath '\' -TaskName $env:AGENT_BUS_TASK_NAME
Disable-ScheduledTask -InputObject $t | Out-Null
if ($t.State -in @('Running', 'Queued')) {
    Stop-ScheduledTask -InputObject $t
    do {
        Start-Sleep -Milliseconds 100
        $t = Get-ScheduledTask -TaskPath '\' -TaskName $env:AGENT_BUS_TASK_NAME
    } while ($t.State -in @('Running', 'Queued'))
}
Unregister-ScheduledTask -InputObject $t -Confirm:$false`)
	}
	if err != nil {
		if a.goos == "windows" {
			return fmt.Errorf("cannot remove allocated service unit: %w", err)
		}
		return errors.New("cannot remove allocated service unit")
	}
	if !a.ownsUnit(unit) {
		return errServiceAllocation
	}
	if a.goos == "windows" {
		root, openErr := os.OpenRoot(unit.install)
		if openErr != nil {
			return errors.New("cannot open allocated install root")
		}
		defer root.Close()
		err = root.Remove(filepath.Join("units", filepath.Base(file)))
	} else {
		err = os.Remove(file)
	}
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return errors.New("cannot remove allocated service file")
	}
	if a.goos == "linux" {
		if !a.ownsUnit(unit) {
			return errServiceAllocation
		}
		if _, err := a.systemd(ctx, false, "daemon-reload"); err != nil {
			return errors.New("cannot reload service manager after cleanup")
		}
	}
	return nil
}

func (s *serviceRun) unitFile(ctx context.Context, unit serviceUnit) (string, error) {
	switch s.goos {
	case "linux":
		raw, err := s.systemd(ctx, true, "show-environment")
		if err == nil {
			config, home := property(raw, "XDG_CONFIG_HOME"), property(raw, "HOME")
			if config == "" && filepath.IsAbs(home) {
				config = filepath.Join(home, ".config")
			}
			if filepath.IsAbs(config) {
				return filepath.Join(config, "systemd", "user", unit.name+".service"), nil
			}
		}
	case "darwin":
		if current, err := user.Current(); err == nil && filepath.IsAbs(current.HomeDir) {
			return filepath.Join(current.HomeDir, "Library", "LaunchAgents", unit.name+".plist"), nil
		}
	case "windows":
		return filepath.Join(unit.install, "units", unit.name+".xml"), nil
	}
	return "", errors.New("cannot locate allocated service file")
}

func property(raw []byte, key string) string {
	for line := range strings.SplitSeq(string(raw), "\n") {
		if value, ok := strings.CutPrefix(strings.TrimSpace(line), key+"="); ok {
			return value
		}
	}
	return ""
}

func (s *serviceRun) state(ctx context.Context, name string) (string, error) {
	switch s.goos {
	case "linux":
		raw, err := s.systemd(ctx, true, "show", "-p", "LoadState,ActiveState,SubState", name+".service")
		if property(raw, "LoadState") == "not-found" {
			return "absent", nil
		}
		if err == nil {
			if property(raw, "SubState") == "auto-restart" {
				return "activating", nil
			}
			switch state := property(raw, "ActiveState"); state {
			case "active", "inactive", "activating", "failed":
				return state, nil
			}
			return "unknown", nil
		}
	case "darwin":
		raw, err := s.run(ctx, true, nil, "launchctl", "print", guiDomain()+"/"+name)
		var exit *exec.ExitError
		if errors.As(err, &exit) && (exit.ExitCode() == 113 || exit.ExitCode() == 3) {
			return "absent", nil
		}
		if err == nil {
			pid := strings.TrimSpace(property(raw, "pid "))
			state := strings.TrimSpace(property(raw, "state "))
			if parsed, err := strconv.Atoi(pid); err == nil && parsed > 0 && state == "running" {
				return "active", nil
			}
			lastExit := strings.TrimSpace(property(raw, "last exit code "))
			if pid == "" {
				if code, err := strconv.Atoi(lastExit); err == nil && code != 0 {
					return "activating", nil
				}
				if state != "" && (lastExit == "" || lastExit == "0" || lastExit == "(never exited)") {
					return "inactive", nil
				}
			}
			return "unknown", nil
		}
	case "windows":
		raw, err := s.scheduler(ctx, true, name, `
$t = Get-ScheduledTask -TaskPath '\' | Where-Object { $_.TaskName -eq $env:AGENT_BUS_TASK_NAME }
if ($null -eq $t) { 'absent' } else { [string]$t.State }`)
		if err == nil {
			switch strings.TrimSpace(string(raw)) {
			case "absent":
				return "absent", nil
			case "Running":
				return "active", nil
			case "Queued":
				return "activating", nil
			case "Ready", "Disabled":
				return "inactive", nil
			default:
				return "unknown", nil
			}
		}
	}
	return "", errors.New("cannot inspect service manager state")
}

func handleUnitInspect(ctx context.Context, x *executor, step model.Step, _ []byte, _ string) error {
	var args struct {
		Root        string
		InstallRoot string `json:"install_root"`
		Expect      struct {
			Record     json.RawMessage
			State      string
			FileSHA256 string `json:"file_sha256"`
		}
	}
	a := x.service
	if a == nil || json.Unmarshal(step.Harness.Args, &args) != nil {
		return errServiceAllocation
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	bus, err := x.servicePath(args.Root)
	if err != nil {
		return err
	}
	install, err := x.servicePath(args.InstallRoot)
	if err != nil {
		return err
	}
	unit := a.allocatedUnit(bus, install)
	if !a.ownsUnit(unit) {
		return errServiceAllocation
	}
	recordPath, err := x.workspacePath(filepath.Join(install, "units", unit.name+".json"))
	if err != nil {
		return errServiceAllocation
	}
	record, err := inspectJSON(x.workspace, recordPath)
	if err != nil {
		return err
	}
	if args.Expect.Record != nil {
		if record == nil {
			return errors.New("service unit record absent")
		}
		if err := inspectMembers(args.Expect.Record, record); err != nil {
			return err
		}
	}
	state, err := a.state(ctx, unit.name)
	if err != nil {
		return err
	}
	// A stopped LaunchAgent is unloaded, while its registration stays in place.
	unloaded := a.goos == "darwin" && state == "absent" && args.Expect.State == "inactive" &&
		record["unit"] == unit.name && record["manager"] == "launchd"
	if args.Expect.State != "" && args.Expect.State != state && !unloaded {
		return errors.New("service unit state did not match")
	}
	if args.Expect.FileSHA256 != "" {
		file, err := a.unitFile(ctx, unit)
		if err != nil {
			return err
		}
		root, err := os.OpenRoot(filepath.Dir(file))
		if err != nil {
			return errors.New("cannot open service unit directory")
		}
		defer root.Close()
		if digest, err := fileSHA256(root, filepath.Base(file)); err != nil || digest != args.Expect.FileSHA256 {
			return errors.New("service unit file digest did not match")
		}
	}
	return nil
}

func (x *executor) servicePath(path string) (string, error) {
	rel, err := x.installPath(path)
	if err != nil {
		return "", errServiceAllocation
	}
	physical, err := filepath.EvalSymlinks(filepath.Join(x.tmp, rel))
	if err != nil {
		return "", errServiceAllocation
	}
	return physical, nil
}
