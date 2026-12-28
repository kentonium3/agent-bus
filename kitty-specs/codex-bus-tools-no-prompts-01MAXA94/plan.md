# Implementation Plan: Codex uses the bus tools without per-command approval

**Branch**: `kitty/mission-codex-bus-tools-no-prompts-01MAXA94` (target `feat/codex-bus-tools`, then a PR into `main`) | **Date**: 2026-12-28 | **Spec**: [spec.md](spec.md)
**Input**: Mission specification from `kitty-specs/codex-bus-tools-no-prompts-01MAXA94/spec.md`

**Security property: pre-approval**, meaning which bus tools Codex runs without asking the
operator. The installer pre-approves exactly 21 everyday tools plus the two D134 join tools,
holds `wake_configure` out, never overrides an operator value and never widens Codex's sandbox.
Every work package that touches the list, the entry writer or the descriptors is reviewed
against this property.

Planning answers come from the spec (final) and the lead's brief; the discovery interview was
skipped at the requester's instruction. Evidence for every decision is in
[research.md](research.md), with file:line references.

## Summary

Codex prompts for every bus MCP tool because `install configure` writes
`approval_mode = "approve"` for the two join tools only. The installer's Codex entry gains
`approve` for the 21 everyday tools when the operator has not set them, and nothing for
`wake_configure`. On the shell route, a participant command whose write the sandbox refuses
(bearer store, attempt store, client config directory create) now refuses with a new catalogued code,
`location_not_writable`, with a next step that names the MCP route, instead of the misleading
`unsafe_location`; every other caller keeps `unsafe_location` unchanged. No tool gains
`readOnlyHint` (every bus read renews the session lease, which is a change to the environment;
ruling R1, reaffirmed by the post-plan review fold of 2026-12-28). The Codex skill tells seats
to use the MCP tools, and a new operator page documents the shell route's settings and the
credential read limit. A freeze-log row D136 amends D134.

## Technical Context

**Language/Version**: Go 1.27.4 (pinned toolchain, `GOTOOLCHAIN=local`)
**Primary Dependencies**: Go standard library and `golang.org/x/sys` (existing); no new module
**Storage**: client files only (Codex `config.toml` entry, client config and state directories); no store change, no migration
**Testing**: `go test` unit and package tests; contract gates (`TestFreezeRows`, `TestSlice4bContractPins`, coverage validation); one new CLI contract vector; a live `codex exec` probe (FR-005) and a `codex sandbox` check (SC-003)
**Target Platform**: Linux and macOS for the new refusal mapping; Windows unchanged (known limit); codex-cli 0.171.0 reference
**Project Type**: single Go module (`github.com/kentonium3/agent-bus`)
**Performance Goals**: none new
**Constraints**: C-001 to C-005 (no sandbox widening, no rules file, one owned entry, accepted locations unchanged, credential read limit documented only); NFR-003 (no secret or token path in any new text); charter P2 contracts first, P6 catalogued code plus next step
**Scale/Scope**: 3 work packages (post-plan r1 fold 6); 24 MCP tools; 1 new catalogue code (86 -> 87)

## Charter Check

Charter: `.kittify/charter/charter.md`.

| Principle | Check | Result |
|---|---|---|
| P2 Contracts first | The D136 row (every decision) lands in WP01, before any Go change; in WP02 the catalogue code, the envelope and the 12 CLI schemas are written before the Go change, and land with the vector that asserts the code (post-plan r1 fold 6) | pass |
| P6 Honest results | The new code has its own message and a next step true for the case; `unsafe_location` stays for genuinely unsafe paths | pass (this is the point of FR-011) |
| P8 Small surfaces | One installer list, one classifier helper; no new command or tool | pass |
| P9 API first | The skill points seats at the documented MCP tools | pass |
| P11 Least privilege, secrets | Pre-approval covers exactly the listed tools; no sandbox widening; no token path in docs, refusals or skill text | pass |
| P1 / Directive 6 | The refusal's next step is fixed text; no next step depends on prose interpretation | pass |
| Public-repo hygiene | Docs name directories generically; examples use placeholders | pass |
| Review rule | Implementer and reviewer are different models; judgment reviews at tier or higher | to be applied in review |
| Lean rule | Edge cases outside normal use (Windows mapping, bare subtables) are recorded as notes, not built | pass |

No violations; Complexity Tracking is empty. Re-checked after design: unchanged.

## Decisions (research.md has the evidence)

- **A. readOnlyHint (FR-010): rule R1, any durable write counts.** All ten read tools are
  session `GET`s that renew the lease on the server (`internal/api/pipeline.go:116,405-406`,
  `internal/membership/renew.go:18-48`); the twelve writes are `POST`s. No tool gets the hint;
  descriptors stay as D134 froze them, and `internal/wake/tools_test.go:56-62` is the ratchet.
  Under R2 (renewal does not count) ten read tools would get it. R1 chosen: the renewal is the
  attended Codex session's only liveness signal, and `approve` makes the hint irrelevant to
  Codex. **Confirmed 2026-12-28** (post-plan r1 fold 1): FR-010 is delivered by the recorded
  ruling in D136 and that ratchet; the interim R2 ruling is superseded.
- **B. Refusal (FR-011): new code `location_not_writable`, participant commands only.** Status
  `refused`, exit 2, no HTTP, retry false, owner `cli`, `data: {role}`. It is raised only when
  both hold: (1) the `Local` was marked as a participant's (an unexported field set only for
  the CLI participant operations listed in the folds section below; every other constructor
  leaves it unset), and (2) the error is the errno of the mutating call itself (open for write
  or create, mkdir, rename, write), matched as `syscall.Errno` EROFS, EACCES or EPERM, never via
  `fs.ErrPermission` (which the owner checks wrap at `internal/platform/owner_unix.go:145`) and
  never from a `Stat`/`Lstat` or a check. It applies at two leaf sites: the bearer-store lock
  and write, the client config directory create included (`bearers.go:110-153`), and the
  attempt store (`attempts.go:136-179`, its `stateFile` directories). `WriteConfig`
  (`config.go:180-200`) is not a leaf site: no marked operation reaches it (post-plan r2 N3).
  Everything else, including
  `stateFile(..., true)` from seat, launcher, status line and hosted callers, the attach,
  enrol-request, policy and channel files, and every check, returns `unsafe_location` exactly as
  today. A `reason` on `unsafe_location` was rejected: its next step is fixed per code
  (`internal/cli/client.go:285-286`) and the spec requires a code other than
  `unsafe_location` (US3, SC-003).
- **C. Configure (FR-002 to FR-008).** One ordered list of 23 approved names and a held list
  `{wake_configure}`. An absent subtable for an approved name is appended with `approve`; a
  present subtable keeps its value (or its lack of one); nothing is written for a held name;
  unknown names are kept; a user `default_tools_approval_mode` stays refused `unsupported_form`
  before any write. The same rule holds for `replaced_legacy`: the legacy entry's present
  subtables are kept, as for `replaced`. On `replaced` and `replaced_legacy` the entry is
  regenerated, so comments and blank lines inside it are dropped and spacing is normalised; the
  backup keeps the old text. Removal unchanged: no removal path touches `config.toml`.
- **D. Skill and docs (FR-001, FR-012, FR-013).** `internal/install/skills/agent-bus/codex.md`
  says: use the MCP tools, never the shell CLI, in Codex. New `docs/operator/codex.md` covers the
  supported route, the list, opting out, the shell route's three settings with what each opens,
  and the credential read limit. README and `docs/concepts.md` link it.
- **E. FR-005 probe.** `codex exec --json` with `-c` overrides generated from the installer's
  own planner (a test in `codexconfig_test.go` prints the `created` entry for an empty config),
  converted mechanically to `-c` overrides with the server renamed `agent-bus-probe`; an empty
  scratch client dir, the real Codex login, no live session, no `install configure` into any
  home. Pass requires the server name `agent-bus-probe` on every MCP event used as evidence
  ([quickstart.md](quickstart.md)).

## Project Structure

### Documentation (this mission)

```
kitty-specs/codex-bus-tools-no-prompts-01MAXA94/
├── spec.md
├── plan.md              # this file
├── research.md          # decisions A to E with evidence
├── data-model.md        # pre-approval list, Codex entry, the new refusal
├── quickstart.md        # tests, pins, FR-005 probe, SC-003 check
├── contracts/           # codex-entry.toml, catalogue-entry.json, README.md
└── tasks.md             # /spec-kitty.tasks (not created here)
```

### Source Code (repository root)

```
internal/install/codexconfig.go          # the list and the entry writer (C)
internal/install/codexconfig_test.go     # cases, operator values, NFR-001 ratchet
internal/install/skills/agent-bus/codex.md   # Codex skill (D)
internal/install/<new skill test file>   # skill checks (WP03; post-plan r2 N1)
internal/cli/agent_instructions_test.go  # codex.md command minimum to 0 (WP03; post-plan r2 N1)
internal/cli/config.go                   # participant flag on Local, writeRefusal helper, classified mkdir (B)
internal/cli/{bearers,attempts}.go       # the bearer-store and attempt-store leaf sites (B)
internal/cli/{render,enroll}.go          # mark the Local for the participant operations (B)
internal/contract/codes.go, catalogue.go # the new code (B)
internal/wake/tools.go, testdata/tool-schema-bundles.json  # mirrors of the changed CLI schemas (B)
internal/buildgate/gates_test.go         # line budgets
docs/design/slice-1-contracts/{freeze.md,catalogue.json,surfaces.md,contract-tests.md}
docs/design/slice-1-contracts/schemas/{envelope.schema.json,cli/<12 named schemas>.response.schema.json}
docs/design/slice-1-contracts/vectors/   # one new CLI vector for the code
internal/contracttest/gates/testdata/{freeze-rows.txt,slice4b-contract-pins.txt}
internal/contracttest/gates/frozen_fields_test.go
docs/operator/codex.md (new), README.md, docs/concepts.md
```

**Structure Decision**: existing single Go module; no new package.

## Implementation Concern Map

- **IC-1 Contract text and the freeze row.** D136 in `freeze.md` (amends D134; D133 unchanged,
  its attach-fallback stderr line included, because attach runs on an unmarked `Local`; see the
  folds section), "Amended by D136" on D134, the installer text
  in slice-1 `surfaces.md` (the *The entry* table at `:4286` and *Reinstall* at `:4288-4291`),
  and the `freeze-rows.txt` regeneration. Text only: no schema, catalogue or Go file.
- **IC-2 The Codex entry.** The list and the writer in `codexconfig.go` (the `replaced_legacy`
  fold included), the tests for FR-002/003/004/006/007/008 and NFR-001/002, the security tests
  budgeted in the folds section, C-001/C-002 assertions, the probe entry printer, and the FR-005
  live probe with its saved evidence.
- **IC-3 The refusal.** The catalogue code, the envelope clause and enum, the 12 named CLI
  response schemas, the mirrored copies in `internal/wake/tools.go` and the tool bundles,
  `frozen_fields_test.go`, the new code's text in `surfaces.md` and `contract-tests.md`,
  `codes.go`/`catalogue.go`, the participant flag and `writeRefusal` helper, their use at the
  two leaf sites (post-plan r2 N3), unit tests with injected errnos (EROFS, EACCES, EPERM at a mutating call ->
  new code; an owner-check error, ELOOP, EISDIR, any `Stat` error, any unmarked `Local` ->
  `unsafe_location`), the real-filesystem test of fold 5, `internal/status/counters.go` if it
  must classify every code, the new CLI vector (mode-0500 parent, missing state dir, keyed
  write; skipped on Windows by preflight and when run as root), the `slice4b-contract-pins.txt`
  regeneration, and the SC-003 sandbox check.
- **IC-4 Skill and docs.** `codex.md`, the skill tests (a new file in `internal/install` and
  the `codex.md` minimum in `internal/cli/agent_instructions_test.go`, post-plan r2 N1),
  `docs/operator/codex.md`, README and `docs/concepts.md`.

### Work package sketch (for /spec-kitty.tasks)

Superseded 2026-12-28 by the post-plan review r1 folds (fold 6): the earlier four-row sketch
gave `internal/buildgate/gates_test.go` to three WPs and landed WP01's vector red. The
sketch the task generator uses is this one:

| WP | Concern | Files (each file in exactly one WP) | Depends on |
|---|---|---|---|
| WP01 | IC-1 contract text + D136 | `docs/design/slice-1-contracts/freeze.md`, slice-1 `surfaces.md` (installer text only: *The entry* and *Reinstall*), `internal/contracttest/gates/testdata/freeze-rows.txt` | — |
| WP02 | IC-3 refusal, then IC-2 Codex entry (one WP; reason in fold 6) | refusal: `docs/design/slice-1-contracts/catalogue.json`, `schemas/envelope.schema.json`, the 12 CLI schemas named in fold 2, slice-1 `surfaces.md` (new-code text) and `contract-tests.md`, the new vector, `internal/contract/codes.go`, `catalogue.go`, `internal/cli/{config,bearers,attempts,render,enroll}.go` and their tests, `internal/status/counters.go` (only if needed), `internal/wake/tools.go`, `internal/wake/testdata/tool-schema-bundles.json`, `internal/contracttest/gates/frozen_fields_test.go`, `internal/contracttest/gates/testdata/slice4b-contract-pins.txt`; entry: `internal/install/codexconfig.go`, `internal/install/codexconfig_test.go`; both: `internal/buildgate/gates_test.go` | WP01 |
| WP03 | IC-4 skill + docs | `internal/install/skills/agent-bus/codex.md`, a new skill test file in `internal/install` (not `codexconfig_test.go`), `internal/cli/agent_instructions_test.go` (post-plan r2 N1: `codex.md` minimum 0, the floor of 1 not applied to it), `docs/operator/codex.md`, `README.md`, `docs/concepts.md` | — (independent; the code name and the list are fixed by spec and D136 text, and no gate reads these docs against the catalogue) |

`surfaces.md` is edited by WP01 and WP02 in different sections, in that order (WP02 depends on
WP01). It is not pinned by any gate (`slice4b-contract-pins.txt` pins slice-4 `surfaces.md`
only).

Security review: WP02 carries both security properties in its reviewers' brief:
pre-approval (the list, operator values, no sandbox widening) and location safety (C-004:
no unsafe location reported as merely not writable).

### Shared pin files and sequencing

- `internal/contracttest/gates/testdata/freeze-rows.txt`: **WP01 only.** D136 is written once,
  complete, with every decision of the mission (list, R1 ruling, refusal scope, folds). If a
  later WP finds D136 wrong, it stops and tells the lead; it does not edit the row.
- `internal/contracttest/gates/testdata/slice4b-contract-pins.txt`: **WP02 only.** Lines that
  move: slice-1 `catalogue.json` (line 2), `schemas/envelope.schema.json` (line 10),
  `schemas/cli/enroll.advance.response.schema.json` (line 5),
  `schemas/cli/session.join.response.schema.json` (line 8). No slice-4, slice-4a or other line
  moves; `governance.inspect` (line 6) does not change (a read).
- `internal/wake/tools.go` and `internal/wake/testdata/tool-schema-bundles.json`: **WP02 only**
  (mirrors of the changed CLI schemas). No WP changes annotations (ruling R1).
- `internal/buildgate/gates_test.go`: **WP02 only.** It is the only WP that changes non-test
  Go lines (WP01 is text; WP03 changes a `.md` skill and `_test.go` files, which the gate does
  not count, `gates_test.go:89`). Rows it re-measures: `contract` (exact), `cli`, `install`,
  and `wake`/`status` only if they change.
- `internal/install/codexconfig_test.go` belongs to WP02 only.
- Order: WP01 → WP02; WP03 runs in parallel with either. Every WP lands with every gate green;
  the vector, the code and the schemas that list it land together in WP02, so the coverage
  gate never sees a listed code without a vector.

## Open rulings (for the lead or Kent)

1. **FR-010 under R1** delivers a recorded ruling and an existing ratchet, no descriptor change.
   Confirm, or rule R2 (ten read tools get `readOnlyHint: true`; then a WP changes
   `mcp-tools.schema.json`, `tools.go` and `tools_test.go:57-62`).
2. **Vector fallback for the new code.** If the vector runner cannot point an actor's state
   dir under a mode-0500 parent, coverage needs a gate change (a Go-test delegation outside the
   join-code list, `delegation_test.go:124-126`). That is a contract-gate decision.
3. **Commands with no MCP tool** (`program read`, `session refresh`/`leave`, capacity,
   commitments, waits, `event report`). After this mission a Codex seat cannot run them by the
   supported route; the skill tells it to stop and tell the operator. Accept as a known limit,
   or open a follow-up.
4. **Probe server name** `agent-bus-probe` instead of `agent-bus`, to isolate the probe from
   any value in the real `config.toml` that we do not read. The subtables are the installer's
   text. Confirm this meets FR-005's "the entry the installer actually writes".
5. **Bare subtable rule.** A present `tools.<t>` subtable with no `approval_mode` is kept bare
   (the operator's), so that tool still prompts. Confirm, or rule that a bare subtable counts
   as unset and gains `approve`.

### Rulings (added 2026-12-28, lab-worker-b, under the lead's autonomous-run instruction m-1acspfecoxcvl5mexsqmzxb0yx)

1. **R2.** Renewing the caller's own session lease is bookkeeping about the caller's
   liveness. It is not a change to the environment in the MCP sense. Requirement 5 also says
   "read tools carry readOnlyHint=true". The ten read tools (message_read, message_plan,
   message_delivery, work_read, project_roster, session_status, governance_inspect,
   governance_status, program_status, wake_status) therefore get `readOnlyHint: true`. No read
   advances a cursor, changes handover or writes a client file (research A). The hint does
   not affect pre-approval: `approve` runs a tool whatever its hint. A WP owns the changes to
   `mcp-tools.schema.json`, `tools.go` and `tools_test.go:57-62`, and D136 records this
   ruling.
   *Superseded 2026-12-28 by "Post-plan review r1 folds", fold 1: the ruling is R1 again, and
   no tool gets `readOnlyHint`. Reason: review finding 3. Under R2 the hint would remove the
   Codex prompt for the ten read tools outside the installer's list, on every existing install
   as soon as the binary is upgraded and before `install configure` runs, and would change the
   effect of an operator's `auto` or `writes` on them. Pre-approval must stay one control: the
   installer's list.*
2. **Vector first, gate change allowed.** Try the mode-0500 parent vector first. If the runner
   cannot place the state dir there, the implementer may add the Go-test delegation
   (`delegation_test.go`) for the one new code and record why in D136. This is a test-gate
   change and changes no product behaviour.
3. **Known limit, plus a follow-up.** Commands with no MCP tool are a documented known limit in
   `docs/operator/codex.md` and the skill. A follow-up issue is filed when the PR opens.
4. **Accepted.** `agent-bus-probe` with the installer's exact subtable text meets FR-005.
5. **Kept bare.** A bare subtable is the operator's and stays as written, so that tool
   prompts. This follows the spirit of FR-006.

Review route: Codex is at its usage limit (lead, 2026-12-28). The post-plan review runs on a
Claude reviewer on a model different from the plan author's, and the review record names the
models.

### Post-plan review r1 folds (2026-12-28)

Review: reviewer-renata on Claude Fable 5.2, round 1, verdict "not ready for tasks" (two
blockers, six folds, notes), saved outside the repository with the mission's review records.
Rulings: the orchestrator, 2026-12-28, autonomous run. Folded by a Claude Opus 5.5 session.
The body text above (Summary, Decisions A to E, Source Code, IC-1 to IC-4, the WP sketch and
*Shared pin files*), research.md, data-model.md, quickstart.md and contracts/ were brought in
line with these folds; the earlier text is kept where it is history (Open rulings, Rulings).

1. **Ruling 1 reversed: R1, not R2** (review blocker 1 and finding 3). Any lasting server
   write counts, and every read renews the caller's lease, so no tool gets `readOnlyHint`. The
   descriptors stay as D134 froze them; `internal/wake/tools_test.go:56-62` stays as the
   ratchet ("only the join tools carry annotations"). FR-010 is delivered by the ruling
   recorded in D136 and that ratchet. Review blocker 1 (artifacts still describe R1) is
   resolved by this reversal: the R1 text is now correct. Finding 3's subset assertion is moot
   (no tool carries the hint). Spec FR-010 does not contradict R1 (under R1 the set of read
   tools that change nothing is empty) and is not edited. Opt-out for any tool stays
   `approval_mode = "prompt"`, and a bare subtable still prompts (ruling 5 stands as written).
   The Claude Code effect of the hint was never checked; it no longer matters, because nothing
   gains the hint.
2. **Blocker 2, the lean fix: participant leaf sites only.**
   - *Mechanism.* `Local` gains an unexported participant flag. Only two places set it:
     `invocation.call` (`internal/cli/render.go:91`), for exactly these operations, and
     `enrollAdvance` (`internal/cli/enroll.go:111`):
     `message.send`, `message.reply`, `message.ack`, `message.reconcile`, `work.assign`,
     `work.begin`, `work.defer`, `work.finish`, `work.cancel`, `governance.acknowledge`,
     `session.join`, `enroll.advance`. These are the keyed operations the MCP tools serve, minus
     `wake.configure`, plus the CLI peers of the two join tools. A helper
     `writeRefusal(l, role, err)` returns `location_not_writable` when the flag is set and the
     error is a mutating call's errno (fold 5); otherwise `unsafeLocation(role)`. It is used at
     the bearer-store lock and write (`bearers.go:110-153`: config-dir mkdir, `platform.Lock`,
     `saveBearerStore`), the attempt store (`attempts.go:136-179`: `writeRecord`, the
     `newReference` directories, `lockAttemptWithin`) and the config write
     (`config.go:180-200`: config-dir mkdir and `platform.WriteAtomic`). *(Cut by post-plan
     r2 N3: `WriteConfig` is not a leaf site; the config-dir mkdir stays through
     `bearers.go:110`.)* The directory case uses
     a classifying variant of `ensureDirectory`; `stateFile` keeps its signature and behaviour,
     and the attempt store calls the variant for its two directories.
   - *Unchanged callers* (no flag set, so `unsafe_location` exactly as today): seat
     (`seat_attempt.go:112,398`, `seat_evidence.go:22,26`, and `seat.start`/`session.stop` in
     `invocation.call`, which are not in the list), launcher (`launch_child.go:29,112,206`,
     which build their own `Local`, including `initializeProfile`'s `mutateBearers` and
     `WriteConfig`), status line (`statusline.go:50,116,203`), Claude (`claude.go:108`), hosted
     (`hosted_maintain.go:37`, `hosted_pair.go`, `hosted_*_integration.go`), install
     (`configure.go:50`'s `InstallOperator` and `WriteConfig`, and every other
     `cli.DefaultLocal()` in `internal/install`), the MCP servers (`internal/wake/codex.go:43`,
     `attach.go:62`; they run outside Codex's sandbox, so the #429 case cannot arise there),
     and the attach, enrol-request, policy and channel files even under a flagged `Local`.
     `wake.configure` keeps `unsafe_location` on the shell route (known limit; its tool is held
     out and the shell route is not the supported one).
   - *Why the excluded files do not break SC-003.* In a read-only client directory the first
     write a participant command makes is the config-dir mkdir, the bearer-store lock or the
     attempt store: enrol-request files are written under the bearer-store lock
     (`enroll_request.go:46-48`), and the policy cache only after a server write. SC-003 tests
     both paths.
   - *Contract changes, by name.* Catalogue code 87 in slice-1 `catalogue.json`; the code enum
     and an if/then clause in slice-1 `schemas/envelope.schema.json`; the explicit code enum of
     these 12 slice-1 CLI response schemas, each of which lists `unsafe_location` today:
     `message.send`, `message.reply`, `message.ack`, `message.reconcile`, `work.assign`,
     `work.begin`, `work.defer`, `work.finish`, `work.cancel`, `governance.acknowledge`,
     `enroll.advance`, `session.join`. Mirrors: `internal/wake/tools.go` copies of those
     schemas and `internal/wake/testdata/tool-schema-bundles.json`; code lists in
     `frozen_fields_test.go`. Pin lines that move in `slice4b-contract-pins.txt`: 2
     (catalogue), 5 (enroll.advance), 8 (session.join), 10 (envelope). One new slice-1 CLI
     vector; slice-1 is the only package whose schemas gain the code, so one vector meets the
     per-package coverage rule (`validate/coverage.go:62-102`).
   - *Not touched:* every slice-4 `seat.*` schema and slice-4 catalogue, slice-4a
     `wake.configure` and `wake.status` schemas, slice-4a `mcp-tools.schema.json` (the join tools
     run in the unflagged MCP server, and the 22 other tools reference the CLI schemas by URN,
     so the file's bytes do not change), and slices 5 and 6.
   - *Consumers that branch on `unsafe_location`, traced.* `internal/api/longpoll.go:123-128`
     (`hostedAdmissionRefusal`) sees only the error of `port.CheckTarget`, which
     `cmd/agent-bus/dispatch.go:74-76` wires to `install.CheckHostedTarget`
     (`internal/install/hosted_feature.go:50-99`): `cli.ReadEndpoint`, `cli.ReadDefaultConfig`
     (a read through an unflagged `DefaultLocal`), and `launcher.CheckHostedTarget`; none
     reaches a leaf write, and none holds a flagged `Local`. `hosted_feature.go:325` sees the
     error of the same check function. `internal/cli/hosted_maintain.go:38` calls plain
     `ensureDirectory` on an unflagged `DefaultLocal`. None of the three can see the new code.
3. **Fold 4: `replaced_legacy` keeps present tool subtables.** `codexconfig.go:130-131` becomes
   `c.result, tools = "replaced_legacy", found.tools`, as in the `replaced` case at :129. One
   test: a legacy Python entry with `tools.message_send.approval_mode = "prompt"` becomes the
   new entry with `prompt` kept and the other 22 listed names at `approve`.
4. **Fold 5: classify only the mutating call's error.** The classifier sees only the error of
   open for write or create, mkdir, rename or write. `createDirectories`'s `os.Stat`
   (`config.go:110-118`), every `Lstat`, owner check and decode keep `unsafe_location`;
   fsync and unlink also keep it (in a read-only directory they are never the first write to
   fail). One real-filesystem test (Unix, not as root): a symlinked bearer-store lock file and
   a mode-0755 client config directory, each under a flagged `Local`, still refuse
   `unsafe_location`.
5. **Fold 6, the probe.** A test in `codexconfig_test.go` (WP02) runs `planCodexEntry` on an
   empty scratch home and, when asked by an environment variable, writes the `created` entry
   text to a named file. A shell step converts it mechanically: each table header and
   `key = value` line becomes `-c 'mcp_servers.agent-bus-probe.<table>.<key>=<value>'`, and
   `command` and `env.AGENT_BUS_CLIENT_DIR` are pointed at the scratch binary and client dir.
   No hand-written entry and no live `install configure` into any home. Pass rule: every MCP
   event used as evidence names the server `agent-bus-probe`; an event from any other server
   voids the run.
6. **Fold 7, WP ordering and shared files.** Fixing the order alone cannot give
   `internal/buildgate/gates_test.go` one owner: its `contract` row is exact and the `cli` and
   `install` rows are ceilings at their measured counts (cli 12781, install 11576), so any WP
   that grows Go in one of them must edit the file in the same WP or land red. The refusal (B)
   and the entry (C) therefore share one WP, WP02, which owns `gates_test.go` and
   `slice4b-contract-pins.txt`; WP01 is contract text only and owns `freeze-rows.txt`; the old
   WP04 (skill and docs) becomes WP03 and is independent. The vector needs the mapping, so it
   lands in WP02 with the code and the schemas that list it. No WP lands a red gate.
7. **Fold 8, the security test budget.** One test each, all in WP02 unless named:
   - an operator `default_tools_approval_mode` in our entry is refused `unsupported_form` and
     the file is unchanged, no backup (guards: an operator's global choice overridden tool by
     tool);
   - an operator value on `wake_configure` (`approve`) is kept and nothing else is written for
     it (guards: FR-006 on the held tool);
   - a bare `tools.<t>` subtable for a listed tool is kept bare, with no `approval_mode` added
     (guards: the installer turning the operator's subtable into pre-approval);
   - an operator value with a trailing comment (`approval_mode = "prompt" # keep`) keeps the
     value (guards: a comment making the value unreadable and replaced by `approve`);
   - dotted-key and inline-table forms of a tool value inside our entry are refused
     `unsupported_form` with no write (guards: a form the reader skips being overwritten);
     the existing table at `codexconfig_test.go:362-382` covers entry-level forms only;
   - an NFR-003 scan finds no store file name (`bearers.json`, the attempt and lock file
     names) and no token path in the catalogue message and next step (WP02) and in
     `docs/operator/codex.md` and the rendered Codex skill (WP03) (guards: credential
     locations published);
   - a created and a replaced entry never carry `approval_mode = "approve"` for
     `wake_configure` (guards: the held tool pre-approved);
   - ratchet: the 21 pre-approved names plus the two join tools and `wake_configure` equal the
     24 names in the frozen slice-4a `mcp-tools.schema.json`, which `tools_test.go` keeps equal
     to `tools.go` (guards: a served tool pre-approved by accident, or a new tool missed).
8. **Notes.**
   - Next step reworded: `data.role` names a role, not a directory (contracts/catalogue-entry.json).
   - "Kept exactly as written" corrected: the value is kept; on `replaced` and
     `replaced_legacy` comments and blank lines inside the entry are dropped and spacing is
     normalised, and the backup keeps the old text (Decision C, research C, data-model).
   - Citations corrected where touched: `codexconfig.go` `codexJoinTools` :36, the case switch
     :122-134, the join loop :136-140, the entry text :141-153, `findCodexEntry` :226,
     `backUp` :489-523; `bearers.go` `ensureDirectory` :110; `tools_test.go` ratchet :56-62.
   - D136 and code 87 are free: after `git fetch origin` on 2026-12-27 (session clock),
     `origin/main` is `1fbd861f` with D135 the last freeze row and 86 catalogue codes; no ref
     on origin (273 refs) has a D136 row or a `location_not_writable` code.
   - The vector must not run as root (a mode-0500 parent does not refuse root); it is skipped
     when the effective UID is 0.

## Complexity Tracking

None.

### Orchestrator rulings on the r1 fold (2026-12-28)

- **Three WPs are accepted.** The `buildgate/gates_test.go` ceilings make one owner impossible across a refusal/installer split, so WP02 carries both properties (pre-approval and location safety) and its review covers both.
- **MCP servers stay unmarked, as read in the fold.** They run outside Codex's sandbox (findings probe 9), so the new code is a shell-route signal only. `mcp-tools.schema.json` and `wake.configure` do not change.

### Post-plan review r2 folds (2026-12-28)

Review: reviewer-renata on Claude Fable 5.2, round 2 of 2 (the last), verdict "ready for tasks
after one plan-text edit (N1)", saved outside the repository with the mission's review records.
Folded by a Claude Opus 5.5 session. No third round. The body text above (Summary, Decision B,
Source Code, IC-3, IC-4, the WP sketch, *Shared pin files*, the r1 fold 2 citations),
research.md, data-model.md, quickstart.md and spec.md's US3 scope note were brought in line;
earlier text is kept where it is history and marked where superseded.

1. **N1, WP03 owns `internal/cli/agent_instructions_test.go`.** Decision D leaves `codex.md`
   with no fenced `agent-bus` command, and `TestAgentInstructionCommandsParse`
   (`agent_instructions_test.go:19-31`) requires at least 3 there (`minimum["codex.md"] = 3`,
   floor `max(1, ...)`). WP03 changes it: `codex.md`'s minimum becomes 0 and the floor of 1 does
   not apply to `codex.md` (the risk that floor guards, a documented command the CLI refuses,
   cannot arise in a file with no command); `shared.md` and `claude.md` keep theirs. The skill's
   "commands with no MCP tool" sentence must pass `TestAgentInstructionWaitCommandsAreSessionScoped`
   (`:119-150`, any `wait list|declare|renew|clear` or `event report` must be followed by
   ` --conversation <C>`): name them without a command form ("the wait commands", "event
   reporting") or write each with ` --conversation <C>` straight after the verb. The Source Code
   list no longer names `internal/install/launchprint_test.go`: no WP owns it and WP03's skill
   checks go in a new test file in `internal/install`.
2. **N2, D133 unchanged, stderr line included.** research.md's *D133/D134 amendment* sentence
   that D136 lets D133's attach-fallback stderr line name `location_not_writable` is
   superseded (marked there): D136 says "D133 is unchanged, its attach-fallback stderr line
   included". WP01 writes D136 once with that text.
3. **N3, `WriteConfig` is cut as a leaf site.** Its callers are `internal/install/configure.go:152`,
   `internal/cli/launch_child.go:232` and a test fixture; none of the 12 marked operations
   reaches it, so a classifier there would be unreachable code (posture: normal operation must
   reach it). The leaf sites are two: the bearer store (config-directory create at
   `bearers.go:110`, `platform.Lock`, `saveBearerStore`) and the attempt store. Role `config`
   stays reachable through that directory create. The IC-3 tests drop every `WriteConfig` case.
4. **N4, SC-003 is checked by a Go test, no live bus.** quickstart's check named "a client
   config" only; a keyed write with no bearer refuses `credential_missing`
   (`attempts.go:330-332`) before the attempt store. The check is a Go test in `internal/cli`
   (WP02): a fixture client dir with a client config and a fixture bearer store holding a
   session entry for the conversation used (`example-` values only, no real token), driven
   against the existing TLS fixture (`startTLSFixture`, `client_test.go:185`; `wpFake`,
   `attempts_test.go:33`). With the state dir made unwritable (mode 0500, not as root, Unix
   only) a keyed write refuses `location_not_writable` role `attempts`; with the config dir
   made unwritable, `enroll advance` refuses it role `bearer_store`. The mode-0500 CLI vector
   stays as the coverage proof. The `codex sandbox` run is optional corroboration; if it is
   run, it uses an isolated root and port, never the live bus.
5. **N5, D136 known limit: legacy entry extra keys.** D136's known limits gain one line: on
   `replaced_legacy`, a legacy entry's `default_tools_approval_mode`, and any tool value written
   as a dotted key or inline table, is dropped, not refused (only `[...tools.<t>]` subtables are
   kept); the backup keeps the old text. No code, no test.
6. **N6, the role list.** data-model.md's role list is the reachable leaf roles only:
   `bearer_store`, `config`, `attempts`. The classifying directory variant reports role
   `attempts` for both `newReference` directories, `attempts` and `attempt-locks`
   (`attempts.go:150-151` passes the directory name today), which matches SC-003.
7. **N7, citations.** `hosted_maintain.go:37` (`DefaultLocal`) and `:38` (`ensureDirectory`),
   corrected in the r1 fold 2 text above.

### WP02 scope extension (orchestrator, 2026-12-28)

WP02 found that three files outside every WP's list must change for its gates to pass. D135 changed the same files when it added `seat_name_too_long`. WP02 now owns them:
- `internal/cli/client.go`: `location_not_writable` is appended to `responseCodes`, so that a server reply that echoes the code is decoded rather than turned into `outcome_unknown`. This is the D135 precedent.
- `internal/buildgate/slice1policy/exclusions.go`: the pair `cl-location-not-writable/windows` is added. The vector is skipped on Windows because mode 0500 does not map there.
- `internal/buildgate/civerify/shards_test.go`: the fixture gains the new id, and the shard slots are rearranged so the darwin-exclusion subtest still tests what it names.
Known limit: D136 says the vector is skipped when run as root, but the runner has no root skip, so as root the vector fails. CI runners are not root. This is recorded in contract-tests.md and the PR.
