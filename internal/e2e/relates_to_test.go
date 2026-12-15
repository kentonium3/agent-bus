package e2e

import (
	"encoding/json"
	"slices"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/storage/stoppedstore"
)

// Risk: related progress sent through the real CLI parser is refused, so an
// assignee cannot reset the inactivity clock of leased work (agent-bus#217).
// The frozen msg-work-related vector covers the same server path over raw HTTP.
func TestRelatedProgressResetsInactivity(t *testing.T) {
	bin, moduleRoot := buildBinarySuffixed(t)
	r := setupRehearsal(t, bin, moduleRoot, 1, 1)
	work := r.assign(t)
	runOK(t, r.worker.actor, "begin work", "work", "begin", "--conversation", r.worker.ref, "--delivery", work.Delivery.ID)
	stopRehearsal(t, r.server)
	begun := workActivity(t, r.root, work.Delivery.ID)
	if begun.LastActivityAt == "" {
		t.Fatal("work begin left no activity stamp")
	}
	r.restart(t)
	time.Sleep(5 * time.Millisecond) // Stamps have millisecond resolution.

	var sent struct {
		Message struct{ To []string }
	}
	decodeData(t, runOK(t, r.worker.actor, "send related progress", "message", "send", "--conversation", r.worker.ref,
		"--kind", "progress", "--relates-to", work.Message.ID, "--body-file", writeFile(t, "progress.txt", []byte(noteBody))), &sent)
	if !slices.Equal(sent.Message.To, []string{r.lead.id}) {
		t.Fatal("related progress was not routed to the requester")
	}
	stopRehearsal(t, r.server)
	after := workActivity(t, r.root, work.Delivery.ID)
	begunAt, err := contract.ParseTime(begun.LastActivityAt)
	if err != nil {
		t.Fatal("unreadable begin activity stamp")
	}
	afterAt, err := contract.ParseTime(after.LastActivityAt)
	if err != nil || !afterAt.After(begunAt) || after.EpisodeSeq != begun.EpisodeSeq+1 {
		t.Fatalf("related progress did not reset the inactivity clock: before %+v, after %+v", begun, after)
	}
}

type deliveryActivity struct {
	ID             string `json:"id"`
	LastActivityAt string `json:"last_activity_at"`
	EpisodeSeq     uint64 `json:"episode_seq"`
}

func workActivity(t *testing.T, root, delivery string) deliveryActivity {
	t.Helper()
	store, err := stoppedstore.Open(root, stoppedstore.ReadOnly)
	if err != nil {
		t.Fatalf("could not open the stopped store (%T)", err)
	}
	defer func() {
		if store.Close() != nil {
			t.Error("could not close the stopped store")
		}
	}()
	records, err := store.Scan("messaging", "deliveries")
	if err != nil {
		t.Fatalf("could not scan deliveries (%T)", err)
	}
	for _, record := range records {
		var d deliveryActivity
		if json.Unmarshal(record.Raw, &d) == nil && d.ID == delivery {
			return d
		}
	}
	t.Fatal("work delivery not found in the stopped store")
	return deliveryActivity{}
}
