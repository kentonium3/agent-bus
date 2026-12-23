package api

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/storage"
)

func TestSlice4bCrossBuildReopen(t *testing.T) {
	base := os.Getenv("AGENT_BUS_SLICE4B_BASE_BIN")
	if base == "" {
		t.Skip("set AGENT_BUS_SLICE4B_BASE_BIN to the local binary built from 129ba4e")
	}
	if !filepath.IsAbs(base) {
		t.Fatal("the integration-base binary must be an absolute path")
	}
	testSeatLifecycleReopensAndFences(t, "session/stop", "completed", false, base, false)
}

func configureSlice4bBase(t *testing.T, base string) string {
	t.Helper()
	home := physicalTempDir(t)
	root := filepath.Join(home, "bus")
	runSlice4bBase(t, base, home, 0, contract.CodeOK, "configure", "--root", root,
		"--hat", "example", "--origin", testOrigin, "--listen", "127.0.0.1:1")
	meta, err := storage.ReadMigrationMeta(root)
	if err != nil || meta.FormatVersion != 3 {
		t.Fatal("the integration base did not create a format-3 store")
	}
	return root
}

func checkSlice4bRollback(t *testing.T, base, root string) {
	t.Helper()
	runSlice4bBase(t, base, filepath.Dir(root), 2, contract.CodeRecordCorrupt, "run", "--root", root)
}

func runSlice4bBase(t *testing.T, base, home string, exit int, want contract.Code, args ...string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, base, append(append([]string{"controller"}, args...), "--json")...)
	cmd.Env = []string{"HOME=" + home, "XDG_CONFIG_HOME=" + home, "XDG_STATE_HOME=" + home}
	cmd.WaitDelay = time.Second
	raw, err := cmd.Output()
	var code struct{ Code contract.Code }
	if (exit == 0 && err != nil) || cmd.ProcessState == nil || cmd.ProcessState.ExitCode() != exit ||
		json.Unmarshal(raw, &code) != nil || code.Code != want {
		t.Fatalf("integration-base controller %s did not return %s at exit %d", args[0], want, exit)
	}
}

const slice4bLegacyConversation = "00000000-0000-4000-8000-000000000001"

func seedSlice4bLegacySeat(t *testing.T, store *storage.Store) {
	t.Helper()
	// The pre-4b shape had a reservation but no readiness challenge. The
	// base binary could provision the store but exposed no seat-write route.
	const reservation = `{"launch_id":"l-00000000000000000000000001","conversation_ref":"` + slice4bLegacyConversation + `","mode":"new","reserved_at":"2026-01-01T00:00:00.000Z","join_deadline":"2026-01-01T00:00:30.000Z","dispatch":"outstanding","process":"unknown","launcher":"c-00000000000000000000000001","launch_proof_sha256":"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"}`
	raw := json.RawMessage(`{"id":"legacy","project":"legacy-project","role":"worker","machine":"example-legacy-machine","backend":"terminal","provider":"claude_code","workspace":"/example/workspace","hold":false,"hold_epoch":7,"bound_session":null,"state":"uncertain","conversation_ref":"` + slice4bLegacyConversation + `","reservation":` + reservation + `}`)
	err := store.Update(func(tx *storage.Tx) error {
		tx.SetNow(time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC))
		tx.Change(storage.Change{By: "command", Name: "test.seed"})
		return store.Owner("membership").In(tx).PutRecord("seats", []any{"legacy"}, raw)
	})
	if err != nil {
		t.Fatal(err)
	}
}
