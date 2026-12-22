package api

import (
	"os"
	"runtime"
	"testing"

	"github.com/kentonium3/agent-bus/internal/storage"
)

// TestMain turns off bbolt's per-commit flush for this package's in-process
// stores on Windows, where each flush is a FlushFileBuffers call and the
// package ran close to go test's 10-minute timeout (agent-bus#245). No test in
// this package asserts crash or power-loss durability; reopen tests reopen in
// the same OS, which NoSync does not change. Durability tests live in
// internal/storage, internal/platform and internal/install and keep real
// flushes. Linux and macOS keep real flushes here too.
func TestMain(m *testing.M) {
	if runtime.GOOS == "windows" {
		storage.DisableSyncForTests()
	}
	os.Exit(m.Run())
}
