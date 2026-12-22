package e2e

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/storage"
)

func migrationRehearsalBinaries(t *testing.T) (format2, format3, moduleRoot string) {
	t.Helper()
	format2 = os.Getenv("AGENT_BUS_FORMAT2_BIN")
	if format2 == "" {
		t.Skip("set AGENT_BUS_FORMAT2_BIN to the pinned format-2 binary to run the migration rehearsal")
	}
	format3 = os.Getenv("AGENT_BUS_FORMAT3_BIN")
	if format3 == "" {
		format3, moduleRoot = buildBinarySuffixed(t)
	} else {
		moduleRoot = filepath.Join("..", "..") // go test runs in internal/e2e.
	}
	return format2, format3, moduleRoot
}

func migrateForRehearsal(t *testing.T, current actor, root string) (rehearsalSnapshot, time.Duration) {
	t.Helper()
	start := time.Now()
	reply := runOK(t, current, "migrate stopped controller", "controller", "migrate", "--root", root)
	elapsed := time.Since(start) // The command returns after the strict reopen.
	var result struct {
		FromVersion int `json:"from_version"`
		ToVersion   int `json:"to_version"`
		Steps       []struct{ From, To int }
		Snapshot    string
	}
	decodeData(t, reply, &result)
	if result.FromVersion != 2 || result.ToVersion != storage.CurrentFormat || len(result.Steps) != storage.CurrentFormat-2 ||
		result.Steps[0].From != 2 || result.Steps[0].To != 3 {
		t.Fatal("expected adjacent migration steps from format 2 to the current format")
	}
	snap := rehearsalSnapshot{Snapshot: filepath.Base(result.Snapshot)}
	if !strings.HasPrefix(snap.Snapshot, "store-f2-") {
		t.Fatal("migration did not produce a format-2 snapshot")
	}
	var manifest struct {
		FormatVersion int `json:"format_version"`
		SHA256        string
	}
	raw := readRehearsalFile(t, filepath.Join(root, "snapshots", snap.Snapshot+".manifest.json"))
	if json.Unmarshal(raw, &manifest) != nil || manifest.FormatVersion != 2 || !digestPattern.MatchString(manifest.SHA256) {
		t.Fatal("migration snapshot did not have a valid format-2 manifest")
	}
	snap.Manifest.SHA256 = manifest.SHA256
	return snap, elapsed
}

func TestMigrationRollbackRehearsal(t *testing.T) {
	format2, format3, moduleRoot := migrationRehearsalBinaries(t)
	r := setupHistoricalRehearsal(t, format2, moduleRoot, 1, 2)
	work := r.assign(t)
	before := r.delivery(t, work)
	leadID, workerID := r.lead.id, r.worker.id
	if before.Consumption != "pending" {
		t.Fatal("expected a pending delivery before migration")
	}
	assertRollbackObligation(t, r, work, leadID, workerID, "pending")
	stopRehearsal(t, r.server)

	r.operator.bin, r.lead.bin, r.worker.bin = format3, format3, format3
	snap, _ := migrateForRehearsal(t, r.operator, r.root)
	r.restart(t)
	if r.delivery(t, work) != before {
		t.Fatal("migration changed the pending delivery or its effect key")
	}
	assertRollbackObligation(t, r, work, leadID, workerID, "pending")
	var begun struct{ Delivery rehearsalDelivery }
	decodeData(t, runOK(t, r.worker.actor, "begin migrated work", "work", "begin",
		"--conversation", r.worker.ref, "--delivery", before.ID), &begun)
	if begun.Delivery.ID != before.ID || begun.Delivery.EffectKey != before.EffectKey || begun.Delivery.Consumption != "leased" {
		t.Fatal("the original worker could not lease the migrated delivery with its original effect key")
	}
	stopRehearsal(t, r.server)
	migratedHash := r.storeHash(t)

	r.operator.bin, r.twoValueConfirmation = format2, true
	restored := r.activate(t, snap, r.confirmation(t, snap), 1, 1)
	if fileHash(t, r.backupPath(t, restored.Backup)) != migratedHash {
		t.Fatal("rollback did not back up the stopped format-3 store")
	}
	r.restart(t)
	r.rejoin(t)
	stalled := r.delivery(t, work)
	if stalled.EffectKey != before.EffectKey || stalled.Consumption != "stalled" {
		t.Fatal("rollback did not stall the original delivery with its original effect key")
	}
	assertRollbackObligation(t, r, work, leadID, workerID, "stalled")
	if len(r.readWork(t, r.worker, "assigned")) != 0 {
		t.Fatal("the replacement worker was offered the retired worker's obligation")
	}
	var inbox struct{ Items []json.RawMessage }
	decodeData(t, runOK(t, r.worker.actor, "read replacement worker inbox", "message", "read", "--conversation", r.worker.ref), &inbox)
	if len(inbox.Items) != 0 {
		t.Fatal("the replacement worker received an unsolicited delivery")
	}
	var alerts struct {
		Items []struct {
			Message struct {
				Kind  string
				Alert struct{ Rule, Delivery, Request string }
			}
		}
	}
	decodeData(t, runOK(t, r.lead.actor, "read replacement lead inbox", "message", "read", "--conversation", r.lead.ref), &alerts)
	if len(alerts.Items) != 1 || alerts.Items[0].Message.Kind != "alert" ||
		alerts.Items[0].Message.Alert.Rule != "delivery_stalled" ||
		alerts.Items[0].Message.Alert.Delivery != before.ID || alerts.Items[0].Message.Alert.Request != work.Message.ID {
		t.Fatal("the replacement lead did not receive the alert for the original stalled delivery")
	}
	r.reconcile(t, stalled, "destination_absent")
	assertRollbackObligation(t, r, work, leadID, workerID, "pending")
	stopRehearsal(t, r.server)
}

func assertRollbackObligation(t *testing.T, r *rehearsal, work rehearsalAssignment, requester, assignee, consumption string) {
	t.Helper()
	var data struct {
		Obligations []struct {
			Request, Requester, Assignee, State string
			Delivery                            rehearsalDelivery
		}
	}
	decodeData(t, runOK(t, r.lead.actor, "read original obligation", "work", "read", "--conversation", r.lead.ref, "--view", "requested"), &data)
	if len(data.Obligations) != 1 || data.Obligations[0].Request != work.Message.ID ||
		data.Obligations[0].Requester != requester || data.Obligations[0].Assignee != assignee ||
		data.Obligations[0].State != "open" || data.Obligations[0].Delivery.ID != work.Delivery.ID ||
		data.Obligations[0].Delivery.Consumption != consumption || r.status(t).counts()["messaging/obligations"] != 1 {
		t.Fatalf("expected a single original open obligation with a %s delivery", consumption)
	}
}

func TestOI56MigrationRehearsal(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("OI-56 specifies migration timing on Linux CI")
	}
	format2, format3, moduleRoot := migrationRehearsalBinaries(t)
	ctx, cancel := context.WithTimeout(t.Context(), 4*time.Minute)
	defer cancel()
	r := setupHistoricalRehearsal(t, format2, moduleRoot, oiSessions-1, 16)
	r.buildOIPopulation(t, ctx)
	assertOIPopulation(t, r.status(t))
	stopRehearsal(t, r.server)

	r.operator.bin = format3
	_, elapsed := migrateForRehearsal(t, r.operator, r.root)
	r.restart(t)
	migrated := r.status(t)
	t.Logf("OI-56 population sessions=%d messages=%d obligations=%d observations=%d migrate_ms=%d migrated_reopen_ms=%d goos=%s goarch=%s cpus=%d",
		oiSessions, oiMessages, oiObligations, oiObservations, elapsed.Milliseconds(), migrated.Store.ReopenMS,
		runtime.GOOS, runtime.GOARCH, runtime.NumCPU())
	if elapsed >= 5*time.Second {
		t.Errorf("OI-56 migration through strict reopen took %s, want under 5 s", elapsed)
	}
	if migrated.Store.ReopenMS >= 1000 {
		t.Errorf("OI-56 strict reopen of the migrated store took %d ms, want under 1000 ms", migrated.Store.ReopenMS)
	}
	assertOIPopulation(t, migrated)
	stopRehearsal(t, r.server)
}
