//go:build linux

// Command overlapcli records the test target's join and read child processes.
package main

import (
	"os"
	"os/exec"
	"syscall"
	"time"

	"github.com/kentonium3/agent-bus/internal/contracttest/run/testdata/bearerpkg/processlog"
)

var target, recordDir string // Set at build time.

func main() {
	os.Exit(run())
}

func run() int {
	args := os.Args[1:]
	var kind, conversation string
	if len(args) >= 2 {
		switch {
		case args[0] == "session" && args[1] == "join":
			kind = "join"
		case args[0] == "message" && args[1] == "read":
			kind = "read"
		}
		for i := 2; i+1 < len(args); i++ {
			if args[i] == "--conversation" {
				conversation = args[i+1]
				break
			}
		}
	}
	binary := processlog.BesideExecutable(target)
	if kind == "" || conversation == "" {
		// Pass through the runner's narrow environment without inspecting it.
		err := syscall.Exec(binary, append([]string{binary}, args...), os.Environ())
		if err != nil {
			return 1
		}
	}
	dir := processlog.BesideExecutable(recordDir)
	armed := processlog.Armed(dir)
	if armed && kind == "join" && processlog.Barrier(dir, conversation) != nil {
		return 1
	}
	child := exec.Command(binary, args...)
	child.Stdin, child.Stdout, child.Stderr = os.Stdin, os.Stdout, os.Stderr
	start := time.Now().UnixNano()
	if child.Start() != nil {
		return 1
	}
	_ = child.Wait()
	end := time.Now().UnixNano()
	if processlog.Append(dir, armed, processlog.Record{
		Kind: kind, Conversation: conversation, PID: child.Process.Pid, Start: start, Exit: end,
	}) != nil {
		return 1
	}
	if status, ok := child.ProcessState.Sys().(syscall.WaitStatus); ok && status.Signaled() {
		return 128 + int(status.Signal())
	}
	return child.ProcessState.ExitCode()
}
