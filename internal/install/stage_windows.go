package install

import (
	"os"

	"github.com/kentonium3/agent-bus/internal/platform"
)

func privateReleaseMode(path string, info os.FileInfo, _ os.FileMode) bool {
	return platform.CheckOwnerOnly(path) == nil && platform.MatchOwnerPath(path, info) == nil
}
