# Research: Seat entry point

**Mission**: seat-entry-point-01MACZKV (agent-bus#225, mission C)
**Date**: 2026-12-21
**Method**: two read-only Codex surveys of the code (Codex, GPT-6 family, `gpt-6.1-sol` at high effort, 2026-12-21), checked by the planner (Claude Opus 5.5) against the cited lines.
- Survey 1 covered the seat registry, enrolment, wake config, autostart, health checks, the control suite, governance, questions, contracts and docs.
- Survey 2 answered twelve design questions.

Both read `origin/main` at `e7ddbda8` and the integrate branch of PR #251 (`origin/integrate/seat-lifecycle-main` at `7d0f64e6`). References marked **A:** are from the integrate branch; unmarked references hold on both.

## R-1 What already exists (and is reused)

- **Seat registry (slice 4b).**
  - `seat configure` records seat, project, role, machine, backend, provider and an optional workspace (`internal/cli/seat.go:19`, `internal/membership/seats.go:29`).
  - Seat states are `vacant`, `starting`, `ready`, `paused`, `uncertain` and `retired` (`internal/membership/shapes.go:120`).
  - Records are JSON in bbolt under the `membership/seats` family (`internal/membership/seats.go:94`).
- **Managed start.**
  - `agent-bus start --seat S (--new|--resume)` reserves a launch and records the launch proof and dispatch journal. It dispatches the provider into a detached tmux session `ab-<launch>`, with `-c <workspace>` (`internal/membership/seat_start.go:50`, `internal/cli/seat_attempt.go:228`, `internal/launcher/backend.go:96`). Linux and macOS only (`internal/launcher/backend.go:48`).
  - The pane runs `claude --session-id C --strict-mcp-config --mcp-config <private mcp.json> --dangerously-load-development-channels server:agent-bus`, and the MCP config runs `attach --launch-id L --conversation C` (`internal/launcher/child.go:275`, `internal/cli/launch_child.go:98`).
  - **Attach performs the join itself.** It uses the launch proof, no `enroll advance` and no `workspace_ref`. A launch-bound intent bypasses workspace resolution (`internal/membership/join.go:318`). The instructions and acknowledgement step come from the attach supervisor over the channel (`internal/wake/supervisor.go:486`, `internal/wake/confirm.go:19`). So **a managed seat already needs no pasted prompt** (FR-002 holds for managed seats today); the gaps are elsewhere.
- **Readiness.** Binding sets `session.seat` and `seat.bound_session` and rotates the launch challenge. A fresh positive wake observation makes the seat `ready` (`internal/membership/seat_join.go:227`, `internal/membership/seat_evidence.go:220`).
- **Deadlines.**
  - A starting seat past its join deadline becomes `uncertain`, and a `join_deadline` rule change is recorded (`internal/membership/seat_evidence.go:154`).
  - A bound session's lease expiry makes the seat `uncertain` (`internal/membership/expiry.go:68`).
  - Rule retirement retires the session, not the seat (`:94`).
- **Choices.** Join intents carry numbered choices with an approver label. Authority is enforced by the target operation: `project.configure` is operator-only, and a session credential gets `forbidden` (`internal/membership/choices.go:57`, `internal/governance/publish.go:44`, `internal/api/pipeline.go:257`).
- **Governance source.** `Source.Compile(json.RawMessage)`; the one compiler, `SpecKittyExport`, only validates a supplied JSON file and never runs spec-kitty (`internal/governance/api.go:94`, `internal/governance/source.go:40`). `governance plan/publish --export-file` already takes a hand-written file.
- **A: digest split.** Acknowledgement digests exclude timers; the project approval digest adds them (`A:internal/governance/digest.go:10-43`).
- **A: `launch print` workspace.** It takes an explicit `--workspace`, otherwise the seat's workspace through the session's own bearer, otherwise the wake file. It skips the seat lookup when `--workspace` is given (`A:internal/install/launchprint.go:129-180`). `workspace_mismatch` doesn't exist (D101 defers it to #238).

## R-2 Gaps this mission closes

| Gap | Evidence | Closed by |
|---|---|---|
| An attended (unmanaged) join can never bind to a seat; seat selection happens only for launch-bound intents | `internal/membership/acknowledge.go:77`, `internal/membership/join.go:141` | AD-3 |
| A seat cannot carry a conversation or intended base before its first launch; `start --new` always mints a fresh conversation | `internal/membership/seat_start.go:128` | AD-2, AD-4 |
| `start --resume` needs a prior launch-bound joined intent, so an adopted or attended seat can't restart | `internal/membership/seat_join.go:18` | AD-10 |
| No Go autostart; service adapters only run `controller run` | `internal/service/render.go:43`, `:70`, `:88`, `internal/service/manager.go:56`, `internal/service/name.go:22` | AD-6 |
| No consent-prompt handling; no `capture-pane` or `send-keys` in the tmux backend | `internal/launcher/backend.go:96-163`; `waitSeat` only offers the operator a manual consent step (`internal/cli/seat_attempt.go:369`) | AD-7 |
| No seat alert rule; manager rules cover delivery, work and handover only | `internal/manager/alerts.go:21` | AD-8 |
| `seat status` needs `--seat`; no list or reach field. An operator-only menu read exists (`GET /v1/seat/status?menu=true`) | `internal/cli/seat.go:23`, `internal/membership/seats.go:210-259` | AD-9 |
| No repo list in governance | `internal/governance/source.go:13` | AD-11 |
| `workspace_mismatch` | A: `launch.print.response.schema.json:15-26` | AD-12 |
| The "Unhealthy sessions" alert and the autostart manifest live in a host Python script outside the repo | `kitty-specs/single-attach-per-conversation-01M9ZE2C/spec.md:196`, `kitty-specs/estate-cutover-01M9ND6C/spec.md:107` | AD-6, AD-8 |

## R-3 Decision: requested/launched/enrolled are names, not new states

- **Decision**: no new seat states. `seat status`, the seat list and the status page show a derived `phase`: requested = `vacant`, launched = `starting`, enrolled = `ready`; `paused`, `uncertain` and `retired` keep their names. The stored `state` is unchanged.
- **Rationale**: the existing machine already has the right transitions and guards (charter P4: one machine, enforced in one place). A second machine would duplicate them.
- **Alternatives**: rename the stored states (a migration and every vector touched, for no behaviour change); a parallel phase machine (two writers, P3).

## R-4 Decision: two launch modes on one seat record

**Revised 2026-12-21 by R-16.** Both modes now start with `agent-bus start --seat S`. The attended mode is a new `attended` value of the seat's existing `backend` field, not a separate `launch_mode` field. Plan AD-2 is authoritative.

- **Decision**: a seat has `launch_mode`, either `managed` or `attended`.
  - **Managed** is the existing tmux path, Linux and macOS only. Its launch line is `agent-bus start --seat S`.
  - **Attended** is the operator's own terminal, on any OS. Its launch line is the provider command that `launch print` builds from the seat's wake config, run from the workspace.
  - `seat add` picks managed when the machine has tmux and the provider supports it; otherwise attended. `--attended` forces attended.
- **Rationale**: Windows seats and laptop seats the operator drives (Office3, the Mac) can't use tmux dispatch, and lead decision Q1 keeps Windows to the launch line.
- **Alternatives**: managed only (leaves Windows and Mac seats outside the flow, against FR-002 and FR-003); attended only (loses autostart).

## R-5 Superseded: proof-free attended binding

**Superseded 2026-12-21 by R-16 (post-plan review round 1, blockers 2–4 and 7).** Every seat now starts through `agent-bus start --seat S` with a launch proof. The text below is kept as the record of the rejected design.


- **Decision**: `seat add` records on the seat the conversation it minted and the base credential id of the local client profile that will run the seat, which it reads on that machine. When an ordinary join arrives, the server binds the intent to that seat only if all of these hold:
  - the authenticated base equals the seat's pinned base;
  - the conversation equals the seat's conversation;
  - the seat is not retired, not held and not bound to another live session;
  - the join's `workspace_ref` equals the seat's recorded `workspace_ref`.

  The intent then skips the workspace and role choices: project and role come from the seat. It binds both ways at acknowledgement. A matching seat with a different `workspace_ref` is refused with `workspace_mismatch`.
- **Security**: a proof-free bind lets "the pinned base credential plus the conversation" claim the seat, where a managed seat needs the private launch proof (survey 2, Q2).
  - Pinning the base keeps a different principal, or another machine's profile, from claiming the seat. The conversation id is not treated as a secret.
  - Same-UID hostile code is already out of scope (D73, #119).
  - The pinned base is set only by an operator-authority write.
  - This is no weaker than today's attended path, where the same base plus first-use workspace mapping admits the session.
- **Workspace approval** (FR-003): the operator's `seat add` is the approval. The seat stores the workspace path and its `workspace_ref`, computed by the same client function the join uses (`internal/cli/join.go:149-186`). No separate mapping preapproval operation is needed.
- **Alternatives**: issue attended seats a launch proof file (a secret on disk with the same same-UID exposure, plus rotation machinery); preapprove a workspace mapping without an intent (a new governance write and a second source of truth for the seat's workspace).

## R-6 Superseded: server-created attended reservation

**Superseded 2026-12-21 by R-16.** The attended backend reserves through the ordinary start path. The text below is kept as the record.


- **Decision**: when an attended join matches a seat, the server records a reservation with `mode: attended`: no dispatch, process or proof, and the existing join deadline. The seat goes `starting` (launched). From there the existing readiness rule makes it `ready` (enrolled), and the deadline rule makes it `uncertain`.
- **Leaving `uncertain`**: an attended seat has no backend evidence. It goes back to `vacant` when its session leaves or is retired by removal, or when the operator runs `seat report --absent` (an existing operator report, `internal/cli/seat_evidence.go`). A gone session's seat stays `uncertain` until it is resumed (mission B).
- **Rationale**: one deadline, one readiness rule, one alert source (AD-8), for both modes.

## R-7 Decision: `seat add` is a client-side orchestration in `internal/install`

- **Decision**: like `launch print`, `seat add` runs locally on the seat's machine with the operator credential. Its steps are idempotent:
  1. Read the project's repo list.
  2. Clone into `<seats root>/<project>/<seat>`. The root is an admin constant pending #252. A marker file names the seat, so a re-run reuses its own clone and refuses any other directory with `workspace_exists`.
  3. `seat.configure` with the new fields, using a retry key derived from the seat id.
  4. Write the wake config at a seat-owned path for attended seats; managed seats already write private launch material.
  5. Set the autostart mark.
  6. Print the launch line.
- **Rationale**: the workspace, wake config and autostart unit are local (lead decision Q3).
- **Buildgate**: `install` may import `cli`, `launcher` and `service` (`internal/buildgate/gates_test.go:199-255`).

## R-8 Decision: the health alert is a server rule, not part of autostart

**Revised 2026-12-21 by R-16, finding 13.** The second trigger is kept: an enrolled seat whose session leaves mission B's away hold alerts. Plan AD-8 is authoritative.

- **Decision**: a new manager alert rule, `seat_unready`, fires once per launch when a seat goes from `starting` to `uncertain` on its join deadline, and routes to the project lead like existing alerts (`internal/manager/alerts.go:42-57`).
  - A seat that was never launched (`vacant`) has no reservation, so it can't fire.
  - An enrolled seat whose session goes `gone` is left to the existing session and work alerts and to mission B's away state. That avoids a second alert for the same absence and doesn't alert on a closed lid.
- **Spec impact**: FR-005 and FR-006 put the health check in the autostart component and alert on an enrolled seat's gone session. This plan moves the check to the server, so it covers both modes and every machine, and narrows the alert to the launch that never enrolled. This is a planner's call for the lead to confirm (plan AD-8).
- **Alternatives**: a health loop in autostart (machine-local; misses attended seats and machines without autostart; a second writer of alert state).

## R-9 Decision: autostart is a second service kind

- **Decision**: the service model gains a closed `Kind` (`controller` or `autostart`). Names, argv, ownership checks, records and installer steps become kind-aware, and existing controller names are kept. The autostart unit runs `agent-bus autostart run`, which:
  - lists this machine's seats that carry the autostart mark;
  - starts each with `--new` when it has never joined, or with resume when its session is resumable (AD-10);
  - starts seats concurrently up to a constant bound (survey 2, Q5: each start waits for readiness);
  - then exits.

  It stays out of the controller's store lock and uses client calls only. Windows refuses with `unsupported` (#254).
- **Rationale**: boot-time start is a one-shot job. The service manager reruns it at login or boot, so no long-running loop is needed.
- **Alternatives**: a long-running keeper like `hosted maintain` (more machinery, and nothing in this mission needs a loop); reusing the controller unit (couples the agent machine's boot to the controller host).

## R-10 Decision: the launcher confirms the consent prompt

- **Decision**: after `Terminal.Start`, the tmux backend polls `capture-pane` on the exact target for a bounded time (a constant). When it finds the provider's development-channels consent screen, it sends the confirming keys once with `send-keys` and records `consent: confirmed` in the dispatch journal. If the screen never appears, it does nothing.
- **Open fact**: the exact screen text and key sequence are not in this repository (survey 2, Q6). They are encoded in the host helper `confirm-dev-channels` on Office4. The first implementation task reads that helper and checks the text against the supported Claude Code version, then pins it as a constant with a test fixture.
- **Rationale**: the fake provider already models `consent_pending` (`internal/contracttest/fakeprovider/fakeprovider.go:160`), so the behaviour is testable.

## R-11 Decision: questions are a derived read

- **Decision**: no question store. `seat questions` (operator; or a seat's own session for its own seat) derives the pending questions from the records membership already owns:
  - a join intent for the seat's conversation in `awaiting_approval`, including mission B's past-window resume approval: its existing numbered choices and `project configure --approve-intent` command;
  - an intent in `choosing_workspace`: its existing choices;
  - a seat `uncertain` after a missed join deadline: choices to answer the consent prompt in the terminal (the existing attach command), restart, or stop;
  - a seat `uncertain` after its session went gone: restart, or stop.

  Each question has a stable id (the intent id, or the seat id plus the launch id). Numbers are presentation only.
- **Answering**: an answer is the exact command of the chosen choice. Authority is enforced by the target operation, so an agent can never submit an operator answer (C-005). The first answer wins through the target operation's revision check, and a late answer gets that operation's refusal (`state_conflict`).
- **In the seat's session**: attach adds the seat's pending questions to its wake notification. For an operator-authority choice, the notification shows the exact operator command with an instruction to run it with `!` (lead decision Q2).
- **Rationale**: no second store and no new authority path. The underlying records already carry deadlines and outcomes.

## R-12 Decision: repos are a project fact in the policy

- **Decision**: version-2 governance export gains an optional project-level `repos` list. Each entry is closed: `repo` (an `owner/name` slug), `agents_md` (a repo-relative path), `charter` (a repo-relative path, optional). The list is sorted by `repo`, and duplicates are refused.
  - The list enters the project approval digest, beside `expiry`.
  - It enters no acknowledgement digest (`A:internal/governance/digest.go`), so a repo-only republish never asks seats to re-acknowledge.
  - `governance inspect` returns it.
- **Hand-written input** (#232): the export file format is documented as the hand-written format. Nothing requires spec-kitty, and the source name stays a free slug.
- **Store**: the stored policy document is closed, so the field needs the store-format step (AD-5).

## R-13 Decision: `workspace_mismatch` in `launch print` (#238)

- **Decision**: `chooseWorkspace` looks up the seat even when `--workspace` is given (`A:internal/install/launchprint.go:129`). If the lookup returns a seat workspace that differs from the explicit one after normalisation, the command refuses with `workspace_mismatch`, `data.path` and `data.seat_workspace`. `seat add` prints its line with the seat already known, so a never-joined conversation needs no session lookup.
- The same code is used for the attended join mismatch (R-5).

## R-14 Mission B seam

Agreed with lab-worker-b on the bus: m-08e3j00tjzqtnjtpypbjax6glt, corrected by m-f19zd39ku1129o8ikic8tzzhpx. A follow-up on store-format order and `resumeSeat` was sent on 2026-12-21.

- **B owns**: the resume entry point (a widened `session.join` or a separate operation, named in B's plan) for gone, away and rule-retired sessions, attended or seated, with the same session id. Past the 7-day window, resume raises the existing join approval intent (`awaiting_approval`, refused as `choice_required`), answered with `project configure --approve-intent`. B adds no seat-record fields.
- **C owns**: seat creation, the phases, questions and restart.
  - C's restart calls B's entry point, and presents B's approval intent as a question (R-11).
  - C widens `resumeSeat` (`internal/membership/seat_join.go:18`) from "a prior launch-bound joined intent" to "a session B's entry point accepts".
  - A session retired by removal or revocation starts a fresh session on the same seat (B's lead decision Q2).
- **Store format** (agreed with lab-worker-b, m-mdqc074flwnearqyq67nxrd3j3, provisional until B's plan): B takes format 5 (the `away` session state and its hold deadline), and C takes format 6. C's storage work package is built on B's. If B's plan needs no step, C takes 5.
- **Ownership split for resume code** (same message): C owns `resumeSeat` and its seat-side guards. B owns `rejoin` and `joinSession` (`internal/membership/join.go`), the pipeline's session-state gate (`internal/api/pipeline.go:256-289`), the retirement checks on the continuity path (`internal/membership/acknowledge.go`) and the away transition in `internal/membership/expiry.go`. If B finds that `resumeSeat`'s retirement guard must change, B names the lines before either mission edits them.
- **Away, not gone** (Kent's decision, 2026-12-21, relayed by the lead to lab-worker-b): every lease lapse makes the session `away`. Claims are held for 72 hours, and the session resumes with the same id on its next heartbeat. So a seated session that lapses is `away` before it is ever `gone`. This mission's guards and questions therefore read "away or gone" wherever they used to say gone:
  - the widened `resumeSeat`;
  - R-6's attended `uncertain` exit;
  - R-11's restart question.

  The `seat_unready` rule (R-8) depends only on the join deadline and is unaffected. Whether a seat goes `uncertain` when its session goes `away` is decided by B's `expiry.go` change. The seat list shows the session's state beside the phase either way.

## R-15 Size and deletion

**Revised 2026-12-21 after review round 1** (note 20). The first table is the round-1 estimate, kept for the record; the revised table follows it.

Planning estimates, in non-test Go lines added against A. The test lines are separate. Schemas, vectors and docs are not counted.

| Component | Package | Go | Tests |
|---|---|---:|---:|
| Contracts, codes, shapes | contract, core, docs | 140 | 450 |
| Store format step | storage | 120 | 350 |
| Repos in governance | governance | 120 | 300 |
| Seat fields, attended binding, attended reservation, adoption, phase | membership | 300 | 800 |
| `seat add`, `launch print` mismatch | install | 430 | 950 |
| Start API reuse, `seat restart`, `seat list`, `seat questions`, `seat attach` | cli | 300 | 700 |
| Consent confirmation | launcher | 130 | 350 |
| Service kind, `autostart enable/run` | service, install | 260 | 600 |
| `seat_unready` rule | manager | 60 | 200 |
| Seat table on the status page | status | 80 | 150 |
| Questions in wake notifications | wake | 60 | 200 |
| Skill and help text | install | 30 | 100 |
| **Total** | | **2,030** | **5,150** |

Round-1 NFR-003 ceiling: 2,436 non-test lines (superseded).

**Revised estimate (after round 1).** The attended binding is gone and the attended backend added. Other additions: the provisioning checkpoint, the approval record, command rendering, launch pins, autostart reconciliation and seat-scoped alerts.

| Component | Package | Go | Tests |
|---|---|---:|---:|
| Contracts, codes, shapes | contract, core, docs | 180 | 550 |
| Store format step | storage | 120 | 350 |
| Repos in governance, served at attach | governance, wake | 150 | 350 |
| Seat fields, role approval, recorded conversation, phase, questions derivation | membership | 380 | 950 |
| `seat add` (checkpoint, staging clone), `launch print` mismatch, operator-profile rendering | install, cli | 520 | 1,100 |
| `StartSeat` reuse, launch pins, `seat restart`, `seat list`, `seat questions`, `seat attach`, `credential_missing` next step | cli | 360 | 800 |
| Attended backend (foreground run, process evidence, platform gate) | launcher, cli | 220 | 500 |
| Consent confirmation | launcher | 140 | 380 |
| Service kind, `autostart enable/disable/run` with reconciliation | service, install, cli | 330 | 750 |
| `seat_unready` (two triggers), seat-scoped alerts | manager | 90 | 260 |
| Seat table on the status page | status | 80 | 150 |
| Pending-join choices and questions in wake notifications | wake | 80 | 250 |
| Skill and help text | install | 30 | 100 |
| **Total** | | **2,680** | **6,490** |

NFR-003 ceiling: 3,216 non-test lines (estimate plus 20%). **Superseded by the re-estimate in R-17: about 3,460 non-test lines, ceiling about 4,150.**

Deletable outside the repository once the estate cuts over:
- the Python autostart script (about 1,340 lines, per #225 and #237; not in this repository, so the count is taken from the issue);
- its user unit;
- the `confirm-dev-channels` shell helper;
- the hand-kept seat files and RESUME notes.

## R-16 Post-plan review round 1 (2026-12-21): dispositions

**Reviewer and verdict.** Codex `gpt-6.1-sol` at xhigh effort, read-only, cross-vendor from the planner (Claude Opus 5.5). The prompt included a Directive 6 check. The first run was killed by the host's low-memory reaper and rerun unchanged. **Verdict: REJECT**, with 13 blockers and 7 notes.

**Central change.** Blocker 3 suggested one bus-owned start command for both modes. With it, every seat joins with a launch proof, and blockers 2, 4, 5 and 7 and note 14 fall away. Plan AD-2 is rebuilt on it.

| # | Finding | Disposition |
|---|---|---|
| 1 | Role approval unresolved | Fixed: AD-3 records the operator's role approval on the seat at `seat add`; launch-bound joins for its conversation are approved as `seat:<id>`; `start --new` stops refusing approval roles for such seats. |
| 2 | Pinned base has no defined source | Removed: no pinned base. The terminal backend copies the launch account's base as today; the attended backend uses the invoking profile (AD-2). |
| 3 | Attended launches invisible until join | Fixed: the attended launch line is `agent-bus start --seat S`, which reserves before running the provider (AD-2). |
| 4 | Readiness requires the launch proof | Fixed: every seat has a launch proof (AD-2). Late attended recovery uses the attended backend's own process evidence. |
| 5 | Managed start mints a different conversation | Fixed: `start --new` uses the recorded conversation; binding no longer overwrites it (AD-10). |
| 6 | Retry safety lacks a durable identity | Fixed: a deterministic seat id, a local provisioning checkpoint before any effect, a staging clone with a marker, and one server write after the clone (AD-4). |
| 7 | Adoption doesn't give a restartable profile | Fixed: an adopted seat is attended in the invoking profile and binds at its next `start --resume` through mission B. No direct jump to `ready` (AD-4). |
| 8 | Clones may be inaccessible to a separate launch account | Fixed narrowly: auto-clone is refused with `unsupported` when a launch account is configured, with next step `--workspace` (AD-4). |
| 9 | Stale question commands can hit a newer launch | Fixed: mutating choices carry `--launch L --epoch E`, and target operations refuse on mismatch (AD-9). |
| 10 | Operator credential-root trap remains | Fixed: commands are rendered with the seat's recorded operator profile, and `credential_missing` names the profiles (AD-9). |
| 11 | Boot and restart decision table incomplete | Fixed: AD-6 reconciliation table over state, hold, local process evidence and resume eligibility. |
| 12 | One-shot unit kills dispatched seats | Fixed: systemd `Type=oneshot`, `RemainAfterExit=yes`, `KillMode=process` with a linger check; launchd `AbandonProcessGroup`. No readiness wait. A native survival check is in quickstart. |
| 13 | AD-8 drops required coverage | Fixed: the exhausted-absence trigger is restored (the session leaves B's away hold); only the FR-006 phrase about where the check lives remains for the lead to confirm. |
| 14 | Base identity is not possession proof | Moot: no base pinning. |
| 15 | Pre-enrol questions need a path | Fixed: attach relays the choices from the pending-join response (AD-9). |
| 16 | Missing contract pins | Fixed in contracts/contract-deltas.md: the real seat store schema path, `seat_view` and `reservation_view`, the marker and checkpoint schemas, `seat attach`, question envelopes, seat-scoped alerts, service-record fields, slice-4b pins and size gates. |
| 17 | Repo pointers not served | Fixed: attach appends them outside the acknowledged text (AD-11). |
| 18 | The fake consent mode doesn't test the detector | Fixed: a fake screen-and-keys mode, a visible-pane-only match, a stale-screen negative; FR-007 is deferred if the exchange can't be verified (AD-7). |
| 19 | B dependency is broader | Fixed: the plan's order section now puts the format step, and so most work packages, after B. The deadline is the policy join deadline, not a constant. |
| 20 | Retired seats, attended reach, estimates | Fixed: `seat list --all`; an exact attended reach line; R-15 revised. |

## R-17 Post-plan review round 2 (2026-12-21): dispositions

**Reviewer and verdict.** Codex `gpt-6.1-sol` at xhigh effort, read-only. **Verdict: REJECT**, with 8 blockers and 5 notes. Of round 1's 13 blockers it marked:
- resolved: 2, 3, 8, 9, 10, 12, 13;
- partly: 4, 5, 6, 7, 11;
- not resolved: 1.

This was the second and final planned round. The fixes below are **not yet re-reviewed**.

| # | Finding | Disposition |
|---|---|---|
| B1 | `seat:<id>` isn't a verified grant | Fixed: governance `IssueSeatGrant` writes an ordinary approved, intent-bound `p-…` grant with a `basis` after checking the seat, launch and conversation. B's past-window resume is excluded (AD-3). |
| B2 | Attended needs its own control protocol | Fixed: a separate `Foreground` path. The launch lock covers only the reservation. Handles are inherited. The journal records process id, start time and boot id after spawn. A known exit takes the explicit-stop path. Windows uses the owner-only primitives. Proof files stay under config (AD-2). |
| B3 | The launch line still needs mode inference | Fixed: `start --seat S` decides the mode with the same function as autostart. Live adoption refuses `session_live` until the lease lapses. Reach comes from the condition (AD-2, AD-4, AD-9). |
| B4 | Pre-recorded conversations need uniqueness | Fixed: checked transactionally at configure and at reservation; `--new` on a joined conversation refuses (AD-4). |
| B5 | The checkpoint rejects its own recovery commands | Fixed: choices and prerequisites are resolved before the checkpoint. Staging is an owned parent with an empty clone child; an incomplete clone is re-cloned. Provisioning is serialized by a lock. `--discard` covers a never-launched seat (AD-4). |
| B6 | A failed clone contradicts spec.md:153 | Fixed per the spec: the requested seat is created first with no workspace, and the workspace is approved after clone verification, each with its own retry key (AD-4). |
| B7 | Absent evidence doesn't implement the table | Fixed: the table covers dispatch state, boot id and unknown evidence. A reboot or a known exit uses the pinned explicit-stop path. Unknown evidence leaves the seat and raises a question (AD-6). |
| B8 | Attended consent dropped without a spec change | **Lead decision needed**: proposed FR-007 amendment to exclude attended seats; gap recorded meanwhile (AD-7). |
| N1 | Survival checks are uneven | Fixed: quickstart M1/M4 add exit, stop, disable and rerun checks on Linux and macOS; `autostart run` waits up to 5 minutes for the endpoint. |
| N2 | Rendering needs an execution context | Fixed: each command is labelled seat-machine or any-operator-machine. The local checkpoint supplies the profile for `credential_missing` (AD-9). |
| N3 | Directive 6: consent guessed from a missed deadline | Fixed: `late_launch` states the observed cause or "unknown", with the inspection command (AD-9). |
| N4 | The FR-006 ownership amendment is pending | Still pending with the lead (AD-8). |
| N5 | Attended and provisioning estimates are optimistic | Re-estimated below. |

**Lead direction folded at the same time** (m-5a5jup3wnrmsphmqvnc57cee7x):
- the channel boundary and skill text move into FR-014 (AD-13);
- questions use #256's formatter and #257's envelope command field (AD-9);
- #197 is recorded as superseded by D102.

**Re-estimate after round 2** (non-test Go lines):

| Change | Before | After |
|---|---:|---:|
| Attended backend | 220 | 560 |
| `seat add` | 520 | 640 |
| Autostart | 330 | 420 |
| Membership | 380 | 400 |
| Governance seat grant | 0 | 110 |
| Channel boundary | 0 | 90 |
| Wake | 80 | 90 |

Revised total about **3,460 non-test lines** (2,680 + 780) **and 8,200 test lines**, against a NFR-003 ceiling of about 4,150. spec.md NFR-003 allows a justified overrun instead of dropping required behaviour.

## R-18 Post-plan review round 3 (2026-12-21): dispositions

**Reviewer.** Codex `gpt-6.1-sol` at xhigh effort, read-only. Round 3 was ruled by the lead (m-2kmng21i8tyx2piimou66u3u1m) and narrowed to the round-2 fixes, on the base with main 218db550 merged. **Verdict: REJECT**, with 3 blockers and 5 notes.

**Ratings of the round-2 items:**
- resolved: B1, B4, B6, B8, N3, N4, N5;
- partly: B2, B3, B5, B7, N1, N2.

The fixes below were folded in without a round 4. They are narrow and each names its check (quickstart rows 24–25 and the vectors added to C-3, C-6, C-14 and C-17).

| # | Finding | Disposition |
|---|---|---|
| B1 | Reconciliation resumes a never-joined conversation | Fixed: after the pinned stop, reread and apply the table again. Hold precedence is `hold` true in any state (AD-6). |
| B2 | Approval commands still need profile inference | Fixed: commands are rendered on the server with the seat's profile, and the question contract carries `runs_on`, `shell` and the prefixed command. Remote lists add the local form. `credential_missing` discovers the profile through the seat session, not the checkpoint (AD-9). |
| B3 | Inherited stdout conflicts with `--json` | Fixed: attended `--json` is refused with `usage_invalid`; no terminal gives `unsupported`, reason `terminal_required`. Both come before any reservation (AD-2). |
| N1 | Survival matrix incomplete | M1 and M4 now cover exit, unit stop, disable and rerun. |
| N4 | Grant `approved_by` undefined | Fixed: it is the operator credential id that wrote `role_approval`, in the existing shape (AD-3). |
| N5 | Process identity contract inconsistent | Fixed: the provider's identity outlives the launcher; boot id is in every journal; Windows probe and stop are defined. Unknown attended evidence leads to the backend-specific inspection: the terminal on that machine, or `session stop` with pins (AD-2, AD-9). |
| N6 | Staging publication gap | Fixed: marker before the atomic rename; checkpoint recovery revalidates before fresh-path checks (AD-4). |
| N7 | Absence ladder versus away; alert contract | Fixed: three subjects distinguished; the seat branch is added to main's conditional alert contract; no commitment clock in C (AD-8). |
| N8 | Stale citations; channel predicate | Fixed: citations updated; Summary matches AD-4; the predicate is the provider recorded on the join (AD-13). |

**Freeze row.** The lead allocated D110 to mission C. It's one row, appended at the end of the table.

## R-19 Mission B's published seam and the start of implementation (2026-12-21)

Source: lab-worker-b, m-2vj9lwpfnam4xyj2g85vcpf499, and mission B's plan on `kitty/mission-seat-lifecycle-resume-01MAD34E` at 8f7b0c13. B's security review was still running, so small changes are possible. This section supersedes R-14 where they differ.

- **Entry point.** Resume is `agent-bus session join --conversation <C>`. Every continuity join rotates the credential and raises the incarnation, from away too. An ordinary call within the 72-hour hold returns an away session in place, with no join.
- **Not resumable.** The bus refuses `not_member` with `data.reason = "session_retired"` and the exact enrol command in `next_step.command`. This covers a deliberate removal, a session past 7 days, a taken slot or conversation, and any retirement made before the upgrade. A revoked base or a stale epoch goes to credential recovery instead.
- **Seat-side obligations for this mission:**
  - `resumeSeat` consumes B's same-session eligibility decision and still rechecks launch evidence. Today it requires a future `retire_deadline`, and its reconnect hint is gone-only (WP11, `internal/membership/seat_join.go`).
  - `seatSlot(reclaim=true)` subtracts only occupancy actually held. A rule-retired session has already released its slot; an away session still holds its own (WP05, `internal/membership/seat_start.go`).
  - A seat is unchanged while its session is away. It goes uncertain when the hold ends, 72 hours after the lapse, or on a confirmed stop.
  - Call B's `advance(session, now)` admission function; don't reimplement it.
- **Models.** By the lead's assignment (m-hlvx6rnpztvismjhadzbbp3bmr), Codex gpt-6.2-astra implements at high effort, and at xhigh for WP04 and WP08. Claude Fable 5.2 reviews, with Opus 5.5 as fallback. This replaces the implementer and reviewer named in tasks.md, the work package prompts and the plan's Charter Check.


## R-20 WP02 preparation: the 5 → 6 step against mission B's format 5 (2026-12-21)

Prepared while mission C waited on mission B, at the lead's request (m-me5d4qsfdp7oraas8qum6z1fms). Sources: mission B `seat-lifecycle-resume-01MAD34E` `tasks/WP03-store-format-5.md` and `data-model.md` at B's mission branch 8f7ffd50. B's WP03 is not merged yet, so recheck every point below against B's merged commit before WP02 starts.

**What B's format 5 gives WP02.**
- `storage.CurrentFormat = 5`, one step `Step{From: 4, To: 5, Name: "format-5"}` in `internal/storage/migrate/step5.go`.
- A named `format5 = widen(format4, format5Changes)` in `frozen.go`, appended to `frozenFamilies`. B promises not to rename or reshape it.
- B's changed families: `membership/sessions` (state `away`; `away_since`, `away_episode`, `retirement`, `returned_at`), `manager/alerts`, `manager/commitments` (`pause.source`) and `messaging/messages` (embedded alert). None of them is a WP02 family.
- B does not touch `membership/seats`, `governance/policies` or `governance/approvals`. B leaves `seat_join.go` and `seat_start.go` to mission C.

**WP02's step.**
- `step6.go` registers `Step{From: 5, To: 6, Name: "format-6", Apply: applyFormat6}`. It is written in the style of `step4.go` and B's `step5.go`: scan family keys first, decode each row with the frozen format-5 shape, canonicalise, decode against the frozen format-6 shape, then `bucket.Put` the validated bytes so revision, generation, timestamps and `last_change` are kept.
- `format6 = widen(format5, format6Changes)` is appended to `frozenFamilies`. lab-worker-g's agent-bus#252 builds format 7 on this named value (agreement 2026-12-21: B 5, C 6, agent-bus#252 7), so it must stay a named package-level value.
- Changed families and the transform:
  - `membership/seats`: the `backend` enum adds `attended`. Every row gains `autostart: false`, `role_approval: null` and `operator_profile: null`. `conversation_ref` keeps its value (bound or null). Nothing is guessed or backfilled.
  - `governance/policies` (and `policy_current` if it embeds the policy export): optional `repos` is admitted and not filled. These are shape-only changes, and the bytes stay unchanged.
  - `governance/approvals`: a grant admits `approved_by` and `basis {seat, launch_id, approved_at}` (WP01's `governance-approvals.schema.json:66,97`). Shape-only; existing grants keep their bytes.
- Only `membership/seats` rows change bytes. A test asserts every other family's bytes are unchanged.
- An undecodable seat (for example an invalid `backend`) refuses `record_corrupt` with `{"bucket": "membership", "family": "seats"}`. The store stays at format 5, with no partial write (vector `entry-format-six` case `corrupt`).

**Tests (T009, T010).**
- Build the fixture with `fixtureWithFamilies(t, frozenFamilies[5], …)` and `rewriteFormat(t, root, 5)`. Seed a configured terminal seat with a bound conversation, a vacant seat, a policy and an outstanding delivery.
- Migrate, then strict-reopen twice, then read seat status (vector case `migrate`).
- Restore: copy the snapshot back and strict-reopen with the frozen format-5 registry standing in for the format-5 binary, as B's T015 does with format 4 (vector case `restore`).
- The vector `entry-format-six` maps to Go test `TestFormat6MigrateReopenRestore` (`internal/contracttest/run/seat_entry.go:26`). Under the standing allowance (m-hbdrs5w97mhx4gx9we8sa5kv5r), WP02 turns it on and removes it from `parkedSliceFourVectors`.

**Format pins outside WP02's `owned_files` (needs a lead ruling before WP02 starts).** B's WP03 lists the pins a format raise must move. They are all outside WP02's `owned_files` (`format.go`, `migrate/**`, `membership/shapes.go`, `governance/shapes.go`), and WP02's prompt forbids out-of-map edits without reallocation. Expected list, to be rechecked at B's merge:
- `docs/design/slice-1-contracts/schemas/store/storage-meta.schema.json` `format_version.const`, which WP01 owns and B raises to 5 in its WP03;
- `internal/contracttest/run/testdata/stubtarget/store.go`;
- `internal/storage/evidence_test.go`, `internal/storage/families_test.go`, `internal/storage/reopen_test.go`;
- `internal/install/machine_apply_test.go`;
- the slice-1 `store-migrate.json` and `store-reopen.json` format pins (including `st-newer-format-3`, which B sets to a future format 6 and which must then become a future format 7);
- the slice-6 `install-apply.json` and similar `store_format` and `target_format` pins;
- the storage cap in `internal/buildgate/gates_test.go`, which the caps allowance already covers;
- any freeze-row and pin regeneration they cause.

Ruled 2026-12-21 (m-2yp3ufq1ksslkv7c7fjd6nk5yg): a standing allowance for exactly these files, changing only format numbers. It is recorded in tasks.md, and WP02 records it in D110. **Note for the chain:** the admin-settings mission (agent-bus#252, lab-worker-g) takes format 7 later and will then move the future-format vector `st-newer-format-3` from 7 to 8, under the same kind of allowance.

**Seat transitions are not WP02's.** `resumeSeat` accepting B's away, gone and rule-retired sessions is WP05's (it reads B's `retirement.cause` through the seat view; ruling m-hwm3znt7ftwogezw8l6ibx7nni). WP02 stores only the seat fields.
