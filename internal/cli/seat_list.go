package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"github.com/kentonium3/agent-bus/internal/contract"
)

// seatRows is the seat list result: the seats of the operator's status menu,
// as the server serves them.
type seatRows struct {
	Seats []json.RawMessage `json:"seats"`
}

// TextOutput prints one line a seat: its id, phase, session state, pending
// question count and reach.
func (rows seatRows) TextOutput() string {
	lines := make([]string, 0, len(rows.Seats))
	for _, raw := range rows.Seats {
		var seat struct {
			ID, Phase string
			Session   *string `json:"session_state"`
			Questions int
			Reach     struct {
				RunsOn         string `json:"runs_on"`
				Command, Label string
			}
		}
		_ = json.Unmarshal(raw, &seat)
		session, reach := "none", "no reach"
		if seat.Session != nil {
			session = *seat.Session
		}
		if seat.Reach.Command != "" {
			reach = "on " + seat.Reach.RunsOn + ": " + seat.Reach.Command
		} else if seat.Reach.Label != "" {
			reach = seat.Reach.Label
		}
		lines = append(lines, fmt.Sprintf("%s  %s  %s  questions: %d  %s", seat.ID, seat.Phase, session, seat.Questions, reach))
	}
	return strings.Join(lines, "\n")
}

// seatList reads the status menu as the operator (D126). --all includes
// retired seats. Every row carries its count and reach, or the reply is not
// one this command can show.
func seatList(ctx context.Context, opts map[string]string, _ io.Reader) (contract.Result, error) {
	local, err := DefaultLocal()
	if err != nil {
		return contract.Result{}, err
	}
	query := map[string]string{"menu": "true"}
	if opts["all"] != "" {
		query["all"] = "true"
	}
	reply, err := NewClient(local, nil).Call(ctx, Request{Operation: "seat.status", Query: query})
	if err != nil {
		return contract.Result{}, err
	}
	if reply.Code != contract.CodeOK {
		return contract.Result{}, enrollRefusal(reply, "")
	}
	var menu struct {
		Choices []struct{ Seat json.RawMessage }
	}
	rows := seatRows{Seats: []json.RawMessage{}}
	invalid := json.Unmarshal(reply.Data, &menu) != nil
	for _, item := range menu.Choices {
		var seat map[string]json.RawMessage
		_ = json.Unmarshal(item.Seat, &seat) // A null member is present; a missing one is not.
		invalid = invalid || seat["phase"] == nil || seat["session_state"] == nil || seat["questions"] == nil || seat["reach"] == nil
		rows.Seats = append(rows.Seats, item.Seat)
	}
	if invalid {
		return contract.Result{}, contract.Refuse(contract.CodeResponseInvalid)
	}
	return contract.Result{Code: contract.CodeOK, Data: rows}, nil
}
