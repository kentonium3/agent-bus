package install

import (
	"os"
	"path/filepath"
	"runtime"

	"github.com/kentonium3/agent-bus/internal/contract"
)

func restartResult(installRoot, busRoot string) (contract.Code, error) {
	if busRoot == "" {
		return contract.CodeOK, nil
	}
	command := restartCommand(installRoot, busRoot, runtime.GOOS == "windows")
	return contract.CodeRestartRequired, contract.Refuse(contract.CodeRestartRequired).
		WithData(map[string]any{"restart": map[string]string{"command": command}}).WithCommand(nextStepCommand(command))
}

// restartCommand performs only reads so status and verify can use it.
func restartCommand(installRoot, busRoot string, windows bool) string {
	if busRoot == "" {
		return ""
	}
	executable, err := os.Executable()
	if err != nil {
		return ""
	}
	if resolved, err := filepath.EvalSymlinks(executable); err == nil {
		executable = resolved
	}
	if file, err := os.Open(executable); err == nil {
		defer file.Close()
		info, statErr := file.Stat()
		if statErr == nil && info.Mode().IsRegular() {
			digest, err := maintenanceFileHash(file)
			if err == nil {
				dir := filepath.Join(installRoot, "installer", digest[:12])
				if verifyInstaller(dir, info.Size(), digest) {
					executable = filepath.Join(dir, installedBinaryNameFor(windows))
				}
			}
		}
	}
	return controllerStartCommand(executable, installRoot, busRoot, windows)
}
