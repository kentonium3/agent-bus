package membership

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/api/op"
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
			return []core.ProjectRole{{Project: project, Role: role, Limit: 1}, {Project: project, Role: "full", Limit: 0}}, nil
		},
	}
	intent := intentRecord{
		RecordMeta:      storage.RecordMeta{ID: "j-" + strings.Repeat("a", 26)},
		ConversationRef: strings.Repeat("c", 128),
	}
	var choices []intentChoice
	var full []fullRole
	mustView(t, store, func(tx *storage.Tx) error {
		var err error
		choices, full, err = s.joinMenu(tx, intent)
		return err
	})
	if len(full) != 1 || len(full[0].Message) > 300 || len(full[0].Command) > 400 {
		t.Fatalf("full role exceeds its contract lengths: %#v", full)
	}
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
	if got.Intent.State != intentAvailable || len(warnings) != 1 || warnings[0] != (contract.Warning{Code: contract.WarnScopeNotFound}) ||
		len(got.Choices) != 3 || got.Choices[0].Label != "Join example-project as reviewer" ||
		got.Choices[1].Label != "Join example-project as worker" || got.Choices[2].Command != nil {
		t.Fatalf("menu with one full role: %#v, %v", got, warnings)
	}
	// Risk: a menu offers the slot an away session still holds (D109).
	seedSession(t, s, store, 4, "away", "worker", lease)
	mustView(t, store, func(tx *storage.Tx) error {
		choices, _, err := s.joinMenu(tx, intentRecord{ConversationRef: "example-conversation"})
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

func wantFullRole(role string, holders, limit int) fullRole {
	return fullRole{Project: exampleProject, Role: role, Limit: limit, Holders: holders,
		Message:  fmt.Sprintf("All slots for %s in example-project are held (%d of %d). The limit is an admin setting.", role, holders, limit),
		Command:  "agent-bus session status --project example-project",
		Approver: "operator"}
}

func choiceLabels(choices []intentChoice) []string {
	labels := make([]string, 0, len(choices))
	for _, choice := range choices {
		labels = append(labels, choice.Label)
	}
	return labels
}

// Risk guarded: a role that is full vanishes from the menu with no reason
// (agent-bus#257). Every path that returns a menu must name the full role
// with its limit, its holders and the command that lists them (FR-006, FR-007).
func TestFullRoleIsReportedOnEveryMenuPath(t *testing.T) {
	wantFull := []fullRole{wantFullRole("lead", 1, 1)}
	wantLabels := []string{"Join example-project as reviewer", "Join example-project as worker", "Wait to be assigned"}
	fillLead := func(t *testing.T, s *Service, store *storage.Store) {
		seedSession(t, s, store, 1, "gone", "lead", exampleTime.Add(time.Minute))
	}
	check := func(t *testing.T, state string, choices []intentChoice, full any) {
		t.Helper()
		if state != intentAvailable || !reflect.DeepEqual(choiceLabels(choices), wantLabels) || !reflect.DeepEqual(full, wantFull) {
			t.Fatalf("state %s, choices %v, full roles %#v; want the menu without lead and %#v", state, choiceLabels(choices), full, wantFull)
		}
	}
	checkRefusal := func(t *testing.T, r *contract.Refusal) {
		t.Helper()
		data := r.Data.(map[string]any)
		check(t, data["intent"].(core.IntentView).State, data["choices"].([]intentChoice), data["full_roles"])
	}
	t.Run("new join", func(t *testing.T) {
		s, store, p := joinStore(t)
		fillLead(t, s, store)
		got, _ := mustJoin(t, s, store, p, 1, joinRequest("lead"))
		check(t, got.Intent.State, got.Choices, got.FullRoles)
	})
	t.Run("pinned read", func(t *testing.T) {
		s, store, p := joinStore(t)
		menu, _ := mustJoin(t, s, store, p, 1, joinRequest(""))
		fillLead(t, s, store)
		got, _ := mustJoin(t, s, store, p, 2, pinnedJoinRequest(menu.Intent.ID))
		check(t, got.Intent.State, got.Choices, got.FullRoles)
	})
	for name, answer := range map[string]struct {
		older  bool
		choice string
		code   contract.Code
	}{
		"outdated answer":              {true, "", contract.CodeChoiceRequired},
		"outdated offer answer":        {true, "accept_offer", contract.CodeStateConflict},
		"offer answer to a plain menu": {false, "accept_offer", contract.CodeChoiceRequired},
	} {
		t.Run(name, func(t *testing.T) {
			s, store, p := joinStore(t)
			old, _ := mustJoin(t, s, store, p, 1, joinRequest(""))
			mustJoin(t, s, store, p, 2, joinRequest("worker"))
			menuBody := joinRequest("")
			menuBody["bearer_sha256"] = exampleOtherHash
			latest, _ := mustJoin(t, s, store, p, 3, menuBody)
			fillLead(t, s, store)
			body := joinRequest("worker")
			body["from_intent"] = latest.Intent.ID
			if answer.older {
				body["from_intent"] = old.Intent.ID
			}
			if answer.choice != "" {
				body["choice"] = answer.choice
			}
			checkRefusal(t, refuseMembership(t, store, p, s.join, body, answer.code, "", false))
		})
	}
	t.Run("declined offer", func(t *testing.T) {
		s, store, p := joinStore(t)
		menu, _ := mustJoin(t, s, store, p, 1, joinRequest(""))
		if _, err := callMembership(t, store, op.Principal{Kind: op.Operator}, exampleTime.Add(2*time.Second), s.offer, map[string]any{
			"selection": selectionHandle(exampleProject, menu.Intent.ID), "project": exampleProject, "role": "worker",
		}); err != nil {
			t.Fatal(err)
		}
		fillLead(t, s, store)
		decline := joinRequest("")
		decline["project"], decline["role"] = exampleProject, "worker"
		decline["from_intent"], decline["choice"] = menu.Intent.ID, "decline_offer"
		got, _ := mustJoin(t, s, store, p, 3, decline)
		check(t, got.Intent.State, got.Choices, got.FullRoles)
	})
	t.Run("slot lost during acknowledgement", func(t *testing.T) {
		s, store, p := joinStore(t)
		intent, _ := mustJoin(t, s, store, p, 1, joinRequest("lead"))
		enableApproval(t, s, store, intent.Intent.ID)
		fillLead(t, s, store)
		checkRefusal(t, refuseMembership(t, store, p, s.acknowledge, ackRequest(intent.Intent.ID), contract.CodeChoiceRequired, "", true))
	})
}

// Risk guarded: a limit of zero is reported as open or with a wrong count.
func TestFullRoleWithLimitZero(t *testing.T) {
	s, store, p := joinStore(t)
	s.deps.Policies.(*fakePolicies).RolesFunc = func(*storage.Tx) ([]core.ProjectRole, error) {
		return []core.ProjectRole{{Project: exampleProject, Role: "worker", Limit: 0}}, nil
	}
	got, _ := mustJoin(t, s, store, p, 1, joinRequest(""))
	want := wantFullRole("worker", 0, 0)
	if len(got.FullRoles) != 1 || got.FullRoles[0] != want || !strings.Contains(want.Message, "(0 of 0)") ||
		!reflect.DeepEqual(choiceLabels(got.Choices), []string{"Wait to be assigned"}) {
		t.Fatalf("limit-zero menu = %#v, %v", got.FullRoles, choiceLabels(got.Choices))
	}
}

// Risk guarded: an agent that has never joined sees an empty menu with no
// reason when every role is taken (lead ruling R-08: names, limits and holder
// counts are shown to any registered agent).
func TestFreshAgentSeesEveryFullRole(t *testing.T) {
	s, store, _ := joinStore(t)
	for n, role := range []string{"lead", "reviewer", "worker"} {
		seedSession(t, s, store, n+1, "idle", role, exampleTime.Add(time.Minute))
	}
	fresh := op.Principal{Kind: op.Base, CredentialID: exampleID('c', 7)}
	mustUpdate(t, store, exampleTime, func(tx *storage.Tx) error {
		var err error
		fresh.AgentID, err = s.CreateAgent(tx, core.AgentSpec{BaseID: fresh.CredentialID, Machine: "example", Provider: "codex", Model: "example"})
		return err
	})
	body := joinRequest("")
	body["conversation_ref"] = "fresh-conversation"
	got, _ := mustJoin(t, s, store, fresh, 1, body)
	want := []fullRole{wantFullRole("lead", 1, 1), wantFullRole("reviewer", 1, 1), wantFullRole("worker", 1, 1)}
	if !reflect.DeepEqual(got.FullRoles, want) || !reflect.DeepEqual(choiceLabels(got.Choices), []string{"Wait to be assigned"}) {
		t.Fatalf("menu of a full project = %#v, %v", got.FullRoles, choiceLabels(got.Choices))
	}
	raw, err := json.Marshal(got)
	if err != nil || strings.Contains(string(raw), `"s-`) || strings.Contains(string(raw), "example-conversation") {
		t.Fatalf("a full-role menu names a session or another conversation: %s, %v", raw, err)
	}
}

// Risk guarded: the operator runs the full role's command and the list does
// not match the sessions that were counted (User Story 2 scenario 2). The
// holders of a role are the session.status entries with that role, through
// lease expiry, leave and retirement.
func TestFullRoleHoldersAreTheStatusEntries(t *testing.T) {
	s, store, p := joinStore(t)
	policies := s.deps.Policies.(*fakePolicies)
	policies.ProjectFunc = func(_ *storage.Tx, project string) (bool, error) { return project == exampleProject, nil }
	policies.RolesFunc = func(*storage.Tx) ([]core.ProjectRole, error) {
		return []core.ProjectRole{{Project: exampleProject, Role: "lead", Limit: 1}, {Project: exampleProject, Role: "worker", Limit: 2}}, nil
	}
	lease := exampleTime.Add(time.Minute)
	seedSession(t, s, store, 1, "idle", "lead", lease.Add(time.Hour))
	first := seedSession(t, s, store, 2, "idle", "worker", lease)
	second := seedSession(t, s, store, 3, "working", "worker", lease.Add(time.Hour))
	at := 0
	check := func(stage string, wantWorkers ...string) {
		t.Helper()
		at++
		menu, _ := mustJoin(t, s, store, p, 100+at, joinRequest(""))
		listed := map[string][]string{}
		mustView(t, store, func(tx *storage.Tx) error {
			result, err := s.status(&op.Call{Tx: tx, Principal: op.Principal{Kind: op.Operator}, Query: map[string]string{"project": exampleProject}})
			if err != nil {
				return err
			}
			for _, item := range result.Data.(map[string]any)["sessions"].([]any) {
				view := item.(core.SessionView)
				listed[view.Role] = append(listed[view.Role], view.ID)
			}
			return nil
		})
		slices.Sort(listed["worker"])
		if !slices.Equal(listed["worker"], wantWorkers) {
			t.Fatalf("%s: session.status lists workers %v, want %v", stage, listed["worker"], wantWorkers)
		}
		full := map[string]int{}
		for _, role := range menu.FullRoles {
			if role.Command != "agent-bus session status --project example-project" {
				t.Fatalf("%s: command %q", stage, role.Command)
			}
			full[role.Role] = role.Holders
		}
		for role, limit := range map[string]int{"lead": 1, "worker": 2} {
			holders, isFull := full[role]
			if isFull != (len(listed[role]) >= limit) || isFull && holders != len(listed[role]) {
				t.Fatalf("%s: %s full=%t with %d holders, but session.status lists %v", stage, role, isFull, holders, listed[role])
			}
		}
	}
	check("both live", first, second)
	mustUpdate(t, store, lease, func(tx *storage.Tx) error {
		return s.Apply(tx, core.Due{Deadline: lease, Rule: core.RuleSessionLease, Subject: first})
	})
	// D109: the lapse makes the session away; it keeps its slot and its entry.
	check("one away", first, second)
	mustUpdate(t, store, lease.Add(time.Second), func(tx *storage.Tx) error {
		_, err := s.leave(&op.Call{Tx: tx, Now: tx.Now(), Principal: op.Principal{Kind: op.Session, SessionID: second}})
		return err
	})
	check("one left", first)
	third := seedSession(t, s, store, 4, "idle", "worker", lease.Add(time.Hour))
	check("refilled", first, third)
	held := lease.Add(AwayHold)
	mustUpdate(t, store, held, func(tx *storage.Tx) error {
		return s.Apply(tx, core.Due{Deadline: held, Rule: core.RuleAwayHold, Subject: first})
	})
	check("one gone", first, third)
	retirement := held.Add(604800 * time.Second)
	mustUpdate(t, store, retirement, func(tx *storage.Tx) error {
		return s.Apply(tx, core.Due{Deadline: retirement, Rule: core.RuleRetirement, Subject: first})
	})
	check("one retired", third)
}

// Risk guarded: a refusal on any operation carries full_roles without an
// available intent beside it (R2-6). The shared refusal data, which every
// envelope uses, accepts the list only next to an intent in state available.
func TestRefusalFullRolesNeedAnAvailableIntent(t *testing.T) {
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
	schema, err := compiler.Compile("urn:agent-bus:contract:common:1#/$defs/refusal_data")
	if err != nil {
		t.Fatal(err)
	}
	intent := func(state string) core.IntentView {
		return core.IntentView{ID: "j-" + strings.Repeat("0", 26), State: state, Deadline: "2026-01-02T00:00:00.000Z"}
	}
	for name, tc := range map[string]struct {
		data  map[string]any
		valid bool
	}{
		"available intent":      {map[string]any{"intent": intent(intentAvailable), "choices": []intentChoice{}, "full_roles": []fullRole{wantFullRole("lead", 1, 1)}}, true},
		"no list":               {map[string]any{"intent": intent(intentOffered), "choices": []intentChoice{}}, true},
		"no intent":             {map[string]any{"full_roles": []fullRole{}}, false},
		"intent in other state": {map[string]any{"intent": intent(intentOffered), "choices": []intentChoice{}, "full_roles": []fullRole{}}, false},
	} {
		t.Run(name, func(t *testing.T) {
			raw, err := json.Marshal(tc.data)
			if err != nil {
				t.Fatal(err)
			}
			value, err := jsonschema.UnmarshalJSON(strings.NewReader(string(raw)))
			if err != nil {
				t.Fatal(err)
			}
			if err := schema.Validate(value); (err == nil) != tc.valid {
				t.Fatalf("%s: valid = %t, want %t (%v)", raw, err == nil, tc.valid, err)
			}
		})
	}
}
