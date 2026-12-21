package messaging

import (
	"errors"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/storage"
)

type stallRecord struct {
	Rule  string `json:"rule"`
	Since string `json:"since"`
}

// markStalled records the work stall rule with the time its alert carries.
// Episode resets (onActivity, enterPending, assignee return, closeWork) clear it.
func (d *deliveryRecord) markStalled(rule string, since time.Time) {
	d.Stall = &stallRecord{Rule: rule, Since: contract.FormatTime(since)}
}

// Claims belong to the recipient and are kept in the inbox until terminal.
// The inbox key orders them by message sequence.
func (s *Service) visitHeldClaims(tx *storage.Tx, sessionID string, visit func(deliveryRecord) error) error {
	return s.owned.In(tx).Scan("inbox", []any{sessionID}, func(key []any, _ []byte) error {
		id := key[2].(string)
		d, ok, err := s.loadDelivery(tx, id)
		if err != nil {
			return err
		}
		if !ok {
			return errors.New("inbox delivery missing")
		}
		if d.ID != id {
			return errors.New("inbox delivery record ID does not match storage key")
		}
		if (d.Consumption == "leased" || d.Consumption == "stalled") && d.Claim != nil && d.Claim.Holder == sessionID {
			return visit(d)
		}
		return nil
	})
}

func (s *Service) HeldClaims(tx *storage.Tx, sessionID string) ([]core.HeldClaim, error) {
	claims := []core.HeldClaim{}
	err := s.visitHeldClaims(tx, sessionID, func(d deliveryRecord) error {
		if d.Consumption == "leased" {
			claims = append(claims, core.HeldClaim{DeliveryID: d.ID, RequestSequence: d.Message.Sequence})
		}
		return nil
	})
	return claims, err
}

func (s *Service) StallHeldBy(tx *storage.Tx, sessionID string, at time.Time) ([]contract.Effect, error) {
	var deliveries []deliveryRecord
	if err := s.visitHeldClaims(tx, sessionID, func(d deliveryRecord) error {
		if d.Consumption == "leased" {
			deliveries = append(deliveries, d)
		}
		return nil
	}); err != nil {
		return nil, err
	}
	effects := make([]contract.Effect, 0, len(deliveries))
	defer tx.Change(tx.CurrentChange())
	for _, d := range deliveries {
		ref, err := s.deliveryRef(tx, d)
		if err != nil {
			return nil, err
		}
		tx.Change(storage.Change{By: "rule", Name: core.RuleHolderGone})
		d.Consumption = "stalled"
		d.markStalled(core.RuleDeliveryStalled, at)
		if err := s.deleteInactive(tx, d.ID); err != nil {
			return nil, err
		}
		if err := s.saveDelivery(tx, &d); err != nil {
			return nil, err
		}
		if err := s.deps.StallHook.Stalled(tx, ref, core.RuleDeliveryStalled, at); err != nil {
			return nil, err
		}
		effects = append(effects, contract.Effect{Kind: "work_claim", Target: d.ID, Result: "applied"})
	}
	return effects, nil
}

func (s *Service) requiredDeliveryMessage(tx *storage.Tx, d deliveryRecord) (messageRecord, error) {
	m, found, err := s.loadMessage(tx, d.Message.Sequence)
	if err == nil && !found {
		err = errors.New("delivery message missing")
	}
	return m, err
}

func (s *Service) deliveryRef(tx *storage.Tx, d deliveryRecord) (core.DeliveryRef, error) {
	m, err := s.requiredDeliveryMessage(tx, d)
	if err != nil {
		return core.DeliveryRef{}, err
	}
	ref := core.DeliveryRef{ID: d.ID, MessageID: m.ID, Sequence: m.Sequence, Recipient: d.Recipient, Project: m.Conversation}
	if m.Kind == "request" {
		ref.Request = &m.ID
	}
	return ref, nil
}

func (s *Service) DeliveryState(tx *storage.Tx, deliveryID string) (core.DeliveryState, error) {
	d, ok, err := s.loadDelivery(tx, deliveryID)
	if err != nil {
		return core.DeliveryState{}, err
	}
	if !ok {
		return core.DeliveryState{}, errors.New("delivery missing")
	}
	ref, err := s.deliveryRef(tx, d)
	if err != nil {
		return core.DeliveryState{}, err
	}
	state := core.DeliveryState{Consumption: d.Consumption, Project: ref.Project}
	if ref.Request != nil {
		state.Request = *ref.Request
	}
	switch d.Consumption {
	case "pending":
		state.Episode = d.ClaimEpoch + 1
	case "stalled":
		state.Episode = d.ClaimEpoch
	}
	return state, nil
}

func deadlineKey(deadline time.Time, rule, deliveryID string) []any {
	return []any{uint64(deadline.UnixMilli()), rule, deliveryID}
}

func (s *Service) notBegunDeadline(tx *storage.Tx, project string, now time.Time) (time.Time, error) {
	expiry, found, err := s.deps.Policy.Expiry(tx, project)
	if err != nil {
		return time.Time{}, err
	}
	seconds := core.ExpirySeconds(expiry.StallNotBegunSeconds, 900, found)
	return now.Add(time.Duration(seconds) * time.Second), nil
}

func (s *Service) addNotBegun(tx *storage.Tx, deliveryID string, deadline time.Time) error {
	return s.owned.In(tx).PutIndex("deadlines", deadlineKey(deadline, core.RuleNotBegun, deliveryID), nil)
}

func (s *Service) deleteNotBegun(tx *storage.Tx, deliveryID string) error {
	// Use the stored deadline. Policy may have changed since assignment.
	return s.owned.In(tx).DeleteScanned("deadlines", func(key []any, _ []byte) (bool, error) {
		return key[1] == core.RuleNotBegun && key[2] == deliveryID, nil
	})
}

func (s *Service) Due(tx *storage.Tx, upTo time.Time) ([]core.Due, error) {
	due := []core.Due{}
	if upTo.UnixMilli() < 0 {
		return due, nil
	}
	err := s.owned.In(tx).ScanTo("deadlines", []any{uint64(upTo.UnixMilli())}, func(key []any, _ []byte) error {
		rule := key[1].(string)
		if rule != core.RuleNotBegun && rule != core.RuleHandoverUncertain && rule != core.RuleInactive {
			return nil
		}
		entry := core.Due{Deadline: time.UnixMilli(int64(key[0].(uint64))).UTC(), Rule: rule, Subject: key[2].(string), Owner: "messaging"}
		if rule == core.RuleHandoverUncertain {
			d, found, err := s.loadDelivery(tx, entry.Subject)
			if err != nil {
				return err
			}
			if found && currentHandoverDeadline(d, entry) {
				entry.HandoverEpoch = d.HandoverEpoch
			}
		}
		due = append(due, entry)
		return nil
	})
	return due, err
}

func (s *Service) Apply(tx *storage.Tx, due core.Due) error {
	if due.Rule == core.RuleInactive {
		return s.applyInactive(tx, due)
	}
	if due.Rule == core.RuleHandoverUncertain {
		return s.expireHandover(tx, due)
	}
	if due.Rule != core.RuleNotBegun {
		return errors.New("unsupported messaging deadline rule")
	}
	bucket := s.owned.In(tx)
	key := deadlineKey(due.Deadline, core.RuleNotBegun, due.Subject)
	_, found, err := bucket.Get("deadlines", key)
	if err != nil || !found {
		return err
	}
	defer tx.Change(tx.CurrentChange())
	tx.Change(storage.Change{By: "rule", Name: core.RuleNotBegun})
	if err := bucket.Delete("deadlines", key); err != nil {
		return err
	}
	d, found, err := s.loadDelivery(tx, due.Subject)
	// Begin deletes its not-begun index entry, so a remaining entry belongs
	// to the current pending period, including a defer with a retained claim epoch.
	if err != nil || !found || d.Consumption != "pending" {
		return err
	}
	o, found, err := s.loadObligation(tx, d.Message.ID, d.Recipient)
	if err != nil || !found || o.State != "open" {
		return err
	}
	assignee, found, err := s.deps.Members.Session(tx, d.Recipient)
	if err != nil || !found || !liveSession(assignee) {
		return err
	}
	d.markStalled(core.RuleNotBegun, due.Deadline)
	if err := s.saveDelivery(tx, &d); err != nil {
		return err
	}
	ref, err := s.deliveryRef(tx, d)
	if err != nil {
		return err
	}
	return s.deps.StallHook.Stalled(tx, ref, core.RuleNotBegun, due.Deadline)
}

func currentHandoverDeadline(d deliveryRecord, due core.Due) bool {
	lease := d.HandoverLease
	return d.ID == due.Subject && d.Handover == "handing" && lease != nil &&
		d.HandoverEpoch > 0 && lease.HandoverEpoch == d.HandoverEpoch &&
		lease.Holder == d.Recipient && lease.Deadline == contract.FormatTime(due.Deadline)
}

func (s *Service) expireHandover(tx *storage.Tx, due core.Due) error {
	bucket, key := s.owned.In(tx), deadlineKey(due.Deadline, core.RuleHandoverUncertain, due.Subject)
	_, found, err := bucket.Get("deadlines", key)
	if err != nil || !found {
		return err
	}
	d, found, err := s.loadDelivery(tx, due.Subject)
	if err != nil {
		return err
	}
	if !found || !currentHandoverDeadline(d, due) {
		return bucket.Delete("deadlines", key)
	}
	if due.HandoverEpoch != d.HandoverEpoch {
		return nil
	}
	defer tx.Change(tx.CurrentChange())
	tx.Change(storage.Change{By: "rule", Name: core.RuleHandoverUncertain})
	d.Handover, d.HandoverLease = handoverUncertain, nil
	if err := s.saveDelivery(tx, &d); err != nil {
		return err
	}
	if err := bucket.Delete("deadlines", key); err != nil {
		return err
	}
	ref, err := s.deliveryRef(tx, d)
	if err != nil {
		return err
	}
	ref.HandoverEpoch = d.HandoverEpoch
	return s.deps.StallHook.Stalled(tx, ref, core.RuleHandoverUncertain, due.Deadline)
}
