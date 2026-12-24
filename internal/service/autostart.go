package service

import (
	"context"
	"crypto/sha256"
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
)

var (
	autostartArgs = []string{"autostart", "run"}
	// Task Scheduler has no autostart unit.
	autostartOS = map[string]string{"systemd": "linux", "launchd": "darwin"}
)

// autostartUnsupported is the Windows refusal. Its text names the issue.
func autostartUnsupported() error {
	return fmt.Errorf("autostart on Windows is agent-bus#254: %w", contract.Refuse(contract.CodeUnsupported))
}

const systemdAutostart = `# Managed by agent-bus autostart enable. Changes are replaced by autostart enable.
[Unit]
Description=agent-bus seat autostart %s
After=network-online.target

[Service]
Type=oneshot
RemainAfterExit=yes
KillMode=process
Environment=%s
Environment=%s
ExecStart=%s "autostart" "run"
UMask=0077

[Install]
WantedBy=default.target
`

const launchdAutostart = `<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
	<key>Label</key><string>%s</string>
	<key>ProgramArguments</key>
	<array><string>%s</string><string>autostart</string><string>run</string></array>
	<key>EnvironmentVariables</key>
	<dict><key>XDG_CONFIG_HOME</key><string>%s</string><key>XDG_STATE_HOME</key><string>%s</string></dict>
	<key>RunAtLoad</key><true/>
	<key>AbandonProcessGroup</key><true/>
	<key>Umask</key><integer>63</integer>
	<key>ProcessType</key><string>Background</string>
	<key>StandardOutPath</key><string>%[5]s</string>
	<key>StandardErrorPath</key><string>%[5]s</string>
</dict>
</plist>
`

func renderAutostart(goos string, u Unit) ([]byte, error) {
	if goos == "windows" {
		return nil, autostartUnsupported()
	}
	if err := u.Check(goos); err != nil {
		return nil, err
	}
	env := u.Environment
	switch goos {
	case "linux":
		exe := quoteSystemd(u.Exe, false)
		if strings.Contains(u.Exe, "$") {
			// As for the controller: keep literal dollars in the path.
			exe = ":" + exe
		}
		// Environment= expands specifiers but not variables.
		return fmt.Appendf(nil, systemdAutostart, Sha12(env.key()),
			quoteSystemd("XDG_CONFIG_HOME="+env.ConfigHome, false), quoteSystemd("XDG_STATE_HOME="+env.StateHome, false), exe), nil
	case "darwin":
		return fmt.Appendf(nil, launchdAutostart, escapeXML(u.Name), escapeXML(u.Exe),
			escapeXML(env.ConfigHome), escapeXML(env.StateHome), escapeXML(u.Log)), nil
	}
	return nil, ErrUnsupportedOS
}

// autostartName is the guarded unit name of the profile's autostart unit.
func autostartName(installRoot string, env Environment) (string, error) {
	prefix, err := ResolvePrefix(installRoot)
	if err != nil {
		return "", err
	}
	return unitName(prefix, KindAutostart, env.key())
}

// LookupAutostart returns the profile's autostart record, or nil when autostart is off.
func LookupAutostart(installRoot string, env Environment) (*Record, error) {
	name, err := autostartName(installRoot, env)
	if err != nil {
		return nil, err
	}
	return ReadRecord(installRoot, name)
}

// setAutostart enables or disables the unit at the manager. It never starts or stops it.
func setAutostart(ctx context.Context, m Manager, verb, name string) error {
	switch m := m.(type) {
	case *systemd:
		return m.action(ctx, verb, name+".service")
	case *launchd:
		return m.action(ctx, verb, m.domain+"/"+name)
	}
	return autostartUnsupported()
}

// EnableAutostart registers the one-shot unit that runs exe with "autostart
// run" for the profile at boot or login. It reports false when the same unit
// was already registered. The caller holds the install lock.
func EnableAutostart(ctx context.Context, m Manager, installRoot, exe string, env Environment) (*Record, bool, error) {
	goos := autostartOS[m.Name()]
	if goos == "" {
		return nil, false, autostartUnsupported()
	}
	if goos == "linux" {
		// A user unit only runs at boot when the account lingers.
		info, err := linger()
		if err != nil {
			return nil, false, err
		}
		if info == nil || !info.Enabled {
			refusal := contract.Refuse(contract.CodeServiceUnavailable).WithData(map[string]string{"manager": "systemd", "reason": "linger"})
			if info != nil {
				refusal.WithCommand(info.Command)
			}
			return nil, false, refusal
		}
	}
	name, err := autostartName(installRoot, env)
	u := Unit{Kind: KindAutostart, Name: name, Exe: exe, InstallRoot: installRoot, Environment: env}
	if goos == "darwin" {
		u.Log = filepath.Join(installRoot, "logs", name+".log")
	}
	var content []byte
	if err == nil {
		content, err = Render(goos, u)
	}
	if err == nil {
		err = m.Available(ctx)
	}
	var r *Record
	if err == nil {
		r, err = ReadRecord(installRoot, name)
	}
	if err != nil {
		return nil, false, err
	}
	digest := fmt.Sprintf("%x", sha256.Sum256(content))
	changed := r == nil || r.ContentSHA256 != digest
	if !changed {
		file, err := VerifyUnitFile(*r)
		changed = err != nil || file == nil
	}
	if changed {
		file, err := m.Register(ctx, u, content)
		if err != nil {
			return nil, false, err
		}
		r = &Record{
			SchemaVersion: 1, Unit: name, Manager: m.Name(), BusRoot: platform.ToContractPath(filepath.Clean(env.ConfigHome)),
			InstallRoot: platform.ToContractPath(installRoot), File: file, Exec: exe, ContentSHA256: digest,
			RegisteredAt: contract.FormatTime(time.Now()), Kind: KindAutostart,
			Argv: [3]string{exe, autostartArgs[0], autostartArgs[1]}, Environment: env,
		}
	}
	if err := setAutostart(ctx, m, "enable", name); err != nil {
		return nil, false, err
	}
	if changed {
		err = WriteRecord(installRoot, *r)
	}
	return r, changed, err
}

// DisableAutostart removes the unit file, its registration and its record,
// and returns the removed record, or nil when autostart was already off. It
// never stops the unit or signals a process, so started seats keep running.
func DisableAutostart(ctx context.Context, m Manager, installRoot string, env Environment) (*Record, error) {
	if autostartOS[m.Name()] == "" {
		return nil, autostartUnsupported()
	}
	r, err := LookupAutostart(installRoot, env)
	if r == nil || err != nil {
		return nil, err
	}
	file, err := VerifyUnitFile(*r)
	if err != nil || r.Manager != m.Name() {
		return nil, errRecord
	}
	if file != nil {
		// systemd can only disable a unit whose file still exists.
		if err = setAutostart(ctx, m, "disable", r.Unit); err == nil {
			err = unlinkUnitFile(ctx, *r, file)
		}
	}
	if system, ok := m.(*systemd); ok && err == nil {
		err = system.action(ctx, "daemon-reload")
	}
	if err != nil {
		return nil, err
	}
	return r, RemoveRecord(installRoot, *r)
}
