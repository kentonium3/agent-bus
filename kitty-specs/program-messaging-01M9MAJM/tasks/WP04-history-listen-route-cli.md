---
work_package_id: WP04
title: Program history and listen, route, CLI and harness hold; full slice gates
dependencies:
- WP03
requirement_refs:
- FR-005
- FR-006
- FR-013
- NFR-001
- NFR-004
- NFR-006
- SC-001
- SC-002
- SC-004
planning_base_branch: feat/program-messaging
merge_target_branch: feat/program-messaging
branch_strategy: Planning artifacts for this mission were generated on feat/program-messaging. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/program-messaging unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-program-messaging-01M9MAJM
base_commit: 36d5d0df9070a5c2e8787c97239203f2ca6789f2
created_at: '2026-12-12T09:57:26.104106+00:00'
subtasks:
- T023
- T024
- T025
- T026
- T027
- T028
agent: codex
history:
- at: '2026-12-12T06:06:47Z'
  actor: claude-opus-5.5 (tasks author)
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: internal/messaging/
create_intent:
- internal/messaging/program_read.go
- internal/messaging/program_read_test.go
execution_mode: code_change
model: gpt-6.2-sol
owned_files:
- internal/messaging/program_read.go
- internal/messaging/program_read_test.go
- internal/storage/scan.go
- internal/storage/scan_test.go
- internal/api/op/op.go
- internal/api/routes_test.go
- internal/cli/commands.go
- internal/cli/slice2.go
- internal/cli/client.go
- internal/cli/client_test.go
- internal/cli/commands_test.go
- internal/cli/grammar_test.go
- internal/contracttest/run/timing.go
- internal/contracttest/run/harness.go
- docs/design/slice-5-contracts/schemas/local/log-line.schema.json
- docs/design/slice-5-contracts/schemas/http/controller.status.response.schema.json
- docs/design/slice-5-contracts/schemas/cli/controller.status.response.schema.json
- internal/contracttest/gates/testdata/slice4b-contract-pins.txt
role: implementer
tags: []
tracker_refs: []
---

# WP04: Program history and listen, route, CLI and harness hold; full slice gates

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile specified in the frontmatter, and behave according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `codex`

If no profile is specified, run `spec-kitty agent profile list` and select the best match for this work package's `task_type` and `authoritative_surface`.

---

## Objective

Add the shared program history read `program.read` (GET `/v1/program/read`, `--after`, `--limit`, `--wait`) with an access check on **every** snapshot including held reads, register its route and slice-5 enums, add the CLI commands (`agent-bus program read`, `agent-bus message send --program P` with `--to` optional), extend the CLI socket deadline, and teach the contract harness to hold `/v1/program/read` for the two listen vectors. Then run the **full** slice-1, slice-4 and slice-5 vectorgates green (WP03 and WP04 joined).

**Requirement refs (owned here):** FR-005, FR-006, FR-013 (held-read revocation), NFR-001 (held read), NFR-004, NFR-006, SC-001, SC-002 (history, listen, CLI), SC-004.

## Context

Read first (under `kitty-specs/program-messaging-01M9MAJM/`): `research.md` R-b, R-f (history, listen, CLI deadline, harness), `data-model.md` "State transitions" (`read (program)`), `contracts/contracts-plan.md` (`program.read` schema rows, slice-5 row, `msg-program-history`, `-listen`, `-held-revoked`, `-three-projects`, `-access`, `-isolation`, "Active-vector lists and shared pins"), `plan.md` test budget (NFR-004 ownership) and `quickstart.md` "Real-binary vectors".

WP01 wrote `schemas/http/program.read.request.schema.json`, `http/program.read.response.schema.json`, `cli/program.read.response.schema.json`, the surfaces route and CLI rows, D83 and D86, and the vectors. WP02 built `access()` (read mode) and `programOf()`. WP03 built send/reply and the gates.

Grounding (base `98388b5`; confirm before editing):
- `internal/messaging/read.go:12-22` `readShape` (patterns for `limit`, `wait_seconds`, `after`) and `readWait`; `:29-85` the page shape `{items, more, cursor}`.
- `internal/messaging/messages.go:203-208` `messageView` (no retry key or intent digest; safe to project).
- `internal/api/longpoll.go:14-27` `emptyPoll` requires an `items` array; `:29-66` the long poll reruns the whole snapshot on each notifier wake and is capped at 60 s.
- `internal/api/op/op.go:107-109` comment "Wait is only for message.read".
- `internal/api/routes_test.go:11` `TestTransportTable`, rows around `:52` and `:67-68`.
- `internal/api/logops_test.go:30` `TestRoutedOperationLogSchema` checks every route's operation name against `slice-5-contracts/schemas/local/log-line.schema.json` (its operation enum lists `message.read` at `:53`, `program.configure`/`program.status` at `:58-59`).
- `internal/storage/scan.go:12-14` `Scan` (prefix), `:42-44` `ScanTo` (upper bound), `:46-83` `scan`.
- `internal/cli/commands.go:65-120` `define` (option specs, `wait` → `wait_seconds` at `:112-113`); `:222-224` `message.send`, `message.reply`, `message.read`. The spec form for an optional repeated option is `[name:V]...` (the `...` **outside** the bracket): `define` strips a trailing `...` before trimming the brackets (`:76-77`), and `message.ack` already uses `[delivery:D]...` (`:225`). `[name:V...]` would not parse as repeated.
- `internal/cli/commands_test.go:61` lists every command's options in order (exhaustive: `len(rows) != len(commands)` fails) and asserts `len(resultShapes) == 48` (`:113`); `grammar_test.go:13` `TestGrammar` table.
- `internal/cli/slice2.go:3-18` slice-2 commands and the CLI result-shape registration from `readResultSchema("cli", op)`.
- `internal/cli/client.go:151-156` the socket deadline is extended only for `message.read`; `client_test.go:350` `TestLongPollDeadline`.
- `internal/contracttest/run/timing.go:89-145` `sendVectorHTTP` holds only `/v1/message/read` and only for `heldPollVector()` ids (`:138-145`); `harness.go:85` schedules the action only for `msg-held-read`. The hold needs the clock wire, i.e. a `-tags contractclock` binary and `--logical-time`.
- `internal/contracttest/gates/testdata/slice4b-contract-pins.txt` pins the three slice-5 schemas above.

## Standing rules (binding)

- Never commit on the `kitty/mission-*` branch; commit only in this WP's lane worktree. Run no Spec Kitty command yourself (the driver moves the task).
- No live host changes; only isolated roots (C-003). Never touch the Python bus, a live Go root, `~/.codex`, or any bearer, token or state file. Never print the process environment.
- No bare `#N` issue references (use IDs or `kentonium3/agent-bus#N`).
- Pin rule: any change to a slice-4b-pinned file is followed in the same commit by `go test ./internal/contracttest/gates -run TestSlice4bContractPins$ -update-slice4b-pins`; commit the pin, then `go test ./internal/contracttest/...`.
- Caps: raise `messaging`, `cli`, `storage`, `api` rows only by the measured delta, reason in the comment, same commit (sanctioned edit below).
- Every test names the risk it guards; one owning test per behaviour. NFR-004's server bound stays owned by the existing `internal/api` `TestLongPollDeadlineWithEmptyResult` (`longpoll_test.go:196`); do not add a second one.
- `gofmt -l .` must print nothing before every push.

## Lean posture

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

## Sanctioned out-of-map edits

| File (owner) | Exact limited change | Rationale |
|---|---|---|
| `internal/messaging/api.go` (WP02) | Add `s.programReadOps()` to the `slices.Concat` in `Ops()` (`api.go:75`) only | Route registration belongs with the handler and its table test |
| `internal/buildgate/gates_test.go` (WP02) | The `messaging`, `cli`, `storage`, `api` rows only | Cap raised by measured delta |

No other cross-WP edit.

## Authority and security rules that apply

- `program.read` refusal order on **every** snapshot, fresh or held (contracts plan "Authority order"): unknown program → `not_found`; caller's project not in P or role filtered → `not_member`; project acknowledgement stale → `acknowledgement_required`; program acknowledgement none or stale → `acknowledgement_required` with `agent-bus governance inspect --conversation <C> --scope program:<P>`. Use WP02's `access(c, P, read)`; do not reorder.
- A held read whose access is revoked returns the refusal and **no items** (`msg-program-held-revoked`), never content published before or after the revocation.
- Items carry `messageView` only (no delivery, no retry key, no intent digest). Reading consumes nothing and changes no delivery.
- The waits are bounded: `wait_seconds` 0-60 via the existing long poll (NFR-004).

## Subtasks

### Subtask T023: `Bucket.ScanFrom`

**Purpose**: Scan `messaging/messages` in sequence order from a lower bound without a new index family (no format bump).

**Steps**:
1. `internal/storage/scan.go`: add `func (b *Bucket) ScanFrom(family string, lower []any, fn func([]any, []byte) error) error` next to `ScanTo` (`:42`). It visits keys `>= lower` in ascending order until `fn` returns an error or the family ends. Reuse `keylayout.EncodeLeading` and `b.tx.engine.Scan(owner, family, start, ...)` as `scan` does (`:46-83`); validate the bound length like `scan`. About 10-20 lines.
2. `internal/storage/scan_test.go`: one test (risk: history misses or repeats the boundary message) — keys 1..5, `ScanFrom([3])` visits 3,4,5 in order; stopping early via a sentinel error stops the scan.

**Files**: `scan.go` (+~15), `scan_test.go` (+~30).

**Validation**: `go test ./internal/storage -run ScanFrom`.

### Subtask T024: `program.read` op, handler, registration and shape test

**Purpose**: The shared, non-consuming, access-checked program history (FR-005, FR-006).

**Steps**:
1. New `internal/messaging/program_read.go`:
   - `programReadShape`: query object with required `program` (program id pattern), optional `after`, `limit`, `wait_seconds` using exactly the `readShape` patterns (`read.go:12-17`).
   - `func (s *Service) programReadOps() []op.Op` returning `{Name: "program.read", Method: "GET", Bearers: op.Session, Owner: "messaging", Policy: readPolicy, OK: 200, Shape: programReadShape, Handle: s.programRead, Wait: readWait}`.
   - `programRead(c)`: `caller, err := s.caller(c)`; `_, err = s.access(c, program, read)` → return the refusal; `limit` default 50; `after` default 0; `ScanFrom("messages", []any{after + 1}, ...)` keeping only records whose `Conversation == "program:" + P`, appending `{"message": messageView(m)}` until `limit`, then detect `more` with a sentinel error as `read.go:41-77` does; `cursor` = the last returned sequence, or `after` when none. Return `Data: data{"program": P, "items": items, "more": more, "cursor": cursor}` with `items` a non-nil slice (the long poll's `emptyPoll` requires it) and `Scope: &contract.Scope{Project: caller.Project, Session: c.Principal.SessionID}`.
   - Because the long poll reruns the handler on each wake, the access check runs per snapshot by construction; do not cache across snapshots.
2. Sanctioned: `internal/messaging/api.go:75` `Ops()` gains `s.programReadOps()`.
3. `internal/api/op/op.go:107-108`: update the comment to "Wait is only for message.read and program.read."
4. `internal/api/routes_test.go` `TestTransportTable`: add `{"program.read", "GET", "/v1/program/read", 200}` next to the `program.*` rows.
5. New `internal/messaging/program_read_test.go`: `TestProgramReadShape` → `shapetest.AssertMatches(t, programReadShape, "urn:agent-bus:contract:op.program.read.request:1")` (risk: decoder and schema disagree). Behaviour is owned by the vectors (`msg-program-history`, `-listen`, `-held-revoked`, `-access`, `-isolation`); add no duplicate behaviour test.

**Files**: `program_read.go` (new, ~80-100), `program_read_test.go` (new, ~15), `api.go` (+1), `op.go` (comment), `routes_test.go` (+1).

**Validation**: `go test ./internal/messaging -run ProgramRead`, `go test ./internal/api -run 'TestTransportTable|TestRoutedOperationLogSchema'` (the latter goes green after T025).

**Known limitation (rare)**: a full read from 0 scans all messages until a page fills; a per-program index is a roadmap item.

### Subtask T025: Slice-5 operation enums and the slice-4b pins

**Purpose**: Keep the routed-operation log schema and controller status closed over the new route (D86, as D52 did).

**Steps**:
1. `docs/design/slice-5-contracts/schemas/local/log-line.schema.json`: add `program.read` to the operation enum (sorted position near `:58`).
2. `docs/design/slice-5-contracts/schemas/http/controller.status.response.schema.json` and `.../cli/controller.status.response.schema.json`: add `program.read` to the `last_change.name` enum (find the enum that lists `program.configure`).
3. Regenerate the slice-4b pins: `go test ./internal/contracttest/gates -run TestSlice4bContractPins$ -update-slice4b-pins`; commit `internal/contracttest/gates/testdata/slice4b-contract-pins.txt` in the same commit. (WP01 already regenerated it once for the slice-4 files; this is the second regeneration.)
4. `go run ./cmd/contract-test validate docs/design/slice-5-contracts`.

**Files**: three schemas (+1 line each), pin file.

**Validation**: `go test ./internal/api -run TestRoutedOperationLogSchema`; `go test ./internal/contracttest/...`.

### Subtask T026: CLI commands and the socket deadline

**Purpose**: Agents reach the program surface from the CLI (FR-005, FR-016 prerequisite, NFR-004 socket headroom).

**Steps**:
1. `internal/cli/slice2.go`: add `define("program.read", get, sessionBearer, 200, false, "conversation:C program:P [after:SEQ] [limit:N] [wait:S]", "")`. The init loop registers the CLI result shape from `schemas/cli/program.read.response.schema.json`.
2. `internal/cli/commands.go:222` `message.send`: add `[program:P]` and make `to` optional-repeated in the existing form (analyze r1 I1): `"conversation:C kind:K [to:A]... [program:P] [subject:T] body-file:F|-"`. `define` already parses `[name:V]...` (as `message.ack`'s `[delivery:D]...`); do **not** change the spec parser. The server enforces "`to` required without `program`" through the schema; the CLI need not duplicate it unless an existing CLI vector requires `usage_invalid` for a missing `--to` (check `slice-1-contracts/vectors/cli*.json`; if one does, keep that refusal when `--program` is absent).
3. `program` must map to the body member `program` for `message.send` and to the query member `program` for `program.read` (check `define`'s member mapping at `:75-118`).
4. `internal/cli/client.go:151`: extend the deadline rule to `cmd.operation == "message.read" || cmd.operation == "program.read"`.
5. `internal/cli/client_test.go:350` `TestLongPollDeadline`: add the `program.read` case alongside `message.read` (same table form; risk: the CLI socket times out before a held program listen returns). This test owns socket headroom only.
6. `internal/cli/commands_test.go` (owned): the exhaustive option list changes. Update the `message.send` row to `message.send conversation kind to program subject body-file` (the spec order of step 2), add a `program.read conversation program after limit wait` row at the position `program.read` takes in the command table, and raise the result-shape count `48` → `49` for the new CLI result shape. Do not change any other row.
7. `internal/cli/grammar_test.go` (owned): add at most one `TestGrammar` row (risk: a program send without `--to` fails to parse): `message send --conversation c --kind note --program p --body-file -` parses to `message.send`; the existing `repeatable` row keeps covering repeated `--to`. Keep `shapes_test.go` and `help_test.go` green (not yours; if one goes red, stop and report).

**Files**: `slice2.go` (+1), `commands.go` (+1), `client.go` (+1), `client_test.go` (+~5), `commands_test.go` (+~3), `grammar_test.go` (+~1).

**Validation**: `go test ./internal/cli`.

### Subtask T027: Harness hold for `/v1/program/read`

**Purpose**: The listen vectors run their scheduled action only after the barrier confirms the read is suspended (round-2 findings 7 and 20).

**Steps**:
1. `internal/contracttest/run/timing.go:89-90` `sendVectorHTTP`: accept `step.HTTP.Path == "/v1/program/read"` as well as `/v1/message/read`.
2. `timing.go:138-145` `heldPollVector`: add `msg-program-listen` and `msg-program-held-revoked`.
3. `internal/contracttest/run/harness.go:85`: the `schedule` action becomes a held-poll action for `msg-held-read` **and** the two program vectors (a small set membership, not a new mechanism).
4. If `internal/contracttest/run/timing_test.go` or `harness_test.go` enumerate these ids, they are not yours: do not edit them; if one goes red, stop and report.

**Files**: `timing.go` (+~3), `harness.go` (+~3).

**Validation**: `go test ./internal/contracttest/run`; the two vectors pass on the real binary with `--logical-time` (T028).

### Subtask T028: Caps and the full slice-1, slice-4 and slice-5 gates

**Purpose**: Prove the joined WP03+WP04 product against every contract (SC-001, SC-002, SC-004, NFR-006).

**Steps**:
1. Measure and raise the `messaging`, `cli`, `storage`, `api` rows (sanctioned) by the measured delta, reason in each comment.
2. Run the commands below. Required: slice-1, slice-4 and slice-5 gates **fully green** (exit 0) with zero harness gaps, except that the slice-4 hosted vectors need the hosted binaries and environment of `quickstart.md` "Joined candidate" and are not required here: slice-4 must show no failure other than those hosted vectors, and `ho-program-excluded` passed (`passed (82)` is owned by WP06 T039); every `msg-program-*` vector and `ho-program-excluded` under `passed`. `msg-program-three-projects` is the SC-001 owner.
3. If a vector fails for a reason in another WP's scope, report it with the failing id, step pointer and the minimal reproduction; do not edit that WP's files.

## Verification (literal commands)

```sh
export PATH=$HOME/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.27.4.linux-amd64/bin:$PATH GOTOOLCHAIN=local GOPROXY=off GOWORK=off GOVCS='*:off'
gofmt -l .                                                         # must print nothing
go test ./internal/storage ./internal/messaging ./internal/cli ./internal/contracttest/run
go test ./internal/api -run 'TestTransportTable|TestRoutedOperationLogSchema|TestLongPollDeadlineWithEmptyResult'
go test ./internal/contracttest/gates -run TestSlice4bContractPins$ -update-slice4b-pins   # after the slice-5 edits; commit the pin
go run ./cmd/contract-test validate docs/design/slice-5-contracts
go test ./internal/contracttest/...
go test ./internal/buildgate                                       # caps: measured delta, reason, same commit
# real binary, isolated temporary roots only (C-003)
PMBIN=$HOME/agent-notes/agent-bus-go-p5/pm-bin/WP04; mkdir -p -m 0700 "$PMBIN"
go build -tags contractclock -o "$PMBIN/agent-bus" ./cmd/agent-bus
rm -rf "$PMBIN/format2-src"; mkdir -m 0700 "$PMBIN/format2-src"
git archive 7e40c52ca0e811e298ecc13864478b6ed42851e0 | tar -x -C "$PMBIN/format2-src"
(cd "$PMBIN/format2-src" && go build -o "$PMBIN/agent-bus-format2" ./cmd/agent-bus)
go run ./internal/buildgate/vectorgate --logical-time --bin "$PMBIN/agent-bus" --secondary-bin "$PMBIN/agent-bus-format2" \
  --select all-ci --require-zero-gaps docs/design/slice-1-contracts      # msg-program-*; must exit 0
go run ./internal/buildgate/vectorgate --logical-time --bin "$PMBIN/agent-bus" --secondary-bin "$PMBIN/agent-bus-format2" \
  --select all-ci --require-zero-gaps --require-zero-exclusions docs/design/slice-4-contracts   # ho-program-excluded passed; hosted vectors may gap here (T039 owns passed (82))
go run ./internal/buildgate/vectorgate --logical-time --bin "$PMBIN/agent-bus" --secondary-bin "$PMBIN/agent-bus-format2" \
  --select all-ci --require-zero-gaps docs/design/slice-5-contracts      # D86 enums; must exit 0
go test ./...                                                      # untagged, once before marking done
```

The command shape is `quickstart.md`'s plus `--logical-time` (as `.github/workflows/ci.yml:144,404,521` run it): the harness hold needs the contract-clock wire, which only `--logical-time` with a `-tags contractclock` candidate provides. The slice-4 hosted vectors read the environment CI sets at `ci.yml:401-403`; without them the hosted vectors gap locally, which is expected here; record their ids and confirm the same set gaps on the WP03 commit.

## Definition of Done

- T023-T028 recorded done (`spec-kitty agent tasks mark-status`, by the driver).
- `program.read` registered (route, transport table, slice-5 enums, pins), access checked per snapshot, non-consuming, bounded.
- CLI `program read` and `message send --program` work; `TestLongPollDeadline` covers `program.read`.
- Harness holds `/v1/program/read` for the two listen vectors.
- Slice-1 and slice-5 gates green with zero gaps on the real binary; slice-4 green apart from the hosted vectors (recorded), with `ho-program-excluded` passed; caps raised by measured delta; untagged suite green; `gofmt -l .` empty.

## Risks

| Rank | Risk | Mitigation |
|---|---|---|
| likely | New route missing from the slice-5 enums | T025 with `TestRoutedOperationLogSchema` |
| likely | A held read releases content after revocation | Access in the handler, rerun per snapshot; `msg-program-held-revoked` |
| plausible | The optional-repeated spec is written `[to:A...]` and silently stops repeating | Use `[to:A]...` (the `message.ack` form); `commands_test.go` and one grammar row |
| plausible | The listen vectors flake without the barrier | T027 hold plus `--logical-time` |
| rare | Full scan cost from cursor 0 | Known limitation |

## Reviewer Guidance

- `programRead` calls WP02's `access` in read mode on every invocation and returns `items: []` (never null) on an empty page.
- Items are `{message: messageView}` only; no delivery, retry key or digest.
- `ScanFrom` bound semantics are inclusive of the lower key and ascending.
- CLI: the spec is `[to:A]...` (not `[to:A...]`), the parser is unchanged, `--to` optional only as decided in T026 step 2; `program.read` deadline extended exactly like `message.read`; `commands_test.go` rows and the `49` result-shape count match.
- **Reviewer:** Claude Opus (top Claude tier, other vendor than the gpt-6.2-sol implementer: the charter's "author's tier or higher"; mission owner ruling 2026-12-12). Paste the lean posture block above verbatim into the review prompt; two review rounds per checkpoint, one for test-only or tooling fixes.
- Harness changes are set-membership additions to the existing hold, not a new mechanism.
- The slice-4b pin regeneration is in the same commit as the slice-5 schema edits.

## Implementation command

```bash
spec-kitty agent action implement WP04 --agent codex --mission program-messaging-01M9MAJM
```

## Branch Strategy

Planning base and final merge target: `feat/program-messaging`. Execution worktrees are allocated per computed lane from `lanes.json`; this WP is plan lane A, day 4, after WP03 (computed `lane-d` in `lanes.json`). Never commit on `kitty/mission-*`; commit only in this WP's lane worktree.
