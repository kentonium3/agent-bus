package run

import (
	"context"
	"encoding/json"
	"errors"
	"maps"
	"path/filepath"
	"slices"

	"github.com/kentonium3/agent-bus/internal/contracttest/load"
	"github.com/kentonium3/agent-bus/internal/contracttest/model"
)

// D110 assigns each native fixture to one owner. The vector supplies observations,
// never a test selector, path or executable.
var seatEntryDrivers = map[string]struct{ pkg, test string }{
	"entry-admission":         {"internal/membership", "TestSeatEntryAdmission"},
	"entry-attach-pointers":   {"internal/wake", "TestAttachRepoPointers"},
	"entry-attended":          {"internal/cli", "TestAttendedSeatLifecycle"},
	"entry-autostart-run":     {"internal/cli", "TestAutostartReconcileTable"},
	"entry-autostart-unit":    {"internal/service", "TestAutostartUnitRendering"},
	"entry-channel-boundary":  {"internal/cli", "TestEnrollProviderBoundary"},
	"entry-configure":         {"internal/membership", "TestSeatConfigureEntry"},
	"entry-consent":           {"internal/launcher", "TestConsentScreenHandshake"},
	"entry-credential":        {"internal/cli", "TestOperatorCredentialMissingSeatProfile"},
	"entry-format-six":        {"internal/storage/migrate", "TestFormat6MigrateReopenRestore"},
	"entry-list":              {"internal/cli", "TestSeatListAndStatusPhases"},
	"entry-mode":              {"internal/cli", "TestStartSeatModeDecision"},
	"entry-pins":              {"internal/cli", "TestSeatLaunchPins"},
	"entry-policy-repos":      {"internal/governance", "TestRepoOnlyRepublishNoAcknowledgement"},
	"entry-process":           {"internal/cli", "TestProviderIdentitySurvivesLauncher"},
	"entry-profile":           {"internal/core", "TestOperatorProfileRendering"},
	"entry-provision":         {"internal/install", "TestSeatAddLocalRepoAndRetry"},
	"entry-questions":         {"internal/membership", "TestSeatQuestionsKindsAndAuthority"},
	"entry-restart":           {"internal/membership", "TestSeatRestartUsesMissionB"},
	"entry-role-grant":        {"internal/membership", "TestSeatRoleApprovalGrant"},
	"entry-terminal-required": {"internal/cli", "TestAttendedPreflightNoReservation"},
	"entry-unready":           {"internal/manager", "TestSeatUnreadyTriggersAndControls"},
	"entry-wake-questions":    {"internal/wake", "TestWakeSeatQuestionsBeforeAndAfterEnroll"},

	// D122: seat adoption. The owning work package writes each test.
	"adopt-client":             {"internal/cli", "TestSeatAdoptClient"},
	"adopt-format":             {"internal/storage/migrate", "TestFormatAdoptMigrateReopenRestore"},
	"adopt-recovery-start":     {"internal/cli", "TestAdoptRecoveryAndStart"},
	"adopt-restart":            {"internal/membership", "TestAdoptedSeatRestart"},
	"adopt-seat-add":           {"internal/install", "TestSeatAddAdoption"},
	"adopt-secret-scan":        {"internal/api", "TestAdoptionSecretScan"},
	"adopt-server":             {"internal/membership", "TestSeatAdoptServer"},
	"adopt-session-credential": {"internal/api", "TestSeatAdoptSessionCredential"},

	// D121: slice 1 has no seat actions, so one fixed wake test observes the
	// request order for both attach vectors.
	"attach-reconnect-current-binding": {"internal/wake", "TestAttachLaunchFirst"},
	"attach-resume-launch-first":       {"internal/wake", "TestAttachLaunchFirst"},
}

func init() {
	// The reused "seated" chain configures a terminal seat, which the contract
	// limits to Linux and macOS, so Windows declares the action pending
	// (kentonium3/agent-bus#335).
	register(registration{"seated_workspace", setupSeatedWorkspace, launchHarnessSupport})
	register(registration{"seat_entry_check", runSeatEntryCheck, managedOnly})
}

func runSeatEntryCheck(ctx context.Context, x *executor, step model.Step, _ []byte, _ string) error {
	driver, ok := seatEntryDrivers[x.vectorID]
	if !ok || len(step.Subst) != 0 {
		return errors.New("unknown or substituted seat entry check")
	}
	var args struct{ Cases map[string]json.RawMessage }
	if err := json.Unmarshal(step.Harness.Args, &args); err != nil || len(args.Cases) == 0 {
		return errors.New("seat entry check requires named cases")
	}
	argv := []string{"test", "-json", "-count=1", "-run", "^" + driver.test + "$", "./" + driver.pkg}
	env := []string{"AGENT_BUS_SEAT_CANDIDATE=" + x.cli, "AGENT_BUS_SEAT_CASES=" + string(step.Harness.Args)}
	return x.runHostedTest(ctx, driver.pkg, driver.test, "", env, argv, slices.Sorted(maps.Keys(args.Cases))...)
}

// Reuse the real, launched seat fixture for the slice-1 launch-print command.
// Its setup is empty, so no heartbeat or other fixture is active at entry.
func setupSeatedWorkspace(ctx context.Context, x *executor, step model.Step, _ []byte, _ string) error {
	if x.vectorID != "cl-launch-seat-workspace" || len(step.Subst) != 0 || string(step.Harness.Args) != "{}" {
		return errors.New("invalid seated workspace fixture")
	}
	pkg, findings := load.Load(filepath.Join(filepath.Dir(x.pkgRoot), "slice-4-contracts"))
	if len(findings) != 0 {
		return errors.New("cannot load the seated fixture")
	}
	chain, err := FixtureChain(pkg, "seated")
	if err != nil {
		return err
	}
	x.schemas = newSchemaCheck(pkg)
	for _, fixture := range chain {
		if err := x.runFixture(ctx, fixture); err != nil {
			return err
		}
	}
	conversation := x.vars.storedString("launch.1.conv")
	state, err := json.Marshal(cliStateArgs{Actor: "worker2", Conversation: &conversation, Programs: "fake"})
	if err != nil {
		return err
	}
	if err := x.writeCLIState(state); err != nil {
		return err
	}
	wake := x.vars.storedString("launch.wakefile")
	config := map[string]any{"command": x.cli, "args": []string{"attach", "--conversation", conversation}, "env": map[string]string{}}
	data, err := json.Marshal(map[string]any{"mcpServers": map[string]any{"agent-bus": config}})
	if err != nil {
		return err
	}
	if err := x.workspaceMkdir(filepath.Dir(wake), 0700); err != nil {
		return err
	}
	return x.workspaceWrite(wake, data, 0600, true)
}
