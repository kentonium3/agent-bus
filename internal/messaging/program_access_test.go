package messaging

import (
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/storage"
)

type programAccessFixture struct {
	*messagingTest
	policy                ProgramPolicy
	found, current, acked bool
	ackDigest             string
}

func newProgramAccessFixture(t *testing.T) *programAccessFixture {
	f := &programAccessFixture{
		messagingTest: newMessagingTest(t),
		policy: ProgramPolicy{
			ID: "example-program", Digest: strings.Repeat("a", 64), Projects: []string{exampleProject},
			RoleFilter: []ProgramRoles{{Project: exampleProject, Roles: []string{"lead"}}},
		},
		found: true, current: true, acked: true,
	}
	f.ackDigest = f.policy.Digest
	lead := f.sessions[leadID]
	lead.ConversationRef = "example-conversation"
	lead.LeaseDeadline = contract.FormatTime(exampleTime.Add(time.Minute))
	f.sessions[leadID] = lead
	f.service.SetPrograms(f)
	f.service.SetStanding(&fakeStanding{StandingFunc: func(_ *storage.Tx, _ string) (SessionStanding, error) {
		return SessionStanding{Current: f.current}, nil
	}})
	return f
}

func (f *programAccessFixture) Program(_ *storage.Tx, id string) (ProgramPolicy, bool, error) {
	return f.policy, f.found && id == f.policy.ID, nil
}

func (f *programAccessFixture) ProgramAcknowledgement(_ *storage.Tx, _, _ string) (string, bool, error) {
	return f.ackDigest, f.acked, nil
}

func TestProgramEligibility(t *testing.T) {
	cases := []struct {
		risk   string
		change func(*programAccessFixture)
	}{
		{"a missing program policy authorizes delivery", func(f *programAccessFixture) { f.policy.ID = "" }},
		{"a missing session receives program content", func(f *programAccessFixture) { delete(f.sessions, leadID) }},
		{"a gone session receives program content", func(f *programAccessFixture) {
			lead := f.sessions[leadID]
			lead.State = "gone"
			f.sessions[leadID] = lead
		}},
		{"an expired-but-unswept holder receives or reads program content", func(f *programAccessFixture) {
			lead := f.sessions[leadID]
			lead.LeaseDeadline = contract.FormatTime(exampleTime)
			f.sessions[leadID] = lead
		}},
		{"a removed project still receives program content", func(f *programAccessFixture) { f.policy.Projects = []string{"example-other"} }},
		{"a filtered role still receives program content", func(f *programAccessFixture) { f.policy.RoleFilter[0].Roles = []string{"worker"} }},
		{"stale project standing authorizes delivery", func(f *programAccessFixture) { f.current = false }},
		{"stale program standing authorizes delivery", func(f *programAccessFixture) { f.ackDigest = strings.Repeat("b", 64) }},
		{"missing program standing authorizes delivery", func(f *programAccessFixture) { f.acked = false }},
		{"an eligible holder in the same project and role misses delivery", nil},
	}
	for _, tc := range cases {
		t.Run(tc.risk, func(t *testing.T) {
			f := newProgramAccessFixture(t)
			if tc.change != nil {
				tc.change(f)
			}
			f.view(func(tx *storage.Tx) error {
				got, err := f.service.eligible(tx, leadID, f.policy, exampleTime)
				if want := tc.change == nil; err != nil || got != want {
					t.Fatalf("eligible = %v, %v; want %v", got, err, want)
				}
				return nil
			})
		})
	}
}

func TestProgramAccessRefusalOrderProtectsProgramStanding(t *testing.T) {
	f := newProgramAccessFixture(t)
	f.found, f.current, f.acked = false, false, false
	f.policy.RoleFilter[0].Roles = []string{"worker"}
	f.view(func(tx *storage.Tx) error {
		c := &op.Call{Tx: tx, Now: exampleTime, Principal: op.Principal{Kind: op.Session, SessionID: leadID}}
		check := func(read bool, code contract.Code, command string) {
			t.Helper()
			_, err := f.service.access(c, "example-program", read)
			var refusal *contract.Refusal
			if !errors.As(err, &refusal) || refusal.Code != code || refusal.Data != nil || refusal.Command != command {
				t.Fatalf("refusal = %#v, want %s with null data and command %q", err, code, command)
			}
		}
		check(true, contract.CodeNotFound, "")
		f.found = true
		check(true, contract.CodeNotMember, "")
		f.policy.RoleFilter[0].Roles = []string{"lead"}
		check(true, contract.CodeAcknowledgementRequired, "")
		const inspect = "agent-bus governance inspect --conversation example-conversation --scope program:example-program"
		check(false, contract.CodeAcknowledgementRequired, inspect)
		f.current = true
		check(true, contract.CodeAcknowledgementRequired, inspect)
		f.acked = true
		if p, err := f.service.access(c, "example-program", true); err != nil || p.ID != f.policy.ID {
			t.Fatalf("admitted access = %+v, %v", p, err)
		}
		return nil
	})
}

func TestInstructionChangeBodiesContainOnlyUsableCommandsAndMetadata(t *testing.T) {
	f := newProgramAccessFixture(t)
	digest := f.policy.Digest
	for _, tc := range []struct{ scope, body string }{
		{"program:example-program", `The instructions for program:example-program changed (digest ` + digest +
			`). Run "agent-bus governance inspect --conversation example-conversation --scope program:example-program" to read them, then acknowledge with "agent-bus governance acknowledge --conversation example-conversation --scope program:example-program --digest ` + digest + `".`},
		{"project", `The instructions for project changed (digest ` + digest +
			`). Run "agent-bus governance inspect" to read them, then acknowledge with "agent-bus governance acknowledge".`},
	} {
		t.Run(tc.scope, func(t *testing.T) {
			f.update(func(tx *storage.Tx) error {
				id, err := f.service.PublishInstructionChanged(tx, exampleProject, leadID, tc.scope, digest)
				if err != nil {
					return err
				}
				notice, ok, err := f.service.loadMessageByID(tx, id)
				if err != nil {
					return err
				}
				if !ok || notice.Kind != "instruction_changed" || notice.Conversation != exampleProject ||
					!slices.Equal(notice.Recipients, []string{leadID}) || notice.Body != tc.body {
					t.Fatalf("unexpected %s notice: %+v", tc.scope, notice)
				}
				return nil
			})
		})
	}
}
