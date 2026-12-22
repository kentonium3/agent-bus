---
work_package_id: WP06
title: 'Roster waits, skill text, #244 cleanup, admin wording and compatibility (IC-06)'
dependencies:
- WP05
requirement_refs:
- FR-001
- FR-011
- FR-013
- FR-014
- NFR-001
- NFR-004
- NFR-005
- NFR-006
- NFR-008
- C-001
- C-004
- C-005
- C-006
- C-007
- SC-006
- FR-012
planning_base_branch: feat/waits
merge_target_branch: feat/waits
branch_strategy: Planning artifacts for this mission were generated on feat/waits. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/waits unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-declared-waits-01MACX25
base_commit: f5b8683dc89e87b37d90e00ea85c45de0557c753
created_at: '2026-12-22T02:40:35.033495+00:00'
subtasks:
- T033
- T034
- T035
- T036
- T037
- T038
- T039
- T040
phase: Phase 6 - Roster, skill, cleanup and compatibility
agent: codex
history:
- at: '2026-12-21T00:00:00Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: internal/roster/
create_intent:
- internal/contract/exactlyone.go
execution_mode: code_change
model: ''
owned_files:
- internal/roster/api.go
- internal/roster/roster.go
- internal/manager/owned.go
- internal/messaging/messages.go
- internal/contract/exactlyone.go
- internal/cli/shapes_test.go
- internal/cli/agent_instructions_test.go
- internal/install/skills/agent-bus/shared.md
- docs/collaboration.md
- README.md
- docs/design/slice-1-contracts/schemas/http/project.roster.response.schema.json
- docs/design/slice-1-contracts/schemas/cli/project.roster.response.schema.json
- docs/design/slice-1-contracts/vectors/roster.json
- docs/design/slice-4-contracts/vectors/commitments-seat.json
- docs/design/slice-4-contracts/contract-tests.md
- docs/design/slice-1-contracts/vectors/commitments.json
role: implementer
---
# Work Package Prompt: WP06 - Roster waits, skill text, #244 cleanup, admin wording and compatibility (IC-06)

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

Finish the mission:

- **Roster (FR-011, US5):** each roster candidate shows `waits`, the ids of the open waits held for that member or declared by it, as a fact and never as a stall or an exclusion (`omitempty`).
- **Skill text (FR-013, US6):** the installed agent-bus skill teaches declaring, reporting, renewing, clearing and listing waits, and the long-gate-run lesson: before launching a sub-agent run expected to outlast the stall window (a vector gate, a Codex review), declare an external wait whose ref names the run, and report or clear it when the run returns.
- **#244 (FR-014, R-09, lean rule):** the consolidations in files this mission touches, the two coverage gaps that are likely in normal use, and the rest restated as notes. #244 closes from the PR.
- **Admin wording (agent-bus#252):** mission 1's text that ties thresholds and policy to the operator says **admin**-configurable instead. The waits text states that the wait caps are fixed code defaults until the #252 admin config file exists.
- **Compatibility (FR-001, NFR-005, NFR-006, NFR-008, SC-006):** the full local CI mirror is green; a store written by `main` reopens under this binary with all records intact, including one retained commitment receipt replayed; an idle sweep costs no extra storage commits (strace, within 1%).

Done when `roster-waits` passes, `TestAgentInstructionCommandsParse` passes with the raised minimum, the #244 coverage steps pass, every existing suite is green, and the NFR-006 and NFR-008 evidence is in the hand-in note.

Requirement refs: FR-001, FR-011, FR-012, FR-013, FR-014, NFR-001, NFR-004, NFR-005, NFR-006, NFR-008, C-001, C-004, C-005, C-006, C-007, SC-006.

## Context

- **Ordering (C-008):** implementation starts only after PR #243 and mission A are on `main` and `feat/waits` has merged `main`. Re-check every `file:line` below; the survey was on `feat/commitments` at 20b91b0.
- **Caps (agent-bus#252 ruling, 2026-12-21):** the wait caps are code constants (WP01). Add no skill text, doc text, CLI flag or MCP tool that sets them. Documents say they are fixed defaults pending #252.
- Plan IC-06 and "Not in this mission"; research R-08 (no MCP tools, the skill teaches the CLI) and R-09 (#244 under the lean rule); decisions `long_gate_runs` and `cleanup_244`; spec US5, US6, FR-013, FR-014, NFR-006, NFR-008.
- Read agent-bus#244 in full first (`gh issue view 244 -R kentonium3/agent-bus`). Its items with their 20b91b0 locations:
  - CLI `oneOf` handling: `internal/cli/shapes.go` near `:183` turns an unsupported `oneOf` into a nil shape (accepts anything). The commitment `owner`, `created_by` and `end`, and now the wait `declared_by` and `subject`, are checked for presence only;
  - seat and nil-seat owner branch of keep: `internal/manager/lifecycle.go` near `:118` (`authorizeKeep`);
  - roster role-owner branch: `internal/manager/owned.go` near `:30` (no slice-1 fixture has a roster-eligible limit-1 role);
  - exactly-one validator: `internal/manager/commitments.go:49` (`exactlyOne`) and `internal/messaging/messages.go:81` (`checkRelation`); keep migration's `record_corrupt` in `internal/storage/migrate/frozen.go` separate;
  - scan, decode and filter closures: `commitments.go` near `:371`, `owned.go:13` (`activeCommitments`), `ladder.go` near `:196` (`publishRetained`);
  - named read: reuse `loadCommitment` in `commitments.go` near `:376`;
  - `SetAway` comment: `lifecycle.go` near `:196`.
- Code map for the rest: `internal/roster/roster.go:51` (the candidate's `Commitments` field) and `:126-127` (the `Owned` call); `internal/roster/api.go:50-56` (the `Commitments` dep); `internal/install/skills/agent-bus/shared.md:104` ("## Commitments"); `internal/cli/agent_instructions_test.go:13` (`TestAgentInstructionCommandsParse`); `docs/collaboration.md:163-177` ("Commitments and the absence ladder"); slice-4 `vectors/commitments-seat.json` (`commitment-create-seat`, `roster-commitments`); `.github/workflows/ci.yml` near `:405` (`passed (84)` for the Slice-4 vector gate).

## Branch Strategy

- **Planning base branch**: feat/waits
- **Merge target branch**: feat/waits
- Execution worktrees are allocated per computed lane from `lanes.json` (written by `finalize-tasks`). Do not create branches or worktrees yourself.
- **Implementer effort**: Codex gpt-6.2-astra at high.

## Subtasks & Detailed Guidance

### Subtask T033 - Contracts first: roster candidate waits, D-W clause, ids

**Steps.**
1. The roster candidate `$def` in `common.schema.json` (the one holding `commitments`) gains `waits`: an array of `wait_id`, not required. Edit the `project.roster.response` schemas only if they inline the candidate.
2. D-W clause: "2026-12-2x, declared-waits WP06: roster candidate waits, #244 coverage steps". Add `roster-waits` to `frozen-vector-ids.txt`, plus any new #244 coverage id (T036). Index them in the slice-1 or slice-4 `contract-tests.md`. Regenerate pins.

### Subtask T034 - Roster waits and the owning vector `roster-waits`

**Steps.**
1. `internal/roster/api.go`: add `Waiting(tx, project string, session core.SessionView) ([]string, error)` to the roster's `Commitments` dep interface (the manager already implements `Owned` there). No new dep.
2. `internal/manager/owned.go`: implement `Waiting`. A wait belongs to the member when it is open in the project and:
   - its subject is a commitment the member owns (reuse `Owned`'s owner test), or
   - its subject is a delivery the member currently holds (`Requests.Holder(tx, request, session.ID)` returns that delivery, leased), or
   - `declared_by.seat` equals the member's seat.
   Order by `declared_at` then `id`. One scan of `manager/waits` per roster call.
3. `internal/roster/roster.go`: next to the `Commitments` fill (`:126`), set `view.Waits` (`json:"waits,omitempty"`). A fact only: it never excludes or ranks a candidate.
4. **`roster-waits`** (append to slice-1 `vectors/roster.json`). Steps, each naming its risk:
   - a worker with an open wait on its begun request shows `waits: [W]`; a member without waits has no `waits` member;
   - after the wait is met, the member's `waits` disappears;
   - a wait declared by the lead on a commitment the worker owns shows on the worker;
   - another project's waits never appear (must-cover 1);
   - if a slice-1 fixture can carry it, the #244 roster role-owner branch: a role-owned commitment appears in that member's `commitments`; otherwise this step goes to slice 4 in T036.

### Subtask T035 - Skill text and the parse minimum [P]

**Steps.**
1. `internal/install/skills/agent-bus/shared.md`: a "## Waits" section after "## Commitments":
   - when to declare (you are blocked on something the bus cannot see: CI, a PR review, another commitment, a request, the operator's decision), and that prose such as "WAITING ON KENT" is not a wait: declare a kind-`operator` wait instead, so it shows in `wait list --kind operator`;
   - the commands from `quickstart.md`: `wait declare` (subject, `--on`, `--ref`, `--reason`, `--deadline`), `event report --ref`, `wait renew`, `wait clear`, `wait list`;
   - ref forms the bus treats as opaque: `pr:<repo>#<n>`, `ci:<run-id>`, `run:<gate>-<id>`. A report meets only an **exactly** equal ref in your project: `pr:x#1` does not meet `pr:x#10` or `pr:x`;
   - limits: do not state the caps or the renewal limit. The bus enforces them, and its refusal says what to run next (Directive 6). Say only that a declare or renew past a limit is refused with the next step. Do not describe how to change the limits (agent-bus#252) (analysis fix, 2026-12-21);
   - **long gate runs (decision `long_gate_runs`):** before launching a sub-agent run expected to outlast the stall window (a vector gate, a Codex review), declare an external wait on your request (or commitment) whose ref names the run, for example `run:vectorgate-<id>`, with a deadline a little past the expected run time. When the run returns, report the ref (or clear the wait). Without it, your request raises `inactive` episodes while you wait;
   - what happens at expiry (your request's `inactive` alert, or your commitment's quiet stage) and that a wait never changes work.
2. `internal/cli/agent_instructions_test.go`: raise the parse minimum by the number of commands added, and make sure every new command line parses (the owning check for FR-013).
3. No MCP tool is documented (R-08).

### Subtask T036 - #244: consolidations, two coverage gaps, notes

**Steps (lean rule; each consolidation keeps the existing commitments vectors green, the FR-014 positive control).**
1. **Shared exactly-one validator:** one helper in the new `internal/contract/exactlyone.go` (both manager and messaging already import `internal/contract`; contract budget exact), used by `commitments.go` `exactlyOne` callers, WP01's wait subject shape, and `messages.go` `checkRelation`. Migration's `record_corrupt` check stays as it is.
2. **Scan, decode and filter:** one helper (in `owned.go`) that scans a manager family prefix, decodes, and filters, used by `activeCommitments`, the named read, `publishRetained`, and the wait scans WP01-WP04 added, **only if** the result is simpler (#244's own condition). Otherwise record why not.
3. **Named read:** `readCommitments` uses `loadCommitment` for the one-id case.
4. **`SetAway` comment:** say that keep and withdraw clear `pause` as a terminal exception, and that a wait's hold is derived and never written to `pause` (R-01).
5. **CLI `oneOf`:** narrow handling in `internal/cli/shapes.go` for the union forms actually used in CLI responses (commitment `owner`, `created_by`, `end`; wait `subject`, `declared_by`, `end`), plus one malformed-response row in `internal/cli/shapes_test.go`. No general JSON Schema support.
6. **Coverage, likely in normal use:**
   - the seat-owner branch of keep (`authorizeKeep`): add steps to slice-4 `commitment-create-seat` in `commitments-seat.json` (the seated owner keeps; a different seat is `forbidden`), because seats exist only in slice 4;
   - the roster role-owner branch, if T034 could not place it in slice 1: a step in slice-4 `roster-commitments`.
   Prefer steps in existing vectors. If a gate forbids changing a frozen vector's steps, add a new vector id instead, and raise the Slice-4 `passed (N)` pin in `.github/workflows/ci.yml` by the count added (the vector-count pin only; C-007).
7. **Notes, not code** (R-09): C-002 snapshot evidence; the lead-absence live-at-deadline branch; the leave and remove departure hooks; the withdraw replay after losing lead; the retained-scan cost; and the quiet and abandoned lead-publication merge in `ladder.go`, which R-09 did not fold. List them in the hand-in note for the PR text, which says "Closes #244".

### Subtask T037 - Admin wording, docs and known limitations [P]

**Steps.**
1. `docs/collaboration.md`, "Commitments and the absence ladder" (`:163-177`): where thresholds or policy are tied to the operator, say they are **admin**-configurable per project through the policy (Kent, agent-bus#252). Keep "operator" for pause and resume, operator steps, and decisions.
2. `docs/collaboration.md`: a short "Declared waits" section: what a wait is, the two subjects, the four kinds, exact matching, the limits as fixed defaults pending the #252 admin config file, `wait list --kind operator` as the operator's queue, and "the bus never polls an outside system and never changes work because of a wait" (C-002, C-004). Mention the CLI and that there are no MCP tools for waits.
3. **Mission 1's FR-011 wording:** `kitty-specs/commitments-01MAB60T/spec.md` FR-011 says "As the operator, I want ... configurable". Change it to "As the admin". This file is outside `owned_files` (no `kitty-specs/` path is owned by a WP). It is a named out-of-map edit, made on the lead's instruction (spec IC-06); record that in the hand-in note.
4. `README.md` known limitations (C-006), one line each: a report before its wait is not stored; a request with several assignees: the first close decides an obligation wait; an operator declare on a request with several leased obligations is refused; an operator wait cap above the away limit is bounded by the away limit, and abandonment wins a tie (R-03); the caps are code defaults until agent-bus#252. Add any notes earlier WPs recorded in their commit messages.
5. Do **not** change the general "Operator" description at `docs/collaboration.md:36`. Report it to the orchestrator as a #252 follow-up if it still conflates the roles.

### Subtask T038 - Compatibility: CI mirror, store reopen, commit count

**Steps.**
1. **Full local CI mirror:** `gofmt -l .`; `go vet ./...` for linux, windows and darwin; `go test -count=1 ./...`; `go test -count=1 -tags contractclock ./...`; `go test -count=1 -tags hostedintegration ./...`; `go test -count=1 -run TestSizeGate ./internal/buildgate`; `go run ./cmd/contract-test validate` for slice-1, 4, 4a and 5; the all-ci vector gate for slice-1, 4a and 5, and the Slice-4 gate if T036 touched slice 4 (mirror the `ci.yml` step near `:395-410`). Every existing slice-1, 4, 4a, 5 and 6 suite is the FR-001 positive control, apart from the capacity steps WP05 changed (SC-006).
2. **NFR-006 store reopen with a retained receipt:** build a binary from `main` (with part 1 merged) in a scratch tree (`git archive main | tar -x -C "$W/main-src"`). Use it to create a bus root and write records through the normal CLI, following the contract fixture's team setup: a governance publish, a join, a message, a work assign, and **a `commitment create` with a retry key**. Stop it. Start this branch's binary on the same root and check:
   - `controller status`: record counts unchanged, `manager/waits` present with 0 records, no format step;
   - reads of the earlier records;
   - **replay the `commitment create` with the same key**: the saved receipt is returned and validates against the current response schema (fold 6: `commitment_view.waits` is `omitempty`).
   Prefer an existing rehearsal pattern (`store-reopen`, `st-older-format`). Add no new test function. Record the exact commands and outcomes in the hand-in note.
3. **NFR-008 commit count:** build the `internal/api` test binary on `main` and on this branch (`go test -c -o "$W/api-main.test" ./internal/api` in each tree), then run each under `strace -f -c -e trace=fsync,fdatasync "$W/api-<x>.test" -test.count=1`, with a timeout. The branch's `fsync` + `fdatasync` total must be within 1% of `main`'s. Record both summaries as evidence. If it is over, stop and report: it means a sweep with nothing due writes.
4. **D-W completeness:** the row lists every schema and vector this mission changed (`git diff --name-only <feat/waits base>.. -- docs/design/`), and `frozen-vector-ids.txt` holds `waits`, `wait-end`, `wait-cli`, `commitment-wait`, `work-wait`, `roster-waits` and any #244 id added.
5. **Lean audit input:** the final size-gate measurement per component against the plan's estimates (manager +420-540 before the caps ruling shrank WP01), with the reason for any overrun.
6. NFR-005 is gated by the PR's Linux, macOS and Windows checks, which the lead runs. Do not change any GitHub Actions workflow beyond a vector-count pin (C-007).

### Subtask T040 - Commitments follow D97 (agent-bus#250 scope)

**Purpose.** Lead ruling, 2026-12-21 (relayed in reply to the #243 merge report): commitments follow D97, in WP06, not #243, handled together with capacity (#250). A session whose project acknowledgement is stale can still create, keep and withdraw a commitment, and read commitments. A successful call by such a session carries the D99 `acknowledgement_stale` warning. Nothing else changes: membership, project scope, ownership and the operator paths stay as they are.

**Steps.**
1. Locate the standing check. At 20b91b0 it is `member` in `internal/manager/commitments.go` (`:221-235`, `EffectiveStanding` then `acknowledgement_required`), used by create, read, keep and withdraw, and their replays (`authorizeCreate`, `authorizeKeep`, `authorizeWithdraw` in `lifecycle.go`). Re-check the lines on the merged branch.
2. Make `member` refuse only on lost membership. Keep the grants check: authority comes from the role's grants whether or not the acknowledgement is current. Copy how mission A's messaging resolves grants for a stale session under D97. Attach the `acknowledgement_stale` warning the way mission A's D99 reads do. Find mission A's helper; do not write a second one.
3. Contracts: in the `commitment.{create,read,keep,withdraw}` HTTP and CLI response schemas, remove `acknowledgement_required` and list the `acknowledgement_stale` warning as the other D97 responses do. Append a dated D97 clause beside WP05's capacity clause: "2026-12-2x, declared-waits WP06: `commitment.create`, `keep`, `withdraw` and `read` (including replay) follow D97 and D99." Re-pin the freeze rows.
4. Vectors: `commitments.json` steps 29-30 and `commitment-end.json` steps 33-34 (the stale-acknowledgement steps, at d4d7cc1) now expect `ok` with the `acknowledgement_stale` warning, and the write takes effect. Re-check step numbers on the merged branch.
5. Tests: one Go test per op family is not needed. The four vector steps own the behaviour. Remove or invert any manager unit test that asserts the old refusal.

**Files.** `internal/manager/commitments.go` and `internal/manager/lifecycle.go` (sanctioned shared edits, WP02 and WP03), the eight commitment response schemas (HTTP and CLI), and the two vector files (owned here).

**Validation.** `go test ./internal/manager/... ./internal/contracttest/...` passes. `grep -n acknowledgement_required` finds none of the commitment response schemas. The stale steps pass in the vector runner.

**Edge cases.** A replayed create by a session that has since gone stale replays `ok` (D97 covers replays). A session that left the project still gets `not_member`.

### Subtask T039 - Size gate and validation

Estimates (plan): roster +8-12, manager -20 to -40 net (consolidation), cli +15-25, contract exact. Raise only what grew, and record any shrink for the lean audit. Run the full validation list.

## Sanctioned shared edits

Out of map; record each in the hand-in note:
- `docs/design/slice-1-contracts/vectors/commitment-end.json` (WP03 owns it since T042): T040's stale steps (analysis fix C2, 2026-12-21).
- `internal/manager/commitments.go`, `internal/manager/ladder.go` (WP03): the #244 validator, scan helper and named read.
- `internal/manager/lifecycle.go` (WP02): the `SetAway` comment, and T040's standing change in the keep and withdraw authorizers.
- `internal/manager/commitments.go` (WP03): T040's `member` standing change.
- `docs/design/slice-1-contracts/schemas/{http,cli}/commitment.{create,read,keep,withdraw}.response.schema.json`: T040 (no WP owns them).
- `internal/manager/waits.go` (WP01): adopt the shared scan and exactly-one helpers.
- `internal/cli/shapes.go` (WP02): the narrow `oneOf` handling.
- `docs/design/slice-1-contracts/{schemas/common.schema.json, freeze.md, contract-tests.md}`, `internal/contracttest/gates/testdata/{freeze-rows.txt, frozen-vector-ids.txt}`, `internal/buildgate/gates_test.go`, and `.github/workflows/ci.yml` (the Slice-4 `passed (N)` pin only, and only if T036 adds a slice-4 id) (WP01).
- `kitty-specs/commitments-01MAB60T/spec.md`: the one-word FR-011 change (T037 step 3), named here because no WP may own a `kitty-specs/` path.

## Definition of Done

- `roster-waits` and the #244 coverage steps pass; `TestAgentInstructionCommandsParse` passes with the raised minimum.
- The skill teaches waits and the long-gate-run lesson, and says nothing about setting the caps.
- The #244 consolidations are done, or recorded as not simpler; the notes are listed for the PR text ("Closes #244").
- Mission 1's operator/admin wording is fixed; README limitations are added.
- Commitment create, keep, withdraw and read follow D97 and D99 (T040); the four stale steps expect `ok` with the warning.
- The CI mirror is green; the NFR-006 reopen with a receipt replay and the NFR-008 strace comparison are in the hand-in note (or named there as sandbox-blocked for the orchestrator to run); D-W is complete.

## Risks & Mitigations

- **Roster body drift:** `omitempty`; an unchanged roster for members without waits.
- **A consolidation changing behaviour:** the existing commitments vectors are the ratchet after each one.
- **Reopen claimed without evidence:** exact commands and outputs in the hand-in note.
- **strace noise:** compare compiled test binaries, not `go test` (which adds compiler fsyncs).

## Review Guidance

Addressed to the reviewer: the strongest available Claude model (Fable 5.2, else Opus 5.5). Codex implemented this WP, so the review is cross-vendor. Verify what is likely in normal use, data loss and security:
- **Directive 6:** no step leaves the agent to infer state, rebuild a rule from prose, or pick a next step the bus could return; refusals carry exact `next_step` commands (never on `ok`, which the envelope forbids; 2026-12-21); the skill text adds no rule the bus already enforces.
- Roster waits are a fact only and never leak another project's waits.
- The skill's commands parse; refs are explained as exact-match and opaque; nothing teaches changing the caps.
- Each #244 consolidation is behaviour-preserving (vectors green before and after).
- The NFR-006 evidence includes the retained-receipt replay; the NFR-008 numbers are within 1%.
- The wording keeps "operator" for decisions, pause and extension, and "admin" for configuration.
- Lean audit: untested or non-normal-use machinery added by this mission is cut or recorded.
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
spec-kitty agent action implement WP06 --mission declared-waits-01MACX25 --agent codex --profile implementer-ivan
```
