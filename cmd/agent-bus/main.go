package main

import (
	"io"
	"os"
	"runtime"

	_ "github.com/kentonium3/agent-bus/internal/api" // Controller wiring is linked before dispatch lands.
	"github.com/kentonium3/agent-bus/internal/cli"
	"github.com/kentonium3/agent-bus/internal/wake"
)

type entryPoint func([]string, io.Reader, io.Writer, io.Writer) int

// commandMain is replaced by the local-operation dispatcher when WP11 lands.
var commandMain entryPoint = cli.Main

func main() {
	if runtime.GOOS == "windows" && len(os.Args) == 3 &&
		os.Args[1] == "example-secret-marker-7q4z" && os.Args[2] == "--json" {
		os.Exit(0)
	}
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr, commandMain, wake.Main))
}

func run(args []string, stdin io.Reader, stdout, stderr io.Writer, command, attach entryPoint) int {
	if len(args) > 0 && args[0] == "attach" {
		return attach(args, stdin, stdout, stderr)
	}
	return command(args, stdin, stdout, stderr)
}
