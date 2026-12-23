package cli

import (
	"errors"
	"io"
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

func withAckIntent(a attemptRecord, intent string) attemptRecord {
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

// Risk: a filter on scope.session is added. It can't identify a first join, and it must not hide a record.
func TestUnfinishedAcknowledgementIgnoresSessionScope(t *testing.T) {
	l := localFixture(t)
	a := ackRecord("scoped0001")
	project := "project"
	a.Scope.Project, a.Scope.Session = &project, &wpSession
	ackPut(t, l, a)
	if got, found := ackFind(t, l); !found || got.Attempt != a.Ref {
		t.Fatalf("newest match with a session in the scope: found=%t %+v", found, got)
	}
	if got, found, err := l.UnfinishedAcknowledgementAttempt(a.Ref, wpConversation, ackOrigin); err != nil || !found || got.Attempt != a.Ref {
		t.Fatalf("exact record with a session in the scope: found=%t %+v, %v", found, got, err)
	}
}

// Risk: a profile of another bus that shares the state directory removes the
// wait file while the first bus's acknowledgement is unfinished (agent-bus#260
// WP04 review round 1). An empty origin matches every bus; a named one only its own.
func TestUnfinishedAcknowledgementAnyOrigin(t *testing.T) {
	l := localFixture(t)
	a := ackRecord("otherbus01")
	a.Scope.Origin = "https://other.example.test"
	ackPut(t, l, a)
	if got, found, err := l.UnfinishedAcknowledgement(wpConversation, "", wpIntent); err != nil || !found || got.Attempt != a.Ref {
		t.Fatalf("newest match on any origin: found=%t %+v, %v", found, got, err)
	}
	if got, found, err := l.UnfinishedAcknowledgementAttempt(a.Ref, wpConversation, ""); err != nil || !found || got.Attempt != a.Ref {
		t.Fatalf("exact record on any origin: found=%t %+v, %v", found, got, err)
	}
	if got, found := ackFind(t, l); found {
		t.Fatalf("a named origin matched another bus's record: %+v", got)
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
		"another intent":       {func(a *attemptRecord) { *a = withAckIntent(*a, ackOtherIntent) }, false},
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
		"older intent is the right one": {[]attemptRecord{ackRecord("aaaaaa0001"), later(withAckIntent(ackRecord("zzzzzz0001"), ackOtherIntent))}, "aaaaaa0001"},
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
		// The exact lookup reads the record it is asked about, and no other.
		if got, found, err := l.UnfinishedAcknowledgementAttempt("match00001", wpConversation, ackOrigin); err != nil || !found || got.Attempt != "match00001" {
			t.Fatalf("exact record beside a corrupt one: found=%t %+v, %v", found, got, err)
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
	// The times are ranked as text, so a bad one that sorts first must not lose to a later record.
	t.Run("no such date beside a later match", func(t *testing.T) {
		l := localFixture(t)
		bad := ackRecord("aaaaaa0001")
		bad.Created = "2026-00-10T10:00:00.000Z"
		ackPut(t, l, bad, ackRecord("zzzzzz0001"))
		_, found, err := l.UnfinishedAcknowledgement(wpConversation, ackOrigin, wpIntent)
		if refusal(t, err, contract.CodeRecordCorrupt); found {
			t.Fatal("a later match hid a record with no creation time")
		}
	})
	t.Run("no such date on another intent", func(t *testing.T) {
		l := localFixture(t)
		bad := withAckIntent(ackRecord("aaaaaa0001"), ackOtherIntent)
		bad.Created = "2026-00-10T10:00:00.000Z"
		ackPut(t, l, bad, ackRecord("zzzzzz0001"))
		if got, found := ackFind(t, l); !found || got.Attempt != "zzzzzz0001" {
			t.Fatalf("a record of another intent decided this lookup: found=%t %+v", found, got)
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

// onAttemptCheck runs step each time the client checks the path of a journal
// record or lock file, before it opens the file. step is not re-entered.
func onAttemptCheck(t *testing.T, step func(path string)) {
	t.Helper()
	inside := false
	ownerCheck = func(checked string) error {
		if !inside {
			inside = true
			step(checked)
			inside = false
		}
		return platform.CheckOwnerOnly(checked)
	}
	t.Cleanup(func() { ownerCheck = platform.CheckOwnerOnly })
}

// Whole-diff review of agent-bus#260, finding 2. Risk: the scan lists record
// A, record B is then published for the same intent, and A finishes before it
// is read. A record was unfinished throughout, so the answer is never "none".
func TestUnfinishedAcknowledgementScanSeesReplacement(t *testing.T) {
	// In each of the first `times` scans, the read of the newest record is
	// preceded by the publication of the next record and the end of that one.
	for name, times := range map[string]int{"once": 1, "every look": ackLooks} {
		t.Run(name, func(t *testing.T) {
			l := localFixture(t)
			refs := []string{"aaaaaa0001", "bbbbbb0001", "cccccc0001", "dddddd0001", "eeeeee0001"}
			ackPut(t, l, ackRecord(refs[0]))
			n, checks := 0, 0
			onAttemptCheck(t, func(path string) {
				if n == times || path != l.attemptFile(refs[n]) {
					return
				}
				// A record published under a scan is first read by that look's check of new records.
				if checks++; n > 0 && checks == 1 {
					return
				}
				n, checks = n+1, 0
				ackPut(t, l, ackRecord(refs[n]))
				if err := os.Remove(l.attemptFile(refs[n-1])); err != nil {
					t.Error(err)
				}
			})
			got, found, err := l.UnfinishedAcknowledgement(wpConversation, ackOrigin, wpIntent)
			if times == 1 {
				if err != nil || !found || got.Attempt != refs[1] {
					t.Fatalf("record B replaced A under the scan: found=%t %+v, %v", found, got, err)
				}
				return
			}
			// It never settles: "look again", never "none".
			if found || n != times {
				t.Fatalf("a record that finished was returned, or a look was not disturbed (%d of %d): %+v", n, times, got)
			}
			wantRefusal(t, err, contract.CodeBusy, "")
		})
	}
}

// Whole-diff review of agent-bus#260, round 2, finding 1. Risk: another
// conversation publishes a record during every scan. That record can't hide an
// acknowledgement of this join, so the answer is "none", never busy: attach
// with no record of its own must end.
func TestUnfinishedAcknowledgementScanIgnoresUnrelatedRecord(t *testing.T) {
	l := localFixture(t)
	other := "other-conversation"
	unrelated := func(ref string) attemptRecord {
		a := ackRecord(ref)
		a.Scope.Conversation = &other
		return a
	}
	ackPut(t, l, unrelated("aaaaaa0001"))
	n := 0
	onAttemptCheck(t, func(path string) {
		if path == l.attemptFile("aaaaaa0001") {
			n++
			ackPut(t, l, unrelated("bbbbbb000"+string(rune('0'+n))))
		}
	})
	got, found, err := l.UnfinishedAcknowledgement(wpConversation, ackOrigin, wpIntent)
	if err != nil || found || n != 1 {
		t.Fatalf("an unrelated record published under the scan: found=%t %+v, %v, after %d scans", found, got, err, n)
	}
}

// Whole-diff review of agent-bus#260, finding 6. Risk: the lookup reads the
// record as sent. A discard then takes its lock and marks it, and still holds
// the lock when the lookup probes it. A marked record is never sent, so the
// lookup must not offer it for replay.
func TestUnfinishedAcknowledgementDiscardedUnderLock(t *testing.T) {
	for _, lookup := range []string{"newest", "exact"} {
		t.Run(lookup, func(t *testing.T) {
			l := localFixture(t)
			a := ackRecord("match00001")
			ackPut(t, l, a)
			unlock, err := l.lockAttempt(a.Ref, false) // creates the lock file
			if err != nil {
				t.Fatal(err)
			}
			unlock()
			onAttemptCheck(t, func(path string) {
				if path != ackLockFile(l, a.Ref) || a.State == "discarded" {
					return
				}
				unlock, err := l.lockAttempt(a.Ref, false)
				if err != nil {
					t.Fatal(err)
				}
				t.Cleanup(unlock)
				a.State = "discarded"
				ackPut(t, l, a)
			})
			var got UnfinishedAck
			var found bool
			if lookup == "exact" {
				got, found, err = l.UnfinishedAcknowledgementAttempt(a.Ref, wpConversation, ackOrigin)
			} else {
				got, found, err = l.UnfinishedAcknowledgement(wpConversation, ackOrigin, wpIntent)
			}
			if err != nil || found || a.State != "discarded" {
				t.Fatalf("a discarded record was offered for replay: found=%t %+v, %v", found, got, err)
			}
		})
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
			// The mode and the time are asked of the open file or directory and
			// not taken from the listing (d.Info). On Windows a listing can give
			// a directory's old time and the new one later, which reads as a
			// change no lookup made. The listing still gives the kind of entry,
			// so a link put in place of a file is seen.
			file, err := os.Open(path)
			if err != nil {
				return err
			}
			defer file.Close()
			info, err := file.Stat()
			if err != nil {
				return err
			}
			seen[path] = d.Type().String() + " " + info.Mode().String() + " " + info.ModTime().String()
			if !d.IsDir() {
				raw, err := io.ReadAll(file)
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

// ackOnOwnerCheck runs step when the path check reaches its owner check of path:
// after the file was seen, and before it is opened.
func ackOnOwnerCheck(t *testing.T, step func(path string)) {
	t.Helper()
	ownerCheck = func(path string) error {
		step(path)
		return platform.CheckOwnerOnly(path)
	}
	t.Cleanup(func() { ownerCheck = platform.CheckOwnerOnly })
}

func ackLockFile(l *Local, ref string) string {
	return filepath.Join(l.stateDir, platform.AttemptLocksDir, ref+platform.AttemptLockSuffix)
}

// Risk: record B settles while its path is checked, and attach stops with unsafe_location
// although record A is still unfinished for the same intent.
func TestUnfinishedAcknowledgementRecordRemovedDuringPathCheck(t *testing.T) {
	later := ackRecord("zzzzzz0001")
	later.Created = ackLater
	for _, lookup := range []string{"newest", "exact"} {
		t.Run(lookup, func(t *testing.T) {
			l := localFixture(t)
			ackPut(t, l, ackRecord("aaaaaa0001"), later)
			removed := 0
			ackOnOwnerCheck(t, func(path string) {
				if path == l.attemptFile(later.Ref) {
					removed++
					if err := os.Remove(path); err != nil {
						t.Error(err)
					}
				}
			})
			if lookup == "exact" {
				got, found, err := l.UnfinishedAcknowledgementAttempt(later.Ref, wpConversation, ackOrigin)
				if err != nil || found || removed != 1 {
					t.Fatalf("exact record removed during its path check (%d removals): found=%t %+v, %v", removed, found, got, err)
				}
				return
			}
			got, found, err := l.UnfinishedAcknowledgement(wpConversation, ackOrigin, wpIntent)
			if err != nil || !found || got.Attempt != "aaaaaa0001" || removed != 1 {
				t.Fatalf("newest record removed during its path check (%d removals): found=%t %+v, %v", removed, found, got, err)
			}
		})
	}
}

// Risk: a worker removes its lock file while the lookup checks the path, and the lookup fails.
func TestUnfinishedAcknowledgementLockRemovedDuringPathCheck(t *testing.T) {
	for _, lookup := range []string{"newest", "exact"} {
		t.Run(lookup, func(t *testing.T) {
			l := localFixture(t)
			ackPut(t, l, ackRecord("match00001"))
			unlock, err := l.lockAttempt("match00001", false)
			if err != nil {
				t.Fatal(err)
			}
			unlock()
			removed := 0
			ackOnOwnerCheck(t, func(path string) {
				if path == ackLockFile(l, "match00001") {
					removed++
					if err := os.Remove(path); err != nil {
						t.Error(err)
					}
				}
			})
			find := func() (UnfinishedAck, bool, error) {
				return l.UnfinishedAcknowledgement(wpConversation, ackOrigin, wpIntent)
			}
			if lookup == "exact" {
				find = func() (UnfinishedAck, bool, error) {
					return l.UnfinishedAcknowledgementAttempt("match00001", wpConversation, ackOrigin)
				}
			}
			got, found, err := find()
			if err != nil || !found || got.LockHeld || removed != 1 {
				t.Fatalf("lock removed during its path check (%d removals): found=%t %+v, %v", removed, found, got, err)
			}
		})
	}
}

// Risk: a worker settles record B and releases its lock between the read and the probe.
// The lookup then reports a finished attempt as unfinished and free, with a replay command.
func TestUnfinishedAcknowledgementSettledBeforeProbe(t *testing.T) {
	later := ackRecord("zzzzzz0001")
	later.Created = ackLater
	// settle runs once, after the lookup has read the record and before it probes the lock.
	start := func(t *testing.T, l *Local) {
		t.Helper()
		unlock, err := l.lockAttempt(later.Ref, false)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(unlock)
		done := false
		ackOnOwnerCheck(t, func(path string) {
			if path != ackLockFile(l, later.Ref) || done {
				return
			}
			done = true
			if err := os.Remove(l.attemptFile(later.Ref)); err != nil {
				t.Error(err)
			}
			unlock()
		})
	}
	t.Run("exact", func(t *testing.T) {
		l := localFixture(t)
		ackPut(t, l, ackRecord("aaaaaa0001"), later)
		start(t, l)
		if got, found, err := l.UnfinishedAcknowledgementAttempt(later.Ref, wpConversation, ackOrigin); err != nil || found {
			t.Fatalf("a record settled before the probe was reported: found=%t %+v, %v", found, got, err)
		}
	})
	// The record is still on disk, but in a finished state.
	t.Run("exact, marked settled", func(t *testing.T) {
		l := localFixture(t)
		ackPut(t, l, later)
		unlock, err := l.lockAttempt(later.Ref, false)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(unlock)
		ackOnOwnerCheck(t, func(path string) {
			if path == ackLockFile(l, later.Ref) {
				finished := later
				finished.State = "settled"
				ackPut(t, l, finished)
				unlock()
			}
		})
		if got, found, err := l.UnfinishedAcknowledgementAttempt(later.Ref, wpConversation, ackOrigin); err != nil || found {
			t.Fatalf("a record marked settled before the probe was reported: found=%t %+v, %v", found, got, err)
		}
	})
	t.Run("newest falls back to the older record", func(t *testing.T) {
		l := localFixture(t)
		ackPut(t, l, ackRecord("aaaaaa0001"), later)
		start(t, l)
		got, found, err := l.UnfinishedAcknowledgement(wpConversation, ackOrigin, wpIntent)
		if err != nil || !found || got.Attempt != "aaaaaa0001" || got.LockHeld || got.Command != "agent-bus governance acknowledge --attempt aaaaaa0001" {
			t.Fatalf("after the newer record settled: found=%t %+v, %v", found, got, err)
		}
	})
	t.Run("newest with nothing left", func(t *testing.T) {
		l := localFixture(t)
		ackPut(t, l, later)
		start(t, l)
		if got, found, err := l.UnfinishedAcknowledgement(wpConversation, ackOrigin, wpIntent); err != nil || found {
			t.Fatalf("a record settled before the probe was reported: found=%t %+v, %v", found, got, err)
		}
	})
	// Each look finds a record that settles before its probe. The lookup stops and says so.
	t.Run("bounded", func(t *testing.T) {
		l := localFixture(t)
		refs := []string{"aaaaaa0001", "bbbbbb0001", "cccccc0001", "dddddd0001", "eeeeee0001"}
		for _, ref := range refs {
			ackPut(t, l, ackRecord(ref))
			unlock, err := l.lockAttempt(ref, false)
			if err != nil {
				t.Fatal(err)
			}
			unlock()
		}
		settled := 0
		ackOnOwnerCheck(t, func(path string) {
			if ref, ok := strings.CutSuffix(filepath.Base(path), platform.AttemptLockSuffix); ok && filepath.Dir(path) == filepath.Dir(ackLockFile(l, ref)) {
				settled++
				if err := os.Remove(l.attemptFile(ref)); err != nil {
					t.Error(err)
				}
			}
		})
		_, found, err := l.UnfinishedAcknowledgement(wpConversation, ackOrigin, wpIntent)
		refusal, ok := errors.AsType[*contract.Refusal](err)
		if found || !ok || refusal.Code != contract.CodeBusy || settled != 4 {
			t.Fatalf("after %d records settled before their probes: found=%t, %v", settled, found, err)
		}
		if _, err := l.readAttempt("aaaaaa0001"); err != nil {
			t.Fatalf("the lookup did not stop while a record remained: %v", err)
		}
	})
}
