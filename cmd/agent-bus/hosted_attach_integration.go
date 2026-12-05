//go:build hostedintegration && (linux || darwin)

package main

import (
	"io"

	"github.com/kentonium3/agent-bus/internal/cli"
)

func init() {
	next := commandMain
	commandMain = func(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
		if len(args) >= 2 && args[0] == "hosted" && args[1] == "attach" {
			return cli.HostedAttachCommand(args[2:], stdin, stdout)
		}
		return next(args, stdin, stdout, stderr)
	}
}
