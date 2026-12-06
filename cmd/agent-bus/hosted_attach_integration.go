//go:build linux || darwin

package main

import (
	"io"

	"github.com/kentonium3/agent-bus/internal/cli"
	"github.com/kentonium3/agent-bus/internal/install"
)

func init() {
	hostedPair = cli.NativeHostedPair(install.PublishT3Pairing, pairGetMode, pairSetAndFlush)
	if cli.HostedAttachCommand == nil {
		return
	}
	cli.InstallNativeHostedCreate(install.AcquireHostedLaunch, install.LoadT3Pairing)
	cli.InstallHostedAttach()
	cli.InstallHostedPreallow()
	hostedAttach = func(args []string, stdin io.Reader, stdout, _ io.Writer) int {
		return cli.HostedAttachCommand(args, stdin, stdout)
	}
}
