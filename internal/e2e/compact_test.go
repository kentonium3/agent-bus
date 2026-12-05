package e2e

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/api"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/storage"
)

func TestCompactRehearsal(t *testing.T) {
	bin, moduleRoot := buildBinarySuffixed(t)
	r := setupRehearsal(t, bin, moduleRoot, 1, 2)
	client, bearer := r.httpClient(t), r.lead.sessionBearer(t)
	const messages = 200
	body := sendRequestBody(t, r.lead.id, r.worker.id, strings.Repeat("Example discussion. ", 800))
	deliveries := make([]string, messages)
	// Each request's 15 s budget must cover only its own durable commit (#149; Windows flushes can stall up to 6 s, #84).
	const compactPopulationConcurrency = 1
	r.runPopulationWrites(t, t.Context(), messages, compactPopulationConcurrency, func(ctx context.Context, i int) error {
		reply, err := r.request(ctx, client, "message.send", bearer, fmt.Sprintf("compact-message-%06d", i), body, http.StatusCreated)
		if err != nil {
			return err
		}
		var data struct{ Deliveries []struct{ ID string } }
		if json.Unmarshal(reply.Data, &data) != nil || len(data.Deliveries) != 1 ||
			!deliveryPattern.MatchString(data.Deliveries[0].ID) {
			return fmt.Errorf("message.send did not return exactly one delivery")
		}
		deliveries[i] = data.Deliveries[0].ID
		return nil
	})
	for batch := range slices.Chunk(deliveries, 20) {
		args := []string{"message", "ack", "--conversation", r.worker.ref}
		for _, id := range batch {
			args = append(args, "--delivery", id)
		}
		runOK(t, r.worker.actor, "acknowledge discussion", args...)
	}
	for _, session := range []rehearsalSession{r.lead, r.worker} {
		runOK(t, session.actor, "leave compact fixture session", "session", "leave", "--conversation", session.ref)
	}

	compact := []string{"controller", "compact", "--root", r.root}
	online := r.storeHash(t)
	code := contract.CodeBusy
	r.operator.run(t, "refuse online compaction", contract.ExitCode(code), code, compact...)
	if r.storeHash(t) != online {
		t.Fatal("busy compaction changed the store")
	}
	counts := r.status(t).counts()
	if counts["messaging/messages"] != messages {
		t.Fatal("expected 200 stored messages before compaction")
	}
	stopRehearsal(t, r.server)
	generation, digest := freeCompactPages(t, r.root, messages)
	counts["storage/retry_keys"] -= messages
	storePath := filepath.Join(r.root, "store.db")
	before, beforeHash := rehearsalFileSize(t, storePath), r.storeHash(t)

	var result struct {
		BytesBefore int64 `json:"bytes_before"`
		BytesAfter  int64 `json:"bytes_after"`
		Generation  uint64
		Digest      string
		Backup      string
	}
	decodeData(t, runOK(t, r.operator, "compact stopped controller", compact...), &result)
	after := rehearsalFileSize(t, storePath)
	if after >= before || result.BytesBefore != before || result.BytesAfter != after {
		t.Fatalf("expected a smaller file and matching reported sizes (disk %d → %d, reported %d → %d)",
			before, after, result.BytesBefore, result.BytesAfter)
	}
	if result.Generation != generation || result.Digest != digest {
		t.Fatal("compaction changed the generation or registered content digest")
	}
	backup := r.backupPath(t, result.Backup)
	requireRehearsalOwnerFile(t, backup)
	if fileHash(t, backup) != beforeHash {
		t.Fatal("compaction backup did not preserve the pre-compact file")
	}
	r.restart(t)
	status := r.status(t)
	if status.Store.Generation != generation || !maps.Equal(counts, status.counts()) {
		t.Fatal("reopened compacted store has a different generation or family counts")
	}
	stopRehearsal(t, r.server)
}

func rehearsalFileSize(t *testing.T, path string) int64 {
	t.Helper()
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal("could not determine database file size")
	}
	return info.Size()
}

// The rehearsal's stopped-store fixture drops the settled send receipts to
// free pages deterministically. The 200 acknowledged messages remain intact.
func freeCompactPages(t *testing.T, root string, count int) (uint64, string) {
	t.Helper()
	store, err := storage.Open(root, api.Families(), storage.Options{})
	if err != nil {
		t.Fatalf("could not open the stopped compact fixture (%T)", err)
	}
	defer func() {
		if store.Close() != nil {
			t.Error("could not close the compact fixture before compaction")
		}
	}()
	if err := store.Update(func(tx *storage.Tx) error {
		tx.SetNow(time.Now())
		tx.Change(storage.Change{By: "rule", Name: "replay_receipt"})
		receipts, err := tx.Receipts("message.send")
		if err != nil || len(receipts) != count {
			return fmt.Errorf("unexpected send receipt count")
		}
		for _, receipt := range receipts {
			if receipt.State != "committed" || tx.DropReceipt(receipt.Hash) != nil {
				return fmt.Errorf("could not drop a settled send receipt")
			}
		}
		return nil
	}); err != nil {
		t.Fatalf("could not free compact fixture pages (%T)", err)
	}
	var generation uint64
	var digest string
	if err := store.View(func(tx *storage.Tx) error {
		generation = tx.Generation()
		var err error
		digest, err = tx.ContentDigest()
		return err
	}); err != nil || !digestPattern.MatchString(digest) {
		t.Fatal("could not measure the stopped store's pre-compact digest")
	}
	return generation, digest
}
