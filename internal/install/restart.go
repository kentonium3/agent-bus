package install

import (
	"runtime"
	"strings"

	"github.com/kentonium3/agent-bus/internal/contract"
)

var restartCommand = func(root string) string {
	const command = "agent-bus controller run --root "
	if !strings.ContainsAny(root, " \t\r\n\"'\\&|;<>$(){}!*`?[]#^%~") {
		return command + root
	}
	if runtime.GOOS == "windows" {
		return command + "'" + strings.ReplaceAll(root, "'", "''") + "'"
	}
	return command + "'" + strings.ReplaceAll(root, "'", "'\\''") + "'"
}

func restartResult(root string) (contract.Code, error) {
	if root == "" {
		return contract.CodeOK, nil
	}
	command := restartCommand(root)
	return contract.CodeRestartRequired, contract.Refuse(contract.CodeRestartRequired).
		WithData(map[string]any{"restart": map[string]string{"command": command}}).WithCommand(command)
}
