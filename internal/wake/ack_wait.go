package wake

import (
	"context"
	"time"

	"github.com/kentonium3/agent-bus/internal/cli"
	"github.com/kentonium3/agent-bus/internal/contract"
)

// ackFallbackSeconds bounds a wait whose join expiry attach does not know,
// counted from when the acknowledgement was recorded (D113).
const ackFallbackSeconds = 1800

// Seams for tests that must act between two steps of the wait, or hold one.
var (
	findUnfinishedAck = (*cli.Local).UnfinishedAcknowledgement
	readAttachWait    = (*cli.Local).ReadAttachWait
	writeAttachWait   = (*cli.Local).WriteAttachWait
	deleteAttachWait  = (*cli.Local).DeleteAttachWait
)

// ackWait is one wait on the unfinished acknowledgement of a join intent
// (D113). attach sends no bus request while it runs, and never sends or
// replays an acknowledgement.
type ackWait struct {
	s              *supervisor
	intent, origin string
	began          time.Time // real time of the conflict
	known          time.Time // the join's expiry, when the reply or join gave it
	seen           bool      // an unfinished acknowledgement was found
	// file is the wait file as this wait last read or wrote it.
	file           cli.AttachWait
	loaded, exists bool
	// free is the first of the newest unbroken run of free checks of one record.
	free *cli.AckObservation
	// notice has a record once its stderr line is written; true once the writer
	// accepted its notification.
	notice     map[string]bool
	posting    chan bool
	postingFor string
}

// ackOrigin returns the bus origin that acknowledgement records carry. A
// profile with no configuration has recorded none, so there is nothing to
// wait on. An unsafe or malformed configuration is an error.
func (s *supervisor) ackOrigin() (origin string, configured bool, err error) {
	cfg, err := s.local.ReadConfig()
	if codeOf(cli.Reply{}, err) == contract.CodeCredentialMissing {
		return "", false, nil
	}
	return cfg.Origin, err == nil, err
}

// adoptNewer moves the pin to a newer pending intent of the conversation, as
// join does before a poll.
func (s *supervisor) adoptNewer(pin string, current cli.Conversation) (string, error) {
	if current.Intent == "" || current.Intent == pin || current.Project == "" || current.Role == "" {
		return pin, nil
	}
	adopted, err := s.local.AdoptJoinCandidate(s.conversation, current.Intent, "", pin)
	if err != nil || !adopted {
		return pin, err
	}
	return current.Intent, nil
}

// awaitMint handles a mint conflict on the first join. It returns the saved
// session, or the code attach ends with. With neither, the reply is handled
// as before D113.
func (s *supervisor) awaitMint(ctx context.Context, pin string, joined joinResult, tracked time.Time, trackedIntent string) (string, contract.Code) {
	w := ackWait{s: s, began: time.Now(), notice: make(map[string]bool)}
	err := w.choose(pin, joined)
	if err == nil && w.intent == "" {
		var session string
		session, err = s.waitForMint(ctx, s.second)
		return session, codeOf(cli.Reply{}, err)
	}
	if err != nil {
		return "", codeOf(cli.Reply{}, err)
	}
	if deadline, err := contract.ParseTime(joined.Intent.Deadline); err == nil && joined.Intent.ID == w.intent {
		w.known = deadline
	} else if trackedIntent == w.intent {
		w.known = tracked
	}
	return w.run(ctx)
}

// choose finds the intent the conflict is about. It leaves intent empty when
// the reply names a different intent that is not joined, or when this profile
// does not hold the intent's pending join: there is no long wait then. For any
// intent it does choose, run waits only while the pending join and the
// intent's unfinished acknowledgement are both on this machine.
func (w *ackWait) choose(pin string, joined joinResult) error {
	s := w.s
	origin, configured, err := s.ackOrigin()
	if err != nil || !configured {
		return err
	}
	w.origin = origin
	switch id := joined.Intent.ID; {
	case id == "" || id == pin:
		current, err := s.local.ReadConversation(s.conversation)
		if err != nil || pin == "" {
			w.intent = current.Intent
			return err
		}
		if w.intent, err = s.adoptNewer(pin, current); err != nil {
			return err
		}
	case joined.Intent.State == "joined":
		w.intent = id
	}
	if _, held, err := s.local.JoinHeld(s.conversation, w.intent); err != nil || !held {
		w.intent = ""
		return err
	}
	return nil
}

// lookAgain reports the lookup's busy refusal: records kept finishing under
// it. That is neither "no record" nor an error.
func lookAgain(err error) bool {
	return codeOf(cli.Reply{}, err) == contract.CodeBusy
}

// now is real time counted in attach seconds, for the gap between two lock
// checks. It is never the deadline clock, which a contract run holds still.
func (w *ackWait) now() time.Time {
	return w.began.Add(time.Duration(float64(time.Since(w.began)) * (float64(time.Second) / float64(w.s.second))))
}

// saved reads the conversation. done is true when the wait ends here: a
// session is saved, or the store can't be read. held says whether this
// profile still holds the intent's pending join.
func (w *ackWait) saved() (session string, held bool, code contract.Code, done bool) {
	session, held, err := w.s.local.JoinHeld(w.s.conversation, w.intent)
	return session, held, codeOf(cli.Reply{}, err), err != nil || session != ""
}

func (w *ackWait) run(ctx context.Context) (string, contract.Code) {
	s := w.s
	ctx, cancel := context.WithCancel(ctx)
	defer func() {
		cancel()
		if w.posting != nil {
			<-w.posting
		}
		// However the wait ended. No context: the provider closing attach ends a wait too.
		s.settleAckWait(context.Background())
	}()
	for {
		session, held, code, done := w.saved()
		if done {
			return session, code
		}
		from := w.now()
		ack, found, err := findUnfinishedAck(s.local, s.conversation, w.origin, w.intent)
		switch {
		case lookAgain(err) && held:
			w.free = nil
		case err != nil && held:
			return "", codeOf(cli.Reply{}, err)
		case !found || !held:
			w.free = nil
			// The session is saved before the record is removed, so this read can't miss it.
			if session, _, code, done := w.saved(); done {
				return session, code
			}
			// With no record or no pending join of its own the conflict is real, and
			// ends as before D113: one second after it, which the fourth pause reaches.
			if w.seen || time.Since(w.began) >= s.second {
				return "", ""
			}
		default:
			w.seen = true
			if session, code, done := w.look(ctx, ack, from, w.now()); done {
				return session, code
			}
		}
		if !wait(ctx, s.second/4) {
			return "", ""
		}
	}
}

// look handles one sighting of the unfinished acknowledgement, probed between
// from and to: the deadline, the wait file and the notification.
func (w *ackWait) look(ctx context.Context, ack cli.UnfinishedAck, from, to time.Time) (string, contract.Code, bool) {
	s := w.s
	if !w.loaded {
		var err error
		if w.file, w.exists, err = readAttachWait(s.local, s.conversation); err != nil {
			return "", codeOf(cli.Reply{}, err), true
		}
		w.loaded = true
	}
	// One write holds the intent, its record and its deadline together, so a
	// reader never sees one wait's record with another wait's deadline.
	next := cli.AttachWait{Conversation: s.conversation, Intent: w.intent, Attempt: ack.Attempt, Deadline: w.deadline(ack)}
	next.Waiting = s.domainNow().Before(next.Deadline)
	if !next.Waiting {
		// The session may have been saved since the loop last read: it wins over
		// expiry. Without the pending join the wait ends as "no wait".
		if session, held, code, done := w.saved(); done || !held {
			return session, code, true
		}
	}
	if err := w.save(next); err != nil {
		return "", codeOf(cli.Reply{}, err), true
	}
	if !next.Waiting {
		// The acknowledgement may be committed, so the report names its replay.
		s.terminalStep = ack.Command
		return "", contract.CodeStateConflict, true
	}
	select {
	case accepted := <-w.posting:
		w.notice[w.postingFor], w.posting = accepted, nil
	default:
	}
	// An earlier look counts from its end and this one from its start, so a
	// slow lookup can't make two probes look further apart than they were.
	state := cli.AckSaving
	if w.free != nil {
		state = cli.AckWaitState(*w.free, cli.AckObservation{Attempt: ack.Attempt, LockHeld: ack.LockHeld, At: from})
	}
	if ack.LockHeld {
		w.free = nil
	} else if w.free == nil || w.free.Attempt != ack.Attempt {
		w.free = &cli.AckObservation{Attempt: ack.Attempt, At: to}
	}
	if state != cli.AckNeedsAction || w.notice[ack.Attempt] || w.posting != nil {
		return "", "", false
	}
	// Read the record again just before notifying, then the conversation: a
	// saved session always wins over the record, and a pending join that is
	// gone ends the wait.
	again, found, err := s.local.UnfinishedAcknowledgementAttempt(ack.Attempt, s.conversation, w.origin)
	if err != nil {
		return "", codeOf(cli.Reply{}, err), true
	}
	if !found || again.Intent != w.intent || again.LockHeld {
		w.free = nil
		return "", "", false
	}
	if session, held, code, done := w.saved(); done || !held {
		return session, code, true
	}
	w.notify(ctx, again, next.Deadline)
	return "", "", false
}

// deadline is when the wait on ack ends. The first source available counts:
// the join's known expiry, the deadline saved for the same join intent, then
// the record's creation plus the fallback. A saved deadline only moves
// earlier, and belongs to the join intent, not to one record.
func (w *ackWait) deadline(ack cli.UnfinishedAck) time.Time {
	deadline := w.known
	switch saved := w.exists && w.file.Intent == w.intent; {
	case saved && (deadline.IsZero() || w.file.Deadline.Before(deadline)):
		deadline = w.file.Deadline
	case !saved && deadline.IsZero():
		deadline = ack.Created.Add(ackFallbackSeconds * time.Second)
	}
	return deadline
}

// save writes the wait file when it differs from what the file holds.
func (w *ackWait) save(next cli.AttachWait) error {
	if w.exists && w.file.Intent == next.Intent && w.file.Attempt == next.Attempt &&
		w.file.Deadline.Equal(next.Deadline) && w.file.Waiting == next.Waiting {
		return nil
	}
	if err := writeAttachWait(w.s.local, next); err != nil {
		return err
	}
	w.file, w.exists = next, true
	return nil
}

// settleAckWait leaves the wait file as it must be while no attach waits on
// it. It is removed when no unfinished acknowledgement remains for its intent
// on any bus, and the journal folder is flushed: the file is kept per
// conversation, and a profile of another bus can share the state directory.
// Otherwise it says nobody waits, names the record that remains and keeps its
// deadline. A file or record that can't be read is left alone: the wait
// reports it, and it must not stop an attach that has a saved session. It runs
// right after attach takes the conversation lock and at the end of every wait.
func (s *supervisor) settleAckWait(ctx context.Context) {
	// The file is read from disk: a write can publish it and still fail.
	file, found, err := readAttachWait(s.local, s.conversation)
	if err != nil || !found {
		return
	}
	ack, remains, err := findUnfinishedAck(s.local, s.conversation, "", file.Intent)
	switch {
	case ctx.Err() != nil: // attach is ending; it may no longer hold the lock
	case err == nil && !remains && deleteAttachWait(s.local, s.conversation) == nil:
	case err != nil || !remains:
		// Not known or not confirmed on disk: the deadline stays.
		if file.Waiting {
			file.Waiting = false
			_ = writeAttachWait(s.local, file)
		}
	case file.Waiting || file.Attempt != ack.Attempt:
		file.Waiting, file.Attempt = false, ack.Attempt
		_ = writeAttachWait(s.local, file)
	}
}

// notify sends the needs-action notification for ack from its own goroutine,
// with a time limit, so a provider that stopped reading can't delay the
// pick-up. The stderr line is written once per record. look sends again only a
// line the writer did not accept.
func (w *ackWait) notify(ctx context.Context, ack cli.UnfinishedAck, deadline time.Time) {
	s := w.s
	text := "the acknowledgement for this conversation is not finished on this machine. Run: " + ack.Command
	if _, logged := w.notice[ack.Attempt]; !logged {
		s.log.write(text)
		w.notice[ack.Attempt] = false
	}
	done := make(chan bool, 1)
	w.posting, w.postingFor = done, ack.Attempt
	meta := map[string]string{"code": string(contract.CodeAcknowledgementUnsettled), "conversation": s.conversation,
		"deadline": contract.FormatTime(deadline), "command": ack.Command}
	go func() {
		ctx, cancel := context.WithTimeout(ctx, terminalNoticeSeconds*s.second)
		defer cancel()
		accepted, _ := s.peer.post(ctx, "agent-bus: "+text, meta)
		done <- accepted
	}()
}
