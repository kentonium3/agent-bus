---
work_package_id: WP08
title: 'status: declarations (Deps, beats, retention views, StatusData, Service)'
dependencies:
- WP05
- WP06
requirement_refs:
- FR-002
- FR-005
planning_base_branch: feat/slice-5-status-operations
merge_target_branch: feat/slice-5-status-operations
branch_strategy: Planning artifacts for this mission were generated on feat/slice-5-status-operations. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/slice-5-status-operations unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-slice-5-status-operations-01M8MM1N
base_commit: 9bacd3c1f5282e5142c9d8600d966a2cc3668de8
created_at: '2026-11-29T23:17:27.017538+00:00'
subtasks:
- T033
- T034
- T035
agent: codex
history: []
agent_profile: implementer-ivan
authoritative_surface: internal/status/
create_intent:
- internal/status/types.go
- internal/status/types_test.go
execution_mode: code_change
model: gpt-6.2-sol
owned_files:
- internal/status/api.go
- internal/status/types.go
- internal/status/types_test.go
role: implementer
tags: []
tracker_refs: []
---

# WP08: status: declarations (Deps, beats, retention views, StatusData, Service)

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile specified in the frontmatter, and behave according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `codex`

If no profile is specified, run `spec-kitty agent profile list` and select the best match for this work package's `task_type` and `authoritative_surface`.

---

## Objective

Declare, in `internal/status`, every type that the slice-5 status component exposes or consumes, so WP11
(heartbeats, counters, retention, maintenance) and WP12 (`controller.status`, the page) implement against a
fixed shape, and `internal/api` (WP13) wires real dependencies into `status.Deps`. No behaviour beyond
constructors and small pure helpers.

## Context

- This WP exists to break a dependency cycle (R1-18, R2-11): WP11 and WP12 both build on these types, and
  the types name `*platform.Logger` (WP05) and `storage.MigrationView` (WP06), so this WP depends on both.
- Current code: `internal/status/api.go` declares an empty `Deps struct{}`, `Service{owned, clock, deps}`,
  `New(owned, clock, deps) *Service`, `Ops()`, `Families()`. `internal/api/wire.go` calls
  `status.New(store.Owner("status"), clock, status.Deps{})`. Keep `New`'s signature unchanged so `wire.go`
  still compiles; WP13 fills the `Deps` fields.
- `status.Families()` already registers `status/observations` and `status/counters`
  (`store.status.counters:1`, frozen schema; slice 5 writes its first real rows in WP11).
- The `controller.status` result sections are defined by WP02's schemas (merged before you start):
  `docs/design/slice-5-contracts/schemas/http/controller.status.response.schema.json` (and the CLI one).
  READ THEM FIRST. `StatusData` must marshal to exactly the schema's `data` object: sections `server`,
  `store`, `components`, `counters`, `families`, `retention`, `migrations`, `sessions`, `stalled_pending` (names and
  members as the schema states; the schema wins over this prompt). JSON tags are snake_case.
- Heartbeat semantics (FR-005, CR-S5-2: in memory only): components `api`, `sweeper`, `maintenance`;
  intervals `api` 30 s, `sweeper` `manager.SweepInterval` (250 ms, `internal/manager/api.go`),
  `maintenance` 30 s; states `fresh` (last beat OK and younger than three intervals), `failing` (last beat
  carried an error outcome), `stale` (older than three intervals), `unknown` (never observed; never `ok`).
- Retention rules (FR-012): `superseded_observation` 7 days, `replay_receipt` 24 h,
  `settled_reservation` 7 days. Item 7 (kentonium3/agent-bus#12): a pending delivery older than 300 s for an
  `idle` or `working` session is listed by session with count and oldest time.
- Size: status is at 280 of 1,600. Budget for this WP: about 70 non-test lines.

Frozen declarations (plan.md "status (WP08 declares; WP11, WP12 implement)"):

```go
type Deps struct {
    Sessions   func(*storage.Tx) (SessionCounts, error)
    Ended      func(*storage.Tx) ([]string, error)            // ids of left or retired sessions
    Pending    func(tx *storage.Tx, before time.Time) ([]PendingGroup, error)
    Migrations func(*storage.Tx) ([]storage.MigrationView, error)
    Logger     *platform.Logger
    Server     ServerInfo
    Root       string                                         // counters carry file only
    Ready      func() error                                   // in-process health.ready read, passed in by WP13;
                                                              // WP11's Maintain calls it to beat `api`
    FileBytes  func() (int64, error)                          // WP06 Store.FileBytes, passed in by WP13
    ReopenTime func() time.Duration                           // WP07 Store.ReopenTime, passed in by WP13
}
type SessionCounts struct{ Idle, Working, Gone, Left, Retired int }
type PendingGroup struct { Session, Project, Role string; Count int; Oldest time.Time }
type Beat struct { Component string; At time.Time; Interval time.Duration; OK bool; Code string }
type BeatView struct { Beat; State string }
type RetentionRule struct { Name string; Age time.Duration }
type RetentionView struct { RetentionRule; LastRun *time.Time; Deleted uint64 }
type StatusQuery struct { Family, After string; Limit int }
type StatusData struct { /* sections defined by WP02's schema */ }
type Service struct { /* owned, clock, deps, beats, counters, retention */ }
```

## Boundaries

- PUBLIC repo: no hosts, machines, tailnet names, IPs (documentation ranges only), personal paths, accounts, emails, session ids, secrets or tokens.
- Never print the process environment (no env, printenv, set, export -p, full `go env`, os.Environ dumps).
- Wait on background jobs by PID (`wait $pid`), never `pgrep -f`.
- Edit only the WP's owned files, plus sanctioned edits the prompt names. No git writes, no spec-kitty, no network (modules are cached). Go is `GOTOOLCHAIN=go1.27.4`.
- The product binary links only bbolt and golang.org/x/sys. Never touch the live bus suite.
- Review-finding ids are written R<n>-<k>; never a bare `#N` (issues are repo-qualified, e.g. kentonium3/agent-bus#12).
- If you would exceed your component's size gate, or need any edit outside your owned files that this prompt does not sanction, STOP and report; do not work around it.
- No `StatusData` member may carry a filesystem path, bearer, hash, retry key or message body. `Deps.Root`
  is unexported in output (no JSON tag; used only for the carry file). Do not import `internal/manager`
  (status may not; write the 250 ms sweeper interval as a constant here with a comment naming
  `manager.SweepInterval`, and WP13 passes the real value if needed).
- Do not change `status.New`'s signature, `Ops()` or `Families()`; do not touch `observations.go`.

## Branch Strategy

Planning branch and final merge target: `feat/slice-5-status-operations`. Coordination branch:
`kitty/mission-slice-5-status-operations-01M8MM1N`. The execution worktree is allocated per computed lane
from `lanes.json`. Never rebase a lane (on "Rebase before review", merge the mission branch into the lane
instead, spec-kitty/spec-kitty#7927); never move the mission branch.

Implementation command (run by the orchestrator, not by the implementer):
`spec-kitty agent action implement WP08 --agent codex --mission slice-5-status-operations-01M8MM1N`

### Subtask T033: Deps and the input types (api.go, types.go)

**Purpose**: the injected reads and the value types the reads return.

**Steps**:
1. `internal/status/api.go`: replace the empty `Deps` with the frozen fields above (imports `time`,
   `platform`, `storage`). Keep `New` as is.
2. `internal/status/types.go`: `SessionCounts`, `PendingGroup`, `ServerInfo` (members the schema's `server`
   section needs: expected `Version string`, `StartedAt time.Time`, `Ready bool`; confirm in the schema),
   `Beat`, `BeatView`, `RetentionRule`, `RetentionView`, `StatusQuery`.
3. Constants: `const (BeatFresh = "fresh"; BeatFailing = "failing"; BeatStale = "stale"; BeatUnknown =
   "unknown")`; the component names `api`, `sweeper`, `maintenance` with their intervals (30 s, 250 ms, 30 s);
   `PendingStall = 300 * time.Second`; and `var RetentionRules = []RetentionRule{{"superseded_observation",
   7 * 24 * time.Hour}, {"replay_receipt", 24 * time.Hour}, {"settled_reservation", 7 * 24 * time.Hour}}` in
   THIS order (the order WP02's schema, WP11's passes and WP12's report use). This is the ONLY declaration;
   WP11 and WP12 use it and never redeclare it.
4. One pure helper (so WP11 and WP12 agree on states): `func BeatState(b *Beat, interval time.Duration,
   now time.Time) string`, precedence in this order: nil → `unknown`; `now.Sub(b.At) > 3*interval` →
   `stale`; `!b.OK` → `failing`; else `fresh`. (An old failing beat is `stale`.) WP11 and WP12 call this
   helper and never re-implement the rule.

**Files**: `internal/status/api.go` (~10 lines changed), `internal/status/types.go` (new, ~45 lines).

**Validation**: `go build ./...` (wire.go still compiles with `status.Deps{}`).

### Subtask T034: StatusData and the Service fields

**Purpose**: the result shape (FR-002) and the in-memory state WP11 owns.

**Steps**:
1. `types.go`: `StatusData` with one Go struct per schema section (`StatusServer`, `StatusStore`,
   `StatusComponent`, `StatusCounter`, `StatusFamily`, `StatusRetention`, `StatusMigration` (or reuse
   `storage.MigrationView` directly if its JSON matches the schema's item), `StatusStalled`), each with JSON
   tags exactly matching the schema's member names, `required` members never `omitempty`, nullable members
   as pointers. Include the paged family-metadata member the schema defines for `--family`/`--after`/`--limit`
   (items are `storage.RecordMeta` common fields only, plus `next`).
   Times are strings in the contract format; give the structs `string` time members and let WP12 format
   with `contract.FormatTime`, or use `time.Time` with a documented marshal; pick what makes the schema
   validate and say which in a comment.
2. `api.go`: extend `Service` with the unexported fields WP11 needs, declared but unused here:
   `mu sync.Mutex`, `beats map[string]Beat`, `pending map[string]uint64` (unflushed counter increments),
   `carry *carryBatch` (declare `type carryBatch struct{ ID string; Counts map[string]uint64 }` in
   types.go), `retention map[string]RetentionView`, `flushGeneration uint64` (the generation recorded when
   `FlushCounters` is called at the start of a write transaction; the store's single writer makes one value
   enough), and `intervals struct{ Beat, RetentionFirst, Retention time.Duration }` (defaults 30 s, 5 s,
   600 s; tests override them). `New` initializes the maps and the default intervals. WP11 cannot edit this
   file, so every piece of state WP11 needs is declared here (WP11 stops and reports if one is missing).
   `Deps` also carries `FileBytes` and `ReopenTime` (above): status holds only an `Owned` handle, so WP13
   passes these two functions in for the store section.
3. Do not implement any method of WP11 or WP12 (`Beat`, `Count`, `Status`, …); no stubs for them.

**Files**: `internal/status/types.go` (~25 more lines), `internal/status/api.go` (~8 lines).

**Validation**: `go vet ./internal/status` (unused struct fields are allowed).

### Subtask T035: types_test.go

**Purpose**: pin the shapes against the contract before WP11 and WP12 build on them.

**Steps**:
1. `BeatState` table: nil, OK fresh, OK at exactly 3 intervals (fresh), 3 intervals + 1 ms (stale), not OK
   (failing) for each component interval.
2. Build a fully populated `StatusData` by hand (one item per list, no paths) and marshal it; validate the
   result as the `data` member of a full envelope against
   `docs/design/slice-5-contracts/schemas/http/controller.status.response.schema.json` using the test-only
   `github.com/santhosh-tekuri/jsonschema/v6` (pattern: `internal/membership/choices_test.go`; resolve
   `$ref`s to `common.schema.json` and `envelope.schema.json` from the slice-5 package directory). If the
   schema needs the envelope around `data`, build a minimal valid envelope in the test.
3. Marshal a zero-valued `StatusData` with empty lists: lists are `[]`, never `null`, where the schema
   requires arrays (initialize in a `NewStatusData()` helper if needed, counted in the budget).
4. `Rules` order and ages exactly as stated; `PendingStall == 300*time.Second`.

**Files**: `internal/status/types_test.go` (new, ~100 lines).

**Validation**: `GOTOOLCHAIN=go1.27.4 go test -count=1 ./internal/status/...`.

## Acceptance

Each command needs only this WP's declared dependencies (WP05, WP06; they bring WP04 and its contracts)
plus `main`:

```sh
GOTOOLCHAIN=go1.27.4 go build ./...
GOTOOLCHAIN=go1.27.4 go vet ./...
GOTOOLCHAIN=go1.27.4 go test -count=1 ./internal/status/...
GOTOOLCHAIN=go1.27.4 go test -count=1 -run 'TestSizeGate|TestImportGraph|TestLinkedModules' ./internal/buildgate
```

No acceptance step needs a WP that is not in `dependencies`. status must stay ≤ 1,600 (expected ~350).

## Definition of Done

- `Deps`, the value types, constants, `BeatState`, `StatusData` and the `Service` fields exist as frozen.
- A populated `StatusData` validates against WP02's `controller.status` response schema in a test.
- `status.New` signature unchanged; `internal/api` builds unmodified.
- Each of T033 to T035 recorded with `spec-kitty agent tasks mark-status <Txxx> --status done`.

## Risks

- **Schema mismatch** with WP02: mitigated by validating against the real file.
- **Import cycle**: status importing manager or api. Mitigation: constants here; only `platform`,
  `storage`, `contract`, `core`, `api/op` imports (the allowed server edges).
- **Scope creep** into WP11/WP12 behaviour: declarations only.

## Reviewer Guidance

Reviewer: Claude (Sonnet), at most 2 review rounds (charter lean rule: a finding is a blocker only if it is likely in normal use, or could lose or corrupt data, leak a secret, or cause a security failure; any other edge case is a note with a one-line handling).

- Check every frozen declaration is present with the stated names and types (WP11, WP12, WP13 rely on them).
- Check the schema-validation test uses WP02's real schema file and a populated value.
- Check no output member can carry a path, secret, hash or body, and `Deps.Root` is never marshalled.
- Check no method of WP11/WP12 is stubbed here.
