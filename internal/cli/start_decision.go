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
const decidedOption = "decided"

// A startDecision is one row of the AD-6 table. The reason comes from the
// autostart run result's closed list, so both callers report alike.
type startDecision struct {
	Action startAction
	Reason string
}

// decideStart is the one start-mode decision for manual start and autostart.
// It reads the seat view and the local evidence for the current launch, and
// nothing else. The seat view cannot say why a session retired, so a retired
// session is resumed too, and the bus's answer to that join decides the rest
// (refusedResume): past the window starts fresh, removed or revoked is left.
func decideStart(view seatView, dispatch string, process launcher.Observation) startDecision {
	switch {
	case view.Hold:
		return startDecision{startLeave, "held"}
	case view.Launch != nil && view.State != "vacant":
		switch {
		case process == launcher.Alive:
			return startDecision{startLeave, "process_alive"}
		case process == launcher.Absent && dispatch == "completed":
			return startDecision{startStop, "completed_dispatch_absent"}
		}
		// Unknown evidence never releases a launch.
		return startDecision{startLeave, "evidence_unknown"}
	case view.Session == "":
		return startDecision{startNew, "never_joined"}
	}
	return startDecision{startResume, "session_resumable"}
}

// The invoking terminal. Tests substitute their own files.
var attendedHandles = func() (stdin, stdout, stderr *os.File) { return os.Stdin, os.Stdout, os.Stderr }

func pinMismatch(w writeCommand, view seatView) error {
	if pin := w.Options["launch"]; pin != "" && (view.Launch == nil || view.Launch.ID != pin || strconv.Itoa(view.Epoch) != w.Options["epoch"]) {
		return contract.Refuse(contract.CodeStateConflict).WithCommand("agent-bus seat status --seat " + view.ID)
	}
	return nil
}

// startEvidence probes the current launch from its journal. A launch whose
// dispatch still holds the lock reads as unknown.
func (c *Client) startEvidence(ctx context.Context, child launcher.Child, view seatView, root string, bus ProvisioningTuple) (string, launcher.Observation) {
	if view.Launch == nil || view.State == "vacant" {
		return "unknown", launcher.Unknown
	}
	path, unlock, err := c.lockLaunchWithin(view.Launch.ID, time.Second)
	if err != nil {
		return "unknown", launcher.Unknown
	}
	defer unlock()
	journal, _ := readDispatchJournal(path, view.Launch.ID)
	return observeLaunch(ctx, child, "--probe", view, journal, root, bus)
}

// planStart runs before any key, proof, attempt or reservation exists. It
// refuses what an attended seat cannot do, checks pins and an explicit mode,
// and otherwise writes the decided mode into the command's options. It
// returns the seat it read. A reply or an error ends the command.
func (c *Client) planStart(ctx context.Context, w writeCommand, child launcher.Child, bus ProvisioningTuple) (*seatView, Reply, error) {
	seat := w.Options["seat"]
	plain := "agent-bus start --seat " + seat
	for range 2 {
		status, view, err := seatStatus(ctx, c, w.Request.Root, seat)
		if err != nil || status.Code != contract.CodeOK {
			return nil, seatReplyFor(status, "seat.start"), err
		}
		if view.Backend == "attended" {
			// The provider owns the terminal, so there is no stream for a JSON result.
			if w.Options["json"] != "" {
				return nil, Reply{}, contract.Refuse(contract.CodeUsageInvalid).WithCommand(plain)
			}
			if stdin, stdout, _ := attendedHandles(); !launcher.Interactive(stdin, stdout) {
				return nil, Reply{}, stderrRefusal{contract.Refuse(contract.CodeUnsupported).WithData(map[string]string{"reason": "terminal_required"}).WithCommand(plain)}
			}
		}
		if err := pinMismatch(w, view); err != nil {
			return nil, Reply{}, err
		}
		if w.Options["new"] != "" && view.Session != "" {
			return nil, Reply{}, contract.Refuse(contract.CodeStateConflict).WithCommand(plain)
		}
		if w.Options["new"] != "" || w.Options["resume"] != "" {
			return &view, Reply{}, nil
		}
		decision := startDecision{startNew, ""}
		if view.Session != "" {
			decision.Action = startResume
		}
		if !view.hosted() { // Hosted launches keep their own evidence path.
			dispatch, process := c.startEvidence(ctx, child, view, w.Request.Root, bus)
			decision = decideStart(view, dispatch, process)
		}
		switch decision.Reason {
		case "process_alive":
			return nil, alreadyRunning(view), nil
		case "completed_dispatch_absent":
			stop := writeCommand{Request: Request{Operation: "session.stop", Root: w.Request.Root}, Stderr: w.Stderr,
				Options: map[string]string{"seat": seat, "launch": view.Launch.ID, "epoch": strconv.Itoa(view.Epoch)}}
			if reply, err := c.seatWrite(ctx, stop); err != nil || reply.Code != contract.CodeOK {
				return nil, seatReplyFor(reply, "seat.start"), err
			}
			continue // Reread the released seat and apply the table again.
		case "evidence_unknown":
			if view.Backend == "attended" {
				fmt.Fprintf(w.Stderr, "agent-bus: look at the terminal running %q on %s. If that terminal is gone, run the command below.\n", plain, view.Machine)
				return nil, Reply{}, contract.Refuse(contract.CodeCouldNotCheck).WithData(map[string]string{"seat": seat}).
					WithCommand(fmt.Sprintf("agent-bus session stop --seat %s --launch %s --epoch %d", seat, view.Launch.ID, view.Epoch))
			}
		}
		// A held seat or unknown detached evidence keeps the server's own answer.
		if decision.Action != startNew && decision.Action != startResume {
			decision.Action = startNew
			if view.Session != "" {
				decision.Action = startResume
			}
		}
		w.Options[string(decision.Action)], w.Options[decidedOption] = "true", "true"
		return &view, Reply{}, nil
	}
	return nil, Reply{}, contract.Refuse(contract.CodeCouldNotCheck).WithData(map[string]string{"seat": seat}).WithCommand("agent-bus seat status --seat " + seat)
}

// alreadyRunning is the exit-0 result for a live provider on the current launch.
func alreadyRunning(view seatView) Reply {
	reach := view.Reach
	if len(reach) == 0 || string(reach) == "null" {
		reach = jsonValue(map[string]any{"runs_on": view.Machine, "command": nil, "label": "The provider is running in a terminal on " + view.Machine + "."})
	}
	return Reply{Operation: "seat.start", Code: contract.CodeOK,
		Data: jsonValue(map[string]any{"outcome": "already_running", "machine": view.Machine, "reach": reach})}
}

// freshStart is the one effect for a session past its resume window (lead
// ruling, 2026-12-21): record a fresh conversation on the same seat, start
// new, and say the old identity could not resume. Start, autostart and
// restart all reach it through seatWrite.
func (c *Client) freshStart(ctx context.Context, w writeCommand) (Reply, error) {
	status, view, err := seatStatus(ctx, c, w.Request.Root, w.Options["seat"])
	if err != nil || status.Code != contract.CodeOK {
		return seatReplyFor(status, "seat.start"), err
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

// refusedResume reads the bus's refusal of a resume the decision chose. Mission
// B answers not_member with reason session_retired for a session past its
// window: start fresh. Any other not_member means the session was removed or
// revoked: leave the seat and point the operator at its questions.
func (c *Client) refusedResume(ctx context.Context, w writeCommand, reply Reply) (Reply, error) {
	var data struct{ Reason string }
	if json.Unmarshal(reply.Data, &data) == nil && data.Reason == "session_retired" {
		return c.freshStart(ctx, w)
	}
	return Reply{}, contract.Refuse(contract.CodeStateConflict).WithCommand("agent-bus seat questions --seat " + w.Options["seat"])
}
