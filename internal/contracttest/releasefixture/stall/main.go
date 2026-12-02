// The stall release pauses at an armed migration or read-only probe.
package main

import (
	"errors"
	"fmt"
	"io"
	"net"
	"net/netip"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/kentonium3/agent-bus/internal/contracttest/releasefixture"
)

func main() {
	os.Exit(run(os.Args[1:]))
}

func run(args []string) int {
	executable, err := releasefixture.Executable()
	if err != nil {
		fmt.Fprintln(os.Stderr, "cannot locate stall release")
		return 1
	}
	dir := filepath.Dir(executable)
	source := dir
	real, err := os.ReadFile(filepath.Join(source, "real-bin"))
	// Staging preserves the release ID but copies only the pinned files.
	// Look for the configuration beside the source copy of this helper.
	for parent := filepath.Dir(dir); errors.Is(err, os.ErrNotExist); parent = filepath.Dir(parent) {
		source = filepath.Join(parent, "release-fixtures", filepath.Base(dir))
		real, err = os.ReadFile(filepath.Join(source, "real-bin"))
		if filepath.Dir(parent) == parent {
			break
		}
	}
	if err != nil || !filepath.IsAbs(string(real)) {
		fmt.Fprintln(os.Stderr, "cannot read stall release configuration")
		return 1
	}
	if slices.Equal(args, []string{"--help"}) || len(args) >= 2 && args[0] == "controller" && args[1] == "migrate" {
		claimed, err := claimArm(dir, source, args)
		if err == nil && claimed != "" {
			err = stall(claimed)
			if err == nil {
				// The harness closed its end without killing us. Do not
				// execute the interrupted command during error cleanup.
				fmt.Fprintln(os.Stderr, "stall release barrier closed")
				return 1
			}
		}
		if err != nil {
			fmt.Fprintln(os.Stderr, "stall release barrier failed")
			return 1
		}
	}
	controllerRun := len(args) >= 2 && args[0] == "controller" && args[1] == "run"
	if runtime.GOOS != "windows" && controllerRun {
		// The controller run record must use the PID tracked by the manager.
		_ = syscall.Exec(string(real), append([]string{string(real)}, args...), os.Environ())
		fmt.Fprintln(os.Stderr, "cannot run real binary")
		return 1
	}
	child := exec.Command(string(real), args...)
	child.Stdin, child.Stdout, child.Stderr = os.Stdin, os.Stdout, os.Stderr
	if err := releasefixture.RunChild(child, controllerRun); err != nil {
		var exit *exec.ExitError
		if errors.As(err, &exit) && exit.ExitCode() >= 0 {
			return exit.ExitCode()
		}
		fmt.Fprintln(os.Stderr, "cannot run real binary")
		return 1
	}
	return 0
}

// Removal claims the one-shot arm even when two invocations read it together.
func claimArm(dir, source string, flags []string) (string, error) {
	for _, candidate := range []string{dir, source} {
		arm := filepath.Join(candidate, "stall.arm")
		mode, err := os.ReadFile(arm)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return "", err
		}
		probe := slices.Contains(flags, "--journal") || slices.Contains(flags, "--plan")
		switch strings.TrimSpace(string(mode)) {
		case "binary_probe":
			if !slices.Equal(flags, []string{"--help"}) {
				return "", nil
			}
		case "probe":
			if !probe {
				return "", nil
			}
		case "migrate":
			if probe || slices.Equal(flags, []string{"--help"}) {
				return "", nil
			}
		default:
			return "", errors.New("invalid stall arm mode")
		}
		if err := os.Remove(arm); errors.Is(err, os.ErrNotExist) {
			return "", nil
		} else if err != nil {
			return "", err
		}
		return candidate, nil
	}
	return "", nil
}

func stall(dir string) error {
	address, err := os.ReadFile(filepath.Join(dir, "stall.addr"))
	if err != nil {
		return err
	}
	endpoint, err := netip.ParseAddrPort(strings.TrimSpace(string(address)))
	if err != nil || !endpoint.Addr().IsLoopback() {
		return errors.New("stall listener must be loopback")
	}
	deadline := time.Now().Add(30 * time.Second)
	conn, err := net.DialTimeout("tcp", endpoint.String(), 5*time.Second)
	if err != nil {
		return err
	}
	defer conn.Close()
	if err := conn.SetDeadline(deadline); err != nil {
		return err
	}
	pid := strconv.Itoa(os.Getpid()) + "\n"
	if _, err := io.WriteString(conn, pid); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(dir, "stall.pid"), []byte(pid), 0600); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(dir, "stall.ready"), nil, 0600); err != nil {
		return err
	}
	// Exit if the harness closes its end during error cleanup.
	_, err = io.Copy(io.Discard, conn)
	return err
}
