# Data Model: One live bus listener per conversation

## Hold (attach lock)
- **What**: an exclusive OS lock on `<state dir>/attach/<conversation>.lock`. `<state dir>` is the client profile's state directory: `$XDG_STATE_HOME/agent-bus`, else `~/.local/state/agent-bus`. For a launched child, it is the launch profile's.
- **File**: empty, owner-only (created with `platform.CreateOwnerOnly`). It persists harmlessly; its existence carries no meaning.
- **States**:
  - **free**: no process holds the lock.
  - **held**: exactly one live attach process holds it.
- **Transitions**:
  - free → held: an attach acquires the lock, within the 10 s wait.
  - held → free: the holder exits, crashes or is killed, or the machine reboots. The OS does this.
  - held + a second attach: the second waits up to 10 s; if the lock is still held, it refuses `conversation_held`. The state stays held by the original holder.
- **Invariants**:
  - At most one holder per lock file.
  - The refused attach makes no bus call and writes no file other than possibly creating the empty lock file.
  - The one-shot `--channel-nonce` invocation never takes the lock.

## Refusal code
- `conversation_held`: refused, exit 2, retry false, owner lifecycle, local (no HTTP mapping).
- Message: "Another live session on this machine already holds this conversation's listener."
- Next step: "Close the duplicate session, or restart the seat."
