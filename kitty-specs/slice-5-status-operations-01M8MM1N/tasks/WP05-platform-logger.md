---
work_package_id: WP05
title: 'platform: structured logger with registered value sets'
dependencies:
- WP04
requirement_refs:
- FR-007
planning_base_branch: feat/slice-5-status-operations
merge_target_branch: feat/slice-5-status-operations
branch_strategy: Planning artifacts for this mission were generated on feat/slice-5-status-operations. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/slice-5-status-operations unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-slice-5-status-operations-01M8MM1N
base_commit: b6055ee6630fd7b0735a6052aa8cf67cf474fd67
created_at: '2026-11-29T23:09:13.044312+00:00'
subtasks:
- T021
- T022
- T023
agent: codex
history: []
agent_profile: implementer-ivan
authoritative_surface: internal/platform/
create_intent:
- internal/platform/log.go
- internal/platform/log_test.go
execution_mode: code_change
model: gpt-6.2-sol
owned_files:
- internal/platform/log.go
- internal/platform/log_test.go
role: implementer
tags: []
tracker_refs: []
---

# WP05: platform: structured logger with registered value sets

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile specified in the frontmatter, and behave according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `codex`

If no profile is specified, run `spec-kitty agent profile list` and select the best match for this work package's `task_type` and `authoritative_surface`.

---

## Objective

Add `internal/platform/log.go`: a small structured logger that writes exactly one JSON object per line,
valid against the slice-5 log line schema `local.log-line:1`, and that can only ever emit values from
registered sets or typed numbers, so no secret, key, request value or path can reach a log line.

## Context

- Slice 5 adds structured logs to `controller run` (FR-007). CR-S5-5 (approved) records that
  `controller run`'s stderr carries the server log stream; the logger itself only writes to the
  `io.Writer` it is given. `internal/api` (WP13) creates it on `os.Stderr` and calls it for start, ready,
  each request outcome (including early refusals, transport errors and panics), each rule applied
  (`rule_applied`), each retention run and shutdown. `internal/status` (WP11) calls it after each retention
  commit and each maintenance pass. WP08 names `*platform.Logger` in `status.Deps`, so the type and its
  method set below are a FROZEN interface: do not rename or reshape them.
- Design reason (research R12): a key allowlist (e.g. `log/slog` with filtered keys) still lets arbitrary
  values through. So every string field is checked against a registered value set given at construction,
  and an unregistered value is REPLACED, never written. Numbers are typed `int64` fields.
- The schema is `docs/design/slice-5-contracts/schemas/local/log-line.schema.json`, written by WP02 and
  merged before you start (WP04 is your dependency and depends on WP02). READ IT FIRST: its member names,
  required set, enums (level, event, component), timestamp pattern and the replacement token for
  unregistered values are authoritative. Where this prompt and the schema differ, the schema wins; record
  the difference in your WP notes.
- Import rule: `internal/platform` may import only the standard library (and `golang.org/x/sys` in OS
  files). It must NOT import `internal/contract` (`TestImportGraph` rejects it; see
  `checkPlatformStubImport` in `internal/buildgate/gates_test.go`). So format the timestamp yourself:
  UTC, millisecond precision, `2006-01-02T15:04:05.000Z` (the same form as `contract.FormatTime`).
- Existing platform types to reuse: `platform.Clock` (`interface{ Now() time.Time }`, `internal/platform/api.go`)
  and `platform.SystemClock`.
- Size: platform is at 910 of its 1,140 gate. Budget for this WP: about 80 non-test lines.

Frozen interface (from plan.md "platform (WP05)"):

```go
type Registry struct{ Events, Components, Operations, Rules, Codes []string }
type Fields struct {
    Operation, Status, Code, Rule string
    DurationMS, Count, Generation int64
}
func NewLogger(w io.Writer, clock Clock, reg Registry) *Logger
func (l *Logger) Log(level, component, event string, f Fields)
```

## Boundaries

- PUBLIC repo: no hosts, machines, tailnet names, IPs (documentation ranges only), personal paths, accounts, emails, session ids, secrets or tokens.
- Never print the process environment (no env, printenv, set, export -p, full `go env`, os.Environ dumps).
- Wait on background jobs by PID (`wait $pid`), never `pgrep -f`.
- Edit only the WP's owned files, plus sanctioned edits the prompt names. No git writes, no spec-kitty, no network (modules are cached). Go is `GOTOOLCHAIN=go1.27.4`.
- The product binary links only bbolt and golang.org/x/sys. Never touch the live bus suite.
- Review-finding ids are written R<n>-<k>; never a bare `#N` (issues are repo-qualified, e.g. kentonium3/agent-bus#12).
- If you would exceed your component's size gate, or need any edit outside your owned files that this prompt does not sanction, STOP and report; do not work around it.
- This WP sanctions NO out-of-map edit. Do not edit the log-line schema; if it is wrong, STOP and report.

## Branch Strategy

Planning branch and final merge target: `feat/slice-5-status-operations`. Coordination branch:
`kitty/mission-slice-5-status-operations-01M8MM1N`. The execution worktree is allocated per computed lane
from `lanes.json`. Never rebase a lane (on "Rebase before review", merge the mission branch into the lane
instead, spec-kitty/spec-kitty#7927); never move the mission branch.

Implementation command (run by the orchestrator, not by the implementer):
`spec-kitty agent action implement WP05 --agent codex --mission slice-5-status-operations-01M8MM1N`

### Subtask T021: Types and constructor

**Purpose**: declare the frozen types and build the lookup sets once.

**Steps**:
1. Create `internal/platform/log.go` (package `platform`, imports `encoding/json` or a hand-written encoder,
   `io`, `sync`, `time`).
2. Declare `Registry` and `Fields` exactly as above (exported, in this order).
3. Declare `type Logger struct` with unexported fields: `mu sync.Mutex`, `w io.Writer`, `clock Clock`, and one
   `map[string]bool` (or sorted slice) per registered set: events, components, operations, rules, codes.
4. `NewLogger(w, clock, reg)`: copy every set into its own map (never keep the caller's slices); a nil
   `clock` means `SystemClock{}`. A nil `*Logger` must be safe: `(*Logger)(nil).Log(...)` is a no-op (WP08's
   `Deps.Logger` may be nil in unit tests of other packages).
5. Fixed sets owned by the logger, not the registry: `level` is one of `info`, `warn`, `error`; `status` is
   one of the catalogue statuses `ok`, `refused`, `uncertain`. Take the exact values from the schema.

**Files**: `internal/platform/log.go` (new, ~30 lines for this subtask).

**Validation**: compiles; `go vet ./internal/platform`.

### Subtask T022: Log writes one checked line

**Purpose**: emit exactly one JSON line per call, with only registered or typed values.

**Steps**:
1. `Log(level, component, event string, f Fields)`:
   - `schema_version` = 1 (first member); `at` = `l.clock.Now().UTC()` formatted `2006-01-02T15:04:05.000Z`
     (the common time format; confirm against the schema's `$ref`).
   - `level`, `component`, `event`: if the value is not in its set, write the schema's replacement token
     `unregistered` (WP02's schema admits it in every string enum). Never write the original value anywhere.
   - `operation`, `status`, `code`, `rule`: written only when non-empty; each checked against its set
     (operations, the fixed status set, codes, rules) and replaced the same way when unregistered.
   - `duration_ms`, `count`, `generation`: written only when the schema says so (if the schema makes them
     optional, omit zero values; if a member is required, always write it). Negative numbers are clamped to 0.
   - Member names and order: exactly as WP02's schema lists them: `schema_version`, `at`, `level`,
     `component`, `event`, `operation`, `status`, `code`, `rule`, `duration_ms`, `count`, `generation`.
2. Build the whole line (JSON object + `\n`) in a buffer and write it with ONE `w.Write` call under
   `l.mu`, so concurrent callers never interleave partial lines.
3. A write error is ignored (logging must never fail or block a request); do not retry, do not panic.
4. Because every string is either from a registered set or the replacement token, JSON escaping is
   trivially safe, but still encode with `encoding/json` string escaping (registered values are
   developer-supplied and could contain a quote by mistake).

**Files**: `internal/platform/log.go` (~45 lines for this subtask).

**Validation**: unit tests in T023.

### Subtask T023: Tests: schema validity, replacement, no secret markers, concurrency

**Purpose**: prove FR-007's guarantees at the platform layer.

**Steps** (all in `internal/platform/log_test.go`, package `platform`):
1. **Schema validity**: compile `docs/design/slice-5-contracts/schemas/local/log-line.schema.json` with the
   test-only `github.com/santhosh-tekuri/jsonschema/v6` (already in `go.mod`; see
   `internal/membership/choices_test.go` for the compile-and-validate pattern; locate the file from the
   module root by walking up to `go.mod`, as other tests do). Emit one line per event in a small registry
   (`start`, `ready`, `request`, `rule_applied`, `retention_run`, `snapshot`, `beat_failed`,
   `transport_error`, `request_panic`, `shutdown`: exactly the schema's enum) and validate every line,
   including lines carrying the `unregistered` token.
2. **Replacement**: register `Operations: ["message.send"]`; log `Operation: "message.send"` (kept) and
   `Operation: "abk_SECRETMARKER"`, `Code: "/example/path/store.db"`, `component: "nope"` (each replaced by
   the token). Assert the raw output contains neither `SECRETMARKER` nor `/example/path`.
3. **Secret-marker sweep**: for a table of hostile inputs (a bearer-looking string, a retry key, a JSON
   fragment with a quote, a newline, a Windows path `C:\\example\\x`), every emitted line is exactly one line,
   parses as JSON, validates, and contains none of the input bytes.
4. **Numbers**: `DurationMS: -5` writes 0; large values round-trip.
5. **Clock**: a fixed fake clock gives the exact `at` string (e.g. `2026-01-02T03:04:05.006Z`).
6. **Concurrency**: 32 goroutines × 100 `Log` calls into a `bytes.Buffer` guarded by the logger; split the
   output by `\n`; 3,200 lines, each valid JSON. Run with `-race` locally if available.
7. **Nil logger**: `var l *Logger; l.Log("info", "api", "ready", Fields{})` does not panic.

**Files**: `internal/platform/log_test.go` (new, ~150 lines).

**Validation**: `GOTOOLCHAIN=go1.27.4 go test ./internal/platform/ -run 'Log' -count=1`.

## Acceptance

Each command needs only this WP's declared dependency (WP04, which brings WP01 to WP03) plus `main`:

```sh
GOTOOLCHAIN=go1.27.4 go build ./...
GOTOOLCHAIN=go1.27.4 go vet ./...
GOTOOLCHAIN=go1.27.4 go test -count=1 ./internal/platform/...
GOTOOLCHAIN=go1.27.4 go test -count=1 -run 'TestSizeGate|TestImportGraph|TestLinkedModules' ./internal/buildgate
```

No acceptance step needs a WP that is not in `dependencies`. platform must stay ≤ 1,140 (expected ~990).

## Definition of Done

- `Registry`, `Fields`, `NewLogger`, `Logger.Log` exist with exactly the frozen signatures.
- Every emitted line validates against `local.log-line:1`; unregistered values are replaced; no input byte
  of a hostile value appears in output; lines never interleave.
- platform imports nothing outside the standard library; `TestImportGraph` and `TestSizeGate` pass.
- Each of T021, T022, T023 recorded with `spec-kitty agent tasks mark-status <Txxx> --status done`.

## Risks

- **Schema drift**: WP02's schema may name members or the replacement token differently. Mitigation: the
  schema wins; the test validates against the real file, so drift fails loudly.
- **Import edge**: reaching for `contract.FormatTime` breaks `TestImportGraph`. Mitigation: own formatter.
- **Hidden leak through `event`**: callers may pass dynamic text as `event`. Mitigation: `event` is
  checked like every other string.

## Reviewer Guidance

Reviewer: Claude (Sonnet), at most 2 review rounds (charter lean rule: a finding is a blocker only if it is likely in normal use, or could lose or corrupt data, leak a secret, or cause a security failure; any other edge case is a note with a one-line handling).

- Confirm no code path writes a caller string that was not found in a registered set.
- Confirm one `Write` per line under the mutex, and a nil logger is a no-op.
- Confirm the test validates against the real slice-5 schema file, not an inline copy.
- Confirm the exported surface matches the frozen interface exactly (WP08, WP11, WP13 depend on it).
