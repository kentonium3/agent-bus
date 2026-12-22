package messaging

import (
	"time"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/storage"
)

// relatedParty resolves the other party without revealing requests
// outside the caller's project or to sessions outside the two-party discussion.
func (s *Service) relatedParty(c *op.Call, request string, sender core.SessionView) (string, deliveryRecord, error) {
	notFound := contract.Refuse(contract.CodeNotFound)
	target, found, err := s.loadMessageByID(c.Tx, request)
	if err != nil {
		return "", deliveryRecord{}, err
	}
	if !found || target.Conversation != sender.Project || target.Kind != "request" {
		return "", deliveryRecord{}, notFound
	}
	var o obligationRecord
	if err := s.scanObligations(c.Tx, []any{request}, func(record obligationRecord) error { o = record; return nil }); err != nil {
		return "", deliveryRecord{}, err
	}
	if o.ID == "" {
		return "", deliveryRecord{}, notFound
	}
	requester, found, err := s.deps.Members.Session(c.Tx, o.Requester)
	if err != nil {
		return "", deliveryRecord{}, err
	}
	current := func(session core.SessionView) bool {
		return liveSession(session) && session.Project == sender.Project && session.LeaseDeadline > contract.FormatTime(c.Now)
	}
	requesterID := ""
	if found && current(requester) {
		requesterID = requester.ID
	} else {
		// The request records its assigning role; only CurrentLead grants authority.
		leads, err := s.deps.Members.LiveInRole(c.Tx, sender.Project, target.Sender.Role)
		if err != nil {
			return "", deliveryRecord{}, err
		}
		for _, id := range leads {
			lead, err := s.deps.Members.CurrentLead(c.Tx, id, sender.Project, c.Now)
			if err != nil {
				return "", deliveryRecord{}, err
			}
			if lead {
				requesterID = id
				break
			}
		}
	}
	assignee, found, err := s.deps.Members.Session(c.Tx, o.Assignee)
	if err != nil {
		return "", deliveryRecord{}, err
	}
	if !found || assignee.Project != sender.Project || assignee.State == "left" || assignee.State == "retired" {
		return "", deliveryRecord{}, notFound
	}
	recipient := ""
	switch sender.ID {
	case o.Assignee:
		if requesterID == "" {
			return "", deliveryRecord{}, contract.Refuse(contract.CodeRoleVacant)
		}
		recipient = requesterID
	case requesterID:
		recipient = o.Assignee
	default:
		return "", deliveryRecord{}, notFound
	}
	d, err := s.obligationDelivery(c.Tx, o)
	return recipient, d, err
}

func (s *Service) sendRelated(c *op.Call, sender core.SessionView, request sendRequest) (contract.Result, error) {
	recipient, d, err := s.relatedParty(c, request.RelatesTo.Request, sender)
	if err != nil {
		return contract.Result{}, err
	}
	if request.To != nil && (len(request.To) != 1 || request.To[0] != recipient) {
		return contract.Result{}, contract.Refuse(contract.CodeRequestInvalid).WithData(data{"pointer": "/to", "reason": "relates_to_recipients"})
	}
	result, err := s.publishRelated(c, request.RelatesTo.Request, sender, request.Kind, request.Subject, request.Body)
	if err == nil && sender.ID == d.Recipient && request.Kind == "progress" && d.Consumption == "leased" {
		if err = s.onActivity(c, &d); err == nil {
			result.Data.(data)["progress_recorded_for"] = data{"request": request.RelatesTo.Request}
		}
	}
	return result, err
}

// tagCommitment records a commitment-tagged message as progress (F-08). Without
// to it addresses the live lead; when the sender is that lead, or no lead is
// live, the message is recorded without delivery and still counts.
func (s *Service) tagCommitment(c *op.Call, sender core.SessionView, request sendRequest) ([]string, []string, error) {
	if s.deps.Commitments == nil {
		return nil, nil, contract.Refuse(contract.CodeNotFound)
	}
	err := s.deps.Commitments.Tagged(c.Tx, sender.Project, request.RelatesTo.Commitment, c.Now)
	if err != nil || request.To != nil {
		return request.To, nil, err
	}
	lead, live, err := s.deps.Members.LiveLeadAt(c.Tx, sender.Project, c.Now)
	if err != nil || !live || lead == sender.ID {
		return []string{}, nil, err
	}
	return []string{"role:lead"}, []string{lead}, nil
}

// publishRelated resolves ordinary request discussion to the other party.
// Cancellation notices use publishDiscussion with the authorized canceller.
func (s *Service) publishRelated(c *op.Call, request string, sender core.SessionView, kind string, subject *string, body string) (contract.Result, error) {
	recipient, _, err := s.relatedParty(c, request, sender)
	if err != nil {
		return contract.Result{}, err
	}
	to := []string{recipient}
	return s.publishDiscussion(c, c.Tx.CurrentChange().Name, core.NewMessage{
		Project: sender.Project, Kind: kind, Sender: sessionSender(sender), To: to, Recipients: to, Subject: subject, Body: body,
	}, &requestRelation{Request: request})
}

// onActivity starts a new inactivity episode in the same transaction and
// ends any recorded stall; begin (including from stalled) and progress use it.
func (s *Service) onActivity(c *op.Call, d *deliveryRecord) error {
	return s.recordActivity(c.Tx, d, c.Now)
}

// recordActivity is onActivity for a wait met at at, which has no call.
func (s *Service) recordActivity(tx *storage.Tx, d *deliveryRecord, at time.Time) error {
	d.LastActivityAt = contract.FormatTime(at)
	d.EpisodeSeq, d.Stall = d.episode()+1, nil
	if err := s.saveDeliveryAndStamp(tx, d); err != nil {
		return err
	}
	return s.armInactive(tx, *d)
}
