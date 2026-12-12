package messaging

import (
	"encoding/json"
	"errors"
	"math"
	"slices"
	"time"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/storage"
)

const handoverUncertain = "handover_uncertain"

var (
	handoverClaimShape   = versioned(contract.RequiredMember("delivery", deliveryIDShape))
	handoverConfirmShape = versioned(contract.RequiredMember("delivery", deliveryIDShape), contract.RequiredMember("handover_epoch", epochShape))
)

// The hold lookup uses the same transaction that installs the lease.
type handoverSeatHold interface {
	HandoverSeatHold(*storage.Tx, string) (string, bool, error)
}

func (s *Service) handoverOps() []op.Op {
	return []op.Op{
		{Name: "wake.handover_claim", Method: "POST", Bearers: op.Session, Owner: "messaging", Policy: writePolicy, OK: 200, Shape: handoverClaimShape, Handle: s.handoverClaim, Replay: s.replayHandoverClaim},
		{Name: "wake.handover_confirm", Method: "POST", Bearers: op.Session, Owner: "messaging", Policy: writePolicy, OK: 200, Shape: handoverConfirmShape, Handle: s.handoverConfirm},
	}
}

type handoverIntent struct {
	Delivery string
	Epoch    uint64 `json:"handover_epoch"`
}

func (s *Service) recipientDelivery(c *op.Call, id string) (deliveryRecord, error) {
	d, found, err := s.loadDelivery(c.Tx, id)
	if err == nil && (!found || d.Recipient != c.Principal.SessionID) {
		err = contract.Refuse(contract.CodeNotFound)
	}
	return d, err
}

func (s *Service) handoverDelivery(c *op.Call) (deliveryRecord, uint64, error) {
	var intent handoverIntent
	if err := json.Unmarshal(c.Body, &intent); err != nil {
		return deliveryRecord{}, 0, err
	}
	d, err := s.recipientDelivery(c, intent.Delivery)
	if err != nil {
		return d, intent.Epoch, err
	}
	if d.ID != intent.Delivery {
		return d, intent.Epoch, errors.New("handover delivery record ID does not match storage key")
	}
	m, err := s.requiredDeliveryMessage(c.Tx, d)
	if err == nil {
		if _, isProgram := programOf(m.Conversation); isProgram {
			err = contract.Refuse(contract.CodeNotFound)
		}
	}
	return d, intent.Epoch, err
}

func (s *Service) claimDelivery(c *op.Call) (deliveryRecord, error) {
	d, _, err := s.handoverDelivery(c)
	if err == nil && !slices.Contains(c.Principal.Grants, "wake") {
		err = contract.Refuse(contract.CodeForbidden).WithData(data{"capability": "wake"})
	}
	return d, err
}

func (s *Service) replayHandoverClaim(c *op.Call, saved contract.Result) (contract.Result, error) {
	_, err := s.claimDelivery(c)
	return saved, err
}

func (s *Service) handoverClaim(c *op.Call) (contract.Result, error) {
	d, err := s.claimDelivery(c)
	if err != nil {
		return contract.Result{}, err
	}
	holds, ok := s.deps.Members.(handoverSeatHold)
	if !ok {
		return contract.Result{}, errors.New("handover seat hold service unavailable")
	}
	seat, held, err := holds.HandoverSeatHold(c.Tx, d.Recipient)
	if err != nil {
		return contract.Result{}, err
	}
	if held {
		return contract.Result{}, contract.Refuse(contract.CodeOperatorStopped).WithData(data{"seat": seat})
	}
	if d.Consumption == "acknowledged" || d.Consumption == "withdrawn" || d.Handover == "handed" || d.Handover == "handover_uncertain" {
		return contract.Result{}, contract.Refuse(contract.CodeStateConflict)
	}
	if d.Handover == "handing" && d.HandoverLease != nil {
		deadline, err := contract.ParseTime(d.HandoverLease.Deadline)
		if err != nil {
			return contract.Result{}, err
		}
		if c.Now.Before(deadline) {
			refusal := contract.Refuse(contract.CodeBusy)
			refusal.RetryAfter = int(math.Ceil(deadline.Sub(c.Now).Seconds()))
			return contract.Result{}, refusal
		}
	}
	if d.Handover != "not_handed" {
		return contract.Result{}, contract.Refuse(contract.CodeStateConflict)
	}
	ref, err := s.deliveryRef(c.Tx, d)
	if err != nil {
		return contract.Result{}, err
	}
	expiry, found, err := s.deps.Policy.Expiry(c.Tx, ref.Project)
	if err != nil {
		return contract.Result{}, err
	}
	seconds := core.ExpirySeconds(expiry.HandoverLeaseSeconds, 300, found)
	deadline := c.Now.Add(time.Duration(seconds) * time.Second)
	d.HandoverEpoch++
	d.Handover = "handing"
	d.HandoverLease = &handoverLease{Holder: d.Recipient, HandoverEpoch: d.HandoverEpoch, Deadline: contract.FormatTime(deadline)}
	if err := s.owned.In(c.Tx).PutIndex("deadlines", deadlineKey(deadline, core.RuleHandoverUncertain, d.ID), nil); err != nil {
		return contract.Result{}, err
	}
	return s.saveDeliveryOK(c.Tx, d, true, data{
		"handover_lease": data{"epoch": d.HandoverEpoch, "deadline": d.HandoverLease.Deadline},
		"effect_key":     d.EffectKey,
	})
}

func (s *Service) handoverConfirm(c *op.Call) (contract.Result, error) {
	d, epoch, err := s.handoverDelivery(c)
	if err != nil {
		return contract.Result{}, err
	}
	lease := d.HandoverLease
	if d.Handover != "handing" || lease == nil || lease.Holder != d.Recipient || lease.HandoverEpoch != epoch || d.HandoverEpoch != epoch {
		return contract.Result{}, contract.Refuse(contract.CodeLeaseNotHeld)
	}
	deadline, err := contract.ParseTime(lease.Deadline)
	if err != nil {
		return contract.Result{}, err
	}
	if !c.Now.Before(deadline) {
		return contract.Result{}, contract.Refuse(contract.CodeLeaseNotHeld)
	}
	if err := s.owned.In(c.Tx).Delete("deadlines", deadlineKey(deadline, core.RuleHandoverUncertain, d.ID)); err != nil {
		return contract.Result{}, err
	}
	d.Handover, d.HandoverLease = "handed", nil
	return s.saveDeliveryOK(c.Tx, d, true, data{})
}

func (s *Service) saveDeliveryAndStamp(tx *storage.Tx, d *deliveryRecord) error {
	err := s.saveDelivery(tx, d)
	if err == nil {
		d.UpdatedAt = contract.FormatTime(tx.Now())
	}
	return err
}

func (s *Service) saveDeliveryOK(tx *storage.Tx, d deliveryRecord, party bool, result data) (contract.Result, error) {
	if err := s.saveDeliveryAndStamp(tx, &d); err != nil {
		return contract.Result{}, err
	}
	result["delivery"] = deliveryDetail(d, party)
	return contract.Result{Code: contract.CodeOK, Data: result}, nil
}
