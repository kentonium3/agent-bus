package cli

import (
	"cmp"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
)

// journalRefs lists the references of the journal's records.
func (l *Local) journalRefs() (refs []string, err error) {
	path, err := l.stateFile("attempts", "candidate", ".json", false)
	if err != nil {
		return nil, err
	}
	entries, err := os.ReadDir(filepath.Dir(path))
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, unsafeLocation("attempts")
	}
	for _, entry := range entries {
		if ref, ok := strings.CutSuffix(entry.Name(), ".json"); ok && attemptRef.Pattern.MatchString(ref) {
			refs = append(refs, ref)
		}
	}
	return refs, nil
}

// attempts reads the journal and returns the records that keep accepts, newest
// first: the latest created_at, then the greater reference. keep runs on every
// record, so a newer record it rejects can't hide an older match. A record
// that can't be read is an error, never "none".
func (l *Local) attempts(keep func(attemptRecord) bool) (kept []attemptRecord, err error) {
	refs, err := l.journalRefs()
	if err != nil {
		return nil, err
	}
	for _, ref := range refs {
		a, err := l.readAttempt(ref)
		// Settlement can remove a journal entry between listing and reading it.
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, err
		}
		if keep(a) {
			kept = append(kept, a)
		}
	}
	slices.SortFunc(kept, func(a, b attemptRecord) int {
		return cmp.Or(cmp.Compare(b.Created, a.Created), cmp.Compare(b.Ref, a.Ref))
	})
	return kept, nil
}

// newestAttempt returns the newest record that keep accepts.
func (l *Local) newestAttempt(keep func(attemptRecord) bool) (attemptRecord, bool, error) {
	kept, err := l.attempts(keep)
	if err != nil || len(kept) == 0 {
		return attemptRecord{}, false, err
	}
	return kept[0], true, nil
}

// UnfinishedAck describes an unfinished governance acknowledgement in the
// attempt journal. It holds nothing secret: no record body, bearer or nonce.
type UnfinishedAck struct {
	Attempt string
	// Intent is the join intent the acknowledgement names, or "" when it names none.
	Intent  string
	Created time.Time
	// LockHeld reports whether a process was working on the attempt when it was read.
	LockHeld bool
	// Command replays the attempt.
	Command string
}

// UnfinishedAcknowledgement finds the newest unfinished acknowledgement of the
// join intent for the conversation on the bus at origin. It reads the journal
// and the attempt lock, and writes nothing. An empty origin matches every bus:
// profiles of different buses can share a state directory, and with it the
// conversation's wait file.
func (l *Local) UnfinishedAcknowledgement(conversation, origin, intent string) (UnfinishedAck, bool, error) {
	for range ackLooks {
		before, err := l.journalRefs()
		if err != nil {
			return UnfinishedAck{}, false, err
		}
		undated := false
		a, found, err := l.newestAttempt(func(a attemptRecord) bool {
			named, ok := unfinishedAck(a, conversation, origin)
			if !ok || intent == "" || named != intent {
				return false
			}
			// The scan ranks created_at as text, so every match must hold a real time.
			if _, err := contract.ParseTime(a.Created); err != nil {
				undated = true
			}
			return true
		})
		if err == nil && undated {
			err = contract.Refuse(contract.CodeRecordCorrupt)
		}
		if err != nil {
			return UnfinishedAck{}, false, err
		}
		if !found {
			// The scan misses a record published after it listed the journal, and
			// the record that one replaces can finish before it is read. So "none"
			// counts only when the journal gained no record for this join meanwhile.
			// A new record that is already gone may have been one, replaced in turn.
			after, err := l.journalRefs()
			for _, ref := range after {
				if err != nil || slices.Contains(before, ref) {
					continue
				}
				var a attemptRecord
				if a, err = l.readAttempt(ref); errors.Is(err, os.ErrNotExist) {
					found, err = true, nil
				}
				a.State = "" // a finished record of this join counts too
				named, ok := unfinishedAck(a, conversation, origin)
				found = found || err == nil && ok && named == intent
			}
			if err != nil || !found {
				return UnfinishedAck{}, false, err
			}
			continue
		}
		// A record that settled under the lookup is not a match; an older one can remain.
		if ack, found, err := l.describeAck(a, conversation, origin); err != nil || found {
			return ack, found, err
		}
	}
	return UnfinishedAck{}, false, contract.Refuse(contract.CodeBusy)
}

// UnfinishedAcknowledgementAttempt applies the same checks to the one record
// named ref, without scanning: a newer record for the same intent can't stand
// in for it. The caller compares the result's Intent.
func (l *Local) UnfinishedAcknowledgementAttempt(ref, conversation, origin string) (UnfinishedAck, bool, error) {
	a, err := l.readAttempt(ref)
	if errors.Is(err, os.ErrNotExist) {
		return UnfinishedAck{}, false, nil
	}
	if err != nil {
		return UnfinishedAck{}, false, err
	}
	return l.describeAck(a, conversation, origin)
}

// unfinishedAck reports whether a is an unfinished acknowledgement for the
// conversation and origin, and the join intent it names. scope.session is not
// checked: it is empty on every acknowledgement of a join.
func unfinishedAck(a attemptRecord, conversation, origin string) (intent string, ok bool) {
	if a.Operation != "governance.acknowledge" || a.State == "settled" || a.State == "discarded" ||
		origin != "" && a.Scope.Origin != origin || !sameString(a.Scope.Conversation, &conversation) {
		return "", false
	}
	var body map[string]json.RawMessage
	_ = json.Unmarshal(a.Intent.Body, &body)
	return fieldString(body, "intent"), true
}

func (l *Local) describeAck(a attemptRecord, conversation, origin string) (UnfinishedAck, bool, error) {
	intent, ok := unfinishedAck(a, conversation, origin)
	if !ok {
		return UnfinishedAck{}, false, nil
	}
	created, err := contract.ParseTime(a.Created)
	if err != nil {
		return UnfinishedAck{}, false, contract.Refuse(contract.CodeRecordCorrupt)
	}
	path, err := l.stateFile(platform.AttemptLocksDir, a.Ref, platform.AttemptLockSuffix, false)
	held := false
	if err == nil {
		held, err = platform.LockHeld(path)
	}
	if err != nil {
		// The file role is the one lockAttempt reports; attempt-locks is only a directory name.
		return UnfinishedAck{}, false, unsafeLocation("attempts")
	}
	// A worker can settle the record and release its lock between the read and the
	// probe, and a discard can mark it and still hold the lock. So the record
	// counts only if it is still unfinished after the probe.
	again, err := l.readAttempt(a.Ref)
	if _, unfinished := unfinishedAck(again, conversation, origin); errors.Is(err, os.ErrNotExist) || err == nil && !unfinished {
		return UnfinishedAck{}, false, nil
	}
	if err != nil {
		return UnfinishedAck{}, false, err
	}
	// The reply an uncertain attempt gets, so the command is the one the agent was given.
	cmd, _ := commandFor(a.Operation)
	reply := withAttempt(localReply(a.Operation, contract.Refuse(contract.CodeOutcomeUnknown)), cmd, a.Ref, false)
	return UnfinishedAck{Attempt: a.Ref, Intent: intent, Created: created, LockHeld: held, Command: reply.Command}, true, nil
}

// ackLooks bounds how often the newest lookup looks again after the journal changed under it.
const ackLooks = 4
