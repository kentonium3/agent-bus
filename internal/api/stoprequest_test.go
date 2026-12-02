package api

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/cli"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
)

type runRecord struct {
	Version   int    `json:"schema_version"`
	ID        string `json:"run_id"`
	PID       int    `json:"pid"`
	StartedAt string `json:"started_at"`
}

func startRunRecord(t *testing.T, root, priorID string) (runRecord, string, context.CancelFunc, <-chan error) {
	t.Helper()
	listener, err := net.Listen("tcp", "localhost:0")
	requireStageB(t, err)
	address := listener.Addr().String()
	requireStageB(t, listener.Close())
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan error, 1)
	exited := make(chan struct{})
	go func() {
		defer close(exited)
		done <- Run(ctx, Config{Root: root, Listen: address})
	}()
	t.Cleanup(func() {
		cancel()
		receive(t, exited)
	})
	var record runRecord
	waitRunFile(t, func() bool {
		raw, err := platform.ReadFile(filepath.Join(root, runRecordName))
		if errors.Is(err, os.ErrNotExist) {
			select {
			case err := <-done:
				t.Fatalf("Run exited before publishing its record: %v", err)
			default:
			}
			return false
		}
		requireStageB(t, err)
		requireStageB(t, json.Unmarshal(raw, &record))
		return record.ID != priorID
	})
	if record.Version != 1 || record.PID != os.Getpid() {
		t.Fatal("wrong run record version or process")
	}
	if _, err := contract.ParseTime(record.StartedAt); err != nil {
		t.Fatal("wrong run record timestamp")
	}
	if id, err := hex.DecodeString(record.ID); err != nil || len(id) != 16 || hex.EncodeToString(id) != record.ID {
		t.Fatal("wrong run ID format")
	}
	assertRunReady(t, address)
	return record, address, cancel, done
}

func waitRunFile(t *testing.T, ready func() bool) {
	t.Helper()
	deadline := time.Now().Add(4 * time.Second)
	for !ready() {
		if time.Now().After(deadline) {
			t.Fatal("timed out waiting for run file change")
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func assertRunReady(t *testing.T, address string) {
	t.Helper()
	transport := &http.Transport{TLSClientConfig: &tls.Config{InsecureSkipVerify: true}}
	defer transport.CloseIdleConnections()
	client := &http.Client{Transport: transport, Timeout: 3 * time.Second}
	response, err := client.Get("https://" + address + "/v1/health/ready")
	requireStageB(t, err)
	response.Body.Close()
	if response.StatusCode != http.StatusOK {
		t.Fatalf("controller readiness returned %d", response.StatusCode)
	}
}

func writeStopRequest(t *testing.T, root, body string) {
	t.Helper()
	requireStageB(t, platform.WriteAtomicStrict(filepath.Join(root, "controller.stop"), []byte(body), 0600))
}

func assertRunFileGone(t *testing.T, root, name string) {
	t.Helper()
	_, err := os.Lstat(filepath.Join(root, name))
	if !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("%s remains after shutdown: %v", name, err)
	}
}

func waitRunFileGone(t *testing.T, path string) {
	t.Helper()
	waitRunFile(t, func() bool {
		_, err := os.Lstat(path)
		return errors.Is(err, os.ErrNotExist)
	})
}

func TestStopRequestBoundToCurrentRun(t *testing.T) {
	root, _ := controllerFixture(t, nil)
	a, _, cancel, done := startRunRecord(t, root, "")
	cancel()
	requireStageB(t, receive(t, done))
	assertRunFileGone(t, root, "controller.run")
	assertRunFileGone(t, root, "controller.stop")

	// Recreate a prior run's artifacts as they would appear after an unclean exit.
	stale, err := json.Marshal(a)
	requireStageB(t, err)
	requireStageB(t, platform.WriteAtomicStrict(filepath.Join(root, "controller.run"), stale, 0600))
	writeStopRequest(t, root, `{"run_id":"`+a.ID+`"}`)
	b, address, _, done := startRunRecord(t, root, a.ID)
	assertRunFileGone(t, root, "controller.stop")

	for _, body := range []string{
		`{"run_id":"` + a.ID + `"}`,
		`{"run_id":"` + b.ID + `","run_id":"` + b.ID + `"}`,
		`{"run_id":"` + b.ID + `","extra":true}`,
	} {
		writeStopRequest(t, root, body)
		waitRunFileGone(t, filepath.Join(root, stopRequestName))
		assertRunReady(t, address)
	}
	writeStopRequest(t, root, `{"run_id":"`+b.ID+`"}`)
	requireStageB(t, receive(t, done))
	assertRunFileGone(t, root, "controller.stop")
	assertRunFileGone(t, root, "controller.run")

	raw, err := os.ReadFile(filepath.Join(root, "counters.carry.json"))
	requireStageB(t, err)
	var carry struct{ Counts map[string]uint64 }
	requireStageB(t, json.Unmarshal(raw, &carry))
	if carry.Counts["server.starts"] != 2 {
		t.Fatal("matching request did not write the latest startup count")
	}
}

func TestStopRequestPublishedDuringStaleClaimSurvives(t *testing.T) {
	path := filepath.Join(physicalTempDir(t), "controller")
	requireStageB(t, platform.CreateOwnerOnlyDir(path))
	root, err := platform.OpenOwnerRoot(path)
	requireStageB(t, err)
	defer root.Close()
	const id = "current"
	writeStopRequest(t, path, `{"run_id":"stale"}`)

	// Publish the next request after the stale one is claimed, before decoding it.
	processed := false
	requireStageB(t, accessStopRequest(root, func(f io.Reader) {
		assertRunFileGone(t, path, stopRequestName)
		writeStopRequest(t, path, `{"run_id":"current"}`)
		processed = true
		if matchesStopRequest(f, id) {
			t.Fatal("stale request matched the current run")
		}
	}))
	if !processed {
		t.Fatal("stale request was never processed")
	}

	var match bool
	requireStageB(t, accessStopRequest(root, func(f io.Reader) { match = matchesStopRequest(f, id) }))
	if !match {
		t.Fatal("the next poll did not find the matching request")
	}
	entries, err := os.ReadDir(path)
	requireStageB(t, err)
	if len(entries) != 0 {
		t.Fatal("processed stop requests were left in the controller root")
	}
}

func TestStopRequestUnclean(t *testing.T) {
	// svc-stop-unclean: a directory at the carry destination blocks its replace.
	root, _ := controllerFixture(t, nil)
	record, _, _, done := startRunRecord(t, root, "")
	requireStageB(t, os.Mkdir(filepath.Join(root, "counters.carry.json"), 0700))
	writeStopRequest(t, root, `{"run_id":"`+record.ID+`"}`)
	if err := receive(t, done); err == nil || err.Error() != "cannot write counter carry file" {
		t.Fatalf("expected a carry write failure, got %v", err)
	}
	assertRunFileGone(t, root, "controller.stop")
	raw, err := os.ReadFile(filepath.Join(root, "controller.run"))
	requireStageB(t, err)
	var retained runRecord
	requireStageB(t, json.Unmarshal(raw, &retained))
	if retained != record {
		t.Fatal("unclean exit changed the run record")
	}
}

func TestRunRecordRequiresBind(t *testing.T) {
	root, _ := controllerFixture(t, nil)
	listener, err := net.Listen("tcp", "localhost:0")
	requireStageB(t, err)
	defer listener.Close()
	if err := Run(t.Context(), Config{Root: root, Listen: listener.Addr().String()}); err == nil {
		t.Fatal("Run accepted an occupied listener")
	}
	assertRunFileGone(t, root, "controller.run")
}

func TestStopRequestIgnoresUnsafeEntriesWhileServing(t *testing.T) {
	root, _ := controllerFixture(t, nil)
	record, address, _, done := startRunRecord(t, root, "")
	path := filepath.Join(root, stopRequestName)
	requireStageB(t, os.Mkdir(path, 0700))
	waitRunFileGone(t, path)
	assertRunReady(t, address)

	t.Run("link", func(t *testing.T) {
		target := filepath.Join(root, "target")
		body := `{"run_id":"` + record.ID + `"}`
		requireStageB(t, platform.WriteAtomicStrict(target, []byte(body), 0600))
		makeRunFileLink(t, target, path)
		waitRunFileGone(t, path)
		assertRunReady(t, address)
		raw, err := os.ReadFile(target)
		requireStageB(t, err)
		if string(raw) != body {
			t.Fatal("polling modified the link target")
		}
	})
	writeStopRequest(t, root, `{"run_id":"`+record.ID+`"}`)
	requireStageB(t, receive(t, done))
}

func makeRunFileLink(t *testing.T, target, path string) {
	t.Helper()
	if err := os.Symlink(target, path); err != nil {
		if runtime.GOOS == "windows" {
			t.Skip("creating symlinks requires Windows developer mode or symlink privilege")
		}
		t.Fatal(err)
	}
}

func TestRunRecordUnsafeEntriesExitRefused(t *testing.T) {
	for _, tc := range []struct{ name, file, kind string }{
		{"stop link", "controller.stop", "link"},
		{"stop directory", "controller.stop", "directory"},
		{"run link", "controller.run", "link"},
		{"wrong owner", "controller.run", "owner"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root, _ := controllerFixture(t, nil)
			target := filepath.Join(root, "target")
			const original = "fixture"
			requireStageB(t, platform.WriteAtomicStrict(target, []byte(original), 0600))
			path := filepath.Join(root, tc.file)
			switch tc.kind {
			case "link":
				makeRunFileLink(t, target, path)
			case "directory":
				requireStageB(t, os.Mkdir(path, 0700))
			case "owner":
				if os.Geteuid() != 0 {
					t.Skip("changing owner requires a privileged POSIX test process")
				}
				requireStageB(t, platform.WriteAtomicStrict(path, []byte(original), 0600))
				requireStageB(t, os.Chown(path, 1, -1))
			}
			handlers := cli.LocalHandlers(nil, func(ctx context.Context, root string) error {
				ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
				defer cancel()
				return Run(ctx, Config{Root: root})
			}, nil, nil, nil, nil)
			var output bytes.Buffer
			if exit := cli.MainWithHandlers([]string{"controller", "run", "--root", root, "--json"}, nil, &output, &output, handlers); exit != 2 {
				t.Fatalf("unsafe controller entry exited %d, want refusal exit 2", exit)
			}
			var result struct {
				Status string        `json:"status"`
				Code   contract.Code `json:"code"`
				Data   struct {
					Role string `json:"role"`
				} `json:"data"`
			}
			requireStageB(t, json.Unmarshal(output.Bytes(), &result))
			if result.Status != "refused" || result.Code != contract.CodeUnsafeLocation || result.Data.Role != "root" {
				t.Fatal("unsafe controller entry did not yield unsafe_location for root")
			}
			checkControllerSchema(t, "cli.controller.run.response:1", output.Bytes())
			if tc.file == stopRequestName {
				assertRunFileGone(t, root, tc.file)
				assertRunFileGone(t, root, runRecordName)
			}
			raw, err := os.ReadFile(target)
			requireStageB(t, err)
			if string(raw) != original {
				t.Fatal("refusal modified the link target")
			}
		})
	}
}
