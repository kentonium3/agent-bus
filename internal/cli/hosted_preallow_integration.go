//go:build linux || darwin

package cli

import (
	"bytes"
	"path/filepath"
	"strings"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
)

const claudePreallowInstance = "agent-bus-claude-code"

var hostedPreallow bool

var claudeBusRules = []string{
	"Bash(agent-bus hosted attach:*)",
	"Bash(agent-bus session refresh:*)",
	"Bash(agent-bus message read:*)",
	"Bash(agent-bus message ack:*)",
	"Bash(agent-bus message send:*)",
	"Bash(agent-bus message reply:*)",
	"Bash(agent-bus work finish:*)",
}

// InstallHostedPreallow enables selection of the dedicated Claude instance.
func InstallHostedPreallow() { hostedPreallow = true }

var claudePreallowJSON = jsonValue(map[string]any{"permissions": map[string][]string{"allow": claudeBusRules}})

func writeClaudePreallow(local *Local) (string, error) {
	dir, err := filepath.Abs(local.configDir)
	path := filepath.Join(dir, "claude-hosted-settings.json")
	if err != nil || ensureDirectory(dir, "config") != nil || platform.WriteAtomic(path, claudePreallowJSON, 0600) != nil {
		return "", unsafeLocation("config")
	}
	return path, nil
}

func claudePreallowArgs(settings string) string {
	return `--settings "` + strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(settings) + `"`
}

func checkClaudePreallow(path string) error {
	if path == "" {
		return nil
	}
	got, err := platform.ReadOwnerFile(path)
	if err != nil {
		return unsafeLocation("config")
	}
	if !bytes.Equal(got, claudePreallowJSON) {
		return contract.Refuse(contract.CodeResponseInvalid)
	}
	return nil
}
