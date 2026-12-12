package messaging

import (
	"testing"

	"github.com/kentonium3/agent-bus/internal/contract"
)

// TestSendWithoutSelectorRefused owns the message.send refusal for a body that
// names neither recipients (to) nor a program: the server refuses it with
// request_invalid at /to before any handler runs. Either selector alone passes.
func TestSendWithoutSelectorRefused(t *testing.T) {
	const base = `"schema_version":1,"kind":"question","body":"b","session":"s-0123456789abcdefghijklmnop","project":"pa"`
	_, refusal := contract.Decode([]byte(`{`+base+`}`), sendShape)
	if refusal == nil || refusal.Code != contract.CodeRequestInvalid {
		t.Fatalf("no selector: refusal = %#v, want %s", refusal, contract.CodeRequestInvalid)
	}
	if got, ok := refusal.Data.(data); !ok || got["pointer"] != "/to" || got["reason"] != "missing" {
		t.Fatalf("no selector: data = %#v, want pointer /to, reason missing", refusal.Data)
	}
	for name, body := range map[string]string{
		"to only":      `{` + base + `,"to":["s-abcdefghijklmnop0123456789"]}`,
		"program only": `{` + base + `,"program":"pm"}`,
	} {
		if _, refusal := contract.Decode([]byte(body), sendShape); refusal != nil {
			t.Fatalf("%s: unexpected refusal %#v", name, refusal)
		}
	}
}
