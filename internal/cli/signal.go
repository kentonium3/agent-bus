package cli

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
)

const emitRetryEvery, emitRetryFor = 2 * time.Second, 60 * time.Second

// emitPause waits between two tries. Tests replace it to move their clock.
var emitPause = func(ctx context.Context, wait time.Duration) {
	select {
	case <-ctx.Done():
	case <-time.After(wait):
	}
}

// emitSignal reports one level as a host hook. It reads the client
// configuration and the credential file and nothing else: no credential
// store, no attempt record, and it writes no file. The report is stamped
// once, so every retry is the same report and the bus applies it once.
func (c *Client) emitSignal(ctx context.Context, cmd command, req Request, credentialFile string, useRoot bool) (Reply, error) {
	cfg, err := c.local.ReadConfig()
	if err != nil {
		return Reply{}, err
	}
	var endpoint *rootEndpoint
	if useRoot {
		if endpoint, err = readEndpoint(req.Root); err != nil {
			return Reply{}, err
		}
	}
	dst, err := connectTarget(cfg, endpoint, nil)
	if err != nil {
		return Reply{}, err
	}
	bearer, _, err := registrationCredential(credentialFile, nil)
	if err != nil {
		return Reply{}, err
	}
	start := c.clock.Now()
	var body map[string]json.RawMessage
	if json.Unmarshal(req.Body, &body) != nil {
		return Reply{}, contract.Refuse(contract.CodeRequestInvalid)
	}
	body["observed_at"] = jsonValue(contract.FormatTime(start))
	req.Body = jsonValue(body)
	for {
		// A try that is still open when the minute ends counts as unreachable.
		try, cancel := context.WithTimeout(ctx, emitRetryFor-c.clock.Now().Sub(start))
		reply, err := callTarget(try, cmd, req, dst, bearer)
		cancel()
		refusal, _ := errors.AsType[*contract.Refusal](err)
		if refusal != nil && refusal.Code == contract.CodeInterrupted && ctx.Err() == nil {
			refusal = contract.Refuse(contract.CodeBusUnreachable)
			err = refusal
		}
		// Only a bus that can't be reached, or an answer that didn't arrive, is
		// tried again. Every answer the bus gave is final.
		if refusal == nil || refusal.Code != contract.CodeBusUnreachable && refusal.Code != contract.CodeOutcomeUnknown ||
			c.clock.Now().Add(emitRetryEvery).Sub(start) >= emitRetryFor || ctx.Err() != nil {
			return reply, err
		}
		emitPause(ctx, emitRetryEvery)
	}
}

// writeSignalStatus prints signal status as a short table. Producers come
// first, and those that are not valid before the rest, because one of those
// means a hook is broken.
func writeSignalStatus(w io.Writer, data []byte) {
	type policy struct {
		Deliver string
		Step    *int `json:"lead_step_seconds"`
	}
	var status struct {
		Producers []struct {
			ID, Name, Reason string
			Types            []string
			Issued           string `json:"issued_at"`
			Valid            bool
		}
		Types []struct {
			Type           string
			Notice, Urgent policy
		}
		Signals []struct {
			Type, Level, Reported, Deadline string
			Episode                         int
			Expires                         string `json:"expires_at"`
			Short                           bool   `json:"short_warning"`
			Settling                        *struct {
				Level string
				Due   string `json:"due_at"`
			}
			Projects []struct {
				Project, Stage string
				StepEnds       string `json:"lead_step_ends"`
				Told           []struct {
					Session      string
					Acknowledged bool
				}
			}
		}
	}
	_ = json.Unmarshal(data, &status)
	// A row leaves out a field that is empty or is a label with no value.
	row := func(indent string, fields ...string) {
		fields = slices.DeleteFunc(fields, func(field string) bool { return field == "" || strings.HasSuffix(field, " ") })
		fmt.Fprintln(w, indent+strings.Join(fields, "  "))
	}
	section := func(title string, rows int) {
		fmt.Fprintln(w, title)
		if rows == 0 {
			row("  ", "none")
		}
	}
	section("Producers", len(status.Producers))
	for _, valid := range []bool{false, true} {
		for _, p := range status.Producers {
			if state := "NOT VALID: " + p.Reason; p.Valid == valid {
				if valid {
					state = "valid"
				}
				row("  ", p.ID, p.Name, strings.Join(p.Types, ","), state, "issued "+p.Issued)
			}
		}
	}
	section("Types", len(status.Types))
	for _, t := range status.Types {
		urgent := "urgent: " + t.Urgent.Deliver
		if t.Urgent.Step != nil {
			urgent += fmt.Sprintf(", lead step %d s", *t.Urgent.Step)
		}
		row("  ", t.Type, "notice: "+t.Notice.Deliver, urgent)
	}
	section("Signals", len(status.Signals))
	for _, s := range status.Signals {
		pending, short := "", ""
		if s.Settling != nil {
			pending = "settling to " + s.Settling.Level + " at " + s.Settling.Due
		} else if s.Reported != s.Level {
			pending = "reported " + s.Reported
		}
		if s.Short {
			short = "short warning"
		}
		row("  ", s.Type, s.Level, pending, fmt.Sprintf("episode %d", s.Episode), "deadline "+s.Deadline, "expires "+s.Expires, short)
		for _, p := range s.Projects {
			var waiting []string
			for _, told := range p.Told {
				if !told.Acknowledged {
					waiting = append(waiting, told.Session)
				}
			}
			row("    ", p.Project, p.Stage, "lead step ends "+p.StepEnds, fmt.Sprintf("told %d", len(p.Told)),
				"not acknowledged: "+strings.Join(waiting, ", "))
		}
	}
}
