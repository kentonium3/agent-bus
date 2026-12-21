---
work_package_id: WP01
title: Thresholds and program floors (IC-01)
dependencies: []
requirement_refs:
- FR-011
- NFR-001
- NFR-004
- NFR-006
- C-001
planning_base_branch: feat/commitments
merge_target_branch: feat/commitments
branch_strategy: Planning artifacts for this mission were generated on feat/commitments. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/commitments unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-commitments-01MAB60T
base_commit: 12f452b74b72cf7010fee3ef47d5fad37c73f9b3
created_at: '2026-12-21T04:08:38.456174+00:00'
subtasks:
- T001
- T002
- T003
- T004
- T005
- T006
- T007
phase: Phase 1 - Thresholds
agent: claude
history:
- at: '2026-12-21T00:00:00Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: internal/governance/
create_intent: []
execution_mode: code_change
model: ''
owned_files:
- internal/governance/shapes.go
- internal/governance/programs.go
- internal/governance/digest_test.go
- internal/core/types.go
- internal/membership/standing.go
- internal/api/wire.go
- internal/storage/migrate/frozen.go
- docs/design/slice-1-contracts/schemas/store/governance-policies.schema.json
- docs/design/slice-1-contracts/schemas/store/governance-programs.schema.json
- docs/design/slice-1-contracts/schemas/http/program.configure.request.schema.json
- docs/design/slice-1-contracts/schemas/http/program.configure.response.schema.json
- docs/design/slice-1-contracts/schemas/http/program.read.response.schema.json
- docs/design/slice-1-contracts/schemas/http/program.status.response.schema.json
- docs/design/slice-1-contracts/schemas/cli/program.configure.response.schema.json
- docs/design/slice-1-contracts/schemas/cli/program.read.response.schema.json
- docs/design/slice-1-contracts/schemas/cli/program.status.response.schema.json
- docs/design/slice-1-contracts/schemas/common.schema.json
- docs/design/slice-1-contracts/vectors/program.json
- docs/design/slice-1-contracts/surfaces.md
- docs/design/slice-1-contracts/freeze.md
- docs/design/slice-1-contracts/contract-tests.md
- internal/contracttest/gates/testdata/freeze-rows.txt
- internal/contracttest/gates/testdata/frozen-vector-ids.txt
- internal/buildgate/gates_test.go
- internal/wake/tools_test.go
- internal/wake/testdata/tool-schema-bundles.json
role: implementer
---
# Work Package Prompt: WP01 – Thresholds and program floors (IC-01)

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

Make the five ladder thresholds configurable per project through the existing policy `expiry`, and give programs optional **floors** on the two operator-facing thresholds (FR-011). Nothing reads the thresholds yet (WP05 and WP06 do); this WP lands the storage, the contracts and the one governance read, `ProgramFloors`, that later WPs call.

Done when:

- the `program-floors` vector passes against the built binary: `program.configure` with floors, read back through `program.status` (post-plan fold 4), and a configure without floors leaves the program digest unchanged;
- `TestCanonicalPolicyDigests` gains rows proving the new `expiry` members are accepted and that omitting them leaves every existing policy digest unchanged;
- the freeze row **D95** exists in `docs/design/slice-1-contracts/freeze.md` with this WP's clause, and the pins are regenerated;
- every existing vector suite is still green (FR-001 ratchet; NFR-006: format 3 widened in place, no migration step).

Requirement refs: FR-011 (thresholds and floors), NFR-001 (contracts first), NFR-004 (lean posture), NFR-006 (store compatibility: optional members only), C-001 (Kent's rulings: floors only on the operator-facing pair).

## Context

- Research **F-12** (thresholds and floors, the ranges table) and post-plan **fold 4** (floors through `program.status`). Data model: "Widened shapes" and "Effective thresholds".
- Five optional `expiry` members, defaults at the use site (manager, later WPs), mirroring `stall_inactive_seconds` (default in `internal/messaging/inactive.go:20`):

  | Member | Range | Default (applied in manager, not here) |
  |---|---|---|
  | `commitment_window_seconds` | 1–31536000 | 3600 |
  | `commitment_unresponsive_windows` | 1–100 | 3 |
  | `commitment_abandoned_seconds` | 1–31536000 | 86400 |
  | `commitment_away_limit_seconds` | 1–31536000 | 259200 |
  | `lead_absent_seconds` | 1–31536000 | 600 |

- Program `floors {commitment_unresponsive_windows? (1–100), lead_absent_seconds? (1–31536000)}`, at least one member when present.
- Code map (survey of `main` at `e7ddbda`; confirm line numbers):
  - `internal/core/types.go:77-87` — `core.Expiry`;
  - `internal/governance/shapes.go:36-39` — `expiryShape`;
  - `internal/governance/programs.go:23-70` — `program.configure` request, `ProgramView`, `digestOf(req)`;
  - `internal/storage/migrate/frozen.go:108` (format-3 `governance/programs` change) and `:344` (format-3 `governance/policies` change, where `stall_inactive_seconds` was added with `opt(...)`);
  - `internal/membership/standing.go:20` — membership's own `ProgramView`, returned by `program.status` (`standing.go:268`);
  - `internal/api/wire.go:197-204` — the `programViews.Program` adapter that copies governance's view into membership's;
  - `docs/design/slice-1-contracts/schemas/common.schema.json:~145` — the `expiry` definition;
  - `internal/governance/digest_test.go:13` — `TestCanonicalPolicyDigests`.
- **Digest stability is the main risk.** A field without `omitempty` would change every policy and program digest and notify every holder. Every new Go field is a pointer or zero-omitted with `omitempty`, and the tests prove the unchanged digest.

## Subtasks & Detailed Guidance

### Subtask T001 – Contracts first: schemas, D95, pins

**Purpose.** Publish the widened shapes and their owning vector before the Go change is approved (NFR-001).

**Steps.**
1. `common.schema.json`:
   - widen `$defs/expiry` in place with the five optional members and their ranges (copy the form of `stall_inactive_seconds`);
   - add one new definition `program_floors` (`type: object`, `additionalProperties: false`, the two optional members, `minProperties: 1`). It is shared by the configure request and every program projection.
2. Store schemas: `store/governance-policies.schema.json` (the `expiry` members, if the store schema spells them out rather than referencing common) and `store/governance-programs.schema.json` (optional `floors`).
3. `program.configure` HTTP request schema: optional `floors` (`$ref` `program_floors`). Responses and the program projections in `program.configure`, `program.read` and `program.status` (HTTP and CLI): optional `floors` on the program object. Check each file; edit only those that spell out the program object (several duplicate it, fold 4).
4. `docs/design/slice-1-contracts/surfaces.md`: in the `program.configure` and `program.status` sections (~`:617`, `:632`) state the optional `floors` and that a project in several programs takes the highest floor; next to the `stall_inactive_seconds` row (~`:1574`) list the five new `expiry` members with ranges and defaults.
5. Create freeze row **D95** in `freeze.md` after D94, in the row format of D90–D94: *Add commitments and the absence ladder (agent-bus#114 part 1)*, listing this WP's schema files and the dated clause "2026-12-21, commitments WP01: optional `expiry` thresholds and program `floors`; omission keeps every digest". Later WPs append to this row. Regenerate `freeze-rows.txt` (`go test ./internal/contracttest/gates -run '^TestFreezeRows' -update-freeze-rows`).
6. The wake common-definition pin (`internal/wake/tools_test.go:138`, today 69) moves by the measured count (+1 for `program_floors`). `TestToolSchemaBundles` will fail for the `program_status` tool because its output bundle embeds `cli.program.status.response`: update that tool's baseline entry in `internal/wake/testdata/tool-schema-bundles.json` to the advertised bundle (there is no update flag; dump the advertised bundle with a throwaway local snippet that you do not commit, and paste it in place). No tool is added.

**Validation.** `go run ./cmd/contract-test validate docs/design/slice-1-contracts` is green; `go test ./internal/wake ./internal/contracttest/...` is green.

### Subtask T002 – Policy expiry members

**Steps.**
1. `core.Expiry` (`internal/core/types.go:77-87`) gains five `int` fields with `json:"…,omitempty"` (zero means "not set"; the manager applies defaults later).
2. `expiryShape` (`internal/governance/shapes.go:36-39`): five optional members with the ranges above, using the shape helpers the existing `stall_inactive_seconds` member uses.
3. `frozen.go:344`: add the five members with `opt(...)` beside `stall_inactive_seconds` in the format-3 `governance/policies` change (in place; format stays 3).
4. `internal/core` is part of the **exact** `contract` budget: set it to the measured value in this commit (estimate +5).

**Validation.** A policy export without the new members decodes and re-digests byte-identically (T005 proves it).

### Subtask T003 – Program floors and `ProgramFloors`

**Steps.**
1. In `internal/governance/programs.go`, the configure request struct and governance's `ProgramView` add `Floors *ProgramFloorsView \`json:"floors,omitempty"\`` (name as you see fit) with two `omitempty` int members. `digestOf(req)` must stay unchanged for a request without floors.
2. The runtime program record shape gains optional `floors` with the ranges above and `minProperties` 1 semantics (an empty `floors` object is `request_invalid`).
3. `frozen.go:108`: the format-3 `governance/programs` change gains `opt("floors", …)`.
4. Add one exported read: `ProgramFloors(tx *storage.Tx, project string) (unresponsiveWindows, leadAbsentSeconds int, err error)` — the maximum of each floor over every program whose `projects` contains the project; 0 when none. Scan `governance/programs` once. This is the only floor logic in governance; the `max(policy or default, floor)` rule lives in manager (P3, research F-12).
5. **Integration check:** `ProgramFloors` gets its live caller in WP05 (manager thresholds). In this WP, say so in the commit message; the read is part of the WP01→WP05 seam named in the plan, not dead code. Do not add a test function for it; `lead-absent` (WP06) owns the effective-max behaviour.

### Subtask T004 – Floors through `program.status` (post-plan fold 4)

**Steps.**
1. `internal/membership/standing.go:20` `ProgramView` gains the same optional `Floors` member (`omitempty`), so `program.status` (`standing.go:268`) returns it.
2. `internal/api/wire.go:197-204` `programViews.Program`: copy governance's floors into membership's view.
3. Grep for any other projection of a program (`program.read`, program notices) and propagate the member where the response schema now allows it. A projection that does not carry floors must not claim to.

**Validation.** The `program-floors` vector reads the floors back through `program.status`.

### Subtask T005 – Governance digest table rows

**Steps.** In `TestCanonicalPolicyDigests` (`internal/governance/digest_test.go:13`) add table rows, each naming its risk:
- a policy with all five new members is accepted and digests canonically (risk: a member rejected by the shape);
- a policy without them has the same digest as before this WP (risk: a missing `omitempty` notifies every holder);
- out-of-range values are refused (one row at a boundary, e.g. `commitment_unresponsive_windows: 101`).
No new top-level test function.

### Subtask T006 – Owning vector `program-floors`

**Steps.** Add vector **`program-floors`** to `docs/design/slice-1-contracts/vectors/program.json` (follow the existing program vectors and their operator setup):
1. `program.configure` with `floors {commitment_unresponsive_windows: 4, lead_absent_seconds: 900}` → ok; the response program shows the floors.
2. `program.status` as a member (and as the operator) shows the floors (fold 4).
3. Re-configure the same program without `floors` → the floors are gone, and the digest equals the digest of a program configured without floors from the start (risk: digest drift).
4. `floors: {}` → `request_invalid`; `commitment_unresponsive_windows: 0` → `request_invalid`.
Add the ID to `frozen-vector-ids.txt`; `program.json` is already indexed in `contract-tests.md` (add a line only if the index lists vector IDs).

### Subtask T007 – Size gate and validation

**Steps.**
1. Measure (`go test -count=1 -v -run TestSizeGate ./internal/buildgate`). Expected: governance +30–40 (cap 1396 has 16 headroom: raise by the measured overshoot only), `contract` exact (+5), storage +2, membership +2–4, api +1–2. Raise each cap you exceed by the measured delta with a `// commitments WP01: …` reason, in the same commit as the growth.
2. Run the full validation list in the rules below, including the all-ci vector gate (a store shape and a frozen shape changed).

## Sanctioned shared edits

None beyond `owned_files`: this WP is the first editor of every shared contract file and owns them (later WPs edit them as sanctioned shared edits). Do not edit `README.md` in this WP.

## Test Strategy

Owning checks: vector `program-floors`; rows in `TestCanonicalPolicyDigests`. The existing slice-1, 4a and 5 suites are the FR-001 ratchet.

## Risks & Mitigations

- **Digest drift** notifies every policy and program holder: `omitempty` everywhere; T005 and T006 step 3 assert unchanged digests.
- **Floors not visible to members**: fold 4 propagation; T006 step 2.
- **Downgrade**: an older binary refuses a store holding the new members (`record_corrupt`); recovery is the pre-candidate `controller snapshot` (D85). Say so in the D95 clause; build no compatibility machinery (fold 6).

## Review Guidance

- Every new Go field is `omitempty`; every new schema member optional.
- Floors cover exactly the two operator-facing thresholds (FR-011, C-001).
- `ProgramFloors` takes the maximum across programs; manager (not governance) applies `max(policy or default, floor)`.
- D95 created with this WP's clause; pins regenerated, not hand-edited.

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
spec-kitty agent action implement WP01 --agent claude --mission commitments-01MAB60T
```
