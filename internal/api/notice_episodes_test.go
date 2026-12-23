package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/membership"
	"github.com/kentonium3/agent-bus/internal/storage"
)

func TestNoticeAfterLeaseLapse(t *testing.T) {
	f, clock := noticeEpisodeFixture(t)
	const bearer = "example-lapsed-session"
	session := f.mint(f.join(bearer, "example-workspace"), bearer)
	deadline := noticeEpisodeLeaseDeadline(f, session)
	digestB := f.publish(1)
	assertNoticeEpisodeInbox(f, bearer, digestB)
	assertNoticeEpisodeMark(f, session, "stale")

	clock.at = deadline.Add(time.Second)
	bodyA, digestA := f.publication(0)
	if digestA != f.digest {
		t.Fatalf("return digest = %s, want acknowledged digest %s", digestA, f.digest)
	}
	bodyA["expected_revision"] = 2
	f.ok(f.post("governance/publish", wiringOperator, "return-to-a", bodyA), http.StatusOK, nil)
	assertNoticeEpisodeMark(f, session, "stale")
	bodyC, digestC := f.publication(3)
	f.ok(f.post("governance/publish", wiringOperator, "publish-c", bodyC), http.StatusOK, nil)
	assertNoticeEpisodeSessionState(f, session, "idle")
	assertNoticeEpisodeMark(f, session, "stale")

	// Run the controller's startup rules before a sweep or any session HTTP call.
	if err := f.h.app.start(f.store, clock); err != nil {
		t.Fatal(err)
	}
	if got := noticeEpisodeLeaseDeadline(f, session); !got.After(clock.Now()) {
		t.Fatalf("post-startup lease deadline = %s at %s", got, clock.Now())
	}
	assertNoticeEpisodeInbox(f, bearer, digestB)
	for _, revision := range []int{4, 5} {
		bodyC["expected_revision"] = revision
		f.ok(f.post("governance/publish", wiringOperator, fmt.Sprintf("republish-c-%d", revision), bodyC), http.StatusOK, nil)
		assertNoticeEpisodeMark(f, session, "stale")
		assertNoticeEpisodeInbox(f, bearer, digestB, digestC)
	}
}

func TestPreS3Format3AcknowledgementStrictlyReopensAndNotifies(t *testing.T) {
	f, root := preS3NoticeFixture(t)
	const bearer = "example-legacy-session"
	f.mint(f.join(bearer, "example-workspace"), bearer)
	f = reopenNoticeFixture(f, root)
	digestB := f.publish(1)
	assertNoticeEpisodeInbox(f, bearer, digestB)
}

func TestPreS3Format3StaleAcknowledgementResendsOnceAfterReopen(t *testing.T) {
	f, root := preS3NoticeFixture(t)
	const bearer = "example-legacy-stale-session"
	session := f.mint(f.join(bearer, "example-workspace"), bearer)
	body, digestB := f.publication(1)
	f.h.app.Governance.SetAcknowledgements(legacyNoticeRecipient(session))
	f.ok(f.post("governance/publish", wiringOperator, "legacy-publish-b", body), http.StatusOK, nil)
	assertNoticeEpisodeInbox(f, bearer, digestB)

	// Open the old schema without wiring so the fixture can claim the membership owner.
	if err := f.store.Close(); err != nil {
		t.Fatal(err)
	}
	legacy, err := storage.Open(root, preS3NoticeFamilies(), storage.Options{})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = legacy.Close() })
	owner := legacy.Owner("membership")
	if err := legacy.Update(func(tx *storage.Tx) error {
		tx.SetNow(f.h.clock.Now())
		tx.Change(storage.Change{By: "command", Name: "test.seed"})
		bucket := owner.In(tx)
		key := []any{session, "project"}
		raw, found, err := bucket.Get("acknowledgements", key)
		if err != nil || !found {
			return fmt.Errorf("legacy acknowledgement found %v, error %v", found, err)
		}
		var ack map[string]json.RawMessage
		if err := json.Unmarshal(raw, &ack); err != nil {
			return err
		}
		if _, present := ack["notified_digest"]; present {
			return errors.New("legacy acknowledgement already has a notified digest")
		}
		ack["state"] = json.RawMessage(`"stale"`)
		return bucket.PutRecord("acknowledgements", key, ack)
	}); err != nil {
		t.Fatal(err)
	}
	f.store = legacy
	f = reopenNoticeFixture(f, root)
	assertNoticeEpisodeMark(f, session, "stale")
	assertNoticeEpisodeInbox(f, bearer, digestB)
	for _, revision := range []int{2, 3} {
		body["expected_revision"] = revision
		f.ok(f.post("governance/publish", wiringOperator, fmt.Sprintf("legacy-republish-b-%d", revision), body), http.StatusOK, nil)
		assertNoticeEpisodeInbox(f, bearer, digestB, digestB)
	}
}

type legacyNoticeRecipient string

func (session legacyNoticeRecipient) MarkStale(_ *storage.Tx, _, _ string, digestFor func(string, string) (string, error), _ time.Time) ([]string, error) {
	_, err := digestFor(string(session), "worker")
	return []string{string(session)}, err
}

func preS3NoticeFixture(t *testing.T) (wiringFixture, string) {
	t.Helper()
	root := t.TempDir()
	store, err := storage.Create(root, storage.Meta{Hat: "example", BusOrigin: testOrigin}, preS3NoticeFamilies(), nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = store.Close() })
	return newWiringFixtureOnStore(t, store), root
}

func preS3NoticeFamilies() []storage.Family {
	legacy := Families()
	for i, family := range legacy {
		if family.Name == "membership/acknowledgements" {
			shape := *family.Shape
			shape.Members = slices.DeleteFunc(slices.Clone(shape.Members), func(member contract.Member) bool {
				return member.Name == "notified_digest"
			})
			legacy[i].Shape = &shape
		}
	}
	return legacy
}

func reopenNoticeFixture(f wiringFixture, root string) wiringFixture {
	f.t.Helper()
	if err := f.store.Close(); err != nil {
		f.t.Fatal(err)
	}

	f.store = openRestoreStore(f.t, root)
	clock := f.h.clock
	app := wire(f.store, f.store.Owner("membership"), clock, testOrigin, "example", nil, root, Config{settings: settingsWith(f.t, nil)})
	if err := app.start(f.store, clock); err != nil {
		f.t.Fatal(err)
	}
	f.h = newHandler(f.store, testOrigin, clock, app).(*handler)
	return f
}

func TestNoticeEpisodePublishRollsBackSecondDeliveryFailure(t *testing.T) {
	f := newWiringFixture(t)
	const firstBearer, secondBearer = "example-rollback-first", "example-rollback-second"
	first := f.mint(f.join(firstBearer, "example-workspace"), firstBearer)
	second := f.mint(f.join(secondBearer, "example-workspace"), secondBearer)
	body, digestB := f.publication(1)
	const key = "notice-rollback"
	publish := func() []byte {
		t.Helper()
		w := f.post("governance/publish", wiringOperator, key, body)
		f.ok(w, http.StatusOK, nil)
		return w.Body.Bytes()
	}
	operatorStatus := func() []byte {
		t.Helper()
		w := respond(f.h, request("GET", "/v1/governance/status?project="+wiringProject, "", wiringOperator))
		f.ok(w, http.StatusOK, nil)
		return w.Body.Bytes()
	}
	checkReservation := func(want bool) {
		t.Helper()
		if err := f.store.View(func(tx *storage.Tx) error {
			p, err := f.h.app.Authenticator.Lookup(tx, op.Operator, wiringOperator)
			if err != nil {
				return err
			}
			saved, found, err := tx.Reservation([]any{"operator", p.CredentialID}, "example-wiring-"+key)
			if err == nil && (found != want || want && saved.Operation != "governance.publish") {
				return fmt.Errorf("publish reservation = %v, found %v, want found %v", saved, found, want)
			}
			return err
		}); err != nil {
			t.Fatal(err)
		}
	}
	before := string(operatorStatus())
	app := f.h.app
	var recipients []string
	app.Governance.SetNotifier(noticeEpisodeNotifier(func(tx *storage.Tx, project, session, scope, digest string) (string, error) {
		recipients = append(recipients, session)
		if len(recipients) == 1 {
			return app.Messaging.PublishInstructionChanged(tx, project, session, scope, digest)
		}
		deliveries, err := tx.InspectRecords("messaging/deliveries", "", 2)
		if err != nil {
			t.Fatal(err)
		}
		if len(deliveries.Items) != 1 {
			t.Fatalf("first recipient has %d tentative deliveries, want 1", len(deliveries.Items))
		}
		for _, id := range []string{first, second} {
			state, _, found, err := app.Membership.Standing(tx, id, "project")
			if err != nil || !found || state != "stale" {
				t.Fatalf("tentative mark for %s = %q, found %v, err %v", id, state, found, err)
			}
		}
		return "", errors.New("example second delivery failure")
	}))
	assertRefusal(t, f.post("governance/publish", wiringOperator, key, body), "governance.publish",
		contract.Refuse(contract.CodeInternalError))
	if len(recipients) != 2 || recipients[0] == recipients[1] {
		t.Fatalf("attempted recipients = %v, want two distinct sessions", recipients)
	}
	if got := string(operatorStatus()); got != before {
		t.Fatalf("governance status after rollback = %s, want %s", got, before)
	}
	checkReservation(false)
	if err := f.store.View(func(tx *storage.Tx) error {
		deliveries, err := tx.InspectRecords("messaging/deliveries", "", 2)
		if err == nil && len(deliveries.Items) != 0 {
			return fmt.Errorf("rollback left %d stored deliveries", len(deliveries.Items))
		}
		return err
	}); err != nil {
		t.Fatal(err)
	}
	assertNoticeEpisodeMark(f, first, "current")
	assertNoticeEpisodeMark(f, second, "current")
	assertNoticeEpisodeInbox(f, firstBearer)
	assertNoticeEpisodeInbox(f, secondBearer)

	app.Governance.SetNotifier(app.Messaging)
	for _, wantReplay := range []bool{false, true} {
		var result struct {
			Replayed bool
			Data     struct{ Revision int }
		}
		if err := json.Unmarshal(publish(), &result); err != nil {
			t.Fatal(err)
		}
		if result.Replayed != wantReplay || result.Data.Revision != 2 {
			t.Fatalf("publish = %+v, want revision 2 and replayed %v", result, wantReplay)
		}
		checkReservation(true)
		assertNoticeEpisodeMark(f, first, "stale")
		assertNoticeEpisodeMark(f, second, "stale")
		assertNoticeEpisodeInbox(f, firstBearer, digestB)
		assertNoticeEpisodeInbox(f, secondBearer, digestB)
	}
}

func TestNoticeEpisodeEndsAtGoneContinuity(t *testing.T) {
	f, clock := noticeEpisodeFixture(t)
	const bearer, newBearer = "example-gone-session", "example-rejoined-session"
	session := f.mint(f.join(bearer, "example-workspace"), bearer)
	digestB := f.publish(1)
	assertNoticeEpisodeInbox(f, bearer, digestB)
	assertNoticeEpisodeMark(f, session, "stale")

	clock.at = noticeEpisodeLeaseDeadline(f, session).Add(membership.AwayHold + time.Second) // past the away hold (D109)
	if err := f.h.app.Sweeper.Sweep(clock.Now()); err != nil {
		t.Fatal(err)
	}
	assertNoticeEpisodeSessionState(f, session, "gone")
	bodyA, digestA := f.publication(0)
	if digestA != f.digest {
		t.Fatalf("return digest = %s, want acknowledged digest %s", digestA, f.digest)
	}
	bodyA["expected_revision"] = 2
	f.ok(f.post("governance/publish", wiringOperator, "return-to-a", bodyA), http.StatusOK, nil)
	assertNoticeEpisodeMark(f, session, "stale")

	var rejoin struct {
		Intent  core.IntentView
		Session core.SessionView
		Policy  *core.PolicyView
	}
	f.ok(f.post("session/join", bearer, "rejoin-at-a", map[string]any{
		"conversation_ref": bearer, "project": wiringProject, "role": "worker",
		"bearer_sha256": wiringHash(newBearer),
	}), http.StatusOK, &rejoin)
	if rejoin.Intent.State != "joined" || rejoin.Session.ID != session || rejoin.Session.State != "idle" ||
		rejoin.Session.Incarnation != 2 || rejoin.Policy != nil {
		t.Fatalf("rejoin at A did not restore the session directly: %+v", rejoin)
	}
	assertNoticeEpisodeMark(f, session, "current")
	assertNoticeEpisodeInboxIn(f, newBearer, bearer, digestB)
	digestC := f.publish(3)
	assertNoticeEpisodeInboxIn(f, newBearer, bearer, digestB, digestC)
}

type noticeEpisodeNotifier func(*storage.Tx, string, string, string, string) (string, error)

func (notify noticeEpisodeNotifier) PublishInstructionChanged(tx *storage.Tx, project, session, scope, digest string) (string, error) {
	return notify(tx, project, session, scope, digest)
}

func noticeEpisodeFixture(t *testing.T) (wiringFixture, *adjustableClock) {
	t.Helper()
	f := newWiringFixture(t)
	clock := &adjustableClock{at: f.h.clock.Now()}
	f.h.clock = clock
	return f, clock
}

func noticeEpisodeLeaseDeadline(f wiringFixture, session string) time.Time {
	f.t.Helper()
	var deadline time.Time
	if err := f.store.View(func(tx *storage.Tx) error {
		view, _, err := f.h.app.Membership.Authorize(tx, session, f.h.clock.Now(), membership.FirstAdmission)
		if err != nil {
			return err
		}
		deadline, err = contract.ParseTime(view.LeaseDeadline)
		return err
	}); err != nil {
		f.t.Fatal(err)
	}
	return deadline
}

func assertNoticeEpisodeSessionState(f wiringFixture, session, want string) {
	f.t.Helper()
	if err := f.store.View(func(tx *storage.Tx) error {
		state, found, err := f.h.app.Membership.State(tx, session)
		if err == nil && (!found || state != want) {
			return fmt.Errorf("session %s state = %q, want %q", session, state, want)
		}
		return err
	}); err != nil {
		f.t.Fatal(err)
	}
}

func assertNoticeEpisodeMark(f wiringFixture, session, want string) {
	f.t.Helper()
	if err := f.store.View(func(tx *storage.Tx) error {
		state, digest, found, err := f.h.app.Membership.Standing(tx, session, "project")
		if err == nil && (!found || state != want || digest != f.digest) {
			return fmt.Errorf("session %s mark = %q at %s, want %q at %s", session, state, digest, want, f.digest)
		}
		return err
	}); err != nil {
		f.t.Fatal(err)
	}
}

// wiringFixture.join uses the bearer as the conversation reference.
func assertNoticeEpisodeInbox(f wiringFixture, bearer string, digests ...string) {
	f.t.Helper()
	assertNoticeEpisodeInboxIn(f, bearer, bearer, digests...)
}

func assertNoticeEpisodeInboxIn(f wiringFixture, bearer, conversation string, digests ...string) {
	f.t.Helper()
	var inbox struct {
		Items []struct{ Message struct{ Kind, Body string } }
		More  bool
	}
	f.ok(respond(f.h, request("GET", "/v1/message/read?kind=instruction_changed", "", bearer)), http.StatusOK, &inbox)
	if inbox.More || len(inbox.Items) != len(digests) {
		f.t.Fatalf("instruction inbox = %+v, want %d notices", inbox, len(digests))
	}
	for i, digest := range digests {
		message := inbox.Items[i].Message
		want := fmt.Sprintf(`The instructions for project changed (digest %s). Run "agent-bus governance inspect --conversation %s" to read them, then acknowledge the digest that inspect shows.`, digest, conversation)
		if message.Kind != "instruction_changed" || message.Body != want {
			f.t.Fatalf("notice %d = %+v, want digest %s", i, message, digest)
		}
	}
}
