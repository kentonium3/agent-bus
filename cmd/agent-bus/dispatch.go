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
var readHostedSeats = api.HostedSeatSnapshot
var commandClock interface{ Now() time.Time }
var hostedAttach entryPoint
var hostedMaintain func([]string, io.Writer, io.Writer) int
var hostedPair cli.HostedPairHandler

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
		cli.Handlers{"controller.settings.check": install.SettingsCheck(api.SettingsFacts)},
		cli.GovernanceConvert(convertExport),
	))
}

// convertExport gives the convert command the conversion, which the cli
// package cannot import.
func convertExport(export []byte, root string) (cli.ConvertedExport, error) {
	converted, err := api.ConvertExport(export, root)
	return cli.ConvertedExport{Export: converted.Export, Dropped: converted.Dropped, Differs: converted.Differs, Checked: converted.Checked}, err
}

func hostedSeatSnapshot(ctx context.Context, root, _, _ string) ([]install.HostedSeat, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	rows, err := readHostedSeats(root)
	if err != nil {
		return nil, err
	}
	if rows == nil {
		rows = []install.HostedSeat{}
	}
	return rows, nil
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
		if len(args) >= 2 && args[0] == "hosted" && args[1] == "pair" {
			return cli.HostedPairMain(args, stdin, stdout, hostedPair)
		}
		if hostedAttach != nil && len(args) >= 2 && args[0] == "hosted" && args[1] == "attach" {
			return hostedAttach(args[2:], stdin, stdout, stderr)
		}
		if hostedMaintain != nil && len(args) >= 2 && args[0] == "hosted" && args[1] == "maintain" {
			return hostedMaintain(args[2:], stdout, stderr)
		}
		return cli.MainWithClock(args, stdin, stdout, stderr, handlers, commandClock)
	}
}
