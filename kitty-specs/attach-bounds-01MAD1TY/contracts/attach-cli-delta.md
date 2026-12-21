# Contract delta: agent-bus attach (slice-1 wake channel)

This is the delta this mission makes to `docs/design/slice-1-contracts/surfaces.md`, "The wake channel: agent-bus attach". The amended surfaces text is authoritative once IC-03 lands, and one freeze row, `D<next>`, records it.

## Step 3: `attach --conversation C --channel-nonce N`

**Before:** writes N as the candidate and exits 0 with no output.

**After:**
1. Under the channel lock, the command removes any old `<C>.submission`, writes N to `<C>.nonce` (format unchanged), then writes a fresh random submission id to `<C>.submission`. If the removal fails it stops there with the local-state code. `governance acknowledge` removes `<C>.submission` before its nonce write in the same way.
2. It waits up to 2 seconds for `<C>.<id>.receipt`, which it reads and deletes. One deadline from command entry also bounds every lock wait.
3. With no receipt by then, it withdraws its submission id and leaves the answer in place.

| Receipt | Exit | stdout | stderr |
|---|---|---|---|
| `accepted` | 0 | empty | empty |
| `already_confirmed` | 0 | empty | `agent-bus: this wake channel is already confirmed; nothing to do.` |
| `stale` | 2 | empty | `agent-bus: channel_answer_stale: <message> Next: <next_step>` |
| none within 2 s | 2 | empty | `agent-bus: channel_answer_not_consumed: <message> Next: agent-bus wake status --conversation C`, with the real conversation |

The existing refusals are unchanged and come before any wait: a malformed argument is `usage_invalid`, and an unsafe or unwritable state file is the existing local-state code.

**The listener** takes the answer and its submission id, compares (rules unchanged) and publishes the receipt in one lock scope. An answer without a submission id, such as one from `governance acknowledge`, gets no receipt. The listener never reads a receipt.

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

All three codes are new, local-only, refused, exit 2, with no HTTP status and owner lifecycle.

| Code | Retry | Message | Next step |
|---|---|---|---|
| `handshake_timeout` | true | The provider did not complete the MCP handshake within 60 seconds. | Restart the agent session; if it recurs, check the provider. |
| `channel_answer_stale` | false | This answer does not match the listener's outstanding confirmation prompt. | If a different, newer confirm prompt is visible, answer that one; otherwise stop and report it. |
| `channel_answer_not_consumed` | false | No listener reported on this answer within 2 seconds; it may still be processed. | agent-bus wake status --conversation <conversation> |

## Vectors

| Id | Asserts |
|---|---|
| `attach-handshake-timeout` | `attach --conversation C` with stdin held open and no input: exit 2, empty stdout, `stderr_code` `handshake_timeout`, after the real 60 s. |
| `attach-answer-stale` | After the confirmation prompt is witnessed, a well-formed wrong answer: exit 2, `stderr_code` `channel_answer_stale`, no readiness. |
| `attach-answer-not-consumed` | With no listener: exit 2, `stderr_code` `channel_answer_not_consumed`. |
| `attach-wrong-nonce` | Unchanged. |
