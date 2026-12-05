package cli

import (
	"context"
	"encoding/json"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/launcher"
	"github.com/kentonium3/agent-bus/internal/platform"
)

func (c *Client) lockLaunch(id string) (string, func(), error) {
	if !contract.ValidLaunchID(id) {
		return "", nil, contract.Refuse(contract.CodeResponseInvalid)
	}
	path, err := c.local.stateFile("launches", id, ".journal", true)
	if err != nil {
		return "", nil, err
	}
	lock, err := c.local.stateFile("launches", id, ".lock", true)
	if err != nil {
		return "", nil, err
	}
	release, err := platform.Lock(lock)
	if err != nil {
		return "", nil, err
	}
	return path, func() { _ = release() }, nil
}

type launchTarget struct {
	Account       string `json:"account"`
	SwitchProgram string `json:"switch_program"`
	Endpoint      string `json:"endpoint"`
}

func (p *launchTarget) matches(child launcher.Child) bool {
	return p != nil && p.Endpoint != "" && p.Account == child.Account && p.SwitchProgram == child.SwitchProgram
}

type dispatchEnd struct {
	Outcome    string `json:"outcome"`
	ObservedAt string `json:"observed_at"`
}

type hostedCreate struct {
	Command     string `json:"command_id"`
	Thread      string `json:"thread_id"`
	Environment string `json:"environment_id"`
	Target      string `json:"target_fingerprint"`
	Request     string `json:"request_sha256"`
}

type hostedTurn struct {
	Command string `json:"command_id"`
	Message string `json:"message_id"`
}

var hostedID = &contract.Shape{Kind: contract.String, HasMinLen: true, MinLen: 1}
var launchJournalShape = versioned(object(
	contract.RequiredMember("launch_id", str), contract.RequiredMember("attempt", attemptRef), contract.RequiredMember("hold_epoch", integer),
	contract.RequiredMember("dispatch_end", nullable(object(contract.RequiredMember("outcome", str), contract.RequiredMember("observed_at", str)))),
	optional("target", object(contract.RequiredMember("account", str), contract.RequiredMember("switch_program", str), contract.RequiredMember("endpoint", hostedID))),
	optional("hosted_create", object(contract.RequiredMember("command_id", hostedID), contract.RequiredMember("thread_id", hostedID),
		contract.RequiredMember("environment_id", hostedID), contract.RequiredMember("target_fingerprint", hexDigest), contract.RequiredMember("request_sha256", hexDigest))),
	optional("hosted_turn", object(contract.RequiredMember("command_id", hostedID), contract.RequiredMember("message_id", hostedID))),
))

type launchJournal struct {
	Version    int           `json:"schema_version"`
	ID         string        `json:"launch_id"`
	Attempt    string        `json:"attempt"`
	Epoch      int           `json:"hold_epoch"`
	End        *dispatchEnd  `json:"dispatch_end"`
	Target     *launchTarget `json:"target,omitempty"`
	Hosted     *hostedCreate `json:"hosted_create,omitempty"`
	HostedTurn *hostedTurn   `json:"hosted_turn,omitempty"`
}

func readDispatchJournal(path, id string) (launchJournal, error) {
	var journal launchJournal
	raw, err := platform.ReadOwnerFile(path)
	if err != nil {
		return journal, err
	}
	if bad := contract.Refuse(contract.CodeRecordCorrupt); decodeMachine(raw, launchJournalShape, &journal, bad) != nil || journal.ID != id || journal.Epoch < 0 ||
		journal.Hosted != nil && (journal.Target != nil || journal.End != nil) {
		return launchJournal{}, bad
	}
	if journal.End != nil {
		if _, err := contract.ParseTime(journal.End.ObservedAt); err != nil ||
			journal.End.Outcome != "completed" && journal.End.Outcome != "abandoned" {
			return launchJournal{}, contract.Refuse(contract.CodeRecordCorrupt)
		}
	}
	return journal, nil
}

func (j launchJournal) dispatchEvidence(launch seatLaunch) string {
	if launch.Dispatch == "completed" || launch.Dispatch == "abandoned" {
		return launch.Dispatch
	}
	if j.End != nil {
		return j.End.Outcome
	}
	return "unknown"
}

func observeLaunch(ctx context.Context, child launcher.Child, mode string, view seatView, pin *launchTarget, bus ProvisioningTuple) launcher.Observation {
	if view.Backend != "hosted" && pin.matches(child) {
		result := invokeSeatChild(child, ctx, mode, launcher.ChildInput{
			ID: view.Launch.ID, Seat: view.ID, Machine: view.Machine, Endpoint: pin.Endpoint,
			Origin: bus.Origin, Hat: bus.Hat, TrustRootSHA256: bus.TrustRootSHA256,
		})
		if result.Process == launcher.Alive || result.Process == launcher.Absent {
			return result.Process
		}
	}
	return launcher.Unknown
}

func addSeatEvidence(body map[string]json.RawMessage, view seatView, dispatch string, process launcher.Observation) {
	body["launch_id"], body["hold_epoch"] = jsonValue(view.Launch.ID), jsonValue(view.Epoch)
	body["dispatch"], body["process"] = jsonValue(dispatch), jsonValue(process)
}

func (c *Client) sendSeatReport(ctx context.Context, root string, view seatView, dispatch string, process launcher.Observation) (Reply, error) {
	body := map[string]json.RawMessage{"schema_version": jsonValue(1), "seat": jsonValue(view.ID)}
	addSeatEvidence(body, view, dispatch, process)
	if dispatch == "unknown" {
		delete(body, "dispatch")
	}
	return c.Call(ctx, Request{Operation: "seat.report", Root: root, Body: jsonValue(body)})
}

func (run *writeRun) consentCommand(ctx context.Context, root string, child launcher.Child, id, seat string) string {
	c := run.client
	path, unlock, err := c.lockLaunch(id)
	if err != nil {
		return ""
	}
	defer unlock()
	_, view, err := seatStatus(ctx, c, root, seat)
	if err != nil || view.Launch == nil || view.Launch.ID != id || view.Launch.Dispatch != "completed" || view.Bound != "" || view.Hold || view.hostedClosed() {
		return ""
	}
	journal, _ := readDispatchJournal(path, id)
	if observeLaunch(ctx, child, "--probe", view, journal.Target, run.store.tuple()) != launcher.Alive {
		return ""
	}
	return child.AttachCommand(seat, id, journal.Target.Endpoint)
}

func (run *writeRun) sendStop(ctx context.Context, root string, child launcher.Child) (Reply, error) {
	c, a := run.client, &run.attempt
	var pin struct {
		Seat  string
		ID    string `json:"launch_id"`
		Epoch int    `json:"hold_epoch"`
	}
	if json.Unmarshal(a.Intent.Body, &pin) != nil {
		return Reply{}, contract.Refuse(contract.CodeRecordCorrupt)
	}
	path, unlock, err := c.lockLaunch(pin.ID)
	if err != nil {
		return Reply{}, err
	}
	defer unlock()
	if a.State == "recorded" {
		status, view, err := seatStatus(ctx, c, root, pin.Seat)
		if err != nil || status.Code != contract.CodeOK {
			return seatReplyFor(status, a.Operation), err
		}
		if view.hostedClosed() {
			return Reply{}, contract.Refuse(contract.CodeStateConflict)
		}
		if view.Launch != nil && view.Launch.ID == pin.ID && view.Epoch == pin.Epoch {
			journal, _ := readDispatchJournal(path, pin.ID)
			dispatch := journal.dispatchEvidence(*view.Launch)
			probe := observeLaunch(ctx, child, "--stop", view, journal.Target, run.store.tuple())
			var body map[string]json.RawMessage
			_ = json.Unmarshal(a.Intent.Body, &body)
			addSeatEvidence(body, view, dispatch, probe)
			if err := run.recordIntent(body); err != nil {
				return Reply{}, err
			}
		}
		// The exact report must survive a crash before or during transmission.
		if err := c.record(a, "pending_reconciliation"); err != nil {
			return Reply{}, err
		}
	}
	reply, sent := run.transmit(ctx, run.bearer)
	if reply.Code == contract.CodeOutcomeUnknown && sent {
		return withAttempt(reply, run.cmd, a.Ref, false), nil
	}
	return reply, c.record(a, "settled")
}

func (c *Client) reconcileSeat(ctx context.Context, req Request) (Reply, error) {
	id := req.Query["seat"]
	reply, view, err := seatStatus(ctx, c, req.Root, id)
	if err != nil || view.Launch == nil || view.hostedClosed() || view.State != "uncertain" && view.State != "starting" {
		return reply, err
	}
	cfg, err := c.local.ReadConfig()
	if err != nil {
		return Reply{}, err
	}
	path, unlock, err := c.lockLaunch(view.Launch.ID)
	if err != nil {
		return Reply{}, err
	}
	defer unlock()
	journal, _ := readDispatchJournal(path, view.Launch.ID)
	dispatch := journal.dispatchEvidence(*view.Launch)
	store, err := c.local.loadBearers()
	if err != nil {
		return Reply{}, err
	}
	probe := observeLaunch(ctx, seatChild(cfg), "--probe", view, journal.Target, store.tuple())
	report, reportErr := c.sendSeatReport(ctx, req.Root, view, dispatch, probe)
	reply, current, err := seatStatus(ctx, c, req.Root, id)
	if reportErr != nil || report.Code != contract.CodeOK {
		return seatReplyFor(report, req.Operation), reportErr
	}
	if err == nil && reply.Code == contract.CodeOK && current.Launch != nil && current.Launch.ID == view.Launch.ID &&
		(current.State == "uncertain" || current.State == "starting" && probe == launcher.Unknown) {
		return Reply{}, contract.Refuse(contract.CodeCouldNotCheck)
	}
	return reply, err
}
