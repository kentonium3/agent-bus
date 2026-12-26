package cli

import (
	"encoding/json"
	"fmt"
	"runtime"
	"strings"
	"time"
)

// questionCommand is a command rendered for the shell of one machine.
type questionCommand struct {
	RunsOn  string `json:"runs_on"`
	Shell   string `json:"shell"`
	Prefix  string `json:"profile_prefix"`
	Command string `json:"command"`
}

// seatQuestions is a seat.questions result. Local is this CLI's own form of a
// choice that runs anywhere.
type seatQuestions struct {
	Questions []struct {
		ID      string `json:"id"`
		Seat    string `json:"seat"`
		Kind    string `json:"kind"`
		Prompt  string `json:"prompt"`
		Choices []struct {
			questionCommand
			Number     int              `json:"number"`
			Label      string           `json:"label"`
			Approver   string           `json:"approver"`
			Navigation bool             `json:"navigation"`
			Local      *questionCommand `json:"local,omitempty"`
		} `json:"choices"`
		Since string `json:"since"`
	} `json:"questions"`
}

// localQuestions adds what only this CLI knows to a seat.questions reply
// (D126). Read from another machine, an operator choice that acts only on
// the server gains a local form in this profile. A choice bound to the seat's
// machine never does. On the seat's machine, a late launch gains what the
// launch journal records. Nothing is probed, sent or run.
func (c *Client) localQuestions(reply Reply) (Reply, error) {
	var data seatQuestions
	cfg, err := c.local.ReadConfig()
	if err != nil || json.Unmarshal(reply.Data, &data) != nil {
		return reply, err
	}
	changed := false
	for i := range data.Questions {
		question := &data.Questions[i]
		for j := range question.Choices {
			choice := &question.Choices[j]
			text := strings.TrimPrefix(strings.TrimPrefix(choice.Command, choice.Prefix), " ")
			portable := strings.HasPrefix(text, "agent-bus project configure ") && (strings.Contains(text, " --approve-intent ") || strings.Contains(text, " --approve-workspace "))
			if choice.RunsOn != cfg.Machine && choice.Approver == "operator" && portable {
				local := questionCommand{RunsOn: cfg.Machine, Shell: "posix", Command: OperatorCommand(c.local.OperatorProfile(), text)}
				if local.Prefix = strings.TrimSuffix(strings.TrimSuffix(local.Command, text), " "); runtime.GOOS == "windows" {
					local.Shell = "powershell"
				}
				choice.Local, changed = &local, true
			}
		}
		if question.Kind == "late_launch" && len(question.Choices) != 0 && question.Choices[0].RunsOn == cfg.Machine {
			evidence := c.launchEvidence(strings.TrimPrefix(question.ID, question.Seat+":"))
			question.Prompt, changed = question.Prompt+evidence, changed || evidence != ""
		}
	}
	if changed {
		reply.Data, reply.Raw = jsonValue(data), nil
	}
	return reply, nil
}

// launchEvidence says what this machine's journal records of a launch, or
// nothing when the journal cannot be read: the cause then stays unknown.
func (c *Client) launchEvidence(id string) string {
	path, unlock, err := c.lockLaunchWithin(id, time.Second)
	if err != nil {
		return ""
	}
	journal, err := readDispatchJournal(path, id)
	unlock()
	if err != nil {
		return ""
	}
	target, dispatch := "no", "none"
	if journal.Target != nil && !journal.Target.attended() {
		target = "yes"
	}
	if journal.End != nil {
		dispatch = journal.End.Outcome
	}
	return " On this machine the launch journal records a tmux target: " + target + "; dispatch: " + dispatch + "."
}

// questionsText is the plain output: each question, then its numbered
// choices in the join menu's format with the exact command to run. A choice
// without a command is a status line with no number, and no line carries an
// approver tag: an operator's command says who runs it (D134).
func questionsText(envelope []byte) string {
	var reply struct{ Data seatQuestions }
	if json.Unmarshal(envelope, &reply) != nil || len(reply.Data.Questions) == 0 {
		return "No questions are pending.\n"
	}
	var text strings.Builder
	for _, question := range reply.Data.Questions {
		fmt.Fprintf(&text, "%s (%s): %s\n", question.ID, question.Kind, question.Prompt)
		for _, choice := range question.Choices {
			if choice.Command == "" {
				fmt.Fprintln(&text, choice.Label)
				continue
			}
			fmt.Fprintf(&text, "%d. %s\n%s\n", choice.Number, choice.Label, choice.Command)
			if choice.Approver == "operator" {
				fmt.Fprintf(&text, "%s\nRuns on %s\n", operatorRunsLine, choice.RunsOn)
			}
			if choice.Local != nil {
				fmt.Fprintf(&text, "%s\nRuns on %s\n", choice.Local.Command, choice.Local.RunsOn)
			}
		}
	}
	return text.String()
}
