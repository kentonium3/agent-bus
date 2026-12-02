package cli

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/launcher"
)

var invokeSeatChild = launcher.Child.Invoke

var seatCommands = []command{
	define("seat.configure", post, operatorBearer, 200, true, "seat:SEAT project:P role:R machine:M backend:B provider:V [workspace:P] [remove]", ""),
	define("seat.pause", post, operatorBearer, 200, true, "seat:SEAT [release]", ""),
	define("seat.report", post, operatorBearer, 200, true, "seat:SEAT launch-id:L hold-epoch:N [dispatch:D] [process:P]", ""),
	define("seat.status", get, sessionOrOperatorBearer, 200, false, "seat:SEAT [conversation:C]", ""),
	define("seat.start", post, operatorBearer, 200, true, "[seat:SEAT] [project:P] [role:R] [new] [resume]", "new resume"),
	define("session.stop", post, operatorBearer, 200, true, "seat:SEAT", ""),
}

func init() {
	view := open(required("id", slugShape), required("state", str), required("hold_epoch", integer))
	launch := open(required("launch_id", str), required("conversation_ref", conversationRef), required("join_deadline", attemptTime))
	resultShapes["seat.status"] = []*contract.Shape{open(required("seat", view)), open(required("fallback", boolean), required("choices", array(open(required("number", integer), required("seat", view)))))}
	for _, operation := range []string{"seat.configure", "seat.pause", "seat.report"} {
		resultShapes[operation] = []*contract.Shape{open(required("seat", view))}
	}
	for _, operation := range []string{"seat.start", "session.stop"} {
		resultShapes[operation] = []*contract.Shape{open(required("seat", view), required("launch", launch), required("current", nullable(view)))}
	}
}

type seatLaunch struct {
	ID             string    `json:"launch_id"`
	Conversation   string    `json:"conversation_ref"`
	Deadline       time.Time `json:"join_deadline"`
	Mode, Dispatch string
}

type seatView struct {
	ID, Machine, Project, Role, Workspace, State string
	Epoch                                        int `json:"hold_epoch"`
	Hold                                         bool
	Launch                                       *seatLaunch `json:"reservation"`
	Bound                                        string      `json:"bound_session"`
}

type seatData struct {
	Seat   seatView
	Launch seatLaunch
}

func seatStatus(ctx context.Context, c *Client, root, seat string) (Reply, seatView, error) {
	reply, err := c.Call(ctx, Request{Operation: "seat.status", Root: root, Query: map[string]string{"seat": seat}})
	var view seatData
	if err == nil && reply.Code == contract.CodeOK {
		if json.Unmarshal(reply.Data, &view) != nil || view.Seat.ID != seat {
			err = contract.Refuse(contract.CodeResponseInvalid)
		}
	}
	return reply, view.Seat, err
}

// SeatStatus is a pure scoped read for launch-bound attach.
func (c *Client) SeatStatus(ctx context.Context, seat, conversation string) (Reply, error) {
	return c.Call(ctx, Request{Operation: "seat.status", Conversation: conversation, Query: map[string]string{"seat": seat}})
}

func seatChild(cfg Config) launcher.Child {
	child := launcher.Child{SwitchProgram: cfg.AccountSwitchProgram}
	if cfg.LaunchAccount != nil {
		child.Account = *cfg.LaunchAccount
	}
	return child
}

func seatReplyFor(reply Reply, op string) Reply {
	if reply.Operation != op && len(reply.Raw) != 0 {
		var raw map[string]json.RawMessage
		_ = json.Unmarshal(reply.Raw, &raw)
		raw["operation"], reply.Operation = jsonValue(op), op
		reply.Raw = jsonValue(raw)
	}
	return reply
}

type seatChoice struct {
	Number   int     `json:"number"`
	Label    string  `json:"label"`
	Command  *string `json:"command"`
	Approver string  `json:"approver"`
}

func choice(label, command string) seatChoice { return seatChoice{1, label, &command, "operator"} }

func startChoices(seat string, choices ...seatChoice) *contract.Refusal {
	data := map[string]any{"choices": choices}
	if seat != "" {
		data["seat"] = seat
	}
	return contract.Refuse(contract.CodeChoiceRequired).WithData(data)
}

func (c *Client) chooseSeat(ctx context.Context, w writeCommand, mode string) (string, Reply, error) {
	reply, err := c.Call(ctx, Request{Operation: "seat.status", Root: w.Request.Root, Query: map[string]string{
		"menu": "true", "project": w.Options["project"], "role": w.Options["role"],
	}})
	if err != nil || reply.Code != contract.CodeOK {
		return "", seatReplyFor(reply, "seat.start"), err
	}
	var menu struct {
		Fallback bool
		Choices  []struct {
			Number int
			Seat   seatView
		}
	}
	if json.Unmarshal(reply.Data, &menu) != nil {
		return "", Reply{}, contract.Refuse(contract.CodeResponseInvalid)
	}
	if !menu.Fallback && len(menu.Choices) == 1 {
		return menu.Choices[0].Seat.ID, Reply{}, nil
	}
	choices := make([]seatChoice, 0, len(menu.Choices)+1)
	for _, item := range menu.Choices {
		s := item.Seat
		label := fmt.Sprintf("%s / %s / %s (%s)", s.Project, s.Role, s.ID, s.Machine)
		command := "agent-bus start --seat " + s.ID + " --" + mode
		choices = append(choices, seatChoice{item.Number, label, &command, "operator"})
		if w.Stderr != nil {
			fmt.Fprintf(w.Stderr, "%d. %s\n", item.Number, label)
		}
	}
	var n int
	if w.Stdin != nil && len(choices) != 0 {
		line, _ := bufio.NewReader(io.LimitReader(w.Stdin, 64)).ReadString('\n')
		n, _ = strconv.Atoi(strings.TrimSpace(line))
	}
	if n > 0 && n <= len(menu.Choices) && menu.Choices[n-1].Number == n {
		return menu.Choices[n-1].Seat.ID, Reply{}, nil
	}
	return "", Reply{}, startChoices("", append(choices, seatChoice{len(choices) + 1, "Wait", nil, "agent"})...)
}

func checkStart(ctx context.Context, child launcher.Child, input launcher.ChildInput) (string, error) {
	result := invokeSeatChild(child, ctx, "--check", input)
	switch result.Failure {
	case "":
		return result.Endpoint, nil
	case "continuity":
		return "", contract.Refuse(contract.CodeStateConflict)
	case "signin":
		return "", startChoices(input.Seat, choice("Operator signs the provider in as the launch account, in a terminal, then retries the start", child.SignInCommand()), seatChoice{2, "Wait", nil, "agent"})
	case "workspace":
		return "", contract.Refuse(contract.CodeUnsafeLocation).WithData(map[string]string{"role": "workspace", "path": input.Workspace})
	case "unsupported":
		return "", launcher.MissingProgram("terminal", "")
	default:
		return "", launcher.MissingProgram(result.Program, result.Minimum)
	}
}

func dispatchFence(view seatView, id string, epoch int) contract.Code {
	if view.Launch != nil && view.Launch.ID == id {
		if view.Hold {
			return contract.CodeOperatorStopped
		}
		if view.State == "starting" && view.Epoch == epoch {
			return contract.CodeOK
		}
	}
	return contract.CodeStateConflict
}
