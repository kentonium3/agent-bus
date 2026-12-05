//go:build hostedintegration && (linux || darwin)

package membership

import (
	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/storage"
)

func init() {
	hostedEvidenceGate = func(r seatRecord, c *op.Call, stop bool) (bool, bool) {
		if r.Reservation == nil {
			return false, false
		}
		if r.Reservation.Proof != hostedPlaceholderDigest {
			return r.Reservation.Launcher == c.Principal.CredentialID, false
		}
		lost := stop && r.BoundSession == nil
		return lost, lost
	}
	pruneHostedAttach = func(tx *storage.Tx, launch *seatLaunch) {
		tx.OnCommitted(func() {
			attachMu.Lock()
			defer attachMu.Unlock()
			delete(attachHandles, launch.ID)
			delete(redeemedProofDigests, launch.Proof)
		})
	}
}

func checkHostedStep(obj *contract.Object) *contract.Refusal {
	step, ok := obj.Get("hosted_step")
	if !ok {
		return invalidSeatField("/hosted_step", "missing")
	}
	for _, field := range []string{"thread_id", "dispatch", "process"} {
		if obj.Has(field) {
			return invalidSeatField("/"+field, "not_allowed")
		}
	}
	if step == "claim" && !obj.Has("claim") {
		return invalidSeatField("/claim", "missing")
	}
	if step != "claim" && obj.Has("claim") {
		return invalidSeatField("/claim", "not_allowed")
	}
	return nil
}

func (s *Service) hostedStep(c *op.Call, r seatRecord, step, claim string) (contract.Result, error) {
	launch := r.Reservation
	switch step {
	case "claim":
		if launch.HostedCreateClaim == "" {
			launch.HostedCreateClaim = claim
			if err := s.saveSeat(c.Tx, r); err != nil {
				return contract.Result{}, err
			}
		} else if launch.HostedCreateClaim != claim {
			return contract.Result{}, contract.Refuse(contract.CodeStateConflict)
		}
	case "arm":
		attachMu.Lock()
		entry, ok := attachHandles[launch.ID]
		attachMu.Unlock()
		if !ok {
			return contract.Result{}, contract.Refuse(contract.CodeStateConflict)
		}
		c.Tx.OnCommitted(func() {
			attachMu.Lock()
			defer attachMu.Unlock()
			entry.armed = true
			attachHandles[launch.ID] = entry
		})
	case "abandon":
		r.State = "uncertain"
		if err := s.saveSeat(c.Tx, r); err != nil {
			return contract.Result{}, err
		}
		pruneHostedAttach(c.Tx, launch)
	}
	return s.seatResult(c, r, contract.CodeOK)
}

// Hosted admission stays closed. Tagged fixtures use the same joined intent
// as resume validation to seed the predecessor for the CLI's journal lookup.
func (s *Service) hostedPredecessorLaunchID(c *op.Call, r seatRecord, gone sessionRecord) (string, error) {
	session, joined, err := s.resumeSeat(c, r)
	if err == nil && session.ID != gone.ID {
		err = errSeatContinuity
	}
	if err != nil {
		return "", err
	}
	return *joined.LaunchID, nil
}
