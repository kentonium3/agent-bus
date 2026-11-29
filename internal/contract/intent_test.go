package contract

import (
	"crypto/sha256"
	"fmt"
	"regexp"
	"testing"
)

func intent(t *testing.T, op, body string) string {
	t.Helper()
	got, err := IntentSHA256(op, []byte(body))
	if err != nil {
		t.Fatal(err)
	}
	return got
}

func TestIntentNormalization(t *testing.T) {
	for _, tt := range []struct{ op, left, right string }{
		{"message.send", `{"to":["role:b","role:a"],"body":"example"}`, `{"subject":null,"body":"example","to":["role:a","role:b"]}`},
		{"observation.report", "{}", `{"subject":null}`},
		{"work.assign", "{}", `{"subject":null,"work_ref":null}`},
		{"message.reconcile", "{}", `{"evidence":null}`},
		{"work.begin", "{}", `{"evidence":null}`},
		{"work.finish", "{}", `{"evidence":null}`},
		{"message.ack", `{"deliveries":["b","a"]}`, `{"deliveries":["a","b"],"cursor":null}`},
		{"session.refresh", "{}", `{"presence":null}`},
		{"session.join", "{}", `{"from_intent":null}`},
		{"session.remove", "{}", `{"expected_effects_sha256":null}`},
		{"identity.register", `{"capabilities_declared":["b","a"]}`, `{"capabilities_declared":["a","b"]}`},
	} {
		t.Run(tt.op, func(t *testing.T) {
			if intent(t, tt.op, tt.left) != intent(t, tt.op, tt.right) {
				t.Fatal("equivalent bodies produced different digests")
			}
		})
	}
	if intent(t, "work.begin", "{}") == intent(t, "work.finish", "{}") {
		t.Fatal("distinct operations shared a digest")
	}
	if intent(t, "message.send", "{}") == intent(t, "message.send", `{"cursor":null}`) {
		t.Fatal("default applied to a different operation's member")
	}
}

func TestIntentLaunchProof(t *testing.T) {
	const proof = "example-é"
	proofHash := sha256.Sum256([]byte(proof))
	canonical := fmt.Sprintf(`["session.join",{"from_intent":null,"launch_proof":"%x"}]`, proofHash)
	want := fmt.Sprintf("%x", sha256.Sum256([]byte(canonical)))
	got := intent(t, "session.join", `{"launch_proof":"example-é"}`)
	if got != want || !regexp.MustCompile(`^[0-9a-f]{64}$`).MatchString(got) {
		t.Fatalf("digest = %q, want %q", got, want)
	}
}

func TestIntentInvalid(t *testing.T) {
	for _, tt := range []struct{ op, body string }{
		{"message.send", `null`},
		{"message.send", `{"to":[1]}`},
		{"message.send", `{"to":"role:a"}`},
		{"session.join", `{"launch_proof":null}`},
		{"session.join", `{"a":1,"a":2}`},
	} {
		if _, err := IntentSHA256(tt.op, []byte(tt.body)); err == nil {
			t.Errorf("accepted invalid %s body %s", tt.op, tt.body)
		}
	}
}
