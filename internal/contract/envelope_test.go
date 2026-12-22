package contract

import (
	"bytes"
	"encoding/json"
	"os"
	"testing"
)

func TestRegistrationRefusalEnvelope(t *testing.T) {
	data, err := os.ReadFile("../../docs/design/slice-1-contracts/vectors/identity.json")
	if err != nil {
		t.Fatal(err)
	}
	var suite struct {
		Vectors []struct {
			ID    string
			Steps []struct {
				Expect struct{ Body json.RawMessage }
			}
		}
	}
	if err := json.Unmarshal(data, &suite); err != nil {
		t.Fatal(err)
	}
	for _, v := range suite.Vectors {
		if v.ID != "id-wrong-secret" {
			continue
		}
		var want bytes.Buffer
		if err := json.Compact(&want, v.Steps[0].Expect.Body); err != nil {
			t.Fatal(err)
		}
		if got := RefusalEnvelope("identity.register", Refuse(CodeUnauthenticated)); !bytes.Equal(got, want.Bytes()) {
			t.Fatalf("got %s, want %s", got, want.Bytes())
		}
		return
	}
	t.Fatal("id-wrong-secret missing")
}
func TestRefusalScope(t *testing.T) {
	got := RefusalEnvelope("controller.run", Refuse(CodeRootNotFound).WithScope(&Scope{RootSHA256: "digest"}))
	if !bytes.Contains(got, []byte(`"scope":{"root_sha256":"digest"}`)) {
		t.Fatalf("missing scope in %s", got)
	}
}

func TestEnvelopeWarnings(t *testing.T) {
	wantWarnings, err := json.Marshal([]map[string]string{
		{"code": "wake_not_observed", "message": Message(WarnWakeNotObserved)},
		{"code": "seat_state_changed", "message": Message(WarnSeatStateChanged)},
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, tt := range []struct {
		name     string
		warnings []Warning
		replayed bool
		want     string
	}{
		{name: "empty", want: "[]"},
		{name: "original", warnings: []Warning{{Code: WarnWakeNotObserved}, {Code: WarnSeatStateChanged}}, want: string(wantWarnings)},
		{name: "replayed", warnings: []Warning{{Code: WarnWakeNotObserved}, {Code: WarnSeatStateChanged}}, replayed: true, want: string(wantWarnings)},
	} {
		t.Run(tt.name, func(t *testing.T) {
			raw := Envelope("session.join", Result{Code: CodeOK, Warnings: tt.warnings, Replayed: tt.replayed})
			var body struct {
				Warnings json.RawMessage
				Replayed *bool
			}
			if err := json.Unmarshal(raw, &body); err != nil {
				t.Fatal(err)
			}
			if string(body.Warnings) != tt.want {
				t.Errorf("warnings = %s, want %s", body.Warnings, tt.want)
			}
			if tt.replayed && (body.Replayed == nil || !*body.Replayed) || !tt.replayed && body.Replayed != nil {
				t.Errorf("unexpected replay marker in %s", raw)
			}
		})
	}
}

func TestHTTPStatus(t *testing.T) {
	for _, c := range []struct {
		code         Code
		status, want int
	}{{CodeOK, 200, 200}, {CodeOK, 201, 201}, {CodeUnauthenticated, 201, 401}, {CodeInternalError, 201, 500}} {
		if got := HTTPStatus(c.code, c.status); got != c.want {
			t.Errorf("%s = %d, want %d", c.code, got, c.want)
		}
	}
}
