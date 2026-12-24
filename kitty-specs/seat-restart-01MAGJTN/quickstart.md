# Quickstart: Seat restart and adoption acceptance (Office4, scratch bus)

This is a live Stage A-style run on a scratch bus. It follows the slice-1 Stage A sheet for steps 0–8 (baseline, build, scratch root, controller, profiles, project, lead enrol). It uses one HOME for every command (KL-2) and pins `--terminal-program` to the absolute tmux (agent-bus#329). No credential file is opened, printed or copied by hand. File-level credential checks are automated tests.

## Restart rows (IC-04)

| Row | Steps | Pass when |
|---|---|---|
| R1 Killed provider, lease live, claims kept | `seat add` a seat and run its launch line. Once it has joined, note its session id. The lead assigns work and the seat **claims** it. Kill the provider's process, then run `agent-bus start --seat S` at once. | One command, no `session stop`. Same session id, incarnation +1, seat ready, under 60 s (NFR-003). The **same delivery is still leased to the same session** (the lead's `work read`). |
| R2 Gets work and wakes | The lead assigns new work without `--allow-not-wake-ready`. | The seat is notified within 5 s and replies. |
| R3 Repeat | R1 and R2 twice more. | 3 out of 3 (SC-001). |
| R4 Removed | Kill the seat's provider, then `session remove` its session, then `start --seat S`. | `disposition: fresh`. A new conversation on the same seat, a new session id, output saying the identity was not resumed (SC-002), and the old work isn't reassigned. |
| R5 Away (lid-close stand-in) | Kill the provider and wait past the lease so the session is away, then `start --seat S`. | Same session id. The attach did the launch-bound join first: the seat is bound and its incarnation went up. |

Automated coverage (CI): the `entry-restart` cases (`killed-lease-live`, `away`, `within-window`, `past-window`, `removed`, `revoked`, `stale-pins`, `fresh-no-overwrite`), `entry-mode`, `attach-resume-launch-first`, and the existing `cli-start.json` vectors.

## Adoption rows: deferred to agent-bus#338

(lead ruling m-kb1rtrgku9000s60w5rmab65w9)

Teardown follows Stage A 13c–13f. The live controller, pointer and `client.json` are unchanged.
