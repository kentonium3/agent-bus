package cli

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/launcher"
	"github.com/kentonium3/agent-bus/internal/platform"
)

type dispatchJournal struct {
	ID    string `json:"launch_id"`
	State string `json:"state"`
}

type startProof struct {
	Epoch  int
	Proof  string
	Target launchTarget
}

// The boot a terminal launch is journalled under. Tests substitute an unreadable one.
var bootID = launcher.BootID

// noBootIdentity refuses a terminal start where the boot cannot be read: its
// completed journal could not name the boot, as the journal schema requires.
func noBootIdentity(seat string) error {
	return contract.Refuse(contract.CodeCouldNotCheck).WithData(map[string]string{"seat": seat}).WithCommand("agent-bus seat status --seat " + seat)
}

// The request schema requires a digest even when no terminal proof is made.
var hostedStartDigest = sha256Hex(nil)
var hostedCreateHook func(context.Context, *writeRun, string, startIntent, seatLaunch) Reply

type startIntent struct {
	Seat, Mode string
	Digest     string `json:"launch_proof_sha256"`
}

func (run *writeRun) startChildInput(view seatView, mode string) launcher.ChildInput {
	tuple := run.store.tuple()
	return launcher.ChildInput{Seat: view.ID, Machine: view.Machine, Workspace: view.Workspace, Mode: mode,
		Origin: tuple.Origin, Hat: tuple.Hat, TrustRootSHA256: tuple.TrustRootSHA256,
		Title: launcher.SeatTitle(view.Project, view.Role, view.Machine, view.ID)}
}

// seatWrite runs a start or stop. A resume that the decision chose and that
// the server refuses is settled in one place (refusedResume).
func (c *Client) seatWrite(ctx context.Context, w writeCommand) (Reply, error) {
	reply, err := c.seatAttempt(ctx, w)
	if _, decided := w.Options[decidedOption]; err == nil && decided && w.Options["resume"] != "" && reply.Status == "refused" {
		return c.refusedResume(ctx, w, reply)
	}
	return reply, err
}

func (c *Client) seatAttempt(ctx context.Context, w writeCommand) (Reply, error) {
	cmd, _ := commandFor(w.Request.Operation)
	run, cfg, err := c.writeTarget(ctx, cmd, optionalString(w.Request.Root), "", w.Stderr)
	if err != nil {
		return Reply{}, err
	}
	ref, key := w.Options["attempt"], ""
	if w.dispatched != nil {
		defer func() { *w.dispatched = run.attempt.Dispatch != nil }()
	}
	child := seatChild(cfg)
	var planned *seatView // The seat as the start decision read it.
	if ref == "" && w.Request.Operation == "seat.start" {
		if w.Options["seat"] == "" {
			flag := "" // A plain start decides its own mode.
			for _, mode := range []string{"new", "resume"} {
				if w.Options[mode] != "" {
					flag = " --" + mode
				}
			}
			seat, reply, err := c.chooseSeat(ctx, w, flag)
			if err != nil || seat == "" {
				return reply, err
			}
			w.Options["seat"] = seat
		}
		var reply Reply
		if planned, reply, err = c.planStart(ctx, w, child, run.store.tuple()); err != nil || reply.Code != "" {
			return reply, err
		}
	}
	mode := "new"
	if w.Options["resume"] != "" {
		mode = "resume"
	}
	if ref == "" {
		key, err = w.key(cmd)
		if err != nil {
			return Reply{}, err
		}
		ref = sha256Hex([]byte(w.Request.Operation + "\x00" + cfg.Origin + "\x00" + w.Options["seat"] + "\x00" + key))[:16]
	}
	if !attemptRef.Pattern.MatchString(ref) || w.Options["discard"] != "" {
		return Reply{}, usage(cmd)
	}
	if _, err := c.local.stateFile("attempts", ref, ".json", true); err != nil {
		return Reply{}, err
	}
	// A supplied retry key can reuse this reference after a choice refusal.
	// Keep its lock stable so queued invocations all serialize on one file.
	unlock, err := c.local.lockAttempt(ref, false)
	if err != nil {
		return Reply{}, err
	}
	unlock = sync.OnceFunc(unlock)
	defer unlock()
	a, err := c.local.readAttempt(ref)
	initial := errors.Is(err, os.ErrNotExist) && key != ""
	if initial {
		run.attempt = attemptRecord{Version: 1, Ref: ref, Operation: w.Request.Operation, Key: key, Created: contract.FormatTime(c.clock.Now()), Scope: attemptScope{Origin: cfg.Origin}}
		run.attempt.Local.Decided = optionalString(w.Options[decidedOption])
		if reply, err := run.prepareSeatWrite(ctx, w, child, mode, planned); err != nil || reply.Code != "" {
			return reply, err
		}
	} else if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			err = usage(cmd)
		}
		return Reply{}, err
	} else {
		if a.Operation != w.Request.Operation || a.Scope.Origin != cfg.Origin {
			return Reply{}, contract.Refuse(contract.CodeInsecureEndpoint)
		}
		// Confirm the saved record on disk before it is sent again (AD-3).
		if err := c.local.confirmAttempt(ref); err != nil {
			return Reply{}, err
		}
		run.attempt = a
		if _, decided := w.Options[decidedOption]; decided {
			// A retry is settled against the identity it saved, never one read again.
			w.Options[decidedOption] = ""
			if a.Local.Decided != nil {
				w.Options[decidedOption] = *a.Local.Decided
			}
		}
	}
	if w.Request.Operation == "session.stop" {
		return run.sendStop(ctx, w.Request.Root, child)
	}
	var intent startIntent
	if json.Unmarshal(run.attempt.Intent.Body, &intent) != nil || intent.Seat == "" {
		return Reply{}, contract.Refuse(contract.CodeRecordCorrupt)
	}
	if key != "" && intent.Mode != mode {
		return Reply{}, contract.Refuse(contract.CodeRetryKeyReused)
	}
	var proof startProof
	var proofErr error
	hosted := intent.Digest == hostedStartDigest
	if !hosted {
		proof, proofErr = c.readStartProof(ref, intent.Digest)
	}
	attendedTarget := proofErr == nil && proof.Target.attended()
	attended := attendedTarget && run.attempt.Dispatch == nil
	// An attended attempt that settled or dispatched only replays its receipt:
	// it has launched once, so it reserves and dispatches nothing again. A
	// settled attempt whose proof cannot be read may be one, so it does the same.
	settled := run.attempt.State == "settled"
	replayOnly := attendedTarget && (settled || run.attempt.Dispatch != nil) || !hosted && proofErr != nil && settled
	if attended && !initial && !replayOnly {
		// This retry can still reserve or dispatch, so it passes the first try's checks.
		if err := attendedTerminal(w, "agent-bus "+cmd.path()+" --attempt "+ref); err != nil {
			return Reply{}, err
		}
		status, view, err := seatStatus(ctx, c, w.Request.Root, intent.Seat)
		if err != nil || status.Code != contract.CodeOK {
			return seatReplyFor(status, w.Request.Operation), err
		}
		if err := attendedMachine(w, cfg.Machine, view); err != nil {
			return Reply{}, err
		}
	}
	// A skipped or unusable preflight can still check the seat or replay a
	// receipt, including one from an older attempt with the same saved body.
	run.checkOnly = !hosted && (proofErr != nil || !proof.Target.matches(child) || replayOnly)
	openHosted := hosted && (run.attempt.State == "pending_reconciliation" || run.attempt.Dispatch != nil)
	var onSent func() error
	if !openHosted && !replayOnly { // A receipt-only replay never changes its settled record.
		onSent = func() error { return c.record(&run.attempt, "sent") }
	}
	reply, sent := run.transmitWithHook(ctx, run.bearer, onSent)
	if !sent && !initial { // Nothing reached the bus, so the attempt stays as it was.
		return withAttempt(reply, cmd, ref, false), nil
	}
	if replayOnly {
		// Every write to the attempt, and every dispatch, lies below this
		// return, so no reply can change a settled record or launch from it.
		if _, owned := ownedReservation(reply); owned || reply.Code == contract.CodeBusy || reply.Code == contract.CodeOutcomeUnknown {
			return withAttempt(reply, cmd, ref, false), nil
		}
		return settledStartReply(reply, false), nil
	}
	if reply.Code == contract.CodeOutcomeUnknown && sent {
		if !openHosted {
			_ = c.record(&run.attempt, "unknown")
		}
		return withAttempt(reply, cmd, ref, false), nil
	}
	reserved, owned := ownedReservation(reply)
	if hosted && (intent.Mode == "new" || intent.Mode == "resume") && owned && hostedCreateHook != nil {
		if err := c.record(&run.attempt, "pending_reconciliation"); err != nil {
			return Reply{}, err
		}
		return hostedCreateHook(ctx, &run, w.Request.Root, intent, reserved), nil
	}
	if openHosted {
		if hostedCreateHook != nil && reply.Code == contract.CodeOK && reply.Replayed {
			return settledStartReply(reply, false), c.record(&run.attempt, "settled")
		}
		return withAttempt(localReply(run.attempt.Operation, contract.Refuse(contract.CodeStateConflict)), cmd, ref, false), nil
	}
	if hosted && owned && reply.Code == contract.CodeBusy {
		// A retained hosted receipt can still be replayed without dispatching.
		return withAttempt(reply, cmd, ref, false), nil
	}
	if !owned || hosted {
		if initial && reply.Code == contract.CodeChoiceRequired {
			// A definitive choice refusal did not reserve a launch. Retire
			// its local intent before a different start can create an attempt.
			var proofFile string
			if !hosted {
				proofFile, err = c.local.stateFile("start-proofs", ref, ".proof", false)
				if err != nil {
					return Reply{}, err
				}
			}
			if err := c.local.settle(ref, false); err != nil {
				return Reply{}, err
			}
			if proofFile != "" && unlinkAttempt(proofFile) != nil {
				return Reply{}, unsafeLocation("attempts")
			}
			return reply, nil
		}
		if key == "" && reply.Code == contract.CodeBusy && reserved.ID != "" {
			reply = withAttempt(reply, cmd, ref, false)
			if hosted {
				// The sent attempt remains retryable without hosted dispatch evidence.
				return reply, nil
			}
			return reply, c.record(&run.attempt, "pending_reconciliation")
		}
		reply = settledStartReply(reply, false)
		return reply, c.record(&run.attempt, "settled")
	}
	if proofErr != nil && run.attempt.Dispatch == nil {
		return Reply{}, proofErr
	}
	if attended {
		return run.attendSeat(ctx, w, intent.Seat, reserved, proof, unlock)
	}
	result, err := run.dispatchSeat(ctx, w.Request.Root, child, reserved, intent.Seat, proof)
	// Stop and status use the launch lock. Neither needs the attempt lock.
	unlock()
	if err != nil || result.Code != "" {
		return result, err
	}
	if w.auto != nil { // Autostart returns after the dispatch and never waits for readiness.
		w.auto.dispatching = true
		if d := run.attempt.Dispatch; d != nil && d.State == "dispatched" {
			w.auto.started = intent.Mode
		}
		return Reply{Operation: w.Request.Operation, Code: contract.CodeOK}, nil
	}
	return run.waitSeat(ctx, w.Request.Root, child, reserved, intent.Seat, initial)
}

func (run *writeRun) prepareSeatWrite(ctx context.Context, w writeCommand, child launcher.Child, mode string, planned *seatView) (Reply, error) {
	c := run.client
	seat := w.Options["seat"]
	var view seatView
	if planned != nil {
		view = *planned
	} else {
		status, read, err := seatStatus(ctx, c, w.Request.Root, seat)
		if err != nil || status.Code != contract.CodeOK {
			return seatReplyFor(status, w.Request.Operation), err
		}
		view = read
	}
	var err error
	body := map[string]json.RawMessage{"schema_version": jsonValue(1), "seat": jsonValue(seat)}
	if w.Request.Operation == "session.stop" {
		// A stale pin is refused as stale even when the seat is already vacant.
		if err := pinMismatch(w, view); err != nil {
			return Reply{}, err
		}
		if view.Launch == nil {
			return Reply{}, contract.Refuse(contract.CodeNotFound)
		}
		// Pin the launch before a local side effect, even if the command is retried.
		dispatch, process := "unknown", launcher.Unknown
		if proof := w.Options[witnessedOption]; proof != "" { // The caller saw the exit: send that, proven, with no probe.
			dispatch, process, body["launch_proof"] = "completed", launcher.Absent, jsonValue(proof)
		} else {
			// No one saw the provider exit, so the stop names the binding it was
			// decided on. The server refuses it once the binding has changed.
			bound, decided := w.Options[boundOption]
			if !decided {
				bound = view.Bound
			}
			var expected *string
			if bound != "" {
				expected = &bound
			}
			body["bound_session"] = jsonValue(expected)
			if w.Options[absentOption] != "" {
				// Only start's own stop is a restart release (D121): the server
				// leaves a live bound session away. It ends no provider.
				dispatch, process, body["release"] = "completed", launcher.Absent, jsonValue("restart")
			}
		}
		addSeatEvidence(body, view, dispatch, process)
		if dispatch == "unknown" {
			return Reply{}, run.recordIntent(body)
		}
		// Complete evidence is first written ready to send. Were it "recorded",
		// a retry after an interruption would terminate the provider locally.
		a := &run.attempt
		a.Intent = attemptIntent{post, run.cmd.route, jsonValue(body)}
		if a.Digest, err = contract.IntentSHA256(a.Operation, a.Intent.Body); err != nil {
			return Reply{}, err
		}
		return Reply{}, c.record(a, "pending_reconciliation")
	}
	if pinned := w.Options["epoch"]; pinned != "" { // The server refuses a start whose pins have moved (C-4).
		epoch, _ := strconv.Atoi(pinned)
		body["hold_epoch"] = jsonValue(epoch)
		if pin := w.Options["launch"]; pin != "" { // Absent once this command released that launch.
			body["launch_id"] = jsonValue(pin)
		}
	}
	if view.Backend == "hosted" {
		body["mode"], body["launch_proof_sha256"] = jsonValue(mode), jsonValue(hostedStartDigest)
		if err := run.recordIntent(body); err != nil || view.State != "vacant" || view.Hold {
			return Reply{}, err
		}
		if platform.WriteAtomic(c.local.predecessor(run.attempt.Ref), jsonValue(view.Epoch), 0600) != nil {
			return Reply{}, unsafeLocation("attempts")
		}
		return Reply{}, nil
	}
	target := launchTarget{Account: child.Account, SwitchProgram: child.SwitchProgram}
	if view.Backend == "attended" {
		// The provider runs as the invoking user, so the checks run here too.
		target = launchTarget{Backend: "attended"}
		cfg, err := c.local.ReadConfig()
		if err != nil {
			return Reply{}, err
		}
		if _, err := exec.LookPath(cfg.ProviderProgram); err != nil {
			return Reply{}, launcher.MissingProgram("provider", "")
		}
		if view.Workspace != "" && !launcher.CheckWorkspace(view.Workspace) {
			return Reply{}, contract.Refuse(contract.CodeUnsafeLocation).WithData(map[string]string{"role": "workspace", "path": view.Workspace})
		}
		input := run.startChildInput(view, mode)
		input.Conversation = view.Conversation
		if _, _, err := (&launchAccount{c.local, cfg}).attended(input); err != nil { // Refused here, before anything is reserved.
			return Reply{}, err
		}
	} else if view.State == "vacant" && !view.Hold && view.Workspace != "" {
		target.Endpoint, err = checkStart(ctx, c.local, child, run.startChildInput(view, mode))
		// Only a decided resume follows a disposition; an explicit one keeps its refusal.
		if refusal, refused := errors.AsType[*contract.Refusal](err); refused && refusal.Code == contract.CodeStateConflict && mode == "resume" && run.attempt.Local.Decided != nil {
			return run.askDisposition(ctx, body, err)
		}
		if err != nil {
			return Reply{}, err
		}
		if target.Endpoint == "" {
			return Reply{}, launcher.MissingProgram("launch_account", "")
		}
		if bootID() == "" { // Refused here, before anything is reserved.
			return Reply{}, noBootIdentity(seat)
		}
	}
	proof, err := GenerateSecret()
	if err != nil {
		return Reply{}, err
	}
	path, err := c.local.stateFile("start-proofs", run.attempt.Ref, ".proof", true)
	if err != nil {
		return Reply{}, err
	}
	if err := platform.WriteAtomic(path, jsonValue(startProof{view.Epoch, proof, target}), 0600); err != nil {
		return Reply{}, unsafeLocation("attempts")
	}
	body["mode"], body["launch_proof_sha256"] = jsonValue(mode), jsonValue(sha256Hex([]byte(proof)))
	// A starting launch reports busy without a probe. Waiting on its local
	// dispatch lock would serialize a competitor behind that dispatch.
	if view.State == "ready" && view.Launch != nil && !view.Hold && view.Backend != "attended" {
		path, unlock, err := c.lockLaunch(view.Launch.ID)
		if err != nil {
			return Reply{}, err
		}
		journal, _ := readDispatchJournal(path, view.Launch.ID)
		_, probe := observeLaunch(ctx, child, "--probe", view, journal, w.Request.Root, run.store.tuple())
		unlock()
		body["probe"] = jsonValue(map[string]any{"launch_id": view.Launch.ID, "hold_epoch": view.Epoch,
			"outcome": probe, "observed_at": contract.FormatTime(c.clock.Now())})
	}
	return Reply{}, run.recordIntent(body)
}

// askDisposition runs when the launch profile cannot resume, which is also
// what a re-registered base looks like (D121, AD-7). The server answers
// first, by a check-only start: it reserves no launch and records no local
// attempt. A refusal of the resume is the reply, and refusedResume settles it.
// The local refusal stands only when the server would resume: it then offers
// the start itself as a choice, or its answer is not known.
func (run *writeRun) askDisposition(ctx context.Context, body map[string]json.RawMessage, local error) (Reply, error) {
	body["mode"], body["launch_proof_sha256"] = jsonValue("resume"), jsonValue(hostedStartDigest)
	run.attempt.Intent, run.checkOnly = attemptIntent{post, run.cmd.route, jsonValue(body)}, true
	reply, _ := run.transmitWithHook(ctx, run.bearer, nil)
	var offered struct{ Choices []struct{ Command string } }
	_ = json.Unmarshal(reply.Data, &offered)
	proceeds := slices.ContainsFunc(offered.Choices, func(c struct{ Command string }) bool { return strings.HasPrefix(c.Command, "agent-bus start --seat ") })
	if reply.Status != "refused" || reply.Code == contract.CodeChoiceRequired && proceeds {
		return Reply{}, local
	}
	return reply, nil
}

func ownedReservation(reply Reply) (seatLaunch, bool) {
	var data struct {
		Seat   json.RawMessage
		Launch seatLaunch
		Own    bool `json:"own_reservation"`
	}
	if json.Unmarshal(reply.Data, &data) != nil || !contract.ValidLaunchID(data.Launch.ID) {
		return seatLaunch{}, false
	}
	var view seatView
	owned := reply.Code == contract.CodeBusy && data.Own ||
		reply.Code == contract.CodeOK && !reply.Replayed && json.Unmarshal(data.Seat, &view) == nil && view.State == "starting"
	return data.Launch, owned
}

func (c *Client) readStartProof(ref, digest string) (startProof, error) {
	proofFile, err := c.local.stateFile("start-proofs", ref, ".proof", false)
	if err != nil {
		return startProof{}, err
	}
	raw, err := platform.ReadOwnerFile(proofFile)
	var proof startProof
	if err != nil || json.Unmarshal(raw, &proof) != nil || sha256Hex([]byte(proof.Proof)) != digest {
		return startProof{}, contract.Refuse(contract.CodeRecordCorrupt)
	}
	return proof, nil
}

func (run *writeRun) dispatchSeat(ctx context.Context, root string, child launcher.Child, launch seatLaunch, seat string, proof startProof) (Reply, error) {
	c, a := run.client, &run.attempt
	path, unlock, err := c.lockLaunch(launch.ID)
	if err != nil {
		return Reply{}, err
	}
	defer unlock()
	status, view, err := seatStatus(ctx, c, root, seat)
	if err != nil || status.Code != contract.CodeOK {
		if a.Dispatch != nil {
			return Reply{}, nil
		}
		return seatReplyFor(status, a.Operation), err
	}
	if view.Backend == "hosted" {
		return Reply{}, nil
	}
	if a.Dispatch != nil {
		return Reply{}, nil
	}
	switch dispatchFence(view, launch.ID, proof.Epoch) {
	case contract.CodeOperatorStopped:
		refusal := contract.Refuse(contract.CodeOperatorStopped).WithData(map[string]string{"seat": view.ID}).
			WithCommand("agent-bus seat pause --seat " + view.ID + " --release")
		reply := localReply(a.Operation, refusal)
		reply.Raw = contract.RefusalEnvelope(a.Operation, refusal, a.Ref)
		return reply, nil
	case contract.CodeStateConflict:
		// Resolve the original receipt before deciding what a replacement means.
		return Reply{}, nil
	}
	if _, err := platform.ReadOwnerFile(path); !errors.Is(err, os.ErrNotExist) {
		// Any existing journal is a dispatch fence, including an interrupted write path.
		return Reply{}, nil
	}
	if !proof.Target.matches(child) {
		return Reply{}, launcher.MissingProgram("launch_account", "")
	}
	boot := bootID() // Read before the dispatch, so no completed journal lacks it.
	if boot == "" {
		return Reply{}, noBootIdentity(seat)
	}
	journal := launchJournal{Version: 1, ID: launch.ID, Attempt: a.Ref, Epoch: proof.Epoch, Target: &proof.Target}
	if err := platform.WriteAtomic(path, jsonValue(journal), 0600); err != nil {
		return Reply{}, err
	}
	a.Dispatch = &dispatchJournal{launch.ID, "dispatching"}
	if err := c.record(a, a.State); err != nil {
		return Reply{}, err
	}
	published("dispatching")
	input := run.startChildInput(view, launch.Mode)
	input.ID, input.Conversation, input.Proof, input.Endpoint = launch.ID, launch.Conversation, proof.Proof, proof.Target.Endpoint
	result := invokeSeatChild(child, ctx, "--dispatch", input)
	published("spawned")
	dispatch := result.Dispatch
	if dispatch != "completed" && dispatch != "abandoned" {
		return Reply{}, nil
	}
	journal.End = &dispatchEnd{dispatch, contract.FormatTime(c.clock.Now())}
	if dispatch == "completed" {
		journal.BootID, journal.Consent = boot, result.Consent
	}
	if err := platform.WriteAtomic(path, jsonValue(journal), 0600); err != nil {
		return Reply{}, err
	}
	if dispatch == "completed" {
		a.Dispatch.State = "dispatched"
		if err := c.record(a, a.State); err != nil {
			return Reply{}, err
		}
	}
	_, probe := observeLaunch(ctx, child, "--probe", view, journal, root, run.store.tuple())
	// A concurrent join or operator action can settle the original receipt
	// even when this report fails. The waiter resolves that receipt.
	_, _ = c.sendSeatReport(ctx, root, view, dispatch, probe)
	return Reply{}, nil
}

// attendSeat runs the provider in the invoking terminal (AD-2). The launch
// lock covers the fence, the launch material and the outstanding journal. It
// is released before the provider starts, so probes and stops never wait on
// a running provider.
func (run *writeRun) attendSeat(ctx context.Context, w writeCommand, seat string, launch seatLaunch, proof startProof, unlockAttempt func()) (Reply, error) {
	c, a, root := run.client, &run.attempt, w.Request.Root
	path, unlock, err := c.lockLaunch(launch.ID)
	if err != nil {
		return Reply{}, err
	}
	unlock = sync.OnceFunc(unlock)
	defer unlock()
	status, view, err := seatStatus(ctx, c, root, seat)
	if err != nil || status.Code != contract.CodeOK {
		return seatReplyFor(status, a.Operation), err
	}
	_, journalErr := platform.ReadOwnerFile(path)
	if dispatchFence(view, launch.ID, proof.Epoch) != contract.CodeOK || !errors.Is(journalErr, os.ErrNotExist) {
		return Reply{}, contract.Refuse(contract.CodeStateConflict).WithCommand("agent-bus seat status --seat " + view.ID)
	}
	journal := launchJournal{Version: 1, ID: launch.ID, Attempt: a.Ref, Epoch: proof.Epoch, Target: &proof.Target}
	if err := platform.WriteAtomic(path, jsonValue(journal), 0600); err != nil {
		return Reply{}, err
	}
	a.Dispatch = &dispatchJournal{launch.ID, "dispatching"}
	if err := c.record(a, a.State); err != nil {
		return Reply{}, err
	}
	input := run.startChildInput(view, launch.Mode)
	input.ID, input.Conversation, input.Proof = launch.ID, launch.Conversation, proof.Proof
	var spec launcher.Launch
	cfg, err := c.local.ReadConfig()
	if err == nil {
		spec, err = (&launchAccount{c.local, cfg}).attendedLaunch(input)
	}
	unlock()
	var provider *launcher.Foreground
	if err == nil {
		fmt.Fprintf(w.Stderr, "agent-bus: seat %s is reserved as launch %s. Confirm the dev-channels prompt if the provider shows it.\n", view.ID, launch.ID)
		stdin, stdout, stderr := attendedHandles()
		if provider, err = launcher.StartForeground(spec, stdin, stdout, stderr); provider == nil {
			err = launcher.MissingProgram("provider", "")
		} else if err != nil { // It started, could not be identified, and was ended.
			err = contract.Refuse(contract.CodeCouldNotCheck).WithData(map[string]string{"seat": seat}).WithCommand("agent-bus start --seat " + seat)
		}
	}
	publish := func() error {
		_, unlock, err := c.lockLaunch(launch.ID)
		if err != nil {
			return err
		}
		defer unlock()
		return writeAttendedJournal(path, jsonValue(journal), 0600)
	}
	// The completed journal names the provider, not this launcher, so the
	// evidence outlives the launcher. Nothing is reported before it is durable.
	journal.End = &dispatchEnd{"completed", contract.FormatTime(c.clock.Now())}
	process := launcher.Alive
	if err == nil {
		journal.PID, journal.ProcessStart, journal.BootID = provider.Identity.PID, provider.Identity.Start, provider.Identity.Boot
		if err = publish(); err != nil {
			provider.Abort() // No durable record names it, so it must not keep running.
		}
	}
	if err != nil {
		journal.End.Outcome, process = "abandoned", launcher.Absent
		journal.PID, journal.ProcessStart, journal.BootID = 0, "", ""
		_ = publish()
	} else {
		a.Dispatch.State = "dispatched"
	}
	_ = c.record(a, a.State)
	unlockAttempt()
	_, _ = c.sendSeatReport(ctx, root, view, journal.End.Outcome, process)
	if err != nil {
		return Reply{}, err
	}
	provider.Wait()
	// A witnessed exit takes the pinned stop, even under a current lease. An
	// interrupt reached the provider too; it must not cancel the stop.
	ctx = context.WithoutCancel(ctx)
	stop := writeCommand{Request: Request{Operation: "session.stop", Root: root}, Stderr: w.Stderr,
		Options: map[string]string{"seat": seat, "launch": launch.ID, "epoch": strconv.Itoa(view.Epoch), witnessedOption: proof.Proof}}
	stopped, err := c.seatWrite(ctx, stop)
	if refusal, refused := errors.AsType[*contract.Refusal](err); refused && refusal.Code == contract.CodeStateConflict || err == nil && stopped.Code == contract.CodeStateConflict {
		// If this launch is gone, someone released it. A replacement is not ours to touch.
		if status, current, statusErr := seatStatus(ctx, c, root, seat); statusErr == nil && status.Code == contract.CodeOK && (current.Launch == nil || current.Launch.ID != launch.ID) {
			err, stopped = nil, Reply{Code: contract.CodeOK}
		}
	}
	if err != nil || stopped.Code != contract.CodeOK {
		return seatReplyFor(stopped, a.Operation), err
	}
	// Plain output is one result line (C-3); an attended start has no JSON form.
	return Reply{Operation: a.Operation, Code: contract.CodeOK}, run.recordSeatSettlement()
}

// The strict write fails where durability cannot be confirmed, so the provider
// is ended rather than left without a durable record. Tests fail it outright.
var writeAttendedJournal = platform.WriteAtomicStrict

func (run *writeRun) waitSeat(ctx context.Context, root string, child launcher.Child, launch seatLaunch, seat string, initial bool) (Reply, error) {
	for {
		reply, received := run.transmitWithHook(ctx, run.bearer, nil)
		if !received || reply.Code == contract.CodeOutcomeUnknown {
			return withAttempt(localReply(run.cmd.operation, contract.Refuse(contract.CodeOutcomeUnknown)), run.cmd, run.attempt.Ref, false), nil
		}
		if reply.Code != contract.CodeBusy {
			settled := settledStartReply(reply, initial)
			if reply.Replayed && (settled.Code == contract.CodeOK || settled.Code == contract.CodeStateConflict) {
				return settled, run.recordSeatSettlement()
			}
			return settled, nil
		}
		if !run.client.clock.Now().Before(launch.Deadline) {
			if command := run.consentCommand(ctx, root, child, launch.ID, seat); command != "" {
				return Reply{}, startChoices(seat, choice("Operator answers the provider's channel consent prompt in the launched terminal", command), seatChoice{2, "Wait", nil, "agent"})
			}
			return withAttempt(reply, run.cmd, run.attempt.Ref, false), nil
		}
		select {
		case <-ctx.Done():
		case <-time.After(125 * time.Millisecond):
		}
	}
}

func (run *writeRun) recordSeatSettlement() error {
	c, ref := run.client, run.attempt.Ref
	// Another invocation can acquire the attempt lock while this one polls.
	unlock, err := c.local.lockAttempt(ref, false)
	if err != nil {
		return err
	}
	defer unlock()
	a, err := c.local.readAttempt(ref)
	if err != nil || a.State == "settled" {
		return err
	}
	return c.record(&a, "settled")
}

func settledStartReply(reply Reply, showCurrent bool) Reply {
	if reply.Code != contract.CodeOK {
		return reply
	}
	var data struct {
		seatData
		Current *seatView
	}
	if json.Unmarshal(reply.Data, &data) != nil || data.Seat.State != "starting" || !reply.Replayed {
		return localReply("seat.start", contract.Refuse(contract.CodeResponseInvalid))
	}
	// Recovery keeps the historical receipt. A fresh waiter shows its own confirmed launch.
	current := data.Current
	if !showCurrent || current == nil || current.ID != data.Seat.ID || current.Launch == nil ||
		current.Launch.ID != data.Launch.ID || current.State != "ready" && current.State != "paused" {
		return reply
	}
	var fields, currentFields map[string]json.RawMessage
	_ = json.Unmarshal(reply.Data, &fields)
	_ = json.Unmarshal(fields["current"], &currentFields)
	fields["seat"], fields["launch"] = fields["current"], currentFields["reservation"]
	reply.Warnings = slices.DeleteFunc(reply.Warnings, func(w Warning) bool { return w.Code == contract.WarnSeatStateChanged })
	fields["current"] = jsonValue(nil)
	reply.Data, reply.Raw, reply.Replayed = jsonValue(fields), nil, false
	return reply
}
