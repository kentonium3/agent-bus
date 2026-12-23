package gates

import (
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/kentonium3/agent-bus/internal/contracttest/load"
	"github.com/kentonium3/agent-bus/internal/core"
)

func TestSeatEntryRecordCompatibility(t *testing.T) {
	root, err := load.FindModuleRoot(".")
	if err != nil {
		t.Fatal(err)
	}
	pkg, findings := load.Load(filepath.Join(root, sliceOne))
	if len(findings) != 0 {
		t.Fatal(findings)
	}
	compiler := load.NewCompiler(pkg)
	check := func(name, id string, value map[string]any, want bool) {
		t.Helper()
		schema, err := compiler.Compile("urn:agent-bus:contract:" + id)
		if err != nil {
			t.Fatal(err)
		}
		if err := schema.Validate(value); (err == nil) != want {
			t.Errorf("%s: valid = %v, want %v (error %v)", name, err == nil, want, err)
		}
	}
	const timestamp = "2026-01-01T00:00:00.000Z"
	const seatSchema = "store.membership.seats:1"
	legacy := map[string]any{
		"schema_version": 1, "id": "desk", "revision": 1, "generation": 1,
		"created_at": timestamp, "updated_at": timestamp,
		"last_change": map[string]any{"by": "command", "name": "seat.configure", "actor": nil},
		"project":     "sample", "role": "worker", "machine": "workstation", "provider": "codex",
		"backend": "terminal", "workspace": nil, "state": "vacant", "hold": false, "hold_epoch": 1,
		"reservation": nil, "bound_session": nil, "conversation_ref": nil,
	}
	// Since WP05 the stored seat root requires the three members too.
	check("a seat without the three members", seatSchema, legacy, false)
	current := maps.Clone(legacy)
	current["autostart"], current["operator_profile"], current["role_approval"] = false, nil, nil
	check("migrated defaults", seatSchema+"#/$defs/format6", current, true)
	for _, field := range []string{"autostart", "operator_profile", "role_approval"} {
		incomplete := maps.Clone(current)
		delete(incomplete, field)
		check("missing "+field, seatSchema+"#/$defs/format6", incomplete, false)
	}
	current["backend"], current["autostart"] = "attended", true
	check("attended autostart", seatSchema+"#/$defs/format6", current, false)

	const alertSchema = "event.alert:1"
	for _, event := range []core.AlertEvent{
		{Rule: core.RuleSeatUnready, Seat: "desk", LaunchID: "l-" + strings.Repeat("0", 26), Cause: "join_deadline", Since: timestamp},
		{Rule: "lead_absent", Project: "sample", Episode: 1},
	} {
		wire, err := json.Marshal(event)
		if err != nil {
			t.Fatal(err)
		}
		var fields map[string]any
		if err := json.Unmarshal(wire, &fields); err != nil {
			t.Fatal(err)
		}
		check(event.Rule, alertSchema, fields, true)
		if event.Rule == core.RuleSeatUnready {
			fields["request"] = nil
		} else {
			delete(fields, "request")
		}
		check(event.Rule+" wrong request presence", alertSchema, fields, false)
	}
}

func TestSeatEntryContractCoverage(t *testing.T) {
	root, err := load.FindModuleRoot(".")
	if err != nil {
		t.Fatal(err)
	}
	decisions, err := os.ReadFile(filepath.Join(root, sliceOne, "freeze.md"))
	if err != nil {
		t.Fatal(err)
	}
	if count := strings.Count(string(decisions), "\n| D110 |"); count != 1 {
		t.Errorf("found %d D110 decision rows, want one", count)
	}
	covered := map[string]bool{}
	for _, dir := range []string{sliceOne, sliceFour, sliceFourA, sliceSix} {
		pkg, findings := load.Load(filepath.Join(root, dir))
		if len(findings) != 0 {
			t.Fatal(findings)
		}
		for _, suite := range pkg.Suites {
			for _, vector := range suite.Vectors {
				if slices.Contains(vector.Cites, "D110") {
					for _, cite := range vector.Cites {
						covered[cite] = true
					}
				}
			}
		}
	}
	for n := 1; n <= 17; n++ {
		if !covered[fmt.Sprintf("C-%d", n)] {
			t.Errorf("C-%d has no D110 vector", n)
		}
	}
}
