package cli

import (
	"bytes"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/contracttest/load"
	"github.com/kentonium3/agent-bus/internal/platform"
)

// listBus is an in-process bus that answers the status menu, a seat's status
// and a seat's questions in the server's shapes (D126). It counts what else
// it is asked.
type listBus struct {
	t         *testing.T
	local     *Local
	seats     []map[string]any
	pending   map[string][]map[string]any // a seat's questions
	menus     []string                    // the query of every menu read
	forbidden bool                        // the menu's answer to a credential that is not the operator's
	older     bool                        // Refuse the all member, as a server before D126 does.
	writes    int                         // requests that are not one of the three reads
	stderr    bytes.Buffer
}

func newListBus(t *testing.T, seats ...map[string]any) *listBus {
	t.Helper()
	bus := &listBus{t: t, seats: seats, pending: map[string][]map[string]any{}}
	bus.local = wpFake(t, bus.serve).local
	previous := readDial
	readDial = writeDial
	t.Cleanup(func() { readDial = previous })
	return bus
}

func (bus *listBus) serve(req *http.Request) (int, []byte) {
	query := req.URL.Query()
	switch {
	case req.Method == http.MethodGet && req.URL.Path == "/v1/seat/questions":
		return 200, wpOK("seat.questions", map[string]any{"questions": append([]map[string]any{}, bus.pending[query.Get("seat")]...)})
	case req.Method == http.MethodGet && req.URL.Path == "/v1/seat/status" && query.Get("menu") == "true":
		bus.menus = append(bus.menus, req.URL.RawQuery)
		if bus.older && query.Has("all") { // A server before D126 knows no all member.
			return 400, contract.RefusalEnvelope("seat.status", contract.Refuse(contract.CodeRequestInvalid))
		}
		if bus.forbidden {
			return 403, contract.RefusalEnvelope("seat.status", contract.Refuse(contract.CodeForbidden).WithData(map[string]string{"capability": "operator"}))
		}
		choices := []map[string]any{}
		for _, seat := range bus.seats {
			if seat["state"] != "retired" || query.Get("all") == "true" {
				choices = append(choices, map[string]any{"number": len(choices) + 1, "seat": seat})
			}
		}
		return 200, wpOK("seat.status", map[string]any{"fallback": query.Get("project") == "", "choices": choices})
	case req.Method == http.MethodGet && req.URL.Path == "/v1/seat/status":
		for _, seat := range bus.seats {
			if seat["id"] == query.Get("seat") {
				return 200, wpOK("seat.status", map[string]any{"seat": seat})
			}
		}
		return 404, wpRefused("seat.status", contract.CodeNotFound)
	}
	bus.writes++
	return 409, wpRefused("seat.start", contract.CodeStateConflict)
}

// run drives the CLI's normal entry with the local commands a release build has.
func (bus *listBus) run(args ...string) (int, string) {
	var out bytes.Buffer
	bus.stderr.Reset()
	exit := MainWithHandlers(args, nil, &out, &bus.stderr, LocalHandlers(nil, nil, nil, nil, nil, nil))
	return exit, out.String()
}

// listSeat is a seat as an operator's status and menu reads serve it.
func listSeat(id, state, phase, backend string, session, reach any, questions int) map[string]any {
	return map[string]any{"id": id, "project": "project", "role": "worker", "machine": "node", "backend": backend, "provider": "claude_code",
		"workspace": "/example/" + id, "state": state, "hold": state == "paused", "hold_epoch": 2, "reservation": nil, "bound_session": nil,
		"readiness": nil, "autostart": false, "role_approval": nil, "operator_profile": nil, "conversation_ref": "conversation-" + id,
		"phase": phase, "session_state": session, "questions": questions, "reach": reach}
}

func listCommand(command string) map[string]any {
	return map[string]any{"runs_on": "node", "shell": "posix", "profile_prefix": "", "command": command}
}

func listQuestion(seat, id string) map[string]any {
	choice := listCommand("agent-bus start --seat " + seat + " --new")
	choice["number"], choice["label"], choice["approver"], choice["navigation"] = 1, "Start a new conversation on this seat", "operator", false
	return map[string]any{"id": id, "seat": seat, "kind": "session_lost", "prompt": "The seat's session is lost.", "since": "2026-01-01T00:00:00.000Z", "choices": []any{choice}}
}

type listReply struct {
	Code string
	Data struct {
		Seats []struct {
			ID, Phase string
			Session   *string `json:"session_state"`
			Questions *int
			Reach     json.RawMessage
		}
		Seat      struct{ Phase string }
		Questions []json.RawMessage
	}
}

func decodeList(t *testing.T, stdout string) (reply listReply) {
	t.Helper()
	if err := json.Unmarshal([]byte(stdout), &reply); err != nil {
		t.Fatalf("output %q: %v", stdout, err)
	}
	return reply
}

// Risk guarded (FR-004, FR-005, FR-008, D126; vector entry-list): the operator's
// one view of every seat drops a seat, shows a retired one unasked, loses a
// row's phase, session state, question count or reach, or prints a reach
// that cannot be run where it says; or the printed attach starts a launch.
// The server derives the rows (membership's TestSeatQuestionProjection); this
// test owns what the CLI asks for and what it shows.
func TestSeatListAndStatusPhases(t *testing.T) {
	pkg, findings := load.Load("../../docs/design/slice-4-contracts")
	if len(findings) != 0 {
		t.Fatal(findings)
	}
	schema, err := load.NewCompiler(pkg).Compile("urn:agent-bus:contract:cli.seat.list.response:1")
	if err != nil {
		t.Fatal(err)
	}
	valid := func(t *testing.T, stdout string) {
		t.Helper()
		var envelope any
		if err := json.Unmarshal([]byte(stdout), &envelope); err != nil {
			t.Fatal(err)
		}
		if err := schema.Validate(envelope); err != nil {
			t.Fatalf("seat list reply: %v\n%s", err, stdout)
		}
	}
	start := func(id string) map[string]any { return listCommand("agent-bus start --seat " + id) }

	t.Run("phases", func(t *testing.T) {
		rows := []struct {
			state, phase string
			session      any
			questions    int
		}{
			{"vacant", "requested", nil, 0}, {"starting", "launched", nil, 1}, {"ready", "enrolled", "idle", 0},
			{"paused", "paused", "away", 0}, {"uncertain", "uncertain", "gone", 2}, {"retired", "retired", "retired", 1},
		}
		var seats []map[string]any
		for _, row := range rows {
			seats = append(seats, listSeat(row.state, row.state, row.phase, "terminal", row.session, start(row.state), row.questions))
		}
		bus := newListBus(t, seats...)
		for _, row := range rows {
			for n := range row.questions {
				bus.pending[row.state] = append(bus.pending[row.state], listQuestion(row.state, row.state+":"+strings.Repeat("0", n+1)))
			}
		}
		for _, all := range []bool{false, true} {
			args, want, query := []string{"seat", "list", "--json"}, rows[:5], "menu=true"
			if all {
				args, want, query = append(args, "--all"), rows, "all=true&menu=true"
			}
			exit, stdout := bus.run(args...)
			reply := decodeList(t, stdout)
			if exit != 0 || reply.Code != "ok" || len(reply.Data.Seats) != len(want) || bus.menus[len(bus.menus)-1] != query {
				t.Fatalf("seat list (all %t) exited %d after the read %q: %s", all, exit, bus.menus, stdout)
			}
			valid(t, stdout)
			for i, row := range want {
				got := reply.Data.Seats[i]
				_, read := bus.run("seat", "questions", "--seat", row.state, "--json")
				_, status := bus.run("seat", "status", "--seat", row.state, "--json")
				session, _ := row.session.(string)
				if got.ID != row.state || got.Phase != row.phase || (got.Session == nil) != (row.session == nil) || got.Session != nil && *got.Session != session ||
					got.Questions == nil || *got.Questions != len(decodeList(t, read).Data.Questions) || decodeList(t, status).Data.Seat.Phase != row.phase {
					t.Errorf("row %d = %+v, want %+v with the count of its own questions read (%s)", i, got, row, read)
				}
			}
		}
		// Plain output is one line a seat.
		exit, plain := bus.run("seat", "list", "--all")
		lines := strings.Split(strings.TrimSuffix(plain, "\n"), "\n")
		if exit != 0 || len(lines) != len(rows) || !strings.HasPrefix(lines[4], "uncertain  uncertain  gone  questions: 2  ") ||
			!strings.HasSuffix(lines[4], "on node: agent-bus start --seat uncertain") || !strings.HasPrefix(lines[0], "vacant  requested  none  questions: 0  ") {
			t.Fatalf("plain list exited %d:\n%s", exit, plain)
		}
		// A row without its count or reach is an older server's: nothing is guessed.
		delete(bus.seats[0], "questions")
		if exit, stdout := bus.run("seat", "list", "--json"); exit == 0 || decodeList(t, stdout).Code != "response_invalid" {
			t.Fatalf("a row with no question count exited %d: %s", exit, stdout)
		} else {
			valid(t, stdout) // the refusal is one the frozen list schema allows
		}
		// The same older server refuses the all member that --all sends.
		bus.older = true
		if exit, stdout := bus.run("seat", "list", "--all", "--json"); exit == 0 || decodeList(t, stdout).Code != "request_invalid" {
			t.Fatalf("--all against an older server exited %d: %s", exit, stdout)
		} else {
			valid(t, stdout)
		}
		bus.older = false
		// The server refuses any credential but the operator's, and the list says so.
		bus.forbidden = true
		if exit, stdout := bus.run("seat", "list", "--json"); exit != contract.ExitCode(contract.CodeForbidden) || !strings.Contains(stdout, `"capability":"operator"`) {
			t.Fatalf("a refused menu read exited %d: %s", exit, stdout)
		}
		// A session-only profile holds no operator credential. The menu is the
		// operator's, so the list sends nothing and says which credential is
		// missing (US2.4 as corrected 2026-12-24; KL-3). The reply is the plain
		// one: its schema's profile and command wait on entry-credential.
		if err := bus.local.updateBearers(func(st *bearerStore) error {
			st.Operator = nil
			st.Sessions = append(st.Sessions, sessionEntry{wpConversation, wpSession, "project", "worker", "example-session", ""})
			return nil
		}); err != nil {
			t.Fatal(err)
		}
		sent := len(bus.menus)
		exit, stdout := bus.run("seat", "list", "--json")
		if exit != contract.ExitCode(contract.CodeCredentialMissing) || decodeList(t, stdout).Code != "credential_missing" || len(bus.menus) != sent {
			t.Fatalf("a session-only profile's list exited %d after %d menu reads: %s", exit, len(bus.menus)-sent, stdout)
		}
		if bus.writes != 0 {
			t.Fatalf("the list sent %d requests that are not reads", bus.writes)
		}
	})

	t.Run("reach", func(t *testing.T) {
		prefixed := "XDG_CONFIG_HOME=/team/config XDG_STATE_HOME=/team/state"
		attach := map[string]any{"runs_on": "node", "shell": "posix", "profile_prefix": prefixed, "command": prefixed + " agent-bus seat attach --seat detached"}
		terminal := map[string]any{"runs_on": "node", "command": nil, "label": "The foreground terminal on node"}
		live := listSeat("live", "ready", "enrolled", "attended", "idle", terminal, 0)
		live["reservation"] = map[string]any{"launch_id": seatBusLaunch, "conversation_ref": "conversation-live", "mode": "new", "dispatch": "completed", "process": "alive",
			"reserved_at": "2026-01-01T00:00:00.000Z", "join_deadline": "2026-01-01T00:00:30.000Z"}
		hosted := listSeat("hosted", "vacant", "requested", "hosted", nil, nil, 0)
		hosted["workspace"] = nil
		// The reader's machine is "example": every reach still names the seat's.
		bus := newListBus(t, listSeat("detached", "ready", "enrolled", "terminal", "working", attach, 0), live,
			listSeat("stopped", "vacant", "requested", "attended", "away", start("stopped"), 0), hosted)
		exit, stdout := bus.run("seat", "list", "--json")
		reply := decodeList(t, stdout)
		if exit != 0 || len(reply.Data.Seats) != 4 {
			t.Fatalf("seat list exited %d: %s", exit, stdout)
		}
		valid(t, stdout)
		for i, want := range []any{attach, terminal, start("stopped"), nil} {
			if got := string(reply.Data.Seats[i].Reach); got != string(jsonValue(want)) {
				t.Errorf("reach of %s = %s, want %s", reply.Data.Seats[i].ID, got, jsonValue(want))
			}
		}
		_, plain := bus.run("seat", "list")
		lines := strings.Split(strings.TrimSuffix(plain, "\n"), "\n")
		if len(lines) != 4 || !strings.HasSuffix(lines[0], "on node: "+prefixed+" agent-bus seat attach --seat detached") ||
			!strings.HasSuffix(lines[1], "  The foreground terminal on node") || !strings.HasSuffix(lines[2], "on node: agent-bus start --seat stopped") ||
			!strings.HasSuffix(lines[3], "  no reach") {
			t.Fatalf("plain list:\n%s", plain)
		}
	})

	// The printed reach of an occupied detached seat, run on its machine,
	// opens the seat's current terminal target and starts nothing.
	t.Run("attach", func(t *testing.T) {
		if runtime.GOOS != "linux" && runtime.GOOS != "darwin" {
			t.Skip("the launch child runs on Linux and macOS")
		}
		seat := listSeat("desk", "ready", "enrolled", "terminal", "idle", listCommand("agent-bus seat attach --seat desk"), 0)
		seat["machine"] = "example" // this CLI's machine
		seat["reservation"] = map[string]any{"launch_id": seatBusLaunch, "conversation_ref": "conversation-desk", "mode": "new", "dispatch": "completed", "process": "alive",
			"reserved_at": "2026-01-01T00:00:00.000Z", "join_deadline": "2026-01-01T00:00:30.000Z"}
		bus := newListBus(t, seat)
		// The journal's target runs through an account switch, which stands in
		// for the launch child and records what it was given.
		dir := t.TempDir()
		record, script := filepath.Join(dir, "argv"), filepath.Join(dir, "switch")
		if err := os.WriteFile(script, []byte("#!/bin/sh\nprintf '%s\\n' \"$@\" > "+record+"\n"), 0700); err != nil {
			t.Fatal(err)
		}
		cfg, err := bus.local.ReadConfig()
		if err != nil {
			t.Fatal(err)
		}
		root, err := os.ReadFile(cfg.TrustRootFile)
		if err != nil {
			t.Fatal(err)
		}
		account := "example-account"
		cfg.LaunchAccount, cfg.AccountSwitchProgram = &account, script
		if err := bus.local.WriteConfig(cfg, root); err != nil {
			t.Fatal(err)
		}
		path, err := bus.local.stateFile("launches", seatBusLaunch, ".journal", true)
		if err != nil {
			t.Fatal(err)
		}
		journal := jsonValue(map[string]any{"schema_version": 1, "launch_id": seatBusLaunch, "attempt": "exampleattempt", "hold_epoch": 2, "boot_id": "example-boot",
			"dispatch_end": map[string]string{"outcome": "completed", "observed_at": contract.FormatTime(time.Now().UTC())},
			"target":       map[string]string{"account": account, "switch_program": script, "endpoint": "example-endpoint"}})
		if err := platform.WriteAtomic(path, journal, 0600); err != nil {
			t.Fatal(err)
		}
		exit, stdout := bus.run("seat", "attach", "--seat", "desk")
		argv, _ := os.ReadFile(record)
		given := strings.Split(strings.TrimSuffix(string(argv), "\n"), "\n")
		at := slices.Index(given, "--attach")
		if exit != 0 || at < 0 || !slices.Equal(given[at:], []string{"--attach", "desk", seatBusLaunch, "example-endpoint"}) || bus.writes != 0 {
			t.Fatalf("seat attach exited %d with %d writes; the child was given %q: %s%s", exit, bus.writes, given, stdout, bus.stderr.String())
		}
	})
}
