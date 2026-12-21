# Contract delta: agent-bus attach (slice-1 wake channel)

This is the delta this mission makes to `docs/design/slice-1-contracts/surfaces.md`, "The wake channel: agent-bus attach". The amended surfaces text is authoritative once IC-03 lands, and one freeze row, `D<next>`, records it.

## Step 3: `attach --conversation C --channel-nonce N`

**Before:** writes N as the candidate and exits 0 with no output.

**After:**
1. Under the channel lock, the command removes any `<C>.result` and writes N to `<C>.nonce`, as before.
2. It polls `<C>.result` for up to 2 seconds. It only reads that file and never takes the answer.
3. It reports by the first result whose fingerprint is `sha256(N)`:

| Result | Exit | stdout | stderr |
|---|---|---|---|
| `accepted` | 0 | empty | empty |
| `already_confirmed` | 0 | empty | `agent-bus: this wake channel is already confirmed; nothing to do.` |
| `stale` | 2 | empty | `agent-bus: channel_answer_stale: <catalogue message> Next: <catalogue next_step>` |
| none within 2 s | 2 | empty | `agent-bus: channel_not_ready: <catalogue message> Next: <catalogue next_step>` |

The existing refusals are unchanged: a malformed argument is `usage_invalid`, and an unsafe or unwritable state file is the existing local-state code. Each exits 2 before any wait.

**The listener, once live:** after taking and comparing a candidate (the rules are unchanged), it writes `<C>.result` = `<outcome> <sha256 hex of candidate>` under the channel lock. Outcome is `accepted` when the candidate equals the outstanding handle while unconfirmed, `stale` on any other candidate while unconfirmed, and `already_confirmed` on any candidate after confirmation.

## Step 6: exit

**Before:** "Before exit 2 it completes the MCP handshake if it has not yet done so, waiting at most the provider handshake bound, …". The bound was undefined.

**After:** The provider handshake bound is **60 seconds**, timed from when attach holds the conversation lock. If `notifications/initialized` has not arrived when the bound passes, attach does all of the following:
- writes one stderr line, `agent-bus: handshake_timeout: <catalogue message> Next: <catalogue next_step>`;
- writes nothing more to stdout;
- sends no channel notification, because none is possible before the handshake;
- makes no bus request;
- exits 2, which releases the conversation lock.

A stdin close before the bound passes still exits 0. D100's terminal report applies only once the handshake has completed.

## Catalogue

| Code | Status | Exit | HTTP | Retry | Owner | Message | Next step |
|---|---|---|---|---|---|---|---|
| `handshake_timeout` | refused | 2 | – | true | lifecycle | The provider did not complete the MCP handshake within 60 seconds. | Restart the agent session; if it recurs, check the provider. |
| `channel_answer_stale` | refused | 2 | – | false | lifecycle | The listener compared this answer and it is not the current confirmation prompt. | Answer only the newest confirm prompt, at once. |
| `channel_not_ready` | existing, reused | 2 | 409 | true | lifecycle | The agent's channel is not ready to receive. | Start the agent session with its channel, then retry. |

## Vectors

| Id | Asserts |
|---|---|
| `attach-handshake-timeout` | An `initialize_only` provider gets exit 2, `stderr_code` `handshake_timeout` and no stdout after the initialize result; a following attach gets the conversation. |
| `attach-answer-stale` | With a live, unconfirmed listener, a well-formed wrong answer gets exit 2 and `stderr_code` `channel_answer_stale`, with no readiness. |
| `attach-answer-not-consumed` | With no listener, an answer gets exit 2 and `stderr_code` `channel_not_ready`. |
| `attach-wrong-nonce` | Unchanged. |
