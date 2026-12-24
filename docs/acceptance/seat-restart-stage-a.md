# Seat restart: Stage A acceptance record

Mission seat-restart-01MAGJTN, work package WP06. This records the live restart
run on a scratch bus (quickstart rows R1 to R5), the lean audit (NFR-002), the
deviations and the known limits.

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
(agent-bus#363; fixed on main by agent-bus#364, which is merged into this
branch after both runs). Nothing is lost: a still-pending request is hinted
at the next poll. The cause predates this mission: a read returns pending, leased and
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

Binary: built from `41dd6cbe0964e471ca49fc531ec3450085bbbab5`, which is
`feat/seat-restart` after consolidation, the main merge (`93eb6397`, with
agent-bus#252) and the docs commit, with Go 1.27.4, sha256 `09bbbfc9…356571d`.
It was built from a clean clone detached at that commit. Run on 2026-12-24,
00:14 to 00:16 UTC (2026-12-23 local), under lead ruling
m-htb7a5orziq77yxzy6hnvht0mc. The command and the "Enrolled" measure are the
same as in run 1.

Setup follows agent-bus#252 (store format 7). Role limits, role capacities and
timers now live in the bus root's `admin-settings.json`, not in the export. Run
1's version 2 export was refused at plan with `admin_setting_in_export`, so
before the controller started, the setup wrote the same values into
`projects.restart-demo` of the settings file. `controller settings check`
answered `valid`, with worker limit 3 and capacity 8, source `projects`. The
export was then converted with `governance convert --root`: the timers and the
four limit and capacity members were dropped, and `differs` was empty. The
roles, instructions and grants are unchanged from run 1.

Session: S1 = `s-stthyt6w2hgh8xrmis9vc2uhev`, conversation
`328effa8-1b7a-4c80-8097-65824f4db64c` before and after.

| Row | Steps | Session before → after | Incarnation | Claimed delivery after | Enrolled (s) | Result |
|---|---|---|---|---|---:|---|
| R1.1 | Seat claimed `hold-1`; provider killed (SIGKILL); start at once | S1 → S1 | 1 → 2 | `d-d5k0cppn8gm9qklfcjc5uj1ksm` leased to S1 | 6.7 | pass, `disposition: resume`, `mode: resume` |

| Row | After | Delivery | Notified (s) | Replied (s) | Result |
|---|---|---|---:|---:|---|
| R2.1 | R1.1, provider's turn ended | `d-lw374iaxrhilhojmll4n6bwv7n` | 1.2 | 8.0 | pass |

The assign needed no `--allow-not-wake-ready`: readiness was `ready` and
fresh. The agent-bus#363 lateness did not show in this run. This run's binary
predates the fix (agent-bus#364), which was merged into the branch
afterwards.

Teardown, as in run 1: `session stop` answered `ok`, seat `vacant`, process
`absent`. No private tmux session was left. The keepalive and the scratch
controller were gone from `/proc`. `~/.ab-tmux` and `~/agent-bus-seats` were
removed. The live install pointer, binary hash, client profile timestamp and
controller PID were unchanged, and the credential scan of the logs found
nothing. After the run, the stage directories of both runs (credentials and
store) were removed unread.

## Automated coverage

`TestSeatRestartUsesMissionB` (`internal/membership/seat_restart_test.go`)
drives the eleven `entry-restart` cases, server side. The slice-4 contract vector
gate passed 98 of 98 at `4b495a94`, with no gaps and no exclusions.

## Lean audit (NFR-002)

Plan R-6 budgets non-test Go lines added, and NFR-002 allows the estimate plus
20%. The first version of this audit compared net lines (lead ruling). The
figures below are additions, measured at the consolidated mission commit
`d770006b` against the mission base `0e6b638b`, from `git diff --numstat` over
non-`_test.go` files.

| Package | Estimate (plan R-6) | Estimate + 20% | Added | Removed | Within |
|---|---:|---:|---:|---:|---|
| `internal/membership` | about 130 | 156 | 230 | 31 | no, 74 over |
| `internal/cli` | about 50 | 60 | 75 | 61 | no, 15 over |
| `internal/wake` | about 50 | 60 | 29 | 1 | yes |
| `internal/contracttest/run` | none | | 5 | 0 | no estimate |
| Total | 230 | 276 | 339 | 93 | no, 63 over |

Reasons for the overruns:

- `internal/membership`: the WP03 review fixes, and the pinned resume
  replies: the launch-bound resume join and the `fresh` and `recover`
  refusals each state their data and next step.
- `internal/cli`: the new code replaced mission C's client-side resume window.
  75 lines were added and 61 removed, so the package grew by 14.
- `internal/contracttest/run`: 5 lines that map the two attach vectors
  (`attach-resume-launch-first`, `attach-reconnect-current-binding`) to
  `TestAttachLaunchFirst`. The `entry-restart` mapping was already there. The
  plan gave the package no estimate, and it has no cap.

Size caps (`internal/buildgate`) are set to measured counts. At `d770006b`:
membership 6691 (base cap 6497, base measured 6492), cli 10996 (base 10982),
wake 3139 (base 3111). After the merge of main `b086c2c3`, which brought the
admin settings mission (agent-bus#252): membership 6923, cli 11329, wake 3195.
Each is main's count plus this mission's net lines (+199, +14, +28), less one
line in membership.

The post-merge fix for review finding 1 (lead ruling
m-esnyy0w3ys45nz3ggrsbdak9gl) came after the audit and is outside plan R-6.
It raised three caps to their measured counts: membership 6936 (+15, the
named replacement agents), cli 11391 (+62, the launch-account check and its
recover refusal) and launcher 1237 (+3, the named agents on the child input).

The merge added no non-test lines for the room check. Main's resume decision
already compares the resume of a rule-retired session with the role's
occupancy, reservations included (agent-bus#252), and the merge kept it in
place of this mission's `slotFree`.

## Deviations

- **C-004, contracts first (WP04).** WP04's first build (`610a4fc1`) sent a
  join probe while the attach vector still said zero joins. The vector and
  D121 were amended afterwards, under lead rulings
  m-zqoavf4yt2egbj510yn8m8dcv0 and m-122n4zchgd5jrsoy5r45syu62q. The final
  contract and the code agree.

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
- A retired session's resume reserves its role slot at the start, and the
  reservation holds the slot until its launch deadline. Only a join that
  comes after that deadline can lose the slot to another, and the room check
  at the join then refuses it (WP03, agent-bus#252).
- The client's reconnect hint predicate is broader than the server's (WP04).
- A replay with `--attempt` does not restore an implicit resume (WP05).
- A session that ended with no recorded reason is not restarted. The command
  it names, `agent-bus seat questions`, is not built yet (agent-bus#361).
- Fixed since the runs: while a seat held a leased delivery, its wake poller
  read once per heartbeat, so a new request was hinted up to one heartbeat
  late (agent-bus#363). Main fixed it with agent-bus#364 (D124), which is
  merged into this branch. Runs 1 and 2 above were measured before that
  merge and were not repeated.
- After a revoked base, the CLI checks the launch account's agent before a
  fresh start on a terminal or attended seat. A hosted seat is not checked,
  because its launch account is not readable from the CLI (post-merge
  review, finding 1).
- The shared refusal schema accepts `disposition` on other operations than
  `seat.start`. Nothing emits it there (post-merge review).
- The stale-pin case is tested twice, in WP02's and WP06's membership tests,
  and `releaseLaunch` now has only test callers (post-merge review).
- Rare: after a kill between the server's commit and the local credential
  promotion, wake recovery can take an earlier launch's completed rotation
  for the current join, skip the new reservation and refresh the session
  unbound (`internal/cli/recovery.go`, post-merge review).
- Rare: a pinned fresh restart drops its hold epoch on the final start, so a
  pause and release in between can let it reserve against a newer epoch
  (`internal/cli/start_decision.go`, post-merge review).
- A seat whose role was removed from the policy answers `not_found` before
  the resume decision can answer `session_retired` with the enrol command.
  Both refuse; only the guidance differs (security review).
- The owner-only attempt journal keeps the retry key and the launch proof,
  as main's retry contract requires (slice-4 `surfaces.md`: the local
  attempt stores the original method, path, body and key). This branch adds
  only a digest (security review, P4).
- The fresh-path full-role refusal carries `limit`, `occupancy` and
  `source`, as agent-bus#252 FR-015 requires. It is a P4 exception and not a
  credential (security review, re-review).
- On attended or same-profile use, the parent CLI decodes its own
  `bearers.json` during the replacement check, which is the normal client
  credential load. No bearer is printed, logged, journalled or sent; only
  agent ids are compared (re-review, N2).
- N1: a vacant terminal seat whose launch account has no base answers
  `prerequisite_missing` for `launch_account` (the preflight at
  `internal/cli/seat_attempt.go:363-372`), not `recover`. The conversation
  survives, and the refusal names the missing piece (lead ruling
  m-mpw8f25ft2s0dn68eh3ik1opqb).
- N3: a manual `seat configure --attempt` replay of an uncertain fresh-start
  configure does not recheck the launch account. If the launch profile
  changed between attempts, the conversation can still be replaced. This
  touches the review bar's overwrite clause, and it is accepted because it
  needs an uncertain configure, a launch-profile change between attempts and
  a manual replay together. It also ends where things stood before PM1: the
  old conversation was already unresumable with its base revoked, no
  transcript is lost, and re-registering then starting recovers (lead ruling
  m-mpw8f25ft2s0dn68eh3ik1opqb).

## Residual

The round-2 plan folds had no third plan review. They are covered by the
work-package reviews (Codex medium).
