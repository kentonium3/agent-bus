package contract

import (
	"crypto/rand"
	"fmt"
)

const idAlphabet = "0123456789abcdefghijklmnopqrstuvwxyz"

func NewID(prefix byte) (string, error) {
	if !validPrefix(prefix) {
		return "", fmt.Errorf("invalid ID prefix %q", prefix)
	}
	// Reject bytes outside a multiple of the alphabet size to avoid modulo bias.
	id := [28]byte{prefix, '-'}
	for i := 2; i < len(id); {
		var random [32]byte
		if _, err := rand.Read(random[:]); err != nil {
			return "", err
		}
		for _, b := range random {
			if b >= 252 {
				continue
			}
			id[i] = idAlphabet[int(b)%len(idAlphabet)]
			i++
			if i == len(id) {
				break
			}
		}
	}
	return string(id[:]), nil
}
func validPrefix(prefix byte) bool {
	switch prefix {
	case 'a', 'r', 'c', 'j', 's', 'm', 'd', 'l', 'o', 'p':
		return true
	default:
		return false
	}
}
func validID(id string, prefix byte) bool {
	if len(id) != 28 || id[0] != prefix || id[1] != '-' {
		return false
	}
	for i := 2; i < len(id); i++ {
		c := id[i]
		if (c < '0' || c > '9') && (c < 'a' || c > 'z') {
			return false
		}
	}
	return true
}
func ValidAgentID(id string) bool        { return validID(id, 'a') }
func ValidRegistrationID(id string) bool { return validID(id, 'r') }
func ValidBearerID(id string) bool       { return validID(id, 'c') }
func ValidIntentID(id string) bool       { return validID(id, 'j') }
func ValidSessionID(id string) bool      { return validID(id, 's') }
func ValidMessageID(id string) bool      { return validID(id, 'm') }
func ValidDeliveryID(id string) bool     { return validID(id, 'd') }
func ValidLaunchID(id string) bool       { return validID(id, 'l') }
func ValidObservationID(id string) bool  { return validID(id, 'o') }
func ValidApprovalID(id string) bool     { return validID(id, 'p') }

// NewConversationRef returns a random version-4 UUID for a conversation.
func NewConversationRef() (string, error) {
	var id [16]byte
	if _, err := rand.Read(id[:]); err != nil {
		return "", err
	}
	id[6] = id[6]&0x0f | 0x40
	id[8] = id[8]&0x3f | 0x80
	// Hexadecimal UUIDs cannot contain the reserved infix "example".
	return fmt.Sprintf("%x-%x-%x-%x-%x", id[:4], id[4:6], id[6:8], id[8:10], id[10:]), nil
}
