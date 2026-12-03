package main

import (
	"context"
	"io"
	"time"

	"github.com/kentonium3/agent-bus/internal/api"
	"github.com/kentonium3/agent-bus/internal/cli"
	"github.com/kentonium3/agent-bus/internal/install"
)

var controllerConfig = func(root string) api.Config { return api.Config{Root: root} }
var commandClock interface{ Now() time.Time }

func init() {
	commandMain = dispatch(cli.LocalHandlers(
		func() cli.Handler { return install.ControllerConfigure(api.Families()) },
		func(ctx context.Context, root string) error { return api.Run(ctx, controllerConfig(root)) },
		install.Configure,
		install.ControllerMigrate(api.Migrate),
		install.ControllerRestore(api.Families(), api.Reset),
		install.ControllerCompact(api.Families()),
		install.Handlers(),
	))
}

func dispatch(handlers cli.Handlers) entryPoint {
	return func(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
		return cli.MainWithClock(args, stdin, stdout, stderr, handlers, commandClock)
	}
}
