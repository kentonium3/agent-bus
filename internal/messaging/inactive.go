package messaging

import (
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/storage"
)

// inactiveDeadline counts from the later of the last work activity and the
// holder's last in-place return from away (D109): a return restarts the clock
// without counting as work progress.
func (s *Service) inactiveDeadline(tx *storage.Tx, d deliveryRecord) (time.Time, error) {
	activity, err := contract.ParseTime(d.LastActivityAt)
	if err != nil {
		return time.Time{}, err
	}
	returned, ok, err := s.deps.Members.ReturnedAt(tx, d.Recipient)
	if err != nil {
		return time.Time{}, err
	}
	if ok && returned.After(activity) {
		activity = returned
	}
	ref, err := s.deliveryRef(tx, d)
	if err != nil {
		return time.Time{}, err
	}
	expiry, found, err := s.deps.Policy.Expiry(tx, ref.Project)
	return activity.Add(time.Duration(core.InactiveSeconds(expiry, found)) * time.Second), err
}

func (s *Service) armInactive(tx *storage.Tx, d deliveryRecord) error {
	deadline, err := s.inactiveDeadline(tx, d)
	if err != nil {
		return err
	}
	if err := s.deleteInactive(tx, d.ID); err != nil {
		return err
	}
	return s.owned.In(tx).PutIndex("deadlines", deadlineKey(deadline, core.RuleInactive, d.ID), nil)
}

func (s *Service) deleteInactive(tx *storage.Tx, id string) error {
	return s.owned.In(tx).DeleteScanned("deadlines", func(key []any, _ []byte) (bool, error) {
		return key[1] == core.RuleInactive && key[2] == id, nil
	})
}

func (s *Service) applyInactive(tx *storage.Tx, due core.Due) error {
	bucket, key := s.owned.In(tx), deadlineKey(due.Deadline, core.RuleInactive, due.Subject)
	_, found, err := bucket.Get("deadlines", key)
	if err != nil || !found {
		return err
	}
	defer tx.Change(tx.CurrentChange())
	tx.Change(storage.Change{By: "rule", Name: core.RuleInactive})
	d, found, err := s.loadDelivery(tx, due.Subject)
	if err != nil {
		return err
	}
	if err := bucket.Delete("deadlines", key); err != nil {
		return err
	}
	if !found || d.Consumption != "leased" || d.LastActivityAt == "" {
		return nil
	}
	deadline, err := s.inactiveDeadline(tx, d)
	// Activity deletes the previous key, so a surviving key belongs to the
	// current episode. A policy extension moves it forward; a shorter policy
	// must not silently discard this episode's inactivity detection.
	if err != nil {
		return err
	}
	if tx.Now().Before(deadline) {
		return s.armInactive(tx, d)
	}
	o, found, err := s.loadObligation(tx, d.Message.ID, d.Recipient)
	if err != nil || !found || o.State != "open" {
		return err
	}
	d.markStalled(core.RuleInactive, due.Deadline)
	if err := s.saveDelivery(tx, &d); err != nil {
		return err
	}
	ref, err := s.deliveryRef(tx, d)
	if err != nil {
		return err
	}
	return s.deps.StallHook.Stalled(tx, ref, core.RuleInactive, due.Deadline)
}

func (s *Service) pendingWork(tx *storage.Tx, sessionID string) ([]deliveryRecord, error) {
	var deliveries []deliveryRecord
	err := s.scanObligations(tx, nil, func(o obligationRecord) error {
		if o.Assignee != sessionID || o.State != "open" {
			return nil
		}
		d, err := s.obligationDelivery(tx, o)
		if err == nil && d.Consumption == "pending" {
			deliveries = append(deliveries, d)
		}
		return err
	})
	return deliveries, err
}

func (s *Service) NoteAssigneeGone(tx *storage.Tx, sessionID string, at time.Time) error {
	deliveries, err := s.pendingWork(tx, sessionID)
	if err != nil {
		return err
	}
	for _, d := range deliveries {
		// A second departure notice (an operator removing an assignee whose lease
		// already expired) keeps the original start; its alert already exists.
		if d.Stall != nil && d.Stall.Rule == core.RuleAssigneeGone {
			continue
		}
		d.markStalled(core.RuleAssigneeGone, at)
		if err := s.saveDelivery(tx, &d); err != nil {
			return err
		}
		ref, err := s.deliveryRef(tx, d)
		if err != nil {
			return err
		}
		if err := s.deps.StallHook.Stalled(tx, ref, core.RuleAssigneeGone, at); err != nil {
			return err
		}
	}
	return nil
}

func (s *Service) NoteAssigneeReturn(tx *storage.Tx, sessionID string, at time.Time) error {
	deliveries, err := s.pendingWork(tx, sessionID)
	if err != nil {
		return err
	}
	for _, d := range deliveries {
		ref, err := s.deliveryRef(tx, d)
		if err != nil {
			return err
		}
		deadline, err := s.notBegunDeadline(tx, ref.Project, at)
		if err != nil {
			return err
		}
		d.EpisodeSeq, d.Stall = d.episode()+1, nil
		if err := s.saveDeliveryAndStamp(tx, &d); err != nil {
			return err
		}
		if err := s.deleteNotBegun(tx, d.ID); err != nil {
			return err
		}
		if err := s.addNotBegun(tx, d.ID, deadline); err != nil {
			return err
		}
	}
	return nil
}

// WorkStallState supplies the new rules' counter, the assignee's membership and
// whether a not_begun stall is current (a return clears it), apart from DeliveryState.
func (s *Service) WorkStallState(tx *storage.Tx, id string) (episode uint64, live, notBegun bool, err error) {
	d, found, err := s.loadDelivery(tx, id)
	if err != nil || !found {
		return 0, false, false, err
	}
	member, found, err := s.observed(tx, d.Recipient)
	live = found && liveSession(member)
	notBegun = live && d.Consumption == "pending" && d.Stall != nil && d.Stall.Rule == core.RuleNotBegun
	episode = d.episode()
	if !live && d.Consumption == "leased" && d.Stall != nil && d.Stall.Rule == core.RuleInactive {
		// The holder's lapse is due and not yet stored. It ends this stall in
		// a new episode (HoldAway), so the stall's alert is already closed.
		episode++
	}
	return episode, live, notBegun, err
}

type ruleOrderKey struct{}

// observed reads a session as it stands when the transaction looks at it
// (D109). A request sees the effective state at its own time: a lease that
// has lapsed makes the session away before any sweep stores it. A transaction
// that applies deadlines takes them in order, so there the stored state is
// the state at the instant being applied; looking ahead to the sweep's own
// time would end a stall before the lapse that follows it.
func (s *Service) observed(tx *storage.Tx, id string) (core.SessionView, bool, error) {
	if _, ordered := tx.Scratch()[ruleOrderKey{}]; ordered || tx.Now().IsZero() {
		return s.deps.Members.Session(tx, id)
	}
	return s.deps.Members.EffectiveSession(tx, id, tx.Now())
}
