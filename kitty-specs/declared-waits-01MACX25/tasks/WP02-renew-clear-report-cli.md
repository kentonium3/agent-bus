---
work_package_id: WP02
title: Renew, clear, event report, automatic meet and fail, and the CLI (IC-02)
dependencies:
- WP01
requirement_refs:
- FR-004
- FR-005
- FR-006
- FR-007
- FR-010
- NFR-001
- NFR-003
- NFR-004
- C-002
- C-003
- C-004
- SC-003
- SC-004
planning_base_branch: feat/waits
merge_target_branch: feat/waits
branch_strategy: Planning artifacts for this mission were generated on feat/waits. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/waits unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-declared-waits-01MACX25
base_commit: 42d418e96be6540ecf2a1586698c76deaaf48b89
created_at: '2026-12-21T20:40:19.170744+00:00'
subtasks:
- T007
- T008
- T009
- T010
- T011
- T012
- T013
phase: Phase 2 - Ending waits and the CLI
agent: codex
history:
- at: '2026-12-21T00:00:00Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: internal/manager/lifecycle.go
create_intent:
- docs/design/slice-1-contracts/schemas/http/wait.renew.request.schema.json
- docs/design/slice-1-contracts/schemas/http/wait.renew.response.schema.json
- docs/design/slice-1-contracts/schemas/http/wait.clear.request.schema.json
- docs/design/slice-1-contracts/schemas/http/wait.clear.response.schema.json
- docs/design/slice-1-contracts/schemas/http/event.report.request.schema.json
- docs/design/slice-1-contracts/schemas/http/event.report.response.schema.json
- docs/design/slice-1-contracts/schemas/cli/wait.declare.response.schema.json
- docs/design/slice-1-contracts/schemas/cli/wait.renew.response.schema.json
- docs/design/slice-1-contracts/schemas/cli/wait.clear.response.schema.json
- docs/design/slice-1-contracts/schemas/cli/wait.list.response.schema.json
- docs/design/slice-1-contracts/schemas/cli/event.report.response.schema.json
- docs/design/slice-1-contracts/vectors/wait-end.json
execution_mode: code_change
model: ''
owned_files:
- internal/manager/lifecycle.go
- internal/messaging/work.go
- internal/cli/commands.go
- internal/cli/commands_test.go
- internal/cli/help.go
- internal/cli/shapes.go
- internal/cli/grammar.go
- docs/design/slice-1-contracts/schemas/http/wait.renew.request.schema.json
- docs/design/slice-1-contracts/schemas/http/wait.renew.response.schema.json
- docs/design/slice-1-contracts/schemas/http/wait.clear.request.schema.json
- docs/design/slice-1-contracts/schemas/http/wait.clear.response.schema.json
- docs/design/slice-1-contracts/schemas/http/event.report.request.schema.json
- docs/design/slice-1-contracts/schemas/http/event.report.response.schema.json
- docs/design/slice-1-contracts/schemas/cli/wait.declare.response.schema.json
- docs/design/slice-1-contracts/schemas/cli/wait.renew.response.schema.json
- docs/design/slice-1-contracts/schemas/cli/wait.clear.response.schema.json
- docs/design/slice-1-contracts/schemas/cli/wait.list.response.schema.json
- docs/design/slice-1-contracts/schemas/cli/event.report.response.schema.json
- docs/design/slice-1-contracts/vectors/wait-end.json
- docs/design/slice-1-contracts/vectors/cli.json
role: implementer
---
# Work Package Prompt: WP02 - Renew, clear, event report, automatic meet and fail, and the CLI (IC-02)

## Do This First: Load Agent Profile

Use the `spk-charter-profile-load` skill (in Codex, `$spk-charter-profile-load`) to load the agent profile specified in the frontmatter, and behave according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `codex`

---

## Review Feedback

*[If this WP was returned from review, the reviewer feedback reference appears in the status event log (`spec-kitty agent tasks status`). Address every item.]*

---

## Objectives & Success Criteria

Every way a wait ends without the sweeper, plus the CLI for all five ops:

- `wait.renew`: one non-operator renewal per subject and awaited event, counted as a **sum** over every wait with the same `{project, subject, awaited.kind, awaited.ref}` (fold 2). Past the limit, or past the cap, only the operator extends (FR-010, SC-004);
- `wait.clear` by the declarer, the owner or holder, the lead (commitment subject) or the operator. The operator's `decision_ref` on a kind-`operator` wait marks it **met** (FR-006, FR-007);
- `event.report`: any project member reports an external ref, and it meets every open `external` wait in the **reporter's** project whose ref is **byte-for-byte equal** (FR-004, SC-003, C-003, C-004);
- automatic meeting and failure in the transaction that causes them (FR-005, data-model invariant 1): keep meets and withdraw fails waits awaiting that commitment; request completion meets, and failure or cancellation fails, waits awaiting that request; the subject's own waits are cleared (no alert) when the subject ends;
- CLI rows, shapes and help for `wait declare|renew|clear|list` and `event report`.

This WP changes wait **state** only. The hold-end effects (a commitment's clock and quiet entry, a request's `inactive` re-arm or alert, and "owner and lead told once" on failure) are added by WP03 and WP04 at the single `endWait` helper this WP introduces.

Done when `wait-end` and `wait-cli` pass, the route table grows by three, and every existing suite is green.

Requirement refs: FR-004, FR-005, FR-006, FR-007, FR-010, NFR-001, NFR-003, NFR-004, C-002, C-003, C-004, SC-003, SC-004.

## Context

- **Ordering (C-008):** implementation starts only after PR #243 and mission A are on `main` and `feat/waits` has merged `main`. Re-check every `file:line` below against the then-current code; the survey was on `feat/commitments` at 20b91b0.
- **Caps (agent-bus#252 ruling, 2026-12-21):** the renewal limit is WP01's constant `waitRenewals` (1); the caps are `waitMaxSeconds` and `waitOperatorMaxSeconds`. No policy read.
- Plan IC-02; research R-04 (exact matching, a new manager op rather than `observation.report`), **fold 2** (summed budget, inheritance dropped) and **fold 7**. Data model: the `awaited` table (met and failed), the state machine, invariant 1, "Request hold-end". Surfaces: the renew, clear and report rows, the refusals, and the CLI lines.
- Code map at 20b91b0 (confirm before editing):
  - `internal/manager/lifecycle.go`: `end()` (`:94`, the shared keep/withdraw writer), `keepCommitment` (`:125`), `withdrawCommitment` (`:158`), and their replay hooks;
  - `internal/messaging/work.go:393` `closeWork(tx, o, d)`, reached from finish (`work.go:365`, `o.State = request.Outcome`, one of `completed|failed|cancelled`) and from cancel (`cancel.go:88`, `o.State = "cancelled"`);
  - `internal/cli/commands.go` (the `define(...)` rows; the commitment rows WP03 of part 1 added are the model), `internal/cli/grammar.go` (the only nesting rule is the `relates_to.` prefix, near `:247`), `internal/cli/shapes.go` `loadResultShapes`, `internal/cli/help.go`, and `internal/cli/commands_test.go` (one option-list row per op);
  - WP01's `waits.go`: `authorizeDeclare`, the record, `Held`, and the `Closed` placeholder.

## Branch Strategy

- **Planning base branch**: feat/waits
- **Merge target branch**: feat/waits
- Execution worktrees are allocated per computed lane from `lanes.json` (written by `finalize-tasks`). Do not create branches or worktrees yourself.
- **Implementer effort**: Codex gpt-6.2-astra at high.

## Subtasks & Detailed Guidance

### Subtask T007 - Contracts first: HTTP and CLI schemas, rows, counts, the renewal-limit code

**Steps.**
1. **The renewal-limit code.** **Ruled 2026-12-21 by the orchestrator (lean: no new catalogue code):** use the existing `forbidden` code with `data.reason: renewal_limit`, and `next_step.command` naming the operator's `agent-bus wait renew --wait <id> ...` (it carries a wait id, so it fits the 300-character cap). Keep the catalogue's frozen `forbidden` `message` and `next_step.text`; the envelope pins both, so no custom message (analysis N3, 2026-12-21). Do not add `limit_reached`. Surfaces' `limit_reached` is superseded (surfaces.md, dated note).

2. HTTP schemas (new), copying WP01's declare files:
   - `wait.renew.request` `{schema_version, project, id (wait_id), deadline}`; response `ok` -> `{wait: wait_view}`;
   - `wait.clear.request` `{schema_version, project, id, reason? (1-512), decision_ref? (1-512)}`; response `ok` -> `{wait}`;
   - `event.report.request` `{schema_version, project, ref (1-512)}`; response `ok` -> `{ref, met: [wait_id]}` (possibly empty). `next_step` is null on every `ok` (envelope rule; the earlier renew-`ok` command is withdrawn 2026-12-21). The `forbidden`/`renewal_limit` refusal's `next_step` names the operator's `wait renew`. A report that meets nothing returns `met: []`, so the agent sees the exact match result rather than inferring it (Directive 6, 2026-12-21).
   - No op refuses `acknowledgement_required` (D97); a successful call by a stale session carries the `acknowledgement_stale` warning (D99) (lead ruling 2026-12-21: waits and commitments follow D97/D99).
   - Refusals per op, exactly what it can return: renew and clear list `not_found`, `forbidden`, `state_conflict`, `request_invalid`, `retry_key_reused`, with `forbidden` carrying `reason: renewal_limit` on renew. Report lists `not_found` (a `project` other than the caller's, T009) (analysis re-check, 2026-12-21), `request_invalid`, `retry_key_reused` (a ref that matches nothing is `ok` with `met: []`, P6).
3. CLI response schemas (new) `schemas/cli/wait.{declare,renew,clear,list}.response.schema.json` and `schemas/cli/event.report.response.schema.json`, copying `cli/commitment.*.response`.
4. Slice-1 `surfaces.md`: three Transport rows (`POST`, 200, keyed) and the five CLI rows from surfaces, plus one help sentence: "the bus never polls an outside system; a wait never changes work". `validate_test.go`: transport rows +3; `routes_test.go`: +3 (62 -> 65 if WP01 left 62).
5. Slice-5 `last_change.name` (both `controller.status.response` schemas) and the log-line `operation` enum gain `wait.renew`, `wait.clear` and `event.report`.
6. D-W clause: "2026-12-2x, declared-waits WP02: wait.renew, wait.clear, event.report, CLI rows for five commands". Regenerate pins.

### Subtask T008 - `wait.renew` and `wait.clear`, through one `endWait`

**Steps.**
1. One authority function `authorizeWaitChange(c, request) (waitRecord, actor, error)` used by renew, clear, and both replays:
   - session: membership only, the same non-gating check WP01 uses for declare (a stale acknowledgement only warns, D97/D99; never part 1's `member` helper, which still gates until WP06) (analysis fix, 2026-12-21); the wait is looked up under the caller's project (`not_found` otherwise, must-cover 1); permitted when the caller is the **declarer** (its seat equals `declared_by.seat`; with no recorded seat there is no declarer match, see tasks.md "Calls made"), the commitment's **owner** (the `authorizeKeep` test), the request's **holder** (`Requests.Holder(tx, request, session)` returns this wait's delivery, leased), or the **current lead** (commitment subjects only); otherwise `forbidden`;
   - operator: `operatorProject` and `asOperator`;
   - a wait that is not `open` -> `state_conflict`.
2. `wait.renew`: the new deadline must be after now.
   - **Session:** the deadline is at most `now + waitMaxSeconds` (`waitOperatorMaxSeconds` for kind `operator`), else `request_invalid` `/deadline` `deadline_too_far`. **Budget (fold 2):** in the same transaction, sum `renewals` over every wait in **any** state with the same `{project, subject, awaited.kind, awaited.ref}`. If the sum is `>= waitRenewals`, refuse with the ruled renewal-limit refusal and a `command` naming `agent-bus wait renew` by the operator (US3 scenario 2). Otherwise move the deadline and set `renewals++`.
   - **Operator:** no cap and no budget; the deadline moves and `renewals` is unchanged (operator extensions do not count). `last_change.actor` is `"operator"` (US3 scenario 5, "recorded as the operator's").
3. `wait.clear`: `decision_ref` is operator-only (a session gets `forbidden`, must-cover 2) and allowed only on kind `operator` (another kind gets `request_invalid` `/decision_ref`). With it, the wait is `met`, with `end.decision_ref`. Without it, `cleared`, with `end.reason` if given. `end.by` is the session's seat or role slug, or `"operator"`.
4. Introduce `endWait(tx, w *waitRecord, state string, end waitEnd) error` in `waits.go`. It is **the only** code that moves a wait out of `open` (renew does not). In this WP it writes the record. WP03 adds the commitment hold-end effect and WP04 the delivery one **inside** `endWait`, so every caller (clear, report, keep, withdraw, close, expiry) gets them. Leave a one-line comment naming both WPs; do not stub their behaviour.
5. Both ops: `POST`, `writePolicy`, `OK: 200`, keyed; each `Replay` re-runs `authorizeWaitChange` (NFR-003).

### Subtask T009 - `event.report`

**Steps.**
1. `POST`, **session only** (surfaces), `writePolicy`, keyed. Membership via WP01's non-gating check; `project` must be the caller's (`not_found` otherwise). A member that has left is refused (`not_member`); a stale acknowledgement only warns (D97/D99) (analysis fix, 2026-12-21).
2. Scan the caller's project's open waits; meet each one with `awaited.kind == "external"` and `awaited.ref == ref`, compared as **bytes** (`==` on the stored string; no `strings.HasPrefix`, `EqualFold` or trimming; C-003, lead 2026-12-21). Each goes through `endWait(met)` with `end.event_ref = ref` and `end.by` the reporter's slug, so a false report is attributable.
3. Respond `{ref, met: [ids]}`, ordered by `declared_at` then `id`. A repeat matches nothing (already met) and returns `met: []`. A report before a wait exists is not stored (spec: event before wait).
4. Never meet a wait of another project, even with an equal ref (must-cover 1, SC-003). Never call an outside system (C-004).

### Subtask T010 - Automatic meet and fail (keep, withdraw, request close)

**Steps.**
1. `internal/manager/lifecycle.go` `end()`, in the same transaction as the keep or withdraw:
   - waits whose **subject** is this commitment -> `cleared` with `end.by: "rule"` and no alert (spec edge case "kept or withdrawn with a wait open");
   - open waits in this project with `awaited.kind == "commitment"` and `awaited.ref == id` -> `met` on keep, `failed` on withdraw.
   All go through `endWait`.
2. `internal/messaging/work.go` `closeWork`: after the obligation and delivery are saved, call `s.deps.Waits.Closed(tx, o.Request, d.ID, o.State)` (nil-safe like the `Commitments` dep). This reaches both finish and cancel.
3. Fill WP01's `Closed` placeholder in `waits.go`:
   - open waits whose subject is `{request, delivery}` for this delivery -> `cleared`, no alert ("request completed by its holder with a wait still open");
   - open waits in the request's project with `awaited.kind == "obligation"` and `awaited.ref == request` -> `met` when `outcome == "completed"`, `failed` for `failed` or `cancelled`.
   For a request with several assignees, each obligation's close is reported. The first `completed` meets, and a later close finds nothing open (a lean note in tasks.md).
4. C-002: none of this assigns, cancels or transitions any obligation or delivery. It reacts to the transition that already happened.

### Subtask T011 - CLI rows, shapes and help [P]

**Steps.**
1. `internal/cli/commands.go`, one `define(...)` per surfaces CLI line:
   - `wait declare --conversation C (--commitment cm-... | --request m-...) --on KIND --ref R --reason T --deadline RFC3339|+DURATION` -> `subject.commitment` or `subject.request`, `awaited.kind`, `awaited.ref`. Extend the nesting rule in `grammar.go` for the `subject.` and `awaited.` prefixes the same way `relates_to.` works, and keep `relates_to` mapping unchanged (the `msg-work-related` vector is the ratchet);
   - `wait renew --conversation C --wait wt-... --deadline ...` (`--wait` -> `id`), operator form with `--project`;
   - `wait clear --conversation C --wait wt-... [--reason T]`; operator form `[--decision-ref D]`;
   - `wait list --conversation C [--state open|all] [--kind KIND]`; operator form with `--project` optional;
   - `event report --conversation C --ref R` (here `--ref` maps to the top-level `ref`).
2. `+DURATION` (for example `+2h`, `+90m`) resolves to an absolute RFC3339 deadline in the CLI. **Check first** how the CLI obtains "now" under the contract clock (`-tags contractclock`, `--logical-time`). If it reads the wall clock while the server reads logical time, a vector's `+2h` lands wrong. Use the same clock source the CLI already uses for other time arguments. If none exists, stop and report rather than inventing one.
3. `shapes.go` `loadResultShapes`: the five ops. `commands_test.go`: one option-list row per op, each with a risk comment.
4. `help.go`: one sentence per command. State that refs are matched exactly, that the bus never polls, and that only the operator extends past the limits.

### Subtask T012 - Owning vectors `wait-end` and `wait-cli`

**`wait-end`** (new `vectors/wait-end.json`, HTTP, `setup: "team"`). Steps, each naming its risk:
1. Setup: commitment C1 owned by the worker; the worker declares wait A on C1, kind `external`, ref `pr:x#1`.
2. The worker renews A within the cap -> `renewals: 1`, deadline moved (US3 scenario 1).
3. The worker renews A again -> the renewal-limit refusal, with a `command` naming the operator (SC-004).
4. **A/B/C interleaving (fold 2):** the worker clears A; declares B on the same subject, kind and ref -> renewing B is refused (sum already 1). While B is open, it declares C on the same subject and event -> renewing C is refused (no bypass through parallel waits). A wait D on C1 with ref `pr:x#2` -> its renewal is accepted (the budget is per event).
5. The operator extends B past the cap -> ok, `renewals` unchanged, `last_change.actor: "operator"` (US3 scenario 5).
6. A session renews a fresh wait to +25 h -> `deadline_too_far`.
7. Clear by each permitted role: the declarer, the owner (of a lead-declared wait), the lead, the operator -> `cleared`. An unrelated worker -> `forbidden`. Clearing a cleared wait -> `state_conflict`.
8. An operator-kind wait: the operator clears with `decision_ref` -> `met`, `end.decision_ref` stored (FR-006, US4 scenario 2). The same with a session bearer -> `forbidden` (must-cover 2). The operator's `decision_ref` on an external wait -> `request_invalid`.
9. **Exact match (must-cover 4):** open waits with refs `pr:x#10` and `pr:x`; report `pr:x#1` -> `met: []`, both still open; report `pr:x` -> meets only the `pr:x` wait; report `pr:x` again -> `met: []`.
10. **Cross-project (must-cover 1, SC-003):** project B has an open wait with ref `pr:x#10`; a project-A member reports `pr:x#10` -> meets only A's. A project-B session renewing or clearing an A wait -> `not_found`.
11. **From WP01's review (Fable 5.2, 2026-12-21), sanctioned shared edits:** add one step to `waits.json` (WP01's vector) where a stale-acknowledged session replays a `wait.declare` with the same retry key and gets the saved `ok` result plus `acknowledgement_stale`. Change the `D-W` comment in `internal/contracttest/gates/frozen_fields_test.go` to `D108`.
11. Keep meets, withdraw fails: wait E on C1 awaits commitment C2 -> keeping C2 makes E `met`; wait F awaits C3 -> withdrawing C3 makes F `failed`; keeping C1 clears C1's own open waits.
12. Request close: an obligation wait awaiting request R1 -> R1 finished `completed` -> `met`; one awaiting R2 -> R2 cancelled -> `failed`; the holder's own subject wait on R3 -> finishing R3 makes it `cleared`.
13. A member with a stale acknowledgement reports -> `ok` with the `acknowledgement_stale` warning (D97/D99) (lead ruling 2026-12-21: waits and commitments follow D97/D99). Renew replayed after the declarer lost authority -> refused (must-cover 3).

**`wait-cli`** (append to `vectors/cli.json`): each of the five commands, in its session and operator forms, parses, maps to its op, and returns its CLI response shape with `--json` and exit 0, including a `+DURATION` deadline.

Index `wait-end.json` in `contract-tests.md`; add `wait-end` and `wait-cli` to `frozen-vector-ids.txt`.

### Subtask T013 - Size gate and validation

Estimates (plan): manager +120-160, messaging +8-12, cli +35-50 (headroom about 158 at 20b91b0). Raise by the measured delta only. Run the full validation list, including the all-ci vector gate for slice-1 (a new vectors file and a changed `cli.json`).

## Sanctioned shared edits

Out of map; record each in the hand-in note:
- `internal/manager/waits.go`, `internal/manager/api.go` (WP01): the three ops, `authorizeWaitChange`, `endWait`, the `Closed` body, and `Ops()`.
- `internal/messaging/api.go` (WP01): only if the nil-safe `Waits` call needs a helper there.
- `docs/design/slice-1-contracts/{freeze.md, surfaces.md, contract-tests.md}`, `internal/contracttest/gates/testdata/{freeze-rows.txt, frozen-vector-ids.txt}`, `internal/buildgate/gates_test.go`, `internal/api/routes_test.go`, `internal/contracttest/validate/validate_test.go`, `internal/api/logops_test.go` (only if `TestRoutedOperationLogSchema` flags a new change site), and the slice-5 `controller.status.response` and `log-line` schemas (WP01): this WP's rows, clause, ids, counts and caps.
- `docs/design/slice-1-contracts/catalogue.json` and the code's mirrors: **only** if the orchestrator rules in T007 step 1 to add a code.

## Rulings made during implementation (2026-12-21)

- **Lead (Directive 6):** the `deadline_too_far` refusal on declare and renew carries `data.latest_deadline`, the computed latest allowed instant (RFC 3339), not the cap length. Vectors capture it and resubmit it (the server clock runs milliseconds ahead of harness stamps, so they never compare it to a harness value).
- **Orchestrator:** `wait declare --request` may omit `subject.delivery`. The server resolves it through `Requests.Holder` (a session's own obligation; for the operator, the single leased open obligation, `state_conflict` if several). The stored wait and the view always carry the resolved delivery. The `wait.declare` request schema makes `delivery` optional.
- **Orchestrator:** `+DURATION` deadlines are resolved in `internal/cli/attempts.go` (sanctioned) before the retry intent is recorded, so a replay keeps the same absolute deadline.

## Definition of Done

- `wait-end` and `wait-cli` pass; `msg-work-related` stays green.
- Every way a wait leaves `open` goes through `endWait`.
- The renewal budget is a summed scan in the transaction; the operator's extensions do not count.
- Exact match only; another project's waits are never met.
- D-W clause, pins, vector ids and index updated; caps raised by measured deltas.

## Risks & Mitigations

- **Uncatalogued refusal code:** stop at T007 step 1 for the ruling.
- **Budget bypass:** the summed scan covers terminal waits and parallel open waits (step 4).
- **Close hook outside the transaction:** called from `closeWork` before it returns, so the transaction is the same (invariant 1).
- **CLI clock mismatch** for `+DURATION`: checked first (T011 step 2).
- **Nesting rule regression** for `relates_to`: `msg-work-related` stays green.

## Review Guidance

Addressed to the reviewer: the strongest available Claude model (Fable 5.2, else Opus 5.5). Codex implemented this WP, so the review is cross-vendor. Verify what is likely in normal use, data loss and security:
- **Directive 6:** no step leaves the agent to infer state, rebuild a rule from prose, or pick a next step the bus could return; refusals carry exact `next_step` commands (never on `ok`, which the envelope forbids; 2026-12-21); the skill text adds no rule the bus already enforces.
- The renewal budget sums every wait with the same subject and event, in any state, inside the transaction; the operator is exempt and uncounted.
- `decision_ref` is operator-only and kind-`operator` only.
- `event.report` matches by exact equality within the reporter's project only.
- Keep and withdraw, and finish and cancel, meet, fail or clear in the same transaction, and nothing assigns or transitions work (C-002).
- Every replay re-runs authority; no bearer material in records or results.
- Lean rule: plausible or rare findings go to notes, not code, unless they could lose data or weaken security.

## Rules that apply to every work package in this mission

- **Ordering (C-008), checked before the first edit:** implementation starts only after PR #243 (commitments, part 1) and mission A are both on `main`, **and** `feat/waits` has merged `main`. If either is missing from `feat/waits`, stop and tell the orchestrator; do not start. Every `file:line` reference in this prompt was surveyed on `feat/commitments` at 20b91b0 (research.md header). Line numbers **will** have moved: re-locate each cited function by name in the then-current code before editing, and if a cited function no longer exists or behaves differently from what this prompt says, stop and report rather than guess.
- **Read first:** `kitty-specs/declared-waits-01MACX25/spec.md`, `plan.md` (Implementation Concern Map, Test budget, WP guidance, Post-plan review), `research.md` (the **"Post-plan review folds" 1-7 at the end override** any earlier decision they contradict: per-wait `spell_start`, summed renewal budget, last-hold rule for deliveries with `work.read.waits` as an array, release clears waits, `commitment_view.waits` `omitempty`, both seams declared in WP01; fold 5 is withdrawn by the #252 ruling below), `data-model.md`, `contracts/surfaces.md` and `quickstart.md`. Kent's 2026-12-20 rulings on agent-bus#114 stand over the background research (C-001). If code and a contract disagree, stop and report; do not silently pick one.
- **Terminology and caps (agent-bus#252; Kent's ruling relayed by the lead, 2026-12-21):** the wait caps (86400 s, 259200 s for an operator wait) and the renewal limit (1) are **admin** settings. They are **not** policy members: they are named Go constants in `internal/manager/waits.go`, commented as admin settings pending the agent-bus#252 admin config file, which this mission does not build. Add no policy member, CLI command or flag, MCP tool or skill text that sets them. FR-010 still holds: the caps are enforced with these code defaults. Post-plan fold 5 (`wait_renewals` as `*int`) no longer applies. Say "operator" only for waits on a human decision (`awaited.kind: operator`), the decision ref, extension past the limits, and pause/resume.
- **Directive 6, deterministic detection, AI interpretation (Kent, 2026-12-21, relayed by the lead; kg-automation FELIX-CONSTITUTION Directive 6):** the bus decides everything checkable mechanically, in Go: deadlines, caps, the renewal budget, exact ref matching, holds and the last-hold rule, expiry, release, eligibility, and the next step after a refusal. An agent calls a command and interprets the result. Every wait refusal carries the exact `next_step` command where one exists, for example the operator's `wait renew` after `renewal_limit`. A successful result carries none (the envelope requires `next_step` null on `ok`; withdrawn 2026-12-21); its `wait_view` holds the id and ref. Skill text never restates a rule the bus enforces. A one-line step needs no new machinery (plan, "Directive 6 split").
- **Language:** Go (`go.mod`: Go 1.27.4). Standard library only. No dependency is added, upgraded or removed.
- **One lane, one chain.** WP01 -> WP02 -> WP03 -> WP04 -> WP05 -> WP06 run in order in a single lane; each builds on the previous one's merged code. Every WP touches the shared contract files, so none can run in parallel.
- **No live host changes.** Never touch a live bus root, port, unit or session. Open no credential, token or account file. Never print the process environment. Tests use temporary directories and the contract fixture only.
- **Sandbox and hand-in (Codex implements, 2026-12-21 to 2026-12-26):** you run sandboxed. Do **not** commit, stage, stash, rebase, push or run any Spec Kitty command (no safe-commit, mark-status or move-task); the orchestrator does all of those. Leave your changes in the lane worktree and end with a **hand-in note** that lists: every changed file (from `git status --porcelain`), each sanctioned or out-of-map edit with its reason, each seam's live entry point, every size-cap change with its measured delta, the validation commands you ran with their results, any evidence this prompt asks you to record, and any check the sandbox blocked (for example socket tests or `strace`), so the orchestrator runs it. The orchestrator writes the commit message from your note.
- **Public-repo hygiene:** fixtures and docs use `bus.example.test`, `<repo>/` and generic names. No machine names, user names or real paths.
- **Secrets and authority (NFR-003):** nothing you add may put a bearer, credential or credential id into a wait record, a view, a result, an alert or a log. Operator actions record the literal `"operator"` in `declared_by`, `end.by` and the record's `last_change.actor` (reuse part 1's `asOperator` helper in `internal/manager/commitments.go`). Every session op checks project membership, then authority, in that order. A stale project acknowledgement never refuses: success carries the D99 `acknowledgement_stale` warning (D97; lead ruling 2026-12-21), and every keyed op's `Replay` hook re-runs the same checks before returning the saved result. A wait, subject or awaited record of another project is `not_found`, never `forbidden`.
- **Waits never act on work (C-002), refs are opaque (C-003), no polling (C-004):** waits only hold, resume, record and alert. They never assign, reassign, cancel or transition an obligation, delivery, seat or session. `awaited.ref`, event refs, decision refs and reasons are stored as given (up to 512 bytes) and compared byte for byte for equality only: no prefix, case-folding, trimming or parsing. Nothing calls GitHub or any outside system; outside events arrive only through `event.report`.
- **One writer (P3):** manager alone writes `manager/waits`. Messaging reaches waits only through `messaging.Waits` (declared in WP01) and manager reaches deliveries only through `manager.Requests` (declared in WP01). The commitment record is still written only by part 1's writers; the hold is derived (R-01).
- **Contract discipline (P2, NFR-001) - contracts first:**
  - For each new or changed surface, write its schema, its refusal codes and its **owning black-box vector before the implementation**, and land them in the same change set as the code. Validator check 7 (`internal/contracttest/validate/coverage.go`) needs an owning vector step for every operation/result pair a response schema lists: list a code only if the op can return it, and drop it rather than add an artificial step.
  - The freeze row for this mission is written **D-W** in every prompt: the next free D-number in `docs/design/slice-1-contracts/freeze.md` at the moment `feat/waits` takes `main` (C-008). **D-W is D108**, allocated by the lead on 2026-12-21. The lead now allocates freeze numbers; D105-D107 and D109-D110 belong to other missions, so never take the "next free" number. If a second row is needed, ask the lead. When `feat/waits` merges `main`, keep D108 **at the end of the table**, even if a higher number is already there. If the freeze-row gate objects to the order, stop and tell the orchestrator (who tells the lead); never renumber (lead, 2026-12-21). WP01 creates the row under that number; every WP appends its schema and vector files and a dated clause ("2026-12-2x, declared-waits WPnn: ...") to it, then regenerates the pins with `go test ./internal/contracttest/gates -run '^TestFreezeRows' -update-freeze-rows`.
  - `internal/contracttest/gates/testdata/frozen-vector-ids.txt` is edited **by hand**: add each new vector ID (`frozen_ids_test.go` fails until it is listed). Index each new vectors file in `docs/design/slice-1-contracts/contract-tests.md` like the existing ones, with the risk sentence, the result codes and the requirement ids.
  - Edit JSON in place: no reserialization churn; unchanged lines stay byte-identical. Use only catalogued result codes (`docs/design/slice-1-contracts/catalogue.json`).
  - Before relying on a new vectors file, check the harness loads and runs it: `go build -tags contractclock -o "$W/agent-bus-cc" ./cmd/agent-bus` then `go run ./cmd/contract-test run --logical-time --cli "$W/agent-bus-cc" --only <id> docs/design/slice-1-contracts`. If it does not load, stop and report.
- **Size gate (Kent, 2026-12-01):** `internal/buildgate/gates_test.go` holds per-component ceilings of non-test `.go` lines. If your change takes a component past its cap, raise that one cap **by exactly the measured delta**, with a one-line reason comment naming this WP (follow the existing `commitments WP05: measured +316 (+316 over prior cap) for ...` style), **in the same change set** as the growth. Lower nothing that did not shrink. The `contract` budget (`internal/contract`, `internal/core` and the embedded contracts package) is **exact**: set it to the measured value whenever you touch `internal/core` or a contract file it embeds. Measure with `go test -count=1 -v -run TestSizeGate ./internal/buildgate`. Survey values at 20b91b0 (re-measure after the merge with `main`): contract 1390 exact, manager 1795/1795, messaging 3671/3671, api 2144/2144, cli 8035 cap, governance 1407 cap, roster 359 cap, status 1737 cap, storage 3424 cap. Manager, messaging and api have no headroom.
- **Lean posture (NFR-004):** one owning check per behaviour, at one layer. The owning checks are black-box vectors (plan, Test budget); Go tests only where no vector reaches (the agent-instruction parse minimum). This mission adds **no new top-level Go `Test` function**; extend existing tables. Every test or vector step names the risk it guards. A rare internal fault gets a clear catalogue refusal or one known-limitation line, unless it threatens data or security (C-006). No speculative machinery: no MCP tools for waits (R-08), no new alert rule (R-05), no `manager/episodes`, no program floors on caps, no CI watcher (plan, "Not in this mission").
- **Integration check:** every new function, interface and seam must be called from a live entry point: an op returned by `Ops()`, the sweeper's rule sources, a hook or setter wired in `internal/api/wire.go`, or a CLI row. Name the entry point for each new seam in your hand-in note. Code reachable only from tests is a review rejection. The one sanctioned exception is WP01's seam placeholders (WP01 T004), each filled by the WP it names.
- **Validation before handing in:**
  - `gofmt -l .` is empty;
  - `go build ./... && go vet ./...` and `go test -count=1 ./...` (socket tests run in this environment);
  - `GOOS=windows go vet ./...` and `GOOS=darwin go vet ./...`;
  - `go test -count=1 -tags contractclock ./...` for packages with clock-tagged tests you touched;
  - `go run ./cmd/contract-test validate docs/design/slice-1-contracts` (and `docs/design/slice-4-contracts`, `docs/design/slice-4a-contracts`, `docs/design/slice-5-contracts` when you touched them);
  - **whenever a store shape, a frozen shape or a vector changes**, the all-ci vector gate, which mirrors CI (`.github/workflows/ci.yml`, the slice-1 vectorgate step near `:144`). `vectorgate` takes exactly one contracts directory, so run it once per directory:

    ```bash
    W=$(mktemp -d)
    go build -tags contractclock -o "$W/agent-bus-cc" ./cmd/agent-bus
    mkdir "$W/format2-src"
    git archive "$(sed -n 's/^  FORMAT2_PIN: //p' .github/workflows/ci.yml)" | tar -x -C "$W/format2-src"
    (cd "$W/format2-src" && go build -o "$W/agent-bus-format2" ./cmd/agent-bus)
    for dir in docs/design/slice-1-contracts docs/design/slice-4a-contracts docs/design/slice-5-contracts; do
      go run ./internal/buildgate/vectorgate --logical-time --bin "$W/agent-bus-cc" \
        --secondary-bin "$W/agent-bus-format2" --select all-ci --require-zero-gaps "$dir" || break
    done
    ```

    Every run must report `product failures (0)` and `harness gaps (0)`. Remove `$W` afterwards. Bound every wait or poll you add to a script; stop any process you started by its PID.
- **Out-of-map edits:** stay inside `owned_files` plus the "Sanctioned shared edits" listed in this prompt. Anything else needs a one-line rationale in the hand-in note.

## Delivery posture (quoted verbatim; you write tests in this WP, so it applies to you)

**Lean delivery (Kent, 2026-12-05).** Working code first; real use shows which edge cases matter. Reviews look for real design misses, not licence to engineer for rare or theoretical cases.
1. Triage every finding as likely, plausible or rare. Fix likely ones, and any that could lose or corrupt data, leak a secret or weaken security. Fold plausible ones only when cheap (wording or one test). Rare ones get one line in known limitations or one follow-up issue: no defence, no test.
2. Every test names the risk it guards. One owning test per behaviour, at one layer. Don't duplicate what upstream or project CI already covers.
3. Budget tests up front: the plan states the test layers and must-cover security cases before work starts.
4. Caps: two review rounds per checkpoint (one for test-only or tooling fixes); after the cap the lead decides fix, accept with a note, or park. Harden test tools only when they actually gave a wrong result.
5. Quote this rule verbatim in every reviewer and test-author prompt. Paraphrase is where drift starts.
6. Lean audit at each mission or slice end: cut untested or non-normal-use machinery, and record any overrun with its reason.
Project charters may tighten or relax this; say so explicitly.

**Amendments in force:**
- Tightened: Codex reviews run one effort level lower (Kent, 2026-12-01).
- Tightened: size caps in `internal/buildgate` are soft; a cap is raised only by the measured delta, with the reason, in the same commit (Kent, 2026-12-01).
- Tightened: the design spike sizes for the thin slice and its seams; anything speculative goes in the roadmap-fit list.

posture: lean-delivery@1 body:sha256:b80b2dba46e1504ac6ac985259cd10397063614701de8a131603f35ef4bdc2cc block:sha256:0a96fb54ddae735f2b77f55a7b66623cf80746b6a6242690ae01d846de39634e

The project charter (`.kittify/charter/charter.md`) tightens this posture (contracts first under P2, black-box vectors) and does not relax it.

## Progress & Status

Progress and status live in the status event log (`status.events.jsonl`), never in this file. The orchestrator records them, commits your changes and runs every Spec Kitty command.

Implementation command (the orchestrator runs it):

```bash
spec-kitty agent action implement WP02 --mission declared-waits-01MACX25 --agent codex --profile implementer-ivan
```
