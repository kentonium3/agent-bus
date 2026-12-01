# Implementation Plan: Slice 6a: release, pointer, update and rollback

**Branch**: minted `kitty/mission-slice-6a-release-update-01M8RGJ9`, landing on `feat/slice-6a-release-update` (from `main` fa4bdf7d), then one PR to `main` | **Date**: 2026-12-01 | **Spec**: [spec.md](spec.md)
**Input**: Mission specification from `kitty-specs/slice-6a-release-update-01M8RGJ9/spec.md`

## Summary

6a gives the `install` component its first update path: five local CLI operations (`install plan`, `apply`, `status`, `verify`, `rollback`) over machine files under one install root.

- A **release** is one manifest (version, store format, one artefact per OS and architecture with sha256 and size), trusted only when its sha256 equals the operator's pin (D2).
- `install plan` computes a plan and its **approval digest**, with numbered release and scope choices (D7). `install apply` needs `--approve <digest> --yes`.
- `install apply` stages the release into `releases/<id>/`, switches the **pointer** (`current`, a symlink, or a junction on Windows), migrates the scoped bus store with the new release's own binary, then runs a **health check**. Every step is written to the **update journal** after its check.
- A failure after the switch rolls back automatically: (a) a pointer flip when nothing migrated; (b) a snapshot put-back, only while the store generation equals `generation_after` (D1). The four failed-update results are distinct.
- `install rollback` does the same on request. `install status` returns the original resume command for an open operation. `install verify` checks the active release.
- 6a reports `restart_required` (the 6b seam) and fixes kentonium3/agent-bus#24 (fail-closed durable replace on Windows) and kentonium3/agent-bus#38 item 1 (unknown carry counters).

The slice-6 contract package (`docs/design/slice-6-contracts/`) comes first, and everything builds against it.

## Engineering Alignment (lead rulings, binding)

- **D1** rollback: (a) pointer flip, no restore, no revocation; (b) snapshot restore only while generation == generation_after, else `rollback_unverified` with next step "forward fix"; no carry-back; CR-S5-7 out of scope.
- **D2** trust: an operator-pinned sha256 (this plan pins the manifest, research R-3 item 1); local directory or this repository's GitHub release over HTTPS; missing pin gives `approval_required`; `release_untrusted` means a digest mismatch; no signing (kentonium3/agent-bus#75); no auto-trust.
- **D5** no live installs: temporary roots only.
- **D6** operation names `install.*`; an erratum row for `update.apply` at contract-standard.md:77.
- **D7** approvals: a digest of the chosen release and scope, recorded in the journal; `approval_stale` on change; `approval_required` with numbered choices without `--yes`; `install status` returns the original resume command.
- Reviews (charter §5): Claude Opus designs; Codex gpt-6.2-sol implements; Claude Sonnet reviews each WP (two rounds max); Codex gpt-6.2-astra runs the post-plan and post-merge checkpoints.

## Technical Context

**Language/Version**: Go 1.27.4 (`GOTOOLCHAIN=go1.27.4`)
**Primary Dependencies**: bbolt v1.4.3 and golang.org/x/sys only (product). The GitHub source uses `net/http` and `crypto/tls` from the standard library, already linked by the CLI transport.
**Storage**: machine files under the install root (owner-only): release directories, the pointer, the pointer record, the update journal. The bus store is touched only through the new release's `controller migrate` and, for rollback (b), a verified snapshot put-back.
**Testing**:
- `go test ./...` (unit tests per package, Windows-only tests for the junction and kentonium3/agent-bus#24 on the Windows runner);
- `go run ./cmd/contract-test validate docs/design/slice-6-contracts`;
- the slice-6 vectorgate `--select all-ci --require-zero-gaps` with `--bin` (HEAD) and `--secondary-bin` (the pinned format-2 build);
- the XV-27 rehearsals in `internal/e2e`;
- every earlier vectorgate unchanged.
**Target Platform**: Linux, macOS, Windows (amd64 and arm64 artefacts named in the manifest; CI runs the runners' native arch)
**Project Type**: single Go module
**Performance Goals**: an apply with a store migration at the OI-56 population under 10 s on CI (NFR-004)
**Constraints**: install ≤ 5,200 lines; platform, cli and contract gates need rulings (see Size gate); modules bbolt and x/sys only; public-repo hygiene
**Scale/Scope**: one install root per machine user, one bus root per scope, one previous release

## Charter Check

- **P2 contracts first:** WP01 lands the slice-6 package (schemas, catalogue, surfaces, vectors with expected outcomes) before product code.
- **P3 one writer:** install owns the pointer, pointer record, release directory and journal. The store is written only by storage code: the new release migrates its own store; the rollback (b) put-back reuses install's slice-5 restore publication (install already owns restore).
- **P6 honest results:** the four failed-update results; `rollback_unverified` whenever a rollback cannot prove its end state; `install verify` never claims more than it checked.
- **P10 seams named:** the restart seam (`restart_required`, one function) for 6b; the source kinds behind one interface.
- **P12/C-003:** no new module; standard-library HTTP only.
- **P13:** one binary per OS and architecture behind one pointer.
- **P15 fix forward:** rollback (b) only while nothing was written since the migration; no carry-back.
- **Lean rule:** one bus root per scope, one previous release, no release garbage collection, no interactive prompt (so `declined` is not emitted), no credentialed sources (so `source_denied` is not emitted).

## Project Structure

### Documentation (this mission)

```
kitty-specs/slice-6a-release-update-01M8RGJ9/
├── spec.md, plan.md, research.md, data-model.md, quickstart.md
├── checklists/requirements.md
├── decisions/            # discovery answers (resolved Decision Moments)
└── tasks/                # written by /spec-kitty.tasks
```

No mission `contracts/` directory: the contracts are the deliverable of WP01 in `docs/design/slice-6-contracts/` (`meta.json` records `contracts: none` with that rationale, as slice 5b did).

### Source code (literal paths; owner WP in brackets)

```
docs/design/slice-6-contracts/                 [WP01] new package, base ../slice-1-contracts
  package.json, README.md, catalogue.json, surfaces.md, contract-tests.md
  schemas/cli/install.{plan,apply,status,verify,rollback}.response.schema.json
  schemas/local/{release-manifest,install-pointer,update-journal}.schema.json
  schemas/vector.schema.json                   (extension: slice-6 harness actions)
  vectors/{install-plan,install-apply,install-failures,install-rollback,install-status}.json
docs/design/slice-6-contracts/embed.go         [WP02] embeds catalogue.json for the runtime (CR-1 (a))
docs/design/slice-1-contracts/freeze.md        [WP01] slice-6a rows; erratum rows
docs/design/contract-standard.md               [WP01] errata text (D6; CR-2)
docs/design/slice-5-contracts/{surfaces.md,schemas/local/log-line.schema.json}  [WP01] only if CR-3 (a)
internal/contracttest/gates/testdata/{freeze-rows.txt,frozen-vector-ids.txt}    [WP01]
internal/contracttest/gates/frozen_ids_test.go [WP01] adds slice 6 to frozenPackages
internal/contract/{codes.go,catalogue.go}      [WP02] 13 codes; loads the slice-6 catalogue too
internal/buildgate/gates_test.go               [WP02] gate rows by ruling; contract dir and edge for the embed
internal/platform/pointer.go, pointer_unix.go, pointer_windows.go (+ tests)  [WP03]
internal/platform/atomic.go, atomic_unix.go, atomic_windows.go (+ tests)     [WP03] kentonium3/agent-bus#24
internal/storage/format.go, internal/storage/migrate/stamp.go (+ test)       [WP04]
internal/status/counters.go (+ test)           [WP04] kentonium3/agent-bus#38 item 1
internal/contracttest/run/install.go (+ test), model/schema additions        [WP05]
internal/install/release.go, source.go, source_github.go, stage.go,
  records.go, journal.go, approval.go, plan.go, handlers.go (+ tests)       [WP06]
internal/cli/commands.go, internal/cli/render.go, cmd/agent-bus/dispatch.go [WP06]
internal/install/apply.go, health.go, rollback.go, rollback_store.go, restart.go (+ tests) [WP07]
internal/install/status.go, verify.go, rollback_cmd.go (+ tests)            [WP08]
internal/e2e/install_rollback_test.go, internal/e2e/install_helpers_test.go [WP09]
.github/workflows/ci.yml                       [WP09] the slice-6 job and the slice-6 validate step
```

**Structure decision:** one `internal/install` package (no subpackages). A subpackage would need its own row in `allowedEdges` and is not worth it at this size. Handlers for the later WPs join through package-level handler variables assigned in each owner's file (`handlers.go` maps operation names to them and returns `contract.ErrNotBuilt` until assigned), so owned files stay disjoint.

## Machine files and the release layout

```
<install-root>/                     owner-only directory; default <ClientStateDir>/install, or --install-root
  install.lock                      platform lock; one install operation at a time (busy otherwise)
  current                           THE POINTER: symlink (Linux, macOS) or junction (Windows) -> releases/<id>
  install-pointer.json              pointer record (local.install-pointer:1)
  releases/<id>/                    one verified release; <id> = <version>-<manifest sha256[:12]>
      agent-bus | agent-bus.exe     the artefact for this OS and architecture
      release.json                  the manifest bytes exactly as pinned
  releases/.staging-<operation>/    staging area; renamed to releases/<id>/ after verification
  releases/.failed-<operation>/     a staging that failed verification, kept for inspection
  journal/<operation>.json          update journal (local.update-journal:1), one per operation
```

- The operator's PATH names `<install-root>/current/agent-bus`. A running server keeps executing the file it started from; the release directories are never modified once published, so a swap never touches a running image (Windows included).
- No release is deleted in 6a. Release garbage collection is a later concern.

## Release manifest and sources

`release.json` (`urn:agent-bus:contract:local.release-manifest:1`):

```json
{
  "schema_version": 1,
  "version": "0.6.0",
  "store_format": 3,
  "commit": "<40 hex, optional>",
  "artefacts": [
    {"os": "linux", "arch": "amd64", "file": "agent-bus-linux-amd64", "sha256": "<64 hex>", "size": 12345678},
    {"os": "windows", "arch": "amd64", "file": "agent-bus-windows-amd64.exe", "sha256": "<64 hex>", "size": 12345678}
  ]
}
```

- `version` is `MAJOR.MINOR.PATCH` with an optional `-pre` suffix; ordering is numeric on the three parts, then a release sorts above its pre-releases. `store_format` is the store format the release's binary serves.
- `file` is a base name (no separators); one artefact per (os, arch); size at most 256 MiB.
- **Sources** (`--source`):
  - an absolute local directory holding `release.json` and the artefact files;
  - `github:<tag>`: `https://github.com/kentonium3/agent-bus/releases/download/<tag>/release.json`, then the artefact from the same tag. The base URL is a constant. The client is `net/http` with the default transport (so `HTTPS_PROXY` applies), every hop must be HTTPS, at most 5 redirects, manifest ≤ 64 KiB, artefact ≤ 256 MiB, 5-minute overall deadline. Any transport failure or non-200 is `source_unreachable` (uncertain, retry).
- **Trust** (`--sha256 <64 lowercase hex>`): the sha256 of the manifest bytes.
  - No pin: `approval_required`; the choice's command is the same plan with `--sha256 <manifest-sha256>` for the operator to fill. Nothing is staged.
  - Pin mismatch: `release_untrusted`, before anything is written.
  - The manifest is then trusted and binds each artefact by sha256 and size. An artefact that disagrees is `staging_failed` (detected while staging). A malformed manifest is `release_invalid`. No artefact for this OS and architecture is `unsupported` with `data.supported`.

## Plan and approval (D7)

> Amended 2026-12-01 by post-plan R1 (R1-5, R1-6, R1-14): see "Post-plan review R1 revision" below, which governs where it differs.


- **Plan** (pure; reads the source, the pointer record and the store format probe; writes nothing):
  `{operation: "install.apply", release: {id, version, store_format, manifest_sha256, artefact_sha256, source}, scope: {root: <contract path> | null}, from: {release_id, manifest_sha256} | null, steps: ["stage", "switch", "migrate"?, "check"]}`.
- **Digest**: sha256 of the RFC 8785 canonical JSON of `{operation, release, scope, from}` (the contract package's canonical encoder). Including `from` makes an approval stale if the active release changed since it was given.
- **Choices**: numbered from 1. Release choices are the releases the source offers (one per plan in 6a). Scope choices are `binary` and, when `--root` is given, `binary+store` for that root. Each choice carries `{number, release, scope, digest, approver: "operator", command}`; `command` is the exact `agent-bus install apply ... --approve <digest> --yes` line.
- **Results**:
  - `install plan`: `ok` with `data.plan` and `data.choices`; with no pin, `approval_required`.
  - `install apply` without `--approve` or without `--yes`: `approval_required` with the same data; nothing changes.
  - `install apply --approve D --yes` where the recomputed digest differs from D: `approval_stale` (slice-1 code, reused) with the current plan in data; nothing changes.
  - Same release already active and the same scope: `unchanged`.
  - Target version below the active one, or a target `store_format` below the store's current format: `downgrade_refused` with `data.floor`.
  - A migrating scope whose store lock is held (a server runs): `busy`, before any effect.
- **Recorded approval**: the journal's first record holds `{digest, approved_at, approver: "operator", command}`.

## Apply: the step order and the journal

> Amended 2026-12-01 by post-plan R1 (R1-1 to R1-4, R1-9): see "Post-plan review R1 revision" below, which governs where it differs.


Every step is performed, checked, then journalled (journal-after-check). Records are written with the strict durable replace (kentonium3/agent-bus#24).

| # | Step | Effect | Check before the record | Failure result |
|---|---|---|---|---|
| 0 | preflight | none | install lock; plan recompute; digest; pin; scoped store lock free | refusal; no journal |
| 1 | `approved` | journal created | — | — |
| 2 | `staged` | `releases/<id>/` published | re-hash the published artefact and manifest; executable bit (POSIX) | `staging_failed` (verification) or `staging_io_failed` (write); current release untouched; staging moved to `.failed-<op>` |
| 3 | `switched` | pointer moved; pointer record written | pointer resolves to `releases/<id>`; record matches | rollback (a) |
| 4 | `migrated` (only for `binary+store` when the store format < the release's `store_format`) | store migrated by `<install-root>/current/agent-bus controller migrate --root R --json` | the child's envelope: `ok`, `to_version` = release `store_format`; records `{from_version, to_version, snapshot, snapshot_sha256, generation_after}` | rollback (b) if any step committed (`steps` non-empty), else (a) |
| 5 | `checked` | none | health check (below) | rollback (a) or (b) per step 4 |
| 6 | closed | journal closed | — | — |

- Result: `restart_required` with `next_step.command` from the restart seam when the scope has a root; `ok` for `binary` scope.
- **Health check** (only commands every release has, so the same check verifies an older previous release): the pointer target, the pointer record and both digests agree; then the new binary runs `controller migrate --plan --root R --json` through the pointer and must return `unchanged` with `from_version = to_version = store_format` of its manifest. For `binary` scope it runs `agent-bus --help` and must exit 0. A child is given 60 s.
- **Resume**: one open operation at most (under the install lock). An apply whose `--approve` digest equals the open operation's digest resumes from the last journalled step, using the recorded plan (no re-fetch). Any other apply while an operation is open is `update_incomplete` (uncertain, exit 3) with `data.operation_id`, `data.effects` (from the journal: `pointer`, `store`) and `next_step.command` = the recorded command. A process that dies after step 3 leaves the operation open; the same rule applies on the next run.
- **Interrupted mid-rollback**: the open operation records the rollback steps; re-running the identical command finishes the rollback.

```mermaid
flowchart LR
  P[preflight] --> A[approved] --> S[staged] --> W[switched] --> M{store in scope and older?}
  M -- yes --> G[migrated] --> C[checked]
  M -- no --> C
  C -- pass --> OK[restart_required / ok]
  S -- fail --> SF[staging_failed / staging_io_failed]
  W -- fail --> RA[rollback a]
  G -- fail --> RB[rollback b or a]
  C -- fail --> RB
  RA & RB -- verified --> PF[post_switch_check_failed]
  RA & RB -- not verified --> RU[rollback_unverified]
```

## The pointer and the swap

> Amended 2026-12-01 by post-plan R1-3: the two-rename Windows fallback is withdrawn; see the R1 revision below.


- **Linux and macOS:** create `current.next-<op>` as a symlink to `releases/<id>` (relative target), `rename` it over `current`, `fsync` the install root. Atomic and durable.
- **Windows:** `current` is a junction (mount-point reparse point) to the absolute `releases\<id>`. First install: create the directory and set the reparse point. Swap: open `current` with `FILE_FLAG_OPEN_REPARSE_POINT | FILE_FLAG_BACKUP_SEMANTICS`, `FSCTL_SET_REPARSE_POINT` with the new target (one metadata operation that replaces a mount point with a mount point), then `FlushFileBuffers` on that handle as the durability barrier. If the flush is refused, the swap fails closed (journalled as not switched; the apply rolls back). Research R-4.2 records the fallback (rename dance with journal resume) if the runner shows `FSCTL_SET_REPARSE_POINT` cannot replace in place.
- **Read:** `platform.ReadPointer(path)` returns the target (`os.Readlink` reads both kinds).
- **API** (`internal/platform/pointer.go`): `SwapPointer(root, name, target string) error`, `ReadPointer(path string) (string, error)`.
- **Junction tests** run on the Windows runner in the existing `test` job (`go test ./internal/platform`): create, swap, read, a swap while a process runs the old target's binary, and the flush-refused path through a test hook.

## kentonium3/agent-bus#24: a fail-closed durable replace

- `platform.WriteAtomicStrict(path, data, perm)`: as `WriteAtomic`, but on Windows it retries `MoveFileEx(REPLACE_EXISTING | WRITE_THROUGH)` over a longer window (up to about 2 s) and never takes the `Root.Rename` fallback. A persistent sharing violation is an error.
- Users: install's pointer record and journal, and `replaceMaintenanceDB` (restore, compact, and the rollback (b) put-back). The store is stopped during those, so a sharing violation means another process holds it; failing closed is right.
- `WriteAtomic` keeps its fallback for client files read concurrently (bearer stores). Its doc comment states that the fallback cannot confirm durability.
- Tests: `TestReplaceFileFallbackFlush` (existing, now on the runner) plus a strict-path test that holds the destination open and expects an error. The issue's three decision points are answered in research R-4.3.

## Rollback (D1)

> Amended 2026-12-01 by post-plan R1 (R1-1, R1-2, R1-7, R1-8): see the R1 revision below, which governs where it differs.


Inputs come from the pointer record's `current` entry (copied from the apply journal at close): `previous`, `root`, `migration`.

- **Case (a)** (no migration recorded): check the previous release (directory, manifest digest, artefact digest; else `previous_release_incomplete`; no previous: `no_previous_release`); swap the pointer back; write the record (`previous` becomes null); verify with the previous release's health check. No restore, no revocation.
- **Case (b)** (a migration recorded):
  1. Take the store lock exclusively (`busy` if held). Read the store stamp (format and generation) with the format-agnostic probe `migrate.ReadStamp` (works on any format).
  2. Gate: the generation must equal `migration.generation_after`, else refuse `rollback_unverified` with `data.reason: "store_written"` and the forward-fix next step (CR-2). Nothing changes.
  3. Check the snapshot: present, manifest sha256 equals the recorded `snapshot_sha256`, manifest format equals `migration.from_version`. Otherwise `rollback_unverified` with `data.reason: "snapshot_unusable"`; nothing changes.
  4. Put the snapshot back with install's slice-5 restore publication: `backupMaintenanceDB` keeps the replaced file as `store.db.replaced-<generation>-<time>`, then the candidate copy, hash check and `replaceMaintenanceDB` (strict replace). No identity reset, no stall: the gate proved nothing was written since the snapshot, so the snapshot is the pre-update state, and its credentials, deliveries and obligations are exactly as they were. (D1 accepts revocation in (b); this plan does not need it.)
  5. Release the lock; swap the pointer back; write the record.
  6. Verify: the restored store's sha256 equals the snapshot's, and the previous release's health check passes (`controller migrate --plan` returns `unchanged` at its `store_format`).
- Every rollback step is journalled after its check. A failure after step 4 or 5 is `rollback_unverified` (uncertain); re-running the identical command resumes from the journal (step 4 is recognised as done by the store digest).
- `install rollback` uses the same functions, after its own approval (`approval_required` with one numbered choice whose command carries the rollback digest: `{operation: "install.rollback", from, to, case, root, snapshot}`). Result: `restart_required` when a root is recorded, else `ok`.
- The automatic rollback in apply returns `post_switch_check_failed` when verified, `rollback_unverified` otherwise. The failed release stays in `releases/` for inspection.

## The restart seam (6b)

`restartCommand(root string) *string` in `internal/install/restart.go` returns `agent-bus controller run --root <root>` in 6a (the only start command that exists). 6b replaces the body with its service restart. `restart_required` puts it in `next_step.command` and in `data.restart.command`. No other code knows how a server is started.

## kentonium3/agent-bus#38 item 1

`internal/status/counters.go` `LoadCounters`: an unknown counter name no longer fails start. Known names load as today; unknown names are dropped and counted; the carry batch is still marked applied, so the file is removed. One `warn` line is logged with the count of dropped names (no names, CR-3). Items 2, 3, 4 and 5 of kentonium3/agent-bus#38 are not needed: 6a adds no store family (2); the slice-6 vector schema extension repeats slice 5's declared-extension pattern and is noted, not fixed (3); 6a does not use restore as its rollback (4); the duplicated lists are untouched (5).

## The slice-6 contract package (WP01, first)

> Amended 2026-12-01: CR-1 is ruled (b) by the lead; the package owner is now WP02 and the catalogue entries move to slice 1. See the R1 revision below.


- `package.json`: `{"base": "../slice-1-contracts", "extends_schemas": ["urn:agent-bus:contract:vector:1", "urn:agent-bus:contract:envelope:1"]}` (the envelope extension per CR-1 (a)).
- **Schemas** (8 + the vector extension): the five `cli/install.*.response` schemas (each with its code enum), `local.release-manifest:1`, `local.install-pointer:1`, `local.update-journal:1`.
- **Catalogue** (`catalogue.json`): the 13 new codes with status, exit, retry, message and next step exactly as contract-standard.md :378-383, :420-431 and :436-453 state them (with the CR-2 next-step text): `approval_required`, `restart_required`, `downgrade_refused`, `no_previous_release`, `previous_release_incomplete`, `release_invalid`, `release_untrusted`, `staging_failed`, `staging_io_failed`, `update_incomplete`, `post_switch_check_failed`, `rollback_unverified`, `source_unreachable`. Reused from slice 1: `approval_stale`, `busy`, `unchanged`, `usage_invalid`, `unsafe_location` (role `install_root`), `unsupported`, `internal_error`. Not emitted in 6a, so not added: `source_denied`, `declined`, `applied_with_exclusions`, `protected_path_unsafe`.
- **Surfaces** (`surfaces.md`): the five commands and options, the layout above, the manifest and trust rules, the plan, digest and choices, the step table, resume, the health check, rollback (a) and (b), restart, the kentonium3/agent-bus#38 reader rule, and the harness actions.
- **Harness actions** (vector schema extension; WP05 implements): `release_fixture` (`into`, `binary: primary|secondary`, manifest members to set or override, optional `alter_artefact`; binds `<into>.dir` and `<into>.sha256`), `install_inspect` (pointer target, pointer record, journal of an operation, expected members), `store_stamp` (format and generation of a bus root), `run_until_journal_step` (run a command and kill it once the named journal step is recorded, with the scoped store lock held by the harness so the next step waits). Steps may set `env` (used for `HTTPS_PROXY` in the unreachable-source vector).
- **Vectors** (about 30 in 5 suites; ids `in-*`). Every code has at least one CI vector. Draft list:
  - plan: `in-plan-ok`, `in-plan-no-pin` (approval_required), `in-plan-pin-mismatch` (release_untrusted), `in-plan-manifest-invalid` (release_invalid), `in-plan-unsupported-platform`, `in-plan-pin-malformed` (usage_invalid), `in-plan-source-unreachable` (source_unreachable).
  - apply: `in-apply-first`, `in-apply-no-yes` (approval_required), `in-apply-stale` (approval_stale), `in-apply-unchanged`, `in-apply-downgrade` (downgrade_refused), `in-apply-migrate` (restart_required; store format 3; an f2 snapshot), `in-apply-store-busy` (busy), `in-install-root-unsafe` (unsafe_location, POSIX; `os:windows` supported reason).
  - failures: `in-stage-artefact-mismatch` (staging_failed), `in-stage-io` (staging_io_failed), `in-apply-interrupted` (update_incomplete, then `install status` returns the command, then the identical command resumes to `restart_required`), `in-check-failed-flip` (post_switch_check_failed, case a), `in-check-failed-restore` (post_switch_check_failed, case b, store digest back to the snapshot).
  - rollback: `in-rollback-flip`, `in-rollback-restore`, `in-rollback-store-written` (rollback_unverified, forward fix, nothing changed), `in-rollback-snapshot-altered` (rollback_unverified), `in-rollback-none` (no_previous_release), `in-rollback-previous-altered` (previous_release_incomplete), `in-rollback-no-yes` (approval_required).
  - status and verify: `in-status-ok`, `in-verify-ok`, `in-verify-altered` (release_invalid).
- **Index** (`contract-tests.md`): the vectors with owner WPs; the slice-6 section of the frozen-id list.
- **Records** in `docs/design/slice-1-contracts/freeze.md` (allocate the next free freeze row at integration; post-plan R1-17, 2026-12-01): the D6 erratum; CR-1, CR-2 and CR-3 as ruled; a slice-6a section listing the new package.

## Size gate per component

> Superseded 2026-12-01 by the lead's gate ruling and the R1 re-estimate below.


Measured at fa4bdf7d (`go test ./internal/buildgate -run TestSizeGate -v`):

| Component | Now | Gate | 6a estimate | After (high) | Fits? |
|---|---|---|---|---|---|
| install | 1,481 | 5,200 | +1,200 to +1,700 | 3,181 | yes |
| platform | 1,109 | 1,140 | +145 to +235 (junction ~100-130, symlink swap ~25-40, API ~15-25, kentonium3/agent-bus#24 strict replace ~15-40) | 1,344 | **no** |
| cli | 4,206 | 4,250 | +25 to +50 (five `define` rows, the handler hook, help text) | 4,256 | **at risk** |
| contract | 1,117 | 1,150 | +20 to +30 (13 codes; loading the second catalogue) | 1,147 | tight |
| storage | 3,151 | 3,250 | +12 to +25 (`ReadStamp`) | 3,176 | yes |
| status | 1,490 | 1,600 | +8 to +20 | 1,510 | yes |
| total | 23,999 | 30,000 | +1,410 to +2,060 | 26,059 | yes |

The lead notes estimates have run 2-4x low. Install fits even at 2x (4,881). **Platform does not fit and needs a lead ruling before WP03 starts; the plan proposes 1,400.** The alternative (put the pointer code in `internal/install` with a direct `golang.org/x/sys/windows` import) breaks the "platform owns OS primitives" rule and still leaves kentonium3/agent-bus#24 at the gate's edge. **cli** is proposed at 4,300 (or measured after WP06 with the ruling then). Contract is re-measured after WP02. Gate rows land in WP02 as its first edit, with the lead's reason text.

## Module check

No new module. `TestLinkedModules` keeps bbolt and x/sys as the only linked third-party modules. `net/http`, `crypto/tls` and `crypto/sha256` are standard library; `golang.org/x/sys/windows` already provides `DeviceIoControl`, `FSCTL_SET_REPARSE_POINT` and `IO_REPARSE_TAG_MOUNT_POINT`.

## XV-27 rehearsals (WP09; FR-014)

> Amended 2026-12-01 by post-plan R1-9 and R1-16: see the R1 revision below.


Built on the slice-5 rehearsal harness (`setupRehearsal`, `assign`, `delivery`, `assertRollbackObligation` in `internal/e2e`). The **previous release is the pinned format-2 binary** (`AGENT_BUS_FORMAT2_BIN`, built from `FORMAT2_PIN`); the installer and the new release use the HEAD binary (`AGENT_BUS_FORMAT3_BIN`). Each runs in temporary bus and install roots.

1. **Common setup:** seed a bus with the pinned binary: one pending delivery with an effect key and one open obligation. Stop the server. Install the pinned binary as release `0.4.0` (manifest `store_format: 2`) with HEAD's `install apply`, scope `binary+store`.
2. **(a) pointer flip:** a release `0.5.0` whose binary is HEAD but whose manifest says `store_format: 2` (a mispackaged release). Apply: no migration (the manifest says none), switch, health check: HEAD's `controller migrate --plan` reports a pending 2 to 3 step, so the check fails; rollback (a) flips back; result `post_switch_check_failed`. Start the server from the pointer: the delivery is pending and the obligation open, and the store digest never changed.
3. **(b) snapshot restore:** a release `0.5.0` whose binary is HEAD and whose manifest says `store_format: 4`. Apply: switch, migrate 2 to 3 (snapshot f2, generation_after recorded); the migrate step's check fails (`to_version` 3 is not the manifest's 4), after a committed step; rollback (b): generation equals generation_after, the snapshot is put back, the pointer flips; result `post_switch_check_failed`. Start the server with the pinned binary: the delivery is pending and the obligation open; the store digest equals the f2 snapshot's.
4. **Negative (b):** a correct release `0.5.0` (`store_format: 3`). Apply succeeds (`restart_required`). Start the server from the pointer and make one write (a server start records a counter; the rehearsal also sends a message so the test does not depend on that), stop it, then `install rollback --approve D --yes`: `rollback_unverified` with `data.reason: "store_written"` and the forward-fix next step; the pointer and the store digest are unchanged.

The CI step fails if any rehearsal is skipped, as the slice-5 job does.

## CI (WP09)

`vectors-slice6`, "Slice-6 vectors and rehearsals (${{ matrix.os }})", on ubuntu, macOS and Windows, copied from `vectors-slice5` (`.github/workflows/ci.yml:124-168`): build HEAD and the pinned format-2 binary (with `.exe` on Windows), run `vectorgate --bin ... --secondary-bin ... --select all-ci --require-zero-gaps docs/design/slice-6-contracts`, then `go test -count=1 -v -run '^(TestInstallRollbackRehearsal.*)$' ./internal/e2e`, failing on a SKIP line; a summary step. The `test` job gains `Validate slice-6 contracts`. The junction and kentonium3/agent-bus#24 tests run in the `test` job's Windows leg.

## Contract changes and change requests

> Ruled 2026-12-01 (lead): CR-1 (b), CR-2 yes, CR-3 yes. See the R1 revision below for CR-1's coverage consequence and CR-2's corrected citation.


Listed for the lead. WP01 implements whichever option is ruled; the plan's defaults are (a).

- **CR-1, the runtime catalogue for 13 new codes.** The binary loads one catalogue (slice-1 `catalogue.json`, embedded), and the slice-1 envelope schema closes `code` to that list. The mission input puts the new entries in the slice-6 catalogue. (a) Default: slice-6 `catalogue.json` holds them; `docs/design/slice-6-contracts/embed.go` embeds it; the contract loader merges both (a duplicate panics); slice 6 extends `urn:agent-bus:contract:envelope:1` under `extends_schemas` with the enlarged enum (the same declared-extension pattern as slice 5's vector schema, which kentonium3/agent-bus#38 item 3 questions); a buildgate edge `internal/contract -> docs/design/slice-6-contracts` and the contract budget dir. (b) Alternative: add the 13 codes to the slice-1 catalogue and envelope enum through a freeze row (the D4 precedent), with an empty slice-6 catalogue. (b) is less code and keeps one runtime source file (target-design: "the catalogue registry loaded from one source file") but departs from the mission input's wording. **Recommendation: (b)**, if the lead accepts reading "a catalogue entry in the slice-6 catalogue" as "catalogued with slice 6".
- **CR-2, `rollback_unverified`'s next step.** The standard's fixed text ("Inspect the active release, then re-run the identical command; it finishes the rollback") is wrong for D1 (b)'s store-written refusal, where re-running never helps. (a) Default: an erratum to contract-standard.md:451 making the text "Inspect the active release. If `data.reason` is `store_written`, fix forward; otherwise re-run the identical command to finish the rollback." (b) A new code (for example `forward_fix_required`). **Recommendation: (a)**; D1 names `rollback_unverified`.
- **CR-3, a log event for dropped carry counters (kentonium3/agent-bus#38 item 1).** `local.log-line:1` closes its `event` enum (slice 5, frozen). (a) Default: add `carry_unknown_counters` (warn, component `status`, `count`) with a freeze row and the slice-5 surfaces line. (b) Log nothing new: the logger's `unregistered` substitution would print a meaningless event. **Recommendation: (a)**.
- **D6 erratum** (mandated, not a request): `update.apply` at contract-standard.md:77 becomes `install.apply`, with a freeze row and its pin.

## Open questions for the operator

> 2026-12-01: question 1 is filed as kentonium3/agent-bus#76; signing is kentonium3/agent-bus#75; question 4 is ruled (platform 1,400, cli 4,450, contract 1,200).


1. **Release production.** No published release carries a `release.json` yet, so the `github:` source cannot be used for real until a release workflow publishes one (manifest, per-OS artefacts, sha256 printed for the operator to pin). Recommendation: a follow-up issue after 6a; out of scope here.
2. **Pin target.** D2 allows the manifest or the package. The plan pins the manifest (one pin covers every platform; the manifest binds each artefact). Recommendation: keep it; add a package pin only if real use asks for it.
3. **`declined`.** 6a never prompts, so it never emits `declined`. Recommendation: defer to the first interactive surface.
4. **Gate rulings** for platform (1,400 proposed) and cli (4,300 proposed), before WP03 and WP06.

## Proposed work-package split (9)

> Superseded 2026-12-01 by the 11-WP split in the R1 revision below (post-plan R1-12, R1-15).


Each WP is one Codex run. Acceptance commands always include `gofmt -l` empty and `GOTOOLCHAIN=go1.27.4 go test ./...`. Real-binary vectorgate runs start at WP06 (`--select` the WP's own ids; the pinned binary is built with `git archive "$FORMAT2_PIN" | tar -x -C <tmp>` then `go build`).

| WP | Component(s) | Owns (main paths) | Size | Depends | Shared contract files | Acceptance |
|---|---|---|---|---|---|---|
| WP01 | Contracts (slice-6 package; errata; records) | `docs/design/slice-6-contracts/{package.json,README.md,catalogue.json,surfaces.md,contract-tests.md,schemas/**,vectors/**}`, `docs/design/slice-1-contracts/freeze.md`, `docs/design/contract-standard.md`, CR-3's slice-5 files, `internal/contracttest/gates/testdata/{freeze-rows.txt,frozen-vector-ids.txt}`, `internal/contracttest/gates/frozen_ids_test.go` | docs; ~30 vectors, 9 schemas | none | **freeze.md and its pin; the frozen-id list; slice-6 surfaces.md (new); slice-6 contract-tests.md (new); slice-5 surfaces.md (CR-3)** | `go run ./cmd/contract-test validate docs/design/slice-6-contracts`; slice-1 and slice-5 validate; `go test ./internal/contracttest/gates -run 'TestFreezeRows$' -update-freeze-rows` then commit the pin; `go test ./internal/contracttest/...` |
| WP02 | contract runtime; build gates | `internal/contract/{codes.go,catalogue.go}` (+ tests), `docs/design/slice-6-contracts/embed.go` (CR-1 (a) only), `internal/buildgate/gates_test.go` | contract +20-30 | WP01 | none (gate rows by ruling) | `go test ./internal/contract ./internal/buildgate -run 'TestSizeGate\|TestImportGraph\|TestEmbeddedContractImports\|TestLinkedModules'`; every new code resolves its catalogue entry |
| WP03 | platform: pointer, junction, kentonium3/agent-bus#24 | `internal/platform/pointer*.go`, `internal/platform/atomic*.go` (+ tests) | platform +145-235 | WP02 | none | `go test ./internal/platform`; `GOOS=windows go vet ./internal/platform`; the Windows tests pass on the runner (PR CI) |
| WP04 | storage stamp probe; status carry tolerance | `internal/storage/format.go`, `internal/storage/migrate/stamp.go` (+ test), `internal/status/counters.go` (+ test) | storage +12-25; status +8-20 | WP01, WP02 | none | `go test ./internal/storage/... ./internal/status`; a stamp read of a format-2 and a format-3 fixture; an unknown-name carry test that starts and logs |
| WP05 | harness: slice-6 actions | `internal/contracttest/run/install.go` (+ test), the run/model registration of the new actions | harness (not gated) ~250-400 | WP01 | none | `go test ./internal/contracttest/...`; the slice-6 vectorgate reports the actions as implemented (gaps only where product code is missing) |
| WP06 | install foundation: manifest, sources, trust, staging, records, journal I/O, approval and choices, `install plan`; CLI wiring of all five operations | `internal/install/{release,source,source_github,stage,records,journal,approval,plan,handlers}.go` (+ tests), `internal/cli/commands.go`, `internal/cli/render.go`, `cmd/agent-bus/dispatch.go` | install +550-750; cli +25-50 | WP02, WP03, WP05 | none | `go test ./internal/install ./internal/cli ./cmd/agent-bus`; vectorgate `--select` the `in-plan-*` ids; the GitHub source tested against an `httptest` TLS server through the package's base-URL variable (unit tests only) |
| WP07 | apply engine: apply, health check, migrate-in-scope, automatic rollback (a) and (b), resume, restart seam | `internal/install/{apply,health,rollback,rollback_store,restart}.go` (+ tests) | install +450-650 | WP04, WP06 | none | `go test ./internal/install`; vectorgate `--select` the `in-apply-*`, `in-stage-*`, `in-check-failed-*` ids, with `--secondary-bin` |
| WP08 | operator surfaces: `install status`, `install verify`, `install rollback` | `internal/install/{status,verify,rollback_cmd}.go` (+ tests) | install +200-300 | WP07 | none | `go test ./internal/install`; vectorgate `--select` the `in-status-*`, `in-verify-*`, `in-rollback-*` ids; then `--select all-ci --require-zero-gaps` |
| WP09 | XV-27 rehearsals; slice-6 CI job | `internal/e2e/install_rollback_test.go`, `internal/e2e/install_helpers_test.go`, `.github/workflows/ci.yml` | e2e (not gated) ~300-450; CI ~50 | WP08 | none | with both binaries set: `go test -count=1 -v -run '^TestInstallRollbackRehearsal' ./internal/e2e` (no SKIP); every earlier vectorgate; CI green on 3 OSes |

Notes:
- WP01 is the only WP that touches freeze.md, its pin, the frozen-id list, surfaces.md and contract-tests.md. A vector change found later goes back through a follow-up WP that the lead assigns that file.
- WP02 owns `gates_test.go`, so every ruled gate row lands there, first.
- WP04 and WP05 can run in parallel with WP03.
- Owned files are disjoint; `finalize-tasks --validate-only` checks them at tasks time.

## Post-plan review R1 revision (2026-12-01)

Source: the Codex gpt-6.2-astra post-plan review, round 1 (17 findings, REVISE), and the lead's 6a plan rulings of 2026-12-01 (10:08Z, amended 10:10Z). This section governs wherever it differs from the text above.

### Lead rulings applied

- **Gates:** platform 1,400; cli 4,450 (shared with another mission); contract 1,200. Reason text: `lead recalibration 2026-12-01 (4): 6a and 4a estimates after plan`. The rows land in the first WP that crosses a gate: WP03 (platform), which owns `internal/buildgate/gates_test.go` and lands all three rows as its first edit. A later merger finds them present.
- **CR-1 (b):** the 13 codes go into the slice-1 catalogue and envelope enum by a freeze row, giving one runtime catalogue. **This departs from the mission input's "a catalogue entry in the slice-6 catalogue" wording, by lead ruling.** The slice-6 `catalogue.json` stays empty, as slice 5's is.
- **CR-2 yes**, with the "forward fix" wording. **CR-3 yes.**
- **Surfaces line (ARCH-12):** the slice-6 surfaces text states: "From cutover onward, any change to a strict stored record bumps the store format (ARCH-12). Until then, optional members widen the current format by ruling (as in S2, S3 and 4a)."
- `release.json` production is kentonium3/agent-bus#76; signing is kentonium3/agent-bus#75.

### CR-1 (b) and the coverage gate (R1-11): (b) does not pass as the gates stand

Concrete reason for the lead:
1. `contract-test validate` checks coverage per package. Every code in a package's **own** `catalogue.json` must be expected by a vector of **that** package (`internal/contracttest/validate/coverage.go:42-49`, `load.DeclaredCodes`). Inherited packages' vectors don't count.
2. Under (b) the 13 codes are declared by slice 1, so `validate docs/design/slice-1-contracts` reports 13 "catalogue code is not covered" findings. Slice-1 vectors cannot cover them: the install response schemas, the install surfaces and the harness actions that drive them (`release_fixture` and the rest) exist only in slice 6.
3. `internal/schemacheck` `TestCatalogueEnvelope` requires the slice-1 envelope enum to equal the slice-1 catalogue (count 38). That is compatible with (b), with the count moving to 51. It rules out widening the envelope without the catalogue, and the loader rejects any envelope extension (`load/base.go:79`), which rules out (a) as written.

**Proposed resolution (b′), pending the lead's confirmation.** Keep (b), and add one validator rule in WP01: a slice-1 catalogue entry may carry `"covered_in": "../slice-6-contracts"`. Validating slice 1 then loads that package and counts its vectors for that entry only. This is about 40 to 60 lines in `internal/contracttest/validate` and `load`, which are not gated. The runtime keeps one catalogue file, and the coverage obligation stays with the vectors that exercise the codes.

The alternatives each cost more:
- 13 no-CI placeholder vectors in slice 1, frozen ids for vectors that test nothing;
- (a) with a loader change allowing an envelope extension, plus a second runtime catalogue.

### Dispositions

| R1 | Disposition | Change |
|---|---|---|
| R1-1 | ADOPT-LEAN | A `migrating` intent record (pre-update store stamp: identity, format, generation) is written before the child starts. The case is chosen from the observed store stamp, never from the child's reply. Each migration step adds exactly 1 to the generation (`migration.go:315`), so `generation_after = pre_generation + (format_now − pre_format)`. The original snapshot is found by its deterministic name prefix `store-f<pre_format>-g<pre_generation>-`. A partial multi-step migration therefore restores the original, pre-update snapshot. A Go test kills the child after a commit and before its reply. |
| R1-2 | ADOPT-LEAN | No new fence: every store opener already refuses a store whose format differs from its own, so no wrong-binary write is possible at either boundary. The rollback (b) gate holds the store lock in process from the stamp check through the put-back. A server that starts and writes after the migration is caught by the gate (`store_written`), which is D1's forward-fix case. `busy` from the migrate child after the switch is a post-switch failure (rollback (a)), with `data.reason: "store_busy"`. Tested at the post-migrate boundary. |
| R1-3 | ADOPT | A `switching` intent (from, to) precedes the swap. Recovery reads the actual pointer target, not the journal. A swap that returns a durability error after publishing is treated as switched (the effect happened). Staged files and the `releases` directory are synced before publication. The two-rename Windows fallback is withdrawn; if in-place `FSCTL_SET_REPARSE_POINT` fails on the runner, WP03 stops and reports. Junction creation needs no administrator right; the runner's admin token is a known test limit. |
| R1-4 | ADOPT-LEAN | Each effect has an intent record, an observable completion check (pointer target; store stamp; store digest) and an idempotent retry. The rollback direction is recorded before the first undo. An `approved`-only operation re-fetches under the recorded pin. A first install has no previous release, so its rollback removes `current`. `store_written` closes the operation, so it never blocks the forward fix. Crash tests use checkpoint hooks on both sides of each publication. |
| R1-5 | ADOPT | The digest binds the install root (normalized contract path), store identity (meta `id`, hat, origin), observed store format, target format, the effect-bearing steps, release and `from`. Resume matches the recorded operation and arguments, including `--yes`. New vectors: stale after a store-format change, and the digest refused under another install root. |
| R1-6 | ADOPT-LEAN | The journal records the installer executable (resolved `os.Executable()`, never through `current`; release directories are never deleted) with its sha256, plus the argument list (`data.resume.argv`). `next_step.command` is that argv quoted for the host shell (POSIX single quotes, Windows double quotes). When it exceeds 300 characters it is `null`, and the text points to `data.resume`. A test runs the returned command in a fresh process with spaces in the paths. |
| R1-7 | ADOPT | Before any live byte changes, under the lock, case (b) checks: the previous release is complete; the live store identity equals the recorded pre-update identity; format and generation match the derived values; the snapshot manifest's identity, format, generation and sha256 match; and the candidate digest is correct. Vectors with an equal generation on a wrong store, and with a damaged previous release, leave the database and the pointer untouched. |
| R1-8 | ADOPT-LEAN | The carry file is the real hole: the pinned binary refuses unknown names. Every rollback moves `counters.carry.json` aside to `counters.carry.json.rolled-back-<op>` (a few lost counter increments are acceptable under §9 item 15). Credentials are not changed in (a) and are pre-update in (b). Client attempt and bearer files are untouched by install, and the ARCH-12 line governs their formats. The XV-27 rehearsals check that the pinned binary authenticates with pre-update credentials and reads the work. A Go test covers a mixed known and unknown carry batch. |
| R1-9 | ADOPT-LEAN | The post-switch check is now: the migrate postcondition; a strict read-only open, `controller migrate --journal --root R` (strict decode of every record, no write, present in the pinned binary); and `--plan` reporting `unchanged` at the declared format. For (b), the rehearsal's new release is a harness-built wrapper. It forwards `controller migrate` to the real HEAD binary, so the store truly migrates to format 3, and it fails the strict-open probe, so the check fails after a correct migration. No hook is added to the product. The rehearsal compares the restored digest before restart. Negative (b) also asserts that the delivery is still pending and the obligation still open. |
| R1-10 | ADOPT-LEAN | Grammars: `version` `^[0-9]{1,6}\.[0-9]{1,6}\.[0-9]{1,6}(-[0-9A-Za-z.]{1,32})?$`; `file` `^[A-Za-z0-9][A-Za-z0-9._-]{0,63}$`; the tag uses the version grammar with an optional `v`. URL segments use `url.PathEscape`. A local source is opened through `os.OpenRoot` with an `Lstat` regular-file check. Staging creates files exclusively in an owner-only staging directory. Reads use `io.LimitReader` independent of `Content-Length`. The hash is computed over the published bytes. An existing short id is reused only on a full-digest match. The package is a raw binary (no archives). Tests run on 3 OSes. |
| R1-11 | ADOPT (evaluated) | (b) fails the coverage gate as it stands (see above). (b′) is proposed. The loader, the static validation of the new harness bindings (`validate/vars.go`) and the coverage rule are WP01, a prerequisite of the contracts WP. Slices 1, 5 and 6 are validated independently before the ids freeze. |
| R1-12 | ADOPT | Per-WP checks use the per-id runner, `go run ./cmd/contract-test run --cli <bin> --secondary-bin <bin2> --only <ids> docs/design/slice-6-contracts`. The full interrupted-status-resume vector moves to WP10 (the status owner); WP08 keeps the Go crash tests. Interruption uses a harness-built stall release whose `controller migrate` writes a ready marker and blocks. The harness kills the installer after the marker, with no lock held, so there is no preflight race. |
| R1-13 | ADOPT-LEAN | CR-2's citation is corrected to contract-standard.md:314 (failed-update table) and :450 (catalogue row). `rollback_unverified` carries `data.reason` `interrupted` (re-run finishes), `snapshot_unusable` (repair the snapshot, then re-run) or `store_written` (forward fix), with next-step text covering all three. A `release_untrusted` erratum: "The release failed a trust check: its digest does not match the operator's pin, or its source is not allowed." **Newer-format `migration_required` advice: deferred** (proposed CR-4, below); the refusal is safe, and the wrong advice text predates 6a. |
| R1-14 | ADOPT | A missing pin returns `approval_required` before any network access. A release-published hash is described as diagnostic only. The GitHub source uses a per-instance `http.Client` that tests replace with one trusting an `httptest` root. Tests cover allowed HTTPS redirects, a rejected downgrade, size limits and the deadline. `in-plan-source-unreachable` uses the harness's existing non-forwarding loopback proxy (`run/proxy.go`), with `NO_PROXY` cleared, and asserts that the proxy saw the request. |
| R1-15 | ADOPT | `internal/install/restore.go` (the strict call site) belongs to WP09. `internal/api/observe.go` (the event registry) belongs to WP04. FR-013 is count-only. WP01, and WP02 for the contract package, are the sole owners of the shared contract files and pins. WP06 and WP07 are split (below). |
| R1-16 | ADOPT | Re-estimated below. The OI-56 full-apply timing (NFR-004) belongs to WP11. CI requires a `--- PASS:` line for each of `TestInstallRollbackRehearsal/a`, `/b` and `/negative_b`, not just the absence of `SKIP`. There is a literal vector per new code and per failed-update result, plus `in-rollback-interrupted` (killed after the put-back, finished by a re-run). |
| R1-17 | ADOPT | The worker label is replaced with "allocate the next free freeze row at integration". |

### Proposed CR-4 (for the lead; recommendation: defer)

A store newer than the binary is refused as `migration_required` with "Run the migration for data.from_version". The design wants `install rollback` (data-model.md:604). Fixing it changes frozen slice-1 text and the `st-newer-format-*` expectations. Recommendation: a follow-up issue after 6a. The refusal is already safe, and 6a's rollback does not depend on the text.

### Revised WP split (11)

| WP | Component | Owns (main paths) | Size (lines) | Depends | Shared contract files |
|---|---|---|---|---|---|
| WP01 | contract tooling | `internal/contracttest/validate/**`, `internal/contracttest/load/**` (the (b′) coverage rule; static bindings of the slice-6 actions) | ~120-200 (not gated) | none | none |
| WP02 | contracts | `docs/design/slice-6-contracts/**`; slice-1 `catalogue.json`, `schemas/envelope.schema.json`, `freeze.md`; `docs/design/contract-standard.md`; slice-5 `log-line` schema and `surfaces.md`; `internal/contracttest/gates/testdata/{freeze-rows.txt,frozen-vector-ids.txt}`, `frozen_ids_test.go`; `internal/schemacheck/check_test.go`; `internal/contract/{codes.go,catalogue.go}` (+ tests) | docs (~34 vectors); contract +15-25 | WP01 | **all of them: freeze.md and its pin, the frozen-id list, surfaces, contract-tests** |
| WP03 | platform pointer, junction, kentonium3/agent-bus#24; the gate rows | `internal/platform/pointer*.go`, `atomic*.go` (+ tests), `internal/buildgate/gates_test.go` | platform +170-270 | WP02 | none |
| WP04 | storage stamp, status carry, CR-3 event | `internal/storage/format.go`, `internal/storage/migrate/stamp.go`, `internal/status/counters.go`, `internal/api/observe.go` (+ tests) | storage +20-35, status +10-20, api +1-3 | WP02 | none |
| WP05 | harness actions and helper releases | `internal/contracttest/run/install*.go`, `internal/contracttest/releasefixture/**` (stall and wrapper helpers) | ~300-450 (not gated) | WP01, WP02 | none |
| WP06 | install: release, sources, trust, staging | `internal/install/{release,source,source_github,stage}.go` (+ tests) | +350-480 | WP03 | none |
| WP07 | install: records, journal, approval, plan; CLI wiring | `internal/install/{records,journal,approval,plan,handlers}.go` (+ tests), `internal/cli/{commands,render}.go`, `cmd/agent-bus/dispatch.go` | install +330-450, cli +25-50 | WP05, WP06 | none |
| WP08 | apply forward path: intents, migrate step, health check, recovery, restart seam | `internal/install/{apply,health,restart}.go` (+ tests) | +300-420 | WP04, WP07 | none |
| WP09 | rollback engine (a) and (b), carry aside, strict restore call site | `internal/install/{rollback,rollback_store}.go`, `internal/install/restore.go` (+ tests) | +330-460 | WP08 | none |
| WP10 | `install status`, `install verify`, `install rollback`; the interrupted vectors | `internal/install/{status,verify,rollback_cmd}.go` (+ tests) | +200-300 | WP09 | none |
| WP11 | XV-27 rehearsals, OI-56 apply timing, CI job | `internal/e2e/install_*_test.go`, `.github/workflows/ci.yml` | ~350-500 (not gated) | WP10 | none |

Notes:
- Each product WP runs the per-id runner on its own vectors. WP10 runs `vectorgate --select all-ci --require-zero-gaps`.
- Until WP09 lands, WP08's post-switch failure path calls the `autoRollback` handler variable. It returns `rollback_unverified` with the operation left open.

### Size totals against the gates (measured at fa4bdf7d, plus the R1 estimates)

| Component | Now | Gate (ruled) | 6a estimate | After (low to high) | Fits |
|---|---|---|---|---|---|
| install | 1,481 | 5,200 | +1,510 to +2,110 | 2,991 to 3,591 | yes |
| platform | 1,109 | 1,400 | +170 to +270 | 1,279 to 1,379 | yes, 21 spare at the high end |
| cli | 4,206 | 4,450 (shared) | +25 to +50 | 4,231 to 4,256 | yes, 194 left for the other mission |
| contract | 1,117 | 1,200 | +15 to +25 | 1,132 to 1,142 | yes |
| storage | 3,151 | 3,250 | +20 to +35 | 3,171 to 3,186 | yes |
| status | 1,490 | 1,600 | +10 to +20 | 1,500 to 1,510 | yes |
| api | 1,691 | 1,750 | +1 to +3 | 1,692 to 1,694 | yes |
| total | 23,999 | 30,000 | +1,751 to +2,513 | 25,750 to 26,512 | yes |

If the lead's 2x caution applies, platform is the gate at risk. WP03 measures and reports before WP06 starts; nothing is squeezed.

## Post-plan review R2 revision (2026-12-01)

Source: the Codex gpt-6.2-astra post-plan review, round 2 (REVISE, reviewed at 982eeffe7a292d874c88d82a47a3bfb00862da48), and the lead's rulings of 10:17Z and 10:22Z. This section governs wherever it differs from the R1 revision and the earlier text.

### Lead rulings applied

- **Gates:** platform **1,450** (reason text `(4)`); cli 4,450 (shared); contract 1,200; **install stays 5,200**. Every product WP reports its measured size per component in its review handoff and stops if a gate would be crossed.
- **R2-11, delegated coverage (10:22Z, supersedes `covered_in` (b′)):**
  - There is one runtime catalogue, with all 13 entries and the envelope enum in slice 1.
  - Delegation is test metadata. The file `docs/design/slice-1-contracts/coverage-delegation.json` lists `{code, owner}`, where `owner` is the stable package id (the package's directory name, for example `slice-6-contracts`).
  - Package validation stays independent. Validating slice 1 exempts the listed codes from local coverage without reading any other package, so a copy of slice 1 alone still validates (`validate_test.go:329`).
  - A repo-level gate (`internal/contracttest/gates`) requires exactly one known owner per delegated code, a literal CI vector for that code in the owner package, and a code that exists in the catalogue. It fails on an unknown owner, a missing vector or a misspelled code.
  - WP01 owns the gate, the validator exemption and their negative tests. The freeze row records the delegation.
- **CR-4** is deferred to kentonium3/agent-bus#77 (P3). R2-13's newer-format part is closed by that deferral.
- No WP is claimed until the round-3 review (R2 items only) is READY.

### Dispositions

| R2 | Disposition | Change |
|---|---|---|
| R2-1 | ADOPT | Under the store lock, the installer reads the committed `storage/migrations` rows through the new evidence seam (R2-15). Rows qualify when they form a contiguous chain starting at the recorded pre-update format, with `to_version ≤` the target format, and the first row's `generation_before` is at least the generation recorded in the `migrating` intent. The original snapshot comes from the first qualifying row's `snapshot`, and `generation_after` from the last row. The R1 formula is withdrawn. Tests: a write by the previous server between the intent and the migration; a lost reply after a partial multi-step migration; a later unrelated migration that does not raise the ceiling. |
| R2-2 | ADOPT | Rollback (b) holds the exclusive store lock from the gate through carry handling, put-back, pointer flip and pointer-record publication. Verification under the lock uses in-process reads (stamp, digest). The lock is then released before the previous release's child probe. If the probe fails, the result is `rollback_unverified` (`interrupted`), and a re-run reconciles. On the forward path, a `busy` child is not taken as case (a): the installer waits up to 30 s for the lock and reconciles from the rows, and if the store is still unreadable the result is `rollback_unverified` (`store_busy`) with the operation open. Tests: a competing CLI `controller migrate` and `controller restore` at both boundaries. |
| R2-3 | ADOPT | POSIX order: write and fsync the staged files; fsync `releases/.staging-<op>/`; rename it to `releases/<id>`; fsync `releases/`. The pointer: a symlink under a temp name, renamed over `current`, then an fsync of the install root. Windows first install: build the junction at `current.new-<op>` (directory, reparse point, flush), then publish with a write-through `MoveFileEx` to `current`. Recovery removes a leftover `current.new-*`. A Windows swap stays the in-place `FSCTL_SET_REPARSE_POINT`. Ordinary-user (non-administrator) acceptance is a separate, documented manual check under the operator's go (D5); administrator CI does not count as it. |
| R2-4 | ADOPT | **First-install compensation** is separate from `install rollback` (which returns `no_previous_release`). If the first install migrated a scoped store, D1 (b) applies: the gate, the exact snapshot, and the put-back, with no previous-release probe (the restored store's digest is the check). Then remove `current`, then remove `install-pointer.json`, journalling after each check. The operation closes only once the link and the record are verified absent. A re-run finishes it after death between the two removals. The result is `post_switch_check_failed`, with the message erratum CR-5 below so the wording is true when no release was active. |
| R2-5 | ADOPT | One canonical digest object (RFC 8785): `{operation, install_root, scope: {kind, bus_root}, store: {format, generation, hat, bus_origin} or null, release: {id, version, store_format, manifest_sha256, artefact_sha256, source}, from, target_format, steps}`. `install_root` and `bus_root` are normalized contract paths. `meta.id` is dropped, because it is always `"meta"`. A new vector moves an approval between two bus roots under one install root. |
| R2-6 | ADOPT | **The retained installer.** Before the first effect, if the running executable is not already inside `releases/`, apply copies it to `<install-root>/installer/<sha256[:12]>/agent-bus[.exe]` (owner-only, hash-verified, never deleted). The journal, `install status` output and the apply results name that path, and the operator runs status and resume through it. `data.resume` carries `{executable, argv, command}`. `command` is always the full, copyable string; `next_step.command` is the same string when it is 300 characters or fewer, else `null`. Shells: POSIX `sh` (single-quoted, `'` escaped as `'\''`) and Windows PowerShell (`& '<path>' ...`, `'` doubled). Tests execute the rendered string through `sh -c` and `powershell -NoProfile -Command` from a fresh working directory, at 300 and 301 characters, with spaces and shell metacharacters. |
| R2-7 | ADOPT-LEAN | The exact snapshot is the name in the first qualifying migration row. Its full sha256 is read from that snapshot's manifest under the lock when the installer reconciles right after the migration, and recorded in the journal. On a lost reply it is read at rollback time. The name's 12-hex prefix must match, and the database must hash to the full digest. Lean: a substituted manifest and database pair matching the 48-bit name prefix is not defended against. A candidate that disagrees, or two candidates for one name, leaves the live bytes untouched (`rollback_unverified`, `snapshot_unusable`). Tests: same-prefix candidates; a substituted database with the same hat and origin. |
| R2-8 | ADOPT | The carry file is quarantined only during a scoped rollback that changes something (case (b), or case (a) with a recorded bus root). It happens after every refusal check, under the store lock held through the pointer switch. A binary-only rollback and a `store_written` refusal touch no file. On retry, an existing `counters.carry.json.rolled-back-<op>` is kept, and any newer carry file moves to `...-<op>.<n>`. Tests: a known-only batch and a mixed batch against the pinned reader. The rehearsal replays one pre-update keyed write (same retry key) through the pinned CLI after rollback. SC-005 now reads "0 store, pointer, carry or release files change; only the journal records the refusal". |
| R2-9 | RESOLVED | The ordering (migrate to the declared format, then the failed check, then the digest compared before restart, then the work checked through the pinned release) is now explicit in WP12's acceptance. |
| R2-10 | ADOPT | Names reject Windows device names (`CON`, `PRN`, `AUX`, `NUL`, `COM1`-`COM9`, `LPT1`-`LPT9`, case-insensitive, with any extension) and a trailing dot or space, on every OS. Files are opened through `os.Root`, then `Stat` on the open handle must report a regular file. Reads use `LimitReader(size+1)` and require exactly the manifest's size followed by EOF; the manifest is capped at 64 KiB by the same rule. |
| R2-11 | ADOPT (lead ruling 10:22Z) | As ruled above. |
| R2-12 | ADOPT | WP09 (records and plan) depends on the storage seam WP. The source and staging WP is tested by standalone Go tests only. Exact vector ids are assigned below. The stall helper is one-shot: the first `controller migrate` writes `stall.pid` and blocks, and later calls forward to HEAD. The harness kills the installer and then the helper by the recorded PID (`os.FindProcess(pid).Kill`, all OSes) and waits for both. The **after-put-back barrier** is a one-shot stall wrapper used as the *previous* release: its strict-open probe stalls once, after the put-back, flip and record. A re-run then finishes the verification. Post-switch failure vectors belong to the rollback WP, so no temporary handler result is ever asserted. |
| R2-13 | ADOPT-LEAN | Source-policy rejection is a separate disposition. A `--source` the operator gives that is not allowed (a scheme, another repository, a bad tag) is `usage_invalid`. A redirect to a non-HTTPS URL is `source_unreachable` with `data.reason: "insecure_redirect"` (the release could not be checked over an allowed channel). `release_untrusted` is **only** a digest mismatch, and its message erratum reads "The release's digest does not match the operator's pin." with the next step "Check the pin with the release's publisher out of band; do not bypass it." Vectors: `in-plan-source-not-allowed` and `in-plan-source-insecure-redirect` (the latter a Go test, because the harness has no TLS origin). The newer-format part is closed by CR-4's deferral to kentonium3/agent-bus#77. |
| R2-14 | RESOLVED | — |
| R2-15 | ADOPT | The contracts WP is split into definitions and vectors plus freeze (below). A storage evidence seam: `storage.LockRoot(root) (*LockedRoot, unlock)` and `(*LockedRoot).Evidence()` return the stamp plus the raw migration rows (open-shape decode, any format), read without retaking the lock. `migrate.ReadStamp` remains for unlocked probes. |
| R2-16 | ADOPT | The R1 risk sentence is corrected: at twice the high growth, install (6,241 with the R2 estimate) and storage (3,311) also exceed their gates, as well as platform (1,709). Hence the per-WP measurement and stop rule. Re-estimated below. |
| R2-17 | RESOLVED | — |

### CR-5 (for the lead; recommendation: adopt)

The fixed message of `post_switch_check_failed`, "...; the previous release was restored and verified.", is untrue after first-install compensation, where no release was active. Proposed erratum, recorded with the CR-2 errata: "The new release failed its check; the state before the update was restored and verified." The alternative is a new code for one case.

### Revised WP split (12)

Every product WP reports its measured lines per component in its handoff.

| WP | Scope | Owns | Size (lines) | Depends | Vector ids it must pass (`contract-test run --only`) |
|---|---|---|---|---|---|
| WP01 | Contract tooling: the delegation exemption, the repo-level delegated-coverage gate and its negative tests, static bindings of the slice-6 actions | `internal/contracttest/validate/**`, `internal/contracttest/load/**`, `internal/contracttest/gates/delegation_test.go` (+ testdata) | 150-250 (not gated) | none | — |
| WP02 | Contract definitions | slice-1 `catalogue.json`, `schemas/envelope.schema.json`, `coverage-delegation.json`; `docs/design/contract-standard.md` (D6, CR-2, CR-5 and `release_untrusted` errata); slice-6 `package.json`, `README.md`, `catalogue.json` (empty), `surfaces.md`, `schemas/**`; slice-5 `log-line` schema and `surfaces.md` (CR-3); `internal/contract/{codes,catalogue}.go`; `internal/schemacheck/check_test.go` | contract +15-25 | WP01 | — (slices 1 and 5 validate; slice 6 reports only vector-coverage gaps) |
| WP03 | Vectors and freeze | slice-6 `vectors/**`, `contract-tests.md`; slice-1 `freeze.md`; `internal/contracttest/gates/testdata/{freeze-rows.txt,frozen-vector-ids.txt}`, `frozen_ids_test.go` | docs, about 40 vectors | WP02 | — (all three packages and the delegation gate pass; the ids freeze last) |
| WP04 | Platform pointer, junction, kentonium3/agent-bus#24; the gate rows | `internal/platform/{pointer*,atomic*}.go` (+ tests), `internal/buildgate/gates_test.go` | platform +190-300 | WP03 | — |
| WP05 | Storage evidence seam; status carry; CR-3 event | `internal/storage/{format,evidence}.go`, `internal/storage/migrate/stamp.go`, `internal/status/counters.go`, `internal/api/observe.go` (+ tests) | storage +45-80, status +10-20, api +1-3 | WP03 | — |
| WP06 | Harness actions; stall and wrapper helper releases; PID reaping | `internal/contracttest/run/install*.go`, `internal/contracttest/releasefixture/**` | 350-500 (not gated) | WP01, WP03 | — |
| WP07 | Release, sources, trust, staging | `internal/install/{release,source,source_github,stage}.go` (+ tests) | +380-520 | WP04 | Go tests only |
| WP08 | Records, journal, approval, plan, retained installer, command rendering; CLI wiring | `internal/install/{records,journal,approval,plan,installer,render,handlers}.go` (+ tests), `internal/cli/{commands,render}.go`, `cmd/agent-bus/dispatch.go` | install +380-520, cli +25-50 | WP05, WP06, WP07 | `in-plan-ok,in-plan-no-pin,in-plan-pin-mismatch,in-plan-pin-malformed,in-plan-manifest-invalid,in-plan-unsupported-platform,in-plan-source-not-allowed,in-plan-source-unreachable,in-install-root-unsafe` |
| WP09 | Apply forward path: intents, migrate step, evidence reconciliation, health check, restart seam | `internal/install/{apply,health,restart}.go` (+ tests) | +330-460 | WP08 | `in-apply-first,in-apply-no-yes,in-apply-stale,in-apply-stale-store,in-apply-stale-root,in-apply-unchanged,in-apply-downgrade,in-apply-migrate,in-apply-store-busy,in-stage-artefact-mismatch,in-stage-io` |
| WP10 | Rollback engine: (a), (b), first-install compensation, scoped quarantine, the strict restore call site | `internal/install/{rollback,rollback_store,compensate}.go`, `internal/install/restore.go` (+ tests) | +420-580 | WP09 | `in-check-failed-flip,in-check-failed-restore,in-first-install-compensated` |
| WP11 | `install status`, `install verify`, `install rollback` | `internal/install/{status,verify,rollback_cmd}.go` (+ tests) | +200-300 | WP10 | `in-rollback-flip,in-rollback-restore,in-rollback-store-written,in-rollback-snapshot-altered,in-rollback-wrong-store,in-rollback-previous-altered,in-rollback-none,in-rollback-no-yes,in-rollback-interrupted,in-apply-interrupted,in-status-ok,in-verify-ok,in-verify-altered`; then `vectorgate --select all-ci --require-zero-gaps` |
| WP12 | XV-27 rehearsals in the R2-9 order, the OI-56 apply timing, the CI job with a named PASS per rehearsal | `internal/e2e/install_*_test.go`, `.github/workflows/ci.yml` | 400-550 (not gated) | WP11 | the rehearsals; every earlier vectorgate |

### Size totals (measured at fa4bdf7d, plus the R2 estimates)

| Component | Now | Gate | 6a estimate | After (high) | Spare at high |
|---|---|---|---|---|---|
| install | 1,481 | 5,200 | +1,710 to +2,380 | 3,861 | 1,339 |
| platform | 1,109 | 1,450 | +190 to +300 | 1,409 | 41 |
| storage | 3,151 | 3,250 | +45 to +80 | 3,231 | 19 |
| cli | 4,206 | 4,450 (shared) | +25 to +50 | 4,256 | 194 (shared) |
| contract | 1,117 | 1,200 | +15 to +25 | 1,142 | 58 |
| status | 1,490 | 1,600 | +10 to +20 | 1,510 | 90 |
| api | 1,691 | 1,750 | +1 to +3 | 1,694 | 56 |
| total | 23,999 | 30,000 | +1,996 to +2,858 | 26,857 | 3,143 |

Every component fits at the high estimate. Storage (19 spare) and platform (41 spare) are the tightest. The lead's 2-4x caution would break install, storage and platform; the per-WP measurement catches it, and nothing is squeezed.

## Post-plan review R3 revision (2026-12-01)

Source: the Codex gpt-6.2-astra targeted round 3 (REVISE: 2 high, 4 medium), and the lead's rulings of 10:25Z and 10:29Z. This section governs wherever it differs from the R2 revision and the earlier text.

### Lead rulings applied

- **CR-5 (10:25Z):** "The new release failed its check; the state before the update was restored and verified." It replaces the text in both the failed-update guarantee (contract-standard.md:313) and the catalogue message (:449). It gets a freeze row and its pin; no new code. The definitions are WP02 and the freeze row is WP03.
- **R2-7 lean and R2-13 lean** are accepted.
- **Gates:** platform 1,500 and storage 3,350 (`lead recalibration 2026-12-01 (5): 6a after the R2 fold`); cli 4,450 and contract 1,200 (`(4)`); install 5,200. `internal/buildgate/gates_test.go` can have only one owner under the disjoint-ownership rule, so WP04, the first WP that crosses a gate (platform), lands all four rows as its first edit.
- **R3-1 (10:29Z), the simplest safe rule:** rollback (b) is allowed **only** when the store's migration rows since this operation's `migrating` intent form exactly one chain from this one invocation:
  - the chain starts at the recorded pre-update format;
  - every row names the same snapshot path;
  - each `generation_before` equals the previous row's `generation_after`;
  - there is no other row in that range.

  The chain's last `generation_after` is the frozen ceiling. Anything else is refused with `rollback_unverified` and the forward-fix next step. No disambiguation is built.

### Dispositions

| R3 | Disposition | Change |
|---|---|---|
| R3-1 | ADOPT (lead ruling 10:29Z) | As above. WP09 records the evidence as one chain or as `ambiguous`; WP10 refuses on `ambiguous`. Test: after a lost reply, a second, separate migration that lands inside the original target is refused, with nothing changed. |
| R3-2 | ADOPT | The installer copy is **always** made before the first effect, with no skip branch. That is simpler and testable. A test runs status and resume through the copy with `current` removed. |
| R3-3 | ADOPT | The harness waits on its own installer. Helper termination is confirmed by EOF on a loopback connection the helper holds. The previous-release stall is armed (`stall.arm`) after setup. |
| R3-4 | ADOPT | `in-install-root-unsafe` is explicitly an `install plan` vector and stays in WP08. |
| R3-5 | ADOPT | WP02 checks only its definitions (schemas compile; slices 1 and 5 validate). WP03 runs the full slice-6 validation and the delegation gate before freezing ids. |
| R3-6 | ADOPT | `storage.LockRoot` keeps its signature. WP05 adds `storage.LockRootForEvidence` with `Evidence()`, which closes its read handle before returning, so the put-back runs with the root lock still held. |
| Note: CR-5 | ADOPT | Applied at contract-standard.md :313 and :449 (WP02). |
| Note: hash source | ADOPT | data-model.md corrected: the full snapshot hash comes from the manifest the row names. |
| Note: WP labels | ADOPT | The cross-bus-root approval vector is `in-apply-stale-root` (WP09). In the R2 disposition R2-12, "WP09 (records and plan)" should read **WP08**. |

### Work packages

The 12-WP split of the R2 revision stands. The WP prompts carry these corrections and a "Review notes" section for later review notes.
