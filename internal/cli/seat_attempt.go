package cli

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"slices"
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

func (c *Client) seatWrite(ctx context.Context, w writeCommand) (Reply, error) {
	cmd, _ := commandFor(w.Request.Operation)
	run, cfg, err := c.writeTarget(ctx, cmd, optionalString(w.Request.Root), "", w.Stderr)
	if err != nil {
		return Reply{}, err
	}
	ref, key := w.Options["attempt"], ""
	mode := "new"
	if w.Options["resume"] != "" {
		mode = "resume"
	}
	if ref == "" && w.Request.Operation == "seat.start" && w.Options["seat"] == "" {
		seat, reply, err := c.chooseSeat(ctx, w, mode)
		if err != nil || seat == "" {
			return reply, err
		}
		w.Options["seat"] = seat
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
	child := seatChild(cfg)
	if initial {
		run.attempt = attemptRecord{Version: 1, Ref: ref, Operation: w.Request.Operation, Key: key, Created: contract.FormatTime(c.clock.Now()), Scope: attemptScope{Origin: cfg.Origin}}
		if reply, err := run.prepareSeatWrite(ctx, w, child, mode); err != nil || reply.Code != "" {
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
	// A skipped or unusable preflight can still check the seat or replay a
	// receipt, including one from an older attempt with the same saved body.
	run.checkOnly = !hosted && (proofErr != nil || !proof.Target.matches(child))
	openHosted := hosted && (run.attempt.State == "pending_reconciliation" || run.attempt.Dispatch != nil)
	var onSent func() error
	if !openHosted {
		onSent = func() error { return c.record(&run.attempt, "sent") }
	}
	reply, sent := run.transmitWithHook(ctx, run.bearer, onSent)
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
			if err := c.local.settle(ref, false, false); err != nil {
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
	result, err := run.dispatchSeat(ctx, w.Request.Root, child, reserved, intent.Seat, proof)
	// Stop and status use the launch lock. Neither needs the attempt lock.
	unlock()
	if err != nil || result.Code != "" {
		return result, err
	}
	return run.waitSeat(ctx, w.Request.Root, child, reserved, intent.Seat, initial)
}

func (run *writeRun) prepareSeatWrite(ctx context.Context, w writeCommand, child launcher.Child, mode string) (Reply, error) {
	c := run.client
	seat := w.Options["seat"]
	status, view, err := seatStatus(ctx, c, w.Request.Root, seat)
	if err != nil || status.Code != contract.CodeOK {
		return seatReplyFor(status, w.Request.Operation), err
	}
	body := map[string]json.RawMessage{"schema_version": jsonValue(1), "seat": jsonValue(seat)}
	if w.Request.Operation == "session.stop" {
		if view.Launch == nil {
			return Reply{}, contract.Refuse(contract.CodeNotFound)
		}
		// Pin the launch before a local side effect, even if the command is retried.
		addSeatEvidence(body, view, "unknown", launcher.Unknown)
		return Reply{}, run.recordIntent(body)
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
	if view.State == "vacant" && !view.Hold && view.Workspace != "" {
		target.Endpoint, err = checkStart(ctx, child, run.startChildInput(view, mode))
		if err != nil {
			return Reply{}, err
		}
		if target.Endpoint == "" {
			return Reply{}, launcher.MissingProgram("launch_account", "")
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
	if view.State == "ready" && view.Launch != nil && !view.Hold {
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
	reply.Warnings = slices.DeleteFunc(reply.Warnings, func(code contract.Code) bool { return code == contract.WarnSeatStateChanged })
	fields["current"] = jsonValue(nil)
	reply.Data, reply.Raw, reply.Replayed = jsonValue(fields), nil, false
	return reply
}
