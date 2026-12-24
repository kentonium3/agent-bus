package cli

import (
	"context"
	"fmt"
	"io"
	"os/exec"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
)

func init() { seatAttachHandler = seatAttach }

// seatAttach opens the running terminal of a detached seat, on the seat's
// machine (D126, S3). It reads the seat and its launch journal, and runs the
// launch child's attach with the invoking terminal's own streams. It writes
// nothing: no input to the session, no request to the bus and no local
// record, so the launch and its epoch stay as they were. The journal lock is
// released before the terminal opens, so a start or stop is never kept waiting.
func seatAttach(ctx context.Context, opts map[string]string, _ io.Reader) (contract.Result, error) {
	seat := opts["seat"]
	refuse := func(code contract.Code, command string) (contract.Result, error) {
		return contract.Result{}, contract.Refuse(code).WithData(map[string]string{"seat": seat}).WithCommand(command)
	}
	if opts["json"] != "" { // The terminal owns the output.
		return refuse(contract.CodeUsageInvalid, "agent-bus seat attach --seat "+seat)
	}
	local, err := DefaultLocal()
	if err != nil {
		return contract.Result{}, err
	}
	c := NewClient(local, nil)
	status, view, err := seatStatus(ctx, c, "", seat)
	if err != nil {
		return contract.Result{}, err
	}
	if status.Code != contract.CodeOK {
		return contract.Result{}, enrollRefusal(status, "")
	}
	if view.Backend != "terminal" {
		return refuse(contract.CodeUnsupported, "")
	}
	cfg, err := local.ReadConfig()
	if err != nil {
		return contract.Result{}, err
	}
	stdin, stdout, stderr := attendedHandles()
	if cfg.Machine != view.Machine {
		fmt.Fprintf(stderr, "agent-bus: seat %s runs on %s; attach to it there.\n", seat, view.Machine)
		return refuse(contract.CodeStateConflict, "agent-bus seat attach --seat "+seat)
	}
	if view.Launch == nil || view.State == "vacant" {
		return refuse(contract.CodeStateConflict, "agent-bus start --seat "+seat)
	}
	journal := launchJournal{}
	path, unlock, err := c.lockLaunchWithin(view.Launch.ID, time.Second)
	if err == nil {
		journal, err = readDispatchJournal(path, view.Launch.ID)
		unlock()
	}
	if target := journal.Target; err != nil || target == nil || target.attended() || target.Endpoint == "" {
		return refuse(contract.CodeStateConflict, "agent-bus seat status --seat "+seat)
	}
	program, argv := seatChild(cfg).AttachArgv(seat, view.Launch.ID, journal.Target.Endpoint)
	cmd := exec.CommandContext(ctx, program, argv...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = stdin, stdout, stderr
	if cmd.Run() != nil { // The target is gone, or is not this seat's.
		return refuse(contract.CodeStateConflict, "agent-bus start --seat "+seat)
	}
	return contract.Result{Code: contract.CodeOK, Data: map[string]string{"seat": seat, "machine": view.Machine}}, nil
}
