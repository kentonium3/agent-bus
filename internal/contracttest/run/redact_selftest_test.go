package run

import (
	"bytes"
	"runtime"
	"strings"
	"testing"
)

func TestRedactionAcrossParts(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("managed fake-provider integration is Linux-only in slice 1")
	}
	requireLoopback(t)
	integrationTemp(t)
	stub, runner := buildStubTarget(t, ""), buildIntegrationRunner(t)
	pkg := loadIntegrationPackage(t, twoPartPackage())
	failures := map[string]string{
		"tp-redact-bearer":          "string differs",
		"tp-redact-proof":           "kind differs",
		"tp-redact-retry-key":       "HTTP status differs (expected 201, actual 200; code=ok; next_step=null)",
		"tp-redact-nonce-valid":     "notification_menu_choice not found",
		"tp-redact-nonce-malformed": "instructions notification malformed",
		"tp-redact-report-mask":     "unknown store family",
	}
	// The CLI has no preset flag. The fixture writes and binds the synthetic
	// inputs through read_file, or captures the nonce through fake_provider.
	noMarkers := func(t *testing.T, output []byte) {
		t.Helper()
		for _, kind := range []string{"bearer", "proof", "retry-key", "channel-nonce"} {
			if bytes.Contains(output, []byte("synthetic-marker-"+kind)) {
				t.Fatalf("report exposed the %s sentinel", kind)
			}
		}
	}
	for _, suite := range pkg.Suites {
		for _, vector := range suite.Vectors {
			if !strings.HasPrefix(vector.ID, "tp-redact-") {
				continue
			}
			reason, ok := failures[vector.ID]
			if !ok {
				t.Fatalf("%s missing a redaction expectation", vector.ID)
			}
			delete(failures, vector.ID)
			step := vector.Steps[len(vector.Steps)-1].Pointer
			t.Run(vector.ID, func(t *testing.T) {
				for _, format := range []string{"text", "json"} {
					t.Run(format, func(t *testing.T) {
						out, stderr := runIntegrationCLI(t, runner, stub, twoPartPackage(), vector.ID, format == "json")
						noMarkers(t, out)
						noMarkers(t, stderr)
						if format == "text" {
							line := "failed " + vector.ID + " " + step + ": "
							if first, _, _ := strings.Cut(string(out), "\n"); !strings.HasPrefix(first, line) || !strings.Contains(first, reason) {
								t.Fatalf("expected failure at %s (%s)", step, reason)
							}
							return
						}
						report := decodeIntegrationReport(t, out)
						if len(report.Results) != 1 {
							t.Fatal("expected exactly one redaction result")
						}
						row := report.Results[0]
						noMarkers(t, []byte(row.Reason))
						if row.ID != vector.ID || row.Outcome != "failed" || !strings.HasPrefix(row.Reason, step+": ") || !strings.Contains(row.Reason, reason) {
							t.Fatalf("expected failure at %s (%s)", step, reason)
						}
					})
				}
			})
		}
	}
	if len(failures) != 0 {
		t.Fatal("redaction package is missing expected vectors")
	}
}
