package messaging

import (
	"errors"
	"reflect"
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

// TestProgramEligibility pins the AD-5 split: an admitted recipient needs a
// live lease and admission only, so stale standing in either scope never hides
// a delivery, while lost admission or lease still excludes the session.
func TestProgramEligibility(t *testing.T) {
	cases := []struct {
		risk   string
		change func(*programAccessFixture)
		want   bool
	}{
		{"a missing program policy authorizes delivery", func(f *programAccessFixture) { f.policy.ID = "" }, false},
		{"a missing session receives program content", func(f *programAccessFixture) { delete(f.sessions, leadID) }, false},
		{"a gone session receives program content", func(f *programAccessFixture) {
			lead := f.sessions[leadID]
			lead.State = "gone"
			f.sessions[leadID] = lead
		}, false},
		{"an expired-but-unswept holder receives or reads program content", func(f *programAccessFixture) {
			lead := f.sessions[leadID]
			lead.LeaseDeadline = contract.FormatTime(exampleTime)
			f.sessions[leadID] = lead
		}, false},
		{"a removed project still receives program content", func(f *programAccessFixture) { f.policy.Projects = []string{"example-other"} }, false},
		{"a filtered role still receives program content", func(f *programAccessFixture) { f.policy.RoleFilter[0].Roles = []string{"worker"} }, false},
		{"stale project standing hides a delivery", func(f *programAccessFixture) { f.current = false }, true},
		{"stale program standing hides a delivery", func(f *programAccessFixture) { f.ackDigest = strings.Repeat("b", 64) }, true},
		{"missing program standing hides a delivery", func(f *programAccessFixture) { f.acked = false }, true},
		{"an eligible holder in the same project and role misses delivery", nil, true},
	}
	for _, tc := range cases {
		t.Run(tc.risk, func(t *testing.T) {
			f := newProgramAccessFixture(t)
			if tc.change != nil {
				tc.change(f)
			}
			f.view(func(tx *storage.Tx) error {
				got, err := f.service.admitted(tx, leadID, f.policy, exampleTime)
				if err != nil || got != tc.want {
					t.Fatalf("admitted = %v, %v; want %v", got, err, tc.want)
				}
				return nil
			})
		})
	}
}

// TestProgramAccessRefusalOrderProtectsProgramStanding guards the participant
// gate: admission is checked before acknowledgement, project standing plays no
// part (AD-4), and the refusal names the stale party only in data.stale (FR-005).
func TestProgramAccessRefusalOrderProtectsProgramStanding(t *testing.T) {
	f := newProgramAccessFixture(t)
	f.found, f.current, f.acked = false, false, false
	f.policy.RoleFilter[0].Roles = []string{"worker"}
	f.view(func(tx *storage.Tx) error {
		c := &op.Call{Tx: tx, Now: exampleTime, Principal: op.Principal{Kind: op.Session, SessionID: leadID}}
		check := func(code contract.Code, wantData any, command string) {
			t.Helper()
			_, err := f.service.access(c, "example-program")
			var refusal *contract.Refusal
			if !errors.As(err, &refusal) || refusal.Code != code || !reflect.DeepEqual(refusal.Data, wantData) || refusal.Command != command {
				t.Fatalf("refusal = %#v, want %s with data %v and command %q", err, code, wantData, command)
			}
		}
		check(contract.CodeNotFound, nil, "")
		f.found = true
		check(contract.CodeNotMember, nil, "")
		f.policy.RoleFilter[0].Roles = []string{"lead"}
		const inspect = "agent-bus governance inspect --conversation example-conversation --scope program:example-program"
		stale := data{"stale": []data{{"session": leadID, "role": "lead", "scope": "program:example-program"}}}
		check(contract.CodeAcknowledgementRequired, stale, inspect)
		f.acked = true
		if p, err := f.service.access(c, "example-program"); err != nil || p.ID != f.policy.ID {
			t.Fatalf("participant with stale project standing = %+v, %v", p, err)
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
