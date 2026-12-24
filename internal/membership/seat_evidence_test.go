package membership

import (
	"testing"

	"github.com/kentonium3/agent-bus/internal/contract"
)

// Risk (D121, slice-4 session.stop request schema): the closed stop shape
// refuses the restart release the start command sends, takes it without
// proven absence, takes another value, or a seat report gains the member.
func TestSessionStopReleaseShape(t *testing.T) {
	s, _, _ := seatEntryStore(t)
	stop := func(with map[string]any) map[string]any {
		body := map[string]any{"schema_version": 1, "seat": "desk", "launch_id": exampleID('l', 1), "hold_epoch": 0, "dispatch": "completed", "process": "absent"}
		for k, v := range with {
			body[k] = v
		}
		return body
	}
	for _, ok := range []map[string]any{nil, {"release": "restart"}, {"release": "restart", "dispatch": "unknown"}, {"process": "alive"}} {
		if refusal := seatShapeRefusal(t, s, "session.stop", stop(ok)); refusal != nil {
			t.Errorf("stop with %v refused: %+v", ok, refusal)
		}
	}
	for _, c := range []struct {
		operation string
		with      map[string]any
		pointer   string
	}{
		{"session.stop", map[string]any{"release": "restart", "process": "alive"}, "/process"},
		{"session.stop", map[string]any{"release": "restart", "process": "unknown"}, "/process"},
		{"session.stop", map[string]any{"release": "stop"}, "/release"},
		{"session.stop", map[string]any{"release": nil}, "/release"},
		{"seat.report", map[string]any{"release": "restart"}, "/release"},
	} {
		refusal := seatShapeRefusal(t, s, c.operation, stop(c.with))
		if refusal == nil || refusal.Code != contract.CodeRequestInvalid {
			t.Errorf("%s with %v = %+v, want request_invalid", c.operation, c.with, refusal)
		} else if data, _ := refusal.Data.(map[string]string); data != nil && data["pointer"] != c.pointer {
			t.Errorf("%s with %v points at %q, want %q", c.operation, c.with, data["pointer"], c.pointer)
		}
	}
}
