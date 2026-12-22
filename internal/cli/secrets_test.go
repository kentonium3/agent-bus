package cli

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/platform"
)

func wpSingleAttempt(t *testing.T, l *Local) attemptRecord {
	t.Helper()
	entries, err := os.ReadDir(filepath.Dir(l.attemptFile("")))
	if err != nil || len(entries) != 1 {
		t.Fatal("expected exactly one attempt")
	}
	a, err := l.readAttempt(strings.TrimSuffix(entries[0].Name(), ".json"))
	if err != nil {
		t.Fatal(err)
	}
	return a
}

func wpBody(t *testing.T, r *http.Request) map[string]json.RawMessage {
	t.Helper()
	var body map[string]json.RawMessage
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		t.Error(err)
	}
	return body
}

func TestIssueCrashPublications(t *testing.T) {
	for _, stage := range []string{"pending_unrecorded", "pending", "recorded", "sent", "promoted", "settled"} {
		t.Run(stage, func(t *testing.T) {
			var requests int
			var secretHash, key string
			f := wpFake(t, func(r *http.Request) (int, []byte) {
				requests++
				hash := fieldString(wpBody(t, r), "bearer_sha256")
				if requests == 1 {
					secretHash, key = hash, r.Header.Get("Idempotency-Key")
				} else if secretHash != hash || key != r.Header.Get("Idempotency-Key") {
					t.Error("issuance replay changed credential hash or key")
				}
				return 201, wpOK("identity.issue", map[string]any{"registration": map[string]any{
					"id": wpBase, "max_registrations": 1, "uses": 0, "expires_at": "example", "status": "active",
				}})
			})
			path := filepath.Join(t.TempDir(), "registration")
			crashWP12At(t, stage, func() {
				wpMain(t, "", "identity", "issue", "--max-registrations", "1", "--expires-in-seconds", "60", "--secret-out", path)
			})
			restart := NewLocal(f.local.configDir, f.local.stateDir)
			switch stage {
			case "pending_unrecorded":
				if _, err := restart.InstallOperator(ProvisioningTuple{f.config.Origin, f.config.Hat, sha256Hex(f.ca)}, "example-operator"); err != nil {
					t.Fatal(err)
				}
				st, err := restart.loadBearers()
				if err != nil || requests != 0 || len(st.Pending) != 0 {
					t.Fatal("interrupted preparation survived sweep")
				}
				return
			case "settled":
				if _, err := os.Stat(path); err != nil {
					t.Fatal("settled without publishing secret")
				}
			default:
				a := wpSingleAttempt(t, restart)
				reply, err := NewClient(restart, nil).ReplayAttempt(context.Background(), a.Ref)
				if err != nil || reply.Code != contract.CodeOK {
					t.Fatalf("replay failed after %s with code %s, error %v", stage, reply.Code, err)
				}
				wpAssertRedacted(t, reply.Raw, "", key, "example-operator", path)
			}
			data, err := platform.ReadOwnerFile(path)
			if err != nil || sha256Hex([]byte(strings.TrimSuffix(string(data), "\n"))) != secretHash {
				t.Fatal("wrong or unsafe secret publication")
			}
			st, err := restart.loadBearers()
			entries, listErr := os.ReadDir(filepath.Dir(restart.attemptFile("")))
			if err != nil || listErr != nil || len(entries) != 0 || len(st.Pending) != 0 {
				t.Fatal("settlement left local recovery state")
			}
		})
	}
}

func TestRegisterLostReplyValidatesRetainedFile(t *testing.T) {
	secret := strings.Repeat("R", 43)
	var requests int
	var prospective, key string
	f := wpFake(t, func(r *http.Request) (int, []byte) {
		requests++
		body := wpBody(t, r)
		if r.Header.Get("Authorization") != "Bearer "+secret || fieldString(body, "machine") != "example" {
			t.Error("registration did not use retained input")
		}
		if requests == 1 {
			prospective, key = fieldString(body, "bearer_sha256"), r.Header.Get("Idempotency-Key")
			return 0, nil
		}
		if prospective != fieldString(body, "bearer_sha256") || key != r.Header.Get("Idempotency-Key") {
			t.Error("registration replay changed wire intent")
		}
		return 201, wpOK("identity.register", map[string]any{
			"agent": core.AgentView{ID: wpAgent, CapabilitiesDeclared: []string{}},
			"base":  map[string]any{"id": wpBase, "audience": map[string]string{"origin": "example", "hat": "example"}},
		})
	})
	path := filepath.Join(t.TempDir(), "registration")
	write := func(content string) {
		t.Helper()
		if err := platform.WriteAtomic(path, []byte(content), 0600); err != nil {
			t.Fatal(err)
		}
	}
	write(secret + "\n")
	exit, raw, stderr := wpMain(t, "", "identity", "register", "--registration-secret-file", path, "--provider", "example", "--model", "example")
	a := wpAttempt(t, f.local, raw)
	if exit != 3 || a.Local.RegistrationDigest == nil || *a.Local.RegistrationDigest != sha256Hex([]byte(secret+"\n")) {
		t.Fatal("first registration did not retain file digest")
	}
	wpAssertRedacted(t, raw, stderr, secret, key, path)
	write(secret)
	exit, raw, stderr = wpMain(t, "", "identity", "register", "--attempt", a.Ref)
	if exit != 2 || requests != 1 || !strings.Contains(string(raw), "credential_missing") {
		t.Fatal("changed file authenticated replay")
	}
	wpAssertRedacted(t, raw, stderr, secret, key, path)
	write(secret + "\n")
	exit, raw, stderr = wpMain(t, "", "identity", "register", "--attempt", a.Ref)
	st, err := f.local.loadBearers()
	if exit != 0 || requests != 2 || err != nil || st.Base == nil ||
		sha256Hex([]byte(st.Base.Bearer)) != prospective || len(st.Pending) != 0 {
		t.Fatal("registration did not promote retained secret")
	}
	wpAssertRedacted(t, raw, stderr, secret, key, st.Base.Bearer, path)
}

func wpAddPending(t *testing.T, l *Local, name string) {
	t.Helper()
	conversation := "conversation-" + name
	if err := l.mutateBearers(func(st *bearerStore) (bool, error) {
		st.Pending = append(st.Pending, pendingEntry{Attempt: name, Kind: "session", Intent: &wpIntent, ConversationRef: &conversation, Bearer: "example-pending"})
		return true, nil
	}); err != nil {
		t.Fatal(err)
	}
}

func TestWP12ConcurrentConversations(t *testing.T) {
	if args := os.Args; len(args) >= 4 && args[len(args)-4] == "wp12-helper" {
		t.Setenv("HOME", t.TempDir())
		t.Setenv("XDG_CONFIG_HOME", t.TempDir())
		t.Setenv("XDG_STATE_HOME", t.TempDir())
		wpAddPending(t, NewLocal(args[len(args)-3], args[len(args)-2]), args[len(args)-1])
		return
	}
	l := localFixture(t)
	t.Setenv("HOME", t.TempDir())
	if _, err := l.InstallOperator(ProvisioningTuple{"https://bus.example.test", "example", strings.Repeat("9", 64)}, "example-operator"); err != nil {
		t.Fatal(err)
	}
	binary, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	child := exec.Command(binary, "-test.run=^TestWP12ConcurrentConversations$", "--", "wp12-helper", l.configDir, l.stateDir, "childone")
	child.Stdout, child.Stderr = io.Discard, io.Discard
	if err := child.Start(); err != nil {
		t.Fatal(err)
	}
	var group sync.WaitGroup
	for _, name := range []string{"parentone", "parenttwo"} {
		group.Go(func() { wpAddPending(t, NewLocal(l.configDir, l.stateDir), name) })
	}
	group.Wait()
	if err := child.Wait(); err != nil {
		t.Fatal(err)
	}
	st, err := l.loadBearers()
	if err != nil || len(st.Pending) != 3 {
		t.Fatal("a concurrent conversation update was lost")
	}
	for _, want := range []string{"childone", "parentone", "parenttwo"} {
		if !slices.ContainsFunc(st.Pending, func(p pendingEntry) bool { return p.Attempt == want }) {
			t.Error("expected concurrent entry missing")
		}
	}
}

func TestAdoptJoinCandidateMatchesExactBinding(t *testing.T) {
	dir := t.TempDir()
	l := NewLocal(filepath.Join(dir, "config"), filepath.Join(dir, "state"))
	conversation, other := "conversation", "other"
	a, b := "j-00000000000000000000000001", "j-00000000000000000000000002"
	predecessor := "s-00000000000000000000000001"
	entry := func(attempt string, ref, id, previous *string) pendingEntry {
		return pendingEntry{Attempt: attempt, Kind: "session", ConversationRef: ref,
			Intent: id, ReplacesSession: previous, Bearer: "example-candidate"}
	}
	pending := []pendingEntry{
		entry("other1", &other, &b, nil),
		entry("rejoin1", &conversation, &b, &predecessor),
		entry("older11", &conversation, &a, nil),
		entry("older22", &conversation, &a, nil),
	}
	if err := l.updateBearers(func(st *bearerStore) error {
		st.Origin, st.Hat, st.TrustRootSHA256 = "https://bus.example.test", "example", strings.Repeat("0", 64)
		st.Pending = pending
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(l.attemptFile("older22")), 0700); err != nil {
		t.Fatal(err)
	}
	if err := platform.WriteAtomic(l.attemptFile("older22"), []byte("{}"), 0600); err != nil {
		t.Fatal(err)
	}
	if found, err := l.AdoptJoinCandidate(conversation, b, "", a); found || err != nil {
		t.Fatalf("different conversation or predecessor matched: %t, %v", found, err)
	}
	if found, err := l.AdoptJoinCandidate(conversation, b, predecessor, a); !found || err != nil {
		t.Fatalf("exact continuity candidate missing: %t, %v", found, err)
	}
	if err := l.updateBearers(func(st *bearerStore) error {
		st.Pending = append(st.Pending, entry("newest1", &conversation, &b, nil))
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if found, err := l.AdoptJoinCandidate(conversation, b, "", a); !found || err != nil {
		t.Fatalf("exact initial-join candidate missing: %t, %v", found, err)
	}
	st, err := l.loadBearers()
	if err != nil {
		t.Fatal(err)
	}
	if st.pending("older11") != nil || st.pending("older22") == nil || st.pending("newest1") == nil ||
		st.pending("other1") == nil || st.pending("rejoin1") == nil {
		t.Fatal("retirement did not preserve candidates with a different binding or an unresolved attempt")
	}
}

func TestPrepareMenuPollPreservesScopedCandidateOrder(t *testing.T) {
	for _, variant := range []string{"settled", "unresolved"} {
		t.Run(variant, func(t *testing.T) {
			l := localFixture(t)
			t.Setenv("HOME", t.TempDir())
			cfg := configFixture()
			conversation := "example-conversation"
			menu, scoped := "j-"+strings.Repeat("1", 26), "j-"+strings.Repeat("2", 26)
			old := pendingEntry{Attempt: "exampleold", Kind: "session", ConversationRef: &conversation,
				Intent: &menu, Bearer: "example-menu"}
			newer := pendingEntry{Attempt: "examplenewer", Kind: "session", ConversationRef: &conversation,
				Intent: &scoped, Scope: &JoinScope{Project: "example", Role: "worker"}, Bearer: "example-scoped"}
			if err := l.updateBearers(func(st *bearerStore) error {
				st.Origin, st.Hat, st.TrustRootSHA256 = cfg.Origin, cfg.Hat, strings.Repeat("0", 64)
				st.Pending = []pendingEntry{old, newer}
				return nil
			}); err != nil {
				t.Fatal(err)
			}
			st, err := l.loadBearers()
			if err != nil {
				t.Fatal(err)
			}
			cmd, _ := commandFor("session.join")
			run := writeRun{client: NewClient(l, nil), cmd: cmd, store: st, attempt: attemptRecord{
				Version: 1, Operation: cmd.operation, Key: "examplepoll12345",
				Created: contract.FormatTime(time.Now()), Scope: attemptScope{Origin: cfg.Origin, Conversation: &conversation},
			}}
			run.attempt.Ref, err = l.newReference()
			if err != nil {
				t.Fatal(err)
			}
			if variant == "unresolved" {
				if err := platform.WriteAtomic(l.attemptFile(old.Attempt), []byte("{}"), 0600); err != nil {
					t.Fatal(err)
				}
			}
			req, err := AttachPollRequest(conversation, menu)
			if err != nil {
				t.Fatal(err)
			}
			var body map[string]json.RawMessage
			if err := json.Unmarshal(req.Body, &body); err != nil {
				t.Fatal(err)
			}
			if ok, err := run.prepareSecret(writeCommand{Request: req}, cfg, body); err != nil || !ok {
				t.Fatalf("prepare menu poll returned %v, %v", ok, err)
			}
			st, err = l.loadBearers()
			if err != nil {
				t.Fatal(err)
			}
			want := []string{run.attempt.Ref, newer.Attempt}
			if variant == "unresolved" {
				want = append([]string{old.Attempt}, want...)
			}
			var got []string
			for _, p := range st.Pending {
				got = append(got, p.Attempt)
			}
			if !slices.Equal(got, want) {
				t.Fatal("poll preparation moved A behind B or lost an unresolved entry")
			}
			state, err := l.ReadConversation(conversation)
			if err != nil || state.Intent != scoped {
				t.Fatalf("restart selected %q, want B, error %v", state.Intent, err)
			}
		})
	}
}

func TestAttachContinuityVerifiesBeforePromotion(t *testing.T) {
	for _, scenario := range []struct {
		name           string
		replay         bool
		restart        bool
		fallback       bool
		replaceID      bool
		replaceSession bool
	}{
		{name: "joined"},
		{name: "lost_joined_base_recovery", replay: true, fallback: true},
		{name: "fresh_replacement_intent", replaceID: true},
		{name: "retained_replacement_intent", replay: true, replaceID: true},
		{name: "startup_retained_replacement_intent", replay: true, restart: true, replaceID: true},
		{name: "replacement_membership", replaceSession: true},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			scope := &JoinScope{Project: "project", Role: "worker"}
			policy := map[string]any{"digest": strings.Repeat("a", 64), "policy": map[string]any{
				"schema_version": 1, "project": scope.Project,
				"expiry": core.Expiry{SessionLeaseSeconds: 90, HeartbeatSeconds: 2, RetirementSeconds: 300,
					ObservationIntervalSeconds: 4, HandoverLeaseSeconds: 30, JoinIntentSeconds: 90,
					LaunchJoinSeconds: 90, StallNotBegunSeconds: 180},
				"role": core.RoleEntry{Role: scope.Role, Limit: 2, Capacity: 1, Instructions: "Read the example policy.",
					Grants: []string{"observe"}},
			}}
			const oldBearer = "example-session"
			var keys []string
			var candidate string
			f := wpFake(t, func(r *http.Request) (int, []byte) {
				body := wpBody(t, r)
				hash := fieldString(body, "bearer_sha256")
				if len(keys) == 0 {
					candidate = hash
				}
				wantBearer := oldBearer
				if scenario.fallback && len(keys) == 6 {
					wantBearer = "example-base"
				}
				if r.Header.Get("Authorization") != "Bearer "+wantBearer || r.URL.Path != "/v1/session/join" ||
					fieldString(body, "project") != scope.Project || fieldString(body, "role") != scope.Role ||
					!hexDigest.Pattern.MatchString(hash) || hash != candidate {
					t.Error("attach changed the original bearer, scope, or candidate hash")
				}
				keys = append(keys, r.Header.Get("Idempotency-Key"))
				switch len(keys) {
				case 1, 4:
					return 200, wpOK("session.join", wpJoinResult("awaiting_acknowledgement", scope, nil, policy))
				case 2:
					return 0, nil
				case 3:
					return 200, wpOK("session.join", wpJoinResult("awaiting_acknowledgement", scope, nil, policy))
				case 5:
					if scenario.replay {
						return 0, nil
					}
				case 6:
					if scenario.fallback {
						return 401, wpRefused("session.join", contract.CodeUnauthenticated)
					}
				}
				session := wpSessionView(wpSession, "idle")
				if scenario.replaceSession {
					session.ID = "s-" + strings.Repeat("5", 26)
				}
				result := wpJoinResult("joined", scope, &session, nil)
				if scenario.replaceID {
					intent := result["intent"].(core.IntentView)
					intent.ID = "j-" + strings.Repeat("6", 26)
					result["intent"] = intent
				}
				return 200, wpOK("session.join", result)
			})
			wpSetBase(t, f.local, true)
			if err := f.local.mutateBearers(func(st *bearerStore) (bool, error) {
				st.Sessions[0].Session = wpSession
				return true, nil
			}); err != nil {
				t.Fatal(err)
			}
			c := NewClient(f.local, nil)
			bound, err := c.BindSession(t.Context(), wpConversation, wpSession)
			if err != nil {
				t.Fatal(err)
			}
			if reply, err := c.AttachRejoin(bound, wpConversation); err != nil || reply.Code != contract.CodeOK {
				t.Fatalf("initial waiting attempt returned %s, %v", reply.Code, err)
			}
			pinned := WithAttachIntent(bound, wpIntent)
			replay := func(ctx context.Context, reply Reply, err error) (Reply, error) {
				t.Helper()
				var ref string
				if err != nil || reply.Code != contract.CodeOutcomeUnknown || json.Unmarshal(reply.Attempt, &ref) != nil || ref == "" {
					t.Fatalf("expected a retained attempt, got %s, %v", reply.Code, err)
				}
				return c.ReplayAttempt(ctx, ref)
			}
			reply, err := c.AttachRejoin(pinned, wpConversation)
			if reply, err = replay(pinned, reply, err); err != nil || reply.Code != contract.CodeOK {
				t.Fatalf("waiting replay returned %s, %v", reply.Code, err)
			}
			if reply, err := c.AttachRejoin(pinned, wpConversation); err != nil || reply.Code != contract.CodeOK {
				t.Fatalf("fresh waiting poll returned %s, %v", reply.Code, err)
			}
			reply, err = c.AttachRejoin(pinned, wpConversation)
			if scenario.restart {
				if err != nil || reply.Code != contract.CodeOutcomeUnknown {
					t.Fatalf("lost attempt returned %s, %v", reply.Code, err)
				}
				reply, err = c.AttachRecover(bound, wpConversation)
			} else if scenario.replay {
				reply, err = replay(pinned, reply, err)
			}
			want := contract.CodeOK
			if scenario.replaceID || scenario.replaceSession {
				want = contract.CodeNotMember
			}
			if err != nil || reply.Code != want {
				t.Errorf("final poll returned %s, %v, want %s", reply.Code, err, want)
			}
			wantKeys := 5
			if scenario.replay {
				wantKeys++
			}
			if scenario.fallback {
				wantKeys++
			}
			if len(keys) != wantKeys || slices.Contains(keys, "") || keys[0] == keys[1] ||
				keys[1] != keys[2] || keys[2] == keys[3] || keys[3] == keys[4] ||
				scenario.replay && keys[4] != keys[5] || scenario.fallback && keys[5] != keys[6] {
				t.Fatalf("unexpected key sequence across %d requests", len(keys))
			}
			st, err := f.local.loadBearers()
			got, found := st.sessionFor(wpConversation)
			if err != nil || !found || got.Session != wpSession ||
				want == contract.CodeOK && sha256Hex([]byte(got.Bearer)) != candidate ||
				want != contract.CodeOK && got.Bearer != oldBearer {
				t.Fatal("local promotion did not match the verified result")
			}
		})
	}
}

func TestCancelClearsOnlyTheCancelledCandidate(t *testing.T) {
	// Risk (R2-4): a cancelled join's entries stay and block the next
	// enrolment, or the cancel removes another candidate's entry, another
	// conversation's, or an acknowledgement that has not finished. Risk
	// (review 5): a delayed cancel erases a request made since for another
	// role, or leaves the cancelled join's own request behind.
	l := localFixture(t)
	t.Setenv("HOME", t.TempDir())
	conversation, other := wpConversation, "example-other"
	menu, cancelled, newer := "j-"+strings.Repeat("0", 26), wpIntent, "j-"+strings.Repeat("9", 26)
	entry := func(attempt, bearer string, ref, intent *string) pendingEntry {
		return pendingEntry{Attempt: attempt, Kind: "session", ConversationRef: ref, Intent: intent, Bearer: bearer}
	}
	if err := l.updateBearers(func(st *bearerStore) error {
		st.Origin, st.Hat, st.TrustRootSHA256 = "https://bus.example.test", "example", strings.Repeat("0", 64)
		st.Pending = []pendingEntry{
			entry("menu000", "example-first", &conversation, &menu),
			entry("chosen0", "example-first", &conversation, &cancelled),
			{Attempt: "ackkept", Kind: "session", ConversationRef: &conversation, Bearer: "example-first", Scope: &JoinScope{Project: "example-project", Role: "worker"}},
			entry("newer00", "example-second", &conversation, &newer),
			entry("other00", "example-third", &other, &newer),
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	// The kept acknowledgement's attempt is unresolved, so no sweep removes it.
	if err := os.MkdirAll(filepath.Dir(l.attemptFile("ackkept")), 0700); err != nil {
		t.Fatal(err)
	}
	if err := platform.WriteAtomic(l.attemptFile("ackkept"), []byte("{}"), 0600); err != nil {
		t.Fatal(err)
	}
	for _, ref := range []string{conversation, other} {
		if err := l.writeEnrollRequest(ref, JoinScope{Role: "lead"}); err != nil {
			t.Fatal(err)
		}
	}
	reply := func(id, state string) Reply {
		return Reply{Data: jsonValue(map[string]any{"intent": map[string]any{"id": id, "state": state, "scope": JoinScope{Project: "example-project", Role: "worker"}}})}
	}
	remaining := func() []string {
		st, err := l.loadBearers()
		if err != nil {
			t.Fatal(err)
		}
		var attempts []string
		for _, p := range st.Pending {
			attempts = append(attempts, p.Attempt)
		}
		return attempts
	}
	// Not verified: another intent's result, or one that is not cancelled.
	for _, unverified := range []Reply{reply(newer, "cancelled"), reply(cancelled, "available")} {
		if err := l.clearCancelledJoin(unverified, cancelled); err != nil || len(remaining()) != 5 {
			t.Fatal("an unverified cancel result changed the local store")
		}
	}
	// An enrolment asked for lead after the worker join whose cancel is now verified.
	if err := l.clearCancelledJoin(reply(cancelled, "cancelled"), cancelled); err != nil {
		t.Fatal(err)
	}
	if got := remaining(); !slices.Equal(got, []string{"ackkept", "newer00", "other00"}) {
		t.Fatalf("cancel must drop the cancelled candidate's intents only, left %v", got)
	}
	for _, ref := range []string{conversation, other} {
		if got, err := l.readEnrollRequest(ref); err != nil || got != (JoinScope{Role: "lead"}) {
			t.Fatalf("a cancel of a worker join removed the lead request remembered for %s", ref)
		}
	}
	// The request is still the cancelled join's own: the verified cancel removes it.
	if err := l.updateBearers(func(st *bearerStore) error {
		st.Pending = append(st.Pending, entry("chosen0", "example-first", &conversation, &cancelled))
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if err := l.writeEnrollRequest(conversation, JoinScope{Role: "worker"}); err != nil {
		t.Fatal(err)
	}
	if err := l.clearCancelledJoin(reply(cancelled, "cancelled"), cancelled); err != nil {
		t.Fatal(err)
	}
	// Its place is taken by a marker with no scope, so a later call that names no role asks.
	if got, marked, err := l.loadEnrollRequest(conversation); err != nil || got != (JoinScope{}) || !marked {
		t.Fatal("a verified cancel must replace its own remembered request with the marker")
	}
	if got, err := l.readEnrollRequest(other); err != nil || got != (JoinScope{Role: "lead"}) {
		t.Fatal("cancel removed another conversation's remembered request")
	}
}

func TestRememberedRequestWaitsForTheBearerStoreLock(t *testing.T) {
	// Risk (review 5b): cancel cleanup has read the remembered request and
	// is about to remove it when an enrolment replaces it; the newer request
	// is deleted. Both must take the bearer-store lock.
	l := localFixture(t)
	t.Setenv("HOME", t.TempDir())
	if err := l.updateBearers(func(st *bearerStore) error {
		st.Origin, st.Hat, st.TrustRootSHA256 = "https://bus.example.test", "example", strings.Repeat("0", 64)
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	held, release, done := make(chan struct{}), make(chan struct{}), make(chan error, 2)
	go func() {
		done <- l.withBearersLocked(func(*bearerStore) (bool, error) {
			close(held)
			<-release
			return false, nil
		})
	}()
	<-held
	saved := make(chan error, 1)
	go func() {
		_, err := l.saveEnrollRequest(wpConversation, JoinScope{}, JoinScope{Role: "lead"}, JoinScope{Role: "lead"})
		saved <- err
	}()
	select {
	case <-saved:
		t.Fatal("the remembered request was replaced while the bearer store was locked")
	case <-time.After(200 * time.Millisecond):
	}
	close(release)
	if err := errors.Join(<-done, <-saved); err != nil {
		t.Fatal(err)
	}
	if got, _, err := l.selectEnrollRequest(wpConversation); err != nil || got != (JoinScope{Role: "lead"}) {
		t.Fatalf("the request was not saved once the lock was free: %v, %v", got, err)
	}
}
