package api

import (
	"errors"
	"net/http"
	"slices"
	"testing"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/storage"
)

// A failed program send must leave no partial message or orphan delivery.
func TestProgramSendRollback(t *testing.T) {
	f := newWiringFixture(t)
	const (
		program     = "example-program"
		other       = "example-other"
		sender      = "example-program-sender"
		peer        = "example-program-peer"
		foreignPeer = "example-program-foreign-peer"
		key         = "program-send-rollback"
		workspace   = "example-workspace"
	)
	senderID := f.mint(f.join(sender, workspace), sender)
	peerID := f.mint(f.join(peer, workspace), peer)

	f.ok(f.post("project/configure", wiringOperator, "create-other", map[string]any{"action": "create", "project": other}), 200, nil)
	publication, _ := f.publication(0)
	export := publication["export"].(map[string]any)
	export["project"] = other
	var plan struct {
		ProjectDigest string `json:"project_digest"`
		Roles         []struct{ Digest string }
	}
	f.ok(f.post("governance/plan", wiringOperator, "", map[string]any{"export": export}), 200, &plan)
	publication["approved_digest"] = plan.ProjectDigest
	f.ok(f.post("governance/publish", wiringOperator, "publish-other", publication), 200, nil)
	var joined struct{ Intent core.IntentView }
	f.ok(f.post("session/join", wiringBase, "join-other", map[string]any{
		"conversation_ref": foreignPeer, "project": other, "role": "worker",
		"workspace_ref": workspace, "bearer_sha256": wiringHash(foreignPeer),
	}), 200, &joined)
	otherProject := f
	otherProject.digest = plan.Roles[0].Digest
	foreignID := otherProject.mint(joined.Intent, foreignPeer)

	var configured struct{ Program struct{ Digest string } }
	f.ok(f.post("program/configure", wiringOperator, "configure-program", map[string]any{
		"program": program, "projects": []string{wiringProject, other}, "directives": []string{"Example program instructions."},
	}), 200, &configured)
	for _, bearer := range []string{sender, peer, foreignPeer} {
		f.ok(f.post("governance/acknowledge", bearer, "ack-program", map[string]any{
			"scope": "program:" + program, "digest": configured.Program.Digest,
		}), 200, nil)
	}

	checkRows := func(tx *storage.Tx, messages, deliveries int) error {
		t.Helper()
		want := map[string]int{
			"messaging/messages": messages, "messaging/message_ids": messages,
			"messaging/deliveries": deliveries, "messaging/inbox": deliveries,
		}
		stats, err := tx.FamilyStats()
		if err != nil {
			return err
		}
		for _, stat := range stats {
			if count, tracked := want[stat.Name]; tracked {
				if stat.Records != count {
					t.Errorf("%s has %d rows, want %d", stat.Name, stat.Records, count)
				}
				delete(want, stat.Name)
			}
		}
		if len(want) != 0 {
			t.Errorf("missing messaging family statistics: %v", want)
		}
		return nil
	}
	const path = "/v1/message/send"
	real := f.h.routes[path]
	forced := real
	injected := false
	forced.Handle = func(c *op.Call) (contract.Result, error) {
		result, err := real.Handle(c)
		if err != nil {
			t.Errorf("program publish before the injected failure: %v", err)
			return result, err
		}
		if err := checkRows(c.Tx, 1, 2); err != nil {
			t.Errorf("rows before the injected failure: %v", err)
		}
		injected = true
		return contract.Result{}, errors.New("injected program publish failure")
	}
	f.h.routes[path] = forced
	body := map[string]any{"session": senderID, "project": wiringProject, "program": program, "kind": "note", "body": "Example program message."}
	assertRefusal(t, f.post("message/send", sender, key, body), "message.send", contract.Refuse(contract.CodeInternalError))
	if !injected {
		t.Fatal("did not reach the failure after the real publish")
	}
	scope := []any{"session", senderID, "program", program}
	if err := f.store.View(func(tx *storage.Tx) error {
		_, found, err := tx.Reservation(scope, "example-wiring-"+key)
		if err != nil {
			return err
		}
		if found {
			t.Error("a retry reservation survived the failed publish")
		}
		return checkRows(tx, 0, 0)
	}); err != nil {
		t.Fatal(err)
	}

	f.h.routes[path] = real
	var sent struct {
		Message    struct{ Conversation string }
		Deliveries []struct{ Recipient string }
	}
	f.ok(f.post("message/send", sender, key, body), http.StatusCreated, &sent)
	want := []string{peerID, foreignID}
	slices.Sort(want)
	if sent.Message.Conversation != "program:"+program || len(sent.Deliveries) != 2 ||
		sent.Deliveries[0].Recipient != want[0] || sent.Deliveries[1].Recipient != want[1] {
		t.Fatal("retry did not publish a program message to both eligible recipients")
	}
}
