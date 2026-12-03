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
	commandMain = controllerDispatch(install.CheckHostedTarget)
}

func controllerDispatch(check install.HostedTargetCheck) entryPoint {
	return dispatch(cli.LocalHandlers(
		func() cli.Handler {
			return cli.ValidateControllerConfigure(install.ControllerConfigureWithHosted(api.Families(), hostedSeatSnapshot, check))
		},
		func(ctx context.Context, root string) error {
			return api.Run(ctx, withHosted(controllerConfig(root), check))
		},
		install.Configure,
		install.ControllerMigrate(api.Migrate),
		install.ControllerRestore(api.Families(), api.Reset),
		install.ControllerCompact(api.Families()),
		install.Handlers(),
	))
}

func hostedSeatSnapshot(ctx context.Context, root, _, _ string) ([]install.HostedSeat, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	rows, err := api.HostedSeatSnapshot(root)
	if err != nil {
		return nil, err
	}
	seats := make([]install.HostedSeat, 0, len(rows))
	for _, row := range rows {
		seats = append(seats, install.HostedSeat{ID: row.ID, Backend: row.Backend, Live: row.Live,
			DispatchOutstanding: row.Outstanding, ReservationUnresolved: row.Unresolved})
	}
	return seats, nil
}

func hostedControllerConfig(root string, check install.HostedTargetCheck) api.Config {
	return withHosted(api.Config{Root: root}, check)
}

// withHosted layers the hosted admission and status onto a base controller
// config, so the contractclock build's clock wiring is kept.
func withHosted(cfg api.Config, check install.HostedTargetCheck) api.Config {
	root := cfg.Root
	cfg.HostedStatus = install.ReadHostedStatus
	cfg.Hosted = &api.HostedAdmission{
		Acquire: func() (api.HostedFeature, string, func() error, error) {
			record, health, release, err := install.AcquireHostedFeature(root, "", "")
			return api.HostedFeature{Present: record.Version != 0, Enabled: record.Enabled,
				Program: record.Program, Home: record.Home}, health, release, err
		},
		CheckTarget: func(feature api.HostedFeature) error {
			return check(root, feature.Program, feature.Home)
		},
	}
	return cfg
}

func dispatch(handlers cli.Handlers) entryPoint {
	return func(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
		return cli.MainWithClock(args, stdin, stdout, stderr, handlers, commandClock)
	}
}
