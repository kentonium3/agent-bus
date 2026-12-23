package roster

import (
	"cmp"
	"encoding/json"
	"errors"
	"regexp"
	"slices"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/storage"
)

var rosterShape = &contract.Shape{
	Kind: contract.ObjectKind,
	Members: []contract.Member{
		{Name: "role", Shape: slugShape, Required: true},
		{Name: "project", Shape: slugShape},
		{Name: "machine", Shape: slugShape},
		{Name: "provider", Shape: &contract.Shape{Kind: contract.String, Enum: []string{"claude_code", "codex"}}},
		{Name: "capability", Shape: slugShape},
	},
}

var slugShape = &contract.Shape{Kind: contract.String, Pattern: regexp.MustCompile(`^[a-z][a-z0-9-]{0,47}$`)}

func (s *Service) rosterOps() []op.Op {
	return []op.Op{{
		Name: "project.roster", Method: "GET", Bearers: op.Session | op.Operator, Owner: "roster",
		Grant: "roster", OK: 200, Shape: rosterShape, Handle: s.roster,
		Policy: func(json.RawMessage, op.Principal) op.Policy {
			return op.Policy{Header: op.HeaderForbidden, Key: op.KeyNone, Renew: op.RenewNever}
		},
	}}
}

func rosterFamilies() []storage.Family { return nil }

type candidate struct {
	Session           string              `json:"session"`
	Agent             core.AgentView      `json:"agent"`
	State             string              `json:"state"`
	LeaseDeadline     string              `json:"lease_deadline"`
	OpenWork          int                 `json:"open_work"`
	CapacityAvailable int                 `json:"capacity_available"`
	IdleSince         *string             `json:"idle_since"`
	Readiness         *core.ReadinessView `json:"readiness"`
	Seat              *candidateSeat      `json:"seat"`
	Commitments       []string            `json:"commitments,omitempty"`
	Waits             []string            `json:"waits,omitempty"`
	Notes             []string            `json:"notes,omitempty"`
}

type candidateSeat struct {
	ID    string `json:"id"`
	State string `json:"state"`
}

type exclusion struct {
	Session string         `json:"session"`
	Reasons []string       `json:"reasons"`
	Waits   []string       `json:"waits,omitempty"`
	Away    *core.AwayView `json:"away,omitempty"`
}

type awayEntry struct {
	Session   string `json:"session"`
	Since     string `json:"since"`
	HeldUntil string `json:"held_until"`
}

type waitingEntry struct {
	Agent        core.AgentView `json:"agent"`
	WaitingSince string         `json:"waiting_since"`
	Selection    string         `json:"selection"`
}

func (s *Service) roster(c *op.Call) (contract.Result, error) {
	project, hasProject := c.Query["project"]
	operator := c.Principal.Kind == op.Operator
	if operator {
		if !hasProject {
			return contract.Result{}, contract.Refuse(contract.CodeRequestInvalid).WithData(map[string]any{"pointer": "/project", "reason": "missing"})
		}
	} else {
		if hasProject {
			return contract.Result{}, contract.Refuse(contract.CodeRequestInvalid).WithData(map[string]any{"pointer": "/project", "reason": "not_allowed"})
		}
		// The renewed projection identifies the session's project in this transaction.
		caller := c.Renewed
		if caller == nil || caller.ID != c.Principal.SessionID || caller.Project == "" {
			return contract.Result{}, errors.New("authorized roster session projection missing")
		}
		project = caller.Project
	}
	roleName := c.Query["role"]
	role, found, err := s.deps.Roles.Role(c.Tx, project, roleName)
	if err != nil {
		return contract.Result{}, err
	}
	if !found {
		return contract.Result{}, contract.Refuse(contract.CodeNotFound)
	}
	sessions, err := s.candidates(c, project, roleName)
	if err != nil {
		return contract.Result{}, err
	}
	if operator {
		return s.operatorRoster(c, project, roleName, sessions)
	}
	eligible := make([]candidate, 0)
	excluded := make([]exclusion, 0)
	opts := core.EligibilityOptions{Machine: c.Query["machine"], Provider: c.Query["provider"], Capability: c.Query["capability"]}
	for _, session := range sessions {
		opts.Session = session
		view, reasons, err := s.evaluate(c.Tx, c.Now, role, opts)
		if err != nil {
			return contract.Result{}, err
		}
		// An excluded member's waits still show: a worker at capacity is the
		// one most likely to be waiting (FR-011).
		if s.deps.Commitments != nil {
			if view.Waits, err = s.deps.Commitments.Waiting(c.Tx, project, session); err != nil {
				return contract.Result{}, err
			}
		}
		if len(reasons) != 0 {
			excluded = append(excluded, exclusion{Session: session.ID, Reasons: reasons, Waits: view.Waits, Away: session.Away})
			continue
		}
		if session.State == "idle" {
			idle, err := s.deps.Sessions.IdleSince(c.Tx, session.ID)
			if err != nil {
				return contract.Result{}, err
			}
			if idle != nil {
				formatted := contract.FormatTime(*idle)
				view.IdleSince = &formatted
			}
		}
		if s.deps.Commitments != nil {
			if view.Commitments, err = s.deps.Commitments.Owned(c.Tx, project, session); err != nil {
				return contract.Result{}, err
			}
		}
		eligible = append(eligible, view)
	}
	slices.SortFunc(eligible, compareCandidates)
	slices.SortFunc(excluded, func(a, b exclusion) int { return cmp.Compare(a.Session, b.Session) })
	result, err := s.waitingRoster(c, project, roleName)
	if err != nil {
		return contract.Result{}, err
	}
	data := result.Data.(map[string]any)
	data["eligible"], data["excluded"] = eligible, excluded
	if len(eligible) == 0 {
		result.Warnings = []contract.Warning{{Code: contract.WarnNoEligibleCandidate}}
	}
	return result, nil
}

// candidates lists the role's sessions as they stand at the call time (D109):
// an overdue session still stored live is judged away, gone or retired, and
// the read changes none of them.
func (s *Service) candidates(c *op.Call, project, role string) ([]core.SessionView, error) {
	stored, err := s.deps.Sessions.Candidates(c.Tx, project, role)
	if err != nil {
		return nil, err
	}
	sessions := make([]core.SessionView, 0, len(stored))
	for _, session := range stored {
		view, found, err := s.deps.Sessions.EffectiveSession(c.Tx, session.ID, c.Now)
		if err != nil {
			return nil, err
		}
		if found && view.State != "left" && view.State != "retired" {
			sessions = append(sessions, view)
		}
	}
	return sessions, nil
}

// operatorRoster adds the away-only projection: an away session holds its
// slot and is not a candidate. Live peers are not listed.
func (s *Service) operatorRoster(c *op.Call, project, role string, sessions []core.SessionView) (contract.Result, error) {
	result, err := s.waitingRoster(c, project, role)
	if err != nil {
		return contract.Result{}, err
	}
	var away []awayEntry
	for _, session := range sessions {
		if session.Away != nil {
			away = append(away, awayEntry{Session: session.ID, Since: session.Away.Since, HeldUntil: session.Away.HeldUntil})
		}
	}
	if len(away) != 0 {
		slices.SortFunc(away, func(a, b awayEntry) int { return cmp.Compare(a.Session, b.Session) })
		result.Data.(map[string]any)["away"] = away
	}
	return result, nil
}

func (s *Service) waitingRoster(c *op.Call, project, role string) (contract.Result, error) {
	if s.deps.Selections == nil {
		return contract.Result{}, errors.New("selections not wired")
	}
	waiting, err := s.deps.Selections.Waiting(c.Tx, project)
	if err != nil {
		return contract.Result{}, err
	}
	available := make([]waitingEntry, 0, len(waiting))
	for _, entry := range waiting {
		available = append(available, waitingEntry{
			Agent: entry.Agent, WaitingSince: entry.WaitingSince, Selection: entry.Handle,
		})
	}
	return contract.Result{
		Code: contract.CodeOK, Scope: &contract.Scope{Project: project},
		Data: map[string]any{
			"role": role, "revision": c.Tx.Generation(), "observed_at": contract.FormatTime(c.Now),
			"available": available,
		},
	}, nil
}

func compareCandidates(a, b candidate) int {
	if order := cmp.Compare(a.OpenWork, b.OpenWork); order != 0 {
		return order
	}
	switch {
	case a.IdleSince != nil && b.IdleSince != nil:
		if order := cmp.Compare(*a.IdleSince, *b.IdleSince); order != 0 {
			return order
		}
	case a.IdleSince == nil && b.IdleSince != nil:
		return 1
	case a.IdleSince != nil && b.IdleSince == nil:
		return -1
	}
	return cmp.Compare(a.Session, b.Session)
}
