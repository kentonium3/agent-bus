---
work_package_id: WP07
title: Roster fact, skill text, docs and compatibility (IC-07, IC-08, IC-09)
dependencies:
- WP06
requirement_refs:
- FR-001
- FR-013
- FR-014
- NFR-001
- NFR-004
- NFR-005
- NFR-006
- C-004
- C-007
- SC-005
planning_base_branch: feat/commitments
merge_target_branch: feat/commitments
branch_strategy: Planning artifacts for this mission were generated on feat/commitments. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/commitments unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-commitments-01MAB60T
base_commit: 89914b4ba6c1e76e519ab5ac86a07cd1b135a6f9
created_at: '2026-12-21T12:59:15.324848+00:00'
subtasks:
- T046
- T047
- T048
- T049
- T050
- T051
phase: Phase 7 - Roster, skill and compatibility
agent: claude
history:
- at: '2026-12-21T00:00:00Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: internal/roster/
create_intent:
- internal/manager/owned.go
execution_mode: code_change
model: ''
owned_files:
- internal/roster/api.go
- internal/roster/roster.go
- internal/manager/owned.go
- docs/design/slice-1-contracts/schemas/http/project.roster.response.schema.json
- docs/design/slice-1-contracts/schemas/cli/project.roster.response.schema.json
- docs/design/slice-1-contracts/vectors/roster.json
- internal/install/skills/agent-bus/shared.md
- internal/cli/agent_instructions_test.go
- docs/collaboration.md
role: implementer
---
# Work Package Prompt: WP07 – Roster fact, skill text, docs and compatibility (IC-07, IC-08, IC-09)

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile specified in the frontmatter, and behave according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `claude`

---

## Review Feedback

*[If this WP was returned from review, the reviewer feedback reference appears in the status event log (`spec-kitty agent tasks status`). Address every item.]*

---

## Objectives & Success Criteria

Finish the mission:

- **Roster fact** (FR-013, #495 Q4): `project.roster` shows, on each eligible candidate, the ids of the active commitments it owns (by seat or role), as a fact, never as a stall or an exclusion.
- **Skill text** (FR-014): the installed agent-bus skill teaches creating, tagging, keeping and withdrawing commitments, and why untagged progress goes quiet.
- **Docs**: `docs/collaboration.md` and the README's commands and known limitations.
- **Compatibility** (FR-001, NFR-005, NFR-006, SC-005): every existing suite green, a store written by `main` reopens under this binary with all records intact, the D95 delta list complete, and the evidence recorded for the lead's three-platform PR gate.

Done when `roster-commitments` passes, `TestAgentInstructionCommandsParse` passes with the raised minimum, the full local CI mirror is green, and the cross-binary reopen evidence is recorded.

Requirement refs: FR-001, FR-013, FR-014, NFR-001, NFR-004, NFR-005, NFR-006, C-004 (no host-side helper; the Python watchdog is not bridged), C-007 (vehicle and review rule: no CI Actions changes), SC-005.

## Context

- Research **F-16** (roster fact), **F-17** (skill text), plan IC-07, IC-08, IC-09 and the "Not in this mission" list. Surfaces: "Roster". Data model: "Read projections".
- Code map (confirm line numbers):
  - `internal/roster/api.go` (`Deps`), `internal/roster/roster.go:41-51` (`candidate`);
  - `docs/design/slice-1-contracts/schemas/common.schema.json` `$defs/candidate` (referenced by `project.roster.response` at `:62`);
  - `internal/api/wire.go:103-107` (WP02 already constructs the manager before the roster, so no setter is needed);
  - `internal/install/skills/agent-bus/shared.md:71` ("Project work and discussion"; add "Commitments" after it);
  - `internal/cli/agent_instructions_test.go:13-18` (`minimum := map[string]int{"shared.md": 38, …}`);
  - `README.md` "Work" section and its known limitations (`README.md:35-80`).

## Subtasks & Detailed Guidance

### Subtask T046 – Contracts first: the roster member

**Steps.**
1. `common.schema.json` `$defs/candidate`: optional `commitments` (array of `commitment_id`, `minItems: 1`, `uniqueItems`), in place. Edit the two `project.roster.response` schemas only if they spell out the candidate rather than referencing it.
2. Slice-1 `surfaces.md` roster section: the optional member, "present only when non-empty"; the operator's waiting roster is unchanged.
3. `TestToolSchemaBundles`: refresh the `project_roster` tool's baseline (its output embeds `cli.project.roster.response`).
4. D95 clause "2026-12-21, commitments WP07: roster candidate commitments". Regenerate pins.

### Subtask T047 – `Owned` and the roster candidate

**Steps.**
1. New `internal/manager/owned.go`: `Owned(tx *storage.Tx, project string, session core.SessionView) ([]string, error)` — the active commitment ids in the project whose owner is `{seat: session.Seat}` (when the session has a seat) or `{role: session.Role}`, in `created_at` then id order.
2. `roster.Deps` gains `Commitments interface { Owned(...) }`; `candidate` gains `Commitments []string \`json:"commitments,omitempty"\``, filled for each eligible candidate. Nil dep or empty list → member absent, so every existing roster vector body is unchanged.
3. Wire `Commitments: managerService` in `wire.go` (sanctioned edit). Roster never alerts or excludes on a commitment.

### Subtask T048 – Owning vector `roster-commitments`

Append **`roster-commitments`** to `vectors/roster.json`: the lead creates a commitment owned by the worker's seat; the lead's `project.roster` shows the worker candidate with `commitments: [<id>]` and other candidates with no `commitments` member (risk: the fact leaks to the wrong session or appears empty); after the owner keeps it, the member is gone (only active commitments). Add the ID to `frozen-vector-ids.txt`.

### Subtask T049 – Skill text

**Steps.**
1. In `shared.md`, after "Project work and discussion" (`:71`), add a "Commitments" section in the file's existing voice. Cover, with exact commands from the surfaces CLI table:
   - who creates (the lead, or any member for its own seat or own limit-1 role) and `agent-bus commitment create --conversation C --owner-seat S --tracks REF --statement T`;
   - tagging progress: `agent-bus message send --conversation C --kind progress --relates-to cm-… --body-file -`; any member may tag; work steps on a tracked `work_ref` also count;
   - why untagged progress goes quiet: only tagged messages and tracked work steps count; activity is not progress; after the stall window the owner is prompted and the lead told, then unresponsive, then a reassignment proposal — the bus never reassigns;
   - keeping: `agent-bus commitment keep --conversation C --commitment ID --evidence-ref REF` (the owner, with evidence);
   - withdrawing: the lead, with a reason; reading: `commitment read`.
2. `agent_instructions_test.go`: raise the `shared.md` minimum by the measured number of new commands (risk: a command in the skill text that does not parse). No provider-specific text in `claude.md` or `codex.md`.

### Subtask T050 – Docs

**Steps.**
1. `docs/collaboration.md`: a short section on commitments and the absence ladder for humans (stages, thresholds and floors, operator pause, operator steps, what the bus never does).
2. `README.md` "Work" section: a paragraph listing the commitment commands (as WP03's help sentences do), and confirm the known-limitation lines from WP05 and WP06 are present. Add: an older binary may refuse or silently ignore records written by this version; restore a `controller snapshot` taken before the upgrade to roll back (fold 6; extend the existing `stall`/capacity rollback line rather than adding a new one).

### Subtask T051 – Compatibility and the final measurement (IC-09)

**Steps.**
1. Full local CI mirror (plan, Testing): `gofmt -l .`; `go vet ./...` for linux, windows and darwin; `go test -count=1 ./...`; `go test -count=1 -tags contractclock ./...`; `go test -count=1 -tags hostedintegration ./...`; `go test -count=1 -run TestSizeGate ./internal/buildgate`; `go run ./cmd/contract-test validate` for slice-1, 4a and 5; the all-ci vector gate for all three directories (rules below). Everything green; every existing slice-1, 4a, 5 and 6 suite is the FR-001 positive control.
2. **Cross-binary reopen (NFR-006):** build a binary from local `main` (`git archive main | tar -x -C "$W/main-src"`, build in that directory), use it to create a bus root and write records through the normal CLI (controller configure, a governance publish, a join, a message send and a work assign, following the contract fixture's team setup), stop it, then start this WP's binary on the same root and check `controller status` (record counts unchanged, three new families present with 0 records) and a read of the earlier records. Prefer an existing rehearsal if one already does this (`st-older-format` and the restore/migration rehearsals in `ci.yml` are the patterns). No new test function; record the exact commands and outcomes in the commit message and the hand-in note.
3. Confirm the D95 row lists every schema and vector this mission changed (grep the mission's diff against `feat/commitments`'s base for `docs/design/` paths) and that `frozen-vector-ids.txt` holds all 11 new vector IDs (plan, Test budget).
4. Lean audit input: report the final size-gate measurement per component against the plan's estimates, with the reason for any overrun.
5. NFR-005 is gated by the PR's Linux, macOS and Windows checks, which the lead runs; do not change any GitHub Actions workflow (C-007).

## Sanctioned shared edits

Out of map, record each in the commit message:
- `common.schema.json`, `internal/api/wire.go`, slice-1 `surfaces.md`, `freeze.md`, `contract-tests.md`, `freeze-rows.txt`, `frozen-vector-ids.txt`, `internal/buildgate/gates_test.go`, `internal/wake/testdata/tool-schema-bundles.json` (WP01) — the candidate member, roster wiring, freeze clause, ID, caps and the `project_roster` bundle.
- `internal/manager/api.go` (WP02) — the roster-facing interface assertion if needed.
- `README.md` (WP05) — commands paragraph and the rollback line.

## Test Strategy

Owning checks: vector `roster-commitments`; `TestAgentInstructionCommandsParse`. Compatibility is the existing suites plus the recorded cross-binary reopen.

## Risks & Mitigations

- **Roster bodies change for everyone**: `omitempty`; existing roster vectors unchanged.
- **Skill text commands drift from the CLI**: the parse test.
- **Reopen claim without evidence**: T051 step 2 records the commands and results.

## Review Guidance

- The roster fact never changes eligibility.
- The skill text says the bus never reassigns and that untagged progress goes quiet.
- The final measurement and the reopen evidence are in the hand-in.

## Rules that apply to every work package in this mission

- **Read first:** `kitty-specs/commitments-01MAB60T/spec.md`, `plan.md` (Implementation Concern Map, Test budget, WP guidance, Post-plan review), `research.md` (the **"Post-plan review folds" section at the end overrides** any earlier decision it contradicts), `data-model.md` and `contracts/surfaces.md`. Kent's 2026-12-20 rulings on agent-bus#114 stand over the background research (C-001). If code and a contract disagree, stop and report; do not silently pick one.
- **Language:** Go (`go.mod`: Go 1.27.4). Standard library only. No dependency is added, upgraded or removed.
- **One lane, one chain.** WP01→WP02→WP03→WP04→WP05→WP06→WP07 run in order in a single lane; each builds on the previous one's merged code. Every WP touches the shared contract files, so none can run in parallel.
- **No live host changes.** Never touch a live bus root, port, unit or session. Open no credential, token or account file. Never print the process environment. Tests use temporary directories and the contract fixture only.
- **Git hygiene:** commit with plain `git` in your lane worktree only. No `git stash`, `rebase`, `--force` or `push`. Stage files by name (`git add <path>`), never `git add -A`. **Run no Spec Kitty command**; the orchestrator runs every spec-kitty and git-lifecycle command (move-task, mark-status, review, consolidate).
- **Public-repo hygiene:** fixtures and docs use `bus.example.test`, `<repo>/` and generic names. No machine names, user names or real paths.
- **Secrets and authority (NFR-003):** nothing you add may put a bearer, credential or credential id into a record, result, projection, alert or log. Operator actions record the literal `"operator"` in `created_by`, `end.by`, `pause.source` and in the record's `last_change.actor` (post-plan fold 3). Every session op checks project membership, standing (`acknowledgement_required`) and authority, in that order, and every keyed op's `Replay` hook re-runs the same checks before returning the saved result (research F-04).
- **Never act on work (C-002), opaque refs (C-003), inside the Go system (C-004):** the ladder records and alerts only; tracked refs, evidence refs and reasons are compared for equality only and never parsed; no host-side helper, script or timer, and nothing from the Python watchdog or `promises.json`.
- **Contract discipline (P2, NFR-001) — contracts first:**
  - For each new or changed surface, write its schema, its refusal codes and its **owning black-box vector before the implementation**, and land them in the same commit series as the code. Validator check 7 (`internal/contracttest/validate/coverage.go`) needs an owning vector for every operation/result pair a response schema lists.
  - The freeze row for this mission is **D95** in `docs/design/slice-1-contracts/freeze.md` (D94 is the last existing row, `freeze.md:341`). WP01 creates it. Every later WP appends its schema files and a dated clause to D95 ("2026-12-21, commitments WPnn: …"), then regenerates the pins with `go test ./internal/contracttest/gates -run '^TestFreezeRows' -update-freeze-rows`.
  - `internal/contracttest/gates/testdata/frozen-vector-ids.txt` is edited **by hand**: add each new vector ID (there is no update flag; `frozen_ids_test.go` fails until they are listed). Index each new vectors file in `docs/design/slice-1-contracts/contract-tests.md` like the existing ones.
  - Edit JSON in place: no reserialization churn; unchanged lines stay byte-identical. Use only catalogued result codes (`catalogue.json`); this mission adds none.
  - Before relying on a new vectors file, check the harness loads and runs it: `go build -tags contractclock -o "$W/agent-bus-cc" ./cmd/agent-bus` then `go run ./cmd/contract-test run --logical-time --cli "$W/agent-bus-cc" --only <id> docs/design/slice-1-contracts`. If it does not load, stop and report.
- **Size gate (Kent, 2026-12-01):** `internal/buildgate/gates_test.go` holds per-component ceilings of non-test `.go` lines. If your change takes a component past its cap, raise that one cap **by exactly the measured delta**, with a one-line reason comment naming this WP (follow the existing `// WP06: measured +53 for …` style), **in the same commit** as the growth. The `contract` budget (`internal/contract`, `internal/core` and the embedded contracts package) is **exact**: set it to the measured value whenever you touch `internal/core`. Measure with `go test -count=1 -v -run TestSizeGate ./internal/buildgate`. Survey values (research F-18): contract 1370 exact, storage 3409/3409, governance 1380/1396, membership 5330/5346, messaging 3568/3568, roster 347/357, manager 601/603, status 1734/1734, api 2137/2137, cli 8015/8015, wake 2404/2404.
- **Lean posture (NFR-004):** one owning check per behaviour, at one layer. The owning checks are black-box vectors; Go tests only where no vector reaches (plan, Test budget). The mission adds exactly one new top-level Go `Test` function (`TestOperatorChannelStep`, WP05); otherwise extend existing tables. Every test or vector step names the risk it guards. A rare internal fault gets a clear catalogue refusal or one known-limitation line in `README.md`, unless it threatens data or security (C-006). No speculative machinery: no MCP tools for commitment ops, no notification channel, no pruning, no paging, no `manager/episodes` family (plan, "Not in this mission").
- **Integration check:** every new function, interface and seam must be called from a live entry point: an op returned by `Ops()`, the sweeper's rule sources, a hook or setter wired in `internal/api/wire.go`, or a CLI row. Name the entry point for each new seam in your commit message. Code reachable only from tests is a review rejection.
- **Validation before handing in:**
  - `gofmt -l .` is empty;
  - `go build ./... && go vet ./... && go test ./...` (run the suite as `go test -count=1 ./...`; socket tests run in this environment);
  - `GOOS=windows go vet ./...` and `GOOS=darwin go vet ./...`;
  - `go test -count=1 -tags contractclock ./...` for packages with clock-tagged tests you touched;
  - `go run ./cmd/contract-test validate docs/design/slice-1-contracts` (and `docs/design/slice-4a-contracts`, `docs/design/slice-5-contracts` when you touched them);
  - **whenever a store shape, a frozen shape or a vector changes**, the all-ci vector gate, which mirrors CI (`.github/workflows/ci.yml:117-144`, `:308`, `:521`). `vectorgate` takes exactly one contracts directory (`internal/buildgate/vectorgate/main.go:62`), so run it once per directory:

    ```bash
    W=$(mktemp -d)
    go build -tags contractclock -o "$W/agent-bus-cc" ./cmd/agent-bus
    mkdir "$W/format2-src"
    git archive 7e40c52ca0e811e298ecc13864478b6ed42851e0 | tar -x -C "$W/format2-src"   # FORMAT2_PIN in ci.yml
    (cd "$W/format2-src" && go build -o "$W/agent-bus-format2" ./cmd/agent-bus)
    for dir in docs/design/slice-1-contracts docs/design/slice-4a-contracts docs/design/slice-5-contracts; do
      go run ./internal/buildgate/vectorgate --logical-time --bin "$W/agent-bus-cc" \
        --secondary-bin "$W/agent-bus-format2" --select all-ci --require-zero-gaps "$dir" || break
    done
    ```

    Every run must report `product failures (0)` and `harness gaps (0)`. Remove `$W` afterwards.
- **Out-of-map edits:** stay inside `owned_files` plus the "Sanctioned shared edits" listed in this prompt. Anything else needs a one-line rationale in the commit message.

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

## Branch Strategy

- **Planning base branch**: feat/commitments
- **Merge target branch**: feat/commitments
- Execution worktrees are allocated per computed lane from `lanes.json` (written by `finalize-tasks`). Do not create branches or worktrees yourself.

## Progress & Status

Progress and status live in the status event log (`status.events.jsonl`), never in this file. The orchestrator records them.

Implementation command (the orchestrator runs it):

```bash
spec-kitty agent action implement WP07 --agent claude --mission commitments-01MAB60T
```
