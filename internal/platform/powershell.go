package platform

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// PowerShellTimeout bounds an invocation, including cold module loading.
const PowerShellTimeout = 60 * time.Second

// PowerShellPath locates native Windows PowerShell under SystemRoot.
func PowerShellPath(systemRoot string) string {
	return filepath.Join(systemRoot, "System32", "WindowsPowerShell", "v1.0", "powershell.exe")
}

// PowerShellError contains only a process exit code and a fixed diagnostic.
type PowerShellError struct {
	code   int
	reason string
}

func (e *PowerShellError) Error() string {
	return fmt.Sprintf("powershell.exe exit %d (%s)", e.code, e.reason)
}

func (e *PowerShellError) ExitCode() int  { return e.code }
func (e *PowerShellError) Reason() string { return e.reason }

// PowerShellOutput lets os/exec capture a bounded stderr sample on failure.
// Only stdout on success or a redacted diagnostic crosses this boundary.
func PowerShellOutput(ctx context.Context, cmd *exec.Cmd) ([]byte, error) {
	cmd.WaitDelay = 2 * time.Second
	out, err := cmd.Output()
	if err == nil {
		return out, nil
	}
	if ctx.Err() != nil {
		return nil, &PowerShellError{code: -1, reason: "interrupted"}
	}
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		return nil, &PowerShellError{code: exit.ExitCode(), reason: powerShellReason(exit.Stderr)}
	}
	if errors.Is(err, fs.ErrPermission) {
		return nil, &PowerShellError{code: -1, reason: "access_denied"}
	}
	return nil, &PowerShellError{code: -1, reason: "launch_failed"}
}

func powerShellReason(stderr []byte) string {
	message := strings.ToLower(string(stderr))
	switch {
	case strings.Contains(message, "access is denied"),
		strings.Contains(message, "access denied"),
		strings.Contains(message, "permissiondenied"),
		strings.Contains(message, "unauthorizedaccessexception"),
		strings.Contains(message, "0x80070005"),
		strings.Contains(message, "0x80041003"):
		return "access_denied"
	case strings.Contains(message, "couldnotautoloadmatchingmodule"),
		strings.Contains(message, "modules_modulenotfound"),
		strings.Contains(message, "commandnotfoundexception"):
		return "module_load_failed"
	case strings.Contains(message, "cimexception"),
		strings.Contains(message, "0x8004100e"),
		strings.Contains(message, "0x80041010"):
		return "cim_failed"
	default:
		return "command_failed"
	}
}
