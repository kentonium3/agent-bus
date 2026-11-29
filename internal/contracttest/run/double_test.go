package run

import (
	"encoding/json"
	"io"
	"net/http"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/kentonium3/agent-bus/internal/contracttest/load"
	"github.com/kentonium3/agent-bus/internal/contracttest/match"
	"github.com/kentonium3/agent-bus/internal/contracttest/model"
)

func TestDoubleLedgerDedup(t *testing.T) {
	var ledger providerDouble
	answer, first, _ := ledger.handover("a", true, false)
	if answer != "accepted" || first == "" || len(first) > 200 {
		t.Fatal("first handover must return accepted and issue a reference")
	}
	answer, reference, receipt := ledger.handover("a", true, true)
	if answer != "duplicate" || reference != first || receipt != "" || ledger.effects("a") != 1 {
		t.Fatal("duplicate must reuse the first reference without issuing a receipt or applying another effect")
	}
}

func TestDoubleLedgerNoDedup(t *testing.T) {
	var ledger providerDouble
	firstAnswer, first, _ := ledger.handover("a", true, false)
	secondAnswer, second, _ := ledger.handover("a", false, false)
	if firstAnswer != "accepted" || secondAnswer != "accepted" || second == "" || first == second || ledger.effects("a") != 2 {
		t.Fatal("disabling deduplication must apply another effect and issue a fresh reference")
	}
	answer, reference, _ := ledger.handover("a", true, false)
	if answer != "duplicate" || reference != first {
		t.Fatal("re-enabling deduplication must preserve the first reference")
	}
}

func TestDoubleLedgerFailedCounts(t *testing.T) {
	var ledger providerDouble
	answer, reference, receipt := ledger.handover("a", true, true)
	if answer != "accepted" || ledger.effects("a") != 1 {
		t.Fatal("a failed effect must be accepted and counted")
	}
	if reference == "" || receipt == "" || receipt == reference || len(receipt) > 200 {
		t.Fatal("a failed handover must issue a distinct, non-empty receipt of at most 200 characters")
	}
	answer, _, _ = ledger.handover("a", true, false)
	if answer != "duplicate" {
		t.Fatal("a key with a failed effect must still deduplicate")
	}
}

func TestDoubleLedgerPerKey(t *testing.T) {
	var ledger providerDouble
	for _, key := range []string{"a", "b"} {
		answer, _, _ := ledger.handover(key, true, false)
		if answer != "accepted" || ledger.effects(key) != 1 {
			t.Errorf("the first handover for key %q must be accepted and counted", key)
		}
	}
	if ledger.effects("unseen") != 0 {
		t.Fatal("unseen key must have zero effects")
	}
}

func TestDoublePreflight(t *testing.T) {
	dir := filepath.Join("..", "..", "..", "docs", "design", "slice-1-contracts")
	pkg, findings := load.Load(dir)
	if len(findings) != 0 {
		t.Fatalf("load frozen package: %+v", findings)
	}
	builtins := builtinRegistry()
	remaining := map[string]bool{"work-reconcile-destination": true, "work-destination-no-dedup": true}
	for _, suite := range pkg.Suites {
		for i := range suite.Vectors {
			v := &suite.Vectors[i]
			if !remaining[v.ID] {
				continue
			}
			delete(remaining, v.ID)
			t.Run(v.ID, func(t *testing.T) {
				setup := suite.Setup
				if v.Setup != nil {
					setup = *v.Setup
				}
				chain, ok := fixtureChain(pkg, setup)
				if !ok {
					t.Fatal("fixture chain unresolved")
				}
				registryReason(t, builtins, chain, v, "linux", "harness:provider_handover")
				if reason, pending := Preflight(chain, v, Managed, "linux"); pending || reason != "" {
					t.Errorf("default preflight = %q, %t, want runnable", reason, pending)
				}
			})
		}
	}
	if len(remaining) != 0 {
		t.Fatalf("frozen vectors missing: %v", remaining)
	}

	v := doublePackage(t).Suites[0].Vectors[0]
	if reason, pending := Preflight(nil, &v, External, "windows"); pending || reason != "" {
		t.Errorf("external Windows preflight = %q, %t, want runnable", reason, pending)
	}
}

func doublePackage(t *testing.T) *model.Package {
	t.Helper()
	pkg, findings := load.Load(filepath.Join("testdata", "doublepkg"))
	if len(findings) != 0 {
		t.Fatalf("load provider double package: %+v", findings)
	}
	return pkg
}

func doubleRun(t *testing.T, faults doubleActions, ids ...string) (Report, []byte) {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("TMPDIR", dir)
	t.Setenv("TMP", dir)
	t.Setenv("TEMP", dir)

	var mu sync.Mutex
	var lastBody []byte
	server, ca := externalServer(t, http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		if req.Method != http.MethodPost || req.URL.Path != "/echo" {
			http.NotFound(w, req)
			return
		}
		body, err := io.ReadAll(req.Body)
		if err != nil {
			http.Error(w, "cannot read echo request", http.StatusBadRequest)
			return
		}
		mu.Lock()
		lastBody = body
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(body)
	}))
	opts := Options{
		Server: server.URL,
		Only:   ids,
		Preset: map[string]match.Value{"trust_root_file": {V: ca}},
	}
	pkg := doublePackage(t)
	var report Report
	if faults == (doubleActions{}) {
		report = Run(t.Context(), pkg, opts)
	} else {
		reg := builtinRegistry()
		reg.add(registration{name: "provider_handover", handler: faults.handover})
		reg.add(registration{name: "provider_assert", handler: faults.assert})
		report = runWithRegistry(t.Context(), pkg, opts, reg)
	}
	mu.Lock()
	defer mu.Unlock()
	return report, lastBody
}

func assertDoubleFailure(t *testing.T, report Report, id, reason string) {
	t.Helper()
	for _, result := range report.Results {
		if result.ID == id {
			if result.Outcome != "failed" || result.Reason != reason {
				t.Fatalf("%s: got %s (%q), want failed (%q)", id, result.Outcome, result.Reason, reason)
			}
			t.Logf("%s: %s", id, result.Reason)
			return
		}
	}
	t.Fatalf("report missing %s", id)
}

func TestDoubleRun(t *testing.T) {
	outcomes := map[string]string{
		"double-dedup-on":              "passed",
		"double-dedup-off":             "passed",
		"double-duplicate-as-accepted": "failed",
		"double-first-as-duplicate":    "failed",
		"double-interleave-dedup":      "passed",
		"double-interleave-counts":     "passed",
		"double-failure-receipt":       "passed",
	}
	report, _ := doubleRun(t, doubleActions{},
		"double-dedup-on", "double-dedup-off", "double-duplicate-as-accepted", "double-first-as-duplicate",
		"double-interleave-dedup", "double-interleave-counts", "double-failure-receipt")
	assertResults(t, report, outcomes)
	assertDoubleFailure(t, report, "double-duplicate-as-accepted", "/vectors/2/steps/1: provider answered duplicate, expected accepted")
	assertDoubleFailure(t, report, "double-first-as-duplicate", "/vectors/3/steps/0: provider answered accepted, expected duplicate")
}

func TestDoubleDuplicateAnsweredAcceptedFails(t *testing.T) {
	report, _ := doubleRun(t, doubleActions{acceptDuplicates: true}, "double-dedup-on")
	assertResults(t, report, map[string]string{"double-dedup-on": "failed"})
	assertDoubleFailure(t, report, "double-dedup-on", "/vectors/0/steps/1: provider answered accepted, expected duplicate")
}

func TestDoubleFailureReceiptConsumed(t *testing.T) {
	report, body := doubleRun(t, doubleActions{}, "double-failure-receipt")
	assertResults(t, report, map[string]string{"double-failure-receipt": "passed"})
	var echoed struct {
		Reference string
		Receipt   string
	}
	if json.Unmarshal(body, &echoed) != nil || echoed.Reference == "" || echoed.Receipt == "" || echoed.Receipt == echoed.Reference {
		t.Fatal("echo request must contain distinct, non-empty reference and receipt values")
	}
}

func TestDoubleGlobalCounterFails(t *testing.T) {
	report, _ := doubleRun(t, doubleActions{globalCounter: true}, "double-interleave-dedup", "double-interleave-counts")
	assertResults(t, report, map[string]string{"double-interleave-dedup": "failed", "double-interleave-counts": "failed"})
	assertDoubleFailure(t, report, "double-interleave-dedup", "/vectors/4/steps/1: provider answered duplicate, expected accepted")
	assertDoubleFailure(t, report, "double-interleave-counts", "/vectors/5/steps/5: provider applied 5 effects for the key, expected 3")
}

func TestDoubleReceiptNeverBoundFails(t *testing.T) {
	report, body := doubleRun(t, doubleActions{omitReceipt: true}, "double-failure-receipt")
	assertResults(t, report, map[string]string{"double-failure-receipt": "failed"})
	assertDoubleFailure(t, report, "double-failure-receipt", "/vectors/6/steps/1: /http/body/receipt: undefined variable")
	if body != nil {
		t.Fatal("echo received a request with the receipt unbound")
	}
	t.Log("echo received no request")
}

func TestDoubleReportsCarryNoIssuedValues(t *testing.T) {
	for _, tc := range []struct {
		faults doubleActions
		ids    []string
	}{
		{doubleActions{acceptDuplicates: true}, []string{"double-dedup-on"}},
		{doubleActions{globalCounter: true}, []string{"double-interleave-dedup", "double-interleave-counts"}},
		{doubleActions{omitReceipt: true}, []string{"double-failure-receipt"}},
	} {
		report, _ := doubleRun(t, tc.faults, tc.ids...)
		if report.Failed != len(tc.ids) || report.Total != len(tc.ids) {
			t.Fatalf("expected a failed result for each control vector %v", tc.ids)
		}
		data, err := json.Marshal(report)
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(data), "example-job-") || strings.Contains(string(data), "example-receipt-") {
			t.Error("failed report contains an issued provider value")
		}
	}
}
