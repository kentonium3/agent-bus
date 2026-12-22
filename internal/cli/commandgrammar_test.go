package cli

import (
	"encoding/json"
	"maps"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
)

// parseBusCommand parses a command the bus returned with the CLI's own
// grammar, as an agent running it would.
func parseBusCommand(command string) (invocation, *contract.Refusal) {
	args := strings.Fields(command)
	if len(args) == 0 || args[0] != "agent-bus" {
		return invocation{}, contract.Refuse(contract.CodeUsageInvalid)
	}
	return parseArgs(args[1:])
}

// Risk (SC-004, FR-013, agent-bus#258): a command the bus returns does not
// parse, or lacks a required option, and the agent that runs it as given is
// stranded. Every command this mission returns goes through the real grammar.
func TestReturnedCommandsParse(t *testing.T) {
	const (
		project = "example-project"
		session = "s-00000000000000000000000001"
		intent  = "j-00000000000000000000000002"
		ref     = "abcdefghij"
	)
	digest := strings.Repeat("a", 64)
	send, _ := parseArgs([]string{"message", "send", "--attempt", ref})
	// The attempt commands come from their producer. The server commands are
	// table rows, because their producers are unexported in server packages;
	// each row names the server-side test that pins the same exact text.
	replay := withAttempt(localReply("message.send", contract.Refuse(contract.CodeOutcomeUnknown)), send.command, ref, false).Command
	discard := withAttempt(localReply("message.send", contract.Refuse(contract.CodeOutcomeUnknown)), send.command, ref, true).Command
	for _, tc := range []struct {
		command, operation string
		values             map[string]string
	}{
		// The acknowledgement and approval choices wake prints: membership TestChoiceCommandsVerbatim.
		{"agent-bus governance acknowledge --conversation " + wpConversation + " --intent " + intent + " --digest " + digest, "governance.acknowledge",
			map[string]string{"conversation": wpConversation, "intent": intent, "digest": digest}},
		{"agent-bus project configure --project " + project + " --approve-intent " + intent + " --role worker", "project.configure",
			map[string]string{"project": project, "approve-intent": intent, "role": "worker"}},
		{replay, "message.send", map[string]string{"attempt": ref}},
		{discard, "message.send", map[string]string{"attempt": ref, "discard": "true"}},
	} {
		inv, refusal := parseBusCommand(tc.command)
		if refusal != nil || inv.help || inv.operation != tc.operation || len(inv.values) != len(tc.values) {
			t.Errorf("%q: operation %q, values %v, refusal %v", tc.command, inv.operation, inv.values, refusal)
			continue
		}
		for name, want := range tc.values {
			if !slices.Equal(inv.values[name], []string{want}) {
				t.Errorf("%q: --%s = %v, want %q", tc.command, name, inv.values[name], want)
			}
		}
	}
	// Risk (FR-006, FR-007, FR-013): a builder renders a conversation reference
	// that starts with "--" as a separate argument, and the CLI reads it as an
	// option: --help opens help, --seat leaves the conversation with no value.
	// Every builder the mission returns is called with such references.
	for _, conversation := range []string{wpConversation, "--help", "--seat", "-x"} {
		for _, tc := range []struct {
			command, operation string
			values             map[string]string
		}{
			// session_expired, from Authorize and from a program read.
			{core.JoinCommand(conversation), "session.join", nil},
			// The live holder's refusal (D109).
			{core.LeaveCommand(conversation), "session.leave", nil},
			// session_retired (A-6): past the window, slot taken, or removed.
			{core.EnrolCommand(conversation, project, "worker"), "enroll.advance", map[string]string{"project": project, "role": "worker"}},
			// The away note's last line.
			{core.AwayStatusCommand(project, conversation, session), "session.status",
				map[string]string{"project": project, "session": session, "include-departed": "true"}},
		} {
			inv, refusal := parseBusCommand(tc.command)
			if refusal != nil || inv.help || inv.operation != tc.operation || len(inv.values) != len(tc.values)+1 {
				t.Errorf("%q: operation %q, help %v, values %v, refusal %v", tc.command, inv.operation, inv.help, inv.values, refusal)
				continue
			}
			tc.values = maps.Clone(tc.values)
			if tc.values == nil {
				tc.values = map[string]string{}
			}
			tc.values["conversation"] = conversation
			for name, want := range tc.values {
				if !slices.Equal(inv.values[name], []string{want}) {
					t.Errorf("%q: --%s = %v, want %q", tc.command, name, inv.values[name], want)
				}
			}
		}
	}
	// Positive control: the old session_expired command, with no conversation.
	if _, refusal := parseBusCommand("agent-bus session join"); refusal == nil || refusal.Code != contract.CodeUsageInvalid {
		t.Errorf("the bare session join parsed: %v", refusal)
	}
}

// Risk (K-10, R-16 item 9): a replayed attempt the bus refuses with a
// prerequisite command shows the attempt's own replay command instead, so the
// agent replays forever and never runs the prerequisite. The bus's command
// stays the next step and the handle stays in attempt; an uncertain send still
// returns the replay command.
func TestRefusedReplayKeepsBusCommand(t *testing.T) {
	const prerequisite = "agent-bus governance inspect --conversation " + wpConversation
	var requests int
	fixture := wpFake(t, func(r *http.Request) (int, []byte) {
		if requests++; requests == 1 {
			return 201, wpOK("message.send", map[string]any{}) // an unusable success: the outcome is unknown
		}
		refusal := contract.Refuse(contract.CodeAcknowledgementRequired).WithCommand(prerequisite)
		return contract.HTTPStatus(refusal.Code, 201), contract.RefusalEnvelope("message.send", refusal)
	})
	next := func(raw []byte) (command, attempt string) {
		var env struct {
			Attempt  string
			NextStep struct{ Text, Command string } `json:"next_step"`
		}
		if err := json.Unmarshal(raw, &env); err != nil || env.NextStep.Text == "" {
			t.Fatalf("no next step in %s", raw)
		}
		return env.NextStep.Command, env.Attempt
	}
	exit, raw, _ := wpMain(t, "example message", "message", "send", "--conversation", wpConversation, "--kind", "note", "--to", wpSession, "--body-file", "-")
	a := wpAttempt(t, fixture.local, raw)
	if command, _ := next(raw); exit != 3 || command != "agent-bus message send --attempt "+a.Ref {
		t.Fatalf("uncertain send: exit %d, next step %q", exit, command)
	}
	exit, raw, _ = wpMain(t, "", "message", "send", "--attempt", a.Ref)
	command, attempt := next(raw)
	if got := wpAttempt(t, fixture.local, raw); exit != contract.ExitCode(contract.CodeAcknowledgementRequired) ||
		command != prerequisite || attempt != a.Ref || got.State != "pending_reconciliation" {
		t.Fatalf("refused replay: exit %d, next step %q, attempt %q, state %q", exit, command, attempt, got.State)
	}
}
