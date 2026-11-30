package match

import (
	"errors"
	"testing"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/contracttest/model"
)

func TestCLIExitMismatchDiagnostics(t *testing.T) {
	const reason = "CLI exit code differs (expected 0, actual 3"
	const text = `"Repair or move data.path, then re-run."`
	nextStep := "Repair or move data.path, then re-run."
	catalogue := &model.Catalogue{Codes: []model.CodeEntry{
		{Code: "ok"},
		{Code: "unsafe_location", NextStep: &nextStep},
	}}
	catalogue.IndexCodes()
	for _, tc := range []struct{ name, stdout, suffix string }{
		{"known code and step", string(contract.RefusalEnvelope("session.refresh",
			contract.Refuse(contract.CodeUnsafeLocation).WithCommand("example-sensitive-command"))),
			"; code=unsafe_location; next_step=" + text + ")"},
		{"unknown code", `{"code":"example-sensitive-code","next_step":{"text":"example-sensitive-text"}}`,
			"; code=<redacted>; next_step=<redacted>)"},
		{"untrusted step", `{"code":"unsafe_location","next_step":{"text":"example-sensitive-text"}}`,
			"; code=unsafe_location; next_step=<redacted>)"},
		{"null step", `{"code":"ok","next_step":null,"data":{"bearer":"example-sensitive-data"}}`,
			"; code=ok; next_step=null)"},
		{"non-JSON", "example-sensitive-output", ")"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			expected := 0
			_, err := MatchCLI(Expectation{Exit: &expected}, CLIResult{
				Exit: 3, Stdout: []byte(tc.stdout), Stderr: []byte("example-sensitive-stderr"),
			}, nil, Options{Catalogue: catalogue})
			var mismatch Mismatch
			if !errors.As(err, &mismatch) || mismatch.Pointer != "/exit" || mismatch.Reason != reason+tc.suffix {
				t.Error("exit mismatch did not contain exactly the safe diagnostic detail")
			}
		})
	}
}

func TestCLIExitMismatchWithoutCatalogue(t *testing.T) {
	expected := 0
	_, err := MatchCLI(Expectation{Exit: &expected}, CLIResult{
		Exit:   3,
		Stdout: contract.RefusalEnvelope("session.refresh", contract.Refuse(contract.CodeUnsafeLocation)),
	}, nil, Options{})
	const reason = "CLI exit code differs (expected 0, actual 3; code=<redacted>; next_step=<redacted>)"
	var mismatch Mismatch
	if !errors.As(err, &mismatch) || mismatch.Pointer != "/exit" || mismatch.Reason != reason {
		t.Error("exit mismatch without a catalogue did not redact the code and next step")
	}
}
