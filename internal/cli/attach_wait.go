package cli

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
)

// The two states of a wait on an unfinished acknowledgement (D113). The state
// is computed each time and never stored.
const (
	AckSaving      = "saving"
	AckNeedsAction = "needs_action"
)

// AckFreeGap is the least real time between two free lock checks of one record
// before the wait needs action. The lock is free for a moment between two
// holders, such as a command that ends and its replay that starts, so one
// free check proves nothing.
const AckFreeGap = time.Second

// AttachWait is the wait file attach/<C>.wait (local.attach-wait). It records
// that attach waits on an unfinished acknowledgement for a join intent. attach
// is its only writer. It holds no bearer, nonce or proof.
type AttachWait struct {
	Conversation string
	// Intent is the join the wait and its deadline belong to.
	Intent string
	// Attempt is the unfinished acknowledgement attach waits on now.
	Attempt  string
	Deadline time.Time
	// Waiting is trusted only while the conversation's attach lock is held.
	Waiting bool
}

type attachWaitFile struct {
	SchemaVersion int    `json:"schema_version"`
	Conversation  string `json:"conversation_ref"`
	Intent        string `json:"intent"`
	Attempt       string `json:"attempt"`
	Deadline      string `json:"deadline"`
	Waiting       bool   `json:"waiting"`
}

var attachWaitShape = versioned(object(
	contract.RequiredMember("conversation_ref", conversationRef), contract.RequiredMember("intent", intentID),
	contract.RequiredMember("attempt", attemptRef), contract.RequiredMember("deadline", attemptTime),
	contract.RequiredMember("waiting", boolean),
))

// ReadAttachWait reads the conversation's wait file. A missing file is "no
// wait". A malformed one is record_corrupt and an unsafe one unsafe_location,
// both with the file role attach; neither is ever "no wait". It writes nothing.
func (l *Local) ReadAttachWait(conversation string) (AttachWait, bool, error) {
	path, err := l.stateFile("attach", conversation, ".wait", false)
	if err != nil {
		return AttachWait{}, false, err
	}
	raw, err := platform.ReadOwnerFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return AttachWait{}, false, nil
	}
	if err != nil {
		return AttachWait{}, false, unsafeLocation("attach")
	}
	corrupt := contract.Refuse(contract.CodeRecordCorrupt).WithData(map[string]string{"role": "attach"})
	var file attachWaitFile
	if err := decodeMachine(raw, attachWaitShape, &file, corrupt); err != nil {
		return AttachWait{}, false, err
	}
	// The shape checks the digits of the deadline, not the date.
	deadline, err := contract.ParseTime(file.Deadline)
	if err != nil || file.Conversation != conversation {
		return AttachWait{}, false, corrupt
	}
	return AttachWait{file.Conversation, file.Intent, file.Attempt, deadline, file.Waiting}, true, nil
}

// WriteAttachWait replaces the wait file of wait.Conversation atomically and
// owner-only. The deadline is kept to the millisecond.
func (l *Local) WriteAttachWait(wait AttachWait) error {
	raw := jsonValue(attachWaitFile{1, wait.Conversation, wait.Intent, wait.Attempt, contract.FormatTime(wait.Deadline), wait.Waiting})
	path, err := l.stateFile("attach", wait.Conversation, ".wait", true)
	if err != nil {
		return err
	}
	if _, invalid := contract.Decode(raw, attachWaitShape); invalid != nil {
		return invalid
	}
	if err := platform.WriteAtomic(path, raw, 0600); err != nil {
		return unsafeLocation("attach")
	}
	return nil
}

// DeleteAttachWait removes the conversation's wait file, for a caller that
// found no unfinished acknowledgement. It flushes the journal folder first: a
// discard or a delete that is not on disk yet can come back, and its deadline
// must not be lost before it. A missing file is not an error.
func (l *Local) DeleteAttachWait(conversation string) error {
	path, err := l.stateFile("attach", conversation, ".wait", false)
	if err != nil {
		return err
	}
	if err := syncAttemptDirectory(filepath.Join(l.stateDir, "attempts")); err != nil && !errors.Is(err, os.ErrNotExist) {
		return unsafeLocation("attempts")
	}
	if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
		return unsafeLocation("attach")
	}
	return nil
}

// JoinHeld reads the conversation's saved session, and whether this profile
// holds the pending join of intent. Both come from one read of the store:
// saving a session drops the pending join, so two reads could miss both. It
// writes nothing.
func (l *Local) JoinHeld(conversation, intent string) (session string, held bool, err error) {
	st, err := l.loadBearers()
	if err != nil {
		return "", false, err
	}
	if saved, ok := st.sessionFor(conversation); ok {
		session = saved.Session
	}
	return session, slices.ContainsFunc(st.Pending, func(p pendingEntry) bool {
		return p.Kind == "session" && sameString(p.ConversationRef, &conversation) && sameString(p.Intent, &intent)
	}), nil
}

// AckObservation is one look at an unfinished acknowledgement: which record,
// whether its lock was held, and when. At is real time, never the clock used
// for deadlines, which a contract run holds still.
type AckObservation struct {
	Attempt  string
	LockHeld bool
	At       time.Time
}

// AckWaitState decides between AckSaving and AckNeedsAction from the
// observations so far, oldest first. It is the one decision for attach and for
// wake status. The wait needs action only when the newest observations are
// free checks of one record that span AckFreeGap. A held lock or a different
// record restarts the count.
func AckWaitState(observations ...AckObservation) string {
	if len(observations) == 0 {
		return AckSaving
	}
	last := observations[len(observations)-1]
	for _, seen := range slices.Backward(observations) {
		if seen.LockHeld || seen.Attempt != last.Attempt {
			break
		}
		if last.At.Sub(seen.At) >= AckFreeGap {
			return AckNeedsAction
		}
	}
	return AckSaving
}

// ackGap is the real time between the two lock checks of wake status. Tests step it by hand.
var ackGap = struct {
	now   func() time.Time
	after func(time.Duration) <-chan time.Time
}{time.Now, time.After}

type ackWaitData struct {
	Conversation string `json:"conversation_ref"`
	State        string `json:"state"`
	Deadline     string `json:"deadline"`
}

// ackLook is the last look of one pass at the record the wait file names, with
// the real time just before and just after it. repeated says the file changed
// under an earlier look of the pass.
type ackLook struct {
	wait     AttachWait
	ack      UnfinishedAck
	from, to time.Time
	repeated bool
}

// reportedWait checks every condition for reporting the conversation's wait
// (D113): attach runs and says it waits, the deadline has not passed, the exact
// record the file names is unfinished for this conversation, the file's intent
// and origin, and this profile holds the pending join. The result describes one
// moment: once the record's lock was probed the file must still say the same,
// and everything else is checked after that. found is false when there is no
// wait to report. A read error is returned as itself.
func (c *Client) reportedWait(conversation, origin string) (look ackLook, found bool, err error) {
	for n := range ackLooks {
		look.repeated = n > 0
		if look.wait, found, err = c.local.ReadAttachWait(conversation); err != nil || !found {
			return look, false, err
		}
		look.from = ackGap.now()
		// The record the file names, never the newest match in its place.
		look.ack, _, err = c.local.UnfinishedAcknowledgementAttempt(look.wait.Attempt, conversation, origin)
		if err != nil {
			return look, false, err
		}
		look.to = ackGap.now()
		// attach may have moved to another record while this one was read and probed.
		again, exists, err := c.local.ReadAttachWait(conversation)
		if err != nil || !exists {
			return look, false, err
		}
		if again != look.wait {
			continue
		}
		lock, err := c.local.stateFile("attach", conversation, ".lock", false)
		if err != nil {
			return look, false, err
		}
		attached, err := platform.LockHeld(lock)
		if err != nil {
			return look, false, unsafeLocation("attach")
		}
		// A record that is gone or finished has no intent to match.
		if look.ack.Intent != look.wait.Intent || !attached || !look.wait.Waiting || !c.clock.Now().Before(look.wait.Deadline) {
			return look, false, nil
		}
		// Another profile can share the state directory; only this one's pending join counts.
		_, held, err := c.local.JoinHeld(conversation, look.ack.Intent)
		return look, held, err
	}
	// The file changed under every look: "look again", never "no wait".
	return look, false, &contract.Refusal{Code: contract.CodeBusy, RetryAfter: 1}
}

// noSession reports whether err is the refusal wake status gives for a
// conversation with no saved session on a configured profile. A missing
// configuration gives the same code and leaves cfg empty.
func noSession(cfg Config, err error) bool {
	refusal, ok := errors.AsType[*contract.Refusal](err)
	return ok && refusal.Code == contract.CodeCredentialMissing && cfg.Origin != ""
}

// unsettledWait answers the wake status command for a conversation with no
// saved session, from local state alone. With no wait to report it returns
// missing, the refusal the command gives today. target resolves the normal
// request again after each look: a session saved meanwhile sends that request.
func (c *Client) unsettledWait(
	ctx context.Context,
	conversation, origin string,
	missing error,
	target func() (writeRun, Config, error),
) (writeRun, error) {
	if !conversationRef.Pattern.MatchString(conversation) {
		return writeRun{}, missing
	}
	var first AckObservation
	for pass := 1; ; pass++ {
		look, found, err := c.reportedWait(conversation, origin)
		// The session is read after the record: it is saved before the record is
		// removed, so a record that finished meanwhile can't hide it.
		run, cfg, refused := target()
		if !noSession(cfg, refused) {
			return run, refused
		}
		if cfg.Origin != origin {
			// The profile now names another bus. Only an error that holds there too is its own.
			_, _, err = c.reportedWait(conversation, cfg.Origin)
			found = false
		}
		if err == nil && !found {
			err = missing
		}
		if err != nil {
			return writeRun{}, err
		}
		// A free lock is checked a second time, AckFreeGap later, with every condition
		// repeated: the earlier look counts from its end, the later from its start.
		// A second pass that repeated its look saw the file change and proves nothing.
		if look.ack.LockHeld || pass == 2 {
			state := AckSaving
			if !look.repeated {
				state = AckWaitState(first, AckObservation{look.wait.Attempt, look.ack.LockHeld, look.from})
			}
			answer := contract.Refuse(contract.CodeAcknowledgementUnsettled).
				WithData(ackWaitData{conversation, state, contract.FormatTime(look.wait.Deadline)})
			answer.Command = "agent-bus wake status --conversation " + conversation // saving: ask again
			if state == AckNeedsAction {
				answer.Command = look.ack.Command
			}
			return writeRun{}, answer
		}
		first = AckObservation{look.wait.Attempt, false, look.to}
		select {
		case <-ctx.Done():
		case <-ackGap.after(AckFreeGap):
		}
		if ctx.Err() != nil {
			return writeRun{}, contract.Refuse(contract.CodeInterrupted)
		}
	}
}
