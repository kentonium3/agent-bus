package cli

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
)

// newestAttempt reads the journal and returns the newest record that keep
// accepts: the latest created_at, then the greater reference. keep runs on
// every record, so a newer record it rejects can't hide an older match. A
// record that can't be read is an error, never "none".
func (l *Local) newestAttempt(keep func(attemptRecord) bool) (newest attemptRecord, found bool, err error) {
	path, err := l.stateFile("attempts", "candidate", ".json", false)
	if err != nil {
		return attemptRecord{}, false, err
	}
	entries, err := os.ReadDir(filepath.Dir(path))
	if errors.Is(err, os.ErrNotExist) {
		return attemptRecord{}, false, nil
	}
	if err != nil {
		return attemptRecord{}, false, unsafeLocation("attempts")
	}
	for _, entry := range entries {
		ref, ok := strings.CutSuffix(entry.Name(), ".json")
		if !ok || !attemptRef.Pattern.MatchString(ref) {
			continue
		}
		a, err := l.readAttempt(ref)
		// Settlement can remove a journal entry between listing and reading it.
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return attemptRecord{}, false, err
		}
		if !keep(a) {
			continue
		}
		// Multiple retained records: the newest wins, without merging them.
		if a.Created > newest.Created || a.Created == newest.Created && a.Ref > newest.Ref {
			newest = a
		}
	}
	return newest, newest.Ref != "", nil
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
// and the attempt lock, and writes nothing.
func (l *Local) UnfinishedAcknowledgement(conversation, origin, intent string) (UnfinishedAck, bool, error) {
	a, found, err := l.newestAttempt(func(a attemptRecord) bool {
		named, ok := unfinishedAck(a, conversation, origin)
		return ok && intent != "" && named == intent
	})
	if err != nil || !found {
		return UnfinishedAck{}, false, err
	}
	return l.describeAck(a, conversation, origin)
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
		a.Scope.Origin != origin || !sameString(a.Scope.Conversation, &conversation) {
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
	// The reply an uncertain attempt gets, so the command is the one the agent was given.
	cmd, _ := commandFor(a.Operation)
	reply := withAttempt(localReply(a.Operation, contract.Refuse(contract.CodeOutcomeUnknown)), cmd, a.Ref, false)
	return UnfinishedAck{Attempt: a.Ref, Intent: intent, Created: created, LockHeld: held, Command: reply.Command}, true, nil
}
