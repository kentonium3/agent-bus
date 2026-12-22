package cli

import (
	"context"
	"errors"
	"os"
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
// before the wait needs action. A command writes its record just before it
// takes the lock, so one free check proves nothing.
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

// DeleteAttachWait removes the conversation's wait file. A missing file is not an error.
func (l *Local) DeleteAttachWait(conversation string) error {
	path, err := l.stateFile("attach", conversation, ".wait", false)
	if err != nil {
		return err
	}
	if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
		return unsafeLocation("attach")
	}
	return nil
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

// reportedWait checks every condition for reporting the conversation's wait
// (D113): attach runs and says it waits, the deadline has not passed, the exact
// record the file names is unfinished for this conversation, the file's intent
// and this profile's bus origin, and this profile holds the pending join.
// found is false when there is no wait to report. A read error is returned as itself.
func (c *Client) reportedWait(conversation, origin string) (wait AttachWait, ack UnfinishedAck, found bool, err error) {
	if wait, found, err = c.local.ReadAttachWait(conversation); err != nil || !found {
		return wait, ack, false, err
	}
	lock, err := c.local.stateFile("attach", conversation, ".lock", false)
	attached := false
	if err == nil {
		if attached, err = platform.LockHeld(lock); err != nil {
			err = unsafeLocation("attach")
		}
	}
	if err != nil || !attached || !wait.Waiting || !c.clock.Now().Before(wait.Deadline) {
		return wait, ack, false, err
	}
	// The record the file names, never the newest match in its place.
	ack, found, err = c.local.UnfinishedAcknowledgementAttempt(wait.Attempt, conversation, origin)
	if err != nil || !found || ack.Intent != wait.Intent {
		return wait, ack, false, err
	}
	// Another profile can share the state directory; only this one's pending join counts.
	st, err := c.local.loadBearers()
	if err != nil {
		return wait, ack, false, err
	}
	found = slices.ContainsFunc(st.Pending, func(p pendingEntry) bool {
		return p.Kind == "session" && sameString(p.ConversationRef, &conversation) && sameString(p.Intent, &ack.Intent)
	})
	return wait, ack, found, nil
}

// noSession reports whether err is the refusal wake status gives for a
// conversation with no saved session on a configured profile. A missing
// configuration gives the same code and leaves cfg empty.
func noSession(cfg Config, err error) bool {
	refusal, ok := errors.AsType[*contract.Refusal](err)
	return ok && refusal.Code == contract.CodeCredentialMissing && cfg.Origin != ""
}

// unsettledWait answers wake status for a conversation with no saved session,
// from local state alone. With no wait to report it returns missing, the
// refusal the command gives today. A session saved during the second between
// the two lock checks gives the normal request's target instead.
func (c *Client) unsettledWait(
	ctx context.Context,
	conversation, origin string,
	missing error,
	target func() (writeRun, Config, error),
) (writeRun, error) {
	if !conversationRef.Pattern.MatchString(conversation) {
		return writeRun{}, missing
	}
	wait, ack, found, err := c.reportedWait(conversation, origin)
	seen := []AckObservation{{ack.Attempt, ack.LockHeld, ackGap.now()}}
	if err == nil && found && !ack.LockHeld {
		select {
		case <-ctx.Done():
			return writeRun{}, contract.Refuse(contract.CodeInterrupted)
		case <-ackGap.after(AckFreeGap):
		}
		at := ackGap.now()
		// Every condition again, on a fresh read of the file. The session is read
		// after the record: it is saved before the record is removed, so a record
		// that finished meanwhile can't hide it.
		wait, ack, found, err = c.reportedWait(conversation, origin)
		if run, cfg, refused := target(); !noSession(cfg, refused) {
			return run, refused
		}
		seen = append(seen, AckObservation{ack.Attempt, ack.LockHeld, at})
	}
	if err != nil {
		return writeRun{}, err
	}
	if !found {
		return writeRun{}, missing
	}
	state := AckWaitState(seen...)
	answer := contract.Refuse(contract.CodeAcknowledgementUnsettled).
		WithData(ackWaitData{conversation, state, contract.FormatTime(wait.Deadline)})
	if state == AckNeedsAction {
		answer.Command = ack.Command
	}
	return writeRun{}, answer
}
