---
work_package_id: WP02
title: Role filter, eligibility predicate, program access and the stale notice
dependencies:
- WP01
requirement_refs:
- FR-013
- FR-014
- NFR-005
planning_base_branch: feat/program-messaging
merge_target_branch: feat/program-messaging
branch_strategy: Planning artifacts for this mission were generated on feat/program-messaging. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/program-messaging unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-program-messaging-01M9MAJM
base_commit: 8721b90c07d35f36cf55ba0422bf6812be08943d
created_at: '2026-12-12T07:22:57.086459+00:00'
subtasks:
- T010
- T011
- T012
- T013
- T014
- T015
agent: codex
history:
- at: '2026-12-12T06:06:47Z'
  actor: claude-opus-5.5 (tasks author)
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: internal/governance/
create_intent:
- internal/messaging/program_access.go
- internal/messaging/program_access_test.go
execution_mode: code_change
model: gpt-6.2-sol
owned_files:
- internal/governance/programs.go
- internal/governance/programs_test.go
- internal/governance/shapes.go
- internal/governance/shapes_test.go
- internal/governance/api.go
- internal/governance/inspect.go
- internal/governance/inspect_test.go
- internal/membership/standing.go
- internal/membership/standing_test.go
- internal/membership/sessions.go
- internal/membership/sessions_test.go
- internal/membership/join.go
- internal/membership/join_test.go
- internal/api/wire.go
- internal/storage/migrate/frozen.go
- internal/messaging/program_access.go
- internal/messaging/program_access_test.go
- internal/messaging/api.go
- internal/messaging/instruction.go
- docs/design/slice-1-contracts/schemas/http/program.configure.request.schema.json
- docs/design/slice-1-contracts/schemas/store/governance-programs.schema.json
- internal/buildgate/gates_test.go
role: implementer
tags: []
tracker_refs: []
---

# WP02: Role filter, eligibility predicate, program access and the stale notice

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile specified in the frontmatter, and behave according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `codex`

If no profile is specified, run `spec-kitty agent profile list` and select the best match for this work package's `task_type` and `authoritative_surface`.

---

## Objective

Give a program an optional per-project `role_filter`, gate program inspect, acknowledge (fresh **and** replayed) and status on it, and build the one server-side eligibility predicate and access check that WP03 (send, reply, delivery gates) and WP04 (history and listen) call. On a program digest change, send a content-free `instruction_changed` notice to each still-admitted holder of a now-stale program acknowledgement.

**Requirement refs (owned here):** FR-013, FR-014, NFR-005 (no filter means the same digest; governance store widened in place).

## Context

Read first (under `kitty-specs/program-messaging-01M9MAJM/`): `data-model.md` ("Program", "Eligibility and access", "Program acknowledgement", "Stale notice", "Retry reservation" replay rechecks), `contracts/contracts-plan.md` ("Authority order", "Catalogue codes", program stale notice text, `program.configure` rows), `research.md` R-c, R-e, R-h (governance-ack replay), R-l, `plan.md` PD-4, PD-12, PD-13, PD-17, PD-18.

WP01 already landed: `common.schema.json` `$defs/role_filter`, the response schemas with optional `role_filter`, the surfaces text and D84, the `msg-program-role-filter` / `msg-program-access` vectors and any `program.json` notice deltas. This WP makes the product match them.

Grounding (base `98388b5`; verify before editing):
- `internal/governance/programs.go:22-56` `configureProgram`: decodes `{program, projects, directives}`, `digestOf(req)` (`digest.go:41`, canonical JSON), `unchanged` when the digest is equal (`:49-51`), saves `ProgramView` (`api.go:104-110`).
- `internal/governance/shapes.go:88-90` `programConfigureShape`; `:168-170` the `governance/programs` store family shape.
- `internal/governance/inspect.go:66-78` program scope: `not_found`, then `not_member` when the project is outside the program.
- `internal/membership/standing.go:19-25` membership's own `ProgramView`; `:59-66` `Standing(tx, session, scope)`; `:122-137` `programForProject`; `:139-183` `acknowledgeSession` (program branch maps `not_member` to `forbidden` at `:168-173`); `:194-236` `programStatus`.
- `internal/membership/join.go:83-84` registers `governance.acknowledge` with `Scope: s.acknowledgeRetryScope` and **no** `Replay` hook. The pipeline returns a saved receipt without running the handler (`internal/api/retry.go:93-125`, `pipeline.go:353-360`), so a filtered session could replay an accepted acknowledgement today.
- `internal/membership/sessions.go:178-200` `Authorize`: lease deadline compared with `now`; `sessionRecord.live()` checks only `idle`/`working`; `presence.go:116` `LiveInRole` includes expired-but-unswept holders.
- `internal/api/wire.go:94` passes `programViews{governanceService}` to membership; `:180-182` maps governance `ProgramView` to membership's; `:99-115` builds and wires the messaging service.
- `internal/messaging/api.go:15-62` messaging ports (`Members`, `Policy`, `Standing`) and `Deps`; `instruction.go:13-25` `PublishInstructionChanged` (the frozen project body at `:18`).
- `internal/governance/api.go:56-58` governance's `Notifier` port (implemented by messaging).

## Standing rules (binding)

- Never commit on the `kitty/mission-*` branch; commit only in this WP's lane worktree. Run no Spec Kitty command yourself (the driver moves the task).
- No live host changes; only isolated roots (C-003). Never touch the Python bus, a live Go root, `~/.codex`, or any bearer, token or state file. Never print the process environment.
- No bare `#N` issue references in code, comments or commits (use IDs such as PD-12, R-e, D84, or `kentonium3/agent-bus#N`).
- Request and store shapes are compared with their schemas in the untagged suite (`governance/shapes_test.go:17-100`); the frozen format-3 families must equal the live ones (`internal/storage/migrate/families_test.go:21`). Change shape, schema and `frozen.go` override in the **same commit** (staging rule, PD-15).
- Caps: raise a row in `internal/buildgate/gates_test.go` only by the **measured** delta, with the reason in the row comment, in the same commit. Expected: governance, membership (5,228/5,232 at base: it will need raising), messaging; and `api` if the `wire.go` adapters push it over (analyze r1 O3). Never compress code to fit.
- Every test names the risk it guards; one owning test per behaviour. The vectors own integrated behaviour; Go tests here own only what vectors cannot reach.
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
| `internal/cli/slice2.go` (WP04) | **Expected to be unnecessary.** The plan allows it "only if the export file is parsed in Go rather than by schema". Verified at tasks time: `internal/cli/grammar.go:230-235` sends the `program.configure` export file verbatim as the request body, so `role_filter` reaches the server with no CLI change. Touch `slice2.go` only if a test proves otherwise, and record why | `role_filter` must reach `program.configure`; WP02 runs before WP04 in lane A |

Note (tasks-time deviation 3, folded into plan r4): the plan's "CLI export-file input schema" has no file of its own; the export file **is** the HTTP request body, validated by `schemas/http/program.configure.request.schema.json`. No other schema exists to edit.

## Authority and security rules that apply

From `data-model.md` "Eligibility and access" and the contracts plan "Authority order":
- `eligible(session, P, now)` holds only when **all** hold: the program exists; the session state is `idle` or `working` **and** its `lease_deadline` is after `now`; its project is in `P.projects` and its role passes `P.role_filter`; its project acknowledgement is current (`Standing.Current`); its `program:P` acknowledgement digest equals `P.digest`.
- `access(caller, P)` for reads, refusal order: unknown program → `not_found` (data `null`); project outside or role filtered → `not_member` (data `null`); project acknowledgement stale → `acknowledgement_required` (existing shape); program acknowledgement none or stale → `acknowledgement_required`, data `null`, `next_step.command` `agent-bus governance inspect --conversation <C> --scope program:<P>` with `<C>` the caller's conversation reference.
- For writes the pipeline already checked the grant first (`forbidden`) and `requireStanding` the project acknowledgement; `access` then applies the program checks in the same order (PD-17). WP03 calls it; you provide a mode argument or two entry points.
- `governance.acknowledge scope=program:P` by a filtered or removed session: `forbidden`, fresh **and** replayed (PD-18). `governance.inspect scope=program:P` and `program.status`: `not_member`. `program.status` lists only admitted sessions (project in P and role admitted).
- No program content ever travels in the notice: it carries the scope, the new digest and two commands only.

## Subtasks

### Subtask T010: `role_filter` in `program.configure`, the program record and the digest

**Purpose**: Store a validated, canonical per-project role filter; keep every existing digest when no filter is given (NFR-005).

**Steps**:
1. `docs/design/slice-1-contracts/schemas/http/program.configure.request.schema.json`: add optional `role_filter` (`$ref urn:agent-bus:contract:common:1#/$defs/role_filter`). Not required.
2. `internal/governance/shapes.go:88`: add optional member `role_filter` to `programConfigureShape`: array of closed `{project: slug, roles: array of slug, MinLen 1, Unique}`. Add an object `Check` that refuses (`request_invalid`, `reason: format` is acceptable; match the surfaces text WP01 wrote) when two entries name the same project or an entry's project is not in `projects`; pointer `/role_filter/<i>/project`.
3. `internal/governance/api.go:104`: `ProgramView` gains `RoleFilter []RoleFilterEntry \`json:"role_filter,omitempty"\`` with `RoleFilterEntry{Project string \`json:"project"\`; Roles []string \`json:"roles"\`}`.
4. `internal/governance/programs.go` `configureProgram`: decode `role_filter`; normalise (sort entries by project, sort each `roles`; an explicit empty array becomes nil, so removing a filter restores the original digest, which `wake-program-event` "Restore" relies on). Include it in the digest input with `omitempty` so `digestOf` over a filterless request is byte-identical to today (`program-configure-unchanged` must stay green). Save it on `next`.
5. Store: `shapes.go:168-170` `governance/programs` family gains optional `role_filter`; `docs/design/slice-1-contracts/schemas/store/governance-programs.schema.json` gains the same optional member; `internal/storage/migrate/frozen.go` (format-3 overrides, around `:94-110,143`) gains it for `governance/programs` only. Same commit.
6. Add an `admits(project, role string) bool` method on the program view (a project with no entry admits every role; an unknown role in an entry admits nobody, known limitation).

**Files**: `shapes.go` (+~15), `api.go` (+~8), `programs.go` (+~25), two schema files (+~5 each), `frozen.go` (+~5).

**Validation**: `go test ./internal/governance ./internal/storage/...` (shape-to-schema and frozen-family mirrors green). A `programs_test.go` case owns "no filter keeps the digest byte-identical to the pre-mission digest" only if no existing test already pins a digest; otherwise rely on `program-configure-unchanged` (do not duplicate).

### Subtask T011: Carry the filter to membership and gate inspect, acknowledge and status

**Purpose**: A filtered or removed session can no longer inspect, acknowledge or list the program (FR-013, FR-014, US5).

**Steps**:
1. `internal/membership/standing.go:19`: membership `ProgramView` gains `RoleFilter` (same JSON shape, `omitempty`). `internal/api/wire.go:180-182`: map it in `programViews.Program`.
2. Add `func (p ProgramView) admits(project, role string) bool` in membership (small duplicate of the governance rule is acceptable; do not add a shared package).
3. `programForProject` (`standing.go:122-137`) gains the caller's role: project outside **or** role filtered → `not_member`. Update its callers: acknowledge (`:168`) keeps mapping `not_member` → `forbidden`; `programStatus` (`:209`) refuses a filtered session caller with `not_member`; the operator passes an empty project and role as today.
4. `programStatus` session list (`:213-215`): keep only sessions whose project is in P **and** whose role is admitted.
5. `internal/governance/inspect.go:74`: after the project check, refuse `not_member` when `program.admits(project, role)` is false (role is the session's own role from `readScope`, or the operator's query role).
6. Do not change the project-scope paths.

**Files**: `standing.go` (+~20), `inspect.go` (+~3), `wire.go` (+~2).

**Validation**: `go test ./internal/membership ./internal/governance`. Owning checks are the vectors `msg-program-role-filter` (worker refused on inspect, status, acknowledge; lead admitted) and the five existing `program-*` vectors; they run on the binary after WP03 for the send steps. Add a Go test only for a branch no vector reaches.

### Subtask T012: Replay recheck on program `governance.acknowledge`

**Purpose**: A saved acknowledgement receipt never re-admits a filtered or removed session (PD-18, round-2 findings 2 and 16).

**Steps**:
1. `internal/membership/join.go:83`: add `Replay: s.replayAcknowledge` to the `governance.acknowledge` op.
2. `replayAcknowledge(c *op.Call, saved contract.Result) (contract.Result, error)`: decode the body's `scope`; if it is `program:P` and the principal is a session, load the session and run the same admission check as the live path (program exists, project in P, role admitted); refuse exactly as the live path does (`not_member` mapped to `forbidden`; unknown program `not_found`). Otherwise return `saved` unchanged. Project-scope replays are untouched.
3. The pipeline calls `Replay` after its own checks (`retry.go:115-121`); return the error to withhold the receipt.
4. Test in `join_test.go` (risk: replayed receipt re-admits a filtered session): acknowledge `program:P` under key K (accepted), narrow the filter to exclude the session's role, replay K with the identical body → `forbidden`; positive control: an admitted session's replay returns the saved result. If an existing harness in `join_test.go` makes this a few lines, keep it there; `msg-program-role-filter` also replays it end to end, so keep the Go test to this one case or drop it if the vector already owns it cleanly (one owning test per behaviour; prefer the vector, note your choice).

**Files**: `join.go` (+~25), possibly `join_test.go` (+~40).

**Validation**: `go test ./internal/membership -run Acknowledge`.

### Subtask T013: Messaging `Programs` port, `eligible()` and `access()`

**Purpose**: One predicate, used by every recipient path and every program read (PD-12, R-e).

**Steps**:
1. New `internal/messaging/program_access.go`. Define the port in messaging terms (P10 seams, no speculative adapters):
   ```go
   type ProgramPolicy struct {
       ID, Digest string
       Projects   []string
       RoleFilter []ProgramRoles // {Project string; Roles []string}
   }
   type Programs interface {
       Program(tx *storage.Tx, id string) (ProgramPolicy, bool, error)
       ProgramAcknowledgement(tx *storage.Tx, sessionID, programID string) (digest string, ok bool, err error)
   }
   ```
2. `internal/messaging/api.go`: add `Programs Programs` to `Deps` and a `SetPrograms` setter; add `LiveInProject(tx, project string) ([]string, error)` to the `Members` interface (candidates only; `eligible` decides).
3. `internal/membership/sessions.go`: implement `LiveInProject` next to `LiveInRole` (`presence.go:116` pattern, but in `sessions.go`): sessions of the project whose state is live. It returns candidates only; it does **not** check the lease deadline.
4. `internal/api/wire.go`: an adapter (like `programViews` and `messageStanding`) that implements `messaging.Programs` from governance `Program` and membership `Standing(tx, session, "program:"+id)` (`standing.go:59`); wire it with `SetPrograms` before use.
5. Naming: `eligible()` and the `Programs` port are new. They are **not** the existing messaging `Eligibility` port (`internal/messaging/api.go:31`, `Check(tx, project, sessionID, opts core.EligibilityOptions)`, the project work-assignment eligibility). Do not extend, reuse or rename that port, and keep the two names distinct in code and comments.
6. `eligible(tx, sessionID string, p ProgramPolicy, now time.Time) (bool, error)`: session exists; state `idle` or `working`; `lease_deadline` parsed and **after** `now` (no write side effect; never call `Authorize`); project in `p.Projects`; role admitted; `s.deps.Standing.Standing(tx, id).Current`; program acknowledgement digest equals `p.Digest`.
7. `access(c *op.Call, programID string, read bool) (ProgramPolicy, error)`: the refusal order from "Authority and security rules" above. For reads include the project-standing check; for writes the caller has passed `requireStanding` already. The program-acknowledgement refusal sets `next_step.command` to `agent-bus governance inspect --conversation <C> --scope program:<P>` using the caller's `ConversationRef` (`core.SessionView.ConversationRef`, `core/types.go:8`). Also expose a small `programOf(conversation string) (string, bool)` helper for `program:` conversations; WP03 and WP04 use it.
8. Keep everything here unexported unless WP03/WP04 need it inside the package (they do; same package).

**Files**: `program_access.go` (new, ~90-120 lines), `api.go` (+~6), `sessions.go` (+~12), `wire.go` (+~20).

**Validation**: `program_access_test.go` (new) owns the predicate at unit level: one table row per clause, each row naming its risk, including **expired-but-unswept lease** (the one clause no all-ci vector can reach; this row is its **single owner** across the mission: no vector step and no WP03 Go test duplicates it, plan r4 / analyze r1 C3; the row names the risk "an expired-but-unswept holder receives or reads program content" and the positive row is an eligible holder of the same project and role), role filtered, project removed, project acknowledgement stale, program acknowledgement stale and none, and a positive row. Plus one case for the `access` refusal order (not_found → not_member → project standing → program acknowledgement with the exact command). Use the existing messaging test helpers (`internal/messaging/helpers_test.go`) and fakes; no server.

### Subtask T014: The program stale notice

**Purpose**: A still-admitted member whose program acknowledgement goes stale is told how to re-acknowledge (PD-13, R-l), with no program content.

**Steps**:
1. Governance port: extend `internal/governance/api.go` with a read that lists, for a program, the sessions holding a `program:P` acknowledgement together with their project, role, lease deadline and acknowledged digest (implemented by membership in `standing.go`, wired in `wire.go`). Name it for what it returns (for example `ProgramHolders`).
2. `configureProgram` (`programs.go`): when the digest changed (not on create with no holders, not on `unchanged`), after saving `next`, for each holder whose digest differs from the new digest **and** who is still eligible apart from that acknowledgement (live state, lease deadline after `c.Now`, project in the new `projects`, role admitted by the new filter), call `s.deps.Notifier.PublishInstructionChanged(c.Tx, holder.Project, holder.Session, "program:"+id, newDigest)`. A filtered-out or removed session gets nothing. Deterministic order: sort holders by session id.
3. `internal/messaging/instruction.go`: for `scope` starting with `program:` only, use the program body **verbatim** from the contracts plan: `The instructions for program:<P> changed (digest <D>). Run "agent-bus governance inspect --conversation <C> --scope program:<P>" to read them, then acknowledge with "agent-bus governance acknowledge --conversation <C> --scope program:<P> --digest <D>".` where `<C>` is the recipient's `ConversationRef` (load it with `s.deps.Members.Session(tx, session)`). The project body at `:18` stays byte-identical.
4. Test (in `program_access_test.go`, risk: the notice leaks content or names unusable commands): the program body is exact for a sample session and contains no directive text; the project body is unchanged. WP06's grammar test parses both commands.

**Files**: `programs.go` (+~25), `governance/api.go` (+~10), `standing.go` (+~25), `wire.go` (+~3), `instruction.go` (+~10).

**Validation**: `go test ./internal/governance ./internal/messaging`. End-to-end owners: `msg-program-role-filter` (exactly one notice to `lead`, none to `worker`) and `wake-program-event` stale step.

### Subtask T015: Caps, existing program vectors and the full check

**Purpose**: Prove nothing frozen broke and record measured cap deltas.

**Steps**:
1. Measure and raise `governance`, `membership`, `messaging` rows in `internal/buildgate/gates_test.go` (around `:35-37`) by the measured delta only, reason in the comment ("program-messaging WP02: role filter, eligibility, notice, +N measured"). Raise the `api` row the same way only if `go test ./internal/buildgate` shows the `wire.go` adapters exceed it (analyze r1 O3). Do not touch other rows.
2. Build the candidate and run the slice-1 vectorgate (commands below). Required green in this WP: the five existing program vectors `program-standing`, `program-configure-unchanged`, `program-unknown`, `program-standing-gone`, `program-standing-readd` (with WP01's notice deltas), and every vector that was green before WP02. New `msg-program-*` failures are expected until WP03/WP04.
3. Run the untagged suite once.

## Verification (literal commands)

```sh
export PATH=$HOME/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.27.4.linux-amd64/bin:$PATH GOTOOLCHAIN=local GOPROXY=off GOWORK=off GOVCS='*:off'
gofmt -l .                                                    # must print nothing
go test ./internal/governance ./internal/membership ./internal/messaging ./internal/api ./internal/storage/...
go test ./internal/contracttest/...
go test ./internal/buildgate                                  # caps: measured delta, reason, same commit
# real binary, isolated temporary roots only (C-003)
PMBIN=$HOME/agent-notes/agent-bus-go-p5/pm-bin/WP02; mkdir -p -m 0700 "$PMBIN"
go build -tags contractclock -o "$PMBIN/agent-bus" ./cmd/agent-bus
rm -rf "$PMBIN/format2-src"; mkdir -m 0700 "$PMBIN/format2-src"
git archive 7e40c52ca0e811e298ecc13864478b6ed42851e0 | tar -x -C "$PMBIN/format2-src"
(cd "$PMBIN/format2-src" && go build -o "$PMBIN/agent-bus-format2" ./cmd/agent-bus)
go run ./internal/buildgate/vectorgate --logical-time --bin "$PMBIN/agent-bus" --secondary-bin "$PMBIN/agent-bus-format2" \
  --select all-ci --require-zero-gaps docs/design/slice-1-contracts 2>&1 | tee "$PMBIN/slice1.txt"
for id in program-standing program-configure-unchanged program-unknown program-standing-gone program-standing-readd; do
  awk -v id="$id" '/^passed \(/{g="passed"} /^harness gaps \(/{g="gap"} /^product failures \(/{g="failed"} /^declared OS exclusions \(/{g="excluded"} $1==id && g!=""{print id": "g}' "$PMBIN/slice1.txt"
done                                                          # each must print "passed"
go test ./...                                                 # untagged, once before marking done
```

The format-2 pin (`FORMAT2_PIN` in `.github/workflows/ci.yml:12`) is built from an exported tree, never a worktree. The gate's exit status is expected to be non-zero in this WP because of the not-yet-implemented `msg-program-*` vectors; judge by the per-id groups and by "no previously passing vector regressed" (compare against a run on the WP01 commit if in doubt).

## Definition of Done

- T010-T015 recorded done (`spec-kitty agent tasks mark-status`, by the driver).
- `role_filter` accepted, normalised, stored, projected; no-filter digests unchanged; store shape, schema and frozen override in one commit.
- Inspect, acknowledge (fresh and replayed) and status gated by the filter; status lists only admitted sessions.
- `eligible()` and `access()` exist with the exact refusal order and command; unit test covers every clause incl. the lease deadline.
- Program notice published to still-admitted stale holders only, with the exact text; project notice unchanged.
- Five existing program vectors green on the real binary; caps raised by measured delta; untagged suite green; `gofmt -l .` empty.

## Risks

| Rank | Risk | Mitigation |
|---|---|---|
| likely | Membership cap (5,228/5,232) exceeded | Raise by measured delta in the introducing commit |
| plausible | A filter change does not force re-acknowledgement | The filter is in the digest; `msg-program-role-filter` |
| plausible | The notice changes an existing program vector | WP01 wrote the expected notice (D84 delta); run the five vectors |
| plausible | `eligible` uses `live()` only and admits an expired-but-unswept holder | The lease-deadline clause plus its unit row |
| rare | Unknown role in a filter admits nobody | Known limitation; no defence |

## Reviewer Guidance

- One predicate: `eligible()` has every clause from data-model, including `lease_deadline` after `now`, and has no write side effect.
- `access()` refusal order and the inspect command text (with `--conversation <C> --scope program:<P>`) match the contracts plan exactly.
- The governance-acknowledge `Replay` hook refuses `forbidden` like the live path; project-scope replays unchanged.
- `role_filter` is `omitempty` in both the digest input and the projections; `program-configure-unchanged` stays byte-identical.
- The notice body carries no directive text, and the project body is byte-identical to `98388b5`.
- Only owned files changed (or the expected-unused sanctioned `slice2.go` edit, with a reason).
- `eligible()`/`Programs` are separate from the existing `Eligibility` port (`api.go:31`), which is unchanged.
- The expired-lease row in `program_access_test.go` exists and is the only test of that clause.
- **Reviewer:** Claude Opus (top Claude tier, other vendor than the gpt-6.2-sol implementer: the charter's "author's tier or higher"; mission owner ruling 2026-12-12). Paste the lean posture block above verbatim into the review prompt; two review rounds per checkpoint, one for test-only or tooling fixes.

## Implementation command

```bash
spec-kitty agent action implement WP02 --agent codex --mission program-messaging-01M9MAJM
```

## Branch Strategy

Planning base and final merge target: `feat/program-messaging`. Execution worktrees are allocated per computed lane from `lanes.json`; this WP is plan lane A, day 2, after WP01 (computed `lane-b` in `lanes.json`). Never commit on `kitty/mission-*`; commit only in this WP's lane worktree.
