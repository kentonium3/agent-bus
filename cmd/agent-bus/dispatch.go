package main

import (
	"context"
	"io"

	"github.com/kentonium3/agent-bus/internal/api"
	"github.com/kentonium3/agent-bus/internal/cli"
	"github.com/kentonium3/agent-bus/internal/install"
)

func init() {
	commandMain = dispatch(cli.LocalHandlers(
		func() cli.Handler { return install.ControllerConfigure(api.Families()) },
		func(ctx context.Context, root string) error { return api.Run(ctx, api.Config{Root: root}) },
		install.Configure,
		install.ControllerMigrate(api.Migrate),
		install.ControllerRestore(api.Families(), api.Reset),
		install.ControllerCompact(api.Families()),
		install.Handlers(),
	))
}

func dispatch(handlers cli.Handlers) entryPoint {
	return func(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
		return cli.MainWithHandlers(args, stdin, stdout, stderr, handlers)
	}
}
