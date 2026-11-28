package main

import (
	"fmt"
	"io"
	"os"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) != 1 || args[0] != "version" {
		fmt.Fprintln(stderr, "usage: agent-bus version")
		return 2
	}
	fmt.Fprintln(stdout, `{"ok":true,"data":{"version":"0.0.0-dev"}}`)
	return 0
}
