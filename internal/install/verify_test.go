package install

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/cli"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
)

func TestVerifyScopedLiveStatus(t *testing.T) {
	f := &controllerFixture{root: tempInstallRoot(t), bus: applyStore(t, 3)}
	f.endpoint(t)
	useApplyChild(t, applyFixtureChild)
	options, _ := rollbackApplyOptions(t, f.root, f.bus, "1.0.0", 3)
	applyFixture(t, options, contract.CodeRestartRequired)
	for _, tc := range []struct {
		name, version  string
		held, raced    bool
		format, binary int
		readErr        error
		code           contract.Code
		currentJSON    string
	}{
		{name: "free", code: contract.CodeOK},
		{name: "held matching version", held: true, format: 3, binary: 3, version: "1.0.0", code: contract.CodeOK, currentJSON: "true"},
		{name: "child busy older version", raced: true, format: 3, binary: 3, version: "0.9.0", code: contract.CodeOK, currentJSON: "false"},
		{name: "development placeholder", held: true, format: 3, binary: 3, version: "0.0.0-dev", code: contract.CodeOK, currentJSON: "null"},
		{name: "incomparable version", held: true, format: 3, binary: 3, version: "1.0.0+build", code: contract.CodeOK, currentJSON: "null"},
		{name: "store format mismatch", held: true, format: 2, binary: 2, version: "1.0.0", code: contract.CodeReleaseInvalid},
		{name: "binary format mismatch", held: true, format: 3, binary: 2, version: "1.0.0", code: contract.CodeReleaseInvalid},
		{name: "unreadable", held: true, readErr: os.ErrDeadlineExceeded, code: contract.CodeBusy},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if tc.held {
				f.holdStore(t)
			}
			var children, calls int
			useApplyChild(t, func(ctx context.Context, executable string, args ...string) ([]byte, error) {
				children++
				if tc.raced && args[2] == "--plan" {
					return []byte(`{"code":"busy"}`), nil
				}
				return applyFixtureChild(ctx, executable, args...)
			})
			var ep endpoint
			raw, err := platform.ReadOwnerFile(filepath.Join(f.bus, "endpoint.json"))
			maintenanceOK(t, err)
			maintenanceOK(t, decodeMachine(raw, endpointShape, &ep))
			statusData, err := json.Marshal(map[string]any{
				"server": map[string]string{"version": tc.version},
				"store":  map[string]int{"format": tc.format, "binary_format": tc.binary, "generation": 7},
			})
			maintenanceOK(t, err)
			setLiveReply(t, f.bus, cli.Reply{Code: contract.CodeOK, Scope: &contract.Scope{Origin: ep.Origin}, Data: statusData}, tc.readErr)
			reply := callLiveStatus
			callLiveStatus = func(ctx context.Context, request cli.Request) (cli.Reply, error) {
				calls++
				return reply(ctx, request)
			}

			result, err := verifyInstall(t.Context(), options, nil)
			if tc.held && children != 0 || !tc.held && children != 2 ||
				(tc.held || tc.raced) && calls != 1 || !tc.held && !tc.raced && calls != 0 {
				t.Fatalf("unexpected probe counts: child=%d, live=%d", children, calls)
			}
			if tc.code != contract.CodeOK {
				refusal := assertReleaseRefusal(t, err, tc.code)
				if tc.code == contract.CodeBusy && refusal.RetryAfter != 1 {
					t.Fatal("missing busy retry interval")
				}
				return
			}
			maintenanceOK(t, err)
			if result.Code != contract.CodeOK {
				t.Fatalf("verify result = %s", result.Code)
			}
			body, err := json.Marshal(result.Data)
			maintenanceOK(t, err)
			var data struct {
				Live *struct {
					Format       int
					BinaryFormat int `json:"binary_format"`
					Generation   uint64
					Version      string
					Current      json.RawMessage
				}
			}
			maintenanceOK(t, json.Unmarshal(body, &data))
			if tc.held || tc.raced {
				if data.Live == nil || data.Live.Format != 3 || data.Live.BinaryFormat != 3 ||
					data.Live.Generation != 7 || data.Live.Version != tc.version || string(data.Live.Current) != tc.currentJSON {
					t.Fatalf("unexpected live verification: %s", body)
				}
			} else if data.Live != nil {
				t.Fatal("strict verify returned live data")
			}
		})
	}
}

func TestVerifyInstallRejectsAlteredExecutable(t *testing.T) {
	options, plan := approvedApply(t, "")
	useApplyChild(t, applyFixtureChild)
	applyFixture(t, options, contract.CodeOK)
	verify := map[string]string{"install-root": options["install-root"]}
	handler := Handlers()["install.verify"]
	result, err := handler(t.Context(), verify, nil)
	maintenanceOK(t, err)
	if result.Code != contract.CodeOK {
		t.Fatalf("verify result = %s", result.Code)
	}
	path := filepath.Join(options["install-root"], "releases", plan.Release.ID, installedBinaryName())
	maintenanceOK(t, os.WriteFile(path, []byte("altered release"), 0700))
	_, err = handler(t.Context(), verify, nil)
	assertReleaseRefusal(t, err, contract.CodeReleaseInvalid)
	assertApplyPointer(t, options["install-root"], plan.Release.ID)
}

func TestVerifyBinaryOnlyRejectsFailedHelpProbe(t *testing.T) {
	options, _ := approvedApply(t, "")
	useApplyChild(t, applyFixtureChild)
	applyFixture(t, options, contract.CodeOK)
	var probed bool
	useApplyChild(t, func(_ context.Context, _ string, args ...string) ([]byte, error) {
		probed = slices.Equal(args, []string{"--help"})
		return nil, errors.New("child exited with status 1")
	})
	_, err := verifyInstall(t.Context(), options, nil)
	assertReleaseRefusal(t, err, contract.CodeReleaseInvalid)
	if !probed {
		t.Fatal("verify did not probe --help")
	}
}

func TestVerifyPostProbeRefusalsWinOverBusy(t *testing.T) {
	for _, tc := range []struct {
		name string
		code contract.Code
	}{
		{"journal", contract.CodeUpdateIncomplete},
		{"pointer record", contract.CodeReleaseInvalid},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := &controllerFixture{root: tempInstallRoot(t), bus: applyStore(t, 3)}
			useApplyChild(t, applyFixtureChild)
			opts, _ := rollbackApplyOptions(t, f.root, f.bus, "1.0.0", 3)
			applyFixture(t, opts, contract.CodeRestartRequired)
			f.holdStore(t)
			current, record, err := readInstallPointer(f.root)
			maintenanceOK(t, err)

			setLiveReply(t, f.bus, cli.Reply{}, os.ErrDeadlineExceeded)
			reply := callLiveStatus
			calls := 0
			callLiveStatus = func(ctx context.Context, request cli.Request) (cli.Reply, error) {
				calls++
				if tc.name == "journal" {
					maintenanceOK(t, writeJournal(f.root, journalFixture(t, f.root)))
				} else {
					record.UpdatedAt = record.UpdatedAt.Add(time.Second)
					maintenanceOK(t, writePointerRecord(f.root, *record))
				}
				return reply(ctx, request)
			}
			_, err = Handlers()["install.verify"](t.Context(), opts, nil)
			assertReleaseRefusal(t, err, tc.code)
			if calls != 1 {
				t.Fatalf("live probe calls = %d", calls)
			}
			assertApplyPointer(t, f.root, current)
		})
	}
}
