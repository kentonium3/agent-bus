package messaging

import (
	"slices"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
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
	if !slices.Contains(sendKinds, request.Kind) {
		return contract.Result{}, contract.Refuse(contract.CodeRequestInvalid).WithData(data{"pointer": "/relates_to", "reason": "kind"})
	}
	recipient, d, err := s.relatedParty(c, request.RelatesTo.Request, sender)
	if err != nil {
		return contract.Result{}, err
	}
	if request.To != nil && (len(request.To) != 1 || request.To[0] != recipient) {
		return contract.Result{}, contract.Refuse(contract.CodeRequestInvalid).WithData(data{"pointer": "/to", "reason": "relates_to_recipients"})
	}
	result, err := s.publishRelated(c, request.RelatesTo.Request, sender, request.Kind, request.Subject, request.Body)
	if err == nil && sender.ID == d.Recipient && request.Kind == "progress" && d.Consumption == "leased" {
		err = s.onActivity(c, &d)
	}
	return result, err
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

// onActivity starts a new inactivity episode in the same transaction.
func (s *Service) onActivity(c *op.Call, d *deliveryRecord) error {
	d.LastActivityAt = contract.FormatTime(c.Now)
	d.EpisodeSeq = d.episode() + 1
	if err := s.saveDeliveryAndStamp(c.Tx, d); err != nil {
		return err
	}
	return s.armInactive(c.Tx, *d)
}

func relatedSendShape(shape *contract.Shape) *contract.Shape {
	shape.Check = func(obj *contract.Object) *contract.Refusal {
		if !obj.Has("relates_to") && !obj.Has("to") {
			return contract.Refuse(contract.CodeRequestInvalid).WithData(data{"pointer": "/to", "reason": "missing"})
		}
		return nil
	}
	return shape
}
