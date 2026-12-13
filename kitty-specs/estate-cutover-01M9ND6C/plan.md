# Implementation Plan: Estate cutover — Go participation, autostart, watchdog and pre-cutover fixes

**Branch**: `kitty/mission-estate-cutover-01M9ND6C` → two PRs into `main` (tranche 1, then tranche 2) | **Date**: 2026-12-12 (revision 2) | **Spec**: `kitty-specs/estate-cutover-01M9ND6C/spec.md` (`b6d72a88`)

**Input**:
- the spec, which records the brief plus the lead's rulings as confirmed intent (discovery was
  minimized);
- the lead's rulings of 2026-12-12 on the slice-7 cutover brief, then the brief body;
- the lead's plan rulings of 2026-12-12 (Q1 to Q3, the size-cap deviation, the observer blockers and
  the tranche split; all are recorded below);
- the independent Codex post-plan review (verdict: return for revision; dispositions are in
  `research.md`);
- the charter (`.kittify/charter/charter.md`) and the code on `main` at `90ecc09a`;
- the cutover-ready target of 2026-12-17: code merged, isolated rehearsal passed, census done,
  runbook written.

**Roles:**
- **Design:** Claude Opus 5.5 (read-only). The grounding is in `research.md`.
- **Implementation:** Codex, every WP (C-007).
- **WP judgment reviews:** Claude (Opus or Sonnet), never the implementer's model.
- **Security:** WP02 (FR-005) also gets a named security review, with at least two rounds that are
  never cut (lead ruling).
- **Post-plan and post-merge reviews:** Codex, on a model other than the implementer's.

Every reviewer, test-author and implementer prompt carries the lean posture block below, verbatim.
Record the models actually used in each review artifact, with the date.

## Summary

The Go bus becomes cutover-ready. Agents get one accurate skill and the operator a safe installer.
Four review findings land before activation, and the watchdog gets restricted observation.
Activation itself stays an operator procedure (spec invariants).

**Tranche split (lead ruling, 2026-12-12).** FR-005 under the binding and allowlist design does not
fit 2026-12-17 with two security review rounds (see "Critical path"). So:
- **Tranche 1 (PR into `main` by 2026-12-17):** FR-001, FR-002, FR-007 to FR-010, and private PR A
  (FR-003 and FR-004, autostart). Autostart does not depend on FR-005.
- **Tranche 2 (PR into `main` before 2027-01-05):** FR-005, then private PR B (FR-006, the watchdog
  adapter).

What each requirement becomes:
- **FR-001 skill (T1):** sources in `internal/install/skills/agent-bus/`, embedded in the binary.
  The program-messaging guidance is folded in. A grammar test checks every runnable example (R-7).
- **FR-002 installer (T1):** `install skill`. It previews by default and takes a `--check-roots`
  list. It refuses conflicts and shadows, replaces only when given the old content's SHA-256, stages
  the new tree and restores the old one on failure, and a second run is byte-identical (R-8).
- **FR-007 (T1):** one predicate in `internal/governance/admission`, with an AST guard (R-1).
- **FR-008 (T1):** the wake poller halves its page size at the same cursor (R-2).
- **FR-009 (T1):** a private scan position per held program read (R-5).
- **FR-010 (T1):** the two `surfaces.md` statements are corrected and their vectors amended, the
  superseded-note gate is extended, and `docs/design/fresh-start.md` is added (R-9).
- **FR-005 (T2):** `message.activity` for a reserved `observer` role. The role is bound to one
  agent, its project and named owner sessions. A server allowlist limits the observer to
  observation, a constrained nudge and its own housekeeping. Program admission is excluded in the
  single predicate (R-6).
- **FR-003, FR-004 (T1) and FR-006 (T2)** land as two kitty-light PRs in the private operations
  repository (R-10). The census, runbook, checklist and rehearsals are operations deliverables
  there (C-004).

## Decisions

| # | Decision | Status |
|---|---|---|
| ED-1 | FR-007 predicate in `internal/governance/admission`; the existing filter types become aliases; one `serverEdges` addition (R-1) | proposed |
| ED-2 | FR-008: halve the limit at the same `after` within the pass, keeping the earlier pages' candidates; keep the reduced limit per binding (R-2) | proposed |
| ED-3 | One delivery over the limit at page size 1: logged once per episode and retried, never skipped (R-3) | **ruled (lead, Q2)** |
| ED-4 | NFR-005 stays at 2 poll cycles; the design and its test wake within the first cycle (R-4) | proposed; no spec change |
| ED-5 | FR-009: `op.HeldScan` per held request; public cursor unchanged (R-5) | proposed |
| ED-6 | FR-005 binding: the reserved role `observer` with `observer: {agent, owners}`; exactly the grants `observe-activity` and `send`, `limit: 1`, approval needed; v2 exports only; exceptions cannot touch it; rebind and revoke by publish (R-6) | **ruled in principle (lead, observer blockers)**; security review |
| ED-7 | Activity counts every message the owner sent within the project, directed or broadcast; program messages do not count (R-6) | **ruled (lead, Q3)** |
| ED-8 | Observers are never program-eligible: one condition in the single FR-007 predicate, plus one vector. The runbook's `role_filter` stays as defence in depth. **WP02 owns the condition and depends on WP03** (R-1, R-6) | **ruled (lead, Q1)** |
| ED-9 | A server allowlist for observer principals, before the grant check. The nudge is limited to `question` to one named owner (R-6) | **ruled (lead, observer blockers)** |
| ED-10 | FR-001 sources embedded in `internal/install`; `docs/agents/program-messaging.md` folded in and removed (R-7) | proposed |
| ED-11 | FR-002 is `install skill` with one `--check-roots` list and staged publication (R-8) | proposed |
| ED-12 | Freeze rows: tranche 1 writes D88 (agent-bus#176 wording and vector deltas) and D89 (`install skill`); tranche 2 writes one row (observation). Each integration WP renumbers after `main`'s last row at its merge (C-005) | proposed |
| ED-13 | Lanes leave the budget lines alone. Until their tranche's integration WP, `TestSizeGate` may fail only on the components a WP grew, with the delta in its handoff. Reviewers note it, and nothing reaches `main` red (C-006) | **ruled (lead)** |
| ED-14 | Two tranches, two PRs into `main` (R-11) | **ruled (lead, conditional; the condition holds)** |

## Technical Context

**Language/Version**: Go 1.27.4 (`go.mod`; `GOTOOLCHAIN=local GOPROXY=off GOWORK=off`). The
private PRs use the Python 3 standard library and POSIX shell (the existing scripts).

**Primary Dependencies**: the standard library; `go.etcd.io/bbolt` through `internal/storage`;
`golang.org/x/sys`. No new modules (`TestLinkedModules`).

**Storage**: store format 3.
- Tranche 1 stores nothing new.
- Tranche 2 widens `governance/roles` and `governance/policies` in place by one optional member
  (`observer`). There is no new family and no migration step.
- The installer writes plain files in operator-named discovery roots.

**Testing**:
- package tests with `go test` per WP, then one untagged `go test ./...` before a WP is called
  verified;
- real-binary vectors with `go run ./internal/buildgate/vectorgate` in CI's command shape
  (`quickstart.md`);
- `go run ./cmd/contract-test validate` for each touched slice;
- the gates in `internal/contracttest/gates`;
- `go test ./internal/buildgate -run 'TestSizeGate|TestLinkedModules|TestImportGraph|TestRoleAdmissionGuard'`;
- `gofmt -l .` and the hygiene check before every push;
- the private PRs: their existing tests, plus one launcher scenario (PR A) and one adapter fixture
  (PR B).

**Target Platform**: Linux, macOS and Windows.
- CI runs the untagged suite and the slice gates on `ubuntu-latest`, `macos-latest` and
  `windows-latest`.
- The installer handles Windows paths (`filepath.SplitList` uses `;` there) and owner-only files
  through `internal/platform`.
- Windows participation stays attended (C-009).

**Project Type**: a single Go module, `github.com/kentonium3/agent-bus`.

**Performance Goals**:
- NFR-004: a held program read returns within wait + 1 s, with at least 100 unrelated writes during
  the wait. A real held-read test owns this (R-5).
- NFR-005: the next delivery is woken within 2 poll cycles; the design does it in the same cycle.
- `message.activity` is one forward scan per call, a few calls per 5-minute watchdog pass.

**Constraints**:
- C-001 to C-012;
- contracts first (P2);
- isolated rehearsals only (C-011);
- lean-delivery@1;
- public-repo hygiene.

**Scale/Scope**:
- 10 FRs and 7 NFRs;
- 11 WPs in this repository: 8 in tranche 1 and 3 in tranche 2;
- 2 private kitty-light PRs;
- slice-1 vectors:
  - tranche 1 amends `msg-program-replay` and `msg-program-isolation`;
  - tranche 2 adds 6 vectors and 1 fixture and amends `identity-lockout-class-agent`;
- 3 freeze rows: D88 and D89 in tranche 1, one in tranche 2.

**Size estimate (production Go lines):**

| Tranche | Total | By component |
|---|---|---|
| 1 | about +225 to +410 | install +195 to +280; wake +20 to +40; api +10 to +25; messaging −15 to +25; governance +20 to +45; membership about −8; cli +1 to +3 |
| 2 | about +215 to +350 | messaging +110 to +170; governance +60 to +100; api +25 to +45; cli +10 to +20; core +3 to +5; storage +5 to +10 |

The total is below NFR-006's estimate of 800 to 1,500. An under-run needs no action.

## Charter Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.* Re-checked after
revision 2.

- **P1 Deterministic core:** pass. Scope, binding, allowlist, matching, page recovery, the scan
  position and the installer's decisions are all code.
- **P2 Contracts first:** pass with a note.
  - WP01 (tranche 1) and WP10 (tranche 2) land the surfaces, schemas, vectors and freeze rows
    before any handler.
  - Schema edits mirrored by Go tests land with their Go change (PD-15).
  - `install skill` is owned by a Go fixture test (see Complexity Tracking).
- **P3 One writer:** pass.
  - Governance owns roles and the binding.
  - Messaging owns messages, observation and the nudge rule.
  - The API owns the allowlist.
  - Install owns provider assets.
- **P4 Explicit state machines:** pass. There are no state machine changes. The installer and
  poller transitions are in `data-model.md`.
- **P5 Idempotent:** pass. The new operation is a read, the installer is idempotent by content
  hash, and the wake fix never skips or duplicates.
- **P6 Honest results:** pass. Only existing codes are used. An in-scope owner with no messages
  gets `ok` and `latest: null`.
- **P7 Nothing hidden:** pass. The observer's nudges are attributed sends.
- **P8 Deep modules:** pass. One read, one local command, one predicate.
- **P9 API first:** pass. The watchdog uses the server API through the CLI, never the store.
- **P10 Seams:** pass. The alert channel stays a hook (C-008).
- **P11 Least privilege:** pass, revised. The observer is bound to one agent, one project and named
  owners. An explicit operation allowlist and a constrained nudge apply, and it never has program
  eligibility (R-6).
- **P12 Local first:** pass. No new dependencies.
- **P13 One binary:** pass. The skills ship embedded in the binary.
- **P15 Fix forward:** pass. The store is widened in place with the D85 recovery note. There is no
  importer.
- **P16 Deletion:** pass. Three predicate copies and `docs/agents/program-messaging.md` are removed.
- **Review rule:** pass.
- **Lean rule:** pass.
- **Public-repo hygiene:** pass.

## Agent-facing steps and token cost

| Agent-facing step | Classification | Estimated response | Estimated follow-up |
|---|---|---:|---|
| Load the `agent-bus` skill | Mechanical | rendered skill at most about 6,000 tokens (a budget, checked at the WP06 review) | 0 |
| Page recovery for `message read` / `program read` after `response_too_large` | Mechanical | a 40–60 token refusal | 1–5 reads with the same `--after` and a halved `--limit` (25–40 tokens each) |
| `message activity` (a watchdog script, not a model) | Mechanical | 60–100 tokens, or a 40–60 token refusal | 0 |
| `install skill` preview and apply (operator) | Mechanical; replacing foreign content is judgment | 80–120 tokens, plus 40–60 per target | 1 apply with `--yes` (and `--replace <sha256>` after review) |

## Project Structure

### Documentation (this mission)

```
kitty-specs/estate-cutover-01M9ND6C/
├── plan.md              # This file
├── research.md          # Phase 0 output (with the Codex dispositions)
├── data-model.md        # Phase 1 output
├── quickstart.md        # Phase 1 output
├── contracts/
│   ├── message-activity.md   # tranche 2
│   └── install-skill.md      # tranche 1
└── tasks.md             # Phase 2 output (/spec-kitty.tasks)
```

### Source Code (repository root)

```
# tranche 1
internal/governance/admission/          # new: Admits, Entry (FR-007)
internal/governance/{programs,inspect,api}.go
internal/membership/standing.go
internal/messaging/{program_access,messages,program_read}.go
internal/api/{longpoll.go,op/op.go}, internal/api/held_program_read_test.go (new)
internal/wake/poller.go
internal/install/{skill.go (new),handlers.go}
internal/install/skills/agent-bus/{shared,claude,codex}.md   # new, embedded
internal/cli/{commands.go,commands_test.go,agent_instructions_test.go (new)}
internal/buildgate/{gates_test.go,role_admission_guard_test.go (new)}
internal/contracttest/gates/{fr016_test.go,testdata/…}
docs/design/slice-1-contracts/{surfaces,freeze,contract-tests}.md, vectors/program-messaging.json
docs/design/slice-6-contracts/{surfaces.md,schemas/cli/install.skill.response.schema.json}
docs/design/{data-model,slice-plan,target-design}.md, docs/design/fresh-start.md (new)
docs/agents/program-messaging.md        # removed (folded into the skill)
# tranche 2
internal/messaging/activity.go (new)
internal/governance/{shapes,policies,observer}.go (observer.go new)
internal/api/{pipeline.go,observer_allowlist.go (new)}
internal/core/types.go                  # RoleEntry.Observer
internal/cli/shapes.go
internal/storage/migrate/frozen.go
docs/design/slice-1-contracts/schemas/, vectors/activity.json, vectors/fixtures/observer_team.json
docs/design/slice-5-contracts/schemas/  # operation enums
```

**Structure Decision**: the existing single Go module. New code goes into the owning components.
No new top-level directory.

## Complexity Tracking

| Violation | Why Needed | Simpler Alternative Rejected Because |
|---|---|---|
| `install skill`'s contract check is a Go fixture test, not a slice-6 vector (P2 "black-box contract test") | It must assert file bytes, an untouched credential file, backup placement, restoration after a failed publish and a byte-identical second run | The vector harness has no file-content assertions. The test still drives CLI dispatch and validates every JSON result against the published schema |
| One new `serverEdges` entry (`internal/governance/admission`) | Membership and messaging must call a governance-owned predicate | Importing governance from membership creates a test import cycle. `internal/core` is in the exact `contract` budget |
| A reserved role name (`observer`) with a fixed shape | The lead's ruling binds observation to an identity, a project and named owners, with no reliance on configuration | A separate binding store family and operator command: more surface for the same property. The cutover store is fresh, so no existing role collides |

## Implementation Concern Map

> **Note**: Implementation concerns are NOT work packages and are NOT executable units.
> `/spec-kitty.tasks` translates these into executable WPs — one concern may become
> multiple WPs; multiple small concerns may merge into one WP. Do not label concerns
> with WP-style IDs or sequencing language.

### IC-01 — Contracts for skill installation and the agent-bus#176 wording (tranche 1)

- **Purpose**: freeze the corrected program-messaging statements and the new install command
  before code.
- **Relevant requirements**: FR-010, FR-002, C-005.
- **Affected surfaces**:
  - slice-1 `surfaces.md` (the retry and reconcile passages), `freeze.md` (D88 and D89) and
    `contract-tests.md`;
  - `vectors/program-messaging.json` (`msg-program-replay`, `msg-program-isolation`);
  - slice-6 `surfaces.md` and the `install.skill` CLI schema;
  - the freeze-row pins.
- **Sequencing/depends-on**: none.
- **Risks**: an amended vector that is red on `main` would mean the wording does not describe
  current behaviour. It must pass on the `main` binary.

### IC-02 — Observation contracts (tranche 2)

- **Purpose**: freeze `message.activity`, the binding, the allowlist and the nudge rule before code.
- **Relevant requirements**: FR-005, NFR-003, NFR-007, C-005.
- **Affected surfaces**:
  - slice-1 `surfaces.md` (a new section), the `message.activity` HTTP and CLI schemas;
  - `vectors/activity.json` and `fixtures/observer_team.json`, the identity-lockout vector;
  - the freeze row, the frozen and active ids.
- **Sequencing/depends-on**: the tranche-1 contracts.
- **Risks**: a schema mirrored by Go tests must land with the Go change instead.

### IC-03 — Observer binding, allowlist and observation (tranche 2)

- **Purpose**: a bound observer reads named owners' activity metadata and nudges them, and nothing
  else.
- **Relevant requirements**: FR-005, NFR-001, NFR-003, NFR-007.
- **Affected surfaces**: governance (validation, the binding, a digest test); the admission
  condition; the API allowlist; messaging `activity.go` and the nudge check; core types; the common
  and store schemas; `frozen.go`; the CLI define and shape; the slice-5 enums and pins.
- **Sequencing/depends-on**: IC-02, IC-04.
- **Risks**: security-critical. Leaks through listings, programs, refusals, exceptions or broad
  sends. A named security review with two rounds.

### IC-04 — One program role-admission predicate (tranche 1)

- **Purpose**: remove the drift risk of three copies (agent-bus#173).
- **Relevant requirements**: FR-007.
- **Affected surfaces**:
  - `internal/governance/admission/` (new), `governance/{programs,inspect,api}.go`;
  - `membership/standing.go`, `messaging/{program_access,messages}.go`;
  - the guard, and the `serverEdges` line.
- **Sequencing/depends-on**: none.
- **Risks**: an alias that changes a wire shape; guard false positives.

### IC-05 — Wake progress past oversized pages (tranche 1)

- **Purpose**: wakes never stop on one large page (agent-bus#174).
- **Relevant requirements**: FR-008, NFR-005.
- **Affected surfaces**: `internal/wake/{poller,poller_test}.go`.
- **Sequencing/depends-on**: none.
- **Risks**: a lost candidate or a skipped delivery when the page size changes mid-pass.

### IC-06 — Held program read without rescans (tranche 1)

- **Purpose**: each wake of a held read examines only newer records (agent-bus#175).
- **Relevant requirements**: FR-009, NFR-004.
- **Affected surfaces**: `internal/api/op/op.go`, `internal/api/longpoll.go` and its test, a new
  `internal/api/held_program_read_test.go`, `internal/messaging/program_read.go` and its test.
- **Sequencing/depends-on**: none.
- **Risks**: an advanced position must never bypass the access recheck.

### IC-07 — Participation skill content and its example check (tranche 1)

- **Purpose**: one accurate Go skill in Claude and Codex variants.
- **Relevant requirements**: FR-001, SC-001, C-012, NFR-001.
- **Affected surfaces**: `internal/install/skills/agent-bus/*.md`,
  `internal/cli/agent_instructions_test.go`, and `docs/agents/program-messaging.md` (removed).
- **Sequencing/depends-on**: none. `message activity` is not taught to agents; it is a script
  call, so tranche 2 needs no skill change.
- **Risks**: a command the binary lacks; a skill too long to load cheaply.

### IC-08 — Skill installation (tranche 1)

- **Purpose**: install per provider and hat, with exactly one visible skill.
- **Relevant requirements**: FR-002, NFR-001, NFR-002, SC-002.
- **Affected surfaces**: `internal/install/{skill.go,skill_test.go,handlers.go}` and
  `internal/cli/{commands,commands_test}.go` (the `install.skill` hunk and row).
- **Sequencing/depends-on**: IC-07, IC-01.
- **Risks**: a second visible skill; symlinks; Windows owner-only files; a half-replaced tree.

### IC-09 — Fix-forward documentation (tranche 1)

- **Purpose**: the design docs match the fresh-start ruling.
- **Relevant requirements**: FR-010.
- **Affected surfaces**: `docs/design/{data-model,slice-plan,target-design,fresh-start}.md`,
  `fr016_test.go` and its testdata.
- **Sequencing/depends-on**: none.
- **Risks**: machine-specific detail in a public doc.

### IC-10 — Integration, shared counters and close (once per tranche)

- **Purpose**: the measured cap raises, freeze-row renumbering, the joined-candidate run, known
  limitations and the lean audit.
- **Relevant requirements**: NFR-006, C-005, C-006, SC-005.
- **Affected surfaces**: the `internal/buildgate/gates_test.go` budget lines; `freeze.md` and
  `freeze-rows.txt` (renumbering only).
- **Sequencing/depends-on**: every concern of the tranche.
- **Risks**: `main` moves, so the freeze numbers shift.

## Test budget (posture rule 3)

**Layers:**

| Layer | What it owns |
|---|---|
| Black-box HTTP vectors on the real binary | observation semantics, binding, rebind, allowlist, nudge rule, lockout (tranche 2); the agent-bus#176 replay and reconcile behaviour (tranche 1) |
| Admission table test plus `TestRoleAdmissionGuard` | FR-007; the observer row is added in tranche 2 |
| One `poller_test.go` case (a later-page overflow) | FR-008 and NFR-005; `TestPagingWithAfter`'s assertion is updated |
| The `program_read_test.go` held scenario | FR-009's scan position and revocation |
| `TestHeldProgramReadUnrelatedCommits` | NFR-004 in a real held read |
| One `longpoll_test.go` row | the wiring |
| `TestAgentInstructionCommandsParse` | FR-001 |
| `TestInstallSkill` (through CLI dispatch) | FR-002, NFR-002 and the installer half of NFR-001 |
| `TestFR016` (extended) and `TestFreezeRows` | FR-010 |
| Governance validation table and a legacy-digest pin test | the export rules (tranche 2) |
| The joined-candidate runs | cross-WP integration only; they own no behaviour |

Each owning test fails on `main` (positive control), as listed in research. The exception is the
two agent-bus#176 vectors, which document current behaviour and must pass on `main`.

**Must-cover security cases (tranche 2 unless marked).** Each is in a named vector or test with a
positive control on the same fixture.

| Case | Owner | Positive control |
|---|---|---|
| Time and kind only; never a body, subject or program activity; broadcast and directed both count | `msg-activity-observe` | — (this is the approved half) |
| A body containing the prefix does not match | `msg-activity-match` | the owner's subject match |
| An unknown owner, a foreign owner, an unnamed same-role owner and an unbound agent get byte-identical `forbidden` null | `msg-activity-scope-refused`, `activity_test.go` row | `msg-activity-observe` succeeds first |
| A rebind drops the old owner | `msg-activity-rebind` | the lead stays allowed |
| Listings, reads, work, programs and any program scope (known or unknown) are refused with one envelope, under **no** role filter | `msg-activity-allowlist` | project-scope inspect, acknowledge and refresh succeed |
| Never program-eligible | the admission table row, plus `msg-activity-allowlist` | other roles admitted on the same program |
| Nudge: only a `question` to one named owner | `msg-activity-nudge` | a `question` to the lead succeeds |
| Exceptions cannot grant or revoke observation; v1 exports cannot define the role; legacy digests unchanged | governance validation table, digest pin test | a valid v2 export publishes |
| Lockout covers the new route | `identity-lockout-class-agent` | existing steps |
| (T1) A revocation during a held read after the position advanced returns no content | the `program_read_test.go` held scenario | the first snapshot is admitted |
| (T1) The installer never touches a provider credential file and prints no secret | `TestInstallSkill` and the secret scanner | the skill is written beside it |
| (T1) One predicate everywhere | `TestRoleAdmissionGuard` | it reports the three copies on `main` |

## Work packages

Three planning lanes. Codex implements each WP, and a Claude review round follows each one while
the lane starts its next WP. Each WP prompt:
- pastes the posture block;
- names the owned files, the sanctioned out-of-map edits, the vectors to turn green and the
  components it grows (with the measured delta in the handoff);
- gives the exact commands from `quickstart.md`.

**Ownership.** Every file has exactly one owning WP, and the lists are disjoint. A cross-WP edit is
allowed only as a listed sanctioned out-of-map edit, in a named hunk.

Abbreviations:
- `s1/`, `s5/` and `s6/` are the slice contract directories under `docs/design/`;
- `gates/` is `internal/contracttest/gates/`.

| WP | Tranche | Lane | Title | Owned files / areas | Depends | Estimate |
|---|---|---|---|---|---|---|
| WP01 | 1 | A | Contracts: agent-bus#176 wording and vectors; `install skill` | `s1/{surfaces,freeze,contract-tests}.md`; `s1/vectors/program-messaging.json`; `s6/surfaces.md`, `s6/schemas/cli/install.skill.response.schema.json`; `gates/testdata/{freeze-rows.txt,frozen-vector-ids.txt}`, `gates/active_ids_test.go` | — | ½ day; 0 product |
| WP03 | 1 | B | One role-admission predicate (agent-bus#173) | `internal/governance/admission/` (new); `internal/governance/{programs,inspect,api}.go`; `internal/membership/standing.go`; `internal/messaging/{program_access,messages}.go`; `internal/buildgate/role_admission_guard_test.go` (new) | — | ½ day; −30 to +5 |
| WP04 | 1 | B | Wake progress past oversized pages (agent-bus#174) | `internal/wake/{poller,poller_test}.go` | — | ½ day; +20 to +40 |
| WP05 | 1 | B | Held read without rescans (agent-bus#175) | `internal/api/op/op.go`; `internal/api/{longpoll,longpoll_test,held_program_read_test}.go`; `internal/messaging/{program_read,program_read_test}.go` | — | ½ day; +15 to +35 |
| WP06 | 1 | C | Participation skill and example check (FR-001) | `internal/install/skills/agent-bus/*.md` (new); `internal/cli/agent_instructions_test.go` (replaces `program_messaging_doc_test.go`); remove `docs/agents/program-messaging.md` | — | 1 day; 0 product |
| WP07 | 1 | C | `install skill` (FR-002) | `internal/install/{skill,skill_test,handlers}.go`; `internal/cli/{commands,commands_test}.go` | WP06, WP01 | 1 day; +195 to +285 |
| WP08 | 1 | B | Fix-forward docs (FR-010 doc part) | `docs/design/{data-model,slice-plan,target-design,fresh-start}.md`; `gates/fr016_test.go`, `gates/testdata/fr016/` | — | ½ day; 0 product |
| WP09 | 1 | A | Tranche-1 integration and close | `internal/buildgate/gates_test.go` budget lines; renumbering D88 and D89; the joined-candidate run; known limitations; lean audit | WP01, WP03 to WP08 | ½ day; 0 product |
| WP10 | 2 | A | Observation contracts | `s1/schemas/{http,cli}/message.activity.*`; `s1/vectors/activity.json`, `s1/vectors/fixtures/observer_team.json` (new); `s1/vectors/identity-lockout.json` | WP09 | ½ day; 0 product |
| WP02 | 2 | A | Observer binding, allowlist, `message.activity` and nudge rule (FR-005) | `internal/messaging/{activity,activity_test,api}.go`; `internal/governance/{shapes,policies,observer}.go` and their tests; `internal/core/types.go`; `internal/api/{pipeline,observer_allowlist}.go` and its test; `internal/api/routes_test.go`; `internal/cli/shapes.go`; `s1/schemas/common.schema.json`, `s1/schemas/store/governance-{roles,policies}.schema.json`; `internal/storage/migrate/frozen.go`; `s5/schemas/**` enums; `gates/testdata/slice4b-contract-pins.txt` | WP10, WP03 | 1½ days; +215 to +350 |
| WP11 | 2 | A | Tranche-2 integration and close | budget lines; renumbering the tranche-2 row; the joined-candidate run; known limitations; lean audit | WP02, WP10 | ½ day; 0 product |
| — | 1 | — | Tranche-1 mission review (Claude) and post-merge Codex review over the tranche-1 diff, fixes, PR into `main`, three-OS CI | — | WP09 | 1 day |
| — | 2 | — | The same for tranche 2 | — | WP11 | 1 day |

The WP02 identifier is kept from revision 1 so the lead's "two WP02 review rounds" still points at
the FR-005 server WP. `/spec-kitty.tasks` may split WP02 into a binding-and-allowlist WP and an
activity-and-nudge WP within tranche 2. The security review then covers both.

**Sanctioned out-of-map edits** (each a separate hunk)

| WP | File (owner) | Edit | Rationale |
|---|---|---|---|
| WP03 | `internal/buildgate/gates_test.go` (WP09) | add `internal/governance/admission` to `serverEdges` only | `TestImportGraph` must allow the edge in the commit that adds it |
| WP02 | `internal/governance/admission/admission.go` (WP03) | the one Q1 condition: role `observer` is never admitted, and its table row | the lead's Q1 ruling: inside the single predicate |
| WP02 | `internal/messaging/messages.go` (WP03) | one call to the nudge check in the send path | the nudge rule lives in `activity.go`; the send path needs one call line |
| WP02 | `internal/cli/{commands,commands_test}.go` (WP07) | the `message.activity` define line and its options row | the grammar lives in the CLI table |
| WP10 | `s1/{surfaces,freeze,contract-tests}.md`, `gates/testdata/{freeze-rows.txt,frozen-vector-ids.txt}`, `gates/active_ids_test.go` (WP01) | the `message.activity` section, the tranche-2 freeze row and the ids; re-pin | contracts first for tranche 2 |
| WP02 | `s1/surfaces.md`, `s1/freeze.md`, `gates/testdata/freeze-rows.txt` (WP01) | only if review changes the tranche-2 row text; re-pin | the contract text follows the reviewed code |
| WP11 | `internal/buildgate/gates_test.go` budget lines (WP09) | the tranche-2 raises | tranche-2 integration |
| WP09, WP11 | `s1/freeze.md`, `gates/testdata/freeze-rows.txt` (WP01) | renumber their tranche's rows after `main`'s last row; re-pin | C-005 |

**Freeze rows and size caps by tranche.**

| | Tranche 1 (WP09) | Tranche 2 (WP11) |
|---|---|---|
| Freeze rows | D88 (agent-bus#176 wording plus vector deltas), D89 (`install skill`); renumbered at merge | one row (observation: operation, grant, binding, allowlist, nudge rule, enums, lockout step); numbered after `main`'s last row at merge |
| Size caps raised by measured delta | install, wake, api, messaging, governance (`admission`), cli plus `cmd/agent-bus` (+1 to +3; already at the cap) | messaging, governance, api, cli, `contract` (core, exact), storage (`frozen.go`) |
| Red `TestSizeGate` allowed | in WP03 to WP07 lanes, own components only, until WP09 | in WP02's lane, own components only, until WP11 |

**Schedule, tranche 1, against Thursday 2026-12-17.** The plan is dated Saturday 2026-12-12.
Codex does about one WP per half-day per lane, with a Claude review round for each.

| Day | Lane A | Lane B | Lane C | Elsewhere |
|---|---|---|---|---|
| Sun 12-13 | WP01 (AM) and its review | WP03 (AM); WP04 (PM) | WP06 | private PR A design note and its post-plan review; census starts |
| Mon 12-14 | — | WP05 (AM); WP08 (PM) | WP07 | private PR A build and tests (no mission dependency) |
| Tue 12-15 | WP09 (from noon, after WP07's review); then the tranche-1 mission review and post-merge Codex review (PM) | — | — | **noon checkpoint**; private PR A pre-merge review; runbook draft; census done |
| Wed 12-16 | fixes (one round); PR into `main`; three-OS CI; merge | | | private PR A merged; isolated rehearsal starts on the merged binary (PM) |
| Thu 12-17 | buffer (second fix round or a CI rerun) | | | rehearsal receipt; runbook and checklist final |

**Critical path, tranche 1:** WP06 → WP07 → WP07 review → WP09 → mission and post-merge reviews →
fixes → PR CI → merge (12-16) → isolated rehearsal, which runs PR A's fixtures (12-16 to 12-17).
Private PR A runs in parallel and must merge by 12-16 to enter the rehearsal.

**Verdict, tranche 1:** it fits 2026-12-17 with about half a day of slack. That slack covers one
extra fix round or one red three-OS CI rerun, not both.
- **Checkpoint at noon on 12-15.** If WP09 cannot start, WP05 (agent-bus#175) and WP08 (the FR-010
  doc part) move to the tranche-2 PR. Neither blocks wakes or security.
- That move needs the SC-005 edit listed under "Required spec.md edits", with the lead's approval.
- Never cut WP01, WP03, WP04, WP06, WP07, private PR A or the rehearsal.

**Why FR-005 does not fit tranche 1 (the lead's test).** WP10 would be Sunday afternoon. WP02
(1½ days) would run Monday to Tuesday morning, and its review rounds Tuesday afternoon and
Wednesday morning. WP09 would come Wednesday afternoon, the reviews and fixes Thursday, and the PR
and three-OS CI would finish after Thursday. Private PR B could not merge, and there would be no
rehearsal. So it is two tranches.

**Schedule, tranche 2, before 2027-01-05.** The dates allow for the holidays, and the lead may
compress them.

| When | Step |
|---|---|
| 12-15 to 12-16 | private PR B design note against `contracts/message-activity.md`, and its post-plan review (no code dependency) |
| 12-17 to 12-18 | WP10 after the tranche-1 merge, with its review |
| 12-18 to 12-22 | WP02, then security round 1, fixes, security round 2 |
| 12-23 | WP11, the tranche-2 mission review and the post-merge Codex review |
| by 12-30 | fixes, PR into `main`, three-OS CI, merge |
| by 01-02 | private PR B build, its pre-merge review and merge |
| by 01-04 | tranche-2 isolated rehearsal and receipt |

**Critical path, tranche 2:** WP10 → WP02 → two security rounds → WP11 → reviews → PR → private PR
B → rehearsal. It has about two working days of slack before 2027-01-05.

## Separate deliverables: two kitty-light PRs in the private operations repository

Both use the kitty-light vehicle (lead ruling, C-003). They are in this mission's scope and tracked
in the mission record by link.

| | PR A: autostart (FR-003, FR-004) | PR B: watchdog adapter (FR-006) |
|---|---|---|
| Tranche | 1 (merge by 12-16) | 2 (merge before 2027-01-05, after the tranche-2 PR) |
| Content | launch or resume through `agent-bus launch print [--resume]`; readiness from a Go call; alerts through `agent-bus message send --kind blocker --to role:lead`, plus the existing `alert_command` hook either way (C-008); the unit depends on the Go controller unit; manifest validation refuses Python-only fields | the store reader is replaced by `agent-bus message activity`, and `nudge.sh` by `agent-bus message send --kind question --to <owner>` under the bound observer agent's session; `session refresh` each pass; fresh state files; owners rebound by a governance publish that the runbook describes |
| Dependency | commands already on `main` only | the tranche-2 contract to build; the tranche-2 PR merged before it merges |
| Owning checks | the existing autostart tests unchanged (FR-004); one launcher scenario against a stub Go bus (FR-003) | the existing watchdog tests; one adapter fixture: one nudge per window, none when blocked, weekly `met` and `missed`, and a refusal outside scope |
| Owner | a worker named by the lead | a worker named by the lead |

Point-cuts for each PR:
- **post-plan:** paula-patterns and debugger-debbie on the design note;
- **pre-merge:** reviewer-renata and Codex, with a different-model Claude reviewer if Codex is
  rate-limited.

## Operations deliverables (private operations repository; not WPs)

All of these live under `docs/programs/agent-bus-go/` in the private operations repository. The
mission record links commits without copying content.

| Deliverable | Owner | Due | Evidence |
|---|---|---|---|
| Estate census: every session, project, role, hat (both hats on all three machines, with an explicit work-hat disposition), provider, machine, workspace, launch mechanism, skill roots and shadows, and disposition | the lead; one worker per machine; Kent confirms each hat's disposition | 12-15 | census commit |
| Cutover runbook: freeze, drain, snapshot, stop old participants, Go bring-up, re-enrolment, verify, recovery and monitoring acceptance, retirement, close. It includes per-machine `install skill` targets and `--check-roots`, the observer binding publish and rebind steps, and the program `role_filter` (defence in depth) | the lead | draft 12-15, final 12-17; observer steps final by 01-04 | runbook commits |
| Execution checklist with evidence receipts | the lead | 12-17 | checklist commit |
| Isolated rehearsal, tranche 1 (quickstart) | a worker named by the lead | 12-16 to 12-17 | rehearsal receipt |
| Isolated rehearsal, tranche 2 (quickstart) | a worker named by the lead | by 01-04 | rehearsal receipt |
| Native bus-host acceptance (reboot, unit lifetime, independent alert) | the lead; Kent performs disruptive steps | at activation, on or after 2027-01-05 | acceptance record |

## Risks

| Rank | Risk | Mitigation |
|---|---|---|
| likely | Size caps exceeded (install, messaging, governance, cli, api, wake; in tranche 2 the exact `contract` budget) | ED-13: lanes record deltas; each integration WP raises by the measured delta |
| likely | `main` moves before a merge, so the freeze numbers collide | each integration WP renumbers and re-pins (C-005) |
| likely | spec-kitty's mission flow assumes one consolidate and one PR, but the plan needs two PRs | question L1 for the lead; tranche-2 WPs depend on WP09 and do not enter a lane before the tranche-1 PR is cut |
| plausible | The observer reaches listings or programs | the allowlist and the predicate condition; `msg-activity-allowlist` under no role filter; security review |
| plausible | The observation response or a refusal leaks more than metadata | closed schema; exact bodies in vectors; one identical refusal envelope; security review |
| plausible | The skill teaches a command or flag the binary lacks | the grammar test with a planted-bad control; the rehearsal follows only the skill |
| plausible | A backup or leftover Python skill is a second visible skill | backups outside discovery roots; the `--check-roots` refusal; the runbook lists every root |
| plausible | Tranche-1 schedule: an extra review round or a red three-OS CI uses the only slack | the noon checkpoint on 12-15; the cut order |
| plausible | Tranche 2 slips over the holidays | it has about two working days of slack; Python stays daily-use until activation, so a slip delays activation, not safety |
| rare | One delivery exceeds the response cap at page size 1 | known limitation (ED-3) |

**Security reviewer's brief for FR-005 (WP02; named "FR-005 observer least-privilege brief").**
The reviewer is Claude Opus, not the implementer's model, for at least two rounds. The brief pastes
the posture block. It asks the reviewer to confirm each item with file and line:
1. Check order matches `contracts/message-activity.md`: auth, decode, allowlist, grant, standing,
   then binding and owner. Only session bearers reach the handler.
2. The allowlist refuses every operation not listed, and every `program:` scope, with
   byte-identical `forbidden` null before any handler or lookup.
3. `admission.Admits` never admits `observer`, and no other admission path exists (the guard).
4. The binding checks `Principal.AgentID` and `owners`. Unknown, foreign and unnamed owners and
   unbound agents get one identical envelope.
5. Governance refuses any other shape for the role, exceptions that touch observation, and the
   role in v1 exports. Legacy digests are unchanged.
6. The nudge rule allows only a `question` to one named owner, with no program.
7. The response is a closed object with no body, subject, recipients, ids or program activity, and
   a body containing the prefix never matches.
8. There is no store or file path outside the messaging service, and outputs carry no secret
   (NFR-001).
9. The residual risk (subject inference by prefix probing) is recorded.

## Known limitations (rare; no defence, no test)

- If a future cap change lets one delivery exceed the CLI response limit, its binding logs
  `response_too_large` and stops waking until that delivery is read with a smaller page or
  acknowledged.
- The wake page size stays reduced until the attach process restarts.
- `message.activity` scans every message forward on each call; there is no sender index.
- Repeated prefix queries can infer the subjects (never the bodies) of a named owner's project
  messages.
- Owners reply to an observer's nudge into an inbox the observer cannot read; the allowlist refuses
  `message.read`. The watchdog ignores replies, as the Python one did.
- An owner active only in programs looks idle, because program messages do not count.
- A new provider conversation gets a new session id, so the operator republishes the binding.
- The installer does not discover provider roots; the operator names them per machine, provider
  and hat.

## Questions for the lead

Revision 1's Q1 to Q3 are ruled (ED-3, ED-7, ED-8).
- **L1 (process, needed before `/spec-kitty.tasks`).** How do the two PRs map onto spec-kitty?
  - **(a)** One mission. The tranche-1 PR is cut from the mission branch after WP09, while WP10,
    WP02 and WP11 stay planned with dependencies on WP09. Mission consolidation happens after WP11.
  - **(b)** Tranche 2 becomes a follow-on mission that reuses this research and
    `contracts/message-activity.md`.

  **Recommended: (b).** It keeps one consolidate per PR, and it avoids an unexpected-workflow
  fault from a mid-mission PR. If (b) is chosen, the spec edits below change only the scope lines.
- **L2.** Should the tranche-2 dates be compressed (WP02 starting 12-17 in a free lane) or kept
  holiday-padded as above?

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

**Charter relation:**
- The charter's lean rule matches this posture.
- Amendment 2 says a cap rises "in the same commit" as the growth. ED-13 (the lead's 2026-12-12
  ruling) moves every raise to the tranche's integration WP. This mission follows the lead's
  ruling: lanes still measure each delta, and the integration WP raises each cap by exactly that
  delta, with the reason.

## Required spec.md edits (for the lead; spec.md is not edited here)

1. **FR-005:** replace "granted per observer identity, scoped to approved projects and owners" with
   "granted to one bound observer agent per project, for named owner sessions recorded in the
   project's governance and changed only by a governance publish; the observer is never
   program-eligible, may call only the observation read, a nudge send of kind question to one named
   owner, and its own session and project-standing housekeeping". Change "(time, kind, subject or
   match flag)" to "(time, kind, match flag and match time; no subject)". Change "latest sent
   activity" to "latest message the owner sent within the project, directed or broadcast;
   program messages do not count".
2. **NFR-007:** "An observer identity can call 0 operations other than observation, the nudge send
   (kind question, to one named owner) and its own session and project-scope standing housekeeping
   (`session.refresh`, `session.leave`, `session.join`, `identity.renew`, project-scope
   `governance.inspect` and `governance.acknowledge`), verified by the refusal vectors under a
   program with no role filter."
3. **User Story 4, scenario 1:** "latest sent activity" becomes "the latest message S sent within
   P, directed or broadcast". **Scenario 2:** add "and the same refusal for an owner removed by a
   republished binding".
4. **Edge cases:** add "An observer asks about any program, known or unknown, or for a session
   listing: refused with one identical response and no data."
5. **Key Entities, Observer identity:** "a bus identity bound by governance to one agent, one
   project and named owner sessions, holding the reserved observer role; never admitted to a
   program."
6. **Assumptions, observation grant shape:** "decided in the plan (ED-6, ED-9) and ruled by the
   lead on 2026-12-12."
7. **C-003:** "FR-003 and FR-004 land as one kitty-light PR (tranche 1), and FR-006 as a second
   kitty-light PR (tranche 2), both in the private operations repository with both review
   point-cuts. This repository holds only the Go side, in two PRs: tranche 1 and tranche 2
   (FR-005)."
8. **SC-006:** "Cutover-ready by 2026-12-17 for tranche 1: (a) the tranche-1 PR merged into `main`
   and private PR A merged; (b) the tranche-1 isolated rehearsal passed; (c) census done; (d)
   runbook written. Tranche 2 (FR-005, FR-006) by 2027-01-05: the tranche-2 PR and private PR B
   merged, and the tranche-2 rehearsal passed, before activation."
9. **SC-005:** "closed by the merged mission PR" becomes "closed by the merged tranche-1 PR". If the
   12-15 checkpoint moves WP05 and WP08, agent-bus#175 and the FR-010 doc part are "closed by the
   tranche-2 PR".
10. **SC-004 and the FR-005 and FR-006 test lines:** they are owned in tranche 2. The wording is
    unchanged, but the "Delivered" notes name tranche 2.
11. **NFR-006:** unchanged. The plan notes an expected under-run (about +440 to +760).

## Amendment 2026-12-12: tranche 2 becomes a follow-on mission

Ruling: the program lead, bus discussion "L1 (b) follow-on mission; L2 keep padding", 2026-12-12. Tranche 2 is not part of this mission. WP10 (observation contracts), WP02 (observer binding, allowlist, `message.activity`, nudge rule) and WP11 (tranche-2 integration) move to a follow-on mission. Private PR B (the watchdog adapter) moves with them. The follow-on reuses this plan's observer decisions, research.md R-6 and contracts/message-activity.md as its starting design. Its dates keep the holiday padding (L2) and it must land before 2027-01-05.

This mission's work packages are tranche 1 only: WP01, WP03, WP04, WP05, WP06, WP07, WP08 and WP09. Its PR goes from feat/estate-cutover into main. Private PR A (autostart, FR-003 and FR-004) lands in the private operations repository; WP09 records its merge and the tranche-1 rehearsal as evidence. The Q1 admission rule (observer roles are never program-eligible) belongs to the follow-on's WP02; WP03 only consolidates the predicate. The reserved role name `observer` and rebinding-as-republish go into the cutover runbook. The spec amendment of the same date moves FR-005, FR-006, NFR-003, NFR-007 and SC-004.

## Amendment 2026-12-12 (evening): install skill deferred to the follow-on mission

Correction 2026-12-12 (evening), per the lead's ruling 19:04Z (WP06 deferred). Ruling: the program
lead, bus discussion "Rulings: defer WP06 (A) and off-path items (B)", 2026-12-12 19:04Z, under
Kent's decision D5 (cutover on 2026-12-13). This mirrors the spec.md evening amendment and its
addendum. The following move to the follow-on mission and are left in place as registered text:
- **FR-002** (the "FR-002 installer (T1)" summary bullet and FR-002 in the tranche-1 list) and its
  **IC-08** concern (FR-002, NFR-002, SC-002);
- **ED-11** (`install skill` with one `--check-roots` list and staged publication);
- the old **WP07 row** in "Work packages" (`install skill`, now WP06 in tasks.md, canceled), with
  its +195 to +285 estimate and the install and cli cap raises in "Freeze rows and size caps by
  tranche"; the tranche-1 total expectation becomes about +30 to +125 lines;
- the **test-budget row** `TestInstallSkill` (FR-002, NFR-002 and the installer half of NFR-001),
  the T1 must-cover row "The installer never touches a provider credential file", the
  Complexity Tracking row for the Go fixture test, and the "install skill preview and apply"
  agent-facing step;
- the **known limitation** "The installer does not discover provider roots"; it is replaced in
  this mission's PR body by "install skill deferred to the follow-on (FR-002)";
- research.md **R-8**.

What stays in this mission: WP01 keeps the `install skill` contract (`contracts/install-skill.md`,
slice-6 surfaces text and schema, provisional freeze row D89) as contract-first work for the
follow-on. The cutover runbook and the tranche-1 rehearsal install the approved WP05 skill files by
the plain-copy assembly in quickstart.md (evening note); the runbook's per-machine `install skill`
targets and `--check-roots` become plain-copy targets plus a by-hand shadow check. NFR-001 is
evidenced by WP05 T023 (skill text) and WP08 T038 step 3 (rehearsal and PR A fixture output). The
critical path is WP05 and WP07 approved, then WP08 (tasks.md, evening correction).
