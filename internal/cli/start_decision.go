package cli

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"slices"
	"strconv"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/launcher"
)

type startAction string

const (
	startNew    startAction = "new"
	startResume startAction = "resume"
	startLeave  startAction = "leave"
	// Release a completed launch whose process is gone, then decide again.
	startStop startAction = "stop"
)

// decidedOption marks a mode chosen by the decision, not by the operator.
// witnessedOption carries the launch proof of a stop whose caller saw the provider exit.
// boundOption carries the bound session a stop was decided on, or none.
// absentOption sends start's own absence evidence, so the stop ends nothing.
const decidedOption, witnessedOption, boundOption, absentOption = "decided", "witnessed", "bound", "absent"

// explicitNewOption names the seat of a typed "start --seat S --new" (D126).
// Only the typed dispatch sets it. No argv can: an option name never holds "=".
const explicitNewOption = "explicit=new"

// A startDecision is one row of the AD-6 table. The reason comes from the
// autostart run result's closed list, so both callers report alike.
type startDecision struct {
	Action startAction
	Reason string
}

// autoStart carries autostart run's two options through the start chain: it
// returns after the dispatch without waiting for readiness, and it never
// starts fresh after a removal or revocation. The chain records here what it
// did for the seat. A manual start has none, and keeps its own behaviour.
type autoStart struct {
	reason  string // The reason of the last row decided, or of the server's answer to a resume.
	stopped bool   // A pinned stop released the launch; its reason is the one reported.
	started string // The mode dispatched, if a dispatch completed.
	// dispatching: a dispatch was attempted, so an empty started means it did not complete.
	dispatching bool
}

// decideStart is the one start-mode decision for manual start and autostart.
// It reads the seat view and the local evidence for the current launch, and
// nothing else. Whether a session can resume is the server's to say, so a
// retired session is resumed too, and refusedResume follows the answer.
func decideStart(view seatView, dispatch string, process launcher.Observation, rebooted bool) startDecision {
	switch {
	case view.Hold:
		return startDecision{startLeave, "held"}
	case view.Launch != nil && view.State != "vacant":
		switch {
		case process == launcher.Alive:
			return startDecision{startLeave, "process_alive"}
		case process == launcher.Absent && dispatch == "completed":
			// The stop below is a restart release (D121): it leaves a live
			// bound session away, with its claims, so an idle or working one
			// is released too. A probe can read absent while the provider
			// runs (KL-1, accepted). A bound session whose state an older
			// server does not serve is left alone unless another boot proves
			// the provider gone.
			if !rebooted && view.Bound != "" && view.Session == "" {
				return startDecision{startLeave, "evidence_unknown"}
			}
			return startDecision{startStop, "completed_dispatch_absent"}
		}
		// Unknown evidence never releases a launch.
		return startDecision{startLeave, "evidence_unknown"}
	case view.Session == "":
		// No session history: a joined conversation cannot be told from a new
		// one, so no mode is chosen (planStart refuses an implicit start).
		return startDecision{startLeave, "evidence_unknown"}
	case view.Session == neverJoined:
		return startDecision{startNew, "never_joined"}
	case view.State == "vacant" && (view.Session == "idle" || view.Session == "working"):
		// A live adopted session: its provider still runs outside this seat.
		return startDecision{startLeave, "process_alive"}
	}
	return startDecision{startResume, "session_resumable"}
}

// The invoking terminal and its test. Tests substitute both.
var attendedHandles = func() (stdin, stdout, stderr *os.File) { return os.Stdin, os.Stdout, os.Stderr }
var interactive = launcher.Interactive

// attendedTerminal refuses what no attended start can do: JSON output, because
// the provider owns the terminal, and input or output that is not a terminal.
func attendedTerminal(w writeCommand, command string) error {
	if w.Options["json"] != "" {
		return contract.Refuse(contract.CodeUsageInvalid).WithCommand(command)
	}
	if stdin, stdout, _ := attendedHandles(); !interactive(stdin, stdout) {
		return stderrRefusal{contract.Refuse(contract.CodeUnsupported).WithData(map[string]string{"reason": "terminal_required"}).WithCommand(command)}
	}
	return nil
}

func pinMismatch(w writeCommand, view seatView) error {
	if pin := w.Options["launch"]; pin != "" && (view.Launch == nil || view.Launch.ID != pin || strconv.Itoa(view.Epoch) != w.Options["epoch"]) {
		return contract.Refuse(contract.CodeStateConflict).WithCommand("agent-bus seat status --seat " + view.ID)
	}
	return nil
}

// startEvidence probes the current launch from its journal, which it returns.
// A launch whose dispatch still holds the lock reads as unknown.
func (c *Client) startEvidence(ctx context.Context, child launcher.Child, view seatView, root string, bus ProvisioningTuple) (dispatch string, process launcher.Observation, rebooted bool, journal launchJournal) {
	if view.Launch == nil || view.State == "vacant" {
		return "unknown", launcher.Unknown, false, journal
	}
	path, unlock, err := c.lockLaunchWithin(view.Launch.ID, time.Second)
	if err != nil {
		return "unknown", launcher.Unknown, false, journal
	}
	defer unlock()
	journal, _ = readDispatchJournal(path, view.Launch.ID)
	dispatch, process = observeLaunch(ctx, child, "--probe", view, journal, root, bus)
	return dispatch, process, launcher.Rebooted(journal.BootID), journal
}

// planStart runs before any key, proof, attempt or reservation exists. It
// refuses what an attended seat cannot do, checks pins and an explicit mode,
// and otherwise writes the decided mode into the command's options. It
// returns the seat it read. A reply or an error ends the command.
func (c *Client) planStart(ctx context.Context, w writeCommand, child launcher.Child, bus ProvisioningTuple) (*seatView, Reply, error) {
	seat := w.Options["seat"]
	plain := "agent-bus start --seat " + seat
	// The typed seat is consumed here, so no attempt, retry or later start holds it.
	typed := w.Options["new"] != "" && w.Options[explicitNewOption] == seat
	delete(w.Options, explicitNewOption)
	released := false // This command's own pinned stop released the launch.
	for range 2 {
		status, view, err := seatStatus(ctx, c, w.Request.Root, seat)
		if err != nil || status.Code != contract.CodeOK {
			return nil, seatReplyFor(status, "seat.start"), err
		}
		if view.Backend == "attended" {
			if err := attendedTerminal(w, plain); err != nil {
				return nil, Reply{}, err
			}
			cfg, err := c.local.ReadConfig()
			if err == nil {
				err = attendedMachine(w, cfg.Machine, view)
			}
			if err != nil {
				return nil, Reply{}, err
			}
		}
		if released && w.Options["launch"] != "" {
			// This command's own stop released the pinned launch. The restart
			// goes on only onto the seat it left vacant, with no stale launch
			// pin. The epoch pin stays, so the reservation is fenced as well.
			if view.Launch != nil || strconv.Itoa(view.Epoch) != w.Options["epoch"] {
				return nil, Reply{}, contract.Refuse(contract.CodeStateConflict).WithCommand("agent-bus seat status --seat " + seat)
			}
			delete(w.Options, "launch")
		} else if err := pinMismatch(w, view); err != nil {
			return nil, Reply{}, err
		}
		if now := seatRetirement(status); typed && view.Backend == "terminal" && view.State == "vacant" && view.Session == "retired" && now.Conversation != "" && now.Cause == "" {
			reply, err := c.replaceUnknownHistory(ctx, w, child, bus, view, now.Conversation)
			return nil, reply, err
		}
		decision := startDecision{startNew, ""}
		if view.Session.joined() {
			decision.Action = startResume
		}
		// Hosted launches keep their own evidence path. An explicit mode on a
		// detached seat keeps the server's frozen answer, built from its own probe.
		explicit := w.Options["new"] != "" || w.Options["resume"] != ""
		dispatch, process := "unknown", launcher.Unknown
		var journal launchJournal
		if !view.hosted() && (!explicit || view.Backend == "attended") {
			var rebooted bool
			dispatch, process, rebooted, journal = c.startEvidence(ctx, child, view, w.Request.Root, bus)
			decision = decideStart(view, dispatch, process, rebooted)
			if w.auto != nil {
				// Autostart leaves a seat where a manual start would ask the server
				// or the operator: no request, stop or dispatch follows.
				if w.auto.reason = decision.Reason; decision.Action == startLeave {
					return nil, Reply{Operation: "seat.start", Code: contract.CodeOK}, nil
				}
			}
		}
		// An explicit mode is checked against the decision, never instead of it.
		// A joined conversation refuses --new whatever the launch evidence says. A hosted seat is the server's: admission answers first.
		if w.Options["new"] != "" && view.Session.joined() && !view.hosted() {
			return nil, Reply{}, contract.Refuse(contract.CodeStateConflict).WithCommand(plain)
		}
		switch decision.Reason {
		case "process_alive":
			if view.State == "vacant" { // Live adoption: close that provider first.
				return nil, Reply{}, contract.Refuse(contract.CodeSessionLive).WithCommand(plain)
			}
			return nil, alreadyRunning(view, child, journal), nil
		case "completed_dispatch_absent":
			// Probe again, never terminating: the provider may have come back. The
			// stop carries that absence and the binding decided on, and the server
			// refuses it if the binding has changed since.
			if _, again, _, _ := c.startEvidence(ctx, child, view, w.Request.Root, bus); again != launcher.Absent {
				continue
			}
			stop := writeCommand{Request: Request{Operation: "session.stop", Root: w.Request.Root}, Stderr: w.Stderr,
				Options: map[string]string{"seat": seat, "launch": view.Launch.ID, "epoch": strconv.Itoa(view.Epoch), boundOption: view.Bound, absentOption: "true"}}
			if reply, err := c.seatWrite(ctx, stop); err != nil || reply.Code != contract.CodeOK {
				return nil, seatReplyFor(reply, "seat.start"), err
			}
			if released = true; w.auto != nil {
				w.auto.stopped = true
			}
			continue // Reread the released seat and apply the table again.
		case "evidence_unknown":
			// An absent probe left alone for its session is the operator's call.
			if absent := view.Launch != nil && process == launcher.Absent && dispatch == "completed"; absent || view.Backend == "attended" && view.Launch != nil {
				if absent {
					fmt.Fprintf(w.Stderr, "agent-bus: seat %s may still have a live session, so nothing was stopped. Check its terminal first: is the provider still running? If it has exited, run the command below, then start again. Once the session's lease ends, \"agent-bus seat status --seat %s\" releases the seat as well.\n", seat, seat)
				} else {
					fmt.Fprintf(w.Stderr, "agent-bus: look at the terminal running %q on %s. If that terminal is gone, run the command below.\n", plain, view.Machine)
				}
				return nil, Reply{}, contract.Refuse(contract.CodeCouldNotCheck).WithData(map[string]string{"seat": seat}).
					WithCommand(fmt.Sprintf("agent-bus session stop --seat %s --launch %s --epoch %d", seat, view.Launch.ID, view.Epoch))
			}
		}
		if explicit {
			return &view, Reply{}, nil
		}
		// Only a vacant, unheld seat is asked: a held or occupied seat keeps its
		// own answer. No backend is exempt.
		if view.Session == "" && view.State == "vacant" && !view.Hold {
			return nil, Reply{}, historyUnknown(seat)
		}
		// A held seat or unknown detached evidence keeps the server's own answer.
		if decision.Action != startNew && decision.Action != startResume {
			decision.Action = startNew
			if view.Session.joined() {
				decision.Action = startResume
			}
		}
		// The option carries the identity decided on, for refusedResume.
		w.Options[string(decision.Action)], w.Options[decidedOption] = "true", string(jsonValue(seatRetirement(status)))
		return &view, Reply{}, nil
	}
	return nil, Reply{}, contract.Refuse(contract.CodeCouldNotCheck).WithData(map[string]string{"seat": seat}).WithCommand("agent-bus seat status --seat " + seat)
}

// replaceUnknownHistory answers an operator's typed "start --seat S --new" on a
// vacant terminal seat whose session ended for no recorded cause (D126, S4).
// Only planStart calls it, for the typed seat. Everything a start could fail
// on here is checked before the conversation is replaced: the machine, the
// hold and the launch prerequisites. The server's fence decides the rest.
func (c *Client) replaceUnknownHistory(ctx context.Context, w writeCommand, child launcher.Child, bus ProvisioningTuple, view seatView, expected string) (Reply, error) {
	if _, keyed := w.Options["retry-key-file"]; keyed || w.Request.RetryKey != "" {
		// The replacement and its start are two writes, and one key covers neither.
		return Reply{}, contract.Refuse(contract.CodeUsageInvalid).WithCommand("agent-bus start --seat " + view.ID + " --new")
	}
	cfg, err := c.local.ReadConfig()
	if err == nil {
		err = attendedMachine(w, cfg.Machine, view)
	}
	if err == nil && view.Hold {
		err = contract.Refuse(contract.CodeOperatorStopped).WithData(map[string]string{"seat": view.ID}).WithCommand("agent-bus seat pause --seat " + view.ID + " --release")
	}
	if err != nil {
		return Reply{}, err
	}
	endpoint, err := checkStart(ctx, c.local, child, launcher.ChildInput{Seat: view.ID, Machine: view.Machine, Workspace: view.Workspace, Mode: "new",
		Origin: bus.Origin, Hat: bus.Hat, TrustRootSHA256: bus.TrustRootSHA256, Title: launcher.SeatTitle(view.Project, view.Role, view.Machine, view.ID)})
	switch {
	case err != nil:
		return Reply{}, err
	case endpoint == "":
		return Reply{}, launcher.MissingProgram("launch_account", "")
	case bootID() == "":
		return Reply{}, noBootIdentity(view.ID)
	}
	return c.freshStart(ctx, w, view, expected, true)
}

// historyUnknown is the one refusal for an implicit start on a seat whose view
// carries no session history (lead ruling, 2026-12-22). A server before format
// 6 omits it, so a released, previously joined seat looks like a new one, and
// starting it new would replace its conversation. The operator chooses the
// mode instead. Once seat.status serves session_state this is never reached.
func historyUnknown(seat string) error {
	resume, fresh := "agent-bus start --seat "+seat+" --resume", "agent-bus start --seat "+seat+" --new"
	return startChoices(seat, choice("Resume the seat's conversation (this bus does not say whether it has joined before)", resume),
		seatChoice{2, "Start new, only if the seat has never joined", &fresh, "operator"}, seatChoice{3, "Wait", nil, "agent"})
}

// attendedMachine refuses an attended start anywhere but the seat's machine:
// the provider runs here, as the invoking user, in this machine's workspace.
func attendedMachine(w writeCommand, machine string, view seatView) error {
	if machine != view.Machine {
		fmt.Fprintf(w.Stderr, "agent-bus: seat %s runs on %s; start it there.\n", view.ID, view.Machine)
		return contract.Refuse(contract.CodeInsecureEndpoint)
	}
	return nil
}

// alreadyRunning is the exit-0 result for a live provider on the current launch. A terminal seat's reach attaches to its terminal.
func alreadyRunning(view seatView, child launcher.Child, journal launchJournal) Reply {
	reach := view.Reach
	if len(reach) == 0 || string(reach) == "null" {
		reach = jsonValue(map[string]any{"runs_on": view.Machine, "command": nil, "label": "The provider is running in a terminal on " + view.Machine + "."})
		if t := journal.Target; t != nil && !t.attended() && !view.hosted() && t.Endpoint != "" {
			reach = jsonValue(map[string]any{"runs_on": view.Machine, "shell": "posix", "profile_prefix": "", "command": child.AttachCommand(view.ID, view.Launch.ID, t.Endpoint)})
		}
	}
	return Reply{Operation: "seat.start", Code: contract.CodeOK,
		Data: jsonValue(map[string]any{"outcome": "already_running", "machine": view.Machine, "reach": reach})}
}

// freshStart is the one effect of the server's fresh disposition (D121):
// record a new conversation on the same seat, start new, and say the old
// identity could not resume. refusedResume calls it. The replacement
// names the conversation it was decided on, and the server refuses it, in the
// transaction that writes, if the seat has moved on or can still resume.
// Only replaceUnknownHistory passes unknown: the operator's own replacement of
// a conversation whose session ended for no recorded cause (D126).
func (c *Client) freshStart(ctx context.Context, w writeCommand, view seatView, expected string, unknown bool) (Reply, error) {
	// Omitted members keep their stored values, so only the conversation changes.
	body := map[string]any{"schema_version": 1, "seat": view.ID, "project": view.Project, "role": view.Role, "machine": view.Machine,
		"backend": view.Backend, "provider": view.Provider, "conversation_ref": contract.NewConversationRef(), "expected_conversation": expected}
	said := "the old identity could not resume. Seat %s starts a fresh conversation.\n"
	if unknown {
		body["replace_unknown_history"] = true
		said = "seat %s's recorded conversation is replaced by a fresh one. The old conversation is not resumed.\n"
	}
	configure := writeCommand{Request: Request{Operation: "seat.configure", Root: w.Request.Root, Body: jsonValue(body)}, Options: map[string]string{}, Stderr: w.Stderr}
	if reply, err := c.executeWrite(ctx, configure); err != nil || reply.Code != contract.CodeOK {
		return seatReplyFor(reply, "seat.start"), err
	}
	fmt.Fprintf(w.Stderr, "agent-bus: "+said, view.ID)
	dispatched := false
	next := writeCommand{Request: Request{Operation: "seat.start", Root: w.Request.Root}, Stdin: w.Stdin, Stderr: w.Stderr,
		Options: map[string]string{"seat": view.ID, "new": "true"}, auto: w.auto,
		dispatched: &dispatched}
	reply, err := c.seatAttempt(ctx, next)
	if unknown && !dispatched && !reply.AttemptCommand() && (err != nil || reply.Status == "refused") {
		// The replacement is committed and nothing was dispatched, so a plain
		// start runs the fresh conversation. After a dispatch, or with an
		// attempt to retry, the reply's own next step stands alone.
		fmt.Fprintf(w.Stderr, "agent-bus: seat %s was not started, and its recorded conversation was already replaced by a fresh one. Once the role has room or approval, run \"agent-bus start --seat %s\".\n", view.ID, view.ID)
	}
	var data map[string]json.RawMessage
	if err == nil && reply.Code == contract.CodeOK && json.Unmarshal(reply.Data, &data) == nil && data != nil {
		data["identity_resumed"] = jsonValue(false)
		reply.Data, reply.Raw = jsonValue(data), nil
	}
	return reply, err
}

var errLaunchIdentity = errors.New("the launch account holds no replacement agent")

// checkReplacement guards a fresh start after a revoked base (D121): the
// server names the agents registered in its place, and the seat's
// conversation is replaced only when the launch account's base is one of
// them. Otherwise the provider could not enrol, and the next start would no
// longer offer recovery. Only agent ids are compared. A hosted seat's launch
// account is not readable here and is not checked.
func (c *Client) checkReplacement(ctx context.Context, w writeCommand, view seatView, agents []string) error {
	if len(agents) == 0 || view.Backend == "hosted" {
		return nil
	}
	cfg, err := c.local.ReadConfig()
	if err != nil {
		return err
	}
	store, err := c.local.loadBearers()
	if err != nil {
		return err
	}
	if view.Backend == "attended" {
		// The provider runs as the invoking user, on this profile's base.
		if store.Base != nil && slices.Contains(agents, store.Base.Agent) {
			return nil
		}
	} else {
		tuple := store.tuple()
		_, err := checkStart(ctx, c.local, seatChild(cfg), launcher.ChildInput{Seat: view.ID, Machine: view.Machine, Workspace: view.Workspace, Mode: "new",
			Origin: tuple.Origin, Hat: tuple.Hat, TrustRootSHA256: tuple.TrustRootSHA256,
			Title: launcher.SeatTitle(view.Project, view.Role, view.Machine, view.ID), Agents: agents})
		if !errors.Is(err, errLaunchIdentity) {
			return err // nil, or a prerequisite to fix before anything is replaced
		}
	}
	profile, register := registerIn(view, cfg)
	fmt.Fprintf(w.Stderr, "agent-bus: seat %s's agent credential is revoked, and %s holds none of the agents registered in its place, so nothing was started and the seat keeps its conversation. The operator runs \"%s\"; then run the command below in that profile, with the secret file and a model, and start the seat again.\n",
		view.ID, profile, identityIssue)
	return contract.Refuse(contract.CodeUnauthenticated).WithData(map[string]any{"disposition": "recover"}).WithCommand(register)
}

// registerIn names the profile a seat launches from and the registration to
// run in it. Both recover answers give it: the server's own, and the launch
// account check above. A seat that could not be read has no machine.
func registerIn(view seatView, cfg Config) (profile, command string) {
	switch account := "this account"; {
	case view.Machine == "":
		profile = "the profile it launches from"
	case view.Backend == "hosted":
		profile = "the profile it launches from (its hosted environment for " + view.Machine + ")"
	default:
		if view.Backend != "attended" && cfg.LaunchAccount != nil {
			account = "account " + *cfg.LaunchAccount
		}
		profile = "the profile it launches from (" + account + " on " + view.Machine + ")"
	}
	return profile, "agent-bus identity register --registration-secret-file <FILE> --provider " + view.Provider + " --model <MODEL>"
}

const identityIssue = "agent-bus identity issue --max-registrations 1 --expires-in-seconds 3600 --secret-out <FILE>"

// retirementView is the part of the seat view a resume is decided on. It is
// saved with the attempt, so a retry is settled against the same conversation.
type retirementView struct{ Conversation, Cause, At string }

func seatRetirement(status Reply) retirementView {
	var data struct {
		Seat struct {
			Conversation *string                     `json:"conversation_ref"`
			Retirement   *struct{ Cause, At string } `json:"session_retirement"`
		}
	}
	if status.Code != contract.CodeOK || json.Unmarshal(status.Data, &data) != nil || data.Seat.Conversation == nil {
		return retirementView{}
	}
	if data.Seat.Retirement == nil {
		return retirementView{Conversation: *data.Seat.Conversation}
	}
	return retirementView{*data.Seat.Conversation, data.Seat.Retirement.Cause, data.Seat.Retirement.At}
}

// refusedResume settles a decided resume that seat.start refused. The server
// decides (D121) and its disposition is followed: nothing about a window is
// computed here. Recover is the operator's credential recovery. Fresh replaces
// the attempted conversation, and only that one: a seat that has moved on, or
// that cannot be read, is read again. With no disposition B's own refusal and
// next step reach the operator, except for a retired session of unknown
// history, which is never re-enrolled on a guess.
func (c *Client) refusedResume(ctx context.Context, w writeCommand, reply Reply) (Reply, error) {
	seat := w.Options["seat"]
	var refused struct {
		Disposition string
		Agents      []string `json:"replacement_agents"`
	}
	_ = json.Unmarshal(reply.Data, &refused)
	if refused.Disposition == "recover" {
		if w.auto != nil {
			w.auto.reason = "session_removed_or_revoked"
		}
		_, view, err := seatStatus(ctx, c, w.Request.Root, seat)
		cfg, cfgErr := c.local.ReadConfig()
		if err != nil || cfgErr != nil {
			view = seatView{Provider: "<PROVIDER>"} // The command is still named in full.
		}
		profile, register := registerIn(view, cfg)
		fmt.Fprintf(w.Stderr, "agent-bus: seat %s's agent credential is revoked, so nothing was started. The operator runs the command below; then run \"%s\" in %s, with the secret file and a model, and start the seat again.\n", seat, register, profile)
		return reply, nil
	}
	if refused.Disposition != "fresh" && !sessionRetired(reply.Code, reply.Data) {
		return reply, nil
	}
	var attempted retirementView
	_ = json.Unmarshal([]byte(w.Options[decidedOption]), &attempted) // A recovered attempt saved no identity.
	status, view, err := seatStatus(ctx, c, w.Request.Root, seat)
	switch now := seatRetirement(status); {
	case err != nil || attempted.Conversation == "" || now.Conversation != attempted.Conversation:
		return Reply{}, contract.Refuse(contract.CodeStateConflict).WithCommand("agent-bus start --seat " + seat)
	case refused.Disposition == "fresh":
		if w.auto != nil {
			// Autostart follows the frozen row: only a rule retirement past the
			// window starts fresh. A removed or revoked session, including a
			// replaced base, is left for the operator, with nothing recorded.
			if w.auto.reason = "session_removed_or_revoked"; now.Cause != "rule" || len(refused.Agents) != 0 {
				return Reply{Operation: "seat.start", Code: contract.CodeOK}, nil
			}
			w.auto.reason = "resume_window_expired"
		}
		if err := c.checkReplacement(ctx, w, view, refused.Agents); err != nil {
			return Reply{}, err
		}
		return c.freshStart(ctx, w, view, attempted.Conversation, false)
	case view.State == "vacant" && view.Session == "retired" && now.Cause == "":
		fmt.Fprintf(w.Stderr, "agent-bus: seat %s's session has ended and the bus does not say why, so it is not resumed or replaced. Read the seat's open questions with the command below.\n", seat)
		return Reply{}, contract.Refuse(contract.CodeStateConflict).WithCommand("agent-bus seat questions --seat " + seat)
	}
	return reply, nil
}
