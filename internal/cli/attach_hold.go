package cli

import (
	"errors"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
)

// AttachHoldWait bounds how long attach waits for another live listener of the
// same conversation to exit before refusing (D92, NFR-002).
const AttachHoldWait = 10 * time.Second

// HoldConversation takes the exclusive per-conversation attach lock (D92). The
// caller keeps release for its whole run and calls it on exit; the OS releases
// the lock if the process dies. A lock still held after wait refuses
// conversation_held.
func (l *Local) HoldConversation(conversation string, wait time.Duration) (release func() error, err error) {
	path, err := l.stateFile("attach", conversation, ".lock", true)
	if err != nil {
		return nil, err
	}
	release, err = platform.LockWithin(path, false, wait)
	switch {
	case errors.Is(err, platform.ErrLockTimeout):
		return nil, contract.Refuse(contract.CodeConversationHeld)
	case err != nil:
		return nil, unsafeLocation("attach")
	}
	return release, nil
}
