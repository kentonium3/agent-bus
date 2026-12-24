package cli

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
)

// The endpoint wait is an admin constant and no agent surface (P18).
const autostartInterval, autostartLimit = 5 * time.Second, 5 * time.Minute

// autostartSleep waits between two tries to reach the bus. Tests substitute it.
// autostartLog takes one line per seat that was refused: the unit's log is the
// operator's record.
var (
	autostartSleep           = autostartPause
	autostartLog   io.Writer = os.Stderr
)

func init() {
	classes[operator] += " autostart.run"
	commands = append(commands, define("autostart.run", "", noBearer, 0, false, "", ""))
	commandDescriptions["autostart.run"] = "Wait for the bus, then start or resume each autostart seat on this machine once. The autostart unit runs it at boot or login."
}

// autostartResult is one seat of the frozen autostart.run result.
type autostartResult struct {
	Seat    string `json:"seat"`
	Action  string `json:"action"`
	Reason  string `json:"reason"`
	Resumed bool   `json:"identity_resumed"`
}

// autostartRun reconciles this machine's autostart seats once, with client
// calls only. Each seat takes the same start chain as "start --seat".
func autostartRun(ctx context.Context, _ map[string]string, _ io.Reader) (contract.Result, error) {
	local, err := DefaultLocal()
	if err != nil {
		return contract.Result{}, err
	}
	cfg, err := local.OperatorConfig("agent-bus autostart run")
	if err != nil {
		return contract.Result{}, err
	}
	c := NewClient(local, nil)
	seats, err := c.autostartSeats(ctx, cfg.Machine)
	if err != nil {
		return contract.Result{}, err
	}
	results := make([]autostartResult, 0, len(seats))
	for _, seat := range seats {
		results = append(results, c.autostartSeat(ctx, seat))
	}
	return contract.Result{Code: contract.CodeOK, Data: map[string]any{"seats": results}}, nil
}

// autostartSeats waits for the bus, then lists the seats marked for autostart
// on this machine. The wait ends after the limit with bus_unreachable.
func (c *Client) autostartSeats(ctx context.Context, machine string) ([]string, error) {
	began, skipped := c.clock.Now(), time.Duration(0)
	left := func() time.Duration { return autostartLimit - c.clock.Now().Sub(began) - skipped }
	for {
		// The limit bounds each call too, so a stalled endpoint cannot hold the
		// wait past it; a call cut off by the limit counts as unreachable.
		callCtx, cancel := context.WithTimeout(ctx, max(left(), 0))
		reply, err := c.Call(callCtx, Request{Operation: "seat.status", Query: map[string]string{"menu": "true"}})
		if callCtx.Err() != nil && ctx.Err() == nil {
			err = contract.Refuse(contract.CodeBusUnreachable)
		}
		cancel()
		if refusal, refused := errors.AsType[*contract.Refusal](err); refused && refusal.Code == contract.CodeBusUnreachable &&
			left() > 0 && ctx.Err() == nil {
			skipped += autostartSleep(ctx, autostartInterval)
			continue
		}
		var menu struct {
			Choices []struct {
				Seat struct {
					ID, Machine, State string
					Autostart          bool
				}
			}
		}
		if err == nil && (reply.Code != contract.CodeOK || json.Unmarshal(reply.Data, &menu) != nil) {
			err = contract.Refuse(contract.CodeResponseInvalid)
		}
		var seats []string
		for _, choice := range menu.Choices {
			if seat := choice.Seat; seat.Autostart && seat.Machine == machine && seat.State != "retired" {
				seats = append(seats, seat.ID)
			}
		}
		return seats, err
	}
}

// autostartSeat runs the shared start chain for one seat and maps what it did
// to the frozen result. A seat whose start is refused is left: its line keeps
// the reason of the row that matched, and the refusal goes to the log.
func (c *Client) autostartSeat(ctx context.Context, seat string) autostartResult {
	auto := &autoStart{}
	reply, err := c.seatWrite(ctx, writeCommand{Request: Request{Operation: "seat.start"}, Options: map[string]string{"seat": seat}, Stderr: autostartLog, auto: auto})
	result := autostartResult{Seat: seat, Action: string(startLeave), Reason: cmp.Or(auto.reason, "evidence_unknown")}
	if auto.stopped { // The action is the one taken on the reread.
		result.Reason = "completed_dispatch_absent"
	}
	if refusal, refused := errors.AsType[*contract.Refusal](err); refused {
		reply = Reply{Code: refusal.Code, Command: refusal.Command}
	} else if err != nil {
		reply = Reply{Code: contract.CodeInternalError}
	}
	if reply.Code != contract.CodeOK {
		fmt.Fprintf(autostartLog, "agent-bus: seat %s was not started (%s): %s %s\n", seat, reply.Code, contract.Message(reply.Code), reply.Command)
	} else if auto.started != "" {
		result.Action, result.Resumed = auto.started, auto.started == string(startResume)
	} else if auto.dispatching {
		fmt.Fprintf(autostartLog, "agent-bus: seat %s was not started: its launch did not complete\n", seat)
	}
	return result
}
