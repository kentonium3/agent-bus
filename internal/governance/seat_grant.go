package governance

import (
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/storage"
)

// Seats is implemented by the seat owner. It reads a seat's standing role
// approval and its outstanding new launch; by is empty when either is missing.
type Seats interface {
	SeatApproval(tx *storage.Tx, seat string) (by, at, launch, conversation string, scope core.IntentScope, err error)
}

// seatGrantBasis records what a seat grant was issued on.
type seatGrantBasis struct {
	Seat       string `json:"seat"`
	LaunchID   string `json:"launch_id"`
	ApprovedAt string `json:"approved_at"`
}

// IssueSeatGrant writes an ordinary approved grant for a launch-bound join
// (AD-3). Governance checks the seat itself: the grant is for the seat's own
// outstanding new launch, its reserved conversation and its project and role,
// and is approved by the operator credential that approved the seat. Anything
// else gets no grant, and the join waits for the ordinary operator approval.
func (s *Service) IssueSeatGrant(tx *storage.Tx, intent, seat, launch, conversation string, scope core.IntentScope, at time.Time) (string, error) {
	by, approvedAt, current, reserved, seatScope, err := s.deps.Seats.SeatApproval(tx, seat)
	if err != nil || by == "" || current != launch || reserved != conversation || seatScope != scope {
		return "", err
	}
	id, err := contract.NewID('p')
	if err != nil {
		return "", err
	}
	grant := approvalRecord{ID: id, Kind: "intent", BoundTo: intent, ApprovedBy: by, ApprovedAt: contract.FormatTime(at),
		State: "approved", Project: scope.Project, Role: scope.Role, Basis: &seatGrantBasis{seat, launch, approvedAt}}
	return id, s.owned.In(tx).PutRecord("approvals", []any{id}, grant)
}
