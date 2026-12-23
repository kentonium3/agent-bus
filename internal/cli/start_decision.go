package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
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

// A startDecision is one row of the AD-6 table. The reason comes from the
// autostart run result's closed list, so both callers report alike.
type startDecision struct {
	Action startAction
	Reason string
}

// decideStart is the one start-mode decision for manual start and autostart.
// It reads the seat view and the local evidence for the current launch, and
// nothing else. The seat view cannot say why a session retired, so a retired
// session is resumed too, and refusedResume settles a resume it cannot take.
func decideStart(view seatView, dispatch string, process launcher.Observation, rebooted bool) startDecision {
	switch {
	case view.Hold:
		return startDecision{startLeave, "held"}
	case view.Launch != nil && view.State != "vacant":
		switch {
		case process == launcher.Alive:
			return startDecision{startLeave, "process_alive"}
		case process == launcher.Absent && dispatch == "completed":
			// A probe can read absent while the provider runs (a tmux socket
			// file can vanish), and the stop would end even a current lease. So
			// a bound session that is live is left alone unless another boot
			// proves the provider gone. So is one whose state an older server
			// does not serve. A served state that is not live (away, or gone
			// once the lease has lapsed) is released by the stop below.
			if !rebooted && view.Bound != "" && (view.Session == "" || view.Session == "idle" || view.Session == "working") {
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
			released = true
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

// freshStart is the one effect for a session past its resume window (lead
// ruling, 2026-12-21): record a fresh conversation on the same seat, start
// new, and say the old identity could not resume. Only refusedResume calls it.
func (c *Client) freshStart(ctx context.Context, w writeCommand, decided retirementView) (Reply, error) {
	status, view, err := seatStatus(ctx, c, w.Request.Root, w.Options["seat"])
	if err != nil || status.Code != contract.CodeOK {
		return seatReplyFor(status, "seat.start"), err
	}
	// The replacement is fenced on what was decided: a conversation or a
	// retirement that changed since is the operator's to read again.
	if now := seatRetirement(status); now != decided {
		return Reply{}, contract.Refuse(contract.CodeStateConflict).WithCommand("agent-bus start --seat " + view.ID)
	}
	// Omitted members keep their stored values, so only the conversation changes.
	body := map[string]any{"schema_version": 1, "seat": view.ID, "project": view.Project, "role": view.Role, "machine": view.Machine,
		"backend": view.Backend, "provider": view.Provider, "conversation_ref": contract.NewConversationRef()}
	configure := writeCommand{Request: Request{Operation: "seat.configure", Root: w.Request.Root, Body: jsonValue(body)}, Options: map[string]string{}, Stderr: w.Stderr}
	if reply, err := c.executeWrite(ctx, configure); err != nil || reply.Code != contract.CodeOK {
		return seatReplyFor(reply, "seat.start"), err
	}
	fmt.Fprintf(w.Stderr, "agent-bus: the old identity could not resume. Seat %s starts a fresh conversation.\n", view.ID)
	next := writeCommand{Request: Request{Operation: "seat.start", Root: w.Request.Root}, Stdin: w.Stdin, Stderr: w.Stderr,
		Options: map[string]string{"seat": view.ID, "new": "true"}}
	reply, err := c.seatAttempt(ctx, next)
	var data map[string]json.RawMessage
	if err == nil && reply.Code == contract.CodeOK && json.Unmarshal(reply.Data, &data) == nil && data != nil {
		data["identity_resumed"] = jsonValue(false)
		reply.Data, reply.Raw = jsonValue(data), nil
	}
	return reply, err
}

// resumeWindow is the resume window (D109): seven days from a rule
// retirement, inclusive. It is an admin setting that no view serves yet, so
// this is its default (kentonium3/agent-bus#337, excused in the window gate).
const resumeWindow = 7 * 24 * time.Hour

// retirementView is the part of the seat view a fresh start is decided on.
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

// resumeStartsFresh is the one decision point for replacing a conversation
// whose session cannot resume. B's refusal is the same for a deliberate
// removal, for a session past its window and for one inside it whose resume
// is refused, and a removed session must never be re-enrolled. The seat
// view's session_retirement tells them apart: only a rule retirement past the
// window starts fresh. A deliberate one, a retired session with no retirement
// served, or one still inside its window does not.
func resumeStartsFresh(r retirementView, now time.Time) bool {
	at, err := contract.ParseTime(r.At)
	return r.Cause == "rule" && err == nil && now.After(at.Add(resumeWindow))
}

// refusedResume settles a decided resume that the session cannot take. Inside
// the window B's own refusal and next step reach the operator. A removal is
// never undone: its next step adds a seat under a new name. Only the attempted
// conversation is settled here: a seat that has moved on, or whose retirement
// is no longer the one decided on, or that cannot be read, is read again.
func (c *Client) refusedResume(ctx context.Context, w writeCommand, reply Reply) (Reply, error) {
	var attempted retirementView
	if json.Unmarshal([]byte(w.Options[decidedOption]), &attempted) != nil { // A recovered attempt saved no identity.
		return Reply{}, contract.Refuse(contract.CodeStateConflict).WithCommand("agent-bus start --seat " + w.Options["seat"])
	}
	status, view, err := seatStatus(ctx, c, w.Request.Root, w.Options["seat"])
	switch decided := seatRetirement(status); {
	case err != nil || decided.Conversation != attempted.Conversation || attempted.At != "" && decided != attempted:
		return Reply{}, contract.Refuse(contract.CodeStateConflict).WithCommand("agent-bus start --seat " + w.Options["seat"])
	case resumeStartsFresh(decided, time.Now()):
		return c.freshStart(ctx, w, decided)
	case decided.Cause == "rule":
		return reply, nil
	}
	fmt.Fprintf(w.Stderr, "agent-bus: seat %s's session has ended and does not resume. Add a seat under a new name with the command below.\n", view.ID)
	return Reply{}, contract.Refuse(contract.CodeStateConflict).WithCommand("agent-bus seat add --project " + view.Project + " --role " + view.Role + " --seat <new-seat>")
}
