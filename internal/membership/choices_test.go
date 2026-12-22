package membership

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/storage"
	"github.com/santhosh-tekuri/jsonschema/v6"
)

const choiceSchemaID = "urn:agent-bus:contract:common:1#/$defs/choice"

func assertChoiceSchema(t *testing.T, choices []intentChoice) {
	t.Helper()
	file, err := os.Open("../../docs/design/slice-1-contracts/schemas/common.schema.json")
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	document, err := jsonschema.UnmarshalJSON(file)
	if err != nil {
		t.Fatal(err)
	}
	compiler := jsonschema.NewCompiler()
	if err := compiler.AddResource(document.(map[string]any)["$id"].(string), document); err != nil {
		t.Fatal(err)
	}
	schema, err := compiler.Compile(choiceSchemaID)
	if err != nil {
		t.Fatal(err)
	}
	for _, choice := range choices {
		raw, err := json.Marshal(choice)
		if err != nil {
			t.Fatal(err)
		}
		value, err := jsonschema.UnmarshalJSON(strings.NewReader(string(raw)))
		if err != nil {
			t.Fatal(err)
		}
		if err := schema.Validate(value); err != nil {
			t.Errorf("choice %d fails %s: %v", choice.Number, choiceSchemaID, err)
		}
	}
}

func TestMaxLengthMenuCommand(t *testing.T) {
	s, store := sessionStore(t)
	project, role := strings.Repeat("p", 48), strings.Repeat("r", 48)
	s.deps.Policies = &fakePolicies{
		RolesFunc: func(*storage.Tx) ([]core.ProjectRole, error) {
			return []core.ProjectRole{{Project: project, Role: role, Limit: 1}}, nil
		},
	}
	intent := intentRecord{
		RecordMeta:      storage.RecordMeta{ID: "j-" + strings.Repeat("a", 26)},
		ConversationRef: strings.Repeat("c", 128),
	}
	var choices []intentChoice
	mustView(t, store, func(tx *storage.Tx) error {
		var err error
		choices, err = s.menuChoices(tx, intent)
		return err
	})
	if len(choices) != 2 || choices[0].Command == nil {
		t.Fatalf("expected a join command and a wait choice, got %#v", choices)
	}
	if length := len(*choices[0].Command); length > 400 || length != 324 {
		t.Errorf("menu command length = %d, want 324 within the 400-character limit", length)
	}
	assertChoiceSchema(t, choices)
}

func TestChoiceCommandsVerbatim(t *testing.T) {
	s, store, p := joinStore(t)
	menu, _ := mustJoin(t, s, store, p, 1, joinRequest(""))
	approval, _ := mustJoin(t, s, store, p, 2, joinRequest("lead"))
	ack, _ := mustJoin(t, s, store, p, 3, joinRequest("worker"))
	answer := joinRequest("worker")
	answer["from_intent"] = menu.Intent.ID
	stale := refuseMembership(t, store, p, s.join, answer, contract.CodeChoiceRequired, "", false).Data.(map[string]any)["choices"].([]intentChoice)
	menuCommand := "agent-bus session join --conversation example-conversation --project example-project --role %s --from-intent " + menu.Intent.ID
	// The acknowledgement and approval commands are parsed by cli
	// TestReturnedCommandsParse (the choice rows).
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
		{approval.Choices[0], 1, "Operator approves this join", "agent-bus project configure --project example-project --approve-intent " + approval.Intent.ID + " --role lead", "operator"},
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
			"agent-bus project configure":      {"project", "approve-intent", "role"},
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
	// Risk: a menu offers the slot an away session still holds (D109).
	seedSession(t, s, store, 4, "away", "worker", lease)
	mustView(t, store, func(tx *storage.Tx) error {
		choices, err := s.menuChoices(tx, intentRecord{ConversationRef: "example-conversation"})
		if err != nil || len(choices) != 2 || choices[0].Label != "Join example-project as reviewer" {
			t.Fatalf("menu with an away worker = %#v, %v", choices, err)
		}
		return nil
	})
}

func TestMaxLengthSliceTwoChoiceCommands(t *testing.T) {
	r := intentRecord{
		RecordMeta:      storage.RecordMeta{ID: exampleID('j', 123)},
		ConversationRef: strings.Repeat("c", 128),
		Scope:           &core.IntentScope{Project: strings.Repeat("p", 48), Role: strings.Repeat("r", 48)},
	}
	for _, choices := range [][]intentChoice{offerChoices(r), workspaceChoices(r)} {
		assertChoiceSchema(t, choices)
		for _, choice := range choices {
			if choice.Command == nil || len(*choice.Command) > 400 {
				t.Fatalf("invalid command for %q: %v", choice.Label, choice.Command)
			}
		}
	}
}
