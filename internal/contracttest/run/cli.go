package run

import (
	"bufio"
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/kentonium3/agent-bus/internal/contracttest/clockwire"
	"github.com/kentonium3/agent-bus/internal/contracttest/match"
	"github.com/kentonium3/agent-bus/internal/contracttest/model"
)

type actorDirs struct {
	home, config, state string
}

type cliSelection struct {
	Secondary string `json:"secondary_executable"`
}

func (x *executor) actor(actor string) (actorDirs, error) {
	if actor == "" || actor == "." || !filepath.IsLocal(actor) || strings.ContainsAny(actor, "/\\:") {
		return actorDirs{}, errors.New("invalid actor")
	}
	base := filepath.Join(x.tmp, "actors", actor)
	dirs := actorDirs{filepath.Join(base, "home"), filepath.Join(base, "config"), filepath.Join(base, "state")}
	for _, dir := range []string{dirs.home, dirs.config, dirs.state} {
		if err := x.workspaceMkdir(dir, 0700); err != nil {
			return actorDirs{}, err
		}
	}
	return dirs, nil
}

func (x *executor) command(ctx context.Context, actor string, args []string, extra map[string]string) (*exec.Cmd, error) {
	return x.commandWithBinary(ctx, x.cli, actor, args, extra)
}

// spawnsScheduler identifies steps that can invoke PowerShell on Windows.
// See internal/install/register.go:82-109 and internal/service/record.go:386-390.
func spawnsScheduler(args []string) bool {
	return len(args) >= 2 && (args[0] == "install" ||
		args[0] == "controller" && (args[1] == "start" || args[1] == "stop"))
}

func baseEnv(goos string, args []string, service bool, dirs actorDirs, getenv func(string) string, environ func() []string) []string {
	env := []string{"PATH=" + getenv("PATH"), "HOME=" + dirs.home,
		"XDG_CONFIG_HOME=" + dirs.config, "XDG_STATE_HOME=" + dirs.state}
	if goos != "windows" {
		return env
	}
	scheduler := spawnsScheduler(args)
	if service && scheduler {
		return slices.Concat(environ(), env)
	}
	env = append(env, "SystemRoot="+getenv("SystemRoot"))
	if scheduler {
		if cache := getenv("PSModuleAnalysisCachePath"); cache != "" {
			env = append(env, "PSModuleAnalysisCachePath="+cache)
		}
	}
	return env
}

func (x *executor) commandWithBinary(ctx context.Context, binary, actor string, args []string, extra map[string]string) (*exec.Cmd, error) {
	binary = x.hostedBinary(binary)
	if binary == "" {
		return nil, errors.New("CLI binary required")
	}
	if observed, ok := ctx.Value(launchContextKey{}).(launchContext); ok && observed.actor == actor {
		child := exec.CommandContext(ctx, binary, args...)
		child.Dir, child.Env = observed.launch.Workspace, observed.launch.Env
		child.WaitDelay = 2 * time.Second
		return child, nil
	}
	dirs, err := x.actor(actor)
	if err != nil {
		return nil, err
	}
	env := baseEnv(runtime.GOOS, args, x.service != nil, dirs, os.Getenv, os.Environ)
	for name, value := range extra {
		upper := strings.ToUpper(name)
		if strings.HasPrefix(upper, "AGENT_BUS_") {
			continue
		}
		if x.service != nil {
			switch upper {
			case runtimeVariable:
				if runtime.GOOS == "linux" {
					env = append(env, runtimeVariable+"="+x.service.runtimeDir)
				}
				continue
			case "HOME", "XDG_CONFIG_HOME", "XDG_STATE_HOME", "SYSTEMROOT", "PATH", "TMPDIR", "TMP", "TEMP":
				continue
			}
		}
		env = append(env, name+"="+value)
	}
	if x.service != nil {
		env = append(env, prefixVariable+"="+x.service.prefix)
		// The workspace is created directly under the harness temp directory
		// and resolved to its physical path before running any vector steps.
		temp := filepath.Dir(x.tmp)
		if runtime.GOOS == "windows" {
			env = append(env, "TMP="+temp, "TEMP="+temp)
		} else {
			env = append(env, "TMPDIR="+temp)
		}
	}
	if x.clock.wire != "" && binary == x.cli {
		env = append(env, clockwire.Env+"="+string(x.clock.wire))
		if len(args) > 0 && args[0] == "start" {
			switch x.vectorID {
			case "start-consent-pending", "accept-waiter-exit-deadline":
				// The CLI reaches its deadline while the controller still
				// serves the original pending reservation.
				env = append(env, clockwire.ElapsedEnv+"=1")
			}
		}
	}
	child := exec.CommandContext(ctx, binary, args...)
	child.Dir, child.Env = dirs.home, env
	child.WaitDelay = 2 * time.Second
	if x.service != nil {
		if err := x.service.prepare(x, child, dirs, args); err != nil {
			return nil, err
		}
	}
	return child, nil
}

type signalArgs struct {
	Name         string
	On           string
	AfterSeconds json.RawMessage `json:"after_seconds"`
}

func (x *executor) runCLI(ctx context.Context, step *model.CLIStep, label string) (match.CLIResult, error) {
	return x.runCLIWithBinary(ctx, x.cli, step, label)
}

func (x *executor) runCLIWithBinary(ctx context.Context, binary string, step *model.CLIStep, label string) (match.CLIResult, error) {
	result := match.CLIResult{Exit: -1}
	if len(step.Argv) == 0 || step.Argv[0] != "agent-bus" {
		return result, errors.New("argv[0] is not agent-bus")
	}
	key := scopedLabel(ctx, label)
	if label != "" {
		if err := x.labels.reserve(key); err != nil {
			return result, err
		}
	}
	ctx, cancel := context.WithTimeout(ctx, httpTimeout)
	defer cancel()
	child, err := x.commandWithBinary(ctx, binary, step.Actor, step.Argv[1:], step.Env)
	if err != nil {
		return result, err
	}
	var stdout, stderr bytes.Buffer
	child.Stdout, child.Stderr = &stdout, &stderr
	if step.StdinText != nil {
		child.Stdin = strings.NewReader(*step.StdinText)
	}
	if step.StdinHold {
		reader, writer, err := os.Pipe()
		if err != nil {
			return result, errors.New("cannot open stdin pipe")
		}
		defer writer.Close()
		defer reader.Close()
		child.Stdin = reader
		if step.StdinText != nil {
			// A pipe whose write end remains open also supports a text prefix.
			go func() { _, _ = writer.WriteString(*step.StdinText) }()
		}
	}
	if step.StdoutClosed {
		reader, writer, err := os.Pipe()
		if err != nil {
			return result, errors.New("cannot open stdout pipe")
		}
		reader.Close()
		defer writer.Close()
		child.Stdout = writer
	}

	var signal syscall.Signal
	var delay time.Duration
	var replyCursor *relayReply
	if len(step.Signal) > 0 && string(step.Signal) != "null" {
		var args signalArgs
		if json.Unmarshal(step.Signal, &args) != nil ||
			(args.On != "" && args.On != "relay_reply") || (args.On != "" && args.AfterSeconds != nil) {
			return result, errors.New("invalid CLI signal")
		}
		switch args.Name {
		case "SIGINT":
			signal = syscall.SIGINT
		case "SIGTERM":
			signal = syscall.SIGTERM
		case "SIGKILL":
			signal = syscall.SIGKILL
		default:
			return result, errors.New("unknown CLI signal")
		}
		if args.On == "relay_reply" {
			replyCursor = x.relayState().replyCursor()
		} else if args.AfterSeconds != nil {
			var after float64
			if json.Unmarshal(args.AfterSeconds, &after) != nil {
				return result, errors.New("invalid CLI signal")
			}
			delay, err = seconds(after)
			if err != nil || delay < 0 {
				return result, errors.New("invalid CLI signal delay")
			}
		}
	}
	start := time.Now()
	if err := child.Start(); err != nil {
		return result, errors.New("cannot start CLI")
	}
	var sent chan bool
	var timer *time.Timer
	var childDone chan struct{}
	if replyCursor != nil {
		childDone = make(chan struct{})
		sent = make(chan bool, 1)
		go func() {
			for event := replyCursor; ; event = event.next {
				select {
				case <-event.ready:
					if event.ownedBy(child.Process.Pid) {
						sent <- child.Process.Signal(signal) == nil
						return
					}
				case <-childDone:
					sent <- false
					return
				case <-ctx.Done():
					sent <- false
					return
				}
			}
		}()
	} else if signal != 0 {
		sent = make(chan bool, 1)
		timer = time.AfterFunc(delay, func() { sent <- child.Process.Signal(signal) == nil })
	}
	waitErr := child.Wait()
	result.Exit = child.ProcessState.ExitCode()
	signalDelivered := timer != nil && !timer.Stop() && <-sent
	if childDone != nil {
		close(childDone)
		signalDelivered = <-sent
	}
	if errors.Is(ctx.Err(), context.DeadlineExceeded) {
		return result, errors.New("timeout")
	}
	if ctx.Err() != nil {
		return result, errors.New("execution canceled")
	}
	var exit *exec.ExitError
	if waitErr != nil && !errors.As(waitErr, &exit) {
		return result, errors.New("cannot collect CLI result")
	}
	if signal != 0 && !signalDelivered {
		return result, errors.New("requested CLI signal was not delivered")
	}
	if signalDelivered {
		status, ok := child.ProcessState.Sys().(syscall.WaitStatus)
		result.Killed = ok && status.Signaled() && status.Signal() == signal
	}
	result.Elapsed = time.Since(start)
	result.Stdout, result.Stderr = stdout.Bytes(), stderr.Bytes()
	result.StdoutClosed = step.StdoutClosed
	if label != "" {
		x.labels.capture(key, result.Stderr)
	}
	return result, nil
}

func (event *relayReply) ownedBy(pid int) bool {
	if runtime.GOOS != "linux" {
		return false
	}
	local, localOK := event.remote.(*net.TCPAddr) // The child's end of the connection.
	remote, remoteOK := event.local.(*net.TCPAddr)
	if !localOK || !remoteOK {
		return false
	}
	inode := relaySocketInode("/proc/net/tcp", local, remote, false)
	if inode == "" {
		inode = relaySocketInode("/proc/net/tcp6", local, remote, true)
	}
	if inode == "" {
		return false
	}
	fdDir := filepath.Join("/proc", strconv.Itoa(pid), "fd")
	fds, err := os.ReadDir(fdDir)
	if err != nil {
		return false
	}
	socket := "socket:[" + inode + "]"
	for _, fd := range fds {
		if target, err := os.Readlink(filepath.Join(fdDir, fd.Name())); err == nil && target == socket {
			return true
		}
	}
	return false
}

func relaySocketInode(path string, local, remote *net.TCPAddr, ipv6 bool) string {
	localAddr, remoteAddr := procTCPEndpoint(local, ipv6), procTCPEndpoint(remote, ipv6)
	if localAddr == "" || remoteAddr == "" {
		return ""
	}
	table, err := os.Open(path)
	if err != nil {
		return ""
	}
	defer table.Close()
	scanner := bufio.NewScanner(table)
	for scanner.Scan() {
		fields := strings.Fields(scanner.Text())
		if len(fields) > 9 && fields[1] == localAddr && fields[2] == remoteAddr && fields[9] != "0" {
			return fields[9]
		}
	}
	return ""
}

// Linux exposes the address as native-endian 32-bit words and the port in hex.
func procTCPEndpoint(addr *net.TCPAddr, ipv6 bool) string {
	ip := addr.IP.To4()
	if ipv6 {
		ip = addr.IP.To16()
	}
	if ip == nil {
		return ""
	}
	var endpoint []byte
	for len(ip) > 0 {
		endpoint = fmt.Appendf(endpoint, "%08X", binary.NativeEndian.Uint32(ip[:4]))
		ip = ip[4:]
	}
	return string(fmt.Appendf(endpoint, ":%04X", addr.Port))
}

func (x *executor) assertStderr(ctx context.Context, label string, names []string) error {
	if !labelPattern.MatchString(label) {
		return errors.New("stderr_assert: invalid step label")
	}
	data, ok := x.labels.lookup(scopedLabel(ctx, label))
	if !ok {
		return fmt.Errorf("stderr_assert: unresolved step label %q", label)
	}
	if len(names) == 0 {
		return errors.New("stderr_assert: not_contains_vars is required")
	}
	values, err := x.vars.texts(names)
	if err != nil {
		return err
	}
	if err := match.StderrNotContains(data, values); err != nil {
		// Matcher's pointer contains only the forbidden needle index.
		if mismatch, ok := err.(match.Mismatch); ok {
			index := strings.TrimPrefix(mismatch.Pointer, "/stderr_not_contains/")
			return fmt.Errorf("stderr_assert: step %q stderr contains not_contains_vars[%s]", label, index)
		}
		return fmt.Errorf("stderr_assert: step %q stderr contains a forbidden value", label)
	}
	return nil
}
