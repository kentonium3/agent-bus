package install

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"

	"github.com/kentonium3/agent-bus/internal/cli"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
	"github.com/kentonium3/agent-bus/internal/service"
)

// Tests replace the service calls and the notice stream.
var (
	autostartEnable            = service.EnableAutostart
	autostartDisable           = service.DisableAutostart
	autostartNotice  io.Writer = os.Stderr
)

// autostartHandler serves autostart enable and autostart disable. An install
// update or rollback has no autostart step: the unit runs the install's
// current pointer, so it follows every pointer swap unchanged.
func autostartHandler(enable bool) cli.Handler {
	return func(ctx context.Context, options map[string]string, _ io.Reader) (contract.Result, error) {
		rec, changed, err := setAutostart(ctx, options["install-root"], enable)
		if refusal, ok := errors.AsType[*contract.Refusal](err); ok {
			if refusal.Code == contract.CodeUnsupported {
				// The frozen refusal has no member for the tracking issue; the error text names it.
				fmt.Fprintln(autostartNotice, "agent-bus:", err)
			}
			if data, ok := refusal.Data.(map[string]string); ok && data["role"] == "install_root" {
				// The frozen responses take the common refusal data, whose role for a root is "root".
				data["role"] = "root"
			}
		}
		if err != nil {
			return contract.Result{}, err
		}
		code := contract.CodeUnchanged
		if changed {
			code = contract.CodeOK
		}
		return contract.Result{Code: code, Data: map[string]any{"unit": rec}}, nil
	}
}

func setAutostart(ctx context.Context, installRoot string, enable bool) (*service.Record, bool, error) {
	local, err := cli.DefaultLocal()
	if err != nil {
		return nil, false, err
	}
	var env service.Environment
	env.ConfigHome, env.StateHome = local.Homes()
	m, err := controllerManager(runtime.GOOS, nil)
	if err != nil {
		return nil, false, err
	}
	if m.Name() == "task_scheduler" {
		// The service refuses this manager before it reads or writes anything.
		_, err := autostartDisable(ctx, m, "", env)
		return nil, false, err
	}
	if _, err := local.OperatorConfig("agent-bus autostart enable"); enable && err != nil {
		return nil, false, err
	}
	root, err := normalizedInstallRoot(installRoot)
	if err != nil {
		return nil, false, err
	}
	exe := filepath.Join(root, currentPointer, installedBinaryName())
	if _, err := os.Stat(exe); err != nil && enable {
		// A unit for an install that is not there would fail at every boot.
		return nil, false, serviceInstallLocation(root)
	}
	dir, err := platform.OpenPublicationDir(root)
	if err != nil {
		return nil, false, serviceInstallLocation(root)
	}
	defer dir.Close()
	unlock, err := lockInstall(root)
	if err != nil {
		return nil, false, err
	}
	defer unlock()
	if err := dir.Verify(); err != nil {
		return nil, false, serviceInstallLocation(root)
	}
	if enable {
		return autostartEnable(ctx, m, root, exe, env)
	}
	rec, err := autostartDisable(ctx, m, root, env)
	return rec, rec != nil, err
}
