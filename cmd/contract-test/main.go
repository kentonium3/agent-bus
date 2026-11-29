package main

import (
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/kentonium3/agent-bus/internal/contracttest/fakeprovider"
)

type command struct {
	Usage string
	Run   func(args []string, stdout, stderr io.Writer) int
}

var commands = make(map[string]command)

func register(name string, c command) {
	commands[name] = c
}

func main() {
	if strings.TrimSuffix(filepath.Base(os.Args[0]), ".exe") == fakeprovider.ProgramName {
		os.Exit(fakeprovider.Main(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
	}
	os.Exit(dispatch(os.Args[1:], os.Stdout, os.Stderr))
}

func dispatch(args []string, stdout, stderr io.Writer) int {
	if len(args) != 0 {
		if command, ok := commands[args[0]]; ok {
			return command.Run(args[1:], stdout, stderr)
		}
	}
	fmt.Fprintf(stderr, "usage: contract-test {%s}\n", strings.Join(slices.Sorted(maps.Keys(commands)), "|"))
	return 2
}
