package api

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/cli"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/contracttest/load"
	"github.com/kentonium3/agent-bus/internal/contracttest/validate"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/governance"
	"github.com/kentonium3/agent-bus/internal/launcher"
	"github.com/kentonium3/agent-bus/internal/membership"
	"github.com/kentonium3/agent-bus/internal/platform"
	"github.com/kentonium3/agent-bus/internal/storage"
)

func TestSeatRoutes(t *testing.T) {
	table := routes(membership.New(nil, nil, membership.Deps{}).Ops())
	for _, path := range []string{"/v1/seat/configure", "/v1/seat/start", "/v1/seat/report", "/v1/seat/pause", "/v1/session/stop"} {
		operation := table[path]
		if operation.Method != http.MethodPost || operation.Bearers != op.Operator ||
			operation.Policy == nil || operation.Policy(nil, op.Principal{Kind: op.Operator}).Header != op.HeaderRequired {
			t.Errorf("%s must be a keyed operator POST", path)
		}
	}
	if operation := table["/v1/seat/status"]; operation.Method != http.MethodGet || operation.Bearers != op.Operator|op.Session || !operation.PureRead {
		t.Error("seat status must be a pure GET for operators and sessions")
	}
}

func TestSeatRoutesLockoutResponseMatchesFrozenSchema(t *testing.T) {
	pkg, findings := load.Load("../../docs/design/slice-4-contracts")
	if len(findings) != 0 {
		t.Fatal(findings)
	}
	compiler := load.NewCompiler(pkg)
	f := newWiringFixture(t)
	for i, route := range []struct{ path, name, method string }{
		{"seat/configure", "seat.configure", http.MethodPost},
		{"seat/pause", "seat.pause", http.MethodPost},
		{"seat/report", "seat.report", http.MethodPost},
		{"seat/start", "seat.start", http.MethodPost},
		{"seat/status?seat=example-seat", "seat.status", http.MethodGet},
		{"session/stop", "session.stop", http.MethodPost},
	} {
		t.Run(route.name, func(t *testing.T) {
			f := f
			f.t = t
			body := ""
			if route.method == http.MethodPost {
				body = `{"schema_version":1}`
			}
			send := func(bearer string) *httptest.ResponseRecorder {
				req := request(route.method, "/v1/"+route.path, body, bearer)
				req.RemoteAddr = fmt.Sprintf("192.0.2.%d:1", i+1)
				return respond(f.h, req)
			}
			for range 5 {
				f.ok(send("example-unknown"), http.StatusUnauthorized, nil)
			}
			response := send(wiringOperator)
			f.ok(response, http.StatusConflict, nil)
			var wire any
			if err := json.Unmarshal(response.Body.Bytes(), &wire); err != nil {
				t.Fatal(err)
			}
			for _, prefix := range []string{"op.", "cli."} {
				schema, err := compiler.Compile("urn:agent-bus:contract:" + prefix + route.name + ".response:1")
				if err != nil {
					t.Fatal(err)
				}
				if err := schema.Validate(wire); err != nil {
					t.Errorf("%s: %v", prefix, err)
				}
			}
		})
	}
}

func TestSeatLockoutVectorsCoverFrozenResponses(t *testing.T) {
	pkg, findings := load.Load("../../docs/design/slice-4-contracts")
	report := validate.Run(pkg, validate.Options{LoadFindings: findings})
	if len(report.Errors) != 0 {
		t.Fatal(report.Errors)
	}
}

// seatedWorker configures a seat, starts it new and joins its launch, so the
// seat is bound to a session with a current lease.
func (f wiringFixture) seatedWorker(seat string) (launch testSeatLaunch, session string) {
	f.t.Helper()
	return f.seatedOn(seat, "terminal")
}

func (f wiringFixture) seatedOn(seat, backend string) (launch testSeatLaunch, session string) {
	f.t.Helper()
	proof := strings.Repeat("p", 43)
	f.ok(f.post("seat/configure", wiringOperator, "configure-"+seat, map[string]any{"seat": seat, "project": wiringProject, "role": "worker",
		"machine": "example-workstation", "backend": backend, "provider": "claude_code", "workspace": "/example/" + seat}), 200, nil)
	var started testSeatResult
	f.ok(f.post("seat/start", wiringOperator, "start-"+seat, map[string]any{"seat": seat, "mode": "new", "launch_proof_sha256": wiringHash(proof)}), 200, &started)
	var pending struct{ Intent core.IntentView }
	f.ok(f.post("session/join", wiringBase, "join-"+seat, map[string]any{"launch_id": started.Launch.ID, "launch_proof": proof,
		"conversation_ref": started.Launch.Conversation, "bearer_sha256": wiringHash("bearer-" + seat)}), 200, &pending)
	return started.Launch, f.mint(pending.Intent, "bearer-"+seat)
}

// seatStatus reads the seat as the operator sees it.
func (f wiringFixture) seatStatus(seat string) map[string]any {
	f.t.Helper()
	var data struct{ Seat map[string]any }
	f.ok(respond(f.h, request(http.MethodGet, "/v1/seat/status?seat="+seat, "", wiringOperator)), 200, &data)
	return data.Seat
}

// refused posts a request that must be refused with the code, and returns the body.
func (f wiringFixture) refused(code, path, key string, body map[string]any) string {
	f.t.Helper()
	w := f.post(path, wiringOperator, key, body)
	if w.Code != http.StatusConflict || !strings.Contains(w.Body.String(), `"code":"`+code+`"`) {
		f.t.Fatalf("%s %s = HTTP %d %s, want %s", path, key, w.Code, w.Body, code)
	}
	return w.Body.String()
}

// Risk guarded (T025; lead rulings m-rmfn07trkg87jtos3naq4np1sl and
// m-sctk3mp9fdeabejfta9ahz7120): a start or stop decided on an old view of the
// seat lands on a newer one. A stale pin reserves a launch; an unwitnessed
// stop ends a session that bound after the decision; a report releases a seat
// whose session still holds its lease.
func TestPinnedSeatMutation(t *testing.T) {
	f := newWiringFixture(t)
	clock := &seatTestClock{at: f.h.clock.Now()}
	f.h.clock = clock
	evidence := func(seat string, launch testSeatLaunch, dispatch, process string, with map[string]any) map[string]any {
		body := map[string]any{"seat": seat, "launch_id": launch.ID, "hold_epoch": 0, "dispatch": dispatch, "process": process}
		for member, value := range with {
			body[member] = value
		}
		return body
	}

	t.Run("start", func(t *testing.T) {
		f.t = t
		const seat = "pinned"
		f.ok(f.post("seat/configure", wiringOperator, "configure-pinned", map[string]any{"seat": seat, "project": wiringProject, "role": "worker",
			"machine": "example-workstation", "backend": "terminal", "provider": "claude_code", "workspace": "/example/pinned"}), 200, nil)
		start := func(with map[string]any) map[string]any {
			body := map[string]any{"seat": seat, "mode": "new", "launch_proof_sha256": wiringHash("pinned-proof")}
			for member, value := range with {
				body[member] = value
			}
			return body
		}
		// The epoch moved after the caller read the seat: nothing is reserved.
		f.ok(f.post("seat/pause", wiringOperator, "pause", map[string]any{"seat": seat}), 200, nil)
		f.ok(f.post("seat/pause", wiringOperator, "release", map[string]any{"seat": seat, "release": true}), 200, nil)
		stale := f.refused("state_conflict", "seat/start", "stale-epoch", start(map[string]any{"hold_epoch": 0}))
		if !strings.Contains(stale, `"command":"agent-bus seat status --seat pinned"`) || f.seatStatus(seat)["state"] != "vacant" {
			t.Fatalf("stale epoch: %s, seat %v", stale, f.seatStatus(seat))
		}
		// The current epoch alone fences a vacant seat, and reserves it.
		var started testSeatResult
		f.ok(f.post("seat/start", wiringOperator, "current-epoch", start(map[string]any{"hold_epoch": 2})), 200, &started)
		// The seat is no longer vacant at that epoch, and a pin names one launch.
		f.refused("state_conflict", "seat/start", "epoch-only-occupied", start(map[string]any{"hold_epoch": 2}))
		f.refused("state_conflict", "seat/start", "other-launch", start(map[string]any{"hold_epoch": 2, "launch_id": "l-" + strings.Repeat("0", 26)}))
		// The current launch and epoch pass the pin and reach the ordinary answer.
		f.refused("busy", "seat/start", "current-launch", start(map[string]any{"hold_epoch": 2, "launch_id": started.Launch.ID}))
	})

	t.Run("stop binding", func(t *testing.T) {
		f.t = t
		const seat = "decided"
		launch, session := f.seatedWorker(seat)
		// The CLI decided while the seat was unbound; the session bound before the
		// stop committed. The stop is refused and the session keeps its lease.
		f.refused("state_conflict", "session/stop", "decided-unbound", evidence(seat, launch, "completed", "absent", map[string]any{"bound_session": nil}))
		if view := f.seatStatus(seat); view["bound_session"] != session || view["session_state"] != "idle" {
			t.Fatalf("a stop decided on another binding changed the seat: %v", view)
		}
		// A matching proof is no witness on a terminal seat: nothing saw its
		// provider exit, so the stop still has to name the binding.
		proof := map[string]any{"launch_proof": strings.Repeat("p", 43)}
		f.refused("state_conflict", "session/stop", "terminal-proof", evidence(seat, launch, "completed", "absent", proof))
		if view := f.seatStatus(seat); view["bound_session"] != session || view["session_state"] != "idle" || view["reservation"] == nil {
			t.Fatalf("a proof released a terminal seat: %v", view)
		}
		// A stop that names the binding it decided on applies.
		f.ok(f.post("session/stop", wiringOperator, "decided-bound", evidence(seat, launch, "completed", "absent", map[string]any{"bound_session": session})), 200, nil)
		if view := f.seatStatus(seat); view["state"] != "vacant" || view["bound_session"] != nil || view["session_state"] != "gone" {
			t.Fatalf("the decided stop did not release the seat: %v", view)
		}
		// An ordinary stop that names no binding is not a witness: it does not
		// end a current lease, so a session bound before it commits keeps it.
		// Neither is a proof the reservation was not made with, a proof under
		// another launch's pins, or a proof from another credential.
		launch, session = f.seatedOn("attended", "attended")
		other := launch
		other.ID = "l-" + strings.Repeat("0", 26)
		f.refused("state_conflict", "session/stop", "omitted", evidence("attended", launch, "completed", "absent", nil))
		f.refused("state_conflict", "session/stop", "wrong-proof", evidence("attended", launch, "completed", "absent", map[string]any{"launch_proof": strings.Repeat("q", 43)}))
		f.refused("state_conflict", "session/stop", "other-pins", evidence("attended", other, "completed", "absent", proof))
		if err := f.store.Update(func(tx *storage.Tx) error {
			tx.SetNow(clock.at)
			tx.Change(storage.Change{By: "command", Name: "test.seed"})
			_, err := f.h.app.Identity.CreateOperator(tx, wiringHash("example-other-operator"), testOrigin)
			return err
		}); err != nil {
			t.Fatal(err)
		}
		if w := f.post("session/stop", "example-other-operator", "other-caller", evidence("attended", launch, "completed", "absent", proof)); w.Code != http.StatusConflict {
			t.Fatalf("another operator's proof = HTTP %d %s, want state_conflict", w.Code, w.Body)
		}
		if view := f.seatStatus("attended"); view["bound_session"] != session || view["session_state"] != "idle" || view["reservation"] == nil {
			t.Fatalf("an unwitnessed stop changed the seat: %v", view)
		}
		// The attended launcher's witnessed foreground exit proves itself with
		// the launch proof it reserved with, and stops a session with a current lease.
		f.ok(f.post("session/stop", wiringOperator, "witnessed", evidence("attended", launch, "completed", "absent", proof)), 200, nil)
		if view := f.seatStatus("attended"); view["state"] != "vacant" || view["session_state"] != "gone" {
			t.Fatalf("the witnessed stop did not release the seat: %v", view)
		}
	})

	t.Run("uncertain report", func(t *testing.T) {
		f.t = t
		const seat = "uncertain"
		launch, session := f.seatedWorker(seat)
		f.ok(f.post("session/stop", wiringOperator, "unknown", evidence(seat, launch, "unknown", "unknown", map[string]any{"bound_session": session})), 200, nil)
		// The report seat status sends has no witness. While the bound session
		// holds a current lease it releases nothing, and the served state is live,
		// so a start sends no stop either.
		f.ok(f.post("seat/report", wiringOperator, "report-live", evidence(seat, launch, "completed", "absent", nil)), 200, nil)
		if view := f.seatStatus(seat); view["state"] != "uncertain" || view["bound_session"] != session || view["session_state"] != "idle" || view["phase"] != "uncertain" {
			t.Fatalf("an unwitnessed report released a seat whose session holds its lease: %v", view)
		}
		// Once the lease has lapsed the served state is not live, and the same
		// report releases the seat.
		clock.at = clock.at.Add(61 * time.Second)
		if view := f.seatStatus(seat); view["session_state"] != "away" || view["bound_session"] != session {
			t.Fatalf("a lapsed lease is served as live: %v", view)
		}
		f.ok(f.post("seat/report", wiringOperator, "report-lapsed", evidence(seat, launch, "completed", "absent", nil)), 200, nil)
		if view := f.seatStatus(seat); view["state"] != "vacant" || view["bound_session"] != nil {
			t.Fatalf("the lapsed seat was not released: %v", view)
		}
	})
}

// Risk guarded (must-fix 3 of m-sctk3mp9fdeabejfta9ahz7120, reviewer-renata
// K3): a terminal probe can read absent while its provider runs (a tmux socket
// file can vanish), and the start then ends a session that is idle on the real
// server with a current lease. A reboot still proves the provider gone.
func TestStartLeavesServedIdleSession(t *testing.T) {
	if runtime.GOOS != "linux" && runtime.GOOS != "darwin" {
		t.Skip("the launch child runs on Linux and macOS")
	}
	f := newAttachAcceptance(t)
	f.storeSeed["operator"] = map[string]any{"id": nil, "bearer": wiringOperator}
	f.seedPending()
	// The launch account's child, through its switch program, probes the
	// provider absent and refuses anything else.
	script := filepath.Join(physicalTempDir(t), "switch")
	attachMust(t, os.WriteFile(script, []byte("#!/bin/sh\ncat >/dev/null\nif [ \"$7\" = --probe ]; then echo '{\"Process\":\"absent\"}'; else echo '{\"Failure\":\"unknown\"}'; fi\n"), 0700))
	cfg, err := f.local.ReadConfig()
	attachMust(t, err)
	root, err := os.ReadFile(cfg.TrustRootFile)
	attachMust(t, err)
	account := "example-account"
	cfg.LaunchAccount, cfg.AccountSwitchProgram = &account, script
	attachMust(t, f.local.WriteConfig(cfg, root))

	const seat = "served-idle"
	launch, session := f.seatedWorker(seat)
	f.ok(f.post("seat/report", wiringOperator, "served-idle-dispatched", map[string]any{"seat": seat, "launch_id": launch.ID, "hold_epoch": 0,
		"dispatch": "completed", "process": "alive"}), 200, nil)
	state, err := platform.ClientStateDir()
	attachMust(t, err)
	journal := func(boot string) {
		attachMust(t, os.MkdirAll(filepath.Join(state, "launches"), 0700))
		raw, err := json.Marshal(map[string]any{"schema_version": 1, "launch_id": launch.ID, "attempt": "exampleattempt", "hold_epoch": 0,
			"dispatch_end": map[string]string{"outcome": "completed", "observed_at": contract.FormatTime(time.Now().UTC())},
			"target":       map[string]string{"account": account, "switch_program": script, "endpoint": "example-endpoint"}, "boot_id": boot})
		attachMust(t, err)
		attachMust(t, platform.WriteAtomic(filepath.Join(state, "launches", launch.ID+".journal"), raw, 0600))
	}
	start := func() (string, int) {
		before := requestCount(f)
		var out bytes.Buffer
		cli.Main([]string{"start", "--seat", seat, "--json"}, nil, &out, io.Discard)
		stops := 0
		for _, r := range requestWindow(f, before) {
			if r.path == "/v1/session/stop" {
				stops++
			}
		}
		return out.String(), stops
	}
	journal(launcher.BootID())
	// The start is refused with the explicit stop command, and stops nothing.
	if out, stops := start(); stops != 0 || !strings.Contains(out, `"code":"could_not_check"`) || !strings.Contains(out, "agent-bus session stop --seat "+seat) {
		t.Fatalf("start on a served idle session sent %d stops: %s", stops, out)
	}
	if view := f.seatStatus(seat); view["bound_session"] != session || view["session_state"] != "idle" || view["reservation"] == nil {
		t.Fatalf("start changed a seat whose session is idle: %v", view)
	}
	// The control: another boot proves the provider gone, and the same start
	// sends the stop, which releases the seat.
	journal("00000000-0000-0000-0000-000000000000")
	if !launcher.Rebooted("00000000-0000-0000-0000-000000000000") {
		t.Skip("this system's boot id follows the wall clock")
	}
	if _, stops := start(); stops != 1 {
		t.Fatalf("start after a reboot sent %d stops", stops)
	}
	if view := f.seatStatus(seat); view["bound_session"] == session || view["session_state"] != "gone" {
		t.Fatalf("the reboot did not release the seat: %v", view)
	}
}

// Risk guarded (AD-3, T025): the server is built without the seat grant, so an
// approved seat still stops at the operator; or a later seat package's wiring
// is never run.
func TestSeatEntryWiring(t *testing.T) {
	registered := 0
	wireSeatAlerts = func(app *components) {
		if app.Membership != nil && app.Governance != nil {
			registered++
		}
	}
	t.Cleanup(func() { wireSeatAlerts = nil })
	f := newWiringFixture(t)
	if registered != 1 {
		t.Fatalf("a registered seat wiring ran %d times", registered)
	}
	publication, _ := f.publication(1)
	export := publication["export"].(map[string]any)
	export["roles"].([]governance.PolicyRole)[0].NeedsApproval = true
	var plan struct {
		ProjectDigest string `json:"project_digest"`
		Roles         []struct{ Digest string }
	}
	f.ok(f.post("governance/plan", wiringOperator, "", map[string]any{"export": export}), 200, &plan)
	publication["approved_digest"] = plan.ProjectDigest
	f.ok(f.post("governance/publish", wiringOperator, "approval-role", publication), 200, nil)
	f.digest = plan.Roles[0].Digest

	const seat = "approved"
	proof := strings.Repeat("a", 43)
	var configured struct{ Seat map[string]any }
	f.ok(f.post("seat/configure", wiringOperator, "configure-approved", map[string]any{"seat": seat, "project": wiringProject, "role": "worker",
		"machine": "example-workstation", "backend": "terminal", "provider": "claude_code", "workspace": "/example/approved", "role_approval": true}), 200, &configured)
	stamp, _ := configured.Seat["role_approval"].(map[string]any)
	if by, _ := stamp["by"].(string); !strings.HasPrefix(by, "c-") || stamp["at"] == nil || configured.Seat["phase"] != "requested" {
		t.Fatalf("configured seat = %v", configured.Seat)
	}
	var started testSeatResult
	f.ok(f.post("seat/start", wiringOperator, "start-approved", map[string]any{"seat": seat, "mode": "new", "launch_proof_sha256": wiringHash(proof)}), 200, &started)
	var joined struct{ Intent core.IntentView }
	f.ok(f.post("session/join", wiringBase, "join-approved", map[string]any{"launch_id": started.Launch.ID, "launch_proof": proof,
		"conversation_ref": started.Launch.Conversation, "bearer_sha256": wiringHash("bearer-approved")}), 200, &joined)
	if joined.Intent.State != "awaiting_acknowledgement" {
		t.Fatalf("the approved seat's join waits on %s", joined.Intent.State)
	}
	session := f.mint(joined.Intent, "bearer-approved")
	if view := f.seatStatus(seat); view["bound_session"] != session || view["session_state"] != "idle" || view["conversation_ref"] != started.Launch.Conversation {
		t.Fatalf("seat after the admission = %v", view)
	}
}
