---
work_package_id: WP02
title: location_not_writable, then the Codex entry (IC-3, IC-2)
dependencies:
- WP01
requirement_refs:
- FR-002
- FR-003
- FR-004
- FR-005
- FR-006
- FR-007
- FR-008
- FR-011
- NFR-001
- NFR-002
- NFR-003
- C-001
- C-002
- C-003
- C-004
- SC-001
- SC-002
- SC-003
planning_base_branch: feat/codex-bus-tools
merge_target_branch: feat/codex-bus-tools
branch_strategy: Planning artifacts for this mission were generated on feat/codex-bus-tools. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/codex-bus-tools unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-codex-bus-tools-no-prompts-01MAXA94
base_commit: 3e0f1ad89550dc782b2740410f970e8e1cadc496
created_at: '2026-12-28T04:44:13.256147+00:00'
subtasks:
- T006
- T007
- T008
- T009
- T010
- T011
- T012
- T013
phase: Phase 2 - The refusal and the Codex entry
agent: claude
history:
- at: '2026-12-28T04:00:08Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: internal/cli/
create_intent:
- internal/cli/location_not_writable_test.go
execution_mode: code_change
model: claude-fable-5-2
owned_files:
- docs/design/slice-1-contracts/catalogue.json
- docs/design/slice-1-contracts/schemas/envelope.schema.json
- docs/design/slice-1-contracts/schemas/cli/message.send.response.schema.json
- docs/design/slice-1-contracts/schemas/cli/message.reply.response.schema.json
- docs/design/slice-1-contracts/schemas/cli/message.ack.response.schema.json
- docs/design/slice-1-contracts/schemas/cli/message.reconcile.response.schema.json
- docs/design/slice-1-contracts/schemas/cli/work.assign.response.schema.json
- docs/design/slice-1-contracts/schemas/cli/work.begin.response.schema.json
- docs/design/slice-1-contracts/schemas/cli/work.defer.response.schema.json
- docs/design/slice-1-contracts/schemas/cli/work.finish.response.schema.json
- docs/design/slice-1-contracts/schemas/cli/work.cancel.response.schema.json
- docs/design/slice-1-contracts/schemas/cli/governance.acknowledge.response.schema.json
- docs/design/slice-1-contracts/schemas/cli/enroll.advance.response.schema.json
- docs/design/slice-1-contracts/schemas/cli/session.join.response.schema.json
- docs/design/slice-1-contracts/contract-tests.md
- docs/design/slice-1-contracts/vectors/cli-local.json
- internal/contract/codes.go
- internal/contract/catalogue.go
- internal/contract/codes_test.go
- internal/schemacheck/check_test.go
- internal/cli/api.go
- internal/cli/config.go
- internal/cli/bearers.go
- internal/cli/attempts.go
- internal/cli/render.go
- internal/cli/enroll.go
- internal/cli/location_not_writable_test.go
- internal/status/counters.go
- internal/wake/tools.go
- internal/wake/testdata/tool-schema-bundles.json
- internal/contracttest/gates/frozen_fields_test.go
- internal/contracttest/gates/testdata/slice4b-contract-pins.txt
- internal/contracttest/gates/testdata/frozen-vector-ids.txt
- internal/contracttest/validate/validate_test.go
- internal/install/codexconfig.go
- internal/install/codexconfig_test.go
- internal/buildgate/gates_test.go
role: implementer
tags: []
tracker_refs: []
---
# Work Package Prompt: WP02 - location_not_writable, then the Codex entry (IC-3, IC-2)

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile in the frontmatter (`implementer-ivan`, role `implementer`, agent `claude`) and follow its guidance before reading the rest of this prompt.

If no profile is specified, run `spec-kitty agent profile list` and select the best match for this work package's `authoritative_surface`.

---

> plan.md governs this prompt. Where plan.md's earlier text and its fold sections differ, the latest fold wins: "Post-plan review r2 folds (2026-12-28)", then "Orchestrator rulings on the r1 fold", then "Post-plan review r1 folds". D136 (written by WP01 in `docs/design/slice-1-contracts/freeze.md`) is the frozen contract: implement it. **If D136 is wrong or missing something, stop and tell the lead; do not edit `freeze.md` or `freeze-rows.txt`.**

## Objective

Two changes in one WP (plan r1 fold 6: the `internal/buildgate` caps make one owner impossible across a split):

1. **The refusal (IC-3, FR-011, SC-003).** On the shell route, a participant command whose mutating write at the bearer store or the attempt store fails with EROFS, EACCES or EPERM refuses with the new catalogued code `location_not_writable` instead of `unsafe_location`. Every check failure and every other caller keeps `unsafe_location`.
2. **The Codex entry (IC-2, FR-002 to FR-008, NFR-001, NFR-002, C-001 to C-003).** `install configure` writes `approval_mode = "approve"` for 23 tools (the two join tools plus 21) when the operator has not set them, nothing for `wake_configure`, and never changes an operator value. Proved by the FR-005 live probe.

Do the refusal first, then the entry; commit them as you go.

Read first:
- plan.md: Decisions B and C; *Post-plan review r1 folds* items 2 to 7; *Post-plan review r2 folds* items 3, 4, 6, 7.
- research.md *B* (the site table and the classifier facts) and *C*; data-model.md; quickstart.md (targeted tests, pins, the probe, the SC-003 check of record).
- `contracts/catalogue-entry.json` (message and next step, exact) and `contracts/codex-entry.toml` (the exact `created` entry).
- D136 in `freeze.md` once WP01 has landed.

Requirements: FR-002, FR-003, FR-004, FR-005, FR-006, FR-007, FR-008, FR-011, NFR-001, NFR-002, NFR-003, C-001, C-002, C-003, C-004, SC-001, SC-002, SC-003.

## Security properties (carry both into every review brief)

- **PRE-APPROVAL.** Exactly 23 names get `approve` when absent; `wake_configure` never does; a present subtable keeps its value (bare stays bare); a user `default_tools_approval_mode`, dotted key or inline table in our entry is refused before any write; no sandbox, network, permission-profile or rules key or file is ever written; no MCP descriptor or annotation changes.
- **LOCATION SAFETY (C-004).** No unsafe location is ever reported as merely not writable. The classifier matches only `syscall.Errno` EROFS, EACCES or EPERM from the mutating call itself (`errors.As`), never `errors.Is(err, fs.ErrPermission)` (the owner checks wrap `os.ErrPermission` at `internal/platform/owner_unix.go:145`, and `errors.Is(syscall.EACCES, fs.ErrPermission)` is true). Never classify a `Stat`, `Lstat`, owner, mode, type or link check, fsync or unlink. Only a participant-marked `Local`. No check is edited; the accepted set does not change.

## Owned files

See frontmatter. Notes:
- `internal/contract/codes_test.go`, `internal/schemacheck/check_test.go` (`:415` asserts 86 catalogue codes), `internal/contracttest/gates/testdata/frozen-vector-ids.txt` and `internal/contracttest/validate/validate_test.go` were added while tasking (tasks.md *Ownership*); D135's new code touched the same files. Touch `validate_test.go` and `internal/status/counters.go` only if a test requires it.
- `internal/cli/api.go` holds `type Local struct` (`:22`): the participant flag goes there.
- Not yours: `freeze.md`, `freeze-rows.txt`, `surfaces.md` (WP01); `codex.md`, `agent_instructions_test.go`, docs (WP03). `mcp-tools.schema.json`, `internal/wake/tools_test.go`, every slice-4, 4a, 5 and 6 schema stay unchanged.

## Subtasks

### T006 - Contract text for the new code (before any Go)

- `catalogue.json` (slice-1): add `location_not_writable` exactly as `contracts/catalogue-entry.json` (86 -> 87 codes). Match the neighbouring entries' key order.
- `schemas/envelope.schema.json`: add the code to the code enum and an if/then clause pinning its next step text, as the `unsafe_location` clause does; `data` is an object with exactly `role` (string), no path.
- The 12 CLI response schemas in the frontmatter: add `location_not_writable` beside `unsafe_location` in each explicit code enum. Each lists `unsafe_location` once today.
- `contract-tests.md`: add the vector row for `cl-location-not-writable` under *File `vectors/cli-local.json`* (about `:369-386`), with the code and the requirement (FR-011, SC-003), and any code-to-vector text the file keeps for new codes (see how D135's `seat_name_too_long` was added, commit `9a62c886`).

### T007 - Go constant, catalogue and mirrors

- `internal/contract/codes.go`: `CodeLocationNotWritable Code = "location_not_writable"` next to `CodeUnsafeLocation` (`:34`); `catalogue.go` as the embedded catalogue requires. `codes_test.go`: exit 2, no HTTP, as the `unsafe_location` assertion at `:64` does.
- `internal/schemacheck/check_test.go:415`: 86 -> 87 with the comment extended (`+ location_not_writable (D136)`).
- `internal/wake/tools.go`: the `toolSchemaDefinitions` copies of the 12 changed CLI schemas and the envelope enum; regenerate `internal/wake/testdata/tool-schema-bundles.json` the way its test documents (read `internal/wake/tools_test.go:36-52,69-105,188`; do not change annotations).
- `internal/contracttest/gates/frozen_fields_test.go`: the code lists that name every code or every refusal of these schemas (as D135 did near `:1315`).
- `internal/status/counters.go`: only if a test shows it must classify every code (it lists `CodeUnsafeLocation` at `:68`).

### T008 - The participant mark and the classifier

- `Local` (`internal/cli/api.go:22`) gains one unexported bool, for example `participant`. Only two places set it:
  - `invocation.call` in `internal/cli/render.go` (the `DefaultLocal()` at about `:91`), **only** for the 12 operations `message.send`, `message.reply`, `message.ack`, `message.reconcile`, `work.assign`, `work.begin`, `work.defer`, `work.finish`, `work.cancel`, `governance.acknowledge`, `session.join`, `enroll.advance`. Not `seat.start`, `session.stop`, `wake.configure` or anything else.
  - `enrollAdvance` in `internal/cli/enroll.go` (the `DefaultLocal()` at about `:111`).
  Every other constructor (`DefaultLocal` itself, the launcher, seat, status line, Claude, hosted, install, the MCP servers in `internal/wake`) leaves it false.
- In `internal/cli/config.go`, next to `unsafeLocation` (`:70`): `writeRefusal(l *Local, role string, err error) error` returns `contract.Refuse(CodeLocationNotWritable)` with `data {role}` when `l.participant` is true, `runtime.GOOS != "windows"`, and `errors.As(err, &errno)` gives a `syscall.Errno` equal to `EROFS`, `EACCES` or `EPERM`; otherwise `unsafeLocation(role)`. Windows returns `unsafeLocation` always (known limit; research B).
- A classifying variant of `ensureDirectory` (`config.go:103`) for the leaf sites: it classifies **only** the error of the `mkdir` inside `createDirectories` (`config.go:110-118`), never its `os.Stat`, the owner check after creation, or the directory fsync. `ensureDirectory` and `stateFile` keep their signatures and behaviour for every other caller.
- Verify each platform call you classify keeps the errno in its error chain (`%w`); if one drops it, wrap it there only if that file is yours, else stop and tell the lead.

### T009 - The two leaf sites and their unit tests

Leaf sites (post-plan r2 N3: `WriteConfig` is **not** one):
- **Bearer store** (`bearers.go:110-153`, `withBearersLockedThen`): the client config directory create at `:110` (role `config`, through the classifying variant), `platform.Lock(path)` at `:116-119` (role `bearer_store`; pass the error, which today is dropped), and `saveBearerStore` (role `bearer_store`; a non-matching error is still returned unchanged as today). `checkProvisioningPath` at `:113` stays first and unchanged.
- **Attempt store** (`attempts.go:136-179`): `writeRecord`'s `WriteAtomicStrict` (`:145`), `newReference`'s two directories (`:150-151`, `attempts` and `attempt-locks`) through the classifying variant, both reporting role **`attempts`** (post-plan r2 N6), and `lockAttemptWithin`'s `platform.LockWithin` (`:176`). Not `settle`/unlink, not fsync.
- Not touched: attach, enrol-request, policy and channel files; `WriteConfig`; every check.

Unit tests in the new `internal/cli/location_not_writable_test.go` (injected errors, table-driven, one owning test per behaviour):
- EROFS, EACCES, EPERM from a mutating call under a marked `Local` -> `location_not_writable` with the right role (risk: the Codex read-only sandbox case still reported as unsafe).
- An owner-check error (`os.ErrPermission` wrapped as the platform does), ELOOP, EISDIR, a `Stat` error, and any errno under an **unmarked** `Local` -> `unsafe_location` (risk: an unsafe location reported as merely not writable, C-004).
- **Real-filesystem test** (r1 fold 5; Unix, skipped as root): a symlinked bearer-store lock file and a mode-0755 client config directory, each under a marked `Local`, still refuse `unsafe_location` (risk: the classifier reached by a check failure on a real file system).
- The catalogue message and next step contain no store file name (`bearers.json`, the attempt and lock file names) and no path (NFR-003; risk: credential locations published).

### T010 - The vector and the SC-003 check of record

- **Vector** `cl-location-not-writable`, appended to `docs/design/slice-1-contracts/vectors/cli-local.json` (id fixed in tasks.md; D136 names it): `make_dir` a parent with mode `0500`, point the actor's state dir (`XDG_STATE_HOME` through the CLI step's `env`, `internal/contracttest/run/cli.go:60-110`) at a missing child, run a keyed write, expect `location_not_writable` role `attempts`. Skipped on Windows by preflight (`os:windows`) and when the effective UID is 0. Add the id to `internal/contracttest/gates/testdata/frozen-vector-ids.txt` (`TestFrozenVectorIDs`). This vector is what the coverage loop (`internal/contracttest/validate/coverage.go:62-102`) needs for the 12 schemas that now list the code.
- If the runner cannot place the state dir there, **stop and tell the lead** (tasks.md *Two plan points*); do not add a delegation or edit D136.
- **SC-003 Go test** (post-plan r2 N4), in `location_not_writable_test.go`: a fixture client dir with a client config and a fixture bearer store holding a session entry for the conversation used (`example-` values only, never a real token), driven against the existing TLS fixture (`startTLSFixture`, `client_test.go:185`, or `wpFake`, `attempts_test.go:33`); no bus is touched. Unix, skipped as root:
  - state dir mode 0500: a keyed write (for example `message.send`) refuses `location_not_writable` role `attempts`, and its next step is the catalogue text (risk: SC-003 path 2 not reached; without a session the write stops at `credential_missing`, `attempts.go:330-332`);
  - config dir mode 0500: `enroll advance` refuses `location_not_writable` role `bearer_store` (SC-003 path 1);
  - the same unwritable dir through an unmarked `Local` still refuses `unsafe_location` (risk: a non-participant caller changed).
- Optional corroboration under `codex sandbox`: only with an isolated client dir, an isolated root and port, never the live bus.

### T011 - The Codex entry

In `internal/install/codexconfig.go`:
- Replace `codexJoinTools` (`:36`) with one ordered list of the 23 names (D136 item 1, `contracts/codex-entry.toml` order) and a held list `{"wake_configure"}`. The append loop (`:136-140`) iterates the 23; nothing is ever written for a held name.
- `replaced_legacy` (`:130-131`): `c.result, tools = "replaced_legacy", found.tools` (r1 fold 4).
- Nothing else changes: `findCodexEntry`, the refusals, readback, backup, removal.

Tests in `codexconfig_test.go` (update the `codexApprove` fixture at `:73` and the reinstall test; each new test names its risk):
- created entry equals `contracts/codex-entry.toml` with the executable substituted: 23 `approve`, none for `wake_configure` (FR-002, FR-003, FR-004);
- a pre-mission entry (join tools only) -> `replaced` with backup, gains the 21, keeps every operator value; a second run -> `unchanged`, zero bytes changed, no backup (FR-007, NFR-002);
- an operator `prompt` on one listed tool survives two reinstalls while the unset ones gain `approve` (FR-006, SC-002);
- the security test budget, one test each (plan r1 fold 8): operator `default_tools_approval_mode` refused `unsupported_form`, file unchanged, no backup; operator `approve` on `wake_configure` kept, nothing else written for it; a bare listed subtable kept bare; `approval_mode = "prompt" # keep` keeps the value; dotted-key and inline-table tool values in our entry refused with no write; created and replaced entries never carry `approve` for `wake_configure`;
- legacy entry with `tools.message_send.approval_mode = "prompt"` -> new entry with `prompt` kept and the other 22 at `approve` (r1 fold 4);
- **NFR-001 ratchet**: read the served names from the frozen slice-4a `docs/design/slice-4a-contracts/schemas/local/mcp-tools.schema.json` (`properties.tools.const[*].name`); approved and held disjoint, their union exactly the 24 served names (risk: a served tool pre-approved by accident, or a new tool missed);
- C-001, C-002: created and replaced entries carry no `sandbox_mode`, `writable_roots`, `network_access` or permission key, and the only files written are `config.toml` and its backup;
- FR-008: removal paths still do not touch `config.toml` (an existing test may already own this; do not duplicate it).

### T012 - The probe entry printer and the FR-005 live probe

- A test in `codexconfig_test.go` runs `planCodexEntry` on an empty scratch home and, when an environment variable names an output file, writes the `created` entry text there; otherwise it only asserts (r1 fold 6, quickstart step 3).
- Run the probe as quickstart.md *FR-005 / SC-001 live probe* says: scratch dir under `~/agent-notes` (0700); mission binary; empty client dir (0700); mechanical conversion to `-c 'mcp_servers.agent-bus-probe.<table>.<key>=<value>'`; `codex exec --json -s read-only --skip-git-repo-check -C <scratch workdir> ...`. Never read `~/.codex`, never copy login state, never run `install configure` into any home, never join a session, never touch the live bus. Pass: every MCP event used as evidence names `agent-bus-probe`; each pre-approved call returns an agent-bus envelope; `wake_configure` reports that approval is required and has no result. Save the event stream and override list with date and codex version outside the repository with the mission's review records; no environment dump, no path beyond the scratch dir.
- If Codex is at its usage limit, or the probe needs anything outside this recipe, stop and tell the lead.

### T013 - Pins, budgets, format, full runs

```sh
PATH=/home/kgale/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.27.4.linux-amd64/bin:$PATH GOTOOLCHAIN=local TMPDIR=/home/kgale/agent-notes/consol-tmp nice -n 19 go test ./internal/contracttest/gates/ -run '^TestSlice4bContractPins$' -update-slice4b-pins
```

- Expected moving lines (plan *Shared pin files*): slice-1 `catalogue.json`, `enroll.advance`, `session.join`, `envelope.schema.json`. If another line moves, find out why before committing.
- `internal/buildgate/gates_test.go`: re-measure and set the rows that change, with the measured delta and the reason in the row comment, in the same commit (soft caps, raised only by the measured delta): `contract` (exact), `cli`, `install`, and `wake`/`status` only if they change.
- `gofmt -l .` must print nothing before every push or hand-off.
- No `freeze-rows.txt` regeneration here (WP01's).

## Test command

```sh
PATH=/home/kgale/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.27.4.linux-amd64/bin:$PATH GOTOOLCHAIN=local TMPDIR=/home/kgale/agent-notes/consol-tmp nice -n 19 go test -p 16 ./...
PATH=/home/kgale/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.27.4.linux-amd64/bin:$PATH GOTOOLCHAIN=local TMPDIR=/home/kgale/agent-notes/consol-tmp nice -n 19 go test -p 16 -tags hostedintegration,contractclock ./internal/cli/... ./internal/install/... ./internal/contract/... ./internal/contracttest/... ./internal/wake/... ./internal/schemacheck/... ./internal/buildgate/... ./internal/status/...
```

Run the targeted tests of quickstart.md first, then both commands. All green, zero product failures.

Every new test names the risk it guards in a `// Risk:` comment (posture rule 2).

## Posture (quote verbatim to every reviewer and test author)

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

## Branch strategy

Planning branch `feat/codex-bus-tools`; final merge target `feat/codex-bus-tools`. The execution worktree is allocated per computed lane from `lanes.json`. Implement with:

```bash
spec-kitty agent action implement WP02 --agent claude --mission codex-bus-tools-no-prompts-01MAXA94
```

The WP cannot be claimed until WP01 is approved or done.

## Definition of Done

- The new code in the catalogue, envelope, 12 CLI schemas, wake mirrors, bundles, code lists and counts; the vector in `cli-local.json` and its id frozen.
- Marked `Local` for exactly the 12 operations; `writeRefusal` at the two leaf sites only; unit, real-filesystem and SC-003 tests green.
- The 23-name list and held list; `replaced_legacy` fold; every listed test; the probe evidence saved.
- `slice4b-contract-pins.txt` regenerated; `gates_test.go` rows measured; `gofmt -l .` empty; both test commands green.
- No file outside the owned list changed; no D136 edit.

## Risks

- Reclassifying a check failure (C-004): the classifier must see only the mutating call's errno.
- A platform wrapper that drops the errno makes the new code unreachable; the SC-003 test catches it.
- The `wake` bundles regeneration touching annotations: it must not.

## Reviewer guidance

Review against both security properties. Check: `errors.As` on `syscall.Errno`, never `fs.ErrPermission`; the flag set in exactly two places and for exactly 12 operations; no classification at `Stat`, checks, fsync, unlink, `WriteConfig`; no change to `mcp-tools.schema.json` or `tools_test.go`; 23 `approve` lines and none for `wake_configure`; operator values kept; pins regenerated, not edited.
