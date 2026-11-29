package membership

import (
	"flag"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
)

func TestChoiceCommandsVerbatim(t *testing.T) {
	s, store, p := joinStore(t)
	menu, _ := mustJoin(t, s, store, p, 1, joinRequest(""))
	approval, _ := mustJoin(t, s, store, p, 2, joinRequest("lead"))
	ack, _ := mustJoin(t, s, store, p, 3, joinRequest("worker"))
	answer := joinRequest("worker")
	answer["from_intent"] = menu.Intent.ID
	stale := refuseMembership(t, store, p, s.join, answer, contract.CodeChoiceRequired, "", false).Data.(map[string]any)["choices"].([]intentChoice)
	menuCommand := "agent-bus session join --conversation example-conversation --project example-project --role %s --from-intent " + menu.Intent.ID
	ackCommand := "agent-bus governance acknowledge --conversation example-conversation --intent " + ack.Intent.ID + " --digest " + exampleJoinHash
	for _, test := range []struct {
		choice                   intentChoice
		number                   int
		label, command, approver string
	}{
		{menu.Choices[0], 1, "Join example-project as lead", fmt.Sprintf(menuCommand, "lead"), "agent"},
		{menu.Choices[1], 2, "Join example-project as reviewer", fmt.Sprintf(menuCommand, "reviewer"), "agent"},
		{menu.Choices[2], 3, "Join example-project as worker", fmt.Sprintf(menuCommand, "worker"), "agent"},
		{menu.Choices[3], 4, "Wait to be assigned", "", "agent"},
		{approval.Choices[0], 1, "Operator approves this join", "agent-bus project configure --project example-project --approve-intent " + approval.Intent.ID, "operator"},
		{approval.Choices[1], 2, "Wait for approval", "", "agent"},
		{ack.Choices[0], 1, "Acknowledge the presented instructions", ackCommand, "agent"},
		{stale[0], 1, "Read the presented instructions", "agent-bus session join --conversation example-conversation --project example-project --role worker", "agent"},
		{stale[1], 2, "Acknowledge the presented instructions", ackCommand, "agent"},
	} {
		got := test.choice
		if got.Number != test.number || got.Label != test.label || got.Approver != test.approver ||
			(got.Command == nil) != (test.command == "") || got.Command != nil && *got.Command != test.command {
			t.Fatalf("unexpected choice %#v, want command %q", got, test.command)
		}
		if got.Command == nil {
			continue
		}
		words := strings.Fields(*got.Command)
		command := strings.Join(words[:3], " ")
		flags := flag.NewFlagSet(command, flag.ContinueOnError)
		for _, name := range map[string][]string{
			"agent-bus session join":           {"conversation", "project", "role", "from-intent"},
			"agent-bus project configure":      {"project", "approve-intent"},
			"agent-bus governance acknowledge": {"conversation", "intent", "digest"},
		}[command] {
			flags.String(name, "", "")
		}
		if err := flags.Parse(words[3:]); err != nil || flags.NArg() != 0 {
			t.Fatalf("cannot parse %q: %v", *got.Command, err)
		}
	}
}

func TestMenuOpenSlots(t *testing.T) {
	s, store, p := joinStore(t)
	lease := exampleTime.Add(time.Minute)
	seedSession(t, s, store, 1, "gone", "lead", lease)
	seedSession(t, s, store, 2, "left", "reviewer", lease)
	seedSession(t, s, store, 3, "retired", "worker", lease)
	got, warnings := mustJoin(t, s, store, p, 1, joinRequest("lead"))
	if got.Intent.State != intentAvailable || len(warnings) != 1 || warnings[0] != contract.WarnScopeNotFound ||
		len(got.Choices) != 3 || got.Choices[0].Label != "Join example-project as reviewer" ||
		got.Choices[1].Label != "Join example-project as worker" || got.Choices[2].Command != nil {
		t.Fatalf("menu with one full role: %#v, %v", got, warnings)
	}
}
