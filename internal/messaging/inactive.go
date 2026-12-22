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

// armInactive replaces the delivery's inactive deadline. While a wait holds the
// delivery, or its holder is away (D109), it only deletes the old one: activity
// is recorded but cannot re-arm. The holder's return re-arms (HoldReturn).
func (s *Service) armInactive(tx *storage.Tx, d deliveryRecord) error {
	deadline, err := s.inactiveDeadline(tx, d)
	if err != nil {
		return err
	}
	if err := s.deleteInactive(tx, d.ID); err != nil {
		return err
	}
	if held, err := s.held(tx, d); err != nil || held {
		return err
	}
	if away, err := s.holderAway(tx, d); err != nil || away {
		return err
	}
	return s.owned.In(tx).PutIndex("deadlines", deadlineKey(deadline, core.RuleInactive, d.ID), nil)
}

func (s *Service) held(tx *storage.Tx, d deliveryRecord) (bool, error) {
	ref, err := s.deliveryRef(tx, d)
	if err != nil || s.deps.Waits == nil {
		return false, err
	}
	return s.deps.Waits.Held(tx, ref.Project, d.ID)
}

// holderAway judges the holder as observed, from its lapse to its return.
func (s *Service) holderAway(tx *storage.Tx, d deliveryRecord) (bool, error) {
	holder, found, err := s.observed(tx, d.Recipient)
	return found && holder.State == "away", err
}

// Suspend deletes the delivery's inactive deadline when a wait is declared on it.
func (s *Service) Suspend(tx *storage.Tx, delivery string) error {
	return s.deleteInactive(tx, delivery)
}

// Resume ends the last hold at from. A met wait is progress: it records the
// activity and opens a new episode, as related progress does. A cleared wait
// only arms the deadline one window after from, in the same episode.
func (s *Service) Resume(tx *storage.Tx, delivery string, from time.Time, met bool) error {
	d, found, err := s.loadDelivery(tx, delivery)
	if err != nil || !found {
		return err
	}
	if met {
		return s.recordActivity(tx, &d, from)
	}
	d.LastActivityAt = contract.FormatTime(from) // The deadline's base only; d is not saved.
	return s.armInactive(tx, d)
}

// Raise records the inactive stall at at, in a new episode, so the alert is not
// de-duplicated against an earlier one in this request, and tells the holder
// too. It arms no deadline: applyInactive would re-check the last activity and
// re-arm instead of alerting. Nothing blames an away holder (D109).
func (s *Service) Raise(tx *storage.Tx, delivery string, at time.Time) error {
	d, found, err := s.loadDelivery(tx, delivery)
	if err != nil || !found || d.Consumption != "leased" {
		return err
	}
	if away, err := s.holderAway(tx, d); err != nil || away {
		return err
	}
	defer tx.Change(tx.CurrentChange())
	tx.Change(storage.Change{By: "rule", Name: core.RuleInactive})
	d.EpisodeSeq, d.Stall = d.episode()+1, nil
	return s.stallInactive(tx, d, at, true)
}

// stallInactive records the stall and raises its alert while the obligation is
// open. A stall already recorded in this episode keeps its onset: a timer
// resumed by a cleared wait fires again without a new episode. The manager
// tells the lead once per episode; tellHolder also sends the holder its copy.
func (s *Service) stallInactive(tx *storage.Tx, d deliveryRecord, at time.Time, tellHolder bool) error {
	o, found, err := s.loadObligation(tx, d.Message.ID, d.Recipient)
	if err != nil || !found || o.State != "open" {
		return err
	}
	if d.Stall == nil || d.Stall.Rule != core.RuleInactive {
		d.markStalled(core.RuleInactive, at)
		if err := s.saveDelivery(tx, &d); err != nil {
			return err
		}
	}
	ref, err := s.deliveryRef(tx, d)
	if err != nil {
		return err
	}
	if err := s.deps.StallHook.Stalled(tx, ref, core.RuleInactive, at); err != nil || !tellHolder {
		return err
	}
	lead, live, err := s.deps.Members.LiveLeadAt(tx, ref.Project, at)
	if err != nil || live && lead == d.Recipient { // A holder that is the lead has the lead's copy.
		return err
	}
	_, err = s.PublishAlert(tx, ref.Project, d.Recipient, core.AlertEvent{Rule: core.RuleInactive, Delivery: d.ID, Request: ref.Request, Episode: d.EpisodeSeq}, at)
	return err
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
	return s.stallInactive(tx, d, due.Deadline, false)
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
