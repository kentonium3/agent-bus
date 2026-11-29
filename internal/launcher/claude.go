package launcher

import (
	"context"
	"os/exec"
	"regexp"
	"strings"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
)

var numericVersion = regexp.MustCompile(`^[0-9]+(\.[0-9]+)*`)

func (ClaudeCode) Name() string          { return "claude_code" }
func (ClaudeCode) VersionFloor() string  { return ClaudeVersionFloor }
func (ClaudeCode) ChannelMethod() string { return ClaudeChannelMethod }

func (provider ClaudeCode) CheckVersion(program string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, program, "--version")
	cmd.WaitDelay = time.Second
	stdout, err := cmd.Output()
	if err == nil && meetsFloor(string(stdout), provider.VersionFloor()) {
		return nil
	}
	return contract.Refuse(contract.CodePrerequisiteMissing).
		WithData(map[string]string{"program": "provider", "minimum": provider.VersionFloor()})
}

func meetsFloor(stdout, floor string) bool {
	line, _, _ := strings.Cut(stdout, "\n")
	for _, token := range strings.Fields(line) {
		if version := numericVersion.FindString(token); version != "" {
			return compareVersion(version, floor) >= 0
		}
	}
	return false
}

func compareVersion(version, floor string) int {
	for version != "" || floor != "" {
		var actual, minimum string
		actual, version, _ = strings.Cut(version, ".")
		minimum, floor, _ = strings.Cut(floor, ".")
		// Compare decimal components without an integer size limit.
		actual = strings.TrimLeft(actual, "0")
		minimum = strings.TrimLeft(minimum, "0")
		if len(actual) != len(minimum) {
			return len(actual) - len(minimum)
		}
		if cmp := strings.Compare(actual, minimum); cmp != 0 {
			return cmp
		}
	}
	return 0
}
