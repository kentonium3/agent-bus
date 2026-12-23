# Seat restart: Stage A acceptance record

Mission seat-restart-01MAGJTN, work package WP06. This records the live restart
run on a scratch bus (quickstart rows R1 to R5), the lean audit (NFR-002) and
the known limits.

## Setup

- Host: Office4 (Linux). The bus was a scratch bus: its own root, hat and
  loopback port, a foreground `controller run` stopped by its PID. The live
  controller, bus root, client profile, service units and pointer were not
  addressed.
- Steps 0 to 8 follow the slice-1 Stage A sheet (baseline, build, scratch
  root, controller, operator and lead profiles, project, lead enrol).
- One HOME for every command (KL-2). The operator and lead profiles were
  selected with `XDG_CONFIG_HOME` and `XDG_STATE_HOME` only.
- `--terminal-program` was pinned to the absolute tmux path (agent-bus#329).
- The seat `restart-demo-worker-restarta` was made by `seat add` (terminal
  backend, provider Claude Code 2.1.357, role `worker` with `needs_approval`
  true). Policy: session lease 150 s, heartbeat 15 s, launch join 600 s.
- The provider's dev-channels consent was answered by a script that mirrors
  `internal/launcher/consent.go` (one Enter when the first choice is
  selected). Automatic confirmation is built but not switched on, so this
  keystroke is inside every time below. The folder-trust prompt appeared once,
  at the first launch, and was answered by hand.
- No credential file was opened, printed or copied by hand. The teardown scan
  found no scratch credential in the logs.

The worker's instructions told it to begin a request whose subject starts
`hold-` and keep it open, and to begin and finish one that starts `reply-`.

## Run 1: lane-f (base 0e6b638b)

Binary: built from lane commit `4b495a94ab1e43316243f868bd993bd62cd1d276`
with Go 1.27.4, sha256 `6abe69fa…c914d5`. Run on 2026-12-23, 21:40 to 21:52 UTC.

The command in every row is `agent-bus start --seat restart-demo-worker-restarta --json`,
one command, with no `session stop` typed by the operator. "Enrolled" is the
time from running the command until `seat status` showed state `ready`, phase
`enrolled`, a bound session and the new launch.

Sessions: S1 = `s-uep8xpgyndxc5idetqsggrxutt`, S2 = `s-vax59iaqw9x7udo7uw6p3wncy5`.

| Row | Steps | Session before → after | Incarnation | Claimed delivery after | Enrolled (s) | Result |
|---|---|---|---|---|---:|---|
| R1.1 | Seat claimed `hold-1`; provider killed (SIGKILL); start at once | S1 → S1 | 1 → 2 | `d-w6483mmrzuahufpgfmm8wg5uas` leased to S1 | 6.8 | pass, `disposition: resume` |
| R1.2 | Seat claimed `hold-2`; kill; start | S1 → S1 | 2 → 3 | `d-6syejezmfi8iewzuq7qoponu72` leased to S1 | 6.9 | pass, `disposition: resume` |
| R1.3 | Seat claimed `hold-3`; kill; start | S1 → S1 | 3 → 4 | `d-s28ieq6b2je7gawzol6zba40ay` leased to S1 | 6.8 | pass, `disposition: resume` |
| R1.4 (extra) | Seat claimed `hold-4`; kill; start | S1 → S1 | 4 → 5 | `d-gbki8lpdnhitkyp2mbmzrveohq` leased to S1 | 6.9 | pass, `disposition: resume` |
| R4 | Kill; lead `session remove` of S1 (cause `deliberate`); start | S1 → S2 | S2 at 1 | The four `hold-` deliveries are `stalled`, still assigned to S1, not to S2 | 18.8 | pass, `disposition: fresh`, `identity_resumed: false`, new conversation, stderr "the old identity could not resume" |
| R5 | Kill; wait about 2.5 minutes, until the lease lapsed and S2 was `away`; start | S2 → S2 | 1 → 2 | none held | 5.0 | pass, `disposition: resume`, seat bound to S2, readiness `ready` |

After every R1 restart all earlier `hold-` deliveries were also still leased
to S1 (four after R1.4).

R2: the lead ran `agent-bus work assign` with no `--allow-not-wake-ready`.
"Notified" is the session's `last_notified_at` minus the request's
`created_at`. "Replied" is the time until the lead's `work read` showed the
obligation `completed` with the seat's reply.

| Row | After | Delivery | Notified (s) | Replied (s) | Result |
|---|---|---|---:|---:|---|
| R2.1 | R1.1, 8 s after the seat enrolled | `d-eeoqqexq4l5qm3g3py4s2oknwv` | 2.2 | 8.6 | pass |
| R2.2 | R1.2, under 1 s after the seat enrolled | `d-ha9ytqhsmo11pd6is1gf8xdovv` | none recorded | 11.5 | replied; no notice sent (agent-bus#363) |
| R2.3 | R1.3, under 1 s after the seat enrolled | `d-ct8nfpb8xdx3m3nyi6qmpkyia4` | none recorded | 11.5 | replied; no notice sent (agent-bus#363) |
| R2.3b | R1.3, provider's turn ended | `d-3zrihvjc7axuvdlk5foob29sjy` | 0.2 | 6.9 | pass |
| R2.4 | R1.4, provider's turn ended | `d-05h2i99ckpmcyf5m8q5p342is9` | 0.9 | 7.5 | pass |

R2 is accepted with a known limit (lead ruling m-yfeop31224vwv155cafwp2hpk6).
While the seat holds a leased delivery, its wake poller reads once per
heartbeat (15 s here), so a new request is hinted up to one heartbeat late
(agent-bus#363). Nothing is lost: a still-pending request is hinted at the
next poll. The cause predates this mission: a read returns pending, leased and
stalled deliveries, and the poller sleeps a full heartbeat whenever a read
returns anything. Restart keeps the claimed `hold-` deliveries leased, so the
restarted seat was on that slow cadence in every R2 run.

The three notices inside 5 s (R2.1, R2.3b, R2.4) came from where the request
landed in the 15 s cycle, not from the provider's turn having ended. In R2.2
and R2.3 the seat read the request itself in its first turn after the restart
and replied before the next poll, so no notice was sent for either. Quickstart
R2's "notified within 5 s" does not hold reliably for a restarted seat that
holds claims. R1 passed 4 of 4, each under 60 s (SC-001, NFR-003). In all five
R2 runs the seat got the work and replied.

Teardown (Stage A 13a, 13c to 13f): `session stop` answered `ok`, seat
`vacant`, process `absent`. The seat's private tmux server had no session
left. The scratch controller and the lead's refresh loop were stopped by PID
and were gone from `/proc`. The seat's clone and the private terminal
directory were removed (both were absent before the run). The live install
pointer, binary hash, client profile timestamp and controller PID were
unchanged. No scratch file names a live port.

## Run 2: integrated branch (R1, R2)

pending: after consolidation and the main merge

## Automated coverage

`TestSeatRestartUsesMissionB` (`internal/membership/seat_restart_test.go`)
drives the ten `entry-restart` cases, server side. The slice-4 contract vector
gate passed 98 of 98 at `4b495a94`, with no gaps and no exclusions.

## Lean audit (NFR-002)

Non-test Go lines against the mission base `0e6b638b`, from
`git diff --numstat` over non-`_test.go` files.

| Package | Estimate (plan R-6) | Added | Removed | Net | Cap before → after |
|---|---:|---:|---:|---:|---|
| `internal/membership` | about 130 | 230 | 31 | +199 | 6497 → 6691 |
| `internal/cli` | about 50 | 75 | 61 | +14 | 10982 → 10996 |
| `internal/wake` | about 50 | 29 | 1 | +28 | 3111 → 3139 |
| Total | 230 | 334 | 93 | +241 | |

- Each cap is set to the measured count. The membership base measured 6492
  under a cap of 6497, so its cap rose by 194.
- The total is 11 lines over the estimate. Membership is 69 over its share:
  the launch-bound resume join and the recover and fresh refusals took more
  than planned. The CLI is 36 under, because the client-side resume window was
  deleted.
- `internal/contracttest/run` gained 5 lines for the `entry-restart` driver
  mapping. It has no cap.

## Known limits

- **KL-1** A deleted tmux socket, a killed tmux server whose provider
  survives, or a renamed session or moved pane can read `absent` while the
  provider runs, and lead to a second provider on the same conversation.
- **KL-2** A stop or start run with a different HOME from the launch's reads
  `unknown` and refuses (agent-bus#331).
- An attended, witnessed stop can bypass the `bound_session` pin. The
  `session_lease` rule stamp on the release is audit-only (WP02).
- A live holder of the conversation masks the resume decision's refusal
  (WP03).
- After a manual `seat configure` of a new conversation, the next start says
  fresh (WP03).
- A retired session's resume can lose its role slot to another join between
  the start and the join, until the room check at the join (WP03).
- The client's reconnect hint predicate is broader than the server's (WP04).
- A replay with `--attempt` does not restore an implicit resume (WP05).
- A session that ended with no recorded reason is not restarted. The command
  it names, `agent-bus seat questions`, is not built yet (agent-bus#361).
- While a seat holds a leased delivery, its wake poller reads once per
  heartbeat, so a new request is hinted up to one heartbeat late
  (agent-bus#363). A restarted seat that kept its claims is in that state.

## Residual

The round-2 plan folds had no third plan review. They are covered by the
work-package reviews (Codex medium).
