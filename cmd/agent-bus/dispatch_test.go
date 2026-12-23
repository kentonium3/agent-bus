package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"testing"

	"github.com/kentonium3/agent-bus/internal/api"
	"github.com/kentonium3/agent-bus/internal/cli"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/install"
)

var _ = install.ControllerRestore(api.Families(), api.Reset)

func TestRestoreResetInput(t *testing.T) {
	if reflect.TypeOf(api.ResetInput{}) != reflect.TypeOf(install.ResetInput{}) {
		t.Fatal("restore and API reset input types differ")
	}
}

func TestLocalDispatchUsesGrammar(t *testing.T) {
	calls, compactCalls := 0, 0
	entry := dispatch(cli.LocalHandlers(nil, func(_ context.Context, root string) error {
		calls++
		if root != "example" {
			t.Errorf("runner got unexpected root %q", root)
		}
		return nil
	}, nil, nil, func(context.Context, map[string]string, io.Reader) (contract.Result, error) {
		t.Fatal("restore handler reached without required flags")
		return contract.Result{}, nil
	}, func(_ context.Context, opts map[string]string, _ io.Reader) (contract.Result, error) {
		compactCalls++
		if opts["root"] != "example" {
			t.Errorf("compact got unexpected root %q", opts["root"])
		}
		return contract.Result{Code: contract.CodeOK}, nil
	}))
	wake := func(args []string, _ io.Reader, _, _ io.Writer) int {
		if !slices.Equal(args, []string{"attach", "--conversation", "example"}) {
			t.Error(args)
		}
		return 7
	}
	for _, tc := range []struct {
		args                      []string
		exit, calls, compactCalls int
	}{
		{[]string{"controller", "run", "--json"}, 2, 0, 0},
		{[]string{"controller", "run", "--help"}, 0, 0, 0},
		{[]string{"attach", "--conversation", "example"}, 7, 0, 0},
		{[]string{"controller", "restore", "--json"}, 2, 0, 0},
		{[]string{"controller", "run", "--root", "example"}, 0, 1, 0},
		{[]string{"controller", "compact", "--root", "example"}, 0, 1, 1},
	} {
		if exit := run(tc.args, nil, io.Discard, io.Discard, entry, wake); exit != tc.exit ||
			calls != tc.calls || compactCalls != tc.compactCalls {
			t.Fatalf("dispatch %v: exit %d, run calls %d, compact calls %d", tc.args, exit, calls, compactCalls)
		}
	}
}

func TestHostedConfigureDispatch(t *testing.T) {
	if runtime.GOOS != "linux" && runtime.GOOS != "darwin" {
		t.Skip("hosted configure vectors require POSIX")
	}
	physical, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(physical, 0o700); err != nil {
		t.Fatal(err)
	}
	root := filepath.Join(physical, "suite")
	t.Setenv("XDG_CONFIG_HOME", physical)
	t.Setenv("XDG_STATE_HOME", physical)
	run := func(want contract.Code, args ...string) json.RawMessage {
		t.Helper()
		var out bytes.Buffer
		argv := append([]string{"controller", "configure", "--root", root, "--json"}, args...)
		exit := commandMain(argv, nil, &out, io.Discard)
		var decoded struct {
			Code contract.Code
			Data json.RawMessage
		}
		if json.Unmarshal(out.Bytes(), &decoded) != nil || decoded.Code != want || exit != contract.ExitCode(want) {
			t.Fatalf("controller configure returned exit %d and code %s, want %s", exit, decoded.Code, want)
		}
		return decoded.Data
	}
	run(contract.CodeOK, "--hat", "example", "--origin", "https://bus.example", "--listen", "localhost:8443")
	status := hostedControllerConfig(root, install.CheckHostedTarget).HostedStatus
	checkStatus := func(wantSetting, wantSource, wantHealth string) {
		t.Helper()
		if status == nil {
			t.Fatal("controller has no hosted status reader")
		}
		setting, source, health := status(root, "example", "https://bus.example")
		if setting != wantSetting || source != wantSource || health != wantHealth {
			t.Fatalf("status projection = %s/%s/%s, want %s/%s/%s", setting, source, health, wantSetting, wantSource, wantHealth)
		}
	}
	checkStatus("off", "default", "ok")
	run(contract.CodeUsageInvalid, "--hosted-backend", "on")
	run(contract.CodeUsageInvalid, "--hosted-backend", "on", "--hat", "example")
	check := func(setting string, data json.RawMessage) {
		var fields map[string]map[string]string
		want := map[string]string{"setting": setting, "source": "feature_record", "health": "ok"}
		if json.Unmarshal(data, &fields) != nil || len(fields) != 1 || !reflect.DeepEqual(fields["hosted_backend"], want) {
			t.Fatal("configure returned a non-D70 projection")
		}
	}
	program, home := filepath.Join(physical, "t3"), filepath.Join(physical, "home")
	if err := os.WriteFile(program, nil, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(home, 0700); err != nil {
		t.Fatal(err)
	}
	check("on", run(contract.CodeOK, "--hosted-backend", "on", "--hosted-program", program, "--hosted-home", home))
	checkStatus("on", "feature_record", "ok")
	check("off", run(contract.CodeOK, "--hosted-backend", "off"))
	checkStatus("off", "feature_record", "ok")
	check("on", run(contract.CodeOK, "--hosted-backend", "on"))
	check("on", run(contract.CodeUnchanged, "--hosted-backend", "on"))
	check("off", run(contract.CodeOK, "--hosted-backend", "off"))
	local, err := cli.DefaultLocal()
	if err != nil {
		t.Fatal(err)
	}
	account := "example-account"
	cfg := cli.Config{SchemaVersion: 1, Hat: "example", Origin: "https://bus.example", Machine: "example-machine",
		TrustRootFile: filepath.Join(physical, "missing-trust-root.crt"), ProviderProgram: "claude", LaunchAccount: &account}
	if err := local.WriteConfig(cfg, nil); err != nil {
		t.Fatal(err)
	}
	run(contract.CodeCouldNotCheck, "--hosted-backend", "on")
	checkStatus("off", "feature_record", "ok")
	record := filepath.Join(root, "hosted-feature.json")
	if err := os.Chmod(record, 0666); err != nil {
		t.Fatal(err)
	}
	checkStatus("unknown", "feature_record", "unsafe")
	var data map[string]string
	if json.Unmarshal(run(contract.CodeUnsafeLocation, "--hosted-backend", "off"), &data) != nil ||
		!reflect.DeepEqual(data, map[string]string{"role": "config"}) {
		t.Fatal("unsafe configure did not preserve the redacted symbolic role")
	}
}

func TestHostedSeatSnapshotAdapter(t *testing.T) {
	previous := readHostedSeats
	t.Cleanup(func() { readHostedSeats = previous })
	populated := []contract.HostedSeat{{ID: "example-seat", Backend: "hosted", Live: true, Outstanding: true, Unresolved: true}}
	closeErr := errors.New("stopped store close")
	for _, tc := range []struct {
		name string
		rows []contract.HostedSeat
		err  error
	}{
		{"populated", populated, nil},
		{"empty", []contract.HostedSeat{}, nil},
		{"nil success", nil, nil},
		{"read error", nil, os.ErrNotExist},
		{"close error", populated, closeErr},
	} {
		t.Run(tc.name, func(t *testing.T) {
			calls := 0
			readHostedSeats = func(root string) ([]contract.HostedSeat, error) {
				calls++
				if root != "example-root" {
					t.Errorf("snapshot asked for %q", root)
				}
				return tc.rows, tc.err
			}
			ctx, cancel := context.WithCancel(t.Context())
			cancel()
			if rows, err := hostedSeatSnapshot(ctx, "example-root", "", ""); rows != nil || err != context.Canceled || calls != 0 {
				t.Fatal("canceled snapshot read the store or changed the error")
			}
			rows, err := hostedSeatSnapshot(t.Context(), "example-root", "", "")
			if calls != 1 || err != tc.err || (rows == nil) != (tc.err != nil) || tc.err == nil && !slices.Equal(rows, tc.rows) {
				t.Fatalf("snapshot = %v, %v after %d reads", rows, err, calls)
			}
		})
	}
}

// Risk: the shipped command is not wired to the real conversion, compares
// with the wrong root's file, or claims a comparison when the file cannot be
// read. This runs the command as dispatched, on a scratch root.
func TestGovernanceConvertDispatch(t *testing.T) {
	if runtime.GOOS != "linux" && runtime.GOOS != "darwin" {
		t.Skip("the scratch root needs POSIX owner-only modes")
	}
	physical, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(physical, 0o700); err != nil {
		t.Fatal(err)
	}
	root := filepath.Join(physical, "suite")
	t.Setenv("XDG_CONFIG_HOME", physical)
	t.Setenv("XDG_STATE_HOME", physical)
	run := func(want contract.Code, args ...string) map[string]any {
		t.Helper()
		var out bytes.Buffer
		exit := commandMain(append(args, "--json"), nil, &out, io.Discard)
		var decoded struct {
			Code contract.Code
			Data map[string]any
		}
		if json.Unmarshal(out.Bytes(), &decoded) != nil || decoded.Code != want || exit != contract.ExitCode(want) {
			t.Fatalf("%v returned exit %d: %s, want %s", args, exit, out.Bytes(), want)
		}
		return decoded.Data
	}
	run(contract.CodeOK, "controller", "configure", "--root", root, "--hat", "example", "--origin", "https://bus.example", "--listen", "localhost:8443")
	export := filepath.Join(physical, "export.json")
	old := `{"schema_version": 2, "source": {"name": "example-charter-export", "revision": "example-rev-1"}, "project": "example-project",
  "roles": [{"role": "worker", "limit": 3, "capacity": 2, "needs_approval": false, "instructions": "Example instructions.", "grants": ["send"]}],
  "expiry": {"session_lease_seconds": 6, "heartbeat_seconds": 2, "retirement_seconds": 12, "observation_interval_seconds": 2,
    "handover_lease_seconds": 4, "join_intent_seconds": 120, "launch_join_seconds": 4, "stall_not_begun_seconds": 8}}`
	if err := os.WriteFile(export, []byte(old), 0o600); err != nil {
		t.Fatal(err)
	}
	dropped := []any{"/export/expiry", "/export/roles/0/limit", "/export/roles/0/capacity"}
	convert := func(name string, extra ...string) (map[string]any, string) {
		t.Helper()
		out := filepath.Join(physical, name)
		data := run(contract.CodeOK, append([]string{"governance", "convert", "--export-file", export, "--out", out}, extra...)...)
		if !reflect.DeepEqual(data["dropped"], dropped) || data["out"] != out {
			t.Fatalf("%s: data %v", name, data)
		}
		return data, out
	}
	data, out := convert("plain.json")
	if data["comparison"] != "unchecked" || !reflect.DeepEqual(data["differs"], []any{}) {
		t.Fatalf("without a root: %v", data)
	}
	var converted map[string]any
	written, err := os.ReadFile(out)
	if err != nil || json.Unmarshal(written, &converted) != nil {
		t.Fatalf("output %s: %v", written, err)
	}
	role := converted["roles"].([]any)[0].(map[string]any)
	if converted["schema_version"] != 3.0 || converted["expiry"] != nil || role["limit"] != nil || role["capacity"] != nil ||
		role["instructions"] != "Example instructions." || converted["project"] != "example-project" {
		t.Fatalf("converted export: %s", written)
	}
	// Without a settings file nothing can be compared. Configure wrote one.
	path := filepath.Join(root, "admin-settings.json")
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if data, _ = convert("no-file.json", "--root", root); data["comparison"] != "unchecked" {
		t.Fatalf("root without a settings file: %v", data)
	}
	settings := `{"schema_version":1,"hat":"example","defaults":{"session_lease_seconds":6,"heartbeat_seconds":2,"retirement_seconds":12,
"observation_interval_seconds":2,"handover_lease_seconds":4,"join_intent_seconds":120,"launch_join_seconds":4,"stall_not_begun_seconds":9},
"projects":{"example-project":{"role_limits":{"worker":3},"role_capacity":{"worker":1}}},"program_floors":{}}`
	if err := os.WriteFile(path, []byte(settings), 0o600); err != nil {
		t.Fatal(err)
	}
	data, _ = convert("checked.json", "--root", root)
	if want := []any{"/export/expiry/stall_not_begun_seconds", "/export/roles/0/capacity"}; data["comparison"] != "checked" || !reflect.DeepEqual(data["differs"], want) {
		t.Fatalf("with the settings file: %v, want differs %v", data, want)
	}
	if after, err := os.ReadFile(path); err != nil || string(after) != settings {
		t.Fatalf("the settings file changed: %v", err)
	}
	// An invalid file is not compared with.
	if err := os.WriteFile(path, []byte(`{"schema_version":1}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if data, _ = convert("invalid-file.json", "--root", root); data["comparison"] != "unchecked" || !reflect.DeepEqual(data["differs"], []any{}) {
		t.Fatalf("invalid settings file: %v", data)
	}
	run(contract.CodeStateConflict, "governance", "convert", "--export-file", export, "--out", out)
}
