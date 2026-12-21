package messaging

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/governance/admission"
	"github.com/kentonium3/agent-bus/internal/storage"
)

type ProgramPolicy struct {
	ID, Digest string
	Projects   []string
	RoleFilter []ProgramRoles
}

type ProgramRoles = admission.Entry

type Programs interface {
	Program(tx *storage.Tx, id string) (ProgramPolicy, bool, error)
	ProgramAcknowledgement(tx *storage.Tx, sessionID, programID string) (digest string, ok bool, err error)
}

func programOf(conversation string) (string, bool) {
	return strings.CutPrefix(conversation, "program:")
}

func programInspectCommand(conversation, scope string) string {
	return fmt.Sprintf("agent-bus governance inspect --conversation %s --scope %s", conversation, scope)
}

func (s *Service) programAcknowledged(tx *storage.Tx, sessionID string, p ProgramPolicy) (bool, error) {
	digest, ok, err := s.deps.Programs.ProgramAcknowledgement(tx, sessionID, p.ID)
	return ok && digest == p.Digest, err
}

// admitted reports whether a session may receive program content: a live
// lease and program admission for its project and role. No acknowledgement
// standing is needed, so a message addressed to the seat is never hidden
// (AD-5); project standing gates nothing (AD-4).
func (s *Service) admitted(tx *storage.Tx, sessionID string, p ProgramPolicy, now time.Time) (bool, error) {
	if p.ID == "" {
		return false, nil
	}
	session, ok, err := s.deps.Members.Session(tx, sessionID)
	if err != nil || !ok || !liveSession(session) || !admission.Admits(p.Projects, p.RoleFilter, session.Project, session.Role) {
		return false, err
	}
	deadline, err := contract.ParseTime(session.LeaseDeadline)
	return err == nil && deadline.After(now), err
}

// access is the participant gate for the caller of program send, reply and
// history: admitted to the program, with a current program acknowledgement.
// The refusal names the stale party only in data.stale (FR-005).
func (s *Service) access(c *op.Call, programID string) (ProgramPolicy, error) {
	if s.deps.Programs == nil {
		return ProgramPolicy{}, errors.New("programs not wired")
	}
	p, ok, err := s.deps.Programs.Program(c.Tx, programID)
	if err != nil {
		return ProgramPolicy{}, err
	}
	if !ok {
		return ProgramPolicy{}, contract.Refuse(contract.CodeNotFound)
	}
	sessionID := c.Principal.SessionID
	caller, ok, err := s.deps.Members.Session(c.Tx, sessionID)
	if err != nil {
		return ProgramPolicy{}, err
	}
	if !ok || !admission.Admits(p.Projects, p.RoleFilter, caller.Project, caller.Role) {
		return ProgramPolicy{}, contract.Refuse(contract.CodeNotMember)
	}
	acknowledged, err := s.programAcknowledged(c.Tx, sessionID, p)
	if err != nil {
		return ProgramPolicy{}, err
	}
	if !acknowledged {
		scope := "program:" + programID
		command := programInspectCommand(caller.ConversationRef, scope)
		stale := []data{{"session": sessionID, "role": caller.Role, "scope": scope}}
		return ProgramPolicy{}, contract.Refuse(contract.CodeAcknowledgementRequired).WithData(data{"stale": stale}).WithCommand(command)
	}
	return p, nil
}
