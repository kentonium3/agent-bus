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
		applyOperation:    applyRelease,
		"install.status":  installStatus,
		"install.verify":  verifyInstall,
		rollbackOperation: rollbackRelease,
	}
}

var (
	controllerStartHandler cli.Handler = controllerStart
	controllerStopHandler  cli.Handler = controllerStop
	removeHandler          cli.Handler = removeInstall
	repairHandler          cli.Handler = repairInstall
)
