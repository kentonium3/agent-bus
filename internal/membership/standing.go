package membership

import (
	"cmp"
	"encoding/json"
	"maps"
	"slices"
	"strings"
	"time"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/governance/admission"
	"github.com/kentonium3/agent-bus/internal/storage"
)

const projectScope = "project"

func programScope(id string) string { return "program:" + id }

type ProgramView struct {
	ID         string            `json:"id"`
	Projects   []string          `json:"projects"`
	Directives []string          `json:"directives"`
	Digest     string            `json:"digest"`
	Revision   int               `json:"revision"`
	RoleFilter []RoleFilterEntry `json:"role_filter,omitempty"`
}

type RoleFilterEntry = admission.Entry

func (s *Service) loadAcknowledgement(tx *storage.Tx, sessionID, scope string) (acknowledgementRecord, bool, error) {
	return loadMembershipRecord[acknowledgementRecord](s, tx, "acknowledgements", sessionID, scope)
}

func (s *Service) saveAcknowledgement(tx *storage.Tx, ack *acknowledgementRecord) error {
	return s.owned.In(tx).PutRecord("acknowledgements", []any{ack.Session, ack.Scope}, ack)
}

func (s *Service) setAcknowledgementState(tx *storage.Tx, ack *acknowledgementRecord, state string) error {
	if ack.State == state {
		return nil
	}
	ack.State = state
	return s.saveAcknowledgement(tx, ack)
}

type acknowledgementView struct {
	Scope          string `json:"scope,omitempty"`
	Digest         string `json:"digest"`
	State          string `json:"state"`
	AcknowledgedAt string `json:"acknowledged_at"`
}

func (s *Service) putAcknowledgement(tx *storage.Tx, sessionID, scope, digest string, at time.Time) (acknowledgementView, error) {
	// An explicit acknowledgement starts tracking notices against the new acknowledgement.
	ack := acknowledgementRecord{
		RecordMeta: storage.RecordMeta{ID: sessionID + "/" + scope},
		Session:    sessionID, Scope: scope, Digest: digest, State: "current", AcknowledgedAt: contract.FormatTime(at),
	}
	return acknowledgementView{Scope: scope, Digest: digest, State: ack.State, AcknowledgedAt: ack.AcknowledgedAt}, s.saveAcknowledgement(tx, &ack)
}

func (s *Service) Standing(tx *storage.Tx, sessionID, scope string) (state, digest string, ok bool, err error) {
	ack, ok, err := s.loadAcknowledgement(tx, sessionID, scope)
	if !ok && err == nil {
		return "none", "", false, nil
	}
	return ack.State, ack.Digest, ok, err
}

// StaleAcknowledgement names one of a session's stale scopes and the inspect
// command that shows its current instructions (D99).
type StaleAcknowledgement struct {
	Scope    string `json:"scope"`
	NextStep string `json:"next_step"`
}

// StaleAcknowledgements lists the session's acknowledged scopes whose digest
// differs from the one now served: project first, then programs by id. A scope
// never acknowledged has standing none and is not listed; a program that no
// longer admits the session is not its scope.
func (s *Service) StaleAcknowledgements(tx *storage.Tx, sessionID string) ([]StaleAcknowledgement, error) {
	r, ok, err := s.loadSession(tx, sessionID)
	if err != nil || !ok {
		return nil, err
	}
	var acks []acknowledgementRecord
	if err := s.owned.In(tx).Scan("acknowledgements", []any{sessionID}, func(_ []any, raw []byte) error {
		var ack acknowledgementRecord
		err := json.Unmarshal(raw, &ack)
		acks = append(acks, ack)
		return err
	}); err != nil {
		return nil, err
	}
	command := "agent-bus governance inspect --conversation " + r.ConversationRef
	var project, programs []StaleAcknowledgement
	for _, ack := range acks {
		if ack.Scope == projectScope {
			policy, found, err := s.sessionPolicy(tx, sessionID)
			if err != nil {
				return nil, err
			}
			if !found || ack.Digest != policy.Digest {
				project = append(project, StaleAcknowledgement{Scope: projectScope, NextStep: command})
			}
			continue
		}
		id, isProgram := strings.CutPrefix(ack.Scope, "program:")
		if !isProgram || s.deps.Programs == nil {
			continue
		}
		program, found, err := s.deps.Programs.Program(tx, id)
		if err != nil {
			return nil, err
		}
		if !found || !admission.Admits(program.Projects, program.RoleFilter, r.Project, r.Role) {
			continue
		}
		if ack.Digest != program.Digest {
			programs = append(programs, StaleAcknowledgement{Scope: ack.Scope, NextStep: command + " --scope " + ack.Scope})
		}
	}
	slices.SortFunc(programs, func(a, b StaleAcknowledgement) int { return cmp.Compare(a.Scope, b.Scope) })
	return append(project, programs...), nil
}

type ProgramHolder struct {
	Session, Project, Role, LeaseDeadline, Digest string
}

// ProgramHolders returns live-state sessions with a stored program acknowledgement.
func (s *Service) ProgramHolders(tx *storage.Tx, programID string) ([]ProgramHolder, error) {
	records, err := s.sessions(tx, sessionRecord.live)
	if err != nil {
		return nil, err
	}
	scope := programScope(programID)
	var holders []ProgramHolder
	for _, r := range records {
		_, digest, ok, err := s.Standing(tx, r.ID, scope)
		if err != nil {
			return nil, err
		}
		if ok {
			holders = append(holders, ProgramHolder{Session: r.ID, Project: r.Project, Role: r.Role, LeaseDeadline: r.LeaseDeadline, Digest: digest})
		}
	}
	return holders, nil
}

// MarkStale updates project standing and records the digest for each notice owed.
func (s *Service) MarkStale(tx *storage.Tx, project, scope string, digestFor func(session, role string) (string, error), at time.Time) ([]string, error) {
	ids, err := s.liveSessionsInProject(tx, project)
	if err != nil {
		return nil, err
	}
	recipients := []string{}
	for _, id := range slices.Sorted(maps.Keys(ids)) {
		r, ok, err := s.loadSession(tx, id)
		if err != nil {
			return nil, err
		}
		if !ok || !r.live() || r.Project != project {
			continue
		}
		deadline, err := contract.ParseTime(r.LeaseDeadline)
		if err != nil {
			return nil, err
		}
		if !deadline.After(at) {
			continue
		}
		ack, ok, err := s.loadAcknowledgement(tx, r.ID, scope)
		if err != nil {
			return nil, err
		}
		if !ok {
			continue
		}
		digest, err := digestFor(r.ID, r.Role)
		if err != nil {
			return nil, err
		}
		if digest == "" {
			continue
		}
		state := "current"
		notify := ack.Digest != digest && ack.NotifiedDigest != digest
		if ack.Digest != digest {
			state = "stale"
		}
		if notify {
			ack.NotifiedDigest = digest
			recipients = append(recipients, r.ID)
		}
		if notify || ack.State != state {
			ack.State = state
			if err := s.saveAcknowledgement(tx, &ack); err != nil {
				return nil, err
			}
		}
	}
	return recipients, nil
}

func (s *Service) programForProject(tx *storage.Tx, id, project, role string) (ProgramView, error) {
	if s.deps.Programs == nil {
		return ProgramView{}, contract.Refuse(contract.CodeNotFound)
	}
	program, ok, err := s.deps.Programs.Program(tx, id)
	if err != nil {
		return ProgramView{}, err
	}
	if !ok {
		return ProgramView{}, contract.Refuse(contract.CodeNotFound)
	}
	if project != "" && !admission.Admits(program.Projects, program.RoleFilter, project, role) {
		return ProgramView{}, contract.Refuse(contract.CodeNotMember)
	}
	return program, nil
}

func (s *Service) programForAcknowledgement(tx *storage.Tx, id string, r sessionRecord) (ProgramView, error) {
	program, err := s.programForProject(tx, id, r.Project, r.Role)
	if refusal, ok := err.(*contract.Refusal); ok && refusal.Code == contract.CodeNotMember {
		return ProgramView{}, contract.Refuse(contract.CodeForbidden)
	}
	return program, err
}

func (s *Service) acknowledgeSession(c *op.Call, body acknowledgeBody) (contract.Result, error) {
	if body.Intent != "" {
		return contract.Result{}, contract.Refuse(contract.CodeForbidden)
	}
	r, ok, err := s.loadSession(c.Tx, c.Principal.SessionID)
	if err != nil {
		return contract.Result{}, err
	}
	if !ok || !r.live() {
		return contract.Result{}, contract.Refuse(contract.CodeForbidden)
	}
	deadline, err := contract.ParseTime(r.LeaseDeadline)
	if err != nil {
		return contract.Result{}, err
	}
	if !deadline.After(c.Now) {
		return contract.Result{}, contract.Refuse(contract.CodeForbidden)
	}
	if body.Scope == "" {
		body.Scope = projectScope
	}
	var digest string
	if body.Scope == projectScope {
		policy, _, err := s.sessionPolicy(c.Tx, r.ID)
		if err != nil {
			return contract.Result{}, err
		}
		digest = policy.Digest
	} else {
		program, err := s.programForAcknowledgement(c.Tx, strings.TrimPrefix(body.Scope, "program:"), r)
		if err != nil {
			return contract.Result{}, err
		}
		digest = program.Digest
	}
	if digest == "" {
		return contract.Result{}, contract.Refuse(contract.CodeStateConflict)
	}
	if body.Digest != digest {
		// The refusal names the read of what is current, never its digest: an
		// agent is not handed a digest for instructions it has not read.
		command := contract.InspectInstructionsCommand(r.ConversationRef)
		if body.Scope != projectScope {
			command += " --scope " + body.Scope
		}
		return contract.Result{}, contract.Refuse(contract.CodeStateConflict).WithCommand(command)
	}
	ack, err := s.putAcknowledgement(c.Tx, r.ID, body.Scope, digest, c.Now)
	return contract.Result{Code: contract.CodeOK, Data: ack}, err
}

func (s *Service) programOps() []op.Op {
	return []op.Op{{Name: "program.status", Method: "GET", Bearers: op.Session | op.Operator, Owner: "membership",
		OK: 200, Shape: programStatusShape, Policy: sessionReadPolicy, Handle: s.programStatus}}
}

type programSession struct {
	Session  string `json:"session"`
	Standing string `json:"standing"`
}

func (s *Service) programStatus(c *op.Call) (contract.Result, error) {
	var project, role string
	if c.Principal.Kind == op.Session {
		caller, ok, err := s.loadSession(c.Tx, c.Principal.SessionID)
		if err != nil {
			return contract.Result{}, err
		}
		if !ok || caller.departed() {
			return contract.Result{}, contract.Refuse(contract.CodeNotMember)
		}
		project, role = caller.Project, caller.Role
	}
	program, err := s.programForProject(c.Tx, c.Query["program"], project, role)
	if err != nil {
		return contract.Result{}, err
	}
	sessions, err := s.sessions(c.Tx, func(r sessionRecord) bool {
		return !r.departed() && admission.Admits(program.Projects, program.RoleFilter, r.Project, r.Role)
	})
	if err != nil {
		return contract.Result{}, err
	}
	slices.SortFunc(sessions, func(a, b sessionRecord) int {
		return cmp.Or(cmp.Compare(a.Project, b.Project), cmp.Compare(a.Role, b.Role), cmp.Compare(a.ID, b.ID))
	})
	standing := make([]programSession, 0, len(sessions))
	for _, session := range sessions {
		_, digest, acknowledged, err := s.Standing(c.Tx, session.ID, programScope(program.ID))
		if err != nil {
			return contract.Result{}, err
		}
		state := "none"
		if acknowledged {
			state = "stale"
			if digest == program.Digest {
				state = "current"
			}
		}
		standing = append(standing, programSession{Session: session.ID, Standing: state})
	}
	program.Directives = append([]string{}, program.Directives...)
	return contract.Result{Code: contract.CodeOK, Data: map[string]any{"program": program, "sessions": standing}, Scope: &contract.Scope{}}, nil
}
