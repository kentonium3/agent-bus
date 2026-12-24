//go:build linux || darwin

package cli

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
	t3 "github.com/kentonium3/agent-bus/internal/hostedtransport"
	"github.com/kentonium3/agent-bus/internal/platform"
)

var hostedProbe func(context.Context, string, ProvisioningTuple, launchJournal, func(t3.Environment, t3.Credential))
var renewSeat = define("seat.renew", post, operatorBearer, 200, true, "", "")

func HostedMaintain(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("hosted maintain", flag.ContinueOnError)
	flags.SetOutput(stderr)
	root := flags.String("root", "", "controller suite root")
	once := flags.Bool("once", false, "run one maintenance tick")
	if err := flags.Parse(args); err == flag.ErrHelp {
		return 0
	} else if err != nil || *root == "" || flags.NArg() != 0 {
		return contract.ExitCode(contract.CodeUsageInvalid)
	}
	local, err := DefaultLocal()
	if err != nil || ensureDirectory(local.stateDir, "state") != nil {
		return contract.ExitCode(contract.CodeUnsafeLocation)
	}
	unlock, err := platform.LockWithin(filepath.Join(local.stateDir, "hosted-maintain.lock"), false, 0)
	if err != nil {
		fmt.Fprintln(stderr, "hosted maintain could not acquire its local lock")
		return contract.ExitCode(contract.CodeBusy)
	}
	defer unlock()
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	client, interval := NewClient(local, nil), 30*time.Second
	for {
		started := time.Now()
		var exit int
		interval, exit = client.maintainHosted(ctx, *root, stdout, stderr, interval)
		if *once {
			return exit
		}
		select {
		case <-ctx.Done():
			return 0
		case <-time.After(time.Until(started.Add(interval))):
		}
	}
}

func maintainFailureCode(err error) contract.Code {
	if refusal, ok := errors.AsType[*contract.Refusal](err); ok {
		return refusal.Code
	}
	return contract.CodeInternalError
}

func (c *Client) maintainHosted(ctx context.Context, root string, out, stderr io.Writer, interval time.Duration) (time.Duration, int) {
	run, _, err := c.writeTarget(ctx, renewSeat, &root, "", nil)
	if err != nil {
		code := maintainFailureCode(err)
		fmt.Fprintf(stderr, "hosted maintain: controller target failed (%s)\n", code)
		return interval, contract.ExitCode(code)
	}
	if hostedProbe == nil {
		return interval, 0
	}
	dir := filepath.Join(c.local.stateDir, "launches")
	entries, _ := os.ReadDir(dir)
	candidates := make(map[string]map[string]launchJournal)
	for _, entry := range entries {
		launch, ok := strings.CutSuffix(entry.Name(), ".journal")
		if !ok || !contract.ValidLaunchID(launch) {
			continue
		}
		journal, err := readDispatchJournal(filepath.Join(dir, entry.Name()), launch)
		if err != nil || journal.Hosted == nil {
			continue
		}
		attempt, err := c.local.readAttempt(journal.Attempt)
		var intent startIntent
		if err != nil || attempt.Operation != "seat.start" || attempt.Scope.Origin != run.store.Origin ||
			json.Unmarshal(attempt.Intent.Body, &intent) != nil || !slugShape.Pattern.MatchString(intent.Seat) {
			continue
		}
		if candidates[intent.Seat] == nil {
			candidates[intent.Seat] = make(map[string]launchJournal)
		}
		candidates[intent.Seat][launch] = journal
	}
	// next stays zero until a renewal states a cadence: zero is never one,
	// and the longest heartbeat, one hour, is.
	next, exit := time.Duration(0), 0 // Seat-status failures also make --once fail; continuous mode keeps ticking.
	for seat, launches := range candidates {
		probe, cancel := context.WithTimeout(ctx, interval/2)
		reply, view, err := seatStatus(probe, c, root, seat)
		if err != nil || reply.Code != contract.CodeOK {
			code := reply.Code
			if err != nil {
				code = maintainFailureCode(err)
			}
			fmt.Fprintf(stderr, "hosted maintain: seat=%s status failed (%s)\n", seat, code)
			exit = contract.ExitCode(code)
		} else if view.Launch != nil && launches[view.Launch.ID].Hosted != nil {
			decision, cadence := run.maintainLaunch(probe, root, view, launches[view.Launch.ID])
			fmt.Fprintf(out, "seat=%s launch=%s decision=%s\n", seat, view.Launch.ID, decision)
			if cadence > 0 && (next == 0 || cadence < next) {
				next = cadence
			}
		}
		cancel()
	}
	if next == 0 {
		return interval, exit
	}
	return next, exit
}

func (run *writeRun) maintainLaunch(ctx context.Context, root string, view seatView, journal launchJournal) (string, time.Duration) {
	if !view.hosted() || view.Launch.Redeemed == nil || !*view.Launch.Redeemed || (view.State != "ready" && view.State != "paused") {
		return "skipped:seat_state", 0
	}
	decision := "could_not_check"
	hostedProbe(ctx, root, run.store.tuple(), journal, func(env t3.Environment, credential t3.Credential) {
		p, err := env.Lookup(ctx, credential, journal.Hosted.Thread)
		archived, known := p.ArchiveState()
		if hostedThreadGone(err, archived, known) {
			decision = "archived"
			if err != nil {
				decision = "missing"
			}
		} else if err == nil && known {
			decision = ""
		}
	})
	if ctx.Err() != nil {
		return "skipped:could_not_check", 0
	}
	if decision != "" {
		return "skipped:" + decision, 0
	}
	key, err := GenerateSecret()
	if err != nil {
		return "skipped:could_not_check", 0
	}
	run.attempt = attemptRecord{Operation: renewSeat.operation, Key: key, Intent: attemptIntent{Method: post,
		Path: renewSeat.route, Body: jsonValue(map[string]any{"schema_version": 1, "seat": view.ID, "launch_id": journal.ID, "thread_id": journal.Hosted.Thread})}}
	reply, _ := run.transmitWithHook(ctx, run.bearer, nil)
	if reply.Code == contract.CodeOutcomeUnknown && ctx.Err() == nil {
		reply, _ = run.transmitWithHook(ctx, run.bearer, nil)
	}
	if reply.Code != contract.CodeOK {
		return "refused:" + string(reply.Code), 0
	}
	var cadence struct {
		Heartbeat int `json:"heartbeat_seconds"`
	}
	if json.Unmarshal(reply.Data, &cadence) != nil || cadence.Heartbeat < 1 || cadence.Heartbeat > 3600 {
		return "refused:response_invalid", 0
	}
	return "renewed", time.Duration(cadence.Heartbeat) * time.Second
}
