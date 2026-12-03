package install

import (
	"context"
	"io"

	"github.com/kentonium3/agent-bus/internal/cli"
	"github.com/kentonium3/agent-bus/internal/contract"
)

const (
	applyOperation    = "install.apply"
	rollbackOperation = "install.rollback"
)

// Dispatch through the variables at call time so later WP init functions can
// supply handlers independently of the command's initialization order.
func Handlers() cli.Handlers {
	return cli.Handlers{
		"controller.start": func(ctx context.Context, opts map[string]string, in io.Reader) (contract.Result, error) {
			return controllerStartHandler(ctx, opts, in)
		},
		"controller.stop": func(ctx context.Context, opts map[string]string, in io.Reader) (contract.Result, error) {
			return controllerStopHandler(ctx, opts, in)
		},
		"install.plan":     planHandler,
		"install.register": registerSuite,
		"install.remove": func(ctx context.Context, opts map[string]string, in io.Reader) (contract.Result, error) {
			approve, approvalSet := opts["approve"]
			_, yes := opts["yes"]
			if approvalSet != yes || approvalSet && !releaseDigestShape.Pattern.MatchString(approve) {
				return contract.Result{}, contract.Refuse(contract.CodeUsageInvalid).
					WithCommand("agent-bus install remove --help")
			}
			return removeHandler(ctx, opts, in)
		},
		"install.repair": func(ctx context.Context, opts map[string]string, in io.Reader) (contract.Result, error) {
			return repairHandler(ctx, opts, in)
		},
		applyOperation: func(ctx context.Context, opts map[string]string, in io.Reader) (contract.Result, error) {
			return applyHandler(ctx, opts, in)
		},
		"install.status": func(ctx context.Context, opts map[string]string, in io.Reader) (contract.Result, error) {
			return statusHandler(ctx, opts, in)
		},
		"install.verify": func(ctx context.Context, opts map[string]string, in io.Reader) (contract.Result, error) {
			return verifyHandler(ctx, opts, in)
		},
		rollbackOperation: func(ctx context.Context, opts map[string]string, in io.Reader) (contract.Result, error) {
			return rollbackHandler(ctx, opts, in)
		},
	}
}

var (
	controllerStartHandler cli.Handler = controllerStart
	controllerStopHandler  cli.Handler = controllerStop
	applyHandler           cli.Handler = installNotBuilt
	statusHandler          cli.Handler = installNotBuilt
	verifyHandler          cli.Handler = installNotBuilt
	rollbackHandler        cli.Handler = installNotBuilt
	removeHandler          cli.Handler = installNotBuilt
	repairHandler          cli.Handler = installNotBuilt
)

func installNotBuilt(context.Context, map[string]string, io.Reader) (contract.Result, error) {
	return contract.Result{}, contract.ErrNotBuilt
}
