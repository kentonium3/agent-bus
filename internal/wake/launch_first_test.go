package wake

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/cli"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
)

const launchFirstSeat = "example-seat"

// launchFirstRun runs the supervisor with the real client against the fake
// bus, for a profile that already holds a session, until the seat binding is
// read. It returns the requests the bus received up to and including that read,
// the launch proof and the stored bearer file.
func launchFirstRun(t *testing.T, launch string, join func(f *fakeBus, w http.ResponseWriter, req busRequest)) (requests []busRequest, proof string, store bearerFile) {
	t.Helper()
	f := startBus(t, true)
	f.second = time.Second
	config := filepath.Dir(f.local.ConfigFile())
	proof, err := cli.GenerateSecret()
	must(t, err)
	root := filepath.Join(config, "launches", testLaunch)
	must(t, os.MkdirAll(root, 0700))
	must(t, platform.WriteAtomic(filepath.Join(root, "proof"), []byte(proof), 0600))
	session := sessionFixture()
	session["seat"] = launchFirstSeat
	seen := make(chan struct{}, 1)
	f.setHandler(func(w http.ResponseWriter, r *http.Request, req busRequest) {
		switch req.Operation {
		case "session.join":
			if req.Body["channel_confirmation"] == nil {
				join(f, w, req)
				return
			}
		case "session.refresh":
			f.reply(w, req, contract.CodeOK, object{"session": session, "expiry": policyFixture(defaultSeconds, defaultSeconds)})
			return
		case "seat.status":
			f.reply(w, req, contract.CodeOK, object{"seat": object{"id": launchFirstSeat, "hold": false, "bound_session": sessionID,
				"reservation": object{"launch_id": testLaunch, "conversation_ref": conversation}}})
			select {
			case seen <- struct{}{}:
			default:
			}
			return
		}
		<-r.Context().Done() // Everything after the binding read is outside these tests.
	})
	testCtx, stop := testContext(t, t.Context())
	defer stop()
	ctx, cancel := context.WithCancel(testCtx)
	defer cancel()
	s := supervisor{local: f.local, client: cli.NewClient(f.local, nil), conversation: conversation, launch: launch,
		second: time.Second, log: &diagnostic{out: io.Discard}, peer: mcpPeer{out: make(chan outputLine)}}
	done := make(chan contract.Code, 1)
	go func() { done <- s.run(ctx).code }()
	select {
	case <-seen:
	case code := <-done:
		t.Fatalf("attach stopped with %q before it read the seat binding", code)
	case <-testCtx.Done():
		t.Fatal("attach never read the seat binding")
	}
	requests = f.snapshot()
	for i, req := range requests {
		if req.Operation == "seat.status" {
			requests = requests[:i+1]
			break
		}
	}
	cancel()
	awaitEvent(t, testCtx, done, "attach shutdown")
	data, err := os.ReadFile(filepath.Join(config, "bearers.json"))
	must(t, err)
	must(t, json.Unmarshal(data, &store))
	return requests, proof, store
}

type bearerFile struct {
	Sessions []struct{ Session, Bearer string }
	Pending  []struct{ Kind string }
}

func (b bearerFile) sessionPending() (count int) {
	for _, p := range b.Pending {
		if p.Kind == "session" {
			count++
		}
	}
	return count
}

func operations(requests []busRequest) (ops []string) {
	for _, req := range requests {
		ops = append(ops, req.Operation)
	}
	return ops
}

func launchJoin(req busRequest, proof string) bool {
	return req.Operation == "session.join" && req.Body["launch_id"] == testLaunch && req.Body["launch_proof"] == proof &&
		req.Body["workspace_ref"] == nil
}

// TestAttachLaunchFirst is the fixed driver of the slice-1 vectors
// attach-resume-launch-first and attach-reconnect-current-binding (D121, AD-5).
func TestAttachLaunchFirst(t *testing.T) {
	// Risk guarded: a resume launch whose attach refreshes first resumes the
	// away session in place with its old credential, and the seat is never
	// bound (round-1 finding 2). The rotated credential must be saved before
	// it is presented, and the old one never presented after the rotation.
	t.Run("away-new-reservation", func(t *testing.T) {
		joined := session2(t)
		requests, proof, store := launchFirstRun(t, testLaunch, func(f *fakeBus, w http.ResponseWriter, req busRequest) {
			f.reply(w, req, contract.CodeOK, joined)
		})
		if got := operations(requests); len(got) != 2 || got[0] != "session.join" || got[1] != "seat.status" {
			t.Fatalf("requests = %v, want the launch-bound join, then the seat binding read", got)
		}
		first := requests[0]
		if !launchJoin(first, proof) || first.Bearer != sessionBearer {
			t.Fatal("the first authenticated request was not the launch-bound join with its proof and the stored session bearer")
		}
		if len(store.Sessions) != 1 || store.Sessions[0].Session != sessionID || store.Sessions[0].Bearer == sessionBearer {
			t.Fatal("the rotated credential was not saved for the same session")
		}
		sum := sha256.Sum256([]byte(store.Sessions[0].Bearer))
		if hex.EncodeToString(sum[:]) != first.Body["bearer_sha256"] || requests[1].Bearer != store.Sessions[0].Bearer {
			t.Fatal("the binding read did not present the saved, rotated credential")
		}
	})
	// Risk guarded: the persistent MCP configuration presents the launch id
	// again on every attach restart (round-2 finding 2). A restart on the
	// seat's current binding must stay an ordinary reconnect: the same session,
	// the same credential, and never a second join.
	t.Run("current-binding", func(t *testing.T) {
		joins := 0
		requests, proof, store := launchFirstRun(t, testLaunch, func(f *fakeBus, w http.ResponseWriter, req busRequest) {
			joins++
			// MAIN refuses a live session's continuity join before any change.
			f.refuse(w, req, contract.Refuse(contract.CodeForbidden).WithData(map[string]string{"capability": "base"}))
		})
		want := []string{"session.join", "session.refresh", "seat.status"}
		if got := operations(requests); len(got) != len(want) || got[0] != want[0] || got[1] != want[1] || got[2] != want[2] {
			t.Fatalf("requests = %v, want %v", got, want)
		}
		if joins != 1 || !launchJoin(requests[0], proof) {
			t.Fatalf("the launch id was offered %d times, want once", joins)
		}
		for _, req := range requests {
			if req.Bearer != sessionBearer {
				t.Fatalf("%s did not present the stored session credential", req.Operation)
			}
		}
		if len(store.Sessions) != 1 || store.Sessions[0].Session != sessionID || store.Sessions[0].Bearer != sessionBearer || store.sessionPending() != 0 {
			t.Fatal("the refused join changed the stored session or left a pending credential")
		}
	})
}

func session2(t *testing.T) object {
	t.Helper()
	session := sessionFixture()
	session["seat"], session["incarnation"] = launchFirstSeat, 2
	return joinFixture(scopedIntent, "joined", scopeFixture, []object{}, nil, session)
}

// Risk guarded: the join-first order must not reach an attach that names no
// launch (T017 "no launch id"): every provider reconnects this way.
func TestAttachWithoutLaunchRefreshesFirst(t *testing.T) {
	requests, _, store := launchFirstRun(t, "", func(f *fakeBus, w http.ResponseWriter, req busRequest) {
		t.Error("an attach with no launch id sent a join")
		f.reply(w, req, contract.CodeStateConflict, nil)
	})
	if got := operations(requests); len(got) != 2 || got[0] != "session.refresh" || got[1] != "seat.status" {
		t.Fatalf("requests = %v, want the refresh, then the seat binding read", got)
	}
	if store.Sessions[0].Bearer != sessionBearer {
		t.Fatal("an ordinary reconnect changed the stored credential")
	}
}

// Risk guarded: a rotation that was sent but never confirmed owns the session's
// next credential. Attach must recover it before it offers the launch, and
// must not start a second rotation over it (T017 "pending credential recovery").
func TestAttachLaunchKeepsPendingRecovery(t *testing.T) {
	recovered := session2(t)
	var recoveries, joins int
	local, config, _ := startLocal(t)
	makeOwnerDirs(t, config)
	raw, err := json.Marshal(recovered)
	must(t, err)
	refresh, err := json.Marshal(object{"session": recovered["session"]})
	must(t, err)
	seatView, err := json.Marshal(object{"seat": object{"id": launchFirstSeat, "hold": false, "bound_session": sessionID,
		"reservation": object{"launch_id": testLaunch, "conversation_ref": conversation}}})
	must(t, err)
	testCtx, stop := testContext(t, t.Context())
	defer stop()
	ctx, cancel := context.WithCancel(testCtx)
	defer cancel()
	var order []string
	seen := make(chan struct{}, 1)
	client := continuityTestClient{
		bind: func(ctx context.Context, _ string) (context.Context, error) { return ctx, nil },
		recover: func(context.Context) (cli.Reply, error) {
			recoveries++
			order = append(order, "recover")
			return cli.Reply{Code: contract.CodeOK, Status: "ok", Operation: "session.join", Data: raw}, nil
		},
		rejoin: func(context.Context) (cli.Reply, error) {
			joins++
			return cli.Reply{Code: contract.CodeStateConflict}, nil
		},
		wakeTestClient: wakeTestClient{call: func(ctx context.Context, req cli.Request) (cli.Reply, error) {
			order = append(order, req.Operation)
			switch req.Operation {
			case "session.refresh":
				return cli.Reply{Code: contract.CodeOK, Data: refresh}, nil
			case "seat.status":
				select {
				case seen <- struct{}{}:
				default:
				}
				return cli.Reply{Code: contract.CodeOK, Data: seatView}, nil
			}
			<-ctx.Done()
			return cli.Reply{}, ctx.Err()
		}},
	}
	writeBusBearers(t, config, "https://bus.example.test", nil, true)
	s := supervisor{local: local, client: client, conversation: conversation, launch: testLaunch,
		second: time.Second, log: &diagnostic{out: io.Discard}, peer: mcpPeer{out: make(chan outputLine)}}
	done := make(chan contract.Code, 1)
	go func() { done <- s.run(ctx).code }()
	select {
	case <-seen:
	case code := <-done:
		t.Fatalf("attach stopped with %q before it read the seat binding", code)
	case <-testCtx.Done():
		t.Fatal("attach never read the seat binding")
	}
	cancel()
	awaitEvent(t, testCtx, done, "attach shutdown")
	if recoveries != 1 || joins != 0 || len(order) < 3 || order[0] != "recover" || order[1] != "session.refresh" || order[2] != "seat.status" {
		t.Fatalf("calls = %v with %d joins, want the recovery, the refresh and the binding read, and no join", order, joins)
	}
}

// Risk guarded: a refresh after a refused launch join brings an away session
// back live with its old credential while no provider is bound to the seat
// (review round 1). Only the bus's refusal of a live session's join, forbidden
// with capability base, is followed by a refresh. The reconnect hint keeps its
// own path, and every other refusal ends attach with its code and command.
func TestAttachLaunchFirstRefusalRouting(t *testing.T) {
	const command = "agent-bus seat status --seat " + launchFirstSeat
	data := func(v object) json.RawMessage {
		raw, err := json.Marshal(v)
		must(t, err)
		return raw
	}
	session := sessionFixture()
	session["seat"] = launchFirstSeat
	reservation := object{"launch_id": testLaunch, "conversation_ref": conversation}
	seatView := data(object{"seat": object{"id": launchFirstSeat, "hold": false, "bound_session": sessionID, "reservation": reservation}})
	joined := continuityReply(t, contract.CodeOK, joinFixture(scopedIntent, "joined", scopeFixture, nil, nil, session))
	for _, tc := range []struct {
		name             string
		refusal          cli.Reply
		joins, refreshes int
		end              contract.Code // "" when attach goes on to read the seat binding
	}{
		{"state_conflict", cli.Reply{Code: contract.CodeStateConflict, Command: command}, 1, 0, contract.CodeStateConflict},
		{"not_member", cli.Reply{Code: contract.CodeNotMember, Command: command}, 1, 0, contract.CodeNotMember},
		{"unauthenticated", cli.Reply{Code: contract.CodeUnauthenticated, Command: command}, 1, 0, contract.CodeUnauthenticated},
		{"forbidden-other-capability", cli.Reply{Code: contract.CodeForbidden, Command: command, Data: data(object{"capability": "session"})}, 1, 0, contract.CodeForbidden},
		{"forbidden-base", cli.Reply{Code: contract.CodeForbidden, Data: data(object{"capability": "base"})}, 1, 1, ""},
		// The bus hints a gone or retired session on its verified binding, and an
		// away one too once the server extends the hint. The client reads the
		// hint alone, so both take the same path.
		{"gone-current-binding-hint", cli.Reply{Code: contract.CodeStateConflict, Data: data(object{"launch": reservation})}, 2, 0, ""},
		{"away-current-binding-hint", cli.Reply{Code: contract.CodeStateConflict, Command: command, Data: data(object{"launch": reservation})}, 2, 0, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			local, config, _ := startLocal(t)
			makeOwnerDirs(t, config)
			writeBusBearers(t, config, "https://bus.example.test", nil, true)
			proof, err := cli.GenerateSecret()
			must(t, err)
			root := filepath.Join(config, "launches", testLaunch)
			must(t, os.MkdirAll(root, 0700))
			must(t, platform.WriteAtomic(filepath.Join(root, "proof"), []byte(proof), 0600))
			testCtx, stop := testContext(t, t.Context())
			defer stop()
			ctx, cancel := context.WithCancel(testCtx)
			defer cancel()
			var joins, refreshes int
			seen := make(chan struct{}, 1)
			client := continuityTestClient{
				bind:    func(ctx context.Context, _ string) (context.Context, error) { return ctx, nil },
				recover: func(context.Context) (cli.Reply, error) { return cli.Reply{}, nil },
				rejoin: func(context.Context) (cli.Reply, error) {
					if joins++; joins == 1 {
						return tc.refusal, nil
					}
					return joined, nil
				},
				wakeTestClient: wakeTestClient{call: func(ctx context.Context, req cli.Request) (cli.Reply, error) {
					switch req.Operation {
					case "session.refresh":
						refreshes++
						return cli.Reply{Code: contract.CodeOK, Data: data(object{"session": session})}, nil
					case "seat.status":
						select {
						case seen <- struct{}{}:
						default:
						}
						return cli.Reply{Code: contract.CodeOK, Data: seatView}, nil
					}
					<-ctx.Done()
					return cli.Reply{}, ctx.Err()
				}},
			}
			s := supervisor{local: local, client: client, conversation: conversation, launch: testLaunch,
				second: time.Second, log: &diagnostic{out: io.Discard}, peer: mcpPeer{out: make(chan outputLine)}}
			done := make(chan terminal, 1)
			go func() { done <- s.run(ctx) }()
			var end terminal
			select {
			case <-seen:
				if tc.end != "" {
					t.Error("attach went on to the seat binding after a refusal that ends it")
				}
				cancel()
				awaitEvent(t, testCtx, done, "attach shutdown")
			case end = <-done:
				if tc.end == "" {
					t.Fatalf("attach stopped with %q before it read the seat binding", end.code)
				}
				if end.code != tc.end || end.command != command {
					t.Errorf("attach ended with %q and command %q, want the refusal's own %q and %q", end.code, end.command, tc.end, command)
				}
			case <-testCtx.Done():
				t.Fatal("attach neither stopped nor read the seat binding")
			}
			if joins != tc.joins || refreshes != tc.refreshes {
				t.Errorf("%d joins and %d refreshes, want %d and %d", joins, refreshes, tc.joins, tc.refreshes)
			}
		})
	}
}
