package run

import (
	"bufio"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/contracttest/match"
)

type attachProcess struct {
	PID  int
	PPID int
}

func observedAttachProcesses(t *testing.T, path string) []attachProcess {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatal("attach did not record its startup")
	}
	defer f.Close()
	var records []attachProcess
	lines := bufio.NewScanner(f)
	for lines.Scan() {
		var record attachProcess
		if json.Unmarshal(lines.Bytes(), &record) != nil || record.PID <= 1 || record.PPID <= 1 || record.PID == record.PPID {
			t.Fatal("invalid attach/provider startup record")
		}
		records = append(records, record)
	}
	if lines.Err() != nil || len(records) == 0 {
		t.Fatal("cannot confirm attach and provider started")
	}
	return records
}

func processAlive(pid int) bool {
	process, err := os.FindProcess(pid)
	if err != nil {
		return !errors.Is(err, os.ErrProcessDone)
	}
	defer process.Release()
	err = process.Signal(syscall.Signal(0))
	return !errors.Is(err, syscall.ESRCH) && !errors.Is(err, os.ErrProcessDone)
}

func TestLeakAcrossParts(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("process liveness check is Linux-only in slice 1")
	}
	requireLoopback(t)
	integrationTemp(t)
	stub := buildStubTarget(t, "")
	previous := providerLauncher
	runner := buildIntegrationRunner(t)
	providerLauncher = func() (string, error) { return runner, nil }
	t.Cleanup(func() { providerLauncher = previous })
	pkg := loadIntegrationPackage(t, twoPartPackage())
	for _, tc := range []struct{ id, outcome string }{{"tp-leak-pass", "passed"}, {"tp-leak-fail", "failed"}} {
		t.Run(tc.id, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "attach-processes.jsonl")
			// This preflight-known path is unused by the root fixture.
			report := Run(t.Context(), pkg, Options{CLI: stub, Only: []string{tc.id}, ListenHost: "127.0.0.1",
				Preset: map[string]match.Value{"loose.root": {V: path}}})
			start := time.Now()
			rows := gradeJSONReport(t, report, map[string]string{tc.id: tc.outcome})
			if tc.outcome == "failed" {
				pointer := controlPointer(t, integrationVector(t, pkg, tc.id), isStore)
				if !strings.HasPrefix(rows[tc.id].Reason, pointer+": expected 1 records, found 0") {
					t.Error("failure did not reach the store assertion")
				}
			}
			records := observedAttachProcesses(t, path)
			for _, record := range records {
				if processAlive(record.PPID) {
					t.Error("provider still running when Run returned")
				}
				if processAlive(record.PID) {
					t.Error("attach still running when Run returned")
				}
			}
			for {
				providerAlive, attachAlive := false, false
				for _, record := range records {
					providerAlive = processAlive(record.PPID) || providerAlive
					attachAlive = processAlive(record.PID) || attachAlive
				}
				if !providerAlive && !attachAlive {
					t.Logf("provider and attach exited after %s", time.Since(start))
					return
				}
				if time.Since(start) >= 5*time.Second {
					if providerAlive {
						t.Errorf("provider still running after %s", time.Since(start).Round(time.Millisecond))
					}
					if attachAlive {
						t.Errorf("attach still running after %s", time.Since(start).Round(time.Millisecond))
					}
					return
				}
				time.Sleep(100 * time.Millisecond)
			}
		})
	}
}
