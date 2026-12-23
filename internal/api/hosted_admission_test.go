package api

import (
	"bytes"
	"context"
	"encoding/json"
	"encoding/pem"
	"errors"
	"github.com/kentonium3/agent-bus/internal/governance"
	"net"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/membership"
	"github.com/kentonium3/agent-bus/internal/platform"
	"github.com/kentonium3/agent-bus/internal/storage"
)

const hostedTestProof = "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA"

var hostedTestFeature = HostedFeature{Present: true, Enabled: true, Program: "/example/program", Home: "/example/home"}

var hostedCloseoutTestBuild bool

type hostedWiringFixture struct {
	wiringFixture
	root       string
	membership *storage.Owned
}

func newHostedWiringFixture(t *testing.T) *hostedWiringFixture {
	t.Helper()
	root := filepath.Join(physicalTempDir(t), "controller")
	attachMust(t, platform.CreateOwnerOnlyDir(root))
	created, err := storage.Create(root, storage.Meta{Hat: "example", BusOrigin: testOrigin}, Families(), nil)
	attachMust(t, err)
	initial := func() wiringFixture {
		defer func() { attachMust(t, created.Close()) }()
		return newWiringFixtureOnStore(t, created)
	}()
	store, err := storage.Open(root, Families(), storage.Options{})
	attachMust(t, err)
	f := &hostedWiringFixture{wiringFixture: initial, root: root, membership: store.Owner("membership")}
	f.store = store
	t.Cleanup(func() {
		if f.store != nil {
			attachMust(t, f.store.Close())
		}
	})
	clock := f.h.clock
	app := wire(store, f.membership, clock, testOrigin, "example", nil, root, Config{settings: settingsWith(t, nil)})
	f.h = newHandler(store, testOrigin, clock, app).(*handler)
	return f
}

func hostedSeatConfig(id, backend, provider string) map[string]any {
	return map[string]any{"seat": id, "project": wiringProject, "role": "worker", "machine": "example-workstation",
		"backend": backend, "provider": provider, "workspace": "/example/workspace"}
}

func hostedStartBody(seat, mode string) map[string]any {
	return map[string]any{"seat": seat, "mode": mode, "launch_proof_sha256": wiringHash(hostedTestProof)}
}

func hostedCode(t *testing.T, w *httptest.ResponseRecorder, code contract.Code) {
	t.Helper()
	var got struct{ Code contract.Code }
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil || got.Code != code || w.Code != contract.HTTPStatus(code, 200) {
		t.Fatalf("want %s, got HTTP %d: %s", code, w.Code, w.Body)
	}
}

func assertHostedStarted(t *testing.T, f wiringFixture, response *httptest.ResponseRecorder, seat string) testSeatResult {
	t.Helper()
	hostedCode(t, response, contract.CodeOK)
	var started testSeatResult
	f.ok(response, 200, &started)
	if started.Seat.ID != seat || started.Seat.State != "starting" || started.Launch.ID == "" ||
		started.Seat.Reservation == nil || *started.Seat.Reservation != started.Launch {
		t.Fatal("hosted start did not return the reservation in the seat.start shape")
	}
	return started
}

func hostedFixtureUpdate(f *hostedWiringFixture, edit func(*storage.Tx) error) {
	f.t.Helper()
	err := f.store.Update(func(tx *storage.Tx) error {
		tx.SetNow(f.h.clock.Now())
		tx.Change(storage.Change{By: "command", Name: "test.seed"})
		return edit(tx)
	})
	attachMust(f.t, err)
}

func hostedSeatEdit(f *hostedWiringFixture, id string, edit func(map[string]any)) {
	f.t.Helper()
	hostedFixtureUpdate(f, func(tx *storage.Tx) error {
		bucket := f.membership.In(tx)
		raw, found, err := bucket.Get("seats", []any{id})
		if err != nil || !found {
			return errors.New("fixture seat missing")
		}
		var row map[string]any
		if err := json.Unmarshal(raw, &row); err != nil {
			return err
		}
		edit(row)
		return bucket.PutRecord("seats", []any{id}, row)
	})
}

func assertHostedUnreserved(f *hostedWiringFixture, seat string, receipts int) {
	f.t.Helper()
	var view testSeatResult
	f.ok(respond(f.h, request(http.MethodGet, "/v1/seat/status?seat="+seat, "", wiringOperator)), 200, &view)
	if view.Seat.State != "vacant" || view.Seat.Reservation != nil {
		f.t.Fatal("refused hosted start reserved the seat")
	}
	attachMust(f.t, f.store.View(func(tx *storage.Tx) error {
		starts, err := tx.Receipts("seat.start")
		if err == nil && len(starts) != receipts {
			f.t.Errorf("got %d start receipts, want %d", len(starts), receipts)
		}
		return err
	}))
}

func seedTerminalLaunch(f *hostedWiringFixture, seat, key string) testSeatLaunch {
	f.t.Helper()
	f.ok(f.post("seat/configure", wiringOperator, "config-"+seat, hostedSeatConfig(seat, "terminal", "claude_code")), 200, nil)
	var started testSeatResult
	f.ok(f.post("seat/start", wiringOperator, key, hostedStartBody(seat, "new")), 200, &started)
	return started.Launch
}

func seedTerminalBinding(f *hostedWiringFixture, launch testSeatLaunch, bearer string) string {
	f.t.Helper()
	var joined struct{ Intent core.IntentView }
	f.ok(f.post("session/join", wiringBase, "bind-"+bearer, map[string]any{
		"launch_id": launch.ID, "launch_proof": hostedTestProof, "conversation_ref": launch.Conversation, "bearer_sha256": wiringHash(bearer),
	}), 200, &joined)
	return f.mint(joined.Intent, bearer)
}

func seedHostedResume(f *hostedWiringFixture, provider string) {
	f.t.Helper()
	launch := seedTerminalLaunch(f, "example-seat", "seed")
	session := seedTerminalBinding(f, launch, "example-seat-session")
	f.ok(f.post("session/stop", wiringOperator, "stop-seed", map[string]any{
		"seat": "example-seat", "launch_id": launch.ID, "hold_epoch": 0, "dispatch": "completed", "process": "absent",
		"bound_session": session,
	}), 200, nil)
	hostedSeatEdit(f, "example-seat", func(row map[string]any) { row["backend"], row["provider"] = "hosted", provider })
	if provider == "codex" {
		hostedFixtureUpdate(f, func(tx *storage.Tx) error {
			bucket := f.membership.In(tx)
			// The wiring fixture has a single enrolled agent.
			var key []any
			var agent map[string]any
			if err := bucket.Scan("agents", nil, func(parts []any, raw []byte) error {
				key = parts
				return json.Unmarshal(raw, &agent)
			}); err != nil {
				return err
			}
			agent["provider"] = provider
			return bucket.PutRecord("agents", key, agent)
		})
	}
}

func TestHostedStartAdmission(t *testing.T) {
	for _, provider := range []string{"claude_code", "codex"} {
		// Risk: shipping the flip still refuses Claude Code or also admits Codex.
		wantAdmission := (runtime.GOOS == "linux" || runtime.GOOS == "darwin") &&
			(provider == "claude_code" || hostedCloseoutTestBuild)
		for _, mode := range []string{"new", "resume"} {
			t.Run(provider+"/"+mode, func(t *testing.T) {
				f := newHostedWiringFixture(t)
				var prior int
				if mode == "resume" {
					seedHostedResume(f, provider)
					prior = 1
				} else {
					f.ok(f.post("seat/configure", wiringOperator, "configure", hostedSeatConfig("example-seat", "hosted", provider)), 200, nil)
				}
				for _, tc := range []struct {
					name, health, command string
					want                  contract.Code
					checkErr              error
					check                 bool
				}{
					{"missing", "ok", "agent-bus controller configure --root ROOT --hosted-backend on --hosted-program <absolute-t3-program> --hosted-home <absolute-t3-home>", contract.CodeDisabled, nil, false},
					{"off", "ok", "agent-bus controller configure --root ROOT --hosted-backend on", contract.CodeDisabled, nil, false},
					{"unsafe", "unsafe", "", contract.CodeUnsafeLocation, nil, false},
					{"unreadable", "unreadable", "agent-bus controller status --root ROOT", contract.CodeCouldNotCheck, nil, false},
					{"corrupt", "corrupt", "agent-bus controller status --root ROOT", contract.CodeCouldNotCheck, nil, false},
					{"unsafe target", "ok", "", contract.CodeUnsafeLocation, contract.Refuse(contract.CodeUnsafeLocation).WithData(map[string]string{"role": "launch_account"}), true},
					{"inconclusive", "ok", "agent-bus controller status --root ROOT", contract.CodeCouldNotCheck, errors.New("example private detail"), true},
					{"closed policy", "ok", "agent-bus controller status --root ROOT", contract.CodeCouldNotCheck, nil, true},
				} {
					if tc.name == "closed policy" && wantAdmission {
						continue // The policy and lost reply subtest covers open admission.
					}
					t.Run(tc.name, func(t *testing.T) {
						scoped := *f
						f := &scoped
						f.t = t
						checks := 0
						locked := false
						feature := hostedTestFeature
						feature.Present, feature.Enabled = tc.name != "missing", tc.check
						f.h.app.Hosted = &HostedAdmission{
							Acquire: func() (HostedFeature, string, func() error, error) {
								locked = true
								return feature, tc.health, func() error { locked = false; return nil }, nil
							},
							CheckTarget: func(got HostedFeature) error {
								checks++
								if !locked || got != feature {
									t.Error("path metadata check did not receive the fenced feature")
								}
								return tc.checkErr
							},
						}
						response := f.post("seat/start", wiringOperator, "fresh", hostedStartBody("example-seat", mode))
						hostedCode(t, response, tc.want)
						var raw struct {
							NextStep *struct{ Command string } `json:"next_step"`
							Data     json.RawMessage
						}
						attachMust(t, json.Unmarshal(response.Body.Bytes(), &raw))
						if tc.command != "" && (raw.NextStep == nil || raw.NextStep.Command != tc.command) {
							t.Fatal("incorrect hosted refusal guidance")
						}
						if tc.want == contract.CodeDisabled && string(raw.Data) != "null" {
							t.Fatal("disabled refusal data must be null")
						}
						if tc.want == contract.CodeCouldNotCheck && string(raw.Data) != `{"seat":"example-seat"}` {
							t.Fatal("inconclusive admission must identify the server-owned seat")
						}
						if tc.want == contract.CodeUnsafeLocation {
							role := "config"
							if tc.check {
								role = "launch_account"
							}
							if string(raw.Data) != `{"role":"`+role+`"}` {
								t.Fatal("unsafe refusal must contain only the symbolic role")
							}
						}
						if locked || (checks == 1) != tc.check || checks > 1 ||
							strings.Contains(response.Body.String(), "example private detail") || strings.Contains(response.Body.String(), feature.Program) {
							t.Fatalf("unexpected effects: locked=%t, checks=%d", locked, checks)
						}
						assertHostedUnreserved(f, "example-seat", prior)
					})
				}

				const seat = "example-seat"
				start := func(key string) *httptest.ResponseRecorder {
					body := hostedStartBody(seat, mode)
					body["launch_proof_sha256"] = wiringHash("")
					return f.post("seat/start", wiringOperator, key, body)
				}
				f.h.app.Hosted = &HostedAdmission{Acquire: func() (HostedFeature, string, func() error, error) {
					return hostedTestFeature, "ok", func() error { return nil }, nil
				}}

				t.Run("hold committed before reservation", func(t *testing.T) {
					if !hostedCloseoutTestBuild {
						t.Skip("requires tagged admission")
					}
					f.h.app.Hosted.CheckTarget = func(HostedFeature) error {
						f.ok(f.post("seat/pause", wiringOperator, "hold", map[string]any{"seat": seat}), 200, nil)
						return nil
					}
					defer func() {
						f.h.app.Hosted.CheckTarget = nil
						f.ok(f.post("seat/pause", wiringOperator, "release", map[string]any{"seat": seat, "release": true}), 200, nil)
						assertHostedUnreserved(f, seat, prior)
					}()
					// A stale snapshot could allow a start against an operator hold.
					hostedCode(t, start("hold-race"), contract.CodeOperatorStopped)
				})
				t.Run("policy and lost reply", func(t *testing.T) {
					scoped := *f
					f := &scoped
					f.t = t
					before := generation(t, f.store)
					if !wantAdmission {
						// Staging a suite must leave a closed provider without a reservation.
						hostedCode(t, start("lost-reply"), contract.CodeCouldNotCheck)
						if generation(t, f.store) != before {
							t.Fatal("closed admission wrote to the store")
						}
						assertHostedUnreserved(f, seat, prior)
						return
					}
					var first *httptest.ResponseRecorder
					f.h.app.Hosted.CheckTarget = func(HostedFeature) error {
						// Another start can commit this key before the outer reservation transaction.
						f.h.app.Hosted.CheckTarget = nil
						first = start("lost-reply")
						return nil
					}
					second := start("lost-reply")
					// The API must check the real OS and stored provider before reserving.
					started := assertHostedStarted(t, f.wiringFixture, first, seat)
					// Reporting success before join verification would strand a launch after a lost reply.
					f.h.app.Hosted = nil
					for _, retry := range []*httptest.ResponseRecorder{second, start("lost-reply")} {
						var replay struct {
							Operation string
							Code      contract.Code
							Data      struct {
								Own    bool `json:"own_reservation"`
								Launch testSeatLaunch
							}
						}
						attachMust(t, json.Unmarshal(retry.Body.Bytes(), &replay))
						if replay.Code != contract.CodeBusy || retry.Code != http.StatusConflict {
							t.Errorf("pending retry returned HTTP %d with %s, want HTTP 409 with busy", retry.Code, replay.Code)
							continue
						}
						if replay.Operation != "seat.start" || !replay.Data.Own || replay.Data.Launch.ID != started.Launch.ID {
							t.Error("same-key retry did not identify the original reservation as owned")
						}
					}
					var current testSeatResult
					f.ok(respond(f.h, request(http.MethodGet, "/v1/seat/status?seat="+seat, "", wiringOperator)), 200, &current)
					if current.Seat.Reservation == nil || *current.Seat.Reservation != started.Launch {
						t.Fatal("same-key retry replaced the stored reservation")
					}
					attachMust(t, f.store.View(func(tx *storage.Tx) error {
						starts, err := tx.Receipts("seat.start")
						if err == nil && len(starts) != prior+1 {
							t.Errorf("got %d start receipts, want %d", len(starts), prior+1)
						}
						return err
					}))
				})
			})
		}
	}
}

func TestHostedStartPlaceholderCannotReserveTerminalSeat(t *testing.T) {
	f := newHostedWiringFixture(t)
	const seat, key = "example-seat", "backend-race"
	f.ok(f.post("seat/configure", wiringOperator, "configure", hostedSeatConfig(seat, "hosted", "claude_code")), 200, nil)
	var before struct{ Seat struct{ Backend string } }
	f.ok(respond(f.h, request(http.MethodGet, "/v1/seat/status?seat="+seat, "", wiringOperator)), 200, &before)
	if before.Seat.Backend != "hosted" {
		t.Fatal("initial seat read did not show a hosted backend")
	}
	stale := hostedStartBody(seat, "new")
	stale["launch_proof_sha256"] = wiringHash("")
	hostedSeatEdit(f, seat, func(row map[string]any) { row["backend"] = "terminal" })
	response := f.post("seat/start", wiringOperator, key, stale)
	hostedCode(t, response, contract.CodeCouldNotCheck)
	var refusal struct {
		Data     map[string]string
		NextStep struct{ Command string } `json:"next_step"`
	}
	attachMust(t, json.Unmarshal(response.Body.Bytes(), &refusal))
	if !reflect.DeepEqual(refusal.Data, map[string]string{"seat": seat}) ||
		refusal.NextStep.Command != "agent-bus seat status --seat "+seat {
		t.Fatal("stale hosted request did not direct the operator to the current seat")
	}
	assertHostedUnreserved(f, seat, 0)
	f.ok(f.post("seat/start", wiringOperator, key, hostedStartBody(seat, "new")), 200, nil)
}

func TestHostedStartSkipsAdmissionForExistingOutcomes(t *testing.T) {
	f := newHostedWiringFixture(t)
	pending := seedTerminalLaunch(f, "example-pending", "pending")
	history := seedTerminalLaunch(f, "example-history", "history")
	f.ok(f.post("session/stop", wiringOperator, "historical-stop", map[string]any{
		"seat": "example-history", "launch_id": history.ID, "hold_epoch": 0, "dispatch": "completed", "process": "absent",
	}), 200, nil)
	for _, seat := range []string{"example-pending", "example-history"} {
		hostedSeatEdit(f, seat, func(row map[string]any) { row["backend"] = "hosted" })
	}
	f.ok(f.post("seat/configure", wiringOperator, "setup", hostedSeatConfig("example-fresh", "hosted", "codex")), 200, nil)
	f.h.app.Hosted = &HostedAdmission{Acquire: func() (HostedFeature, string, func() error, error) {
		t.Error("ineligible request attempted hosted admission")
		return HostedFeature{}, "", nil, nil
	}}
	for _, tc := range []struct {
		seat, mode, key, bearer string
		want                    contract.Code
	}{
		{"example-pending", "new", "pending", wiringOperator, contract.CodeBusy},
		{"example-pending", "new", "occupied", wiringOperator, contract.CodeBusy},
		{"example-history", "new", "history", wiringOperator, contract.CodeStateConflict},
		{"example-pending", "resume", "pending", wiringOperator, contract.CodeRetryKeyReused},
		{"example-fresh", "new", "no-auth", "", contract.CodeUnauthenticated},
		{"example-fresh", "new", "base", wiringBase, contract.CodeForbidden},
		{"example-fresh", "resume", "no-continuity", wiringOperator, contract.CodeStateConflict},
	} {
		response := f.post("seat/start", tc.bearer, tc.key, hostedStartBody(tc.seat, tc.mode))
		hostedCode(t, response, tc.want)
		switch tc.key {
		case "pending", "occupied":
			if tc.want == contract.CodeBusy {
				own := `"own_reservation":false`
				if tc.key == "pending" {
					own = `"own_reservation":true`
				}
				if !strings.Contains(response.Body.String(), `"launch_id":"`+pending.ID+`"`) || !strings.Contains(response.Body.String(), own) {
					t.Fatal("busy start lost the existing reservation or its ownership")
				}
			}
		case "history":
			if !strings.Contains(response.Body.String(), `"replayed":true`) || !strings.Contains(response.Body.String(), `"current":{`) {
				t.Fatal("settled replay lost its historical result or current projection")
			}
		}
	}
	body := hostedStartBody("example-fresh", "new")
	body["schema_version"] = 1
	raw, err := json.Marshal(body)
	attachMust(t, err)
	r := request(http.MethodPost, "/v1/seat/start", string(raw), wiringOperator)
	r.Header.Set("Idempotency-Key", "example-hosted-check-only")
	r.Header.Set(contract.SeatStartCheckOnlyHeader, "true")
	hostedCode(t, respond(f.h, r), contract.CodeChoiceRequired)
	config := hostedSeatConfig("example-no-workspace", "hosted", "codex")
	delete(config, "workspace")
	f.ok(f.post("seat/configure", wiringOperator, "workspace", config), 200, nil)
	hostedCode(t, f.post("seat/start", wiringOperator, "workspace-required", hostedStartBody("example-no-workspace", "new")), contract.CodeChoiceRequired)
	for _, seat := range []string{"example-slot-one", "example-slot-two", "example-slot-three"} {
		seedTerminalLaunch(f, seat, "reserve-"+seat)
	}
	hostedCode(t, f.post("seat/start", wiringOperator, "capacity", hostedStartBody("example-fresh", "new")), contract.CodeChoiceRequired)
	assertHostedUnreserved(f, "example-fresh", 5)
}

func TestHostedStartDisableFirst(t *testing.T) {
	f := newHostedWiringFixture(t)
	f.ok(f.post("seat/configure", wiringOperator, "setup", hostedSeatConfig("example-seat", "hosted", "codex")), 200, nil)
	var fence sync.RWMutex
	fence.Lock()
	f.h.app.Hosted = &HostedAdmission{Acquire: func() (HostedFeature, string, func() error, error) {
		if !fence.TryRLock() {
			return HostedFeature{}, "", nil, contract.Refuse(contract.CodeBusy)
		}
		return HostedFeature{Present: true}, "ok", func() error { fence.RUnlock(); return nil }, nil
	}}
	start := func() *httptest.ResponseRecorder {
		return f.post("seat/start", wiringOperator, "disable-race", hostedStartBody("example-seat", "new"))
	}
	first := start()
	hostedCode(t, first, contract.CodeBusy)
	if first.Header().Get("Retry-After") != "1" {
		t.Fatal("lock contention omitted retry guidance")
	}
	fence.Unlock()
	hostedCode(t, start(), contract.CodeDisabled)
	f.h.app.Hosted = nil
	hostedCode(t, start(), contract.CodeCouldNotCheck)
	f.h.app.Hosted = &HostedAdmission{Acquire: func() (HostedFeature, string, func() error, error) {
		return hostedTestFeature, "ok", func() error { return nil }, nil
	}}
	if hostedCloseoutTestBuild {
		// Once the feature is enabled, the same key may reserve exactly once.
		body := hostedStartBody("example-seat", "new")
		body["launch_proof_sha256"] = wiringHash("")
		assertHostedStarted(t, f.wiringFixture, f.post("seat/start", wiringOperator, "disable-race", body), "example-seat")
		return
	}
	hostedCode(t, start(), contract.CodeCouldNotCheck)
	assertHostedUnreserved(f, "example-seat", 0)
}

func TestHostedSeatSnapshotRunningAndStopped(t *testing.T) {
	for _, name := range []string{"empty", "live blocker"} {
		t.Run(name, func(t *testing.T) {
			f := newHostedWiringFixture(t)
			root, store := f.root, f.store
			want := []core.HostedSeat{}
			if name == "live blocker" {
				launch := seedTerminalLaunch(f, "example-seat", "start")
				seedTerminalBinding(f, launch, "example-bound-session")
				hostedSeatEdit(f, "example-seat", func(row map[string]any) {
					row["backend"], row["state"] = "hosted", "ready"
					row["reservation"].(map[string]any)["dispatch"] = "completed"
				})
				want = append(want, core.HostedSeat{ID: "example-seat", Backend: "hosted", Live: true})
			}
			check := func(rows []core.HostedSeat, err error) {
				t.Helper()
				attachMust(t, err)
				if rows == nil || !slices.Equal(rows, want) {
					t.Fatalf("snapshot = %+v, want %+v", rows, want)
				}
			}

			cert := testCertificate(t)
			trust := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: cert.Certificate[0]})
			attachMust(t, platform.WriteAtomic(filepath.Join(root, "trust-root.crt"), trust, 0600))
			writeEndpoint(t, root, endpointFixture)
			writeBearer := func(bearer string) {
				t.Helper()
				attachMust(t, platform.WriteAtomic(filepath.Join(root, "operator.bearer"), []byte(bearer+"\n"), 0600))
			}
			h := (Config{Clock: f.h.clock}).controllerHandler(store, testOrigin, f.h.app)
			hostedCode(t, respond(h, request(http.MethodGet, hostedSnapshotPath, "", wiringBase)), contract.CodeForbidden)
			listener := &pipeListener{incoming: make(chan net.Conn), closed: make(chan struct{})}
			stop := runTestServer(t, newServer(h, cert), listener)
			writeBearer(wiringOperator)
			before := generation(t, store)
			check(hostedSeatSnapshot(root, listener.dial))
			if generation(t, store) != before {
				t.Fatal("running snapshot wrote to the store")
			}
			writeBearer("example-invalid-operator")
			if rows, err := hostedSeatSnapshot(root, listener.dial); err == nil || rows != nil {
				t.Fatal("running snapshot accepted an invalid operator credential")
			}
			stop()
			writeBearer(wiringOperator)
			if name == "live blocker" {
				response := respond(h, request(http.MethodGet, hostedSnapshotPath, "", wiringOperator))
				hostedCode(t, response, contract.CodeOK)
				var result struct {
					Data struct{ Seats []map[string]any }
				}
				attachMust(t, json.Unmarshal(response.Body.Bytes(), &result))
				fields := map[string]any{"ID": "example-seat", "Backend": "hosted", "Live": true, "Outstanding": false, "Unresolved": false, "Away": false}
				if !reflect.DeepEqual(result.Data.Seats, []map[string]any{fields}) {
					t.Fatalf("emitted seat rows = %v", result.Data.Seats)
				}
				listener := &pipeListener{incoming: make(chan net.Conn), closed: make(chan struct{})}
				legacyHandler := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
					_, _ = w.Write([]byte(`{"operation":"seat.status","code":"ok","data":{"seats":[` +
						`{"ID":"example-seat","Backend":"hosted","Live":false,"Outstanding":true,"Unresolved":false},` +
						`{"ID":"example-seat","Backend":"hosted","Live":false,"Outstanding":false,"Unresolved":true}]}}`))
				})
				runTestServer(t, newServer(legacyHandler, cert), listener)
				rows, err := hostedSeatSnapshot(root, listener.dial)
				attachMust(t, err)
				if !slices.Equal(rows, []core.HostedSeat{
					{ID: "example-seat", Backend: "hosted", Outstanding: true},
					{ID: "example-seat", Backend: "hosted", Unresolved: true},
				}) {
					t.Fatalf("legacy seat rows decoded as %+v", rows)
				}
			}
			attachMust(t, store.Close())
			f.store = nil
			check(hostedSeatSnapshot(root, func(context.Context, string, string) (net.Conn, error) {
				return nil, errors.New("stopped snapshot tried to dial the controller")
			}))
		})
	}
}

func TestHostedLaunchContinuityAndEvidence(t *testing.T) {
	// Risk: the flip weakens the continuity fence or prevents launcher closeout.
	closeoutAvailable := runtime.GOOS == "linux" || runtime.GOOS == "darwin"
	for _, backend := range []string{"terminal", "hosted"} {
		t.Run(backend, func(t *testing.T) {
			f := newHostedWiringFixture(t)
			clock := &seatTestClock{at: f.h.clock.Now()}
			f.h.clock = clock
			publication, _ := f.publication(1)
			export := publication["export"].(map[string]any)
			roles := export["roles"].([]governance.PolicyRole)
			roles[0].Grants = append(roles[0].Grants, "observe")
			var plan struct {
				ProjectDigest string `json:"project_digest"`
				Roles         []struct{ Digest string }
			}
			f.ok(f.post("governance/plan", wiringOperator, "", map[string]any{"export": export}), 200, &plan)
			publication["approved_digest"], f.digest = plan.ProjectDigest, plan.Roles[0].Digest
			f.ok(f.post("governance/publish", wiringOperator, "publish-observation-grant", publication), 200, nil)
			launch := seedTerminalLaunch(f, "example-seat", "start")
			const bearer = "example-bound-session"
			session := seedTerminalBinding(f, launch, bearer)
			nonce := f.readinessChallenge(launch, hostedTestProof, bearer, "confirmed", "fresh")

			type launchState struct {
				seat, session []byte
				receipts      []storage.Receipt
			}
			readState := func() (snapshot launchState) {
				t.Helper()
				attachMust(t, f.store.View(func(tx *storage.Tx) error {
					bucket := f.membership.In(tx)
					for _, entry := range []struct {
						family, id string
						dst        *[]byte
					}{{"seats", "example-seat", &snapshot.seat}, {"sessions", session, &snapshot.session}} {
						raw, found, err := bucket.Get(entry.family, []any{entry.id})
						if err != nil || !found {
							return errors.New("fixture state missing")
						}
						*entry.dst = bytes.Clone(raw)
					}
					var err error
					snapshot.receipts, err = tx.Receipts("seat.start")
					return err
				}))
				return snapshot
			}
			assertUnchanged := func(path string, before launchState) {
				t.Helper()
				if !reflect.DeepEqual(before, readState()) {
					t.Fatalf("%s changed the seat, session or start receipt", path)
				}
			}
			if backend == "hosted" {
				hostedSeatEdit(f, "example-seat", func(row map[string]any) {
					row["backend"] = backend
					if closeoutAvailable {
						// The closed hosted launch still carries the unredeemed placeholder.
						row["reservation"].(map[string]any)["launch_proof_sha256"] = wiringHash("")
					}
				})
				before := readState()
				if len(before.receipts) != 1 || before.receipts[0].State != storage.ReceiptPending {
					t.Fatal("expected a pending start receipt")
				}
				for _, path := range []string{"seat/report", "session/stop"} {
					if closeoutAvailable {
						break
					}
					hostedCode(t, f.post(path, wiringOperator, path[:4]+"-evidence", map[string]any{
						"seat": "example-seat", "launch_id": launch.ID, "hold_epoch": 0, "dispatch": "completed", "process": "absent",
					}), contract.CodeStateConflict)
					assertUnchanged(path, before)
				}
				if !closeoutAvailable {
					// Without native closeout, the create claim is refused.
					hostedCode(t, f.post("seat/report", wiringOperator, "hosted-step", map[string]any{
						"seat": "example-seat", "launch_id": launch.ID, "hold_epoch": 0,
						"hosted_step": "claim", "claim": wiringHash("example-claim"),
					}), contract.CodeRequestInvalid)
					assertUnchanged("hosted step", before)
				}
				hostedCode(t, f.post("session/join", bearer, "new-challenge", challengeRequest(launch, hostedTestProof, "fresh")), contract.CodeStateConflict)
				assertUnchanged("launch challenge", before)
				observationID, err := contract.NewID('o')
				attachMust(t, err)
				observation := map[string]any{"schema_version": 1, "subject": "wake_readiness", "value": "ready",
					"observed_at": contract.FormatTime(clock.at), "interval_seconds": 60, "observation_id": observationID}
				raw, err := json.Marshal(observation)
				attachMust(t, err)
				confirmation, err := core.LaunchReadinessConfirmation(wiringHash(hostedTestProof), launch.ID, session, nonce, raw)
				attachMust(t, err)
				path := "observation/report?launch_id=" + launch.ID + "&launch_confirmation=" + confirmation + "&launch_nonce=" + nonce
				response := f.post(path, bearer, "", observation)
				hostedCode(t, response, contract.CodeOK)
				if !strings.Contains(response.Body.String(), `"applied":false`) {
					t.Fatal("hosted launch readiness observation was applied")
				}
				assertUnchanged("readiness report", before)
			}

			clock.at = clock.at.Add(61*time.Second + membership.AwayHold) // past the lease and the away hold (D109)
			hostedCode(t, f.post("session/refresh", bearer, "expire", map[string]any{}), contract.CodeSessionExpired)
			before := readState()
			want := contract.CodeOK
			if backend == "hosted" {
				want = contract.CodeStateConflict
			}
			hostedCode(t, f.post("session/join", bearer, "ordinary-rejoin", map[string]any{
				"conversation_ref": launch.Conversation, "bearer_sha256": wiringHash("example-replacement-session"),
				"project": wiringProject, "role": "worker",
			}), want)
			after := readState()
			if reflect.DeepEqual(before, after) != (backend == "hosted") {
				t.Fatal("unexpected seat, session or start receipt after ordinary rejoin")
			}
			if backend == "hosted" {
				if !bytes.Contains(after.seat, []byte(nonce)) {
					t.Fatal("refused readiness or continuity rotated the challenge")
				}
				hostedCode(t, f.post("seat/start", wiringOperator, "start", hostedStartBody("example-seat", "new")), contract.CodeBusy)
				hostedCode(t, f.post("session/refresh", bearer, "still-current", map[string]any{}), contract.CodeSessionExpired)
				if closeoutAvailable {
					// Seed a redeemed proof for the affirmative launcher-evidence control.
					hostedSeatEdit(f, "example-seat", func(row map[string]any) {
						row["reservation"].(map[string]any)["launch_proof_sha256"] = wiringHash(hostedTestProof)
					})
					hostedCode(t, f.post("session/stop", wiringOperator, "stop-evidence", map[string]any{
						"seat": "example-seat", "launch_id": launch.ID, "hold_epoch": 0, "dispatch": "completed", "process": "absent",
					}), contract.CodeOK)
					if !bytes.Contains(readState().seat, []byte(`"state":"vacant"`)) {
						t.Fatal("affirmative launcher evidence did not release the hosted seat")
					}
				}
			}
		})
	}
}
