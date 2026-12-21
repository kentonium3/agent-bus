package messaging

import (
	"fmt"
	"time"

	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/storage"
)

const ruleRestore = "restore"

type restoreStallHook interface {
	RestoreStalled(tx *storage.Tx, ref core.DeliveryRef, at time.Time) error
}

// StallOpenWork stalls the deliveries of open obligations and queues their restore alerts.
func (s *Service) StallOpenWork(tx *storage.Tx, now time.Time) (int, error) {
	var open []obligationRecord
	if err := s.scanObligations(tx, nil, func(o obligationRecord) error {
		if o.State == "open" {
			open = append(open, o)
		}
		return nil
	}); err != nil {
		return 0, err
	}
	defer tx.Change(tx.CurrentChange())
	change := storage.Change{By: "rule", Name: ruleRestore}
	count := 0
	for _, o := range open {
		d, err := s.obligationDelivery(tx, o)
		if err != nil {
			return 0, fmt.Errorf("restore delivery %s: %w", o.Delivery, err)
		}
		if d.ID != o.Delivery {
			return 0, fmt.Errorf("restore delivery %s: record ID does not match storage key", o.Delivery)
		}
		alreadyStalled := d.Consumption == "stalled"
		switch d.Consumption {
		case "pending":
			// D3 takes the claim for the recipient before D6 stalls it.
			d.Consumption = "leased"
			d.ClaimEpoch++
			d.Claim = &claimRecord{Holder: d.Recipient, ClaimEpoch: d.ClaimEpoch}
			tx.Change(change)
			if err := s.saveDelivery(tx, &d); err != nil {
				return 0, err
			}
			if err := s.deleteNotBegun(tx, d.ID); err != nil {
				return 0, err
			}
		case "leased", "stalled":
		default:
			return 0, fmt.Errorf("restore delivery %s: open obligation has %s delivery", d.ID, d.Consumption)
		}
		d.Consumption = "stalled"
		d.markStalled(core.RuleDeliveryStalled, now)
		tx.Change(change)
		if err := s.saveDelivery(tx, &d); err != nil {
			return 0, err
		}
		ref, err := s.deliveryRef(tx, d)
		if err != nil {
			return 0, err
		}
		if alreadyStalled {
			hook, ok := s.deps.StallHook.(restoreStallHook)
			if !ok {
				return 0, fmt.Errorf("restore stall hook unavailable")
			}
			err = hook.RestoreStalled(tx, ref, now)
		} else {
			err = s.deps.StallHook.Stalled(tx, ref, core.RuleDeliveryStalled, now)
		}
		if err != nil {
			return 0, err
		}
		count++
	}
	return count, nil
}
