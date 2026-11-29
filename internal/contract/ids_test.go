package contract

import "testing"

func TestIDs(t *testing.T) {
	for prefix, valid := range map[byte]func(string) bool{'a': ValidAgentID, 'r': ValidRegistrationID, 'c': ValidBearerID, 'j': ValidIntentID, 's': ValidSessionID, 'm': ValidMessageID, 'd': ValidDeliveryID, 'l': ValidLaunchID, 'o': ValidObservationID, 'p': ValidApprovalID} {
		id, err := NewID(prefix)
		if err != nil || !valid(id) || valid(id[:27]) || valid(id[:27]+"A") || valid("x"+id[1:]) {
			t.Fatalf("bad ID for %c", prefix)
		}
	}
}
