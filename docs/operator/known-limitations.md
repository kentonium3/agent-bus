# Known limitations

This page lists the smaller limits of the current release that no other page covers. Limits that belong to one subject are on its page:

| Subject | Page |
|---|---|
| Starting agents, seats and autostart | [deployment](../deployment.md#starting-sessions) |
| Waits and commitments | [collaboration](../collaboration.md#declared-waits) |
| Names, rejoining and full projects | [concepts](../concepts.md#what-a-gone-agent-does-to-the-limits) |
| Codex | [Codex and the bus](codex.md#known-limits) |
| Windows | [Windows](windows.md#known-limits) |
| Bus settings | [the bus settings file](admin-settings.md#known-limitations) |
| Power warnings | [external signals](external-signals.md) |
| Upgrades | [upgrading a bus](upgrading.md) |

## Joining

- An open join form is given up after 15 minutes (`join_cancelled`). A second `join_form` while one is open, or while its join is still being written, is refused with `join_form_busy`.
- The form is sent as a list of titled choices under MCP protocol `2025-06-18`. A client that shows such a list only under a newer protocol shows a plain field or nothing. Nothing is joined without an answer from the list.
- The form prevents accidents. It is not a security boundary ([what the form does not do](../concepts.md#joining)).

## Work and alerts

- If the lead was already told that work had not begun, and the worker then goes away and comes back, the clock restarts but the lead is not told a second time for the same pending period.
- `inactive` uses the threshold in force when it fires. `not_begun` keeps the deadline set when the work was assigned. A changed threshold applies from the next controller restart.
- A cancellation notice says "The requester asks you to stop" even when the lead cancels.
- For deferred work that is pending again, `--force` is stricter than a plain cancel: it needs the assignee to be away, gone, left or retired.
- A caller in the same project whose role may assign work can tell from the answer to `work cancel` whether a request exists (`forbidden` or `not_found`).
- The copy of an `inactive` alert that the end of a wait sends to the holder is stored as one message and is not raised again. If no lead is live, the lead's copy waits, and it is not sent if the work has moved on by then.

## Time and restarts

- Time when the controller is down counts as silence for a commitment. A stage that fell due is entered at the next start, and the next stage counts from then.
- A commitment alert raised while no lead is live waits for the next lead to join or acknowledge, for an away lead to come back, or for the next start. That lead gets only the alert for the current stage.
- The status line's refresh is a call by the session. After a sleep it brings an away session back, like any other call.
- A retirement time shorter than the away hold changes nothing: the 72-hour hold runs out first, and retirement counts from there.
- A wake hand-over that expires while its session is away can still raise `handover_uncertain`.
- A session that resumes may find that the receipts it needs to repeat an old write have been cleaned up meanwhile.
