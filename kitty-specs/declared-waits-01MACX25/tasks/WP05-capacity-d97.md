---
work_package_id: WP05
title: Capacity follows D97 (#250) (IC-05)
dependencies:
- WP04
requirement_refs:
- FR-001
- FR-012
- NFR-001
- NFR-003
- NFR-004
- C-008
- SC-006
planning_base_branch: feat/waits
merge_target_branch: feat/waits
branch_strategy: Planning artifacts for this mission were generated on feat/waits. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/waits unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-declared-waits-01MACX25
base_commit: 847d12ad6002f6517f0fb54ff35a2d21a86827e5
created_at: '2026-12-22T01:45:00.220709+00:00'
subtasks:
- T028
- T029
- T030
- T031
- T032
phase: Phase 5 - Capacity
agent: codex
history:
- at: '2026-12-21T00:00:00Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: internal/messaging/capacity.go
create_intent: []
execution_mode: code_change
model: ''
owned_files:
- internal/messaging/capacity.go
- internal/messaging/gate.go
- docs/design/slice-1-contracts/schemas/http/capacity.request.response.schema.json
- docs/design/slice-1-contracts/schemas/http/capacity.read.response.schema.json
- docs/design/slice-1-contracts/schemas/cli/capacity.request.response.schema.json
- docs/design/slice-1-contracts/schemas/cli/capacity.read.response.schema.json
- docs/design/slice-1-contracts/vectors/capacity.json
role: implementer
---
# Work Package Prompt: WP05 - Capacity follows D97 (#250) (IC-05)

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

agent-bus#250, option 2 (lead, 2026-12-21; decision `capacity_d97`): a member whose project acknowledgement is stale can still propose and read capacity. `capacity.request`, its replay, and `capacity.read` return `ok` with the `acknowledgement_stale` warning, as every other D97 operation does, instead of the refusal `acknowledgement_required` (FR-012, US7). The D97 freeze row is amended to name both operations, and the restored standing gate is removed.

This is a deliberate contract change. `capacity-proposal` steps 21-22 are the positive control: they fail before the change and pass after it (SC-006). Every other existing vector stays green (FR-001).

Done when the changed `capacity-proposal` steps pass, the failing-before run is recorded, and every existing suite is green.

Requirement refs: FR-001, FR-012, NFR-001, NFR-003, NFR-004, C-008, SC-006.

## Context

- **Ordering (C-008), stricter here:** this WP depends on mission A's code, which exists only on `main`. Start only after PR #243 and mission A are on `main` and `feat/waits` has merged `main` **before** any capacity file is touched (decision `capacity_d97`). Re-check every reference below.
- **Locate mission A's restored standing gate first (T028).** The plan could not cite it: the gate's exact location is known only after mission A lands. At 20b91b0 (before mission A) capacity's standing checks are `s.requireStanding(c)` calls at `internal/messaging/capacity.go:60`, `:86` and `:97`, with `requireStanding` in `internal/messaging/gate.go:10-21` refusing `acknowledgement_required`. Mission A may have moved, renamed or restored them. Trust the merged code, not these lines.
- D97 is a freeze row created on `main` (not present on `feat/commitments`). Find it in `docs/design/slice-1-contracts/freeze.md` after the merge, and find how other D97 operations attach the `acknowledgement_stale` warning; reuse that mechanism.
- Spec US7, FR-012; plan IC-05; surfaces "Capacity (FR-012)".

## Branch Strategy

- **Planning base branch**: feat/waits
- **Merge target branch**: feat/waits
- Execution worktrees are allocated per computed lane from `lanes.json` (written by `finalize-tasks`). Do not create branches or worktrees yourself.
- **Implementer effort**: Codex gpt-6.2-astra at high.

## Subtasks & Detailed Guidance

### Subtask T028 - Survey (no edits)

**Steps.**
1. Confirm `git log` on `feat/waits` contains PR #243 and mission A. If not, stop.
2. Locate, by name, and record `file:line` for each in your hand-in note:
   - the standing gate(s) on `capacity.request` `Handle`, its `Replay`, and `capacity.read` (grep `requireStanding`, `acknowledgement_required`, `Standing` in `internal/messaging`);
   - the D97 row and its current list of operations;
   - the mechanism other D97 operations use to return `ok` with `acknowledgement_stale` (the warning is catalogued in `catalogue.json` `warnings`);
   - `capacity-proposal` steps 21-22 in `vectors/capacity.json` and what they expect now; also `capacity-proposal-cli` if it repeats them.
3. If the gate is not in `internal/messaging`, if D97 does not exist, or if steps 21-22 do not exercise a stale member, **stop and report**: the decision assumed all three.
4. If `requireStanding` has callers other than capacity, it stays; otherwise it becomes dead and is removed with the gate.

### Subtask T029 - Contracts first: amend D97, response schemas, D-W clause

**Steps.**
1. D97 row: append a dated clause, "2026-12-2x, declared-waits WP05 (agent-bus#250 option 2): `capacity.request` (including replay) and `capacity.read` follow D97: a stale acknowledgement returns `ok` with `acknowledgement_stale` instead of `acknowledgement_required`." Do not rewrite the row's earlier text.
2. `capacity.request.response` and `capacity.read.response` (HTTP and CLI): list the `acknowledgement_stale` warning the way the other D97 responses do. Remove `acknowledgement_required` from their listed codes **only** if the op can no longer return it (validator check 7). A member that has **left** the project is still refused by membership, as today.
3. D-W clause: "2026-12-2x, declared-waits WP05: capacity follows D97 (cross-reference D97)". Regenerate pins.

### Subtask T030 - Change the vector first (positive control)

**Steps.**
1. In `capacity-proposal`, change steps 21-22 to expect `ok` with the `acknowledgement_stale` warning for `capacity.request`, its replay with the same key, and `capacity.read` (US7 scenarios 1-2). Keep each step's risk sentence, updated to the new risk: "a stale member is refused capacity, unlike every other D97 operation".
2. Build the binary **before** the code change and run only this vector. It must fail on exactly those steps. Record the command and the failing step ids in the hand-in note (SC-006 positive control).

### Subtask T031 - Remove the gate

**Steps.**
1. Remove the standing refusal from `capacity.request` `Handle`, its `Replay`, and `capacity.read`; attach the warning through the D97 mechanism found in T028.
2. Keep every other check in its order: membership first (a non-member is still `not_member`), then the capacity rules. Replay still re-runs membership and returns the saved result with the warning (NFR-003).
3. Re-run `capacity-proposal`: it now passes. Record the passing run next to the failing one.

### Subtask T032 - Size gate and validation

Expected: messaging -10 to -25 (plan). Do not lower a cap in this WP; record the measured shrink in the hand-in note for the lean audit (tasks.md "Calls made"). Run the full validation list, including the all-ci vector gate for slice-1 (a changed vector) and for any other contracts directory whose capacity vectors changed.

## Sanctioned shared edits

Out of map; record each in the hand-in note:
- `docs/design/slice-1-contracts/freeze.md` (WP01): the D97 clause and the D-W clause.
- `internal/contracttest/gates/testdata/freeze-rows.txt`, `internal/buildgate/gates_test.go` (WP01): pins; caps only if one grew.
- `docs/design/slice-1-contracts/contract-tests.md` (WP01): the `capacity-proposal` row's description and codes.

## Definition of Done

- The changed steps fail on the pre-change binary and pass on the post-change binary; both runs are in the hand-in note.
- `capacity.request`, its replay and `capacity.read` return `ok` with `acknowledgement_stale` for a stale member; non-members are still refused.
- D97 amended with a dated clause; D-W cross-references it; pins regenerated.
- Every other existing suite green.

## Risks & Mitigations

- **Mission A moved the gate:** T028 surveys first and stops on any surprise.
- **Over-removal:** membership checks stay; only standing changes to a warning.
- **A dangling `acknowledgement_required`** in the schemas: validator check 7 flags it.

## Review Guidance

Addressed to the reviewer: the strongest available Claude model (Fable 5.2, else Opus 5.5). Codex implemented this WP, so the review is cross-vendor. Verify what is likely in normal use, data loss and security:
- **Directive 6:** no step leaves the agent to infer state, rebuild a rule from prose, or pick a next step the bus could return; refusals carry exact `next_step` commands (never on `ok`, which the envelope forbids; 2026-12-21); the skill text adds no rule the bus already enforces.
- Only standing changed; membership and capacity rules are untouched, in `Handle` and `Replay`.
- The warning matches the other D97 operations.
- D97 is amended by a dated clause, not rewritten.
- The positive control is real: the steps failed before the code change.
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
spec-kitty agent action implement WP05 --mission declared-waits-01MACX25 --agent codex --profile implementer-ivan
```
