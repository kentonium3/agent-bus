package match

import (
	"errors"
	"net/http"
	"testing"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/contracttest/model"
)

func TestHTTPStatusMismatchDiagnostics(t *testing.T) {
	const reason = "HTTP status differs (expected 201, actual 500"
	nextStep := "Repair or move data.path, then re-run."
	catalogue := &model.Catalogue{Codes: []model.CodeEntry{
		{Code: "ok"},
		{Code: "unsafe_location", NextStep: &nextStep},
	}}
	catalogue.IndexCodes()
	for _, tc := range []struct{ name, body, suffix string }{
		{"known code and step", string(contract.RefusalEnvelope("session.refresh",
			contract.Refuse(contract.CodeUnsafeLocation).WithCommand("synthetic-command-marker"))),
			`; code=unsafe_location; next_step="Repair or move data.path, then re-run.")`},
		{"unknown code", `{"code":"synthetic-code-marker","next_step":{"text":"synthetic-text-marker"}}`,
			"; code=<redacted>; next_step=<redacted>)"},
		{"untrusted step", `{"code":"unsafe_location","next_step":{"text":"synthetic-text-marker"}}`,
			"; code=unsafe_location; next_step=<redacted>)"},
		{"null step", `{"code":"ok","next_step":null,"data":{"bearer":"synthetic-data-marker"}}`,
			"; code=ok; next_step=null)"},
		{"non-JSON", "synthetic-output-marker", ")"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			expected := http.StatusCreated
			_, err := MatchHTTP(Expectation{Status: &expected}, HTTPResponse{
				Status: http.StatusInternalServerError,
				Header: http.Header{"Set-Cookie": {"synthetic-header-marker"}},
				Body:   []byte(tc.body),
			}, nil, Options{Catalogue: catalogue})
			var mismatch Mismatch
			if !errors.As(err, &mismatch) || mismatch.Pointer != "/status" || mismatch.Reason != reason+tc.suffix {
				t.Error("status mismatch did not contain exactly the safe diagnostic detail")
			}
		})
	}
}
