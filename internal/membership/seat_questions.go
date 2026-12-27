package membership

import (
	"cmp"
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/storage"
)

// The fixed texts of a seat question (D126). The server holds no launch
// evidence, so a late launch's cause is reported as unknown.
const (
	approvalPrompt       = "A join for this seat is waiting for the operator's approval."
	workspacePrompt      = "A join for this seat is waiting for a workspace."
	lateLaunchPrompt     = "The seat's launch did not join before its deadline; the cause is unknown."
	sessionLostPrompt    = "The seat's session is lost."
	unknownHistoryPrompt = "The seat's session is retired and the bus has no record of why. On a new start the recorded conversation is replaced and the old one is not resumed."

	attachLabel  = "Open the seat's terminal"
	restartLabel = "Restart the seat"
	stopLabel    = "Stop the seat's session"
	newLabel     = "Start a new conversation on this seat"
)

// seatCommand is a command rendered for the shell of the seat's machine.
type seatCommand struct {
	RunsOn  string `json:"runs_on"`
	Shell   string `json:"shell"`
	Prefix  string `json:"profile_prefix"`
	Command string `json:"command"`
}

type questionChoice struct {
	seatCommand
	Number     int    `json:"number"`
	Label      string `json:"label"`
	Approver   string `json:"approver"`
	Navigation bool   `json:"navigation"`
}

// seatQuestion is a decision a seat waits on. It is derived on each read from
// the seat, its sessions and its pending intents, and never stored (C-001).
type seatQuestion struct {
	ID      string           `json:"id"`
	Seat    string           `json:"seat"`
	Kind    string           `json:"kind"`
	Prompt  string           `json:"prompt"`
	Choices []questionChoice `json:"choices"`
	Since   string           `json:"since"`
}

// intentIndex holds the intents that wait on an approval or a workspace, by
// launch and by agent and conversation. One scan builds it for a whole read.
type intentIndex struct {
	byLaunch       map[string][]intentRecord
	byConversation map[[2]string][]intentRecord
}

var seatIntentScan = scanIntents

func (s *Service) pendingIntents(tx *storage.Tx) (*intentIndex, error) {
	idx := &intentIndex{map[string][]intentRecord{}, map[[2]string][]intentRecord{}}
	return idx, seatIntentScan(s.owned.In(tx), func(r intentRecord) error {
		if r.Scope == nil || r.State != intentApproval && r.State != intentWorkspace {
			return nil
		}
		if r.LaunchID != nil {
			idx.byLaunch[*r.LaunchID] = append(idx.byLaunch[*r.LaunchID], r)
		}
		key := [2]string{r.Principal.Agent, r.ConversationRef}
		idx.byConversation[key] = append(idx.byConversation[key], r)
		return nil
	})
}

// command renders a command for the seat's machine. An operator command
// carries the prefix of the seat's recorded operator profile (C-6).
func (r seatRecord) command(operator bool, text string) seatCommand {
	powershell := r.Backend == "attended" && r.Workspace != nil && !strings.HasPrefix(*r.Workspace, "/")
	out := seatCommand{RunsOn: r.Machine, Shell: "posix", Command: text}
	if powershell {
		out.Shell = "powershell"
	}
	if operator {
		out.Command = core.OperatorCommand((*core.OperatorProfile)(r.OperatorProfile), powershell, text)
		out.Prefix = strings.TrimSuffix(strings.TrimSuffix(out.Command, text), " ")
	}
	return out
}

func (r seatRecord) choice(number int, label, approver, text string) questionChoice {
	return questionChoice{seatCommand: r.command(approver == "operator", text), Number: number, Label: label, Approver: approver}
}

// seatQuestions derives the seat's pending questions at c.Now (D126). A
// missed join deadline is the only question while it applies. Nothing is
// written.
func (s *Service) seatQuestions(c *op.Call, r seatRecord, idx *intentIndex) ([]seatQuestion, error) {
	questions := []seatQuestion{}
	condition := func(kind, id, prompt, since string, choices ...questionChoice) {
		questions = append(questions, seatQuestion{ID: r.ID + ":" + id, Seat: r.ID, Kind: kind, Prompt: prompt, Choices: choices, Since: since})
	}
	launchID := ""
	if launch := r.Reservation; launch != nil {
		launchID = launch.ID
		deadline, err := contract.ParseTime(launch.Deadline)
		if err != nil {
			return nil, err
		}
		// Seat mutations name the launch and hold epoch they were offered on.
		pins := fmt.Sprintf(" --seat %s --launch %s --epoch %d", r.ID, launch.ID, r.HoldEpoch)
		var choices []questionChoice
		if r.BoundSession == nil && r.Backend == "terminal" {
			choices = append(choices, r.choice(1, attachLabel, "operator", "agent-bus seat attach --seat "+r.ID))
			choices[0].Navigation = true
		}
		choices = append(choices, r.choice(len(choices)+1, restartLabel, "operator", "agent-bus start"+pins),
			r.choice(len(choices)+2, stopLabel, "operator", "agent-bus session stop"+pins))
		switch {
		case r.BoundSession == nil && !deadline.After(c.Now):
			condition("late_launch", launch.ID, lateLaunchPrompt, launch.Deadline, choices...)
			return questions, nil
		case r.BoundSession != nil:
			// Lost is the bound session's effective state: an uncertain seat
			// with a live session has lost nothing.
			session, found, err := s.loadSession(c.Tx, *r.BoundSession)
			if err == nil && found {
				_, err = s.effective(c.Tx, &session, c.Now)
			}
			if err != nil {
				return nil, err
			}
			if found && (session.State == "gone" || session.State == "retired") {
				// The lapse or stop point, which a rule retirement keeps. A
				// removal while live is dated by the removal.
				since := session.LeaseDeadline
				if end := session.Retirement; end != nil && end.Cause == "deliberate" && end.At < since {
					since = end.At
				}
				condition("session_lost", launch.ID, sessionLostPrompt, since, choices...)
			}
		}
	}
	// The owner is the bound session, or for an unbound seat the one session
	// it launched. A newer hand-joined session of another agent on the same
	// reference is never the owner (S1).
	var owner sessionRecord
	var found bool
	var err error
	if r.BoundSession != nil {
		owner, found, err = s.loadSession(c.Tx, *r.BoundSession)
	} else {
		owner, found, err = s.seatOwnSession(c.Tx, r)
	}
	if err != nil {
		return nil, err
	}
	// Unknown history: only the operator's explicit new start leaves it.
	if r.State == "vacant" && r.BoundSession == nil && found && owner.State == "retired" && owner.Retirement == nil {
		condition("session_lost", owner.ID, unknownHistoryPrompt, owner.UpdatedAt, r.choice(1, newLabel, "operator", "agent-bus start --seat "+r.ID+" --new"))
	}
	// The seat owns an intent of its current launch, and one of its owner's
	// agent on its recorded conversation.
	owned := slices.Clone(idx.byLaunch[launchID])
	if found && r.ConversationRef != nil {
		for _, intent := range idx.byConversation[[2]string{owner.Agent, *r.ConversationRef}] {
			if intent.LaunchID == nil || *intent.LaunchID != launchID {
				owned = append(owned, intent)
			}
		}
	}
	slices.SortFunc(owned, func(a, b intentRecord) int {
		return cmp.Or(cmp.Compare(a.CreatedAt, b.CreatedAt), cmp.Compare(a.ID, b.ID))
	})
	for _, intent := range owned {
		question := seatQuestion{ID: intent.ID, Seat: r.ID, Kind: "approval", Prompt: approvalPrompt, Since: intent.CreatedAt}
		source := approvalChoices(intent)
		if intent.State == intentWorkspace {
			question.Kind, question.Prompt, source = "workspace", workspacePrompt, workspaceChoices(intent)
		}
		for _, choice := range source {
			// A "Wait" has no command; reading again is the refresh. The
			// others keep their numbers, and the agent's are the seat's.
			if choice.Command != nil {
				approver := "seat"
				if choice.Approver == "operator" {
					approver = "operator"
				}
				question.Choices = append(question.Choices, r.choice(choice.Number, choice.Label, approver, *choice.Command))
			}
		}
		questions = append(questions, question)
	}
	return questions, nil
}

// seatQuestionsRead serves seat.questions. Only the operator and the seat's
// bound session read a seat's questions (S1); reading them grants nothing.
func (s *Service) seatQuestionsRead(c *op.Call) (contract.Result, error) {
	r, err := s.seat(c.Tx, c.Query["seat"])
	if err != nil || r.ID == "" {
		return contract.Result{}, missingSeat(err)
	}
	if c.Principal.Kind != op.Operator && (r.BoundSession == nil || *r.BoundSession != c.Principal.SessionID) {
		return contract.Result{}, seatForbidden("session")
	}
	idx, err := s.pendingIntents(c.Tx)
	if err != nil {
		return contract.Result{}, err
	}
	questions, err := s.seatQuestions(c, r, idx)
	return contract.Result{Code: contract.CodeOK, Data: map[string]any{"questions": questions}}, err
}

// fillQuestions sets the question count and the reach on an operator's seat
// view. The menu passes its one index; a single read builds its own.
func (s *Service) fillQuestions(c *op.Call, r seatRecord, entry *seatEntry, idx *intentIndex) (err error) {
	if idx == nil {
		if idx, err = s.pendingIntents(c.Tx); err != nil {
			return err
		}
	}
	questions, err := s.seatQuestions(c, r, idx)
	entry.Questions, entry.Reach = len(questions), r.reach()
	// A join seat is never started (joinSeatKept), so it offers no command.
	if joined, jerr := s.isJoinSeat(c.Tx, r.ID); jerr != nil || joined {
		entry.Reach, err = json.RawMessage("null"), cmp.Or(err, jerr)
	}
	return err
}

// reach is how the operator gets to the seat's agent, on the seat's machine.
func (r seatRecord) reach() any {
	launch := r.Reservation
	switch {
	case r.Backend == "hosted" || r.State == "retired":
		return json.RawMessage("null") // explicit, not omitted; a retired seat cannot start
	case r.Backend == "attended" && launch != nil && launch.Process == "alive":
		return map[string]any{"runs_on": r.Machine, "command": nil, "label": "The foreground terminal on " + r.Machine}
	case r.Backend == "terminal" && launch != nil && r.State != "vacant" && launch.Process != "absent":
		return r.command(true, "agent-bus seat attach --seat "+r.ID)
	}
	return r.command(true, "agent-bus start --seat "+r.ID)
}
