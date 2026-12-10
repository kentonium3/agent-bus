package membership

import (
	"encoding/json"
	"time"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
)

var hostedRenewShape = versioned(seatMember, contract.RequiredMember("launch_id", launchIDShape),
	contract.RequiredMember("thread_id", contract.PatternedString(`^[A-Za-z0-9._:-]{1,128}$`)))

func (s *Service) hostedRenewSession(c *op.Call) (sessionRecord, error) {
	var body struct {
		Seat     string
		LaunchID string `json:"launch_id"`
	}
	if err := json.Unmarshal(c.Body, &body); err != nil {
		return sessionRecord{}, err
	}
	r, err := s.seat(c.Tx, body.Seat)
	if err != nil {
		return sessionRecord{}, err
	}
	conflict := contract.Refuse(contract.CodeStateConflict)
	if r.Backend != "hosted" || r.Reservation == nil || r.Reservation.Proof == hostedPlaceholderDigest || r.Reservation.ID != body.LaunchID ||
		r.Reservation.Launcher != c.Principal.CredentialID || r.BoundSession == nil || (r.State != "ready" && r.State != "paused") {
		return sessionRecord{}, conflict
	}
	session, _, err := s.loadSession(c.Tx, *r.BoundSession)
	if err != nil {
		return sessionRecord{}, err
	}
	if !session.live() || session.Seat == nil || *session.Seat != r.ID {
		return sessionRecord{}, conflict
	}
	deadline, err := contract.ParseTime(session.LeaseDeadline)
	if err != nil {
		return sessionRecord{}, err
	}
	if !deadline.After(c.Now) {
		return sessionRecord{}, conflict
	}
	return session, nil
}

func (s *Service) renewHostedSeat(c *op.Call) (contract.Result, error) {
	session, err := s.hostedRenewSession(c)
	if err != nil {
		return contract.Result{}, err
	}
	policy, ok, err := s.deps.Policies.Current(c.Tx, session.Project)
	if err != nil {
		return contract.Result{}, err
	}
	lease, heartbeat := 90, 30
	if ok {
		lease, heartbeat = policy.Expiry.SessionLeaseSeconds, policy.Expiry.HeartbeatSeconds
	}
	old, err := contract.ParseTime(session.LeaseDeadline)
	if err != nil {
		return contract.Result{}, err
	}
	heartbeat = min(heartbeat, max(1, lease/2))
	next := c.Now.Add(time.Duration(lease) * time.Second).Truncate(time.Millisecond)
	if next.After(old) {
		if err := s.writeRenewalLease(c.Tx, &session, old, next, readRenewal); err != nil {
			return contract.Result{}, err
		}
	}
	return contract.Result{Code: contract.CodeOK, Data: map[string]any{
		"lease_deadline": session.LeaseDeadline, "heartbeat_seconds": heartbeat,
		"session": map[string]string{"id": session.ID},
	}}, nil
}

func (s *Service) replayHostedRenewal(c *op.Call, saved contract.Result) (contract.Result, error) {
	_, err := s.hostedRenewSession(c)
	return saved, err
}
