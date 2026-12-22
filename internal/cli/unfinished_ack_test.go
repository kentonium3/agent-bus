package cli

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
)

const (
	ackOrigin  = "https://bus.example.test"
	ackCreated = "2026-12-21T10:00:00.000Z"
	ackLater   = "2026-12-21T10:00:01.000Z"
)

var ackOtherIntent = "j-" + strings.Repeat("9", 26)

// ackRecord is a journal record that both lookups accept for wpConversation, ackOrigin and wpIntent.
func ackRecord(ref string) attemptRecord {
	return attemptRecord{Version: 1, Ref: ref, Operation: "governance.acknowledge", State: "sent", Key: "exampleretry12345",
		Scope:   attemptScope{Origin: ackOrigin, Conversation: optionalString(wpConversation)},
		Intent:  attemptIntent{Method: post, Body: jsonValue(map[string]string{"digest": strings.Repeat("a", 64), "intent": wpIntent})},
		Created: ackCreated, Updated: ackCreated}
}

func ackIntent(a attemptRecord, intent string) attemptRecord {
	a.Intent.Body = jsonValue(map[string]string{"digest": strings.Repeat("a", 64), "intent": intent})
	return a
}

// ackPut writes journal records as the client does, with the route and digest of their operation.
func ackPut(t *testing.T, l *Local, records ...attemptRecord) {
	t.Helper()
	if _, err := l.stateFile("attempts", "candidate", ".json", true); err != nil {
		t.Fatal(err)
	}
	for _, a := range records {
		cmd, found := commandFor(a.Operation)
		digest, err := contract.IntentSHA256(a.Operation, a.Intent.Body)
		if !found || err != nil {
			t.Fatalf("fixture record %s: %v", a.Ref, err)
		}
		a.Intent.Path, a.Digest = cmd.route, digest
		if err := platform.WriteAtomicStrict(l.attemptFile(a.Ref), jsonValue(a), 0600); err != nil {
			t.Fatal(err)
		}
		if _, err := l.readAttempt(a.Ref); err != nil {
			t.Fatalf("fixture record %s can't be read: %v", a.Ref, err)
		}
	}
}

func ackFind(t *testing.T, l *Local) (UnfinishedAck, bool) {
	t.Helper()
	got, found, err := l.UnfinishedAcknowledgement(wpConversation, ackOrigin, wpIntent)
	if err != nil {
		t.Fatal(err)
	}
	return got, found
}

func TestUnfinishedAcknowledgementMatch(t *testing.T) {
	l := localFixture(t)
	ackPut(t, l, ackRecord("match00001"))
	created, err := contract.ParseTime(ackCreated)
	if err != nil {
		t.Fatal(err)
	}
	want := UnfinishedAck{Attempt: "match00001", Intent: wpIntent, Created: created,
		Command: "agent-bus governance acknowledge --attempt match00001"}
	if got, found := ackFind(t, l); !found || got != want {
		t.Fatalf("newest match: found=%t %+v, want %+v", found, got, want)
	}
	got, found, err := l.UnfinishedAcknowledgementAttempt("match00001", wpConversation, ackOrigin)
	if err != nil || !found || got != want {
		t.Fatalf("exact record: found=%t %+v, %v, want %+v", found, got, err, want)
	}
}

// Risk: attach waits for an acknowledgement that is not this join's, or status reports one.
func TestUnfinishedAcknowledgementRejects(t *testing.T) {
	other := "other-conversation"
	cases := map[string]struct {
		change func(*attemptRecord)
		// exact is false where only the caller of the exact lookup can tell: it compares the intent.
		exact bool
	}{
		"another operation":    {func(a *attemptRecord) { a.Operation = "session.join" }, true},
		"another conversation": {func(a *attemptRecord) { a.Scope.Conversation = &other }, true},
		"no conversation":      {func(a *attemptRecord) { a.Scope.Conversation = nil }, true},
		"another origin":       {func(a *attemptRecord) { a.Scope.Origin = "https://other.example.test" }, true},
		"settled":              {func(a *attemptRecord) { a.State = "settled" }, true},
		"discarded":            {func(a *attemptRecord) { a.State = "discarded" }, true},
		"another intent":       {func(a *attemptRecord) { *a = ackIntent(*a, ackOtherIntent) }, false},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			l := localFixture(t)
			a := ackRecord("reject0001")
			tc.change(&a)
			ackPut(t, l, a)
			if got, found := ackFind(t, l); found {
				t.Fatalf("newest match accepted the record: %+v", got)
			}
			got, found, err := l.UnfinishedAcknowledgementAttempt(a.Ref, wpConversation, ackOrigin)
			if err != nil || found == tc.exact {
				t.Fatalf("exact record: found=%t %+v, %v", found, got, err)
			}
			if found && got.Intent != ackOtherIntent {
				t.Fatalf("exact record does not carry its own intent: %+v", got)
			}
		})
	}
	t.Run("every unfinished state", func(t *testing.T) {
		for _, state := range []string{"recorded", "sent", "unknown", "pending_reconciliation"} {
			l := localFixture(t)
			a := ackRecord("state00001")
			a.State = state
			ackPut(t, l, a)
			if _, found := ackFind(t, l); !found {
				t.Fatalf("state %s is unfinished but was not found", state)
			}
		}
	})
	t.Run("no intent asked or recorded", func(t *testing.T) {
		l := localFixture(t)
		a := ackRecord("nointent01")
		a.Intent.Body = jsonValue(map[string]string{"digest": strings.Repeat("a", 64)})
		ackPut(t, l, a)
		if got, found, err := l.UnfinishedAcknowledgement(wpConversation, ackOrigin, ""); err != nil || found {
			t.Fatalf("an empty intent matched a record without one: %+v, %v", got, err)
		}
	})
}

// Risk: a newer record hides the one this join needs, or stands in for the one a wait file names.
func TestUnfinishedAcknowledgementChoosesRecord(t *testing.T) {
	later := func(a attemptRecord) attemptRecord {
		a.Created = ackLater
		return a
	}
	cases := map[string]struct {
		records []attemptRecord
		want    string
	}{
		"older intent is the right one": {[]attemptRecord{ackRecord("aaaaaa0001"), later(ackIntent(ackRecord("zzzzzz0001"), ackOtherIntent))}, "aaaaaa0001"},
		"newer of two, greater name":    {[]attemptRecord{ackRecord("aaaaaa0001"), later(ackRecord("zzzzzz0001"))}, "zzzzzz0001"},
		"newer of two, lesser name":     {[]attemptRecord{later(ackRecord("aaaaaa0001")), ackRecord("zzzzzz0001")}, "aaaaaa0001"},
		"same time, reference decides":  {[]attemptRecord{ackRecord("aaaaaa0001"), ackRecord("zzzzzz0001")}, "zzzzzz0001"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			l := localFixture(t)
			ackPut(t, l, tc.records...)
			if got, found := ackFind(t, l); !found || got.Attempt != tc.want || got.Intent != wpIntent {
				t.Fatalf("newest match: found=%t %+v, want %s", found, got, tc.want)
			}
			// The exact lookup answers for the record it is asked about, whichever is newer.
			for _, a := range tc.records {
				got, found, err := l.UnfinishedAcknowledgementAttempt(a.Ref, wpConversation, ackOrigin)
				if err != nil || !found || got.Attempt != a.Ref || got.Created.Format(time.RFC3339) != a.Created[:19]+"Z" {
					t.Fatalf("exact record %s: found=%t %+v, %v", a.Ref, found, got, err)
				}
			}
		})
	}
	t.Run("no record and no journal", func(t *testing.T) {
		l := localFixture(t)
		if _, found := ackFind(t, l); found {
			t.Fatal("found a record without a journal")
		}
		for _, ref := range []string{"missing001", "../escape"} {
			if got, found, err := l.UnfinishedAcknowledgementAttempt(ref, wpConversation, ackOrigin); err != nil || found {
				t.Fatalf("exact record %q: found=%t %+v, %v", ref, found, got, err)
			}
		}
	})
}

// Risk: a record that can't be read counts as "none", and the wait ends as "no session".
func TestUnfinishedAcknowledgementUnreadableRecord(t *testing.T) {
	refusal := func(t *testing.T, err error, code contract.Code) *contract.Refusal {
		t.Helper()
		r, ok := errors.AsType[*contract.Refusal](err)
		if !ok || r.Code != code {
			t.Fatalf("got %v, want the refusal %s", err, code)
		}
		return r
	}
	t.Run("corrupt", func(t *testing.T) {
		l := localFixture(t)
		ackPut(t, l, ackRecord("match00001"))
		if err := platform.WriteAtomicStrict(l.attemptFile("corrupt001"), []byte("{}"), 0600); err != nil {
			t.Fatal(err)
		}
		_, found, err := l.UnfinishedAcknowledgement(wpConversation, ackOrigin, wpIntent)
		if refusal(t, err, contract.CodeRecordCorrupt); found {
			t.Fatal("a journal with a corrupt record still gave a match")
		}
		_, found, err = l.UnfinishedAcknowledgementAttempt("corrupt001", wpConversation, ackOrigin)
		if refusal(t, err, contract.CodeRecordCorrupt); found {
			t.Fatal("a corrupt record was found")
		}
	})
	// The record's shape checks the digits of created_at, not the date.
	t.Run("no such date", func(t *testing.T) {
		l := localFixture(t)
		a := ackRecord("match00001")
		a.Created = "2026-13-41T10:00:00.000Z"
		ackPut(t, l, a)
		_, found, err := l.UnfinishedAcknowledgement(wpConversation, ackOrigin, wpIntent)
		if refusal(t, err, contract.CodeRecordCorrupt); found {
			t.Fatal("a record with no creation time was found")
		}
	})
	t.Run("unsafe", func(t *testing.T) {
		if os.Geteuid() == 0 || os.PathSeparator != '/' {
			t.Skip("needs Unix permission bits")
		}
		l := localFixture(t)
		ackPut(t, l, ackRecord("match00001"))
		if err := os.Chmod(l.attemptFile("match00001"), 0644); err != nil {
			t.Fatal(err)
		}
		_, _, err := l.UnfinishedAcknowledgement(wpConversation, ackOrigin, wpIntent)
		refusal(t, err, contract.CodeUnsafeLocation)
		_, _, err = l.UnfinishedAcknowledgementAttempt("match00001", wpConversation, ackOrigin)
		refusal(t, err, contract.CodeUnsafeLocation)
	})
	// The path helper names the directory, attempt-locks, which is not a file role in the status schema.
	t.Run("unsafe lock", func(t *testing.T) {
		if os.Geteuid() == 0 || os.PathSeparator != '/' {
			t.Skip("needs Unix permission bits")
		}
		plant := map[string]func(*Local, string) error{
			"file": func(l *Local, path string) error {
				if err := os.Mkdir(filepath.Dir(path), 0700); err != nil {
					return err
				}
				if err := os.WriteFile(path, nil, 0600); err != nil {
					return err
				}
				return os.Chmod(path, 0644)
			},
			"directory": func(l *Local, path string) error {
				if err := os.Mkdir(filepath.Dir(path), 0700); err != nil {
					return err
				}
				return os.Chmod(filepath.Dir(path), 0755)
			},
		}
		for name, plant := range plant {
			l := localFixture(t)
			ackPut(t, l, ackRecord("match00001"))
			if err := plant(l, filepath.Join(l.stateDir, platform.AttemptLocksDir, "match00001"+platform.AttemptLockSuffix)); err != nil {
				t.Fatal(err)
			}
			for lookup, err := range map[string]error{
				"newest": func() error {
					_, _, err := l.UnfinishedAcknowledgement(wpConversation, ackOrigin, wpIntent)
					return err
				}(),
				"exact": func() error {
					_, _, err := l.UnfinishedAcknowledgementAttempt("match00001", wpConversation, ackOrigin)
					return err
				}(),
			} {
				r := refusal(t, err, contract.CodeUnsafeLocation)
				if role, _ := r.Data.(map[string]string); role["role"] != "attempts" {
					t.Fatalf("unsafe lock %s, %s lookup: file role %v, want attempts", name, lookup, r.Data)
				}
			}
		}
	})
}

// Risk: a record that settles while the journal is read fails the scan, or hides another match.
func TestUnfinishedAcknowledgementScanSkipsVanishedRecord(t *testing.T) {
	l := localFixture(t)
	// The directory is listed in name order, so the first record is read while the second is still listed.
	ackPut(t, l, ackRecord("aaaaaa0001"), ackRecord("zzzzzz0001"))
	var seen []string
	newest, found, err := l.newestAttempt(func(a attemptRecord) bool {
		seen = append(seen, a.Ref)
		if err := os.Remove(l.attemptFile("zzzzzz0001")); err != nil && !errors.Is(err, fs.ErrNotExist) {
			t.Error(err)
		}
		return true
	})
	if err != nil || !found || newest.Ref != "aaaaaa0001" || len(seen) != 1 {
		t.Fatalf("scan with a vanished record: found=%t %s, read %v, %v", found, newest.Ref, seen, err)
	}
}

func TestUnfinishedAcknowledgementLock(t *testing.T) {
	l := localFixture(t)
	ackPut(t, l, ackRecord("match00001"))
	held := func() (newest, exact bool) {
		t.Helper()
		a, found := ackFind(t, l)
		b, foundExact, err := l.UnfinishedAcknowledgementAttempt("match00001", wpConversation, ackOrigin)
		if err != nil || !found || !foundExact {
			t.Fatalf("record not found: %t, %t, %v", found, foundExact, err)
		}
		return a.LockHeld, b.LockHeld
	}
	if a, b := held(); a || b {
		t.Fatalf("no lock file yet, but the lock reads as held: %t, %t", a, b)
	}
	unlock, err := l.lockAttempt("match00001", false)
	if err != nil {
		t.Fatal(err)
	}
	if a, b := held(); !a || !b {
		t.Fatalf("a worker holds the attempt lock, but it reads as free: %t, %t", a, b)
	}
	unlock()
	if a, b := held(); a || b {
		t.Fatalf("the worker released the attempt lock, but it reads as held: %t, %t", a, b)
	}
}

// Risk: a lookup leaves a lock file or a directory behind, or changes the journal (attach never writes to it).
func TestUnfinishedAcknowledgementWritesNothing(t *testing.T) {
	tree := func(t *testing.T, l *Local) map[string]string {
		t.Helper()
		seen := map[string]string{}
		err := filepath.WalkDir(filepath.Dir(l.stateDir), func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			info, err := d.Info()
			if err != nil {
				return err
			}
			seen[path] = info.Mode().String() + " " + info.ModTime().String()
			if !d.IsDir() {
				raw, err := os.ReadFile(path)
				seen[path] += " " + string(raw)
				return err
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
		return seen
	}
	check := func(t *testing.T, l *Local, wantFound bool) {
		t.Helper()
		before := tree(t, l)
		if _, found := ackFind(t, l); found != wantFound {
			t.Fatalf("newest match: found=%t", found)
		}
		for _, ref := range []string{"match00001", "missing001"} {
			if _, found, err := l.UnfinishedAcknowledgementAttempt(ref, wpConversation, ackOrigin); err != nil || found != (wantFound && ref == "match00001") {
				t.Fatalf("exact record %s: found=%t, %v", ref, found, err)
			}
		}
		after := tree(t, l)
		if len(before) != len(after) {
			t.Fatalf("the lookups changed the files: before %d entries, after %d", len(before), len(after))
		}
		for path, was := range before {
			if after[path] != was {
				t.Fatalf("the lookups changed %s", path)
			}
		}
	}
	l := localFixture(t)
	// No state directory at all.
	check(t, l, false)
	// A record whose lock directory was never made.
	ackPut(t, l, ackRecord("match00001"))
	check(t, l, true)
	if _, err := os.Lstat(filepath.Join(l.stateDir, platform.AttemptLocksDir)); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("the lookup made the lock directory: %v", err)
	}
	// A record whose lock file exists and is free.
	unlock, err := l.lockAttempt("match00001", false)
	if err != nil {
		t.Fatal(err)
	}
	unlock()
	check(t, l, true)
}
