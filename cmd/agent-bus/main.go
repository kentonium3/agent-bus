package main

import (
	"io"
	"os"

	_ "github.com/kentonium3/agent-bus/internal/api" // Controller wiring is linked before dispatch lands.
	"github.com/kentonium3/agent-bus/internal/cli"
	"github.com/kentonium3/agent-bus/internal/wake"
)

type entryPoint func([]string, io.Reader, io.Writer, io.Writer) int

// commandMain is replaced by the local-operation dispatcher when WP11 lands.
var commandMain entryPoint = cli.Main
var attachMain entryPoint = wake.Main

// claudeMain is replaced by the dispatch test.
var claudeMain entryPoint = cli.ClaudeMain

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr, commandMain, attachMain))
}

func run(args []string, stdin io.Reader, stdout, stderr io.Writer, command, attach entryPoint) int {
	if len(args) > 0 && args[0] == "launch-child" {
		return cli.LaunchChildMain(args[1:], stdin, stdout, stderr)
	}
	// Everything after `claude` is the provider's, so the registry never parses it.
	if len(args) > 0 && args[0] == "claude" {
		return claudeMain(args[1:], stdin, stdout, stderr)
	}
	if len(args) > 0 && args[0] == "attach" {
		return attach(args, stdin, stdout, stderr)
	}
	return command(args, stdin, stdout, stderr)
}
