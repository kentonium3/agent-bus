package install

import (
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
