---
work_package_id: WP02
title: Contract vectors and the runner (K-2..K-10, K-15)
dependencies: [WP01]
requirement_refs:
- NFR-004
- SC-001
- SC-004
- SC-005
planning_base_branch: feat/seat-lifecycle-resume
merge_target_branch: feat/seat-lifecycle-resume
branch_strategy: Planning artifacts for this mission were generated on feat/seat-lifecycle-resume. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/seat-lifecycle-resume unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-seat-lifecycle-resume-01MAD34E
base_commit: 8f7ffd50df2a4b630943ddfddd4a22f1a96cce16
created_at: '2026-12-21T22:56:56.155868+00:00'
subtasks: [T006, T007, T008, T009, T010, T011]
phase: Phase 1 — Contracts first
agent: codex
history:
- at: '2026-12-21T00:00:00Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: docs/design/slice-1-contracts/vectors/
create_intent: []
execution_mode: code_change
model: ''
owned_files: [docs/design/slice-1-contracts/vectors/**, docs/design/slice-4-contracts/vectors/**, docs/design/slice-4a-contracts/vectors/**, docs/design/slice-5-contracts/vectors/**, internal/contracttest/run/**, internal/buildgate/vectorgate/**, .github/workflows/ci.yml, docs/design/slice-4-contracts/contract-tests.md, docs/design/slice-4a-contracts/contract-tests.md, docs/design/slice-5-contracts/contract-tests.md]
role: implementer
tags: []
task_type: implement
tracker_refs: []
---
# Work Package Prompt: WP02 – Contract vectors and the runner (K-2..K-10, K-15)

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile specified in the frontmatter (or any user-defined profile), and behave according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `codex`

If no profile is specified, run `spec-kitty agent profile list` and select the best match for this work package's `task_type` and `authoritative_surface`.

---

## ⚠️ IMPORTANT: Review Feedback

**Read this first if you are implementing this task!**

- **Has review feedback?**: Check the `review_ref` field in the event log (via `spec-kitty agent tasks status`).
- **You must address all feedback** before your work is complete. Feedback items are your implementation TODO list.
- **Report progress**: As you address each feedback item, record what you changed with `spec-kitty agent tasks add-history WP02 --note "..."` (stored in the status event log).

---

## Review Feedback

*[If this WP was returned from review, the reviewer feedback reference appears in the status event log.]*

---

## Markdown Formatting

Wrap HTML/XML tags in backticks: `` `<div>` ``, `` `<script>` ``
Use language identifiers in code blocks: ````go`,````bash`

---

## Delivery posture (quoted verbatim from postures/lean-delivery@1.md)

**Lean delivery (Kent, 2026-12-05).** Working code first; real use shows which edge cases matter. Reviews look for real design misses, not licence to engineer for rare or theoretical cases.
1. Triage every finding as likely, plausible or rare. Fix likely ones, and any that could lose or corrupt data, leak a secret or weaken security. Fold plausible ones only when cheap (wording or one test). Rare ones get one line in known limitations or one follow-up issue: no defence, no test.
2. Every test names the risk it guards. One owning test per behaviour, at one layer. Don't duplicate what upstream or project CI already covers.
3. Budget tests up front: the plan states the test layers and must-cover security cases before work starts.
4. Caps: two review rounds per checkpoint (one for test-only or tooling fixes); after the cap the lead decides fix, accept with a note, or park. Harden test tools only when they actually gave a wrong result.
5. Quote this rule verbatim in every reviewer and test-author prompt. Paraphrase is where drift starts.
6. Lean audit at each mission or slice end: cut untested or non-normal-use machinery, and record any overrun with its reason.
Project charters may tighten or relax this; say so explicitly.

The source posture has no digest line; this recorded line is copied verbatim from the style template:

posture: lean-delivery@1 body:sha256:b80b2dba46e1504ac6ac985259cd10397063614701de8a131603f35ef4bdc2cc block:sha256:0a96fb54ddae735f2b77f55a7b66623cf80746b6a6242690ae01d846de39634e

The project charter (`.kittify/charter/charter.md`) tightens this posture (contracts first under P2, black-box vectors) and does not relax it.

## Objectives & Success Criteria

Done when:

- [ ] Every new and changed vector in K-2..K-10 and K-15 exists, each owning exactly one quickstart risk, with multi-day crossings on inline logical schedules (R-10).
- [ ] The rollback rehearsal reopens the pre-upgrade snapshot with a format-4 reader built in CI from `218db550`, with outstanding work intact (NFR-004).
- [ ] The lid-close outcome (SC-001), every returned command (SC-004) and the per-command end of a hold (SC-005, A-3) have black-box vectors.
- [ ] `vectorgate --logical-time --select all-ci --require-zero-gaps` reports zero harness gaps on slices 1, 4, 4a and 5, and every product failure is a vector carrying a pending marker for a named WP (see Test Strategy).

## Context & Constraints

- Read all mission inputs: `tasks.md`, `plan.md`, `research.md`, `data-model.md`, `contracts/contract-deltas.md`, `quickstart.md` and `spec.md`, including Amendments A-1..A-6.
- The authoritative decomposition is `kitty-specs/seat-lifecycle-resume-01MAD34E/tasks.md`. Keep its subtask boundaries, dependencies and file ownership.
- Precedence when artifacts disagree: A-n, then research.md R-17, then R-16, then R-14, then the rest.
- Use WP01's final schemas, member names and catalogue text as published; read WP01's hand-in for the format-pin decision, the alert subject members and the operator roster projection name.
- **Rulings that touch this WP:** A-1 (past the window: `not_member`, no approval vector), A-2 (`join-resume-slot-taken`, `join-resume-conversation-taken`), A-3 (SC-005 asserted per command: forced cancel withdraws the named delivery; `session remove` ends the session and its claims stall as today), A-4 (`join-resume-away` asserts rotation and an incarnation bump), A-5 (the legacy migration row), A-6 (`session_retired`, `--project`, `fresh_conversation`, binding cleared; revoked base goes to credential recovery).
- **Directive 6:** vectors assert the exact command the bus returns and run it as given; no vector reconstructs a command.
- **Mission C** (`seat-entry-point-01MACZKV`) relies on the resume seam these vectors pin. Do not add vectors for `internal/membership/seat_join.go` or `seat_start.go`, which are mission C's.
- **Out-of-map rule:** stay inside `owned_files`. If an existing test or integration point owned elsewhere must change, make the smallest edit and record a one-line rationale in the commit message and via `spec-kitty agent tasks add-history WP02 --note "<path and reason>"`. Do not silently expand ownership or dependencies.
- **Expected out-of-map edits** (tasks.md WP02), plus files this WP now owns; each is required by an existing gate:
  - `docs/design/slice-1-contracts/contract-tests.md` (WP01): `contract-test validate` fails a vector with no index row and a row naming an unknown vector (`internal/contracttest/validate/index.go:43-72`). Add one row per new vector, with its pending marker.
  - `docs/design/slice-4-contracts/contract-tests.md`, `slice-4a-contracts/contract-tests.md`, `slice-5-contracts/contract-tests.md` (owned by this WP): the same rule per package.
  - `internal/contracttest/gates/testdata/frozen-vector-ids.txt` (WP01): `TestFrozenVectorIDs` fails on a slice-1 id missing from the list (`internal/contracttest/gates/frozen_ids_test.go:85`).
  - `internal/contracttest/gates/testdata/freeze-rows.txt` (WP01): edited vector files named by freeze rows move the pins.
  - `docs/design/slice-1-contracts/schemas/vector.schema.json` (WP01) and `slice-5-contracts/schemas/vector.schema.json` (WP01): the `format_4` selector and snapshot source format 4 (T006).
- gofmt before every push: `gofmt -l .` must print nothing.
- Vector edits move freeze-row pins: run `go test ./internal/contracttest/gates/ -run TestFreezeRows -update-freeze-rows` and commit the pin.
- No bare issue references: write `agent-bus#231`, never `#231`.
- **Logical time (R-10).** A plain `wait` pauses on the wall clock and replays fixture heartbeats; a multi-day `wait` would hit the 6-minute vector timeout (`internal/buildgate/vectorgate/main.go:28`). Cross the 72 h hold and the 7-day window with inline `schedule` steps (`{"inline": true, "at": <time>, "steps": [...]}`, `internal/contracttest/run/harness.go:59-69`). `advance` replays every fixture heartbeat due before the target (`internal/contracttest/run/timing.go:19-49`): a 30-second heartbeat over 72 h is about 8,640 rounds, so stop heartbeats you do not need and refresh the actors you need explicitly. No test-only override of the admin constants (NFR-001).
- **Sweeps.** An inline schedule moves the clock without a sweep. Every assertion against swept storage follows a short `wait`, which ends with `sweepClock` (`timing.go:66-82`, `:254`).

## Branch Strategy

- Planning base: `feat/seat-lifecycle-resume`.
- Merge target: `feat/seat-lifecycle-resume`.
- Execution worktrees are allocated per computed lane from `lanes.json`. Do not choose a branch base or create a competing worktree.
- Completed work returns to the merge target unless the human explicitly redirects it.

```bash
spec-kitty agent action implement WP02 --agent codex --mission seat-lifecycle-resume-01MAD34E
```

## Subtasks & Detailed Guidance

### Subtask T006 – Runner: a format-4 historical secondary executable; snapshot source format 4; future-format fixture 6; migration step array and journal counts (K-2)

**Purpose**

Let vectors run a real format-4 binary for the rollback rehearsal, and move the format fixtures one step (NFR-004; R-16 item 6).

**Steps**

1. CI build, mirroring the format-2 secondary (`.github/workflows/ci.yml:12`, `:112-116`, `:127-134`):
   - add `FORMAT4_PIN: 218db5506eb0c79b94e8ec4179a0628713f6fe15` beside `FORMAT2_PIN`;
   - in each job that runs a package with a `format_4` vector (at least `vectors`, `:98`; `vectors-slice5`, `:487`, if slice 5 uses it), add an `actions/checkout@v5` with `ref: ${{ env.FORMAT4_PIN }}`, `path: format4-source`, `persist-credentials: false`, and a step in `working-directory: format4-source` running `go build -o "$RUNNER_TEMP/agent-bus-format4$EXE" ./cmd/agent-bus` (untagged, like format 2);
   - pass the new flag to those vectorgate calls. Built from the pinned commit in CI; never downloaded.
2. Runner: in `internal/contracttest/run/probe.go` add `format4Selector = "format_4"` beside `format2Selector` (`:15`), a `selectCLI` case (`:17-29`) and a probe that requires observed format 4, generalising `probeFormat2` (`:31-47`) rather than copying it. Add an `Options` field (`run.go:27` area) and a second `sync.OnceValues` probe beside `format2` (`run.go:98-108`, executor field `run.go:355`). Recommended names: `SecondaryFormat4CLI` and flag `--secondary-format4-bin` in `internal/buildgate/vectorgate/main.go:42`.
3. Schema (out-of-map, WP01's file): `vector.schema.json:327-330` `secondary_executable` becomes `enum ["format_2", "format_4"]`; `migration_snapshot_inspect` `format_version` (`:631`) admits 4. Mirror in slice 5's `vector.schema.json` if its vectors use them. `migration.go:194-206` keeps `configure_historical_store` format-2 only unless you need it.
4. Rollback rehearsal. No existing action restores a snapshot over the store, and `server_start` runs only the candidate. Choose the smallest harness addition and record the choice in the vector's index row. Candidates, to verify against the pinned binary first:
   - the format-4 binary's own `agent-bus controller restore --root <R> --snapshot <S>` (the operator's rollback; check that 218db550 accepts it while the live store is format 5), then a format-4 CLI step that opens the store strictly;
   - an optional `secondary_executable` argument on `server_start`, so the format-4 server serves ordinary reads of the outstanding work.
5. Future-format fixture: `vectors/store-reopen.json` `st-newer-format-3` (`:266-268`, raw meta at `:267-268` area, `from_version` at `:350`) moves from 5 to 6; keep the historical id and update its note.
6. Step arrays and journal counts: `vectors/store-migrate.json:61-83` gains `{from: 4, to: 5, name: "format-5"}` with generations; `:113-119` journal count 3 → 4; slice 5 `vectors/migrate-report.json:354-370` gains the pending step. Mirror the other `to_version` and count pins (`git grep -n '"to_version": 4' docs/design`).
7. Update `TestFrozenPendingSnapshot` (`internal/contracttest/run/registry_test.go`) only if a new vector carries a harness-pending reason; zero gaps is the target.

**Files**

- `.github/workflows/ci.yml`, `internal/contracttest/run/**`, `internal/buildgate/vectorgate/**`, `docs/design/slice-1-contracts/vectors/**`, `docs/design/slice-5-contracts/vectors/**`; out-of-map `vector.schema.json`.

**Validation**

- [ ] A `format_4` step against a non-format-4 binary fails the probe with a clear reason.
- [ ] `go test -count=1 ./internal/contracttest/run ./internal/buildgate/vectorgate` passes.
- [ ] CI builds the format-4 reader from `FORMAT4_PIN` and passes it to every gate that needs it.

**Edge cases / notes**

- The format-2 check stays (R-16 item 6): add, never replace.
- The slice-4 job greps exact counts (`ci.yml:405-408`: `passed (84)`, `product failures (0)`); update them for every slice-4 vector you add or flip.

### Subtask T007 – Lapse, return and admission vectors, including `msg-held-read` with a quiet timeout (K-3)

**Purpose**

Pin the lapse to `away`, the return in place for every call kind, and the hold's end (FR-001, FR-003, FR-004, NFR-005; quickstart rows 2-8).

**Steps**

1. Split `lease-expiry.json` `lx-gone`, `lx-retired`, `lx-expired-before-sweep`, `lx-restart-floor`, `lx-restart-floor-live` into lapse → `away` plus a scheduled crossing → `gone` at `held_until`, retirement at `held_until + retirement_seconds`.
2. New vectors in `lease-expiry.json` (names fixed by K-3):
   - `lx-away`: status and roster show `away` with `since` and `held_until`;
   - `lx-away-return-read` (`message read`), `lx-away-return-pure-read` (`wake.self`), `lx-away-return-write`: same session id, same incarnation and credential; presence `idle` on a plain return and `working` when the call supplies it (R-17 #1n);
   - `lx-away-hold-boundary`: a call at exactly `held_until` takes the gone path;
   - `lx-away-restart`: downtime crossing both the hold and retirement; no second away note;
   - `lx-away-business-refusal`: a refused operation still returns the session, and the rejected work does not commit;
   - `lx-away-overdue-pure-read`: a pure read of an overdue stored-live row lapses it first; assert the effective retirement timestamp (R-17 #1n).
3. Extend `messaging.json` `msg-held-read` (`:5228`; expired-command assertion `:5347-5363`): a held read crossing a lapse ends empty without returning the session, both after a notification and **on a quiet timeout** (round-3 fix 1). An independent reader (the lead's `session status`) confirms the caller is still `away` until its next external request. Update its command to `agent-bus session join --conversation <C>` (K-10).
4. Reclassify per K-15: `store.json` `st-request-expiry` (`:3732-3734`, schedule past the hold and sweep before the assertion), `cli.json` `cli-lost-begin` (`:4396-4447`) and `governance-republish.json` `gov-republish` (`:1122-1168`) by the state each assertion needs.

**Files**

- `docs/design/slice-1-contracts/vectors/lease-expiry.json`, `messaging.json`, `store.json`, `cli.json`, `governance-republish.json`; out-of-map `contract-tests.md` rows.

**Validation**

- [ ] Each return vector asserts the unchanged id, incarnation and credential.
- [ ] `msg-held-read` has a quiet-timeout case with an independent reader.
- [ ] Every multi-day crossing is an inline schedule followed by a sweep.

**Edge cases / notes**

- The return survives a business refusal: assert both the returned state and the absence of the refused write.
- Keep each vector minimal; one risk per vector (quickstart.md).

### Subtask T008 – Work, alarm and forced-cancel vectors (K-4, K-9)

**Purpose**

Pin that nothing stalls or alarms while away, today's effects at `held_until`, and the lead's forced cancel (FR-001, FR-004, FR-010; SC-001, SC-005).

**Steps**

1. New `work-away-no-alarm` (`work-stall.json`): one leased and one pending item; no `delivery_stalled`, `assignee_gone`, `inactive` or `not_begun` alarm before `held_until`; both gone-path alarms after it, in the same fixture (the FR-002/FR-004 positive control).
2. Change `work-stall.json` `work-assignee-gone` and `work-not-begun-return`, and `work.json` `work-stalled-resume`, `work-successor-lead`, `work-lead-rejoin-alert`, `work-stalled-alert-lead-unpublished` (and the K-15 `work.json` vectors `work-stalled-finish` `:3265`, `work-reconcile-destination` `:5333`, `work-reconcile` `:5928`, `work-destination-no-dedup` `:9781`): schedule past the hold where a stall is asserted; keep a pre-hold check that the claim is still leased. Review `work-read-facts.json` and `work-related.json` for the same.
3. Return re-arm: after a return, the `inactive` and `not_begun` clocks restart from the return time with a new episode; assert in the vector that owns the return re-arm (R-16 item 4).
4. New `work-force-cancel-away` (`work-cancel.json`): a still-leased delivery and an overdue, unswept target; the forced cancel withdraws the delivery and the target's lease is unchanged (R-17 #2n). The result matches a gone holder's (A-3).
5. A roster vector (quickstart row 21, K-16): one seated away candidate is excluded with `lease_expired` and its `away` detail for the lead; the operator CLI with one away and one live peer shows the away-only projection (round-3 fix 2); a direct assignment to an overdue stored-live target is refused as an excluded candidate.

**Files**

- `docs/design/slice-1-contracts/vectors/work-stall.json`, `work.json`, `work-cancel.json`, `work-read-facts.json`, `work-related.json`, `roster.json`.

**Validation**

- [ ] `work-away-no-alarm` shows no alarm before and both alarms after `held_until`.
- [ ] `work-force-cancel-away` asserts the target lease unchanged.
- [ ] The operator roster runs through the CLI.

**Edge cases / notes**

- The lead's request never counts as the target's return (R-16 item 3).

### Subtask T009 – Away-note and commitment vectors (K-5, K-6)

**Purpose**

Pin one note per episode and the commitment pause (FR-002, FR-008; SC-001).

**Steps**

1. K-5 vectors (names are yours; recommended prefix `alert-session-away-`). The inspection command runs from a lead-only profile:
   - one note per episode, past-tense text from the alert-rule table, and the rendered command `agent-bus session status --project <P> --conversation <lead's C> --session <S> --include-departed`, run as given;
   - no live lead: retained, then published on lead arrival after the worker already returned;
   - the lead's own away note is published when it returns;
   - no second note after a restart.
2. New `commitment-away` (`commitments.json` or `commitment-ladder.json`): away pauses with source `away`; return clears; an operator pause set during away survives return; a commitment created while its owner is away starts paused; at 72 h `away_hold` applies before `commitment_abandoned` at the same instant.
3. Reclassify `commitment-ladder.json` (`:1328-1341`): now paused with source `away`; schedule past the hold for the owner-unreachable half. Check `commitment-end.json`.

**Files**

- `docs/design/slice-1-contracts/vectors/commitments.json`, `commitment-ladder.json`, `commitment-end.json`, `lead-absent.json` (if the note vectors live there).

**Validation**

- [ ] Each K-5 case is one vector or one clearly separated step group.
- [ ] The note's command runs from a lead-only profile.
- [ ] The tie at 72 h is asserted.

**Edge cases / notes**

- Lead absence opens once at the lapse and is not reopened at `held_until` (IC-03).

### Subtask T010 – Resume, retirement and authority-rejection vectors (K-7, K-8, K-10)

**Purpose**

Pin the widened continuity join and every refusal on the way back, including the security negatives (FR-005, FR-006, FR-007, FR-013; P11).

**Steps**

1. `join.json` new vectors (names fixed by K-7):
   - `join-resume-away`: rotates and bumps (A-4); the away holder keeps its conversation (R-17 #3); a later call with the bearer from before the rotation is refused (analyze F15);
   - `join-resume-gone-cli`: the exact printed command, run from an ordinary saved profile **in a different directory**;
   - `join-resume-retired-window`: the stalled claim and pending assignment survive retirement and resume; the claim continues through `work begin` with evidence;
   - `join-resume-retired-past-window`: `not_member`, `data.reason = "session_retired"`, `--project` in the command, the binding cleared, the printed command enrols fresh. Exercise **both a direct join and a heartbeat-first start**, and show only the matching binding is cleared: a newer binding survives a delayed reply (`internal/cli/bearers.go:166`; round-3 fix 5);
   - `join-resume-slot-taken`;
   - `join-resume-conversation-taken`: the holder is **in another role** and the old role is free; assert `session_retired`, `--project` and `fresh_conversation` (round-3 fix 3);
   - `join-resume-wrong-session`: an otherwise eligible caller;
   - `join-resume-revoked-base`: the **still-resolvable session bearer** after real base revocation leads to credential recovery (R-17 #3n).
2. `join-resume-after-removal` (K-8): assert the removal effect, read back `retirement.cause` `rule → deliberate`, then the refusal. Change `session.json` `ses-remove` (add the away variant) and `cli.json` `cli-remove-confirm`, `cli-remove-unknown-effect` (removal readback shows the cause; CLI reconciliation checks it).
3. Reclassify: `join.json` `join-pinned-read-continuity`; `http-common.json` `hc-bearer-kind-gone`; `join-workspace.json` `join-workspace-rejoin-digest-recheck` (`:2378`, check only); `cli-recovery.json` `rec-attach-rotation-lost` (`:579-608`: seed the session gone so a join happens). `rec-rejoin-rotation-lost` stays the owner of the lost reply; stale epoch stays in `internal/identity/issuer_test.go:190`.
4. K-10 commands: `messaging.json` `msg-expired`; slice 4a `wake-status.json` `wake-status-expired`, `wake-self-expired`; slice 4 `seat-pipeline.json` `seat-status-session-expired`: next step `agent-bus session join --conversation <C>`.

**Files**

- `docs/design/slice-1-contracts/vectors/join.json`, `session.json`, `cli.json`, `http-common.json`, `join-workspace.json`, `cli-recovery.json`, `messaging.json`; slice 4a `wake-status.json`; slice 4 `seat-pipeline.json`.

**Validation**

- [ ] Every rejection vector proves the old authority gains nothing.
- [ ] Each returned command is run as given by a later step.
- [ ] Only the matching binding is cleared.

**Edge cases / notes**

- A revoked base is credential recovery, never `session_retired` (A-6).

### Subtask T011 – Migration vectors, including the A-5 legacy row; reclassify existing vectors (K-2, K-15)

**Purpose**

Pin the 4 → 5 migration, its rollback and the remaining reclassifications (NFR-004; A-5).

**Steps**

1. `store-migrate.json` new format-5 vector: migrate → strict reopen → roster → snapshot; every row maps per data-model.md "Migration 4 → 5"; the snapshot manifest says source format 4.
2. The fixture includes a format-4 `retired` row with a **recent rule retirement and a valid deadline** (`last_change {by: "rule", name: "retirement"}`), and asserts `retirement.cause = "deliberate"` after migration (A-5, R-17 #5n).
3. The rollback rehearsal (T006 step 4): the pre-upgrade snapshot reopens with the format-4 reader, outstanding work intact.
4. Negative: the format-4 binary refuses the format-5 store with `migration_required`.
5. K-15 rows not covered above: `program.json` `program-standing-gone` (`:857`, `:898`); slice 4 `seat-ready.json` `sr-release-uncertain` (`:1305`); slice 5 `retention.json` `ret-protected` (`:1566`, list in the WP hand-in the receipts a resumed session may have lost); slice 5 `status.json`, `snapshot.json`, `compact.json`, `restore.json` (K-12 `away` counter; restore retires away sessions as it does live ones).
6. Run every vector named in research.md R-11 and record any additional move in the hand-in.

**Files**

- `docs/design/slice-1-contracts/vectors/store-migrate.json`, `store-reopen.json`, `program.json`; slice 4 `seat-ready.json`; slice 5 `retention.json`, `status.json`, `snapshot.json`, `compact.json`, `restore.json`, `migrate-report.json`.

**Validation**

- [ ] The A-5 row is asserted `deliberate`.
- [ ] The rollback proves outstanding work intact under the format-4 reader.
- [ ] Each reclassified vector's assertion matches the state it needs.

**Edge cases / notes**

- A format-4 store cannot be produced by rewriting a candidate store's meta: candidate session rows carry format-5 members. Produce it with the format-4 binary or with format-4-shaped raw writes.

## Test Strategy

- Red-first: every new or changed vector is written against today's behaviour first; record which ones fail and why.
- **Pending markers (mission A's WP01 mechanism, commit 3f6a82e6).** A vector a later WP makes pass ends its "What the test asserts" cell in `contract-tests.md` with "Expected red until WPnn." Name each owner when two WPs share it ("Expected red until WP04 (admission) and WP06 (note)."). The marker is documentation only: neither `internal/contracttest/run` nor vectorgate reads it, so a marked vector stays CI-selected and appears under "product failures". The owning WP deletes the sentence when its vector passes (an out-of-map edit to `contract-tests.md`, recorded). Harness-pending reasons (`internal/contracttest/run/preflight.go:22-120`, pinned by `TestFrozenPendingSnapshot`) are a different mechanism; with `--require-zero-gaps` they fail the gate and are not used for this.
- Expected owners (adjust only with a recorded reason): WP03 for the K-2 migration vectors, `st-newer-format-3` and the `away` counters; WP04 for K-3, the K-15 lapse reclassifications and the removal readback; WP05 for K-4, `work-force-cancel-away`, the roster vector and `program-standing-gone`; WP06 for K-5; WP07 for `commitment-away` and `commitment-ladder.json`; WP08 for K-7, `join-resume-after-removal` and the CLI removal vectors; WP09 for the K-10 command text.
- This WP makes no behaviour vector pass on its own. tasks.md's "passes with the pending markers" means: zero harness gaps, and every product failure is a marked vector.
- Vectorgate, per package (slice-1 shown):

```bash
go build -tags contractclock -o "$TMPDIR/agent-bus" ./cmd/agent-bus
go run ./internal/buildgate/vectorgate --logical-time --bin "$TMPDIR/agent-bus" --secondary-bin "$TMPDIR/agent-bus-format2" --select all-ci --require-zero-gaps docs/design/slice-1-contracts
```

  Add the format-4 flag from T006 where a package uses it. Repeat for `slice-4-contracts`, `slice-4a-contracts` and `slice-5-contracts`.
- Targeted: `go run ./cmd/contract-test validate` on each changed package; `go test -count=1 ./internal/contracttest/... ./internal/buildgate/vectorgate`; then one untagged `go test ./...`.

## Definition of Done

- [ ] Every listed subtask is complete and the Done when checks are backed by evidence.
- [ ] Every new vector has one index row with its marker; every marked vector names its owner WP.
- [ ] Zero harness gaps on every package; the product-failure list equals the marked list (attach it to the hand-in).
- [ ] CI builds the format-4 reader from `FORMAT4_PIN`; slice-4 count greps updated.
- [ ] No unrelated refactor, new module or unrecorded out-of-map edit.
- [ ] `gofmt -l .` prints nothing; freeze-row and frozen-id pins committed.
- [ ] Hand-in records checks run, the marked IDs by owner, limitations and the exact review subject.

## Risks

- This is the largest JSON surface: keep each vector minimal and one risk per vector.
- Every assertion against swept storage runs a sweep after its schedule; a missing sweep gives a false pass or a flaky fail.
- The 218db550 format-4 reader is built in CI from that pinned commit and never downloaded.
- Long logical crossings replay fixture heartbeats; unbounded heartbeats time out the vector.
- Triage findings as likely, plausible or rare under the posture.

## Reviewer Guidance

Reviewer: Fable 5.2 at the lead's assigned effort, or Opus 5.5 if Fable is unavailable. Never the implementing model (Codex `gpt-6.2-astra`). The review record names the reviewing model and its effort.

- Check the requirement evidence and exact owned-file boundary against tasks.md, and that each out-of-map edit is recorded.
- **Round-3 fix 1 (R-17 #1):** a quiet held poll's timeout snapshot used first-admission rules. Check `msg-held-read` has the **quiet-timeout case** and an independent reader asserts the caller stays away until its next external request.
- **Round-3 fix 3 (R-17 #3):** conversation ownership spans `(agent, conversation)` across scopes. Check `join-resume-conversation-taken` puts **the conversation holder in another role** with the old role free, and `join-resume-away` asserts the away holder keeps its conversation.
- **Round-3 fix 5 (R-17 #5):** a direct `session join` could swallow the refusal and retransmit with the base bearer. Check `join-resume-retired-past-window` exercises **the direct-join and heartbeat-first cases**, and only the matching binding is cleared.
- Round-3 note sharpenings (R-17):
  - the **revoked base** case presents the **still-resolvable session bearer** after real revocation (#3n);
  - **the removal readback** shows `rule → deliberate` before the resume attempt (#3n);
  - **the force-cancel overdue target**: a still-leased delivery, an overdue unswept target, the target's lease unchanged (#2n);
  - **the A-5 legacy row**: a recent rule retirement with a valid deadline migrates to `deliberate` (#5n);
  - the rerun on any due transition: `lx-away-overdue-pure-read` asserts the effective retirement timestamp (#1n).
- Check no multi-day `wait`, and a sweep after every schedule that precedes a stored-state assertion.
- Apply the two-round cap (one round if the fix is test-only).

Delivery posture for this reviewer brief (quoted verbatim, rule 5):

**Lean delivery (Kent, 2026-12-05).** Working code first; real use shows which edge cases matter. Reviews look for real design misses, not licence to engineer for rare or theoretical cases.
1. Triage every finding as likely, plausible or rare. Fix likely ones, and any that could lose or corrupt data, leak a secret or weaken security. Fold plausible ones only when cheap (wording or one test). Rare ones get one line in known limitations or one follow-up issue: no defence, no test.
2. Every test names the risk it guards. One owning test per behaviour, at one layer. Don't duplicate what upstream or project CI already covers.
3. Budget tests up front: the plan states the test layers and must-cover security cases before work starts.
4. Caps: two review rounds per checkpoint (one for test-only or tooling fixes); after the cap the lead decides fix, accept with a note, or park. Harden test tools only when they actually gave a wrong result.
5. Quote this rule verbatim in every reviewer and test-author prompt. Paraphrase is where drift starts.
6. Lean audit at each mission or slice end: cut untested or non-normal-use machinery, and record any overrun with its reason.
Project charters may tighten or relax this; say so explicitly.

posture: lean-delivery@1 body:sha256:b80b2dba46e1504ac6ac985259cd10397063614701de8a131603f35ef4bdc2cc block:sha256:0a96fb54ddae735f2b77f55a7b66623cf80746b6a6242690ae01d846de39634e

The project charter (`.kittify/charter/charter.md`) tightens this posture (contracts first under P2, black-box vectors) and does not relax it.
