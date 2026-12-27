package install

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"os/user"
	"path/filepath"
	"reflect"
	"runtime"
	"strconv"
	"strings"
	"testing"

	"github.com/kentonium3/agent-bus/internal/cli"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/identity"
	"github.com/kentonium3/agent-bus/internal/platform"
)

func provisionHostedSuite(t *testing.T) string {
	t.Helper()
	parent, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal("cannot resolve suite fixture parent")
	}
	// t.TempDir is created before umask applies; hosted target checks refuse
	// group-writable ancestors, so make the fixture parent owner-only.
	if err := os.Chmod(parent, 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("XDG_CONFIG_HOME", parent)
	t.Setenv("XDG_STATE_HOME", parent)
	root := filepath.Join(parent, "suite")
	if _, err := ControllerConfigureWithHosted(identity.Families(), nil, CheckHostedTarget)(t.Context(), controllerOptions(root), nil); err != nil {
		t.Fatal("cannot provision suite fixture")
	}
	if err := os.WriteFile(filepath.Join(root, "example-program"), nil, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(root, "example-home"), 0700); err != nil {
		t.Fatal(err)
	}
	return root
}

func emptyHostedSnapshot(context.Context, string, string, string) ([]HostedSeat, error) {
	return []HostedSeat{}, nil
}

func hostedOptions(root, setting string, operands bool) map[string]string {
	opts := map[string]string{"root": root, "hosted-backend": setting}
	if operands {
		opts["hosted-program"], opts["hosted-home"] = filepath.Join(root, "example-program"), filepath.Join(root, "example-home")
	}
	return opts
}

func requireHostedSetting(t *testing.T, root, setting, source, health string) {
	t.Helper()
	gotSetting, gotSource, gotHealth := ReadHostedStatus(root, "example-hat", testOrigin)
	if gotSetting != setting || gotSource != source || gotHealth != health {
		t.Fatalf("projection = %s/%s/%s, want %s/%s/%s", gotSetting, gotSource, gotHealth, setting, source, health)
	}
}

func requireHostedResult(t *testing.T, got contract.Result, err error, code contract.Code, setting, source string) {
	t.Helper()
	want := map[string]any{"hosted_backend": map[string]string{"setting": setting, "source": source, "health": "ok"}}
	if err != nil || got.Code != code || !reflect.DeepEqual(got.Data, want) {
		t.Fatalf("wanted redacted %s projection for %s/%s, got %s", code, setting, source, got.Code)
	}
}

func TestHostedTargetAccessDefaultSelection(t *testing.T) {
	if runtime.GOOS != "linux" && runtime.GOOS != "darwin" {
		if err := (HostedTargetAccess{}).Check("", "", ""); err != nil {
			t.Fatal(err)
		}
		return
	}
	root := provisionHostedSuite(t)
	local, err := cli.DefaultLocal()
	if err != nil {
		t.Fatal(err)
	}
	account, err := user.LookupId("0")
	if os.Geteuid() == 0 {
		account, err = user.Lookup("nobody")
	}
	if err != nil {
		t.Fatal(err)
	}
	const unknown = "ab-missing-fixture-account"
	target := hostedOptions(root, "on", true)
	writeConfig := func(t *testing.T, hat, account, cert string) {
		t.Helper()
		cfg := cli.Config{SchemaVersion: 1, Hat: hat, Origin: testOrigin, Machine: "example",
			TrustRootFile: filepath.Join(root, cert), ProviderProgram: "example", ResponseTimeoutSeconds: 1, LaunchAccount: &account}
		if err := local.WriteConfig(cfg, nil); err != nil {
			t.Fatal(err)
		}
	}
	check := func(t *testing.T, root, wantUID string, launchUID func(string) string) {
		t.Helper()
		observed := false
		access := HostedTargetAccess{LaunchUID: launchUID, PathOwner: func(string, os.FileInfo) string {
			observed = true
			return wantUID
		}}
		err := access.Check(root, platform.ToContractPath(target["hosted-program"]), platform.ToContractPath(target["hosted-home"]))
		if wantUID == "" {
			requireRefusal(t, err, contract.CodeCouldNotCheck, nil)
			if observed {
				t.Fatal("unresolved launch account reached path ownership")
			}
		} else if err != nil || !observed {
			t.Fatalf("selected UID %s did not reach path ownership: %v", wantUID, err)
		}
	}
	t.Run("different tuple", func(t *testing.T) {
		uid := strconv.Itoa(os.Geteuid())
		check(t, root, uid, nil) // Missing config falls back to the caller.
		writeConfig(t, "other-hat", unknown, "trust-root.crt")
		check(t, root, uid, nil)
	})
	for _, tc := range []struct{ name, account, cert, wantUID string }{
		{"configured", account.Username, "trust-root.crt", account.Uid},
		{"lookup refused", unknown, "trust-root.crt", ""},
		{"untrusted", account.Username, "trust-root.crt.missing", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			writeConfig(t, "example-hat", tc.account, tc.cert)
			check(t, root, tc.wantUID, nil)
		})
	}
	missing := filepath.Join(root, "no-endpoint")
	check(t, missing, "", nil)
	check(t, missing, "12345", func(string) string { return "12345" })
}

func TestHostedFeatureSwitch(t *testing.T) {
	root, other := provisionHostedSuite(t), provisionHostedSuite(t)
	beforeEndpoint := snapshot(t, filepath.Join(root, "endpoint.json"))
	beforeStore := snapshot(t, filepath.Join(root, "store.db"))
	handler := ControllerConfigureWithHosted(identity.Families(), emptyHostedSnapshot, CheckHostedTarget)
	run := func(opts map[string]string, code contract.Code, setting, source string) {
		t.Helper()
		got, err := handler(t.Context(), opts, nil)
		requireHostedResult(t, got, err, code, setting, source)
	}
	run(hostedOptions(other, "on", true), contract.CodeOK, "on", "feature_record")
	otherRecord := filepath.Join(other, hostedFeatureFile)
	beforeOther := snapshot(t, otherRecord)
	on, off := hostedOptions(root, "on", true), hostedOptions(root, "off", false)
	run(off, contract.CodeUnchanged, "off", "default")
	path := filepath.Join(root, hostedFeatureFile)
	if _, err := os.Lstat(path); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("default off wrote a feature record")
	}
	_, err := handler(t.Context(), hostedOptions(root, "on", false), nil)
	requireRefusal(t, err, contract.CodeUsageInvalid, nil)
	run(on, contract.CodeOK, "on", "feature_record")
	first := snapshot(t, path)
	run(on, contract.CodeUnchanged, "on", "feature_record")
	requireUnchanged(t, path, first)
	run(off, contract.CodeOK, "off", "feature_record")
	run(off, contract.CodeUnchanged, "off", "feature_record")
	requireOwners(t, path)
	var record HostedFeature
	if json.Unmarshal(snapshot(t, path).data, &record) != nil || record.Version != 1 || record.Enabled ||
		record.Program != platform.ToContractPath(on["hosted-program"]) || record.Home != platform.ToContractPath(on["hosted-home"]) {
		t.Fatal("disable did not publish a complete record with the retained target")
	}
	run(hostedOptions(root, "on", false), contract.CodeOK, "on", "feature_record")
	requireUnchanged(t, filepath.Join(root, "endpoint.json"), beforeEndpoint)
	requireUnchanged(t, filepath.Join(root, "store.db"), beforeStore)
	requireUnchanged(t, otherRecord, beforeOther)
	bootstrap, err := handler(t.Context(), controllerOptions(root), nil)
	if err != nil || bootstrap.Code != contract.CodeUnchanged {
		t.Fatal("hosted routing changed the ordinary bootstrap path")
	}
}

func TestHostedFeatureReadDecode(t *testing.T) {
	const valid = `{"schema_version":1,"hat":"example-hat","origin":"https://bus.example","enabled":true,"program":"/example/program","home":"/example/home"}`
	invalid := []byte(strings.Replace(valid, "{", `{"extra":0,`, 1))
	before := HostedFeature{Hat: "prefilled"}
	plain, decoded := before, before
	if err := json.Unmarshal(invalid, &plain); err != nil || plain == before {
		t.Fatal("shape-invalid control must change the destination under plain unmarshal")
	}
	assertConflict := func(err error) {
		t.Helper()
		refusal, ok := errors.AsType[*contract.Refusal](err)
		if !ok || refusal.Code != contract.CodeStateConflict {
			t.Fatalf("got %v, want state_conflict", err)
		}
	}
	assertConflict(decodeMachine(invalid, hostedFeatureShape, &decoded))
	if decoded != before {
		t.Fatal("shape refusal changed the destination")
	}
	var incompatible struct{ Enabled string }
	assertConflict(decodeMachine([]byte(valid), hostedFeatureShape, &incompatible))
	if err := decodeMachine([]byte(valid), hostedFeatureShape, &decoded); err != nil || decoded != plain {
		t.Fatal("valid control did not reach typed decode")
	}
}

func TestHostedFeatureRead(t *testing.T) {
	root := provisionHostedSuite(t)
	path := filepath.Join(root, hostedFeatureFile)
	handler := ControllerConfigureWithHosted(identity.Families(), nil, CheckHostedTarget)
	opts := hostedOptions(root, "on", true)
	if _, err := handler(t.Context(), opts, nil); err != nil {
		t.Fatal("cannot enable hosted fixture")
	}
	valid := string(snapshot(t, path).data)
	type readCase struct{ name, body, setting, health string }
	cases := []readCase{
		{"absent", "", "off", "ok"},
		{"enabled", valid, "on", "ok"},
		{"disabled", strings.Replace(valid, "true", "false", 1), "off", "ok"},
		{"hat-mismatch", strings.Replace(valid, "example-hat", "another-hat", 1), "unknown", "corrupt"},
		{"origin-mismatch", strings.Replace(valid, testOrigin, testOrigin+"1", 1), "unknown", "corrupt"},
		{"truncated", valid[:len(valid)-3], "unknown", "corrupt"},
		{"oversized", valid + strings.Repeat(" ", hostedFileLimit), "unknown", "corrupt"},
		{"extra", strings.Replace(valid, "{", `{"extra":0,`, 1), "unknown", "corrupt"},
		{"missing", strings.Replace(valid, `"enabled":true,`, "", 1), "unknown", "corrupt"},
		{"duplicate", strings.Replace(valid, "{", `{"enabled":false,`, 1), "unknown", "corrupt"},
		{"wrong-type", strings.Replace(valid, "true", "null", 1), "unknown", "corrupt"},
		{"version", strings.Replace(valid, `"schema_version":1`, `"schema_version":2`, 1), "unknown", "corrupt"},
	}
	var relative HostedFeature
	if json.Unmarshal([]byte(valid), &relative) != nil {
		t.Fatal("valid control did not decode")
	}
	relative.Home = "relative"
	raw, err := json.Marshal(relative)
	if err != nil {
		t.Fatal("cannot encode relative fixture")
	}
	cases = append(cases, readCase{"relative", string(raw), "unknown", "corrupt"})
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
				t.Fatal("cannot remove feature fixture")
			}
			source := "default"
			if tc.body != "" {
				source = "feature_record"
				if err := platform.WriteAtomicStrict(path, []byte(tc.body), 0600); err != nil {
					t.Fatal("cannot write feature fixture")
				}
			}
			requireHostedSetting(t, root, tc.setting, source, tc.health)
			if tc.health == "corrupt" {
				_, err := handler(t.Context(), opts, nil)
				requireRefusal(t, err, contract.CodeRecordCorrupt, map[string]string{"bucket": "install", "family": "hosted_feature"})
			}
		})
	}

	if runtime.GOOS != "windows" {
		for _, mode := range []struct {
			bits   os.FileMode
			health string
		}{{0644, "unsafe"}, {0000, "unreadable"}} {
			if err := os.Chmod(path, mode.bits); err != nil {
				t.Fatal("cannot alter feature fixture permissions")
			}
			requireHostedSetting(t, root, "unknown", "feature_record", mode.health)
			_, err := handler(t.Context(), opts, nil)
			requireRefusal(t, err, contract.CodeUnsafeLocation, map[string]string{"role": "config"})
		}
		if err := os.Chmod(path, 0600); err != nil {
			t.Fatal("cannot restore feature fixture permissions")
		}
		t.Run("wrong-owner", func(t *testing.T) {
			if os.Geteuid() != 0 {
				t.Skip("fixture cannot change file ownership")
			}
			if err := os.Chown(path, 1, -1); err != nil {
				t.Skip("fixture cannot change file ownership")
			}
			t.Cleanup(func() {
				if err := os.Chown(path, os.Getuid(), -1); err != nil {
					t.Fatal("cannot restore feature fixture owner")
				}
			})
			requireHostedSetting(t, root, "unknown", "feature_record", "unsafe")
			_, err := handler(t.Context(), opts, nil)
			requireRefusal(t, err, contract.CodeUnsafeLocation, map[string]string{"role": "config"})
		})
	}
	if err := os.Remove(path); err != nil {
		t.Fatal("cannot replace feature fixture")
	}
	if err := os.Symlink(filepath.Join(root, "endpoint.json"), path); err != nil {
		t.Skip("fixture cannot create links")
	}
	requireHostedSetting(t, root, "unknown", "feature_record", "unsafe")
	_, err = handler(t.Context(), opts, nil)
	requireRefusal(t, err, contract.CodeUnsafeLocation, map[string]string{"role": "config"})
}

func TestHostedFeatureRejectsUnprovisionedOrLinkedSuite(t *testing.T) {
	root := provisionHostedSuite(t)
	handler := ControllerConfigureWithHosted(identity.Families(), nil, CheckHostedTarget)
	missing := filepath.Join(root, "unprovisioned")
	_, err := handler(t.Context(), hostedOptions(missing, "on", true), nil)
	requireRefusal(t, err, contract.CodeUnsafeLocation, map[string]string{"role": "root"})
	if _, err := os.Lstat(missing); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("hosted configure bootstrapped a suite")
	}
	link := filepath.Join(root, "linked")
	if err := os.Symlink(filepath.Dir(root), link); err != nil {
		t.Skip("fixture cannot create links")
	}
	_, err = handler(t.Context(), hostedOptions(filepath.Join(link, filepath.Base(root)), "on", true), nil)
	requireRefusal(t, err, contract.CodeUnsafeLocation, map[string]string{"role": "root"})
	ep := filepath.Join(root, "endpoint.json")
	saved := filepath.Join(root, "saved")
	if os.Rename(ep, saved) != nil || os.Symlink(saved, ep) != nil {
		t.Fatal("cannot substitute fixture endpoint")
	}
	_, err = handler(t.Context(), hostedOptions(root, "on", true), nil)
	requireRefusal(t, err, contract.CodeUnsafeLocation, map[string]string{"role": "root"})
}

func TestHostedFeatureDisableFence(t *testing.T) {
	root := provisionHostedSuite(t)
	on, off := hostedOptions(root, "on", true), hostedOptions(root, "off", false)
	if _, err := ControllerConfigureWithHosted(identity.Families(), nil, CheckHostedTarget)(t.Context(), on, nil); err != nil {
		t.Fatal("cannot enable hosted fixture")
	}
	checkBusy := func(err error) {
		t.Helper()
		var refusal *contract.Refusal
		if !errors.As(err, &refusal) || refusal.Code != contract.CodeBusy || refusal.RetryAfter != 1 || refusal.Data != nil {
			t.Fatal("contended fence did not return the redacted busy convention")
		}
	}
	want := []map[string]any{
		{"number": 1, "label": "Pause a-seat", "command": "agent-bus seat pause --seat a-seat", "approver": "operator"},
		{"number": 2, "label": "Inspect a-seat", "command": "agent-bus seat status --seat a-seat", "approver": "operator"},
		{"number": 3, "label": "Managed stop for a-seat is deferred", "command": nil, "approver": "operator"},
	}
	var seats []HostedSeat
	var snapshotErr error
	calls := 0
	handler := ControllerConfigureWithHosted(identity.Families(), func(_ context.Context, gotRoot, hat, origin string) ([]HostedSeat, error) {
		calls++
		if gotRoot != root || hat != "example-hat" || origin != testOrigin {
			t.Fatal("snapshot did not receive the selected suite")
		}
		_, _, _, err := AcquireHostedFeature(root, hat, origin)
		checkBusy(err)
		requireHostedSetting(t, root, "on", "feature_record", "ok")
		return seats, snapshotErr
	}, CheckHostedTarget)
	record, health, release, err := AcquireHostedFeature(root, "example-hat", testOrigin)
	if err != nil || health != "ok" || !record.Enabled || release == nil {
		t.Fatal("shared fence could not read the enabled feature")
	}
	defer release()
	_, err = handler(t.Context(), off, nil)
	checkBusy(err)
	if calls != 0 || release() != nil {
		t.Fatal("disable inspected seats under a contended fence")
	}

	path := filepath.Join(root, hostedFeatureFile)
	before := snapshot(t, path)
	for _, blocker := range []HostedSeat{
		{ID: "a-seat", Backend: "hosted", Live: true},
		// Risk: hosted is disabled under an away session, which still holds its seat (D109).
		{ID: "a-seat", Backend: "hosted", Away: true},
		{ID: "a-seat", Backend: "hosted", Outstanding: true},
		{ID: "a-seat", Backend: "hosted", Unresolved: true},
		{ID: "a-seat", Backend: "hosted", Live: true, Outstanding: true, Unresolved: true},
	} {
		seats = []HostedSeat{blocker}
		_, err := handler(t.Context(), off, nil)
		requireRefusal(t, err, contract.CodeStateConflict, map[string]any{"choices": want})
		requireUnchanged(t, path, before)
	}
	seats = []HostedSeat{{ID: "z-seat", Backend: "hosted", Outstanding: true}, {ID: "a-seat", Backend: "hosted", Live: true}}
	_, err = handler(t.Context(), off, nil)
	var refusal *contract.Refusal
	if !errors.As(err, &refusal) || refusal.Code != contract.CodeStateConflict {
		t.Fatal("disable did not reject reverse-ordered blockers")
	}
	choices := refusal.Data.(map[string]any)["choices"].([]map[string]any)
	if len(choices) != 6 || !reflect.DeepEqual(choices[:3], want) || choices[3]["label"] != "Pause z-seat" || choices[3]["number"] != 4 {
		t.Fatal("guidance was not numbered globally in seat order")
	}
	seats = nil
	_, err = handler(t.Context(), off, nil)
	requireRefusal(t, err, contract.CodeCouldNotCheck, nil)
	seats, snapshotErr = []HostedSeat{}, errors.New("private snapshot failure")
	_, err = handler(t.Context(), off, nil)
	requireRefusal(t, err, contract.CodeCouldNotCheck, nil)
	requireUnchanged(t, path, before)
	seats, snapshotErr = []HostedSeat{{ID: "terminal-seat", Backend: "terminal", Live: true}, {ID: "idle-seat", Backend: "hosted"}}, nil
	result, err := handler(t.Context(), off, nil)
	requireHostedResult(t, result, err, contract.CodeOK, "off", "feature_record")
	if calls != 9 {
		t.Fatalf("snapshot calls = %d, want one per off decision", calls)
	}
	record, health, release, err = AcquireHostedFeature(root, "example-hat", testOrigin)
	if err != nil || health != "ok" || record.Enabled || release == nil {
		t.Fatal("shared fence did not observe the committed off setting")
	}
	_ = release()
}

func TestHostedSwitchPublicationVector(t *testing.T) {
	vectorRoot := os.Getenv("AGENT_BUS_4C_SWITCH_ROOT")
	for _, phase := range []string{"before", "after"} {
		t.Run(phase, func(t *testing.T) {
			root := vectorRoot
			if root == "" {
				root = provisionHostedSuite(t)
				if _, err := ControllerConfigureWithHosted(identity.Families(), nil, CheckHostedTarget)(t.Context(), hostedOptions(root, "on", true), nil); err != nil {
					t.Fatal("cannot enable publication fixture")
				}
			}
			opts := hostedOptions(root, "off", false)
			path := filepath.Join(root, hostedFeatureFile)
			before := snapshot(t, path)
			called := false
			_, err := configureHosted(t.Context(), opts, emptyHostedSnapshot, CheckHostedTarget, func(path string, raw []byte, mode os.FileMode) error {
				called = true
				if phase == "after" {
					if err := platform.WriteAtomicStrict(path, raw, mode); err != nil {
						t.Fatal("fixture could not publish at the interruption boundary")
					}
				}
				return errors.New("interrupted publication")
			})
			requireRefusal(t, err, contract.CodeCouldNotCheck, nil)
			if !called {
				t.Fatal("switch did not reach the atomic publication boundary")
			}
			release, err := platform.LockWithin(filepath.Join(root, hostedFeatureLock), true, 0)
			if err != nil || release() != nil {
				t.Fatal("interrupted switch did not release its exclusive fence")
			}
			want := before.data
			retry := contract.CodeOK
			if phase == "after" {
				want = []byte(strings.Replace(string(want), `"enabled":true`, `"enabled":false`, 1))
				retry = contract.CodeUnchanged
			}
			if err := platform.CheckOwnerOnly(path); err != nil {
				t.Fatal("publication fixture failed the owner-only check")
			}
			var gotRecord, wantRecord HostedFeature
			if json.Unmarshal(snapshot(t, path).data, &gotRecord) != nil || json.Unmarshal(want, &wantRecord) != nil ||
				gotRecord != wantRecord || gotRecord.Version != 1 || gotRecord.Enabled != (phase == "before") {
				t.Fatal("interruption did not leave the expected complete record")
			}
			if vectorRoot == "" {
				handler := ControllerConfigureWithHosted(identity.Families(), emptyHostedSnapshot, CheckHostedTarget)
				got, err := handler(t.Context(), opts, nil)
				requireHostedResult(t, got, err, retry, "off", "feature_record")
			}
		})
	}
}

func TestHostedFeatureReadFailsClosedOnProtectedOpen(t *testing.T) {
	root := provisionHostedSuite(t)
	path := filepath.Join(root, hostedFeatureFile)
	for _, tc := range []struct {
		name, health string
		openErr      error
		replace      bool
	}{
		{"verified-owner-rejected", "unsafe", os.ErrPermission, false},
		{"protected-open-denied", "unsafe", &os.PathError{Op: "open", Err: os.ErrPermission}, false},
		{"read-inaccessible", "unreadable", os.ErrDeadlineExceeded, false},
		{"changed-path-identity", "unsafe", nil, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := platform.WriteAtomicStrict(path, []byte("{}"), 0600); err != nil {
				t.Fatal("cannot publish fixture")
			}
			raw, info, health := readHostedFile(path, func(path string, before os.FileInfo) (*os.File, os.FileInfo, error) {
				if !tc.replace {
					return nil, nil, tc.openErr
				}
				if err := platform.WriteAtomicStrict(path, []byte("{}"), 0600); err != nil {
					t.Fatal("cannot substitute file before reopening")
				}
				return platform.OpenVerifiedOwner(path, before)
			})
			if raw != nil || info != nil || health != tc.health {
				t.Fatalf("protected open classified as %s, want %s", health, tc.health)
			}
		})
	}
}

func TestHostedSwitchRejectsReplacementDuringSnapshot(t *testing.T) {
	for _, name := range []string{hostedFeatureLock, hostedFeatureFile, "endpoint.json"} {
		t.Run(name, func(t *testing.T) {
			if name == hostedFeatureLock && runtime.GOOS == "windows" {
				t.Skip("Windows holds the file without delete sharing")
			}
			root := provisionHostedSuite(t)
			on := hostedOptions(root, "on", true)
			if _, err := ControllerConfigureWithHosted(identity.Families(), nil, CheckHostedTarget)(t.Context(), on, nil); err != nil {
				t.Fatal("cannot enable hosted fixture")
			}
			handler := ControllerConfigureWithHosted(identity.Families(), func(context.Context, string, string, string) ([]HostedSeat, error) {
				path := filepath.Join(root, name)
				if err := platform.WriteAtomicStrict(path, snapshot(t, path).data, 0600); err != nil {
					t.Fatal("cannot replace protected fixture")
				}
				return []HostedSeat{}, nil
			}, CheckHostedTarget)
			before := snapshot(t, filepath.Join(root, hostedFeatureFile))
			_, err := handler(t.Context(), hostedOptions(root, "off", false), nil)
			requireRefusal(t, err, contract.CodeUnsafeLocation, map[string]string{"role": "config"})
			if !reflect.DeepEqual(snapshot(t, filepath.Join(root, hostedFeatureFile)).data, before.data) {
				t.Fatal("switch committed after a protected path was replaced")
			}
			requireHostedSetting(t, root, "on", "feature_record", "ok")
		})
	}
}

// Risk (post-plan r2 finding 7): every join leaves an attended seat, so a
// check that knows only terminal and hosted could never disable the hosted
// backend on a bus with joins; or the fix stops a live hosted seat or an
// unknown backend from holding the disable.
func TestCheckDisableAcceptsAttended(t *testing.T) {
	suite := hostedSuite{root: "example-root", hat: "example-hat", origin: testOrigin}
	check := func(seats ...HostedSeat) error {
		return suite.checkDisable(t.Context(), func(context.Context, string, string, string) ([]HostedSeat, error) { return seats, nil })
	}
	attended := HostedSeat{ID: "example-m-example-proj-worker-1", Backend: "attended", Live: true}
	if err := check(attended, HostedSeat{ID: "example-quiet", Backend: "hosted"}); err != nil {
		t.Errorf("an attended seat beside a quiet hosted seat blocks the disable: %v", err)
	}
	var refusal *contract.Refusal
	if err := check(attended, HostedSeat{ID: "example-live", Backend: "hosted", Live: true}); !errors.As(err, &refusal) || refusal.Code != contract.CodeStateConflict {
		t.Errorf("a live hosted seat beside an attended seat: %v, want state_conflict", err)
	}
	if err := check(attended, HostedSeat{ID: "example-other", Backend: "example-backend"}); !errors.As(err, &refusal) || refusal.Code != contract.CodeCouldNotCheck {
		t.Errorf("an unknown backend: %v, want could_not_check", err)
	}
}
