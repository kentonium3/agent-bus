---
work_package_id: WP02
title: Contract text and vectors for the per-class lockout and retired hashes
dependencies:
- WP01
requirement_refs:
- FR-005
- FR-008
- FR-012
- NFR-005
- C-003
- C-004
planning_base_branch: fix/lockout-key
merge_target_branch: fix/lockout-key
branch_strategy: Planning artifacts for this mission were generated on fix/lockout-key. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into fix/lockout-key unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-lockout-key-01M8PPBS
base_commit: cca1ba41b9c15aa5c72f4410bbd561ec3c6975af
created_at: '2026-11-30T17:57:46.474671+00:00'
subtasks:
- T007
- T008
- T009
- T010
- T011
history: []
agent_profile: implementer-ivan
authoritative_surface: docs/design/
create_intent: []
execution_mode: code_change
model: gpt-6.2-sol
owned_files:
- docs/design/slice-1-contracts/surfaces.md
- docs/design/slice-1-contracts/freeze.md
- docs/design/slice-1-contracts/contract-tests.md
- docs/design/slice-1-contracts/vectors/identity-lockout.json
- docs/design/slice-1-contracts/vectors/store.json
- docs/design/slice-5-contracts/surfaces.md
- docs/design/slice-5-contracts/contract-tests.md
- docs/design/slice-5-contracts/vectors/restore.json
- docs/design/slice-5-contracts/vectors/compact.json
- docs/design/data-model.md
- internal/contracttest/gates/testdata/frozen-vector-ids.txt
role: implementer
tags: []
tracker_refs: []
---

# Work Package Prompt: WP02 - Contract text and vectors for the per-class lockout and retired hashes

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile specified in the frontmatter, and behave according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `codex`

If no profile is specified, run `spec-kitty agent profile list` and select the best match for this work package's `task_type` and `authoritative_surface`.

---

## Objective

Record WP01's behaviour in the contract: the slice-1 lockout text, limits and store rows, the renewal sentence, the known limits, a freeze row, contract-tests rows, the data-model row, and vectors that fail without the fix; plus slice-5 restore and compact vectors proving a store with a retired hash entry survives both. Pin every new vector id in the frozen-id list first, so "zero gaps" cannot pass by omission.

## Context

Read `kitty-specs/lockout-key-01M8PPBS/{spec.md,plan.md,contracts/lockout-contract.md}` (the replacement text is drafted there; adapt wording to the surrounding style but keep every rule) and WP01's merged code. Rulings that shape vectors: lead 16:58Z (A/B/C, restore vector), 17:01Z (shared class; a vector where agent failures on a shared route leave an operator-only route open for a valid operator bearer from the same peer), 17:06Z (a vector for the wrong-kind non-reset), 17:19Z (read-route known-limit line; one proof per path for restore and compact with a dangling-target index row).

Vector mechanics: look at `docs/design/slice-1-contracts/vectors/identity-lockout.json` (http steps, `store_write`, harness `server_stop`/`server_start`, `set_time`, `heartbeat_stop`), `docs/design/slice-5-contracts/vectors/restore.json` (snapshot, restore confirmation, restart), `compact.json`, and `internal/contracttest/run/` for step semantics. The lockout record key for a vector peer is now `hex(sha256(<peer subject hash> + "/" + <class>))`, where the peer subject hash is hex sha256 of the address string the harness connects from (the existing expiry vector writes two keys: `12ca17b4…` is sha256("127.0.0.1"); find the source of the second one in the runner before recomputing it).

Overlap (C-004): worker B's R2-4 mission edits other sections of slice-1 `surfaces.md`, `freeze.md` and `contract-tests.md`. Edit only the lockout/identity sections. Your freeze row takes the next free D-number; if B's PR lands first, the orchestrator renumbers at merge.

Go toolchain: `~/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.27.4.linux-amd64/bin/go` if `go` is not on PATH.

## Branch Strategy

- Planning base and final merge target: `fix/lockout-key`. Execution worktree: the lane worktree from `lanes.json` (WP02 shares lane a with WP01 and starts from WP01's approved state).
- Never move the mission branch by hand; never rebase.
- Implementation command (orchestrator): `spec-kitty agent action implement WP02 --agent codex --mission lockout-key-01M8PPBS`

## Owned files

Only frontmatter `owned_files`. Any other file: STOP and report path and reason first.

### Subtask T007: Pin new ids and contract-tests rows

**Steps**:
1. Choose ids (suggested; keep the `identity-lockout-` prefix in slice 1 and the suite prefixes in slice 5): `identity-lockout-class-operator`, `identity-lockout-class-agent`, `identity-lockout-class-shared`, `identity-lockout-class-registration`, `identity-lockout-shared-keeps-operator` (the lead's vector, may be folded into the shared one if it states the same observation), `identity-lockout-known-expired`, `identity-lockout-known-renewed`, `identity-lockout-retired-reissue`, `identity-lockout-durable-clear`, `identity-lockout-wrong-kind`, and slice-5 `rs-retired-hash-after-restore`, `cp-retired-hash-row` (match the real compact prefix).
2. Add them to `internal/contracttest/gates/testdata/frozen-vector-ids.txt` FIRST (existing ids are never renamed or removed; `identity-lockout-all-routes` and `identity-lockout-expiry` stay).
3. Add rows to slice-1 `contract-tests.md` "Peer authentication lockout" table and slice-5 `contract-tests.md` (restore, compact tables), each citing FR ids of this mission (cite as `lockout-key-01M8PPBS#FR-00x` if the tables use foreign ids that way; follow the file's existing citation style) and the D-row.

### Subtask T008: Contract text

**Steps** (slice-1 `surfaces.md` unless noted):
1. Replace the paragraph beginning "On every authenticated route, the server checks lockout" with the per-class rule from `contracts/lockout-contract.md`, including both known limits (the never-valid local bearer; the read-view routes `controller.status` and POST `controller.snapshot` write the counter after the read, so concurrent reads can exceed five).
2. Limits row (~line 314) and the `identity/lockouts` store row (~line 1611): per peer and route class; key description "server-observed peer and route-class subject hash".
3. The sentence that says expired credentials count (find it; the reviewer cites ~line 316): replace with the known-hash rule.
4. The `identity.renew` section: add "The previous bearer stays known to the bus: it authenticates nothing, does not count toward lockout, and its hash cannot be issued again."
5. `freeze.md`: one row recording this mission (FR-001..FR-008, FR-012), the changed key constants in `identity-lockout-expiry`, the restated steps in `identity-lockout-all-routes` (if any step's expectation changes), the new ids, and agent-bus #32 and #44.
6. slice-5 `surfaces.md`: the runbook line saying a revoked agent locks every route (~line 276) → per-class wording; revoked/expired/renewed bearers do not count.
7. `docs/design/data-model.md` `identity/lockouts` row: key "peer and route-class subject hash".

### Subtask T009: Slice-1 vectors (identity-lockout.json, store.json)

Every vector must fail on the pre-WP01 binary. Stop heartbeats (`heartbeat_stop`) before counting so a fixture heartbeat cannot clear a class.
1. Per class (operator, agent, shared, registration): five unknown bearers on that class's routes → the fifth is 401; a valid bearer on a route of the same class gets `busy` with `Retry-After`; valid bearers on a route of each other class from the same peer are admitted.
2. The lead's shared vector: five unknown bearers on a shared route, then a valid operator bearer on an operator-only route is admitted.
3. Known hashes: seed four failures (unknown bearers), present an expired credential (seed `credentials.expires_at` in the past via `store_write` before start, or issue with `expires_in_seconds` and `set_time`) → 401; one unknown → 401 (fifth counted); a valid same-class probe → `busy`. Same with a renewed-away bearer (real `identity.renew` first).
4. Retired re-issue: after a renewal, issuing a credential whose hash equals the predecessor's → `state_conflict`.
5. Durable clear: four unknown, a valid accepted-kind request that is refused later (e.g. invalid query), one unknown (401), a valid same-class probe → admitted. Wrong kind: four unknown on operator-only routes, a valid session bearer on an operator-only route (`forbidden`), one unknown (401), the valid operator probe → `busy`.
6. `identity-lockout-expiry`: recompute both key constants to the operator-class keys (identity.list is operator-only).
7. `identity-lockout-all-routes`: it presents five invalid bearers on `identity.list` (operator class) then expects busy on every authenticated route. Restate it so it expects busy on every operator-class route and NOT busy on other classes (or split: keep the id for the operator class and let the class vectors cover the rest). Record the change in the freeze row.
8. `store.json` `st-lockout-record`: the key is an arbitrary shape fixture; leave it unless the schema check needs a change (it should not).

### Subtask T010: Slice-5 vectors (restore.json, compact.json)

1. `rs-retired-hash-after-restore`: issue an operator-held base or session credential, renew it (real `identity.renew`), snapshot, stop, confirm restore, restart; present the predecessor bearer six times on one operator-only route → each 401, no `busy`; then the newly minted operator bearer on that route is admitted; re-issuing the predecessor hash → `state_conflict`.
2. Compact proof: a store with a renewed credential (so a marker row exists) compacts successfully and the logical digest check passes; afterwards the predecessor still answers 401 without counting.
3. If either path refuses the dangling-target row, STOP and report to the orchestrator; the lead rules before any check changes.

### Subtask T011: Gates

1. `go run ./cmd/contract-test validate docs/design/slice-1-contracts` and `.../slice-5-contracts`.
2. `go build -o bin/agent-bus ./cmd/agent-bus`, then `go run ./internal/buildgate/vectorgate --bin bin/agent-bus --select all-ci --require-zero-gaps docs/design/slice-1-contracts` and the same for slice-5: zero gaps, all pass.
3. `go test ./...` (frozen-id, frozen-field and freeze gates included), `gofmt -l .`, `go run ./cmd/hygiene .`.

## Definition of Done

- T007-T011 recorded done via `spec-kitty agent tasks mark-status`.
- New ids pinned before vectors were judged; every new vector fails on a pre-WP01 binary (state how you checked: e.g. run the new vectors against a binary built from the mission base `2ee22c97` in a scratch worktree, and list the failures).
- Both vectorgates zero gaps; `go test ./...` green.
- No edits outside owned files or outside the lockout/identity sections of the shared docs.

## Risks

- Vector peer keys: compute from the runner's actual address strings, don't guess.
- Heartbeats or fixture traffic clearing a class mid-vector: stop them first.
- Merge overlap with worker B (freeze.md rows table).

## Reviewer Guidance

- Each new vector's decisive observation (busy vs admitted) is the one that differs with and without the fix.
- The surfaces text states both known limits and the persisted-clear rule with the effective-kind condition.
