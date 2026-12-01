// The wrapper release simulates a strict-open failure after a real migration.
package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"

	"github.com/kentonium3/agent-bus/internal/contracttest/releasefixture"
)

func main() {
	os.Exit(run(os.Args[1:]))
}

func run(args []string) int {
	if len(args) >= 2 && args[0] == "controller" && args[1] == "migrate" && slices.Contains(args[2:], "--journal") {
		fmt.Fprintln(os.Stderr, "strict-open probe refused by release fixture")
		return 1
	}
	executable, err := releasefixture.Executable()
	if err != nil {
		fmt.Fprintln(os.Stderr, "cannot locate wrapper release")
		return 1
	}
	dir := filepath.Dir(executable)
	real, err := os.ReadFile(filepath.Join(dir, "real-bin"))
	// Staging preserves the release ID but copies only the pinned files.
	// Look for the configuration beside the source copy of this helper.
	for parent := filepath.Dir(dir); errors.Is(err, os.ErrNotExist); parent = filepath.Dir(parent) {
		real, err = os.ReadFile(filepath.Join(parent, "release-fixtures", filepath.Base(dir), "real-bin"))
		if filepath.Dir(parent) == parent {
			break
		}
	}
	if err != nil || !filepath.IsAbs(string(real)) {
		fmt.Fprintln(os.Stderr, "cannot read wrapper release configuration")
		return 1
	}
	child := exec.Command(string(real), args...)
	child.Stdin, child.Stdout, child.Stderr = os.Stdin, os.Stdout, os.Stderr
	if err := child.Run(); err != nil {
		var exit *exec.ExitError
		if errors.As(err, &exit) && exit.ExitCode() >= 0 {
			return exit.ExitCode()
		}
		fmt.Fprintln(os.Stderr, "cannot run wrapped binary")
		return 1
	}
	return 0
}
