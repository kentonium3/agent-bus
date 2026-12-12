package messaging

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/storage"
)

type ProgramPolicy struct {
	ID, Digest string
	Projects   []string
	RoleFilter []ProgramRoles
}

type ProgramRoles struct {
	Project string
	Roles   []string
}

type Programs interface {
	Program(tx *storage.Tx, id string) (ProgramPolicy, bool, error)
	ProgramAcknowledgement(tx *storage.Tx, sessionID, programID string) (digest string, ok bool, err error)
}

func (p ProgramPolicy) admits(project, role string) bool {
	if !slices.Contains(p.Projects, project) {
		return false
	}
	for _, entry := range p.RoleFilter {
		if entry.Project == project {
			return slices.Contains(entry.Roles, role)
		}
	}
	return true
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

// eligible checks a recipient against the program policy loaded in the same transaction.
func (s *Service) eligible(tx *storage.Tx, sessionID string, p ProgramPolicy, now time.Time) (bool, error) {
	if p.ID == "" {
		return false, nil
	}
	session, ok, err := s.deps.Members.Session(tx, sessionID)
	if err != nil || !ok || !liveSession(session) || !p.admits(session.Project, session.Role) {
		return false, err
	}
	deadline, err := contract.ParseTime(session.LeaseDeadline)
	if err != nil || !deadline.After(now) {
		return false, err
	}
	standing, err := s.deps.Standing.Standing(tx, sessionID)
	if err != nil || !standing.Current {
		return false, err
	}
	return s.programAcknowledged(tx, sessionID, p)
}

// access checks an authorized session. Writes enter after the grant and
// project standing checks, while reads check project standing here.
func (s *Service) access(c *op.Call, programID string, read bool) (ProgramPolicy, error) {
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
	if !ok || !p.admits(caller.Project, caller.Role) {
		return ProgramPolicy{}, contract.Refuse(contract.CodeNotMember)
	}
	if read {
		if err := s.requireStanding(c); err != nil {
			return ProgramPolicy{}, err
		}
	}
	acknowledged, err := s.programAcknowledged(c.Tx, sessionID, p)
	if err != nil {
		return ProgramPolicy{}, err
	}
	if !acknowledged {
		command := programInspectCommand(caller.ConversationRef, "program:"+programID)
		return ProgramPolicy{}, contract.Refuse(contract.CodeAcknowledgementRequired).WithCommand(command)
	}
	return p, nil
}
