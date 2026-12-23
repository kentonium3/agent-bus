//go:build unix

package cli

import (
	"bytes"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/platform"
)

// failFlush makes the flush of dir fail while *armed is set.
func failFlush(t *testing.T, dir string, armed *bool) {
	t.Helper()
	syncAttemptDirectory = func(path string) error {
		if *armed && path == dir {
			return errors.New("simulated sync failure")
		}
		return syncDirectory(path)
	}
	t.Cleanup(func() { syncAttemptDirectory = syncDirectory })
}

// Risk: a command stops after its credential reaches the store, the save was
// never confirmed, and the recovery deletes the record on the strength of the
// unchanged store. The record must stay until the config folder is flushed.
func TestRecoveryFlushesUnchangedStore(t *testing.T) {
	scope := &JoinScope{Project: "project", Role: "worker"}
	session := wpSessionView(wpSession, "idle")
	join := []string{"session", "join", "--conversation", wpConversation, "--project", "project", "--role", "worker"}
	for _, tc := range []struct {
		name       string
		args       []string
		active     bool
		status     int
		replies    map[string][]byte
		afterReply bool
	}{
		{name: "base renewal", args: []string{"identity", "renew"}, active: true, status: 200,
			replies: map[string][]byte{"/v1/identity/renew": renewOK("base", wpBase)}},
		{name: "session renewal", args: []string{"identity", "renew", "--conversation", wpConversation}, active: true, status: 200,
			replies: map[string][]byte{"/v1/identity/renew": renewOK("session", "c-"+strings.Repeat("5", 26))}},
		{name: "registration", args: []string{"identity", "register", "--provider", "example", "--model", "example"}, status: 201,
			replies: map[string][]byte{"/v1/identity/register": wpOK("identity.register", map[string]any{
				"agent": core.AgentView{ID: wpAgent, CapabilitiesDeclared: []string{}},
				"base":  map[string]any{"id": wpBase, "audience": map[string]string{"origin": "example", "hat": "example"}},
			})}},
		{name: "joined session", args: join, status: 200,
			replies: map[string][]byte{"/v1/session/join": wpOK("session.join", wpJoinResult("joined", scope, &session, nil))}},
		// This recovery reads the unchanged store once before it sends, so the
		// failure starts with the reply.
		{name: "first-join acknowledgement", status: 200, afterReply: true,
			args: []string{"governance", "acknowledge", "--conversation", wpConversation, "--intent", wpIntent, "--digest", "example"},
			replies: map[string][]byte{
				"/v1/session/join":           wpOK("session.join", wpJoinResult("awaiting_acknowledgement", scope, nil, nil)),
				"/v1/governance/acknowledge": wpOK("governance.acknowledge", wpAckResult(session)),
			}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			failing, armed := false, false
			f := wpFake(t, func(r *http.Request) (int, []byte) {
				armed = failing
				return tc.status, tc.replies[r.URL.Path]
			})
			failFlush(t, f.local.configDir, &armed)
			args := tc.args
			switch tc.name {
			case "registration":
				path := filepath.Join(t.TempDir(), "registration")
				if err := platform.WriteAtomic(path, []byte(strings.Repeat("R", 43)+"\n"), 0600); err != nil {
					t.Fatal(err)
				}
				args = append(args, "--registration-secret-file", path)
			case "first-join acknowledgement":
				wpSetBase(t, f.local, false)
				if exit, _, _ := wpMain(t, "", join...); exit != 0 {
					t.Fatalf("join returned exit %d", exit)
				}
			default:
				wpSetBase(t, f.local, tc.active)
			}
			crashWP12At(t, "promoted", func() { wpMain(t, "", args...) })
			a := wpSingleAttempt(t, f.local)
			recoverAttempt := func() (int, []byte) {
				t.Helper()
				exit, raw, stderr := wpMain(t, "", args[0], args[1], "--attempt", a.Ref)
				st, err := f.local.loadBearers()
				if err != nil || st.Base == nil {
					t.Fatal("the promoted credential left the store")
				}
				secrets := []string{st.Base.Bearer, sha256Hex([]byte(st.Base.Bearer))}
				for _, s := range st.Sessions {
					secrets = append(secrets, s.Bearer, sha256Hex([]byte(s.Bearer)))
				}
				wpAssertRedacted(t, raw, stderr, secrets...)
				return exit, raw
			}

			failing, armed = true, !tc.afterReply
			exit, raw := recoverAttempt()
			if _, err := f.local.readAttempt(a.Ref); exit != 3 || !bytes.Contains(raw, []byte(`"code":"outcome_unknown"`)) || err != nil {
				t.Fatalf("recovery accepted the stored credential without a flush: exit %d, record error %v", exit, err)
			}

			failing, armed = false, false
			exit, _ = recoverAttempt()
			if _, err := os.Stat(f.local.attemptFile(a.Ref)); exit != 0 || !errors.Is(err, os.ErrNotExist) {
				t.Fatalf("recovery after a working flush returned exit %d, record error %v", exit, err)
			}
		})
	}
}

// Risk: installing the same operator credential again reports success for a
// store whose last save was never confirmed.
func TestInstallOperatorFlushesUnchangedStore(t *testing.T) {
	l := localFixture(t)
	tuple := ProvisioningTuple{"https://bus.example.test", "example", strings.Repeat("9", 64)}
	if _, err := l.InstallOperator(tuple, "example-operator"); err != nil {
		t.Fatal(err)
	}
	armed := true
	failFlush(t, l.configDir, &armed)
	if _, err := l.InstallOperator(tuple, "example-operator"); err == nil {
		t.Error("the second install reported success without a flush")
	}
	armed = false
	if changed, err := l.InstallOperator(tuple, "example-operator"); changed || err != nil {
		t.Fatalf("install after a working flush = %t, %v", changed, err)
	}
}

func TestAttemptDirectoriesSyncNewEntries(t *testing.T) {
	root := t.TempDir()
	state := filepath.Join(root, "parent", "state")
	local := NewLocal(root, state)
	var synced []string
	syncAttemptDirectory = func(path string) error {
		synced = append(synced, path)
		return syncDirectory(path)
	}
	t.Cleanup(func() { syncAttemptDirectory = syncDirectory })
	if _, err := local.newReference(); err != nil {
		t.Fatal(err)
	}
	parent := filepath.Dir(state)
	want := []string{parent, root, state, parent, filepath.Join(state, "attempts"), state}
	if len(synced) < len(want) || !slices.Equal(synced[:len(want)], want) {
		t.Fatal("new directory entries were not synced from the ancestor down")
	}
}

func TestAttemptUnlinkSyncsBeforeDroppingSecret(t *testing.T) {
	f := wpFake(t, func(*http.Request) (int, []byte) { return 0, nil })
	wpSetBase(t, f.local, false)
	c := NewClient(f.local, nil)
	reply, err := c.Join(t.Context(), wpConversation, nil)
	if err != nil || reply.Code != contract.CodeOutcomeUnknown {
		t.Fatal("expected a retained attempt")
	}
	a := wpSingleAttempt(t, f.local)
	path := f.local.attemptFile(a.Ref)
	syncAttemptDirectory = func(dir string) error {
		if dir == filepath.Dir(path) {
			if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
				t.Error("directory sync preceded unlink")
			}
			return errors.New("simulated sync failure")
		}
		return syncDirectory(dir)
	}
	t.Cleanup(func() { syncAttemptDirectory = syncDirectory })
	if err := f.local.settle(a.Ref, true); err == nil {
		t.Error("settlement succeeded without a durable unlink")
	}
	if err := f.local.mutateBearers(func(*bearerStore) (bool, error) { return true, nil }); err != nil {
		t.Fatal(err)
	}
	st, err := f.local.loadBearers()
	if err != nil || st.pending(a.Ref) == nil {
		t.Fatal("secret was dropped before the unlink was durable")
	}
	syncAttemptDirectory = syncDirectory
	if err := f.local.settle(a.Ref, true); err != nil {
		t.Fatal(err)
	}
	st, err = f.local.loadBearers()
	if err != nil || st.pending(a.Ref) != nil {
		t.Fatal("durable unlink did not drop the secret")
	}
}

// Risk: a join candidate is retired because its record looks deleted, the
// deletion was never confirmed, and the record comes back without its secret.
func TestCandidateStaysUntilRecordDeletionIsFlushed(t *testing.T) {
	conversation, newer := wpConversation, "j-"+strings.Repeat("7", 26)
	for _, tc := range []struct {
		name      string
		supersede func(*testing.T, *Local)
	}{
		{"AdoptJoinCandidate", func(t *testing.T, l *Local) {
			if found, err := l.AdoptJoinCandidate(conversation, newer, "", wpIntent); !found || err != nil {
				t.Fatalf("adoption = %t, %v", found, err)
			}
		}},
		{"session join", func(t *testing.T, _ *Local) {
			if exit, _, _ := wpMain(t, "", "session", "join", "--conversation", conversation); exit != 3 {
				t.Fatalf("join returned exit %d", exit)
			}
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := wpFake(t, func(*http.Request) (int, []byte) { return 0, nil })
			wpSetBase(t, f.local, false)
			if err := f.local.mutateBearers(func(st *bearerStore) (bool, error) {
				st.Pending = []pendingEntry{
					{Attempt: "exampleold", Kind: "session", Intent: &wpIntent, ConversationRef: &conversation, Bearer: "example-candidate"},
					{Attempt: "examplenew", Kind: "session", Intent: &newer, ConversationRef: &conversation, Bearer: "example-candidate"},
				}
				return true, nil
			}); err != nil {
				t.Fatal(err)
			}
			if _, err := f.local.newReference(); err != nil {
				t.Fatal(err)
			}
			armed := true
			failFlush(t, filepath.Dir(f.local.attemptFile("")), &armed)
			tc.supersede(t, f.local)
			if st, err := f.local.loadBearers(); err != nil || st.pending("exampleold") == nil {
				t.Fatalf("the old candidate was retired on an unconfirmed deletion (load error %v)", err)
			}
		})
	}
}

// Risk: a record whose first save was never confirmed is sent again. After a
// power loss the request is on the bus and no record of it is on disk (AD-3).
func TestSavedAttemptIsConfirmedBeforeResend(t *testing.T) {
	for _, tc := range []struct {
		name          string
		first, replay []string
	}{
		{"--attempt", []string{"session", "refresh", "--conversation", wpConversation}, []string{"session", "refresh", "--attempt"}},
		{"seat start", []string{"start", "--seat", "seat", "--new"}, []string{"start", "--attempt"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			posts, requests := 0, 0
			f := wpFake(t, func(r *http.Request) (int, []byte) {
				requests++
				if r.URL.Path == "/v1/seat/status" {
					return 200, wpOK("seat.status", map[string]any{"seat": map[string]any{
						"id": "seat", "state": "vacant", "hold_epoch": 0, "workspace": nil, "reservation": nil}})
				}
				posts++
				return 0, nil
			})
			previous := readDial
			readDial = writeDial
			t.Cleanup(func() { readDial = previous })
			exit, raw, _ := wpMain(t, "", tc.first...)
			a := wpAttempt(t, f.local, raw)
			if exit != 3 || posts != 1 {
				t.Fatalf("the first run returned exit %d after %d requests", exit, posts)
			}
			armed := true
			failFlush(t, filepath.Dir(f.local.attemptFile(a.Ref)), &armed)
			// Every request counts from here, a seat status read included.
			requests = 0
			exit, raw, _ = wpMain(t, "", append(tc.replay, a.Ref)...)
			code, role := bytes.Contains(raw, []byte(`"code":"unsafe_location"`)), bytes.Contains(raw, []byte(`"role":"attempts"`))
			if exit != 2 || requests != 0 || !code || !role {
				t.Errorf("an unconfirmed record was not refused before any request: exit %d, %d requests, unsafe_location %t, role attempts %t", exit, requests, code, role)
			}
			if kept, err := f.local.readAttempt(a.Ref); err != nil || kept.State != a.State {
				t.Errorf("an unconfirmed record was changed: state %q, error %v", kept.State, err)
			}
		})
	}
}

// Risk: a finished command whose record is already deleted fails only its
// clean-up, and answers outcome_unknown with an attempt that no longer exists
// (AD-9). The caller can't replay it, and the saved session looks lost.
func TestFinishedCommandOffersNoDeletedAttempt(t *testing.T) {
	scope := &JoinScope{Project: "project", Role: "worker"}
	session := wpSessionView(wpSession, "idle")
	f := wpFake(t, func(r *http.Request) (int, []byte) {
		if r.URL.Path == "/v1/session/join" {
			return 200, wpOK("session.join", wpJoinResult("awaiting_acknowledgement", scope, nil, nil))
		}
		return 200, wpOK("governance.acknowledge", wpAckResult(session))
	})
	wpSetBase(t, f.local, false)
	if exit, _, _ := wpMain(t, "", "session", "join", "--conversation", wpConversation, "--project", "project", "--role", "worker"); exit != 0 {
		t.Fatalf("join returned exit %d", exit)
	}
	// The sweep must keep this entry: it has an intent, so a join can still need it.
	wpAddPending(t, f.local, "otherjoin")
	ref := ""
	crashPoint = func(point string) {
		if point == "recorded" {
			ref = wpSingleAttempt(t, f.local).Ref
		}
	}
	// The store save fails once the acknowledgement's record has been deleted.
	saveBearerStore = func(path string, data []byte, mode os.FileMode) error {
		if _, err := os.Lstat(f.local.attemptFile(ref)); ref != "" && errors.Is(err, os.ErrNotExist) {
			return errors.New("simulated store save failure")
		}
		return platform.WriteAtomicStrict(path, data, mode)
	}
	t.Cleanup(func() { crashPoint, saveBearerStore = nil, platform.WriteAtomicStrict })
	exit, raw, _ := wpMain(t, "", "governance", "acknowledge", "--conversation", wpConversation, "--intent", wpIntent, "--digest", "example")
	st, err := f.local.loadBearers()
	if err != nil || ref == "" || st.pending(ref) == nil {
		t.Fatalf("the clean-up did not fail after the record was deleted (load error %v)", err)
	}
	if exit != 0 || !bytes.Contains(raw, []byte(`"code":"ok"`)) || bytes.Contains(raw, []byte(ref)) {
		t.Errorf("a finished command with a deleted record returned exit %d and offered its attempt: %t", exit, bytes.Contains(raw, []byte(ref)))
	}
	if saved, found := st.sessionFor(wpConversation); !found || saved.Session != wpSession {
		t.Error("the acknowledged session was not saved")
	}
	// A later save sweeps the copy that the failed clean-up left, and nothing else.
	saveBearerStore = platform.WriteAtomicStrict
	if err := f.local.mutateBearers(func(*bearerStore) (bool, error) { return false, nil }); err != nil {
		t.Fatal(err)
	}
	st, err = f.local.loadBearers()
	if saved, found := st.sessionFor(wpConversation); err != nil || st.pending(ref) != nil || st.pending("otherjoin") == nil || !found || saved.Session != wpSession {
		t.Errorf("the sweep did not drop only the copy (load error %v)", err)
	}
}

// Risk: a discard that fails part-way loses a credential, can't be finished,
// or returns ok for a record that can still be sent (AD-10). Each row fails
// one step of the public --discard, then runs the same command again. The
// expected record, pending entry and reply are the discard table's.
func TestDiscardFailsSafeAtEachStep(t *testing.T) {
	failure := errors.New("simulated failure")
	// Set when the flush that confirms the deletion was tried and failed.
	flushFailed := false
	for _, tc := range []struct {
		name string
		// fail arms the failure of one step.
		fail func(t *testing.T, l *Local, attempts string)
		// The state after the failed run: the record's state ("" if absent),
		// whether its pending entry is still there, and whether the reply is ok.
		record string
		entry  bool
		ok     bool
	}{
		{"confirming the store", func(_ *testing.T, l *Local, _ string) {
			syncAttemptDirectory = func(path string) error {
				if path == l.configDir {
					return failure
				}
				return syncDirectory(path)
			}
		}, "unknown", true, false},
		// The store is confirmed first; the record's folder then refuses the save.
		{"marking the record", func(t *testing.T, l *Local, attempts string) {
			syncAttemptDirectory = func(path string) error {
				if path == l.configDir {
					if err := os.Chmod(attempts, 0500); err != nil {
						t.Error(err)
					}
				}
				return syncDirectory(path)
			}
		}, "unknown", true, false},
		{"cleaning the store", func(*testing.T, *Local, string) {
			saveBearerStore = func(string, []byte, os.FileMode) error { return failure }
		}, "discarded", true, false},
		// The store clean-up is saved; the record's folder then refuses the delete.
		{"deleting the record", func(t *testing.T, _ *Local, attempts string) {
			saveBearerStore = func(path string, data []byte, mode os.FileMode) error {
				if err := os.Chmod(attempts, 0500); err != nil {
					t.Error(err)
				}
				return platform.WriteAtomicStrict(path, data, mode)
			}
		}, "discarded", false, false},
		// The flush fails only once the record is deleted, as failAttemptSync does.
		{"confirming the deletion", func(t *testing.T, l *Local, attempts string) {
			syncAttemptDirectory = func(path string) error {
				if records, _ := filepath.Glob(filepath.Join(path, "*.json")); path != attempts || len(records) != 0 {
					return syncDirectory(path)
				}
				flushFailed = true
				return failure
			}
		}, "", false, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			requests := 0
			f := wpFake(t, func(*http.Request) (int, []byte) {
				requests++
				return 0, nil
			})
			wpSetBase(t, f.local, false)
			exit, raw, _ := wpMain(t, "", "session", "join", "--conversation", wpConversation)
			a := wpAttempt(t, f.local, raw)
			attempts := filepath.Dir(f.local.attemptFile(a.Ref))
			st, err := f.local.loadBearers()
			if exit != 3 || requests != 1 || a.State != "unknown" || err != nil || st.pending(a.Ref) == nil {
				t.Fatalf("the join did not keep an attempt and its pending entry: exit %d, %d requests, state %q, load error %v", exit, requests, a.State, err)
			}
			candidate := st.pending(a.Ref).Bearer
			restore := func() {
				syncAttemptDirectory, saveBearerStore = syncDirectory, platform.WriteAtomicStrict
				if err := os.Chmod(attempts, 0700); err != nil {
					t.Error(err)
				}
			}
			t.Cleanup(restore)
			discard := func() (int, bool) {
				t.Helper()
				exit, raw, stderr := wpMain(t, "", "session", "join", "--attempt", a.Ref, "--discard")
				wpAssertRedacted(t, raw, stderr, candidate, sha256Hex([]byte(candidate)), a.Key)
				return exit, bytes.Contains(raw, []byte(`"code":"ok"`))
			}
			state := func() (string, bool) {
				t.Helper()
				st, err := f.local.loadBearers()
				if err != nil {
					t.Fatal(err)
				}
				kept, err := f.local.readAttempt(a.Ref)
				if errors.Is(err, os.ErrNotExist) {
					return "", st.pending(a.Ref) != nil
				}
				if err != nil {
					t.Fatal(err)
				}
				return kept.State, st.pending(a.Ref) != nil
			}

			tc.fail(t, f.local, attempts)
			exit, ok := discard()
			restore()
			record, entry := state()
			if (exit == 0) != tc.ok || ok != tc.ok || record != tc.record || entry != tc.entry || requests != 1 {
				t.Fatalf("after the failed step: exit %d, ok %t, record %q, entry %t, %d requests; want ok %t, record %q, entry %t and no request",
					exit, ok, record, entry, requests-1, tc.ok, tc.record, tc.entry)
			}
			if tc.ok {
				if !flushFailed {
					t.Error("the deletion was reported without a flush that could fail")
				}
				return
			}
			exit, ok = discard()
			record, entry = state()
			if exit != 0 || !ok || record != "" || entry || requests != 1 {
				t.Fatalf("the same command did not finish the discard: exit %d, ok %t, record %q, entry %t, %d requests", exit, ok, record, entry, requests-1)
			}
		})
	}
}

// Risk: the bus accepted a renewal, the store save that installed the new
// credential was never confirmed, and a discard marks or deletes the record.
// After a power loss the store can be either image, and only an unmarked
// record recovers the credential from the older one (AD-10 step 1).
func TestDiscardConfirmsRenewedCredentialFirst(t *testing.T) {
	// start stops a base renewal at its promotion. It returns the store images
	// from before and after the renewal, and the hash that the bus accepted.
	start := func(t *testing.T) (f tlsFixture, a attemptRecord, images [2][]byte, hash string) {
		t.Helper()
		f = wpFake(t, func(r *http.Request) (int, []byte) {
			hash = fieldString(wpBody(t, r), "bearer_sha256")
			images[0], _ = os.ReadFile(f.local.bearerFile())
			return 200, renewOK("base", wpBase)
		})
		wpSetBase(t, f.local, true)
		crashWP12At(t, "promoted", func() { wpMain(t, "", "identity", "renew") })
		images[1], _ = os.ReadFile(f.local.bearerFile())
		if len(images[0]) == 0 || len(images[1]) == 0 || bytes.Equal(images[0], images[1]) {
			t.Fatal("the renewal left no two store images")
		}
		return f, wpSingleAttempt(t, f.local), images, hash
	}
	holdsRenewed := func(l *Local, hash string) bool {
		st, err := l.loadBearers()
		return err == nil && st.Base != nil && sha256Hex([]byte(st.Base.Bearer)) == hash
	}
	for i, name := range []string{"older store image", "newer store image"} {
		t.Run(name, func(t *testing.T) {
			f, a, images, hash := start(t)
			armed := true
			failFlush(t, f.local.configDir, &armed)
			exit, _, _ := wpMain(t, "", "identity", "renew", "--attempt", a.Ref, "--discard")
			if kept, err := f.local.readAttempt(a.Ref); exit == 0 || err != nil || kept.State != a.State {
				t.Fatalf("a discard changed the record before the store was confirmed: exit %d, state %q, error %v", exit, kept.State, err)
			}
			// The power loss: the disk has this image and the unmarked record.
			armed = false
			if err := os.WriteFile(f.local.bearerFile(), images[i], 0600); err != nil {
				t.Fatal(err)
			}
			exit, _, _ = wpMain(t, "", "identity", "renew", "--attempt", a.Ref)
			if _, err := os.Stat(f.local.attemptFile(a.Ref)); exit != 0 || !holdsRenewed(f.local, hash) || !errors.Is(err, os.ErrNotExist) {
				t.Fatalf("the unmarked record did not recover the renewed credential: exit %d, installed %t, record error %v", exit, holdsRenewed(f.local, hash), err)
			}
		})
	}
	t.Run("marked record", func(t *testing.T) {
		f, a, _, hash := start(t)
		flushes, confirmedFirst := 0, false
		syncAttemptDirectory = func(path string) error {
			if path == f.local.configDir {
				if flushes++; flushes == 1 {
					kept, err := f.local.readAttempt(a.Ref)
					confirmedFirst = err == nil && kept.State != "discarded" && holdsRenewed(f.local, hash)
				}
			}
			return syncDirectory(path)
		}
		t.Cleanup(func() { syncAttemptDirectory = syncDirectory })
		exit, _, _ := wpMain(t, "", "identity", "renew", "--attempt", a.Ref, "--discard")
		if _, err := os.Stat(f.local.attemptFile(a.Ref)); exit != 0 || !confirmedFirst || !holdsRenewed(f.local, hash) || !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("the store was not confirmed with the renewed credential before the record was marked: exit %d, confirmed first %t, installed %t, record error %v",
				exit, confirmedFirst, holdsRenewed(f.local, hash), err)
		}
	})
}

// Whole-diff review of agent-bus#260, finding 3. Risk: a discard marks the
// record and the flush of the journal folder fails. attach sees the marker
// and removes the wait file. A power loss can then bring the unfinished
// record back without its deadline. The file stays until the flush passes.
func TestAttachWaitStaysUntilJournalIsFlushed(t *testing.T) {
	l := localFixture(t)
	a := ackRecord("match00001")
	a.State = "discarded"
	ackPut(t, l, a)
	if err := l.WriteAttachWait(waitFile()); err != nil {
		t.Fatal(err)
	}
	armed := true
	failFlush(t, filepath.Dir(l.attemptFile(a.Ref)), &armed)
	if _, found := ackFind(t, l); found {
		t.Fatal("the marked record is unfinished")
	}
	wantRefusal(t, l.DeleteAttachWait(wpConversation), contract.CodeUnsafeLocation, "attempts")
	if _, found, err := l.ReadAttachWait(wpConversation); err != nil || !found {
		t.Fatalf("the wait file went before the journal was flushed: found=%t, %v", found, err)
	}
	armed = false
	if err := l.DeleteAttachWait(wpConversation); err != nil {
		t.Fatal(err)
	}
	if _, found, err := l.ReadAttachWait(wpConversation); err != nil || found {
		t.Fatalf("the wait file stayed after the flush: found=%t, %v", found, err)
	}
}

func init() {
	failRecordSync = func(t *testing.T, record string) {
		syncAttemptDirectory = func(path string) error {
			if _, err := os.Lstat(record); err == nil || path != filepath.Dir(record) {
				return syncDirectory(path)
			}
			return errors.New("injected directory flush failure")
		}
		t.Cleanup(func() { syncAttemptDirectory = syncDirectory })
	}
	failAttemptSync = func(t *testing.T) {
		// Only the flush that confirms a deleted record fails: the flushes before
		// the send (the unchanged store, the saved record) must pass to reach it.
		syncAttemptDirectory = func(path string) error {
			if records, _ := filepath.Glob(filepath.Join(path, "*.json")); filepath.Base(path) != "attempts" || len(records) != 0 {
				return syncDirectory(path)
			}
			return errors.New("injected directory flush failure")
		}
		t.Cleanup(func() { syncAttemptDirectory = syncDirectory })
	}
}
