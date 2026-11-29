package messaging

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"testing"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/storage"
)

func TestDeliveryShape(t *testing.T) {
	assertRequestShape(t, "delivery", deliveryShape)
}

func TestDeliveryReceiptViews(t *testing.T) {
	f := newMessagingTest(t)
	message := f.publish("question", otherID, workerID)
	first, second := message.Deliveries[0], message.Deliveries[1]
	f.update(func(tx *storage.Tx) error {
		d, ok, err := f.service.loadDelivery(tx, second.ID)
		key := fmt.Sprintf("%x", sha256.Sum256([]byte(fmt.Sprintf(`["handover",%q]`, second.ID))))
		if err != nil || !ok || d.EffectKey != key || d.Consumption != "pending" || d.Handover != "not_handed" ||
			d.Claim != nil || d.ClaimEpoch != 0 || d.HandoverLease != nil || d.HandoverEpoch != 0 ||
			d.Evidence == nil || len(d.Evidence) != 0 || d.ExternalEffect != nil {
			t.Fatalf("new delivery = %+v, %v", d, err)
		}
		d.Evidence = []json.RawMessage{json.RawMessage(`{"kind":"holder_no_effect","note":"Example private note."}`)}
		return f.service.saveDelivery(tx, &d)
	})
	query := map[string]string{"message": message.ID}
	f.ok("message.ack", principal(workerID), data{"deliveries": []string{second.ID}}, nil)
	for _, id := range []string{leadID, workerID} {
		member := f.sessions[id]
		member.State = "retired"
		f.sessions[id] = member
	}

	for _, tc := range []struct {
		name         string
		caller       op.Principal
		messageParty bool
		ids          []string
		evidence     []bool
	}{
		{"sender", principal(leadID), true, []string{first.ID, second.ID}, []bool{true, true}},
		{"recipient", principal(workerID), true, []string{second.ID}, []bool{true}},
		{"recipient-with-roster", principal(workerID, "roster"), true, []string{first.ID, second.ID}, []bool{false, true}},
		{"operator", op.Principal{Kind: op.Operator}, false, []string{first.ID, second.ID}, []bool{false, false}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			checkReceipt(t, f.ok("message.delivery", tc.caller, nil, query), tc.messageParty, tc.ids, tc.evidence)
		})
	}

	discussion := f.publish("question", workerID)
	query = map[string]string{"message": discussion.ID}
	checkReceipt(t, f.ok("message.delivery", principal(otherID, "roster"), nil, query), false,
		[]string{discussion.Deliveries[0].ID}, []bool{false})
	for _, caller := range []op.Principal{principal(foreignID, "roster"), principal(otherID)} {
		f.refused("message.delivery", caller, nil, query, contract.CodeNotFound, nil, "")
	}
	f.refused("message.delivery", principal(leadID), nil, map[string]string{"message": exampleID('m', 99)}, contract.CodeNotFound, nil, "")
}

func checkReceipt(t *testing.T, result contract.Result, party bool, ids []string, evidence []bool) {
	t.Helper()
	raw, err := json.Marshal(result.Data)
	if err != nil {
		t.Fatal(err)
	}
	var receipt struct {
		Message    map[string]json.RawMessage
		Deliveries []map[string]json.RawMessage
	}
	if err := json.Unmarshal(raw, &receipt); err != nil {
		t.Fatal(err)
	}
	_, body := receipt.Message["body"]
	_, subject := receipt.Message["subject"]
	if body != party || subject != party || len(receipt.Deliveries) != len(ids) ||
		*result.Scope != (contract.Scope{Project: exampleProject}) {
		t.Fatalf("receipt = %s, scope %+v", raw, result.Scope)
	}
	for i, d := range receipt.Deliveries {
		_, gotEvidence := d["evidence"]
		if string(d["id"]) != fmt.Sprintf("%q", ids[i]) || gotEvidence != evidence[i] || len(d["effect_key"]) == 0 {
			t.Fatalf("delivery %d = %s", i, raw)
		}
	}
}
