package roster

import (
	"errors"
	"slices"
	"time"

	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/storage"
)

func (s *Service) Check(tx *storage.Tx, project, sessionID string, opts core.EligibilityOptions) ([]string, error) {
	if opts.Session.ID != sessionID || opts.Session.Project != project {
		return nil, errors.New("eligibility session does not match the requested session and project")
	}
	role, found, err := s.deps.Roles.Role(tx, project, opts.Session.Role)
	if err != nil {
		return nil, err
	}
	if !found {
		role = core.RoleEntry{}
	}
	_, reasons, err := s.evaluate(tx, tx.Now(), role, opts)
	return reasons, err
}

// evaluate is shared by the roster snapshot and assignment revalidation.
func (s *Service) evaluate(tx *storage.Tx, now time.Time, role core.RoleEntry, opts core.EligibilityOptions) (candidate, []string, error) {
	if s.deps.Standing == nil {
		return candidate{}, nil, errors.New("standing not wired")
	}
	session := opts.Session
	readiness, err := s.deps.Readiness.Readiness(tx, session.ID, now)
	if err != nil {
		return candidate{}, nil, err
	}
	open, err := s.deps.Load.OpenObligations(tx, session.ID)
	if err != nil {
		return candidate{}, nil, err
	}
	agent, err := s.deps.Sessions.Agent(tx, session.Agent)
	if err != nil {
		return candidate{}, nil, err
	}
	view := candidate{
		Session: session.ID, Agent: agent, State: session.State, LeaseDeadline: session.LeaseDeadline,
		OpenWork: open, CapacityAvailable: max(0, role.Capacity-open),
	}
	if readiness.Value != nil {
		view.Readiness = &readiness
	}
	// An away session holds its slot but is never offered (D109): like gone, it
	// is excluded first, and no live-only seat check runs on it.
	absent := session.State == "gone" || session.State == "away"
	var reasons []string
	if absent {
		reasons = append(reasons, "lease_expired")
	}
	if !opts.AllowNotWakeReady {
		switch {
		case view.Readiness == nil:
			reasons = append(reasons, "wake_unknown")
		case !readiness.Fresh:
			reasons = append(reasons, "wake_stale")
		case *readiness.Value == "not_ready":
			reasons = append(reasons, "wake_not_ready")
		}
	}
	if session.Seat != nil && !absent {
		if s.deps.Holds == nil {
			return candidate{}, nil, errors.New("seat hold not wired")
		}
		state, held, err := s.deps.Holds.SeatHold(tx, session.ID)
		if err != nil {
			return candidate{}, nil, err
		}
		view.Seat = &candidateSeat{ID: *session.Seat, State: state}
		if held {
			reasons = append(reasons, "seat_paused")
		}
	}
	if view.CapacityAvailable == 0 {
		reasons = append(reasons, "no_capacity")
	}
	current, grants, err := s.deps.Standing.EffectiveStanding(tx, session.ID)
	if err != nil {
		return candidate{}, nil, err
	}
	if !slices.Contains(grants, "work") ||
		opts.Machine != "" && opts.Machine != agent.Machine ||
		opts.Provider != "" && opts.Provider != agent.Provider ||
		opts.Capability != "" && !slices.Contains(agent.CapabilitiesDeclared, opts.Capability) {
		reasons = append(reasons, "requirement_unmet")
	}
	// Project acknowledgement never excludes (AD-4); the lead sees it as a note.
	if !current {
		view.Notes = []string{"acknowledgement_not_current"}
	}
	return view, reasons, nil
}
