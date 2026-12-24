package service

import (
	"encoding/binary"
	"encoding/xml"
	"errors"
	"fmt"
	"strings"
	"unicode/utf16"

	"github.com/kentonium3/agent-bus/internal/platform"
)

// ErrUnsupportedOS indicates that no unit format is available for the target.
var ErrUnsupportedOS = errors.New("unsupported service unit OS")

// Render returns the unit text for goos without consulting the host OS.
// Windows task text is UTF-8 here. Use EncodeTaskFile when writing it to disk.
func Render(goos string, u Unit) ([]byte, error) {
	if kind, err := ParseKind(string(u.Kind)); err != nil {
		return nil, err
	} else if kind == KindAutostart {
		return renderAutostart(goos, u)
	}
	if err := u.Check(goos); err != nil {
		return nil, err
	}
	switch goos {
	case "linux":
		expandEnvironment := !strings.Contains(u.Exe, "$")
		exe := quoteSystemd(u.Exe, false)
		if !expandEnvironment {
			// Lookup uses the literal path. Disable environment expansion so
			// argv[0] and the bus argument also retain their literal dollars.
			exe = ":" + exe
		}
		return fmt.Appendf(nil, systemdUnit, Sha12(u.BusRoot), exe, quoteSystemd(u.BusRoot, expandEnvironment)), nil
	case "darwin":
		return fmt.Appendf(nil, launchdUnit, escapeXML(u.Name), escapeXML(u.Exe), escapeXML(u.BusRoot), escapeXML(u.Log)), nil
	case "windows":
		hash := Sha12(platform.ContractPathFor(u.BusRoot, true))
		return fmt.Appendf(nil, taskUnit, hash, escapeXML(u.SID), escapeXML(u.Exe), escapeXML(quoteWindowsArg(u.BusRoot))), nil
	default:
		return nil, ErrUnsupportedOS
	}
}

const systemdUnit = `# Managed by agent-bus install. Changes are replaced by controller start.
[Unit]
Description=agent-bus controller %s
StartLimitIntervalSec=300
StartLimitBurst=5

[Service]
Type=simple
ExecStart=%s "controller" "run" "--root" %s
Restart=on-failure
RestartSec=5
RestartPreventExitStatus=2
UMask=0077

[Install]
WantedBy=default.target
`

var systemdEscapes = strings.NewReplacer("\\", "\\\\", "\"", "\\\"", "%", "%%")

func quoteSystemd(arg string, expandEnvironment bool) string {
	if expandEnvironment {
		arg = strings.ReplaceAll(arg, "$", "$$")
	}
	return `"` + systemdEscapes.Replace(arg) + `"`
}

const launchdUnit = `<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
	<key>Label</key><string>%s</string>
	<key>ProgramArguments</key>
	<array><string>%s</string><string>controller</string><string>run</string><string>--root</string><string>%s</string></array>
	<key>RunAtLoad</key><true/>
	<key>KeepAlive</key><dict><key>SuccessfulExit</key><false/></dict>
	<key>ThrottleInterval</key><integer>30</integer>
	<key>Umask</key><integer>63</integer>
	<key>ProcessType</key><string>Background</string>
	<key>StandardOutPath</key><string>%[4]s</string>
	<key>StandardErrorPath</key><string>%[4]s</string>
</dict>
</plist>
`

const taskUnit = `<?xml version="1.0" encoding="UTF-16"?>
<Task version="1.2" xmlns="http://schemas.microsoft.com/windows/2004/02/mit/task">
  <RegistrationInfo><Description>agent-bus controller %s</Description></RegistrationInfo>
  <Triggers><LogonTrigger><Enabled>true</Enabled><UserId>%[2]s</UserId></LogonTrigger></Triggers>
  <Principals><Principal id="Author"><UserId>%[2]s</UserId><LogonType>InteractiveToken</LogonType><RunLevel>LeastPrivilege</RunLevel></Principal></Principals>
  <Settings>
    <MultipleInstancesPolicy>IgnoreNew</MultipleInstancesPolicy>
    <DisallowStartIfOnBatteries>false</DisallowStartIfOnBatteries>
    <StopIfGoingOnBatteries>false</StopIfGoingOnBatteries>
    <ExecutionTimeLimit>PT0S</ExecutionTimeLimit>
    <RestartOnFailure><Interval>PT1M</Interval><Count>5</Count></RestartOnFailure>
    <Enabled>true</Enabled>
  </Settings>
  <Actions Context="Author"><Exec><Command>%[3]s</Command><Arguments>controller run --root %[4]s</Arguments></Exec></Actions>
</Task>
`

func escapeXML(s string) string {
	var b strings.Builder
	// A strings.Builder never returns a write error.
	_ = xml.EscapeText(&b, []byte(s))
	return b.String()
}

// quoteWindowsArg uses the Windows command-line quoting rules on every host.
func quoteWindowsArg(arg string) string {
	wrap := arg == "" || strings.ContainsAny(arg, " \t")
	var b strings.Builder
	if wrap {
		b.WriteByte('"')
	}
	slashes := 0
	for i := 0; i < len(arg); i++ {
		c := arg[i]
		if c == '\\' {
			slashes++
		} else {
			if c == '"' {
				// Double the preceding backslashes and escape the quote.
				b.WriteString(strings.Repeat("\\", slashes+1))
			}
			slashes = 0
		}
		b.WriteByte(c)
	}
	if wrap {
		// Double trailing backslashes before the closing quote.
		b.WriteString(strings.Repeat("\\", slashes))
		b.WriteByte('"')
	}
	return b.String()
}

// EncodeTaskFile converts UTF-8 task text to a UTF-16LE file with a BOM.
func EncodeTaskFile(text []byte) []byte {
	encoded := []byte{0xff, 0xfe}
	for _, word := range utf16.Encode([]rune(string(text))) {
		encoded = binary.LittleEndian.AppendUint16(encoded, word)
	}
	return encoded
}
