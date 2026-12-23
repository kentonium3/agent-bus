package api

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/kentonium3/agent-bus/internal/governance"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/adminsettings"
	"github.com/kentonium3/agent-bus/internal/cli"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/contracttest/load"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/membership"
	"github.com/kentonium3/agent-bus/internal/platform"
	"github.com/kentonium3/agent-bus/internal/storage"
)

var seatUUIDv4 = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)

type testSeatResult struct {
	Seat struct {
		ID, State   string
		Hold        bool
		Epoch       uint64  `json:"hold_epoch"`
		Bound       *string `json:"bound_session"`
		Readiness   *core.ReadinessView
		Reservation *testSeatLaunch
	}
	Launch testSeatLaunch
}

type testSeatLaunch struct {
	ID           string `json:"launch_id"`
	Conversation string `json:"conversation_ref"`
}

func challengeRequest(launch testSeatLaunch, proof, mode string) map[string]any {
	return map[string]any{"launch_id": launch.ID, "launch_proof": proof, "conversation_ref": launch.Conversation,
		"channel_confirmation": mode}
}

func (f wiringFixture) readinessChallenge(launch testSeatLaunch, proof, bearer, key, mode string) string {
	f.t.Helper()
	response := f.post("session/join", bearer, key, challengeRequest(launch, proof, mode))
	var envelope struct {
		Data struct {
			Challenge string `json:"readiness_challenge"`
		}
	}
	if response.Code != http.StatusOK || json.Unmarshal(response.Body.Bytes(), &envelope) != nil || len(envelope.Data.Challenge) != 43 {
		f.t.Fatalf("bound join returned HTTP %d or an invalid challenge", response.Code)
	}
	return envelope.Data.Challenge
}

type seatTestClock struct{ at time.Time }

func (c *seatTestClock) Now() time.Time { return c.at }

type unreadableSeatReadiness struct{}

func (unreadableSeatReadiness) Readiness(*storage.Tx, string, time.Time) (core.ReadinessView, error) {
	return core.ReadinessView{}, errors.New("readiness observation unavailable")
}

func (r unreadableSeatReadiness) ReadinessForLaunch(tx *storage.Tx, session, _ string, at time.Time) (core.ReadinessView, error) {
	return r.Readiness(tx, session, at)
}

func TestSeatLifecycleReopensAndFences(t *testing.T) {
	t.Run("stop", func(t *testing.T) {
		testSeatLifecycleReopensAndFences(t, "session/stop", "completed", false, "", false)
	})
	t.Run("approval", func(t *testing.T) { testSeatLifecycleReopensAndFences(t, "session/stop", "completed", true, "", false) })
	t.Run("abandonment", func(t *testing.T) { testSeatLifecycleReopensAndFences(t, "seat/report", "abandoned", false, "", false) })
	// Risk (FR-011): wake restarts on a bound launch after its session was
	// retired by rule, gets no hint to take ordinary continuity, and stops
	// with state_conflict although the session can still resume.
	t.Run("retired", func(t *testing.T) { testSeatLifecycleReopensAndFences(t, "session/stop", "completed", false, "", true) })
}

func testSeatLifecycleReopensAndFences(t *testing.T, releasePath, dispatch string, requireResumeApproval bool, base string, retired bool) {
	t.Helper()
	var root string
	var store *storage.Store
	var err error
	if base == "" {
		root = t.TempDir()
		store, err = storage.Create(root, storage.Meta{Hat: "example", BusOrigin: testOrigin}, Families(), nil)
	} else {
		root = configureSlice4bBase(t, base)
		store, err = storage.Open(root, Families(), storage.Options{})
	}
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = store.Close() }()
	if base != "" {
		seedSlice4bLegacySeat(t, store)
		attachMust(t, store.Close())
		store, err = storage.Open(root, Families(), storage.Options{})
		attachMust(t, err)
	}
	f := newWiringFixtureOnStore(t, store)
	// Seed the base's first workspace mapping while the role has room.
	mapping, err := cli.AttachPollRequest("example-workspace-mapping", "")
	attachMust(t, err)
	var mapped struct {
		Reference string `json:"workspace_ref"`
	}
	attachMust(t, json.Unmarshal(mapping.Body, &mapped))
	if intent := f.join("example-workspace-mapping", mapped.Reference); intent.State != "awaiting_acknowledgement" {
		t.Fatalf("workspace mapping intent state = %q", intent.State)
	}
	clock := &seatTestClock{at: f.h.clock.Now()}
	f.h.clock = clock
	settings := settingsWith(t, nil)
	reopen := func() {
		t.Helper()
		if err := store.Close(); err != nil {
			t.Fatal(err)
		}
		next, err := storage.Open(root, Families(), storage.Options{Clock: clock})
		if err != nil {
			t.Fatal(err)
		}
		store, f.store = next, next
		app := wire(store, store.Owner("membership"), clock, testOrigin, "example", nil, root, Config{settings: settings})
		f.h = newHandler(store, testOrigin, clock, app).(*handler)
	}
	reopen()
	pkg, findings := load.Load("../../docs/design/slice-4-contracts")
	if len(findings) != 0 {
		t.Fatal(findings)
	}
	seatSchema, err := load.NewCompiler(pkg).Compile("urn:agent-bus:contract:op.seat.status.response:1")
	if err != nil {
		t.Fatal(err)
	}
	validateSeatStatus := func(raw []byte) {
		t.Helper()
		var body any
		if err := json.Unmarshal(raw, &body); err != nil {
			t.Fatal(err)
		}
		if err := seatSchema.Validate(body); err != nil {
			t.Fatal(err)
		}
	}
	configure := func(id string) {
		t.Helper()
		f.ok(f.post("seat/configure", wiringOperator, "seat-"+id, map[string]any{
			"seat": id, "project": wiringProject, "role": "worker", "machine": "example-workstation",
			"backend": "terminal", "provider": "claude_code", "workspace": "/example/workspace",
		}), 200, nil)
	}
	reserve := func(id, mode, proof string) map[string]any {
		return map[string]any{"seat": id, "mode": mode, "launch_proof_sha256": wiringHash(proof)}
	}
	post := func(path, key string, body map[string]any) *testSeatResult {
		t.Helper()
		data := new(testSeatResult)
		f.ok(f.post(path, wiringOperator, key, body), 200, data)
		return data
	}
	status := func(id, bearer string) *testSeatResult {
		t.Helper()
		data := new(testSeatResult)
		w := respond(f.h, request(http.MethodGet, "/v1/seat/status?seat="+id, "", bearer))
		f.ok(w, 200, data)
		validateSeatStatus(w.Body.Bytes())
		var envelope struct{ Scope map[string]string }
		if err := json.Unmarshal(w.Body.Bytes(), &envelope); err != nil ||
			len(envelope.Scope) != 2 || envelope.Scope["seat"] != id || envelope.Scope["origin"] != testOrigin {
			t.Fatalf("seat scope = %+v, err = %v", envelope.Scope, err)
		}
		return data
	}
	generation := func() uint64 {
		t.Helper()
		var generation uint64
		if err := store.View(func(tx *storage.Tx) error {
			meta, err := tx.Meta()
			generation = meta.Generation
			if meta.FormatVersion != storage.CurrentFormat {
				t.Errorf("store format = %d", meta.FormatVersion)
			}
			return err
		}); err != nil {
			t.Fatal(err)
		}
		return generation
	}
	requireState := func(result *testSeatResult, state string, epoch uint64) {
		t.Helper()
		if result.Seat.State != state || result.Seat.Epoch != epoch {
			t.Fatalf("seat = %+v, want %s at epoch %d", result.Seat, state, epoch)
		}
	}
	code := func(want string, status int, path, bearer, key string, body map[string]any) map[string]any {
		t.Helper()
		response := f.post(path, bearer, key, body)
		f.ok(response, status, nil)
		var envelope map[string]any
		if err := json.Unmarshal(response.Body.Bytes(), &envelope); err != nil || envelope["code"] != want {
			t.Fatalf("want %s: %s (%v)", want, response.Body, err)
		}
		return envelope
	}
	report := func(path, key, id string, launch testSeatLaunch, epoch uint64, dispatch, process string) *testSeatResult {
		t.Helper()
		body := map[string]any{"seat": id, "launch_id": launch.ID, "hold_epoch": epoch}
		if dispatch != "" {
			body["dispatch"] = dispatch
		}
		if process != "" {
			body["process"] = process
		}
		if path == "session/stop" { // An operator's stop names the binding it decided on.
			body["bound_session"] = status(id, wiringOperator).Seat.Bound
		}
		return post(path, key, body)
	}
	proof := strings.Repeat("A", 43)
	configure("first")
	configure("second")
	start := reserve("first", "new", proof)
	baseGen := generation()
	requireState(status("first", wiringOperator), "vacant", 0)
	for _, test := range []struct {
		query string
		want  *contract.Refusal
	}{
		{"seat=first", invalid("header", "Idempotency-Key", "not_allowed")},
		{"seat=first&seat=second", invalid("pointer", "/seat", "duplicate_member")},
	} {
		req := request(http.MethodGet, "/v1/seat/status?"+test.query, "", wiringOperator)
		req.Header.Set("Idempotency-Key", "example-seat-status")
		assertRefusal(t, respond(f.h, req), "seat.status", test.want)
	}
	if base != "" {
		legacy := status("legacy", wiringOperator)
		requireState(legacy, "uncertain", 7)
		if legacy.Seat.Reservation == nil || legacy.Seat.Reservation.Conversation != slice4bLegacyConversation || legacy.Seat.Readiness != nil {
			t.Fatal("pre-widening reservation did not reopen with its conversation and conservative readiness")
		}
	}
	for _, query := range []string{"menu=true", "menu=true&project=bad&role=bad"} {
		menu := respond(f.h, request(http.MethodGet, "/v1/seat/status?"+query, "", wiringOperator))
		f.ok(menu, 200, nil)
		validateSeatStatus(menu.Body.Bytes())
		if strings.Contains(menu.Body.String(), `"scope"`) || !strings.Contains(menu.Body.String(), `"fallback":true`) || generation() != baseGen {
			t.Fatalf("menu scope, fallback or pure-read generation changed: %s", menu.Body)
		}
	}

	launch := post("seat/start", "owner-1", start).Launch
	var late struct{ Intent core.IntentView }
	f.ok(f.post("session/join", wiringBase, "late-join", map[string]any{
		"launch_id": launch.ID, "launch_proof": proof, "conversation_ref": launch.Conversation,
		"bearer_sha256": wiringHash("example-late-seat-session"),
	}), 200, &late)
	var wg sync.WaitGroup
	for i := range 6 {
		wg.Go(func() {
			body := reserve("first", "new", proof)
			response := f.post("seat/start", wiringOperator, fmt.Sprintf("competing-%d", i), body)
			if response.Code != 409 || !strings.Contains(response.Body.String(), `"own_reservation":false`) {
				t.Errorf("competing start = %d %s", response.Code, response.Body)
			}
		})
	}
	wg.Wait()
	reopen()
	if pending := code("busy", 409, "seat/start", wiringOperator, "owner-1", start); pending["data"].(map[string]any)["own_reservation"] != true {
		t.Fatal("pending replay lost ownership")
	}
	requireState(report("seat/report", "absent-only", "first", launch, 0, "", "absent"), "starting", 0)
	requireState(report("seat/report", "end-only", "first", launch, 0, "completed", ""), "starting", 0)
	reopen()
	seatResponse := respond(f.h, request(http.MethodGet, "/v1/seat/status?seat=first", "", wiringOperator))
	f.ok(seatResponse, http.StatusOK, nil)
	if strings.Contains(seatResponse.Body.String(), "launch_proof_sha256") || strings.Contains(seatResponse.Body.String(), "launcher") {
		t.Fatalf("seat response exposed private reservation fields: %s", seatResponse.Body)
	}
	requireState(report(releasePath, "release-first", "first", launch, 0, dispatch, "absent"), "vacant", 0)

	join := func(l testSeatLaunch, proof, via, next, key string) *core.IntentView {
		t.Helper()
		var data struct{ Intent core.IntentView }
		f.ok(f.post("session/join", via, key, map[string]any{"launch_id": l.ID, "launch_proof": proof,
			"conversation_ref": l.Conversation, "bearer_sha256": wiringHash(next)}), 200, &data)
		return &data.Intent
	}
	proofOnly, _ := contract.NewID('o')
	var challenge string
	ready := func(bearer, key, value, launch, confirmedLaunch string, nonceOK, applied bool) {
		t.Helper()
		path := "observation/report"
		if launch != "" {
			path += "?launch_id=" + launch
		}
		body := map[string]any{
			"schema_version": 1, "subject": "wake_readiness", "value": value,
			"observed_at": contract.FormatTime(clock.at), "interval_seconds": 60, "observation_id": key,
		}
		if confirmedLaunch != "" {
			raw, err := json.Marshal(body)
			if err != nil {
				t.Fatal(err)
			}
			nonce := challenge
			var confirmation string
			if key == proofOnly {
				canonical, err := contract.Canonical(raw)
				if err != nil {
					t.Fatal(err)
				}
				mac := hmac.New(sha256.New, []byte(wiringHash(proof)))
				mac.Write([]byte("observation.report:" + confirmedLaunch + ":"))
				mac.Write(canonical)
				confirmation = hex.EncodeToString(mac.Sum(nil))
			} else {
				session := status("first", bearer).Seat.Bound
				confirmation, err = core.LaunchReadinessConfirmation(wiringHash(proof), confirmedLaunch, *session, nonce, raw)
				if err != nil {
					t.Fatal(err)
				}
				if !nonceOK {
					nonce = strings.Repeat("X", 43)
				}
				path += "&launch_nonce=" + nonce
			}
			path += "&launch_confirmation=" + confirmation
		}
		var data struct{ Observation struct{ Applied bool } }
		f.ok(f.post(path, bearer, "", body), 200, &data)
		if data.Observation.Applied != applied {
			t.Fatalf("readiness applied: got %v, want %v", data.Observation.Applied, applied)
		}
	}
	// Grant the enrolled worker its ordinary observation capability.
	body, digest := f.publication(1)
	export := body["export"].(map[string]any)
	roles := export["roles"].([]governance.PolicyRole)
	roles[0].Grants = []string{"observe"}
	var plan struct {
		ProjectDigest string `json:"project_digest"`
		Roles         []struct{ Digest string }
	}
	f.ok(f.post("governance/plan", wiringOperator, "", map[string]any{"export": export}), 200, &plan)
	body["approved_digest"], digest = plan.ProjectDigest, plan.Roles[0].Digest
	f.ok(f.post("governance/publish", wiringOperator, "publish-seat-policy", body), 200, nil)
	// The admin lowers the worker limit to 1, and a restart applies it.
	settings = settingsWith(t, func(file *adminsettings.File) { file.Projects[wiringProject].RoleLimits["worker"] = 1 })
	reopen()

	next := post("seat/start", "owner-2", start).Launch
	if !seatUUIDv4.MatchString(launch.Conversation) || !seatUUIDv4.MatchString(next.Conversation) || launch.Conversation == next.Conversation {
		t.Fatalf("fresh conversations must be distinct UUIDv4 values: %s, %s", launch.Conversation, next.Conversation)
	}
	code("state_conflict", 409, "governance/acknowledge", wiringBase, "late-seat-ack", map[string]any{"intent": late.Intent.ID, "digest": f.digest})
	code("request_invalid", 400, "session/join", wiringBase, "no-proof", map[string]any{
		"launch_id": next.ID, "conversation_ref": next.Conversation, "bearer_sha256": wiringHash("example-seat-session"),
	})
	code("state_conflict", 409, "session/join", wiringBase, "wrong-proof", map[string]any{
		"launch_id": next.ID, "launch_proof": strings.Repeat("Z", 43), "conversation_ref": next.Conversation,
		"bearer_sha256": wiringHash("example-seat-session"),
	})
	intent := join(next, proof, wiringBase, "example-seat-session", "seat-join")
	var polled struct{ Intent core.IntentView }
	f.ok(f.post("session/join", wiringBase, "seat-poll", map[string]any{"launch_id": next.ID, "launch_proof": proof,
		"from_intent": intent.ID, "conversation_ref": next.Conversation, "bearer_sha256": wiringHash("example-seat-session")}), 200, &polled)
	if polled.Intent.ID != intent.ID {
		t.Fatalf("poll replaced launch intent %q with %q", intent.ID, polled.Intent.ID)
	}
	f.ok(f.post("governance/acknowledge", wiringBase, "seat-ack", map[string]any{"intent": intent.ID, "digest": digest}), 200, nil)
	reopen()
	bound := status("first", "example-seat-session")
	requireState(bound, "starting", 0)
	if bound.Seat.Bound == nil || bound.Seat.Readiness != nil {
		t.Fatalf("mint did not bind without readiness: %+v", bound.Seat)
	}
	minted := f.readinessChallenge(next, proof, "example-seat-session", "challenge-minted", "current")
	if again := f.readinessChallenge(next, proof, "example-seat-session", "challenge-still-minted", "current"); again != minted {
		t.Fatal("reading the challenge rotated it")
	}
	freshChallenge := f.readinessChallenge(next, proof, "example-seat-session", "challenge-fresh", "fresh")
	if freshChallenge == minted {
		t.Fatal("fresh confirmation did not rotate the binding challenge")
	}
	if replayed := f.readinessChallenge(next, proof, "example-seat-session", "challenge-fresh", "fresh"); replayed != freshChallenge {
		t.Fatal("retrying a fresh confirmation rotated again")
	}
	containsChallenge := func(body string) bool {
		return strings.Contains(body, freshChallenge) || strings.Contains(body, minted) ||
			strings.Contains(body, "readiness_challenge")
	}
	seatStatus := respond(f.h, request(http.MethodGet, "/v1/seat/status?seat=first", "", "example-seat-session"))
	f.ok(seatStatus, http.StatusOK, nil)
	if containsChallenge(seatStatus.Body.String()) {
		t.Fatal("seat status exposed the readiness challenge")
	}
	if !containsChallenge(seatStatus.Body.String() + freshChallenge) {
		t.Fatal("seat status scan missed the planted readiness challenge")
	}
	if base != "" {
		// The candidate can reopen the new private reservation. The base strict
		// reader must refuse the same widened store before opening a listener.
		attachMust(t, store.Close())
		checkSlice4bRollback(t, base, root)
		store, err = storage.Open(root, Families(), storage.Options{Clock: clock})
		attachMust(t, err)
		reopen()
		if got := f.readinessChallenge(next, proof, "example-seat-session", "challenge-restored", "current"); got != freshChallenge {
			t.Fatal("candidate reopen lost the rotated readiness challenge")
		}
		code("busy", 409, "seat/start", wiringOperator, "owner-2", start)
	}
	challenge = minted
	staleChallenge, _ := contract.NewID('o')
	ready("example-seat-session", staleChallenge, "ready", next.ID, next.ID, true, false)
	challenge = freshChallenge
	code("busy", 409, "seat/start", wiringOperator, "owner-2", start)
	unconfirmed, _ := contract.NewID('o')
	ready("example-seat-session", unconfirmed, "ready", next.ID, "", true, false)
	ready("example-seat-session", proofOnly, "ready", next.ID, next.ID, true, false)
	code("busy", 409, "seat/start", wiringOperator, "owner-2", start)
	wrongNonce, _ := contract.NewID('o')
	ready("example-seat-session", wrongNonce, "ready", next.ID, next.ID, false, false)
	wrongConfirmation, _ := contract.NewID('o')
	ready("example-seat-session", wrongConfirmation, "ready", next.ID, launch.ID, true, false)
	code("busy", 409, "seat/start", wiringOperator, "owner-2", start)
	firstObservation, _ := contract.NewID('o')
	for range 4 {
		wg.Go(func() {
			w := f.post("seat/start", wiringOperator, "owner-2", reserve("first", "new", proof))
			busy := w.Code == 409 && strings.Contains(w.Body.String(), `"own_reservation":true`)
			settled := w.Code == 200 && strings.Contains(w.Body.String(), `"replayed":true`)
			if !busy && !settled {
				t.Errorf("replay racing settlement = %d %s", w.Code, w.Body)
			}
		})
	}
	ready("example-seat-session", firstObservation, "ready", next.ID, next.ID, true, true)
	wg.Wait()
	requireState(status("first", "example-seat-session"), "ready", 0)
	requireState(report("seat/report", "repeat-ready", "first", next, 0, "completed", "alive"), "ready", 0)
	reopen()
	replayed := code("state_conflict", 409, "seat/start", wiringOperator, "owner-1", start)
	if replayed["replayed"] != true || replayed["data"].(map[string]any)["current"].(map[string]any)["state"] != "ready" ||
		replayed["data"].(map[string]any)["launch"].(map[string]any)["launch_id"] != launch.ID {
		t.Fatalf("wrong historical refusal: %#v", replayed)
	}
	ok := code("ok", 200, "seat/start", wiringOperator, "owner-2", start)
	if ok["replayed"] != true || ok["data"].(map[string]any)["seat"].(map[string]any)["state"] != "starting" {
		t.Fatalf("wrong historical success: %#v", ok)
	}
	probe := func(at time.Time, epoch uint64) map[string]any {
		request := reserve("first", "new", proof)
		request["probe"] = map[string]any{"launch_id": next.ID, "hold_epoch": epoch, "outcome": "alive", "observed_at": contract.FormatTime(at)}
		return request
	}
	if releasePath == "seat/report" && base == "" {
		t.Run("unreadable-readiness", func(t *testing.T) {
			f.h.app.Membership.SetReadiness(unreadableSeatReadiness{})
			defer f.h.app.Membership.SetReadiness(f.h.app.Status)
			before := generation()
			// A fresh live probe must still fail closed when readiness is unreadable.
			code("could_not_check", 503, "seat/start", wiringOperator, "probe-unreadable", probe(clock.at, 0))
			t.Run("cli", func(t *testing.T) {
				dir := physicalTempDir(t)
				for _, name := range []string{"HOME", "USERPROFILE", "XDG_CONFIG_HOME", "XDG_STATE_HOME", "LOCALAPPDATA", "APPDATA"} {
					t.Setenv(name, dir)
				}
				local, err := cli.DefaultLocal()
				attachMust(t, err)
				fixture := &attachAcceptance{wiringFixture: f}
				fixture.t = t
				if !fixture.startClient(dir, local) {
					t.Skip("loopback unavailable for the real CLI TLS client")
				}
				fixture.storeSeed["operator"] = map[string]any{"id": nil, "bearer": wiringOperator}
				fixture.seedPending()
				var out bytes.Buffer
				// The seat's conversation has joined, so --new would be refused before
				// the readiness read. A resume reaches it.
				exit := cli.Main([]string{"start", "--seat", "first", "--resume", "--json"}, nil, &out, io.Discard)
				var got struct{ Code, Operation string }
				if json.Unmarshal(out.Bytes(), &got) != nil || exit != 3 || got.Code != "could_not_check" || got.Operation != "seat.start" {
					t.Fatalf("start with unreadable readiness exited %d: %s", exit, &out)
				}
				requests := requestWindow(fixture, 0)
				if len(requests) != 2 || requests[1].path != "/v1/seat/start" || requests[1].key == "" {
					t.Fatal("CLI did not submit a keyed seat.start after the status read")
				}
			})
			response := respond(f.h, request(http.MethodGet, "/v1/seat/status?seat=first", "", wiringOperator))
			var envelope struct{ Data testSeatResult }
			if response.Code != http.StatusOK || json.Unmarshal(response.Body.Bytes(), &envelope) != nil {
				t.Fatalf("seat status with unreadable readiness = %d %s", response.Code, response.Body)
			}
			view := envelope.Data
			if view.Seat.Readiness != nil || view.Seat.Reservation == nil || view.Seat.Reservation.ID != next.ID || generation() != before {
				t.Fatalf("unreadable readiness changed the seat or hid its launch: %+v", view.Seat)
			}
		})
	}
	code("unchanged", 200, "seat/start", wiringOperator, "probe-current", probe(clock.at, 0))
	t.Run("unchanged-replay-includes-current", func(t *testing.T) {
		replay := code("unchanged", 200, "seat/start", wiringOperator, "probe-current", probe(clock.at, 0))
		data := replay["data"].(map[string]any)
		if replay["replayed"] != true || data["current"] == nil || len(replay["warnings"].([]any)) != 0 {
			t.Fatalf("immediate replay did not include the same current view without a warning: %#v", replay)
		}
	})
	code("unchanged", 200, "seat/start", wiringOperator, "probe-five", probe(clock.at.Add(-5*time.Second), 0))
	code("could_not_check", 503, "seat/start", wiringOperator, "probe-stale", probe(clock.at.Add(-5*time.Second-time.Millisecond), 0))
	code("could_not_check", 503, "seat/start", wiringOperator, "probe-future", probe(clock.at.Add(time.Millisecond), 0))
	code("could_not_check", 503, "seat/start", wiringOperator, "probe-epoch", probe(clock.at, 1))
	// The observer reported a 60-second cadence. A live lease and a fresh
	// process probe cannot extend readiness past the policy's 10-second cadence.
	clock.at = clock.at.Truncate(time.Millisecond).Add(30*time.Second - time.Millisecond)
	beforeExpiry := clock.at
	code("unchanged", 200, "seat/start", wiringOperator, "readiness-before-expiry", probe(beforeExpiry, 0))
	clock.at = clock.at.Add(time.Millisecond)
	code("could_not_check", 503, "seat/start", wiringOperator, "readiness-expired", probe(clock.at, 0))
	clock.at = clock.at.Add(time.Millisecond)
	negativeObservation, _ := contract.NewID('o')
	ready("example-seat-session", negativeObservation, "not_ready", "", "", true, true)
	code("channel_not_ready", 409, "seat/start", wiringOperator, "probe-negative", probe(clock.at, 0))
	t.Run("unchanged-replay-after-negative-readiness", func(t *testing.T) {
		replay := code("unchanged", 200, "seat/start", wiringOperator, "readiness-before-expiry", probe(beforeExpiry, 0))
		data := replay["data"].(map[string]any)
		seat := data["seat"].(map[string]any)
		current, _ := data["current"].(map[string]any)
		readiness, _ := current["readiness"].(map[string]any)
		warnings := replay["warnings"].([]any)
		if replay["replayed"] != true || seat["readiness"].(map[string]any)["value"] != "ready" ||
			current["state"] != "ready" || current["hold_epoch"] != seat["hold_epoch"] || readiness["value"] != "not_ready" ||
			current["reservation"].(map[string]any)["launch_id"] != next.ID || len(warnings) != 1 || warnings[0].(map[string]any)["code"] != "seat_state_changed" {
			t.Fatalf("replay lost the historical readiness, current readiness or change warning: %#v", replay)
		}
	})
	clock.at = clock.at.Add(time.Millisecond)
	renewedObservation, _ := contract.NewID('o')
	ready("example-seat-session", renewedObservation, "ready", next.ID, next.ID, true, true)

	requireState(post("seat/pause", "hold", map[string]any{"seat": "first"}), "paused", 1)
	requireState(post("seat/pause", "hold", map[string]any{"seat": "first"}), "paused", 1)
	changed := code("unchanged", 200, "seat/start", wiringOperator, "readiness-before-expiry", probe(beforeExpiry, 0))
	if changed["data"].(map[string]any)["current"].(map[string]any)["state"] != "paused" {
		t.Fatalf("unchanged replay lost the changed current view: %#v", changed)
	}
	code("state_conflict", 409, "session/stop", wiringOperator, "stale-stop", map[string]any{
		"seat": "first", "launch_id": next.ID, "hold_epoch": 0, "dispatch": "completed", "process": "absent",
	})
	requireState(status("first", "example-seat-session"), "paused", 1)
	if err := store.View(func(tx *storage.Tx) error {
		page, err := tx.InspectRecords("status/observations", "", 10)
		for _, rec := range page.Items {
			if rec.ID == "seat:first/seat_report" && rec.LastChange.Name == "session.stop" {
				return nil
			}
		}
		t.Error("stale stop observation was not saved")
		return err
	}); err != nil {
		t.Fatal(err)
	}
	requireState(report("session/stop", "stop-bound", "first", next, 1, "completed", "absent"), "vacant", 1)
	requireState(post("seat/pause", "release", map[string]any{"seat": "first", "release": true}), "vacant", 2)
	code("choice_required", 409, "seat/start", wiringOperator, "capacity-new", reserve("second", "new", proof))
	resume := reserve("first", "resume", proof)
	resumed := post("seat/start", "resume-owner", resume).Launch
	if resumed.ID == next.ID || resumed.Conversation != next.Conversation {
		t.Fatalf("resume identity: %+v, previous %+v", resumed, next)
	}
	if requireResumeApproval {
		body, _ := f.publication(2)
		export := body["export"].(map[string]any)
		roles := export["roles"].([]governance.PolicyRole)
		roles[0].Grants, roles[0].NeedsApproval = []string{"observe"}, true
		f.ok(f.post("governance/plan", wiringOperator, "", map[string]any{"export": export}), 200, &plan)
		body["approved_digest"], digest = plan.ProjectDigest, plan.Roles[0].Digest
		f.ok(f.post("governance/publish", wiringOperator, "require-approval", body), 200, nil)
		intent := join(resumed, proof, "example-seat-session", "example-revived-session", "seat-rejoin")
		if intent.State != "awaiting_approval" {
			t.Fatalf("resume skipped approval: %+v", intent)
		}
		ack := map[string]any{"intent": intent.ID, "digest": digest}
		code("choice_required", 409, "governance/acknowledge", wiringBase, "unapproved-ack", ack)
		code("busy", 409, "seat/start", wiringOperator, "resume-owner", resume)
		f.ok(f.post("project/configure", wiringOperator, "approve-resume", map[string]any{
			"action": "approve_intent", "project": wiringProject, "role": "worker", "intent": intent.ID,
		}), 200, nil)
		f.ok(f.post("governance/acknowledge", wiringBase, "approved-ack", ack), 200, nil)
	}
	join(resumed, proof, "example-seat-session", "example-revived-session", "finish-rejoin")
	reopen()
	revivalChallenge := f.readinessChallenge(resumed, proof, "example-revived-session", "challenge-revived", "current")
	if revivalChallenge == challenge {
		t.Fatal("revival kept the previous challenge")
	}
	challenge = revivalChallenge
	revived := status("first", "example-revived-session")
	if revived.Seat.Bound == nil || *revived.Seat.Bound != *bound.Seat.Bound || revived.Seat.Readiness != nil {
		t.Fatalf("revival did not clear the previous readiness: %+v", revived.Seat)
	}
	code("busy", 409, "seat/start", wiringOperator, "resume-owner", resume)
	requireState(post("seat/pause", "hold-revival", map[string]any{"seat": "first"}), "starting", 3)
	secondObservation, _ := contract.NewID('o')
	bareObservation, _ := contract.NewID('o')
	ready("example-revived-session", bareObservation, "ready", "", "", true, false)
	unconfirmedRevival, _ := contract.NewID('o')
	ready("example-revived-session", unconfirmedRevival, "ready", resumed.ID, "", true, false)
	oldLaunchObservation, _ := contract.NewID('o')
	ready("example-revived-session", oldLaunchObservation, "ready", next.ID, next.ID, true, false)
	reopen()
	ownerReplay := f.post("seat/start", wiringOperator, "resume-owner", resume)
	f.ok(ownerReplay, 409, nil)
	if ownerReplay.Header().Get("Retry-After") != "30" || !strings.Contains(ownerReplay.Body.String(), `"own_reservation":true`) {
		t.Fatalf("pending replay lost hint or ownership: %s", ownerReplay.Body)
	}
	if err := store.View(func(tx *storage.Tx) error {
		receipts, err := tx.Receipts("seat.start")
		for _, receipt := range receipts {
			if receipt.State != storage.ReceiptPending {
				continue
			}
			var prior testSeatResult
			if err := json.Unmarshal(receipt.Data, &prior); err != nil {
				return err
			}
			if prior.Launch.ID == resumed.ID && prior.Seat.Epoch == 2 {
				return nil
			}
		}
		t.Error("pending receipt lost the original reservation epoch")
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if dispatch == "abandoned" {
		clock.at = clock.at.Add(30 * time.Second)
		code("operator_stopped", 409, "seat/start", wiringOperator, "overdue-held", resume)
	}
	ready("example-revived-session", secondObservation, "ready", resumed.ID, resumed.ID, true, true)
	if dispatch == "abandoned" {
		reopen()
		uncertain := status("first", "example-revived-session")
		requireState(uncertain, "uncertain", 3)
		if uncertain.Seat.Bound == nil || *uncertain.Seat.Bound != *bound.Seat.Bound ||
			uncertain.Seat.Reservation == nil || uncertain.Seat.Reservation.ID != resumed.ID {
			t.Fatalf("uncertain reopen lost the binding: %+v", uncertain.Seat)
		}
		code("busy", 409, "seat/start", wiringOperator, "resume-owner", resume)
		requireState(report("seat/report", "recover-overdue", "first", resumed, 3, "completed", "alive"), "paused", 3)
	}
	requireState(status("first", "example-revived-session"), "paused", 3)
	repeat, _ := contract.NewID('o')
	ready("example-revived-session", repeat, "ready", resumed.ID, resumed.ID, true, false)
	clock.at = clock.at.Add(time.Millisecond)
	newer, _ := contract.NewID('o')
	ready("example-revived-session", newer, "ready", resumed.ID, resumed.ID, true, true)
	requireState(report("seat/report", "repeat-paused", "first", resumed, 3, "completed", "alive"), "paused", 3)
	requireState(post("seat/pause", "release-for-lease", map[string]any{"seat": "first", "release": true}), "ready", 4)
	afterRelease := code("ok", 200, "seat/start", wiringOperator, "resume-owner", resume)
	current := afterRelease["data"].(map[string]any)["current"].(map[string]any)
	if afterRelease["replayed"] != true || current["state"] != "ready" || current["hold_epoch"] != float64(4) {
		t.Fatalf("settled replay after release lost the current seat: %#v", afterRelease)
	}
	var lease struct{ Sessions []core.SessionView }
	ordinary := respond(f.h, request(http.MethodGet, "/v1/session/status?project="+wiringProject+"&session="+*bound.Seat.Bound, "", wiringOperator))
	f.ok(ordinary, 200, &lease)
	if !strings.Contains(ordinary.Body.String(), `"scope":{"origin":"`+testOrigin+`","project":"`+wiringProject+`"}`) {
		t.Fatalf("ordinary GET scope changed: %s", ordinary.Body)
	}
	if len(lease.Sessions) != 1 {
		t.Fatalf("expected the bound session, got %+v", lease.Sessions)
	}
	clock.at, err = contract.ParseTime(lease.Sessions[0].LeaseDeadline)
	if err != nil {
		t.Fatal(err)
	}
	if view := status("first", wiringOperator).Seat.Readiness; view == nil || !view.Fresh || view.Value == nil || *view.Value != "ready" {
		t.Fatalf("positive readiness must still be fresh at lease expiry: %+v", view)
	}
	atExpiry := reserve("first", "resume", proof)
	atExpiry["probe"] = map[string]any{"launch_id": resumed.ID, "hold_epoch": 4, "outcome": "alive", "observed_at": contract.FormatTime(clock.at)}
	code("could_not_check", 503, "seat/start", wiringOperator, "probe-at-expiry", atExpiry)
	// Past the away hold the session is gone (D109). The pure read is refused,
	// and its admission commits the lapse and the hold's end in one write.
	clock.at = clock.at.Add(membership.AwayHold)
	beforeExpired := generation()
	expired := respond(f.h, request(http.MethodGet, "/v1/seat/status?seat=first", "", "example-revived-session"))
	f.ok(expired, 401, nil)
	if !strings.Contains(expired.Body.String(), `"code":"session_expired"`) || generation() != beforeExpired+1 {
		t.Fatalf("expired pure read = %s", expired.Body)
	}

	code("session_expired", 401, "session/refresh", "example-revived-session", "expire-for-reconnect", map[string]any{})

	// A restart still carries the original MCP argv. The old launch proof
	// is refused, with a scoped hint to take the ordinary continuity path.
	reconnectBody := map[string]any{
		"conversation_ref": resumed.Conversation, "launch_id": resumed.ID, "launch_proof": proof,
		"bearer_sha256": wiringHash("example-reconnected-session"),
		"project":       wiringProject, "role": "worker",
	}
	reconnect := code("state_conflict", 409, "session/join", "example-revived-session", "expired-launch", reconnectBody)
	hint, _ := reconnect["data"].(map[string]any)
	hintedLaunch, _ := hint["launch"].(map[string]any)
	if hintedLaunch["launch_id"] != resumed.ID || hintedLaunch["conversation_ref"] != resumed.Conversation {
		t.Fatalf("expired launch did not direct the bound session to ordinary continuity: %v", hint)
	}
	reconnectBody["launch_proof"] = strings.Repeat("X", 43)
	wrong := code("state_conflict", 409, "session/join", "example-revived-session", "expired-wrong-proof", reconnectBody)
	if wrong["data"] != nil {
		t.Fatalf("wrong proof received a reconnect hint: %v", wrong["data"])
	}
	code("state_conflict", 409, "session/join", "example-revived-session", "unmapped-reconnect", map[string]any{
		"conversation_ref": resumed.Conversation, "bearer_sha256": wiringHash("example-reconnected-session"),
		"project": wiringProject, "role": "worker", "workspace_ref": "example-unmapped-workspace-ref",
	})
	if retired {
		// Retirement by rule, inside the resume window: the same restart gets
		// the same hint, and the ordinary rejoin below resumes the session.
		var gone struct{ Sessions []core.SessionView }
		f.ok(respond(f.h, request(http.MethodGet, "/v1/session/status?project="+wiringProject+"&session="+*bound.Seat.Bound, "", wiringOperator)), 200, &gone)
		if len(gone.Sessions) != 1 || gone.Sessions[0].State != "gone" || gone.Sessions[0].RetireDeadline == nil {
			t.Fatalf("expected the gone session, got %+v", gone.Sessions)
		}
		clock.at, err = contract.ParseTime(*gone.Sessions[0].RetireDeadline)
		attachMust(t, err)
		reconnectBody["launch_proof"] = proof
		hint, _ := code("state_conflict", 409, "session/join", "example-revived-session", "retired-launch", reconnectBody)["data"].(map[string]any)
		if hintedLaunch, _ := hint["launch"].(map[string]any); hintedLaunch["launch_id"] != resumed.ID || hintedLaunch["conversation_ref"] != resumed.Conversation {
			t.Fatalf("a resumable retired session got no hint to ordinary continuity: %v", hint)
		}
	}
	t.Run("ordinary-attach-rejoin", func(t *testing.T) {
		dir := physicalTempDir(t)
		t.Chdir(physicalTempDir(t)) // The fixture's mapped workspace belongs to a different clone.
		configDir := filepath.Join(dir, "config")
		clientFixture := &attachAcceptance{wiringFixture: f, changed: make(chan struct{}, 1)}
		clientFixture.t = t
		if !clientFixture.startClient(dir, cli.NewLocal(configDir, filepath.Join(dir, "state"))) {
			t.Skip("loopback listen unavailable for the real CLI TLS client")
		}
		clientFixture.storeSeed["sessions"] = []map[string]string{{
			"conversation_ref": resumed.Conversation, "session": *bound.Seat.Bound, "seat": "first",
			"project": wiringProject, "role": "worker", "bearer": "example-revived-session",
		}}
		clientFixture.seedPending()
		ctx, err := clientFixture.client.BindSession(t.Context(), resumed.Conversation, *bound.Seat.Bound)
		attachMust(t, err)
		reply, err := clientFixture.client.AttachRejoin(ctx, resumed.Conversation)
		attachMust(t, err)
		var reconnected struct{ Session core.SessionView }
		if reply.Code != contract.CodeOK || json.Unmarshal(reply.Data, &reconnected) != nil || reconnected.Session.ID != *bound.Seat.Bound ||
			reconnected.Session.Seat == nil || *reconnected.Session.Seat != "first" {
			t.Fatalf("ordinary AttachRejoin returned %s with session %+v", reply.Code, reconnected.Session)
		}
		if requests := requestWindow(clientFixture, 0); len(requests) != 1 || requests[0].body.WorkspaceRef != nil {
			t.Fatal("ordinary seated AttachRejoin sent a workspace reference")
		}
		launchDir := filepath.Join(configDir, "launches", resumed.ID)
		attachMust(t, platform.CreateOwnerOnlyDir(filepath.Dir(launchDir)))
		attachMust(t, platform.CreateOwnerOnlyDir(launchDir))
		attachMust(t, platform.WriteAtomic(filepath.Join(launchDir, "proof"), []byte(proof), 0600))
		ctx, err = clientFixture.client.BindSession(t.Context(), resumed.Conversation, *bound.Seat.Bound)
		attachMust(t, err)
		key, err := cli.GenerateSecret()
		attachMust(t, err)
		reply, err = clientFixture.client.LaunchChannelConfirmation(ctx, resumed.Conversation, resumed.ID, key, false)
		attachMust(t, err)
		var confirmation struct {
			Challenge string `json:"readiness_challenge"`
		}
		if reply.Code != contract.CodeOK || json.Unmarshal(reply.Data, &confirmation) != nil ||
			len(confirmation.Challenge) != 43 || confirmation.Challenge == challenge {
			t.Fatalf("ordinary revival on the same launch did not return a rotated challenge, code %s", reply.Code)
		}
	})
}

func TestSeatStartSkipsReservationWhenWorkspaceApprovedAfterRead(t *testing.T) {
	f := newWiringFixture(t)
	config := map[string]any{"seat": "first", "project": wiringProject, "role": "worker", "machine": "example-workstation",
		"backend": "terminal", "provider": "claude_code"}
	f.ok(f.post("seat/configure", wiringOperator, "seat-unset-workspace", config), 200, nil)
	status := func() *httptest.ResponseRecorder {
		return respond(f.h, request(http.MethodGet, "/v1/seat/status?seat=first", "", wiringOperator))
	}
	if view := status(); view.Code != 200 || !strings.Contains(view.Body.String(), `"workspace":null`) {
		t.Fatalf("expected an unset workspace in the CLI's initial read: %s", view.Body)
	}
	config["workspace"] = "/example/workspace"
	f.ok(f.post("seat/configure", wiringOperator, "seat-approve-workspace", config), 200, nil)
	start := map[string]any{"schema_version": 1, "seat": "first", "mode": "new", "launch_proof_sha256": wiringHash("example-proof")}
	body, err := json.Marshal(start)
	attachMust(t, err)
	guarded := func() *httptest.ResponseRecorder {
		r := request(http.MethodPost, "/v1/seat/start", string(body), wiringOperator)
		r.Header.Set("Idempotency-Key", "example-wiring-start-after-approval")
		r.Header.Set("Agent-Bus-Seat-Start-Check-Only", "true")
		return respond(f.h, r)
	}
	response := guarded()
	if response.Code != 409 || !strings.Contains(response.Body.String(), `"code":"choice_required"`) ||
		!strings.Contains(response.Body.String(), `"command":"agent-bus start --seat first --new"`) {
		t.Fatalf("start that skipped preflight returned %d %s", response.Code, response.Body)
	}
	var view testSeatResult
	f.ok(status(), 200, &view)
	if view.Seat.State != "vacant" || view.Seat.Reservation != nil {
		t.Fatalf("start without preflight reserved the seat: %+v", view.Seat)
	}
	f.ok(f.post("seat/start", wiringOperator, "start-after-approval", start), 200, &view)
	if view.Seat.State != "starting" || view.Seat.Reservation == nil {
		t.Fatalf("checked start with the same key did not reserve: %+v", view.Seat)
	}
	if replay := guarded(); replay.Code != 409 || !strings.Contains(replay.Body.String(), `"own_reservation":true`) {
		t.Fatalf("adding the guard hid the original receipt: %d %s", replay.Code, replay.Body)
	}
}

func TestSeatFreshJoinUsesReservedWorkspaceAndCurrentApproval(t *testing.T) {
	f := newWiringFixture(t)
	const seat = "example-seat"
	configure := map[string]any{
		"seat": seat, "project": wiringProject, "role": "worker", "machine": "example-workstation",
		"backend": "terminal", "provider": "claude_code",
	}
	for _, tc := range []struct {
		key, workspace, code string
		status               int
	}{
		{"create", "", "ok", 200},
		{"first-workspace", "/example/seat", "ok", 200},
		{"identical", "/example/seat", "unchanged", 200},
		{"other-workspace", "/example/other", "state_conflict", 409},
	} {
		if tc.workspace != "" {
			configure["workspace"] = tc.workspace
		}
		w := f.post("seat/configure", wiringOperator, "configure-"+tc.key, configure)
		f.ok(w, tc.status, nil)
		if !strings.Contains(w.Body.String(), `"code":"`+tc.code+`"`) {
			t.Fatalf("configure %s: %s", tc.key, w.Body)
		}
	}
	proof := strings.Repeat("A", 43)
	var started testSeatResult
	f.ok(f.post("seat/start", wiringOperator, "fresh-owner", map[string]any{
		"seat": seat, "mode": "new", "launch_proof_sha256": wiringHash(proof),
	}), 200, &started)
	configure["workspace"], configure["remove"] = "/example/seat", true
	f.ok(f.post("seat/configure", wiringOperator, "remove-occupied", configure), 409, nil)

	publication, _ := f.publication(1)
	export := publication["export"].(map[string]any)
	export["roles"].([]governance.PolicyRole)[0].NeedsApproval = true
	var plan struct {
		ProjectDigest string `json:"project_digest"`
		Roles         []struct{ Digest string }
	}
	f.ok(f.post("governance/plan", wiringOperator, "", map[string]any{"export": export}), 200, &plan)
	publication["approved_digest"] = plan.ProjectDigest
	f.ok(f.post("governance/publish", wiringOperator, "new-role-approval", publication), 200, nil)
	t.Run("approval start offers a runnable join", func(t *testing.T) {
		seat := "approval-choice-seat"
		f.ok(f.post("seat/configure", wiringOperator, "configure-approval-choice", map[string]any{
			"seat": seat, "project": wiringProject, "role": "worker", "machine": "example-workstation",
			"backend": "terminal", "provider": "claude_code", "workspace": "/example/seat",
		}), 200, nil)
		var choice struct{ Choices []struct{ Command string } }
		w := f.post("seat/start", wiringOperator, "approval-choice", map[string]any{
			"seat": seat, "mode": "new", "launch_proof_sha256": wiringHash(proof),
		})
		f.ok(w, http.StatusConflict, &choice)
		if !strings.Contains(w.Body.String(), `"code":"choice_required"`) || len(choice.Choices) != 2 {
			t.Fatalf("approval start offered %s", w.Body)
		}
		argv := strings.Fields(choice.Choices[0].Command)
		if len(argv) == 0 || argv[0] != "agent-bus" {
			t.Fatalf("unexpected join command %q", choice.Choices[0].Command)
		}
		req, err := cli.ToolRequest(argv[1:], nil) // Uses the same parser as the CLI.
		if err != nil || req.Operation != "session.join" {
			t.Fatalf("offered join did not parse: %q (%v)", choice.Choices[0].Command, err)
		}
		var join struct {
			Project, Role string
			Conversation  string `json:"conversation_ref"`
		}
		attachMust(t, json.Unmarshal(req.Body, &join))
		if join.Project != wiringProject || join.Role != "worker" || !seatUUIDv4.MatchString(join.Conversation) || join.Conversation != req.Conversation {
			t.Fatalf("offered join must include the expected scope and a UUIDv4 conversation: %+v", join)
		}
	})
	join := map[string]any{
		"conversation_ref": started.Launch.Conversation, "launch_id": started.Launch.ID,
		"launch_proof": proof, "bearer_sha256": wiringHash("example-fresh-seat-join"),
	}
	var first, poll struct {
		Intent  core.IntentView
		Choices []struct{ Approver string }
		Session *core.SessionView
	}
	f.ok(f.post("session/join", wiringBase, "reserved-join", join), 200, &first)
	join["from_intent"] = first.Intent.ID
	f.ok(f.post("session/join", wiringBase, "reserved-poll", join), 200, &poll)
	wantScope := core.IntentScope{Project: wiringProject, Role: "worker"}
	if first.Intent.State != "awaiting_approval" || first.Intent.Scope == nil || *first.Intent.Scope != wantScope ||
		poll.Intent.ID != first.Intent.ID || poll.Intent.State != first.Intent.State || first.Session != nil || poll.Session != nil ||
		len(first.Choices) != 2 || first.Choices[0].Approver != "operator" || first.Choices[1].Approver != "agent" {
		t.Fatalf("reserved join and poll must offer one operator approval without minting: %+v, %+v", first, poll)
	}
	ack := map[string]any{"intent": first.Intent.ID, "digest": plan.Roles[0].Digest}
	f.ok(f.post("governance/acknowledge", wiringBase, "fresh-seat-ack-unapproved", ack), 409, nil)
	f.ok(f.post("project/configure", wiringOperator, "approve-fresh-seat", map[string]any{
		"action": "approve_intent", "project": wiringProject, "role": "worker", "intent": first.Intent.ID,
	}), 200, nil)
	for range 2 {
		response := f.post("governance/acknowledge", wiringBase, "fresh-seat-ack-approved", ack)
		f.ok(response, 200, nil)
		if !strings.Contains(response.Body.String(), `"warnings":[]`) {
			t.Fatalf("seated mint and its replay must expose readiness through seat status: %s", response.Body)
		}
	}
}

func TestSeatHoldBetweenRosterAndAssignment(t *testing.T) {
	f := newWiringFixture(t)
	var logs bytes.Buffer
	f.h.app.Logger = serverLogger(&logs, f.h.clock)
	f.h.app.Logger.SetOperations(logOperations(f.h.app.Ops))
	publication, _ := f.publication(1)
	export := publication["export"].(map[string]any)
	roles := export["roles"].([]governance.PolicyRole)
	roles[0].Grants = []string{"observe", "work", "reconcile"}
	lead := governance.PolicyRole{Role: "lead", Instructions: "Assign the work.", Grants: []string{"roster", "assign"}}
	export["roles"] = append(roles, lead)
	var plan struct {
		Digest string `json:"project_digest"`
		Roles  []struct{ Role, Digest string }
	}
	f.ok(f.post("governance/plan", wiringOperator, "", map[string]any{"export": export}), 200, &plan)
	publication["approved_digest"] = plan.Digest
	f.ok(f.post("governance/publish", wiringOperator, "seat-assignment-policy", publication), 200, nil)
	digests := make(map[string]string)
	for _, role := range plan.Roles {
		digests[role.Role] = role.Digest
	}

	const leadBearer = "example-seat-assignment-lead"
	var pending struct{ Intent core.IntentView }
	f.ok(f.post("session/join", wiringBase, "seat-assignment-lead-join", map[string]any{
		"project": wiringProject, "role": "lead", "conversation_ref": leadBearer,
		"workspace_ref": "example-seat-assignment-workspace", "bearer_sha256": wiringHash(leadBearer),
	}), 200, &pending)
	f.digest = digests["lead"]
	f.mint(pending.Intent, leadBearer)

	const seat, workerBearer = "example-seat", "example-seat-assignment-worker"
	proof := strings.Repeat("p", 43)
	f.ok(f.post("seat/configure", wiringOperator, "seat-assignment-configure", map[string]any{
		"seat": seat, "project": wiringProject, "role": "worker", "machine": "example-workstation",
		"backend": "terminal", "provider": "claude_code", "workspace": "/example/seat-workspace",
	}), 200, nil)
	start := func() map[string]any {
		return map[string]any{"seat": seat, "mode": "new", "launch_proof_sha256": wiringHash(proof)}
	}
	var reservation testSeatResult
	f.ok(f.post("seat/start", wiringOperator, "seat-assignment-start", start()), 200, &reservation)
	launch := reservation.Launch
	f.ok(f.post("session/join", wiringBase, "seat-assignment-worker-join", map[string]any{
		"launch_id": launch.ID, "launch_proof": proof, "conversation_ref": launch.Conversation,
		"bearer_sha256": wiringHash(workerBearer),
	}), 200, &pending)
	f.digest = digests["worker"]
	worker := f.mint(pending.Intent, workerBearer)
	observation := func(nonce string) (string, map[string]any) {
		t.Helper()
		id, err := contract.NewID('o')
		if err != nil {
			t.Fatal(err)
		}
		body := map[string]any{"schema_version": 1, "observation_id": id, "subject": "wake_readiness",
			"value": "ready", "observed_at": contract.FormatTime(f.h.clock.Now()), "interval_seconds": 10}
		raw, err := json.Marshal(body)
		if err != nil {
			t.Fatal(err)
		}
		mac, err := core.LaunchReadinessConfirmation(wiringHash(proof), launch.ID, worker, nonce, raw)
		if err != nil {
			t.Fatal(err)
		}
		return "observation/report?launch_id=" + launch.ID + "&launch_nonce=" + nonce + "&launch_confirmation=" + mac, body
	}
	path, body := observation(strings.Repeat("n", 43))
	var rejected struct{ Observation struct{ Applied bool } }
	f.ok(f.post(path, workerBearer, "", body), 200, &rejected)
	pendingStart := f.post("seat/start", wiringOperator, "seat-assignment-start", start())
	if rejected.Observation.Applied || pendingStart.Code != http.StatusConflict ||
		!strings.Contains(pendingStart.Body.String(), `"code":"busy"`) ||
		!strings.Contains(pendingStart.Body.String(), `"own_reservation":true`) {
		t.Fatal("a valid MAC over a fixed nonce settled the owner receipt")
	}
	challenge := f.readinessChallenge(launch, proof, workerBearer, "seat-assignment-challenge", "current")
	path, body = observation(challenge)
	ready := f.post(path, workerBearer, "", body)
	f.ok(ready, 200, nil)
	assertPrivate := func(response *httptest.ResponseRecorder, want int, where string) {
		t.Helper()
		if response.Code != want || strings.Contains(response.Body.String(), challenge) ||
			strings.Contains(response.Body.String(), "readiness_challenge") {
			t.Errorf("%s returned HTTP %d or exposed the challenge", where, response.Code)
		}
	}
	assertPrivate(ready, 200, "observation.report")
	for _, route := range []string{"seat/status?seat=" + seat, "session/status?project=" + wiringProject + "&session=" + worker, "wake/status"} {
		assertPrivate(respond(f.h, request(http.MethodGet, "/v1/"+route, "", workerBearer)), 200, route)
	}
	for _, other := range []struct {
		bearer string
		status int
	}{{wiringBase, 403}, {wiringOperator, 403}, {leadBearer, 409}} {
		assertPrivate(f.post("session/join", other.bearer, "seat-assignment-challenge",
			challengeRequest(launch, proof, "current")), other.status, "unbound join")
	}
	assertPrivate(f.post("session/join", workerBearer, "wrong-proof-challenge",
		challengeRequest(launch, strings.Repeat("x", 43), "fresh")), 409, "wrong proof")
	if !strings.Contains(logs.String(), `"operation":"observation.report"`) ||
		!strings.Contains(logs.String(), `"operation":"session.join"`) ||
		strings.Contains(logs.String(), challenge) || strings.Contains(logs.String(), "readiness_challenge") {
		t.Fatal("request log missing expected operations or exposed the challenge")
	}
	if err := f.store.View(func(tx *storage.Tx) error {
		receipts, err := tx.Receipts("session.join")
		for _, receipt := range receipts {
			if bytes.Contains(receipt.Data, []byte(challenge)) || bytes.Contains(receipt.Data, []byte("readiness_challenge")) {
				t.Error("join receipt contains the private challenge")
			}
		}
		return err
	}); err != nil {
		t.Fatal(err)
	}

	var roster struct {
		Eligible []struct {
			Session string
			Seat    struct{ ID, State string }
		}
	}
	f.ok(respond(f.h, request("GET", "/v1/project/roster?role=worker", "", leadBearer)), 200, &roster)
	if len(roster.Eligible) != 1 || roster.Eligible[0].Session != worker ||
		roster.Eligible[0].Seat.ID != seat || roster.Eligible[0].Seat.State != "ready" {
		t.Fatalf("expected a ready seated candidate, got %+v", roster)
	}
	assign := func(key string) *httptest.ResponseRecorder {
		return f.post("work/assign", leadBearer, key, map[string]any{
			"assignee": roster.Eligible[0].Session, "subject": "Example", "body": "Example work.",
		})
	}
	f.ok(f.post("seat/pause", wiringOperator, "seat-assignment-hold", map[string]any{"seat": seat}), 200, nil)
	var refusal struct{ Reasons []string }
	f.ok(assign("seat-assignment-held"), 409, &refusal)
	if !slices.Equal(refusal.Reasons, []string{"seat_paused"}) {
		t.Fatalf("hold refusal reasons = %v", refusal.Reasons)
	}
	checkObligations := func(want int) {
		t.Helper()
		if err := f.store.View(func(tx *storage.Tx) error {
			got, err := f.h.app.Messaging.OpenObligations(tx, worker)
			if err == nil && got != want {
				t.Errorf("open obligations = %d, want %d", got, want)
			}
			return err
		}); err != nil {
			t.Fatal(err)
		}
	}
	checkObligations(0)
	f.ok(f.post("seat/pause", wiringOperator, "seat-assignment-release", map[string]any{"seat": seat, "release": true}), 200, nil)
	f.ok(assign("seat-assignment-open"), 201, nil)
	checkObligations(1)

	// Build a current, independently keyed confirmation before racing the stop.
	clock := &seatTestClock{at: f.h.clock.Now().Add(time.Millisecond)}
	f.h.clock = clock
	path, body = observation(challenge)
	var wg sync.WaitGroup
	wg.Go(func() {
		response := f.post(path, workerBearer, "", body)
		if response.Code != 200 && response.Code != 401 {
			t.Errorf("confirmation racing stop = %d %s", response.Code, response.Body)
		}
	})
	f.ok(f.post("session/stop", wiringOperator, "seat-assignment-stop", map[string]any{
		"seat": seat, "launch_id": launch.ID, "hold_epoch": 2, "dispatch": "completed", "process": "absent", "bound_session": worker,
	}), 200, nil)
	wg.Wait()
	var stopped testSeatResult
	f.ok(respond(f.h, request("GET", "/v1/seat/status?seat="+seat, "", wiringOperator)), 200, &stopped)
	if stopped.Seat.State != "vacant" || stopped.Seat.Bound != nil || stopped.Seat.Readiness != nil {
		t.Fatalf("racing confirmation affected stopped seat: %+v", stopped.Seat)
	}
}
