package api

import (
	"bytes"
	"encoding/json"
	"maps"
	"net/http"
	"slices"
	"testing"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contracttest/load"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/platform"
	"github.com/kentonium3/agent-bus/internal/status"
)

func TestRoutedOperationLogSchema(t *testing.T) {
	var logs bytes.Buffer
	clock := platform.SystemClock{}
	logger := serverLogger(&logs, clock)
	store := tempStore(t, Families(), nil)
	app := wire(store, clock, testOrigin, "example", logger, t.TempDir())
	logger.SetOperations(logOperations(app.Ops))
	h := newHandler(store, testOrigin, clock, app)

	check := func(name, path string, wantStatus int) {
		t.Run(name, func(t *testing.T) {
			logs.Reset()
			// Resolve the route without executing its operation.
			response := respond(h, request(http.MethodDelete, path, "", ""))
			if response.Code != wantStatus {
				t.Fatalf("HTTP status = %d, want %d", response.Code, wantStatus)
			}
			var line struct{ Operation string }
			if err := json.Unmarshal(logs.Bytes(), &line); err != nil {
				t.Fatal(err)
			}
			if line.Operation != name {
				t.Fatalf("logged operation = %q, want %q", line.Operation, name)
			}
			checkControllerSchema(t, "local.log-line:1", logs.Bytes())
		})
	}
	// Take expectations from the transport table checked by TestTransportTable.
	table := routes(append(healthOps(), app.Ops...))
	for path, operation := range table {
		check(operation.Name, path, http.StatusMethodNotAllowed)
	}
	check("http.unresolved", "/no-such-route", http.StatusNotFound)

	t.Run("LastChange", func(t *testing.T) {
		pkg, findings := load.Load("../../docs/design/slice-5-contracts")
		if len(findings) != 0 {
			t.Fatal(findings)
		}
		schema, err := load.NewCompiler(pkg).Compile("urn:agent-bus:contract:op.controller.status.response:1#/$defs/last_change/properties/name")
		if err != nil {
			t.Fatal(err)
		}
		if schema.Enum == nil {
			t.Fatal("controller.status last_change.name has no enum")
		}
		checkName := func(name string) {
			if !slices.Contains(schema.Enum.Values, any(name)) {
				t.Errorf("controller.status last_change.name enum is missing %q", name)
			}
		}

		for _, path := range slices.Sorted(maps.Keys(table)) {
			operation := table[path]
			// Authorization stamps protected operations. A lockout write can
			// stamp storage/meta even when the operation itself is read-only.
			if operation.Bearers != 0 {
				checkName(commandChange(operation.Name, op.Principal{}).Name)
			}
		}
		for _, name := range []string{
			"controller.configure", "controller.migrate", "restore", "instruction_changed",
			core.RuleSessionLease, core.RuleRetirement, core.RuleIntentDeadline, core.RuleSessionLeaseFloor,
			core.RuleHolderGone, core.RuleNotBegun, core.RuleDeliveryStalled,
		} {
			checkName(name)
		}
		for _, rule := range status.RetentionRules {
			checkName(rule.Name)
		}
	})
}
