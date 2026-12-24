package contract

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"slices"
	"strings"
)

// SeatStartCheckOnlyHeader permits a seat decision or replay without reserving a new launch.
const SeatStartCheckOnlyHeader = "Agent-Bus-Seat-Start-Check-Only"

// SessionAuthorizationHeader carries a session's current bearer as a subject proof; never journaled.
const SessionAuthorizationHeader = "Agent-Bus-Session-Authorization"

var intentDefaults = map[string][]Field{
	"message.send":       {{Name: "subject"}},
	"observation.report": {{Name: "subject"}},
	"work.assign":        {{Name: "subject"}, {Name: "work_ref"}},
	"message.reconcile":  {{Name: "evidence"}},
	"work.begin":         {{Name: "evidence"}},
	"work.finish":        {{Name: "evidence"}},
	"message.ack":        {{Name: "cursor"}},
	"session.refresh":    {{Name: "presence"}},
	"session.join":       {{Name: "from_intent"}},
	"session.remove":     {{Name: "expected_effects_sha256"}},
	// No slice-1 operation declares the default field {Name: "remove", Value: false}.
}

var intentSets = map[string]string{
	"message.send": "to", "message.ack": "deliveries", "identity.register": "capabilities_declared",
}

func digest(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

// HandoverEffectKey hashes the canonical claim identity for a minted delivery ID.
func HandoverEffectKey(id string) string { return digest([]byte(`["handover","` + id + `"]`)) }

func IntentSHA256(op string, body []byte) (string, error) {
	value, refusal := parse(body)
	if refusal != nil {
		return "", refusal
	}
	obj, ok := value.(*Object)
	if !ok {
		return "", errors.New("intent body must be an object")
	}
	for _, field := range intentDefaults[op] {
		if !obj.Has(field.Name) {
			obj.Fields = append(obj.Fields, field)
		}
	}
	for i, field := range obj.Fields {
		switch {
		case op == "session.join" && field.Name == "launch_proof":
			proof, ok := field.Value.(string)
			if !ok {
				return "", errors.New("launch proof must be a string")
			}
			obj.Fields[i].Value = digest([]byte(proof))
		case intentSets[op] != "" && field.Name == intentSets[op]:
			items, ok := field.Value.([]any)
			if !ok {
				return "", errors.New("intent set must be an array")
			}
			for _, item := range items {
				if _, ok := item.(string); !ok {
					return "", errors.New("intent set items must be strings")
				}
			}
			slices.SortFunc(items, func(a, b any) int { return compareUTF16(a.(string), b.(string)) })
		}
	}
	var out strings.Builder
	if err := writeCanonical(&out, []any{op, obj}); err != nil {
		return "", err
	}
	return digest([]byte(out.String())), nil
}
