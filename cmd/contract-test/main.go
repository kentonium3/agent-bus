package main

import (
	"fmt"
	"io"
	"maps"
	"os"
	"slices"
	"strings"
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
