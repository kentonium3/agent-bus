package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/launcher"
	"github.com/kentonium3/agent-bus/internal/platform"
)

func (c *Client) lockLaunch(id string) (string, func(), error) {
	return c.lockLaunchWithin(id, -1)
}

func (c *Client) lockLaunchWithin(id string, wait time.Duration) (string, func(), error) {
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
	release, err := platform.LockWithin(lock, false, wait)
	if err != nil {
		return "", nil, err
	}
	return path, func() { _ = release() }, nil
}

// A terminal target names the dispatch account and tmux endpoint. The
// attended target is the invoking terminal and has neither.
type launchTarget struct {
	Account       string `json:"account"`
	SwitchProgram string `json:"switch_program"`
	Endpoint      string `json:"endpoint"`
	Backend       string `json:"backend,omitempty"`
}

func (p launchTarget) MarshalJSON() ([]byte, error) {
	if p.Backend == "attended" {
		return json.Marshal(map[string]string{"backend": p.Backend})
	}
	type terminal launchTarget
	return json.Marshal(terminal(p))
}

func (p *launchTarget) attended() bool { return p != nil && p.Backend == "attended" }

// The journal schema closes these two shapes: nothing between them is a target.
var terminalTargetShape = object(contract.RequiredMember("account", str), contract.RequiredMember("switch_program", str), contract.RequiredMember("endpoint", hostedID))
var attendedTargetShape = object(contract.RequiredMember("backend", &contract.Shape{Kind: contract.String, Enum: []string{"attended"}}))

func closedTarget(raw []byte) bool {
	var journal struct{ Target json.RawMessage }
	if _ = json.Unmarshal(raw, &journal); journal.Target == nil {
		return true // A journal from before targets were recorded.
	}
	_, terminal := contract.Decode(journal.Target, terminalTargetShape)
	_, attended := contract.Decode(journal.Target, attendedTargetShape)
	return terminal == nil || attended == nil
}

func (p *launchTarget) matches(child launcher.Child) bool {
	return p.attended() || p != nil && p.Endpoint != "" && p.Account == child.Account && p.SwitchProgram == child.SwitchProgram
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
var launchTargetShape = object(optional("account", str), optional("switch_program", str), optional("endpoint", hostedID), optional("backend", str))
var launchJournalShape = versioned(object(
	contract.RequiredMember("launch_id", str), contract.RequiredMember("attempt", attemptRef), contract.RequiredMember("hold_epoch", integer),
	contract.RequiredMember("dispatch_end", nullable(object(contract.RequiredMember("outcome", str), contract.RequiredMember("observed_at", str)))),
	optional("target", launchTargetShape), optional("pid", integer), optional("process_start", hostedID), optional("boot_id", hostedID),
	optional("hosted_create", object(contract.RequiredMember("command_id", hostedID), contract.RequiredMember("thread_id", hostedID),
		contract.RequiredMember("environment_id", hostedID), contract.RequiredMember("target_fingerprint", hexDigest), contract.RequiredMember("request_sha256", hexDigest))),
	optional("hosted_turn", object(contract.RequiredMember("command_id", hostedID), contract.RequiredMember("message_id", hostedID))),
	optional("consent", &contract.Shape{Kind: contract.String, Enum: []string{string(launcher.ConsentConfirmed), string(launcher.ConsentNotSeen)}}),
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
	// The provider's identity after a completed dispatch; terminal journals record the boot only.
	PID          int    `json:"pid,omitempty"`
	ProcessStart string `json:"process_start,omitempty"`
	BootID       string `json:"boot_id,omitempty"`
	// The detached prompt's outcome; journals from before it was recorded have none.
	Consent launcher.Consent `json:"consent,omitempty"`
}

func readDispatchJournal(path, id string) (launchJournal, error) {
	var journal launchJournal
	raw, err := platform.ReadOwnerFile(path)
	if err != nil {
		return journal, err
	}
	if bad := contract.Refuse(contract.CodeRecordCorrupt); decodeMachine(raw, launchJournalShape, &journal, bad) != nil || journal.ID != id || journal.Epoch < 0 ||
		journal.Hosted != nil && (journal.Target != nil || journal.End != nil) || !closedTarget(raw) {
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

// Tests substitute a denied probe, which no unprivileged fixture can produce.
var probeProvider = launcher.ProcessIdentity.Probe

var hostedEvidenceHook func(context.Context, string, ProvisioningTuple, launchJournal, bool, bool) (string, launcher.Observation)

func observeLaunch(ctx context.Context, child launcher.Child, mode string, view seatView, journal launchJournal, root string, bus ProvisioningTuple) (string, launcher.Observation) {
	if view.Backend == "hosted" && hostedEvidenceHook != nil {
		redeemed := view.Launch.Redeemed != nil && *view.Launch.Redeemed
		return hostedEvidenceHook(ctx, root, bus, journal, mode == "--stop", redeemed)
	}
	dispatch, pin := journal.dispatchEvidence(*view.Launch), journal.Target
	if pin.attended() {
		// The journal identifies the provider itself, so this needs no launcher.
		// A journal without an identity (outstanding, or written before the
		// upgrade) probes as unknown and never releases the launch.
		identity := launcher.ProcessIdentity{PID: journal.PID, Start: journal.ProcessStart, Boot: journal.BootID}
		if mode == "--stop" {
			return dispatch, identity.Stop()
		}
		return dispatch, probeProvider(identity)
	}
	if launcher.Rebooted(journal.BootID) {
		return dispatch, launcher.Absent // A detached provider cannot outlive its boot.
	}
	if view.Backend != "hosted" && pin.matches(child) {
		result := invokeSeatChild(child, ctx, mode, launcher.ChildInput{
			ID: view.Launch.ID, Seat: view.ID, Machine: view.Machine, Endpoint: pin.Endpoint,
			Origin: bus.Origin, Hat: bus.Hat, TrustRootSHA256: bus.TrustRootSHA256,
		})
		if result.Process == launcher.Alive || result.Process == launcher.Absent {
			return dispatch, result.Process
		}
	}
	return dispatch, launcher.Unknown
}

// Limit the tagged path's wait for a concurrent create on this home.
func (c *Client) lockEvidence(ctx context.Context, id string) (string, func(), error) {
	if deadline, ok := ctx.Deadline(); ok && hostedEvidenceHook != nil {
		return c.lockLaunchWithin(id, max(0, min(time.Second, time.Until(deadline))))
	}
	return c.lockLaunch(id)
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
	if err != nil || view.Launch == nil || view.Launch.ID != id || view.Launch.Dispatch != "completed" || view.Bound != "" || view.Hold || view.hosted() {
		return ""
	}
	journal, _ := readDispatchJournal(path, id)
	if _, process := observeLaunch(ctx, child, "--probe", view, journal, root, run.store.tuple()); process != launcher.Alive || journal.Target.attended() ||
		journal.Consent == launcher.ConsentConfirmed { // The launcher already answered the prompt.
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
	if hostedEvidenceHook != nil {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, run.dst.timeout)
		defer cancel()
	}
	path, unlock, err := c.lockEvidence(ctx, pin.ID)
	if err != nil {
		return Reply{}, err
	}
	defer unlock()
	if a.State == "recorded" {
		status, view, err := seatStatus(ctx, c, root, pin.Seat)
		if err != nil || status.Code != contract.CodeOK {
			return seatReplyFor(status, a.Operation), err
		}
		if view.hosted() && hostedEvidenceHook == nil {
			return Reply{}, contract.Refuse(contract.CodeStateConflict)
		}
		if view.Launch != nil && view.Launch.ID == pin.ID && view.Epoch == pin.Epoch {
			journal, _ := readDispatchJournal(path, pin.ID)
			dispatch, probe := observeLaunch(ctx, child, "--stop", view, journal, root, run.store.tuple())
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
	if hostedEvidenceHook != nil {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(context.WithoutCancel(ctx), run.dst.timeout)
		defer cancel()
	}
	reply, sent := run.transmit(ctx, run.bearer)
	if reply.Code == contract.CodeOutcomeUnknown && sent {
		return withAttempt(reply, run.cmd, a.Ref, false), nil
	}
	if err := c.record(a, "settled"); err != nil {
		return reply, err
	}
	// The stop applied, yet the seat still reserves this launch: its provider
	// was not seen to end and may still run (#331). The server's replay carries
	// the same seat, so a replayed attempt answers the same.
	var data seatData
	if reply.Code == contract.CodeOK && json.Unmarshal(reply.Data, &data) == nil && !data.Seat.hosted() &&
		data.Seat.Launch != nil && data.Seat.Launch.ID == pin.ID {
		if run.stderr != nil {
			fmt.Fprintf(run.stderr, "agent-bus: the provider of seat %s may still be running. Run the stop again on the seat's machine, as the same user and with the HOME that start used. On macOS, first close the terminal of an attended provider.\n", pin.Seat)
		}
		return Reply{}, contract.Refuse(contract.CodeCouldNotCheck).WithData(map[string]string{"seat": pin.Seat}).WithCommand("agent-bus seat status --seat " + pin.Seat)
	}
	return reply, nil
}

func (c *Client) reconcileSeat(ctx context.Context, req Request) (Reply, error) {
	id := req.Query["seat"]
	reply, view, err := seatStatus(ctx, c, req.Root, id)
	if err != nil || view.Launch == nil || view.hosted() && hostedEvidenceHook == nil || view.State != "uncertain" && view.State != "starting" {
		return reply, err
	}
	if view.hosted() && view.Launch.Redeemed != nil && !*view.Launch.Redeemed {
		return reply, nil
	}
	cfg, err := c.local.ReadConfig()
	if err != nil {
		return Reply{}, err
	}
	if hostedEvidenceHook != nil && view.Backend == "hosted" {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, time.Duration(cfg.ResponseTimeoutSeconds)*time.Second)
		defer cancel()
	}
	path, unlock, err := c.lockEvidence(ctx, view.Launch.ID)
	if err != nil {
		return Reply{}, err
	}
	defer unlock()
	journal, _ := readDispatchJournal(path, view.Launch.ID)
	store, err := c.local.loadBearers()
	if err != nil {
		return Reply{}, err
	}
	dispatch, probe := observeLaunch(ctx, seatChild(cfg), "--probe", view, journal, req.Root, store.tuple())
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
