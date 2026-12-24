# Seat questions and seat list: Stage A acceptance record

Mission seat-questions-01MAK6B2, work package WP06. This records the
integrated verification (SC-001), the live run on a scratch bus (quickstart
rows Q1a to Q7), the lean audit (NFR-003), the deviations and the known
limits.

## Setup

- Host: Office4 (Linux). The bus was a scratch bus: its own root, hat
  (`scratch-seatq`) and loopback port, a foreground `controller run` stopped by
  its PID. The live controller, bus root, client profile, service units,
  pointer and default ports were not addressed.
- Candidate: built from lane commit
  `f6e194ef4e6da80cdf93483f8c72d4c0029c2954` (WP01 to WP05 plus the design
  status edit) with Go 1.27.4, sha256 `b7693b68…d609ff`. The live run was on
  2026-12-24, 09:10 to 09:29 UTC (teardown included). The gates ran from
  09:06 to 09:52 UTC.
- Steps 0 to 8 follow the slice-1 Stage A sheet (baseline, build, scratch
  root, controller, operator and lead profiles, project, lead enrol). The
  harness is the seat-restart one, adapted. Admin settings (role limits,
  capacities, timers) were written to the root's `admin-settings.json`,
  `controller settings check` answered `valid`, and the export was converted
  with `governance convert --root` (version 3, `differs` empty), as
  agent-bus#252 requires.
- One HOME for every command (agent-bus#331): the caller's own. Profiles were
  selected with `XDG_CONFIG_HOME` and `XDG_STATE_HOME` only. Three profiles:
  the operator on machine `seatqa`, the same operator bearer on a second
  profile with machine `seatqb` (the "second profile" of Q2 and Q4), and a CLI
  agent (the lead, and Q1b's unbound worker).
- `--terminal-program` was pinned to the absolute tmux path (agent-bus#329).
  Seats ran on the product's private tmux socket only (`~/.ab-tmux/bus`,
  created by this run; `~/.ab-tmux` and `~/agent-bus-seats` were absent at
  step 0). The attach of Q4 ran inside one harness tmux session on its own
  socket (`tmux -L seatq-wp06-<pid>`).
- Policy: role `worker` with `needs_approval` true, limit 60. Session lease
  150 s, heartbeat 15 s, launch join 240 s.
- Seats were made by `seat add --workspace` (terminal backend, provider Claude
  Code 2.1.357). The provider's folder-trust and dev-channels prompts were
  answered by a script that mirrors `internal/launcher/consent.go`.
- No credential file was opened, printed or copied by hand. Files were passed
  by path only. The log credential scan of the seat-restart teardown was not
  run, because it reads the credential files; the stage (credentials, store,
  profiles) was removed unread.
- Printed commands were run exactly as printed by `bash -c`, with only `PATH`
  set so that the bare `agent-bus` is the candidate (SC-004). `--json` was
  appended where the result was parsed.

## Runs

### Result by row

| Row | Result | Summary |
|---|---|---|
| Q1a Approval, operator and pre-enrolment wake | **not run live** | The recipe cannot produce `awaiting_approval` through the CLI (deviation 1). CI coverage is named below. |
| Q1b Session read and access | pass | Operator and bound session: 200, the same list. Unbound worker: `forbidden`, capability `session`. |
| Q2 Late launch | pass | One `late_launch`, id `S:L`; unknown cause; journal sentence only on the seat's machine; attach is navigation; restart and stop pinned, no `local` form. |
| Q3 List | pass, 3 of 3 | Six phases; retired only with `--all`; every count equals the seat's questions read. |
| Q4 Attach | pass | Attached to the running pane and detached; launch id and epoch unchanged. Second profile refused, naming `seatqa`. |
| Q5 Unknown history | **not run live** (analysis U1) | CI cases green (below). |
| Q6 Wake after enrolment | **not run live** | Depends on the Q1a route (deviation 1). CI coverage is named below. |
| Q7 Latency | pass | questions p95 63.1 ms, status p95 64.3 ms (ratio 0.98); `seat list --all` of 50 seats in 55 to 69 ms. |

### Q1b: session read and access

Seat `seatq-enr`, enrolled by `agent-bus start --seat seatq-enr` (bound session
`s-48y52k8grmjfo1bwmt3no6o9fn`, launch `l-qkc8190hkachtipq6jffh07zpr`). The
unbound worker is the CLI agent's own worker session in the same project,
joined on its own conversation with the printed commands (`project configure
--approve-workspace`, `project configure --approve-intent … --role worker`,
`governance acknowledge`).

| Reader | Command | Result |
|---|---|---|
| Operator | `agent-bus seat questions --seat seatq-enr --json` | `ok`, `questions: []` |
| Bound session (the seat's launch profile) | `agent-bus seat questions --seat seatq-enr --conversation C --json` | `ok`, `questions: []`, the same list |
| Unbound worker | `agent-bus seat questions --seat seatq-enr --conversation C2 --json` | `forbidden`, `data.capability: "session"`, exit 2 |

The list was empty on both reads: an enrolled seat with nothing pending. A
non-empty list on this fixture needs the Q1a route. The equal non-empty case is
covered in CI by `entry-question-access` and `TestSeatQuestionsKindsAndAuthority`.

The same worker's `seat status --seat seatq-enr` was also refused `forbidden`:
this worker role holds no roster grant.

### Q2: late launch

Seat `seatq-late`. `agent-bus start --seat seatq-late --json` was run with no
consent script, so the provider stayed at its first prompt and could not join.
The seat's own tmux session (`ab-l-g98uhr7kd8kh06ovo6xwppyuzb`) was killed on
the private socket 66 s after the reservation; the pane's PID was gone from
`/proc`. Until the deadline the seat was read only with `seat list` and
`seat questions` (see deviation 3). At the join deadline
(09:19:35.348Z, 240 s) the seat became `uncertain` with one question.

| Check | Result |
|---|---|
| Count, kind and id | one `late_launch`, id `seatq-late:l-g98uhr7kd8kh06ovo6xwppyuzb` |
| `since` | `2026-12-24T09:19:35.348Z` (the join deadline), equal on two reads |
| Server prompt (read from the `seatqb` profile) | "The seat's launch did not join before its deadline; the cause is unknown." |
| Read on `seatqa` (the seat's machine) | the same, plus "On this machine the launch journal records a tmux target: yes; dispatch: completed." |
| JSON difference between the two reads | the prompt sentence only |
| Choice 1 | "Open the seat's terminal", `agent-bus seat attach --seat seatq-late`, `navigation: true` |
| Choice 2 | "Restart the seat", `agent-bus start --seat seatq-late --launch l-g98uhr7kd8kh06ovo6xwppyuzb --epoch 0` |
| Choice 3 | "Stop the seat's session", `agent-bus session stop --seat seatq-late --launch l-g98uhr7kd8kh06ovo6xwppyuzb --epoch 0` |
| Forms | every choice: `runs_on: seatqa`, shell `posix`, the recorded profile prefix, approver `operator`; no `local` form on either read |

The choices were then run as printed (SC-004):

| Printed command | Result |
|---|---|
| Choice 1, attach | refused `state_conflict` with next step `agent-bus start --seat seatq-late`: the target was gone (KL-6). Nothing attached or changed. |
| Choice 2, pinned restart (with `--json` appended) | `ok`, mode `new`; the seat then reached `enrolled`. The next questions read was `[]`. |
| Choice 3, pinned stop, with `--json` appended (on `seatq-lch`, the same fixture, question id `seatq-lch:l-pl6rc202i6uktttpe1cudicb58`) | `ok`, seat `vacant`, process `absent`. The next questions read was `[]`. |

### Q3: list

Fixture at the time of the three runs:

| Seat | How it got there | State | Phase | `session_state` | Questions |
|---|---|---|---|---|---:|
| `seatq-req` | `seat add` only | vacant | requested | null | 0 |
| `seatq-lch` | started, tmux session killed before the join, inside its deadline | starting | launched | null | 0 |
| `seatq-enr` | started and joined | ready | enrolled | idle | 0 |
| `seatq-pau` | started and joined, then `seat pause` | paused | paused | idle | 0 |
| `seatq-late` | Q2's seat, past its deadline | uncertain | uncertain | null | 1 |
| `seatq-ret` | `seat add`, then `seat configure … --remove` | retired | retired | null | 0 |

Each run: `agent-bus seat list --json`, `agent-bus seat list --all --json`,
the plain forms of both, and `agent-bus seat questions --seat S --json` for
each of the six seats.

| Run | Default list | `--all` | Count equals the questions read, all six seats |
|---|---|---|---|
| 1 | 5 rows, no retired seat | 6 rows, with `seatq-ret` | yes |
| 2 | 5 rows, no retired seat | 6 rows, with `seatq-ret` | yes |
| 3 | 5 rows, no retired seat | 6 rows, with `seatq-ret` | yes |

3 of 3 (SC-003). Reach in the list: `seat attach --seat S` on `seatqa` for the
seats with a launch, and `start --seat S` on `seatqa` for the vacant and the
retired seat, each with the recorded profile prefix.

### Q4: attach

On `seatq-enr`, the reach command of its list row was run as printed inside a
harness tmux session:
`XDG_CONFIG_HOME=… XDG_STATE_HOME=… agent-bus seat attach --seat seatq-enr`.

| Check | Result |
|---|---|
| Attached | the private server listed one client on `ab-l-qkc8190hkachtipq6jffh07zpr`; the harness pane showed the provider's screen (Claude Code, the seat's workspace) |
| Detach with the tmux prefix (`C-b d`) | the command exited 0; no client left |
| Seat before and after | launch `l-qkc8190hkachtipq6jffh07zpr`, hold epoch 0, bound session and state `ready`: identical |
| Second profile (`seatqb`), plain | exit 2, "seat seatq-enr runs on seatqa; attach to it there.", `state_conflict`. Nothing attached. |
| Second profile, `--json` | `usage_invalid`: attach takes no `--json`, the terminal owns the output |

### Q7: latency

20 seats (19 not retired) and 10 pending join intents (`choosing_workspace`).
These fixture counts were printed by the harness during the run and were not
saved to a log, so the NFR-001 fixture is attested, not logged. Only the
timings and the 50-seat lists are saved.
Each read is one `agent-bus` CLI process, so the figures include process start
and TLS. The host was also running this record's Go gates at `nice 19` (load
average 6.6 to 7.8).

| Measure | n | min | p50 | p95 | max |
|---|---:|---:|---:|---:|---:|
| `agent-bus seat questions --seat seatq-enr --json` | 100 | 48.5 ms | 55.8 ms | 63.1 ms | 115.5 ms |
| `agent-bus seat status --seat seatq-enr --json` | 100 | 51.0 ms | 56.4 ms | 64.3 ms | 90.8 ms |

questions p95 is under 200 ms and 0.98 times the status p95 (limit 1.5).
With 50 seats, `agent-bus seat list --all --json` took 55, 58 and 69 ms in
three runs, each returning 50 rows (limit 1 s). NFR-001 holds.

### SC-002: agent-bus#361's done-whens

SC-002 holds on build and CI evidence. The command parses and calls the route
and the server implements it (Q1b, Q2 and Q3 above, live). `entry-questions`
runs in CI. The next step for a seat removed with unknown history is carried by
`entry-mode` case `unknown-history-new` and `entry-restart` case
`unknown-history-fence`, both green in the slice-4 gate. Its live leg, Q5, was
not run.

### SC-004: printed commands run as printed

**Verdict: partial.**

- Every printed command that this run reached was run as printed, apart from
  a `--json` suffix. `--json` was appended to choice 2 (the pinned restart),
  to choice 3 (the pinned stop) and to the start reach
  (`agent-bus start --seat seatq-req`, which answered `ok` and led to an
  enrolled seat). The attach reach of Q4 and the join and approval commands of
  Q1b are in the same set.
- Choice 1 (attach on `seatq-late`) ran as printed and was refused, because
  its target was gone (KL-6). The list reach of `seatq-late` and `seatq-lch`
  also named attach on a dead target; that reach was not run.
- Not reached live:
  - the retired seat's reach, `agent-bus start --seat seatq-ret`, was never
    run. That the server answers it `not_found` is read from the code
    (`internal/membership/seat_start.go:65`), not seen in this run;
  - the `approval`, `workspace` and `session_lost` question choices, and the
    `start --seat S --new` choice (Q1a, Q5).

So the attach reach to a dead target and the retired seat's reach do not lead
anywhere, and four kinds of choice have CI evidence only.

### Teardown

Stage A 13a and 13c to 13f, on 2026-12-24 at 09:29 UTC:

- `agent-bus session stop --seat S --json` for the four seats that still held
  a launch (`seatq-enr`, `seatq-late`, `seatq-pau`, `seatq-req`): each `ok`,
  seat `vacant`, process `absent`. The four provider pane PIDs were gone from
  `/proc`, and the private tmux server had exited ("no server running").
- The scratch controller was stopped by its PID (SIGTERM) and was gone from
  `/proc`; its run result was `ok`.
- `~/.ab-tmux` was removed, since step 0 found it absent and no session was
  left. `~/agent-bus-seats` was never created (`seat add --workspace`). Both
  are absent.
- The harness tmux server of Q4 was killed after the detach and its socket
  file removed.
- The live install pointer, binary hash, client profile timestamp and
  controller process line were unchanged from step 0.
- The check for processes naming the scratch stage matched only the
  teardown's own shell wrapper and its `sed`. The stage (credentials, store,
  profiles, seat workspaces, candidate binary) was removed unread.
- Left behind on purpose: the logs, and the seats' Claude Code transcripts
  under `~/.claude/projects/`.

## Automated coverage

Integrated verification (T031) ran on an exported copy (`git archive`) of
`f6e194ef`, with Go 1.27.4 (`GOTOOLCHAIN=local`), every command at
`nice -n 19`, following the CI-faithful recipe (pinned secondary binaries
format2 `7e40c52c`, format3 `8a5cd96c`, format4 `218db550`; the slice-4
environment binaries built and set).

| Command (from the exported tree) | Result |
|---|---|
| `go run -mod=readonly ./internal/buildgate/vectorgate --logical-time --bin agent-bus --secondary-bin agent-bus-format2 --select all-ci --require-zero-gaps --require-zero-exclusions --trace-steps docs/design/slice-4-contracts` | exit 0. passed (103) of 103 active, product failures (0), harness gaps (0), declared OS exclusions (0) |
| `… vectorgate --logical-time --bin agent-bus --secondary-bin agent-bus-format2 --select all-ci --require-zero-gaps --trace-steps docs/design/slice-4a-contracts` | exit 0. passed (40) of 40 active, product failures (0), harness gaps (0), declared OS exclusions (0) |
| `… vectorgate --logical-time --bin agent-bus --secondary-bin agent-bus-format2 --secondary-format4-bin agent-bus-format4 --select all-ci --require-zero-gaps --vector-timeout 15m docs/design/slice-1-contracts` | exit 0. passed (422) of 422 active, product failures (0), harness gaps (0), declared OS exclusions (0) |
| `gofmt -l .` | no output |
| `go vet ./...` | exit 0 |
| `go test -count=1 -v -run 'TestSizeGate\|TestBudgets\|TestLinkedModules\|TestImportGraph' ./internal/buildgate` | `TestSizeGate`, `TestLinkedModules` and `TestImportGraph` pass. The size gate is `TestSizeGate`; no test is named `TestBudgets`. No cap was edited by this WP. |
| `go test -p 16 ./...` (untagged) | exit 0, 40 packages `ok` |
| `go test -p 16 -tags hostedintegration,contractclock ./...` | exit 1: 41 packages `ok`, and `internal/launcher` fails to build its tests with an import cycle. This is agent-bus#348 (open; the cycle exists only with `contractclock`). The mission changed none of the four files in the cycle, and CI runs no step with that tag on `internal/launcher`. |
| `go vet -tags hostedintegration,contractclock ./...` | exit 1, the same import cycle only (agent-bus#348) |

SC-001 holds on Linux: the five vectors are active and pass, with 0 product
failures, 0 harness gaps and 0 slice-4 exclusions.

The five vectors of SC-001, by owner:

| Vector | Slice | Owner test | Result |
|---|---|---|---|
| `entry-questions` | 4 | `internal/api` `TestSeatQuestionsKindsAndAuthority` | passed |
| `entry-list` | 4 | `internal/cli` `TestSeatListAndStatusPhases` | passed |
| `entry-question-access` | 4 | HTTP fixture steps (root, project, team) | passed |
| `entry-question-busy` | 4 | HTTP fixture steps | passed |
| `entry-wake-questions` | 4a | `internal/wake` `TestWakeSeatQuestionsBeforeAndAfterEnroll` | passed |

Rows not run live, and the CI cases that carry them:

- **Q5** (analysis U1: only an older store format produces a vacant seat
  retired with no cause, and the mission builds no such store). The live Q5
  run is not done. `entry-mode` case `unknown-history-new`
  (`TestStartSeatModeDecision`, with the menu-selected and internal
  `new: true` negatives and the plain-start refusal) and `entry-restart` case
  `unknown-history-fence` (`TestSeatRestartUsesMissionB`) both passed in the
  slice-4 gate. NFR-005 from these cases: after the refused `start`, the
  operator runs `seat questions --seat S` and then `start --seat S --new`,
  which is 2 commands and no hand-edited file. `entry-questions` case
  `unknown-history` covers the question itself.
- **Q1a and Q6** (deviation 1). `entry-wake-questions` case `before` (the join
  menu and the continuity approval, each with the operator `!` line) and case
  `after` (the per-binding relay, and nothing relayed after the answer);
  `TestSeatQuestionsKindsAndAuthority` (`entry-questions` case `approval`: one
  question with the intent's id and an identical `since` for the operator and
  the seat's own session, the session refused the operator choice, and the
  operator command approving the intent); and `entry-question-access`.

Windows and macOS results come from the CI run of the branch; a Linux host is
not evidence for them.

## Lean audit (NFR-003)

Non-test Go lines, measured at `f6e194ef` against the mission base `b00198d5`
(`git diff --numstat`, and `find <pkg> -name '*.go' ! -name '*_test.go'` for
the counts; `cli` also counts `cmd/agent-bus`).

| Package | Estimate (plan R-12) | Added | Removed | Net | Count at base → now | Cap |
|---|---:|---:|---:|---:|---|---:|
| `internal/membership` | +236 | 300 | 27 | +273 | 6936 → 7209 | 7209 |
| `internal/api` | -2 | 3 | 3 | 0 | 2485 → 2485 | 2485 |
| `internal/cli` (with `cmd/agent-bus`) | +229 | 368 | 7 | +361 | 11411 → 11772 | 11772 |
| `internal/launcher` | +4 | 12 | 2 | +10 | 1237 → 1247 | 1247 |
| `internal/wake` | +52 | 78 | 16 | +62 | 3227 → 3289 | 3289 |
| `internal/contracttest/run` (no cap) | +1 | 1 | 1 | 0 | | |
| Total | 519 (budget 623) | 762 | 56 | +706 | | |

The net total is 706, 83 over the budget of 623 (187 over the estimate). Every
cap equals its measured count, and each raise carries its reason in the cap's
comment, so the exactness part of NFR-003 holds. The overrun, by package:

- `internal/cli`, +132 over its estimate. WP03 measured +238 against +134 for
  the questions and list output: the plain renderers, the portable `local`
  forms and the journal sentence were larger than estimated. WP04 measured
  +115 against +95 for attach and the consumed `--new`, plus +8 for the two
  round-2 review fixes (Codex F1 and F2: the sentence after a start refused
  behind a committed replacement, and the usage refusal of a retry key).
- `internal/membership`, +37. WP02 measured +270 against +236, plus +3 for the
  round-1 review fix (the intent owner is the bound session, or the seat's own
  session when unbound, never a hand-joined one: security property S1).
- `internal/wake`, +10. The new file's header and the reply shape (cap
  comment).
- `internal/launcher`, +6. The attach argv the printed command is rendered
  from.
- `internal/api`, +2. The estimate removed `wireSeatQuestions` (-2); the
  wiring change came out even.

Machinery without a normal-use test: none found that should be cut. The live
run exercised `seat questions` (operator, bound session, refused worker,
remote profile), `seat list` and `--all`, `seat attach` and its off-machine
refusal, the `late_launch` derivation with its three choices, and the reach
forms. The `approval`, `workspace` and `session_lost` kinds, the wake relay
and the D126 replacement path are each owned by an active vector, and each is
a path normal operation reaches. One note for the next lean audit:
`seat.questions` scans every join intent on each read and intents are never
pruned (WP05 review), which costs nothing at this scale (Q7).

Record families and store format (NFR-002, C-001): the membership families in
use are the same at `b00198d5` and `f6e194ef` (`seats`, `join_intents`,
`sessions`, `deadlines`, with the existing indexes); `internal/storage` has no
diff, and `CurrentFormat` is 7 on both. `internal/membership/seat_questions.go`
and the three new CLI files contain no record write.

## Deviations

1. **Q1a and Q6 were not run live** (orchestrator ruling, 2026-12-24).
   Quickstart Q1a withdraws the seat's standing role approval with
   `seat configure …` without `--role-approval`. That does not withdraw it:
   - the CLI flag is bare, so it can send only `role_approval: true`, and
     leaving it out omits the member (`internal/cli/grammar.go`);
   - the frozen contract keeps an omitted `role_approval` and clears it only on
     an explicit `false` (slice-4 `surfaces.md`, `seat.configure`).

   A throwaway test on the `entry-role-grant` fixture (never committed) showed
   it: after approve, admit and stop, the configure as the CLI sends it
   answers `unchanged`, the approval stays, a second grant is issued and the
   launch-bound continuity join is `joined`. With an explicit
   `role_approval: false` the approval is cleared, no grant is issued and the
   join is `awaiting_approval`. Changing the role and back is refused
   `state_conflict` on a seat with a recorded conversation. So the server
   behaves as Q1a expects, and **an operator cannot withdraw a standing role
   approval through the CLI** (filed as agent-bus#408). No fixture was
   improvised. The lead agreed to CI-only evidence for both rows
   (m-jm1qjacuydixqzu3p3qqa7nrrp). Q6 uses the Q1a
   route, so it was not run either.
2. **Q5 was not run live**, as planned (analysis U1).
3. **Q2 needs reads that do not reconcile.** A first attempt read the seat
   with `seat status --seat S` on the seat's machine right after the kill. On
   a `starting` seat that command probes the launch and reports it; with the
   process absent the server released the launch and the seat went back to
   `vacant`, so no `late_launch` could arise. The row was repeated and read
   only with `seat list` and `seat questions` until the deadline. Quickstart
   Q2 does not say which reads are safe.
4. **The first Q2 start was cut off by the harness** (a 60 s timeout on the
   command, exit 124, `outcome_unknown`). The repeat let `start` run on: it
   returned at the join deadline with `busy` ("Another operation holds this
   resource") and `agent-bus start --attempt …` as the next step, both for
   `seatq-late` and for `seatq-lch`. See the known limits.
5. **Latency was measured through the CLI**, not by a bare HTTP client, since
   a bare client would need the bearer file handled by hand. Both reads carry
   the same process cost.
6. **No log credential scan at teardown** (see Setup).
7. **Finding: a retired seat's reach leads nowhere.** Found in the live run
   (Q3): in `seat list --all` the retired seat's reach is the plain
   `agent-bus start --seat S`. The server answers that command `not_found`
   for a retired seat (`internal/membership/seat_start.go:65`; read from the
   code, the command was not run). The frozen contract text prescribes this
   reach (slice-4 `surfaces.md`, the D126 "Count and reach" paragraph:
   "Otherwise it is the plain start command"). The lead ruled that it is
   fixed in this mission's post-merge fix step: a null reach for a retired
   seat, a dated D126 amendment line and a red-first test
   (m-zluc70fj18j73mukenye0e2xsa). It is not a WP06 change and not a known
   limit. **Fixed 2026-12-24 in commit `a9be085d`**: a retired seat's reach
   is an explicit `null`, on the menu read with `all=true` and on the
   operator's `seat.status`.
   The acceptance matrix records FR-004 and FR-005 as pass pending this
   retired-seat reach fix (lead message m-6mtf7zm3r29rvjwnkoe26wyshi).
   Confirmed at `a9be085d`: `TestSeatQuestionsProjection`
   (`internal/membership`) and `TestSeatListCountsMatchQuestionReads`
   (`internal/api`) green.

## Post-merge review

Codex gpt-6.2-astra at high effort, 2026-12-24, read-only at `8275aa71`,
triaged by the orchestrator. Security verdicts: S1 holds, S3 holds, the wake
relay holds, and S4 was broken by F1 until the fix below.

| Finding | Disposition |
|---|---|
| F1 (S4): `seat configure --attempt A` could send a saved `replace_unknown_history` body that was recorded but never sent, with no typed start behind it | Fixed. No replay route sends such a record: it refuses `usage_invalid` and names `agent-bus start --seat S --new`. `--discard` still removes the record. Test: `TestStartSeatModeDecision/unknown-history-new/interrupted-replacement`. |
| F2: two remote-read tests required the reader's `local.shell` to be `posix`, which fails on the Windows CI job | Fixed in the tests: the reader's shell follows the reader's OS, and the seat-machine form stays POSIX. Not run on Windows here. |
| F3: status and the questions read can pick different sessions | Known limit (below). |
| F4: after a dispatch, a start that ended `busy` or at a consent prompt was told the seat "was not started" | Fixed. The sentence is printed only when the attempt recorded no dispatch and the reply offers no `--attempt` retry. Tests: `TestStartSeatModeDecision/unknown-history-new/busy-after-dispatch` and, after the re-review, `consent-after-dispatch`, which has no retry and so depends on the recorded dispatch alone. |
| F5: a session-only profile's `seat list` answers `credential_missing`, where US2.4 said `forbidden` | Spec corrected (US2.4, dated). The CLI is unchanged. `TestSeatListAndStatusPhases` now runs a real session-only profile. Its plain `credential_missing` reply has no `profile` or command, which the seat schemas ask for: that is the parked `entry-credential` work (KL-3). |
| F6: the `seat list` response schema did not list `response_invalid`, the answer to a server before D126 | Fixed in the schema under a dated D126 amendment; the older-server reply is now validated against it. The re-review (Codex gpt-6.2-astra high, 2026-12-24, at `8bd376e5`; S4 holds) added the `--all` case: that server answers `request_invalid`, which the schema now lists and the same test validates. |

Also: the subtest "operator_stopped when held" is renamed
"not_fresh_eligible when held".

## Known limits

From the plan (KL-1 to KL-7):

- **KL-1** Attended "terminal" reach is a label naming the machine.
- **KL-2** Session reads of `seat.status` carry no `questions` or `reach`.
- **KL-3** A seat's session that runs an operator choice through the CLI gets
  a plain `credential_missing` (entry-credential deferred).
- **KL-4** `late_launch` evidence is only what the journal holds. Off the
  seat's machine it stays unknown (seen in Q2).
- **KL-5** In an answer race, the target command's own check decides.
- **KL-6** Detached reach can name attach for a provider that just died.
  Attach then refuses with the start command (seen in Q2 and Q3: the reach of
  `seatq-late` and `seatq-lch` named attach after their panes were killed).
- **KL-7** An inconclusive stop leaves an `uncertain` seat with no
  seat-condition question until the deadline passes or the session departs.

From the work-package reviews:

- **Contract-text divergence (WP02, orchestrator ruling of 2026-12-24 at
  `b341872d`).** A held seat refuses `replace_unknown_history` with
  `state_conflict`, reason `not_fresh_eligible` and the command
  `agent-bus seat pause --seat S --release`. Slice-4 `surfaces.md` and QD-5
  say `operator_stopped`, but the frozen schemas have no such reason or code.
  The post-merge review and the PR need to see this. **Fixed 2026-12-24 in
  commit `a9be085d`**: the contract texts now state the
  `not_fresh_eligible` refusal with the release command.
- The tagged build (`-tags hostedintegration,contractclock`) fails
  `internal/launcher` tests with an import cycle (agent-bus#348, open, not
  from this mission).
- An away holder of the old conversation does not block the unknown-history
  replacement (WP02).
- An unbound, non-vacant seat no longer counts intents of an earlier unseated
  (adopted) session of its conversation; launch-id matching still applies
  (WP02).
- The plain `seat questions` output omits `since`; an empty `seat list` prints
  nothing (WP03).
- An `--attempt` replay with a typed `--seat S --new` also sets the capture,
  which is harmless because a replay skips `planStart` (WP03).
- An attended seat with unknown history keeps the old refusal; attach uses the
  current config's account (WP04).
- After a committed replacement, a refused start prints its "not started"
  sentence also when the start failed in transport (WP04). Narrowed
  2026-12-24 (post-merge finding F4): a reply that carries its own
  `--attempt` retry no longer gets the sentence; a transport error that
  returns no reply before any dispatch still does.
- `seat.status` shows the newest session that matches the seat's
  conversation, so another agent's hand-joined session that is now gone can
  make the printed `start --seat S --new` refuse, or put `idle` beside a
  `session_lost` count (post-merge finding F3; rare, and a refusal, not data
  loss).
- The relay has no header line (WP05).
- Test gaps recorded by the reviewers: the `fillQuestions` storage errors are
  covered only through the scan path (WP02); no test asserts that the
  "not started" sentence is absent when the configure is refused (WP04);
  deleting the typed capture is an equivalent mutant, so the guarantee is
  structural (WP04).
- The relay ignores hold and wake preference; full-role lines carry no
  operator line; a `forbidden` or `not_found` questions reply polls silently
  each heartbeat (WP05).
- `seat.questions` scans all join intents on each read, and intents are never
  pruned (WP05).

From this run:

- An operator cannot withdraw a standing role approval through the CLI
  (deviation 1, agent-bus#408).
- `seat status --seat S` on the seat's machine releases a `starting` seat
  whose process is gone, so a dead launch shows as a `late_launch` question
  only if nobody runs that command before the deadline (deviation 3).
- A `start` whose provider never joins ends at the join deadline with `busy`
  and an `--attempt` retry as its next step, where the seat's own
  `late_launch` question is the useful next step (deviation 4).
- `seat attach` to a target that is gone prints tmux's own "can't find
  session" line on stderr beside the refusal.
- `seat attach --json` answers `usage_invalid` and names the same command as
  its next step.

## Out-of-map edits accepted in review

- WP02: `internal/api/routes_test.go`.
- WP03: `internal/cli/start_decision.go`, `internal/cli/commands_test.go` and
  `internal/cli/attended_start_test.go`.
- WP05: `internal/wake/launch_attach_test.go`.

## Residual

- Q1a and Q6 have no live run. The lead agreed to CI-only evidence
  (m-jm1qjacuydixqzu3p3qqa7nrrp), and the CLI gap is filed as agent-bus#408.
- The `approval`, `workspace` and `session_lost` kinds and the wake relay were
  verified in CI only.
