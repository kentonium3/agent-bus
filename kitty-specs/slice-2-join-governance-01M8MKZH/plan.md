# Implementation Plan: Slice 2 join and governance complete

**Branch**: `feat/slice-2-join-governance` (planning on mission branch `kitty/mission-slice-2-join-governance-01M8MKZH`, based on `main` at 8df45d9f, the merged migration seam) | **Date**: 2026-11-29 | **Spec**: [spec.md](spec.md)
**Input**: Mission specification from `kitty-specs/slice-2-join-governance-01M8MKZH/spec.md`

## Summary

Slice 2 completes join and governance on top of the merged slice-1 product and the merged
migration seam: workspace mapping and offers in the join flow, `session offer` and
`session cancel`, policy republication with stale acknowledgements, `instruction_changed` and
the `acknowledgement_required` gate, `governance inspect` and `status`, programs and program
acknowledgements, governance exceptions, authentication lockouts, `identity renew` (with
lost-reply recovery) and `identity list`, the readiness member in `session.status`, the
D6-L-10 handoff vector, the agent-bus#12 clarifications, and the store format-2 step on the
merged seam (ARCH-12). It also takes two slice-1 judgment-review notes: N7 (CLI result shapes
generated from the schemas, then an honest CLI re-measure) and N1 (a membership-owned renewal
read).

This plan recreates the retired missions `slice-2-join-governance-01M8M6G0` (planned on
f538206) and `slice-2-join-governance-01M8MGD3` (planned on 860db905) on post-seam `main`
8df45d9f (lead ruling Q1 (a)). It carries over D1-D14 (approved), D15 (approved at the
round-2 cap) and the round-1 disposition, and folds every still-open round-1 finding and N2-1
to N2-7 in as work-package criteria (lead ruling at the round-2 cap; no round 3).

The mission has two halves:

1. **Contracts first.** A harness WP (WP11) adds the one new harness action the format-2
   vector needs (N2-5). Then one work package (WP01) lands every contract change at once:
   schemas, catalogue, surfaces text, new suites, supersessions, recorded expectation changes,
   index rows, frozen-id rows, the Go decoder shapes and tests the shape gates pin, the store
   key layouts, the runner's pending snapshot, the field-level frozen-assertion gate, the
   package-count tests and README counts, so `go test ./...` passes after WP01 alone (R1-1,
   N2-1).
2. **Implementation.** N7 runs first after WP01 and its honest cli figure goes to the lead
   before any cli growth; N1 has no dependency; storage, identity, governance, membership and
   messaging run in parallel against WP01's contracts; then the api, CLI and wake wiring; then
   integration and hand-in. The seam is on the base, so no external precondition remains.

## Technical Context

**Language/Version**: Go 1.27.4 (`go.mod`, no toolchain line), standard library first.
**Primary Dependencies**: existing modules only (`go.etcd.io/bbolt` v1.4.3,
`santhosh-tekuri/jsonschema/v6` v6.0.3, `golang.org/x/sys`); no new module (NFR-005).
**Storage**: the bus root's `store.db` (bbolt), format 1 today (`internal/storage/format.go:11`
`CurrentFormat = 1`). The merged seam provides `internal/storage/migrate` (Step registry with
per-format `init()` registration, `ReadFormat`, `Snapshot`, `SnapshotStore`,
`Migrate`/`MigrateContext`, `Manifest`, the `storage/migrations` journal), `storage.LockRoot`
with `<root>/store.lock`, and the minimal offline `controller migrate`. Slice 2 adds the
format-2 Step only.
**Testing**: `go test ./...`, `go vet ./...`, `gofmt -l`, offline
`go run ./cmd/contract-test validate docs/design/slice-1-contracts`, the managed vector run
`go run ./internal/buildgate/vectorgate --bin bin/agent-bus --select all-ci --require-zero-gaps
docs/design/slice-1-contracts` (as CI runs it, N2-7), and the size gate
`go test -count=1 -v -run TestSizeGate ./internal/buildgate`.
**Target Platform**: Linux, macOS and Windows (CI matrix); Linux is the managed-vector
platform.
**Project Type**: single Go module (`cmd/`, `internal/`).
**Performance Goals**: suite under 5 minutes, slice-2 vectors add at most 60 s (NFR-003);
the format-2 step migrates 10,000 records under 30 s (NFR-006).
**Constraints**: approved contract differences (C-001); seam on the base, its contract
untouched (C-002); existing runner, one harness WP (C-003); hygiene (C-004); component gates
(NFR-001); shared-file rule (C-008); edit boundaries in shared design docs (C-009).
**Scale/Scope**: 8 new server operations and 8 new CLI commands, about 8 changed operations,
1 new code, about 45 new vectors, 3 retired and replaced, recorded expectation changes in 41
distinct frozen vectors (D6 21, D7 27, 7 in both) plus `fixtures/team.json` and the team join
fixtures (D15), 1 new harness action, 11 WPs.

## Charter Check

| Charter rule | How this plan meets it |
|---|---|
| P2 Contracts first | WP11 then WP01 land the harness action, schemas, catalogue entries and vectors, whole, before any implementation WP of those surfaces (FR-001). |
| P3 One writer per piece of state | Programs, exceptions, approvals and workspace mappings stay `governance`'s; intents, acknowledgements and session status `membership`'s; lockouts and credentials `identity`'s; the format step `storage`'s. Cross-owner effects use owner interfaces in one transaction. |
| P4 Explicit state machines | The join flow gains `offered` and `choosing_workspace` as the state machines define; the `offered` cancel edge is added (decision `offered_cancel`). Only the join-intent machine is edited (C-009). |
| P5 Idempotent | Every new write is keyed; republication reuses the retry-key registry (XV-27); renewal replays with the pending bearer and the original key and body (R1-9). |
| P6 Honest results | `acknowledgement_required` only from writes and gates, and surfaced by the CLI as itself (N2-2); display reads carry no caller-state label; one readiness authority (agent-bus#12 item 6, N2-6). |
| P11 Least privilege, secrets | `identity list` returns no hash; lockout is opaque and keyed per server-observed peer (R1-7); renewal checks hash uniqueness (R1-8); mappings bound to the authenticated base, never a self-declared label (D15); NFR-004. |
| P12 Few dependencies | No new module. |
| P15 Fix forward, every data change has a migration | Format 2 ships as a Step on the merged seam, with the upgrade evidence (FR-021, ARCH-12). |
| Lean rule | Programs minimal, no `identity configure`, no operator route, no restore command. |
| Public-repo hygiene | Placeholders only; hygiene check before every push. |

No violation. Re-checked after Phase 1: unchanged.

## Engineering Alignment (inputs applied)

The brief, the lead rulings and the two review rounds answer the planning questions; no
question was put to the user.

1. **Package in place** (`contract_package_location`). New suites: `join-workspace.json`,
   `session-offer.json`, `governance-republish.json`, `program.json`, `identity-lockout.json`,
   `identity-renew.json`, `store-migrate.json`, plus one fixture store written by the pinned
   slice-1 binary (the 860db905 build), with its SHA-256 recorded beside it. This mission
   appends its own `freeze.md` section "Phase-5 contract changes (slice-2)" (after the seam's
   section), index rows, catalogue entries, README row and frozen-id rows (C-008).
2. **Supersessions and recorded expectation changes** (FR-020): retire `gov-publish-second`,
   `gov-publish-key-reuse` and `st-newer-format`, replaced by `gov-republish`,
   `gov-republish-key-reuse` and `st-newer-format-3`. Record, under unchanged ids, the
   readiness member in 21 `session.status` expectations (D6), the reworded `wake_not_observed`
   text in 29 literals in 27 vectors plus 3 in `fixtures/team.json` (D7, 32 in all, R1-2), and
   the workspace reference in the frozen team join fixtures (D15). A field-level gate compares
   every touched id against the pre-slice-2 package (8df45d9f) by id, step and field (N2-1).
3. **Record versions and the v2 policy representation** (R1-6). Every existing store family
   keeps record `schema_version` 1 and widens its closed enums in place (join-intent states,
   acknowledgement scope); store format 2 fences older binaries. The stored policy
   (`governance/policies`) gains a defined version-2 representation: its embedded export is
   either the version-1 export (rows written before slice 2, kept byte for byte by the step) or
   the version-2 export (with `exceptions` and program directives); the record's `digest` is
   the scoped digest over the canonical form, which for an unchanged version-1 policy equals
   the slice-1 digest. WP03 verifies, after the step and a strict reopen, that a v2 row's
   exceptions and digest read back unchanged and a v1 row's digest is the slice-1 digest.
4. **Governance export.** Version 1 stays accepted; version 2 adds `exceptions` and program
   directives as an additive form; an unchanged policy keeps its digest; a new vector pins a
   digest computed independently from the slice-1 canonical form (R1-6).
5. **Republication transaction.** `governance publish` (revision > 1) writes the revision and
   `policy_current`, then, through owner interfaces in the same store transaction, asks
   `membership` to mark affected acknowledgements `stale` and `messaging` to commit one
   `instruction_changed` system message per affected live session.
6. **Gate placement** (R1-13). The acknowledgement and grant check runs inside each gated
   write's mutation transaction (messaging, through `membership`'s read interface) and again in
   `api` before a saved receipt is released. Mint and continuity rejoin recheck the effective
   digest (R1-12). Effective grants and digest are computed at authorization time, so an
   exception's `valid_until` takes effect without a publish (R1-14).
7. **`acknowledgement_required` end to end** (N2-2). The code is in the catalogue, the shared
   envelope's code enum, the 10 gated-write response schemas, and the CLI's own code list
   (`internal/cli/client.go:113`), so a refused CLI write reports the code with exit 2, never
   `outcome_unknown`. A real CLI write vector pins it.
8. **Acknowledgement keys** (R1-15). Project scope keeps key `project`; program scope uses
   `program:<id>`, disjoint by construction; a missing program row reads `none`.
9. **Workspace mapping** (R1-10, D15). `governance` records an approved mapping keyed by
   (authenticated base, project, workspace reference). Machine labels are self-declared and
   never the binding. `membership` looks the mapping up through an interface; an omitted
   reference is never a match; an unmapped intent cannot mint, also after the format-2 step;
   the per-intent mint approval stays separate. The frozen team join fixtures gain the
   workspace reference (D15).
10. **Offer** (R1-11, N2-4). Caller is the operator or a live lead session of the target
    project (lead role, not a `lead` capability). The lead's `project.roster` read shows each
    waiting agent with a selection handle that resolves server-side to the displayed waiting
    intent; `session offer` takes that selection, so a vector offers using only what the lead
    can read. `attach` (wake) polls that intent and renders its choices.
11. **Lockout** (Q1, R1-7, N2-3). Key = a bounded, server-observed peer key, the same for a
    peer across fresh connections (derived by `api` from the accepted connection, never from
    the bearer); count explicit authentication failures only; 5 in 15 minutes, locked 15
    minutes. A second peer stays admitted. Every authenticated route answers `busy` during a
    lockout, so the code enums of every authenticated HTTP response schema gain `busy` (26
    existing operations at 8df45d9f lack it; the CLI schemas already have it), and the
    `Retry-After` header equals `retry_after_seconds`. Expiry is tested with an expired
    persisted counter written by `store_write`.
12. **Renew** (R1-8, R1-9). Eligible bearers: a live base credential and a live session
    credential renew themselves only; the target comes from authentication; grants, audience
    and validity rule are kept; revocation and hash uniqueness (against every credential,
    revoked included) are checked in the transaction before the index swap. Lost reply: the
    CLI keeps the pending new secret, and on restart replays the renewal authenticated with
    the pending new bearer and the original retry key and body; the server returns the saved
    result for that key, the CLI verifies the credential id and promotes the new bearer. Both
    bearer kinds are tested.
13. **Migration** (seam merged). WP03 adds the format-2 Step (`internal/storage/migrate`, a
    per-format file with `init()` registration) and sets `CurrentFormat` to 2. Slice 2's
    migrate vectors drive `controller migrate` black-box: the R1-3 fixture, written by the
    pinned slice-1 binary, is loaded into the stopped test root with its checksum verified
    (WP11's harness action, N2-5), migrated, and the same pending delivery and open obligation
    are verified by id after strict reopen. A Go test restores the snapshot file and
    strict-reopens it. The seam's `controller.migrate` contract and its two vectors are not
    changed (C-002).
14. **N7.** WP02 runs first after WP01: it generates the CLI result shapes from
    `schemas/cli/`, keeps the existing result-shape rows, and measures `cli` with
    gofmt-normalised, normally wrapped lines. The figure goes to the lead before any cli
    growth; WP09 waits for the lead. `cli` is a shared budget (about 3,697 of 3,700 per the
    lead; `TestSizeGate` reads 3,655 at 8df45d9f); whoever needs cli lines asks the lead first.
    If go:embed of the unchanged schema files needs them moved under a Go package, that is a
    contract-location change: WP02 stops and asks the lead (open question 2); it is not done
    in this plan.
15. **N1.** WP07 adds `membership`'s renewal read and removes `Tx.WithPreservedLastChange`
    from storage and api.
16. **Harness.** One new harness action, `load_store_fixture` (N2-5): copy a named fixture
    database from the contract package into the stopped root's `store.db`, refusing unless its
    SHA-256 equals the vector's stated value. It is its own WP (WP11, C-003), before WP01.
17. **Readiness visibility** (N2-6). `session.status` carries the readiness member for the
    caller's own session only; peer readiness stays roster-only, behind the `roster` grant;
    `surfaces.md` says so, and a two-session vector pins it.

## Contract changes vs the approved list (re-run on post-seam main)

Re-run on `main` 8df45d9f against `docs/design/slice-1-contracts/` (216 vectors, 212 CI,
4 ci:false; 37 codes and 5 warnings; 28 routes; 28 store families; CLI schemas now include
`controller.migrate`) and the merged product under `internal/`. The seam changed only
`README.md`, `contract-tests.md`, `freeze.md` (its own section), `surfaces.md` (the
`controller migrate` row and text, the store-lock sentence), `schemas/cli/controller.migrate`
and `vectors/cli-local.json` (two new vectors). None of D1 to D15's vectors or schemas changed;
the counts below were recounted on 8df45d9f.

**D1-D14 were approved on 01M8MGD3 and D15 at the round-2 cap. Each is recorded with its reason
in this mission's `freeze.md` section. D16-D18 are the in-contract consequences of the folded
round-2 items. No contract file is edited by this plan.**

| # | Item | Status | Difference from the approved list | Reason |
|---|---|---|---|---|
| D1 | (1) `gov-republish` | approved | None. `gov-publish-second` is at `vectors/governance.json:678`; also touches `contract-tests.md:65`, the frozen-id list and the rule text at `surfaces.md:418-420`. | `gov-publish-stale` and `gov-publish-forbidden` also send expected revision 1 but are refused earlier, so they do not change. |
| D2 | (2) `gov-republish-key-reuse` | approved | The replacement commits export A under key K, then sends B under K (`retry_key_reused`, revision and notification count unchanged), then B under a fresh key; the refusal-leaves-key-free check moves to an `approval_stale` step (R1-17). | The old ending cannot prove same-operation, different-export detection. |
| D3 | (3) `st-newer-format-3` | approved, path corrected | Touches `internal/contracttest/run/registry_test.go:74` (the runner's pending snapshot; R1-1 corrected the path) and `internal/storage/reopen_test.go:219` (its format-2 case). `st-corrupt` and `st-older-format` stay. A new format-2 control vector (one unknown member, otherwise valid) is added beside `st-corrupt`, and the format-3 replacement runs both server start and `controller migrate` (R1-19). | `st-corrupt` also has invalid timestamps. |
| D4 | (4) `acknowledgement_required` | approved, widened by N2-2 | The code joins the shared envelope's code enum (`envelope.schema.json:32-60`), the closed code enums of 10 existing response schemas (`schemas/http` and `schemas/cli` for `message.send`, `message.reply`, `work.assign`, `work.begin`, `work.finish`), the embedded `internal/contract/catalogue.json`, the count pins `internal/contract/codes_test.go`, `internal/schemacheck/check_test.go:198` and `README.md` (37 to 38), and the CLI's own code list (`internal/cli/client.go:113`, WP02). The seam's `freeze.md` text is left as written. | Every catalogue code needs a vector; the enums are closed; the CLI would otherwise report `outcome_unknown` (N2-2). |
| D5 | (5) intent states, scope, `stale` | approved | `cancelled` and acknowledgement `stale` exist. Real changes: `offered` and `choosing_workspace` in both enums; scope `const "project"` widened to `project` or `program:<id>` (R1-15); the intent's offer and workspace members. Record `schema_version` stays 1. New choice commands fit CR-6's 400-character limit. | Unchanged on 8df45d9f. |
| D6 | `session.status` readiness member (agent-bus#12 item 6) | approved, visibility narrowed (N2-6) | Added for the caller's own session only through a status-only item definition (`session_view` unchanged). Changes 21 frozen `session.status` ok expectations under unchanged ids: attach-wake-hint, attach-restart, attach-restart-expired, attach-channel-unconfirmed, attach-muted-replacement, attach-readiness-timing, attach-last-notified, rec-attach-rotation-lost, cli-root-read, lx-gone, lx-retired, lx-lead-reads-renew, lx-restart-floor, lx-restart-floor-live, ses-status, ses-remove, st-b, st-e, st-c1, st-g, st-request-expiry (ci:false). A two-session vector pins that peers carry no readiness member. | `session.status` data is closed; `readiness_view` exists. |
| D7 | `wake_not_observed` reworded to name `project.roster` | approved, constant added (R1-2) | Changes `catalogue.json` and its embedded copy, the shared envelope's warning-text `const` (`envelope.schema.json:179`), the catalogue text in `surfaces.md`, 29 literals in 27 frozen vectors (cli-attach 8, cli-recovery 3, cli 2, join 8, messaging 4, roster 1, work 3) and 3 literals in `vectors/fixtures/team.json`: 32 in all, recorded under unchanged ids. | Validation forces each literal to equal the catalogue text. |
| D8 | (6) three families | approved | New store schemas `governance-programs`, `governance-exceptions`, `identity-lockouts`, with key layouts in `internal/storage/keylayout/keylayout.go` (R1-1); README 28 to 31 families. Lockout record keyed by the server-observed peer key (R1-7). | — |
| D9 | (7) governance-export v2 | approved, representation defined (R1-6) | Version 1 stays accepted (about 20 frozen vectors send it). The stored policy's embedded export is v1 or v2 (alignment 3); `governance-policies.schema.json` widens to accept both. A new vector pins an independently computed slice-1 digest. | R1-6. |
| D10 | (7) store format 2 | approved | `schemas/store/storage-meta.schema.json:57-58` (const 1 to 2) and `surfaces.md:1303`. Product side (WP03): `internal/storage/format.go:11` `CurrentFormat`. The seam's journal and `controller migrate` are unchanged. | Seam merged. |
| D11 | (7) agent-bus#12 items 1 to 6 | approved | Item 6 in full (D6, D7, N2-6). Item 1's narrower reading is recorded on main; WP01 adds the vector. | — |
| D12 | Route table | approved | 28 to 36 routes in `README.md` and `internal/contracttest/validate/validate_test.go:377`, `:404` (WP01). The code-side pins `internal/api/routes_test.go` and `internal/cli/commands_test.go` move in WP09. `controller.migrate` is local and adds no route. | R1-1. |
| D13 | `controller.migrate` contract | resolved | The seam wrote it on `main` (CLI schema, surfaces row and text, `cl-migrate-busy`, `cl-migrate-current`). Slice 2 adds only its own `store-migrate.json` vectors. | Seam merged. |
| D14 | Counts after slice 2 | rebased to 216 | Baseline 216 (212 CI). After: 216 − 3 retired + 3 replacements + about 45 new; 4 ci:false stay unexecuted (lx-expired-before-sweep, rh-power-loss, rh-durable-publication, st-request-expiry). | R1-16. |
| D15 | Workspace ref in frozen team join fixtures | approved at the cap (R1-10) | The frozen team join fixtures (`vectors/fixtures/team.json` join steps, and the `vectors/join.json` joins that start from them) gain the workspace reference, recorded under unchanged ids; the `freeze.md` row says machine labels are self-declared and never the binding. | An omitted reference never matches. |
| D16 | `busy` on every authenticated route (N2-3) | new, from the round-2 fold | The code enums of the 26 authenticated HTTP response schemas that lack `busy` at 8df45d9f gain it; `surfaces.md` states `Retry-After` equals `retry_after_seconds`. | Lockout answers on every authenticated route; the enums are closed. |
| D17 | Roster selection for offers (N2-4) | new, from the round-2 fold | `project.roster`'s waiting-agent entry (roster schema in `common.schema.json`) gains a selection handle; `session.offer`'s request takes it. | The lead must be able to name the intent from its own read. |
| D18 | `load_store_fixture` harness action (N2-5) | new, from the round-2 fold | `schemas/vector.schema.json`'s harness action enum gains it (WP11); the README harness table gains its row (WP01). | The managed runner cannot load a binary db today. |

Not changed: `msg-operator-handoff` and `join-bad-params` stay as frozen; the new D6-L-10
vector is additive (R1-18).

**Frozen-id recount against 216:** D1-D3 retire 3 ids; D6 touches 21; D7 touches 27 (7 also
in D6), so D6 and D7 touch 41 distinct ids; D15 touches the team join fixtures and the join
vectors built on them (WP01 lists those ids; each is in the N2-1 field-level gate). Every
other frozen id is unchanged. After slice 2: 216 − 3 + 3 + about 45.

## Post-plan review disposition

### Round 1 (carried over)

| Ref | Finding | Disposition | Where |
|---|---|---|---|
| R1-1 | Contract gates not atomic | kept; widened at round 2 | FR-001; WP01 criteria 1-3 |
| R1-2 | `wake_not_observed` frozen literals | kept; envelope const added at round 2 | FR-019, FR-020; D7; WP01 criterion 5 |
| R1-3 | ARCH-12 upgrade evidence | seam owns its fixture tests; slice 2's vector on the slice-1 fixture | FR-021; WP01 criterion 8, WP03, WP10 |
| R1-4 | Partial migration | seam (merged) | — |
| R1-5 | Rollback can reverse a revocation | slice 5 (restore) | C-005; FR-021a |
| R1-6 | Export v2 and existing digests | kept; v2 representation defined at round 2 | FR-013a; D9; alignment 3; WP01 criterion 9, WP03 criterion 3 |
| R1-7 | Lockout identity and expiry | kept; per-peer key at round 2 | FR-014; alignment 11; WP04 criterion 1, WP09 criterion 2 |
| R1-8 | Renewal authority and hash uniqueness | closed at round 2 | FR-015 |
| R1-9 | Lost renewal reply | kept; pending-bearer replay at round 2 | FR-015a; alignment 12; WP04 criterion 3, WP09 criterion 4 |
| R1-10 | Workspace approval across joins | kept; D15 at round 2 | FR-003a; alignment 9; WP01 criterion 6, WP05 criterion 1, WP06 criterion 1 |
| R1-11 | Offer discovery and authority | closed at round 2 | FR-004, FR-004a |
| R1-12 | Publication between presentation and mint | closed at round 2 | FR-009, FR-009a |
| R1-13 | Write authorization and roster eligibility | closed at round 2 | FR-008, FR-008a |
| R1-14 | Expiring exceptions | closed at round 2 | FR-013 |
| R1-15 | Program acknowledgement keys | closed at round 2 | FR-011, FR-012 |
| R1-16 | Done evidence | closed at round 2 | FR-025; Hand-in |
| R1-17 | XV-27 replacement design | closed at round 2 | D2 |
| R1-18 | D6-L-10 handoff evidence | closed at round 2 | FR-017 |
| R1-19 | Strict reopen and newer-format vectors | closed at round 2 | FR-021b; D3 |

### Round 2 (lead ruling at the cap: fold all, no round 3)

| Ref | Finding | Disposition | Where |
|---|---|---|---|
| R1-1 | WP01 atomic: registry_test pending snapshot, keylayout layouts, join decoder gates | folded | WP01 criteria 1-3 |
| R1-2 | envelope warning const; count 29+3=32 | folded | D7; WP01 criterion 5 |
| R1-6 | v2 stored policy representation, verified after strict reopen | folded | alignment 3; WP01 criterion 9; WP03 criterion 3 |
| R1-7 | per-peer lockout key across connections; second peer admitted | folded | alignment 11; WP04 criterion 1; WP09 criterion 2 |
| R1-9 | lost-renew-reply replay with the pending bearer, both bearer kinds | folded | alignment 12; WP04 criterion 3; WP09 criterion 4 |
| R1-10 / D15 | mappings bound to the authenticated base; team join fixtures gain the ref; freeze row | folded | D15; WP01 criterion 6; WP05 criterion 1; WP06 criterion 1 |
| N2-1 | field-level frozen-assertion gate vs 8df45d9f for every id D6, D7 (and D15) touch | folded | WP01 criterion 4 |
| N2-2 | `acknowledgement_required` in the envelope and the CLI code list; real CLI write, exit 2 | folded | D4; WP01 criterion 7; WP02 criterion 3; WP10 criterion 2 |
| N2-3 | `busy` on every authenticated route during lockout; Retry-After = retry_after_seconds | folded | D16; WP01 criterion 10; WP09 criterion 2 |
| N2-4 | lead-side roster selection resolving to the offered intent | folded | D17; WP01 criterion 11; WP06 criterion 2; WP08 criterion 3 |
| N2-5 | harness loading of the pinned slice-1 db fixture, checksum verified | folded | D18; WP11 (harness criterion); WP01 criterion 8 |
| N2-6 | a session sees only its own readiness; peer readiness roster-only; in surfaces.md | folded | D6; alignment 17; WP01 criterion 12; WP06 criterion 3 |
| N2-7 | `--require-zero-gaps` in the quickstart | folded | quickstart.md; WP10 criterion 1 |

## Project Structure

### Documentation (this mission)

```
kitty-specs/slice-2-join-governance-01M8MKZH/
├── spec.md
├── plan.md
├── research.md
├── data-model.md
├── quickstart.md
├── contracts/
│   └── slice-2-surfaces.md     # operation and code list WP01 turns into schemas
├── checklists/requirements.md
├── decisions/
└── tasks.md                    # /spec-kitty.tasks output
```

### Source Code (repository root)

```
internal/contracttest/run/ (registry.go, new fixture files), schemas/vector.schema.json  # WP11
docs/design/slice-1-contracts/ (except vector.schema.json)   # WP01
docs/design/state-machines.md (join-intent section only)     # WP01
internal/contract/, shape files and shape gates per package  # WP01
internal/storage/ (format.go, reopen_test.go, migrate/step2*) # WP03; records.go WP07
internal/identity/                # WP04 (except shapes files)
internal/governance/              # WP05 (except shapes files)
internal/membership/              # WP06 (except shapes, rules_test, renew files)
internal/messaging/, internal/roster/   # WP08
internal/cli/                     # WP02 (client.go and shape files), WP09 (the rest)
internal/api/, internal/wake/, cmd/agent-bus/   # WP09 (api/renew.go is WP07's)
internal/buildgate/, .github/workflows/          # WP10
```

**Structure Decision**: the merged component packages, one owner WP per path; no new package
except the format-2 step file inside the seam's `internal/storage/migrate`.

## Work package design (input for /spec-kitty.tasks)

### Phase-5 workflow rules applied

- **Shared contract files** (lead shared-file rule, 2026-11-29): appends (own vectors, index
  rows, frozen ids, catalogue entries, own `freeze.md` section, own README row) are concurrent
  with slice 5 and need no announcement. In-place edits of existing shared text are owned,
  announced and small, all in WP01: `common.schema.json`, `envelope.schema.json`, D4's code
  enums in 10 response schemas, the existing `surfaces.md` wording for agent-bus#12 items 1 to
  6 plus Join, Sessions and storage-meta, D6's 21 vectors, D7's 27 vectors and `team.json`,
  D15's team join fixtures, and the existing `wake_not_observed` catalogue entry. D16-D18 and
  the store-schema widenings (D5, D9, D10) are further in-place edits (open question 1). WP01
  has a checklist subtask to post the exact file and id list on the bus at WP01 start (the
  orchestrator posts).
- **Shared design docs** (C-009): `docs/design/state-machines.md` join-intent section only;
  no edit to `docs/design/contract-standard.md` or `target-design.md`.
- **Disjoint, path-specific owned files; no stubs in another WP's package**: the table names
  paths. Cross-owner interfaces are declared by the consumer in its own package and faked in
  its tests; WP09 wires the real ones. Where a decoder shape that a shape gate checks sits in
  a file an implementation WP owns (`internal/membership/join.go`, `acknowledge.go` and the
  membership family declarations), WP01 moves the declaration, unchanged, into a new
  `internal/membership/shapes.go` as a sanctioned out-of-map edit with a one-line reason, then
  updates it there. Checked with `finalize-tasks --validate-only`.
- **A WP's tests need only its declared dependencies**: listed per WP below.
- **Contracts, index, frozen list and gate-pinned Go land atomically**: all in WP01.
- **Analyze before the first claim**: `/spec-kitty.analyze` runs after `/spec-kitty.tasks`.
- **Review refs** are written `R<n>-<k>` or `N2-<k>`, never a bare `#N`.
- **safe-commit paths as separate arguments**: every WP prompt says so.
- **Mission branch**: never moved by hand; never rebase a lane; `main` is integrated once, on
  the feature branch, after landing.

### WP table

| WP | Title | Owned files | Depends on |
|---|---|---|---|
| WP11 | Harness: load the pinned slice-1 store fixture (N2-5) | `internal/contracttest/run/registry.go`, `internal/contracttest/run/storefixture.go` (new), `internal/contracttest/run/storefixture_test.go` (new), `internal/contracttest/run/testdata/storefixture/**` (new), `docs/design/slice-1-contracts/schemas/vector.schema.json` | none |
| WP01 | Slice-2 contract package, whole (with the gate-pinned Go) | `docs/design/slice-1-contracts/README.md`, `surfaces.md`, `freeze.md`, `contract-tests.md`, `schemas/common.schema.json`, `schemas/envelope.schema.json`, `schemas/http/**`, `schemas/cli/**`, `schemas/store/**`, `schemas/inputs/**`, `vectors/**`; `docs/design/state-machines.md` (join-intent section only); `internal/contracttest/gates/testdata/frozen-vector-ids.txt`, `internal/contracttest/gates/frozen_fields_test.go` (new), `internal/contracttest/gates/testdata/pre-slice-2/**` (new); `internal/contracttest/run/registry_test.go`; `internal/contracttest/validate/validate_test.go`; `internal/schemacheck/check_test.go`; `internal/contract/catalogue.json`, `codes.go`, `codes_test.go`, `intent.go`; `internal/storage/keylayout/keylayout.go`, `keylayout_test.go`; `internal/storage/families_test.go`; `internal/governance/shapes.go`, `shapes_test.go`; `internal/identity/shapes.go`, `shapes_test.go`; `internal/membership/shapes.go` (new), `internal/membership/rules_test.go` | WP11 |
| WP02 | N7: CLI result shapes from schemas, honest re-measure; CLI code list | `internal/cli/client.go`, `internal/cli/shapes.go` (new), `internal/cli/shapes_test.go` (new) | WP01 |
| WP03 | Storage format-2 step | `internal/storage/format.go`, `internal/storage/reopen_test.go`, `internal/storage/migrate/step2.go` (new), `internal/storage/migrate/step2_test.go` (new) | WP01 |
| WP04 | Identity: lockout, renew, list | `internal/identity/**` except `shapes.go`, `shapes_test.go` | WP01 |
| WP05 | Governance: republication, programs, exceptions, inspect, status, workspace mappings, export v1/v2 | `internal/governance/**` except `shapes.go`, `shapes_test.go` | WP01 |
| WP06 | Membership: offer, cancel, workspace choice, stale and program acknowledgements, digest recheck, own readiness | `internal/membership/**` except `shapes.go`, `rules_test.go`, `renew.go`, `renew_test.go` | WP01 |
| WP07 | N1: membership renewal read | `internal/membership/renew.go` (new), `internal/membership/renew_test.go` (new), `internal/storage/records.go`, `internal/storage/records_test.go`, `internal/api/renew.go`, `internal/api/renew_test.go` | none |
| WP08 | Messaging and roster: gate in the transaction, `instruction_changed`, handoff, roster exclusion and selection | `internal/messaging/**`, `internal/roster/**` | WP01 |
| WP09 | API, CLI and wake wiring | `internal/api/**` except `renew.go`, `renew_test.go`; `internal/cli/**` except WP02's three files; `internal/wake/**`; `cmd/agent-bus/**` | WP02, WP04, WP05, WP06, WP07, WP08 |
| WP10 | Integration, size and hand-in | `internal/buildgate/**`, `.github/workflows/**`, `kitty-specs/slice-2-join-governance-01M8MKZH/handin.md` (new) | WP03, WP09 |

**Ownership corrections at task generation (2026-11-29, `wps.yaml` is authoritative).** Found
while writing the WP prompts, added here rather than rewriting the table: WP11 also owns
`internal/contracttest/run/run.go` (an executor `pkgRoot` field, so the action can find the
fixture directory); WP01 also owns `internal/contracttest/gates/testdata/frozen-fields/**` (the
N2-1 gate's control trees) and adds the typed roster exclusion reason for a non-current
standing (FR-008a); WP03 also owns the format-bound tests that turn red when `CurrentFormat`
becomes 2 (`internal/storage/migration_test.go`, `internal/storage/migrate/migrate_test.go`,
`internal/api/migrate_test.go`, `internal/api/run_test.go`, `internal/e2e/path_test.go`), so
WP09 no longer owns the two api tests; WP07 also owns `internal/storage/api.go` (deleting the dead
`preserveLastChange` field); WP09 also owns `internal/api/wiring_test.go`; the membership move-only
edit in WP01 also touches `internal/membership/rules.go` (where `membershipFamilies()` lives); the
WP10 hand-in is delivered as the PR body draft and a durable working file outside the repository,
because a code WP cannot own `kitty-specs/` paths. Owned files are explicit path lists (no
"except" globs).

### WP criteria (folded findings)

- **WP11** (N2-5, harness criterion): a `load_store_fixture` harness action copies a named
  fixture database into the stopped root's `store.db`, refusing (vector fails, nothing copied)
  unless the file's SHA-256 equals the vector's stated value; reads stay confined to the
  contract package's fixture directory; its own tests cover the match, a mismatch and a path
  outside the directory; `go test ./...` passes alone.
- **WP01**:
  1. (R1-1) Owns and updates the runner's pending snapshot
     `internal/contracttest/run/registry_test.go` (`st-newer-format` out, new ids in with
     their reasons).
  2. (R1-1) Owns the store key layouts (`keylayout.go`) for the three new families and their
     gate.
  3. (R1-1) Owns the decoder shapes the shape gates check (join and acknowledge request
     shapes, membership family shapes, governance export and policy shapes, identity lockout
     shape, the storage-meta example), moved move-only where needed; `go test ./...` and
     offline validate pass with WP01 alone. The managed vector run is not a WP01 gate.
  4. (N2-1) A field-level frozen-assertion gate (`frozen_fields_test.go`) compares every
     surviving vector and shared fixture against the pre-slice-2 package (a testdata copy from
     8df45d9f) by id, step and field, for every id D6, D7 and D15 touch, permitting only the
     approved readiness fields and bindings, the exact warning substitution and the workspace
     reference; it also checks that no id changed and no step was lost (step counts per
     vector).
  5. (R1-2) D7 in the catalogue, the embedded catalogue, the envelope's warning `const` and all
     32 literals.
  6. (R1-10, D15) Team join fixtures gain the workspace reference; the `freeze.md` row says
     machine labels are self-declared and never the binding; vectors for reuse, a different
     reference, a second base with the same label, the omitted reference and an upgraded
     store.
  7. (N2-2) `acknowledgement_required` in the envelope code enum and the 10 response schemas;
     a CLI write vector expecting the code with exit 2.
  8. (R1-3, N2-5) The fixture store written by the pinned slice-1 binary (860db905 build) with
     its SHA-256 and a recorded generation recipe; `store-migrate.json` loads it with
     `load_store_fixture`, runs `controller migrate`, and reads the same pending delivery and
     open obligation by id after strict reopen.
  9. (R1-6) `governance-policies.schema.json` accepts the v1 or v2 embedded export.
  10. (N2-3) `busy` in the 26 authenticated HTTP response schemas; `surfaces.md` states
      `Retry-After` equals `retry_after_seconds`; a coverage check that every authenticated
      route has `busy`.
  11. (N2-4) The roster selection handle and `session.offer`'s request member; an offer vector
      built only from the lead's roster read.
  12. (N2-6) `surfaces.md` states own-readiness-only in `session.status` and roster-only peer
      readiness; a two-session vector.
  13. Checklist item: at WP01 start the orchestrator posts the exact file and id list of
      in-place edits on the bus.
  14. The contract component stays at or under 1,100 (stop and report before passing).
- **WP02**: (1) shapes generated from `schemas/cli/`, and a test fails when one differs;
  (2) the gofmt-normalised cli figure goes to the lead before WP09 (if still clearly over
  3,700: stop and send it); (3) (N2-2) `acknowledgement_required` in the CLI's own code list;
  (4) if go:embed needs the schemas moved, stop and ask the lead (contract-location change).
- **WP03**: (1) the format-2 Step, registered per format, one transaction with the meta stamp
  and journal row (seam API); (2) the snapshot restore strict-reopen proof (FR-021a);
  (3) (R1-6) after the step and a strict reopen, a v2 policy's exceptions and digest and a v1
  policy's slice-1 digest read back unchanged; (4) NFR-006 timing.
- **WP04**: (1) (R1-7) lockout keyed by the peer key handed in by api, and a second key stays
  admitted; (2) renew authority and uniqueness (R1-8); (3) (R1-9) a replay authenticated with
  the pending new bearer and the original key and body returns the saved result, for a base
  and a session credential; (4) list with no hash.
- **WP05**: (1) (R1-10, D15) mappings keyed by the authenticated base, project and reference,
  never by machine label; (2) republication, exceptions, programs, inspect, status, export
  v1/v2.
- **WP06**: (1) (R1-10) an unmapped intent cannot mint, also after upgrade; (2) (N2-4) the
  offer resolves the roster selection to the displayed intent; (3) (N2-6) own readiness only;
  (4) offer, cancel, stale and program acknowledgements, digest recheck.
- **WP07**: N1 as stated.
- **WP08**: (1) the gate in the transaction; (2) `instruction_changed`, handoff (FR-017),
  typed roster exclusion; (3) (N2-4) the roster's selection handle for waiting agents.
- **WP09**: (1) routes and commands; (2) (R1-7, N2-3) api derives the peer key from the
  accepted connection and answers `busy` on every authenticated route during lockout, with
  `Retry-After` equal to `retry_after_seconds`; (3) receipt recheck; (4) (R1-9) CLI lost-reply
  recovery replaying with the pending bearer, both bearer kinds; (5) the lead's confirmed cli
  gate before any cli growth.
- **WP10**: (1) (N2-7) the managed run with `--require-zero-gaps`, every CI vector green;
  (2) (N2-2) the real CLI write returning `acknowledgement_required` with exit 2 passes in the
  managed run; (3) sizes, three-OS CI, the hand-in (FR-025).

### What each WP's tests need

- **WP11**: the base only.
- **WP01**: WP11's action (validate must accept the new vectors); `go test ./...` and
  validate pass with WP01 alone.
- **WP02**: WP01's final `schemas/cli/` and catalogue.
- **WP03**: WP01's store schemas (format 2) and fixture; the seam's `Step` and migrator (on
  the base).
- **WP04**: WP01's catalogue (`busy`, codes) and identity schemas.
- **WP05**: WP01's governance schemas and export v2; fakes for membership's stale marking and
  messaging's system message (interfaces declared in `internal/governance`).
- **WP06**: WP01's join and acknowledgement schemas, shapes and the code constant; fakes for
  the workspace-mapping lookup and the readiness read (interfaces in `internal/membership`).
- **WP07**: the base only.
- **WP08**: WP01's code constant and roster schema; a fake of membership's acknowledgement
  read.
- **WP09**: every server WP, WP02's shapes, WP01's routes and schemas.
- **WP10**: everything, plus WP11's action and the seam's `controller migrate`.

### Waves

1. WP11 and WP07 (no dependency).
2. WP01.
3. WP02 first (N7); its cli figure goes to the lead. In parallel: WP03, WP04, WP05, WP06,
   WP08.
4. WP09 after the lead confirms the cli gate.
5. WP10 when WP03 and WP09 are done.

### Per-WP gate

`go vet ./...`, `go test ./...`, `gofmt -l`, offline validate, the size gate for the touched
component, and `go run ./cmd/hygiene` before push. Per-WP review by Claude Sonnet, Codex at
standard tier implements (phase-5 models).

## Size budget

Measured on `main` 8df45d9f with `TestSizeGate` (non-test `.go` lines). Slice-2 gates are the
target design's per-component highs (Q5); contract stops at 1,100.

| Component | Now | Slice-2 addition (est.) | Expected | Gate | Fits? |
|---|---|---|---|---|---|
| api | 1,257 | 160 (8 routes, lockout precheck and peer key, receipt recheck; −5 N1) | ~1,417 | 1,500 | yes |
| storage | 2,022 (seam included) | 60 (format-2 step) | ~2,082 | 2,600 | yes |
| identity | 578 | 300 | ~878 | 1,700 | yes |
| governance | 588 | 600 | ~1,188 | 1,600 | yes |
| membership | 1,845 | 650 (incl. readiness and N1) | ~2,495 | 3,200 | yes |
| messaging | 1,806 | 120 | ~1,926 | 3,200 | yes |
| roster | 258 | 40 (selection handle) | ~298 | 500 | yes |
| wake | 882 | 80 (offer polling) | ~962 | 1,900 | yes |
| cli | 3,655 (lead's shared figure about 3,697) | 350 (8 commands, renew replay) − N7's saving | ~4,000 − N7 | 3,700 (shared) | **only with N7's saving; held until N7's figure (Q2)** |
| contract | 1,087 | 8 (code constant, intent defaults) | ~1,095 | 1,100 | yes, 5 lines of headroom; stop and report if it would pass |
| other components | unchanged | 0 | | | yes |
| Product total | 16,449 | ~2,370 | ~18,800 | 30,000 cap | yes |

## Implementation Concern Map

### IC-01 — Contract package for slice 2

- **Purpose**: every slice-2 schema, catalogue entry, surfaces section and vector, the
  supersessions, the recorded expectation changes and the gate-pinned Go, whole; the harness
  action first.
- **Relevant requirements**: FR-001, FR-017 to FR-020, FR-013a, FR-021b; SC-001.
- **Affected surfaces**: `docs/design/slice-1-contracts/**`, `docs/design/state-machines.md`
  (join-intent section), the frozen-id list, the shape gates, `internal/contracttest/run`.
- **Sequencing/depends-on**: WP11 then WP01.
- **Risks**: in-place edits beyond the announced list (open question 1); contract size.

### IC-02 — Store format-2 step

- **Purpose**: ARCH-12 on the merged seam: the format-2 step and its evidence.
- **Relevant requirements**: FR-021, FR-021a, FR-013a; NFR-006; SC-004.
- **Affected surfaces**: `internal/storage`, `internal/storage/migrate`.
- **Sequencing/depends-on**: IC-01.
- **Risks**: the fixture's root metadata must match the vector's configured root (WP01
  recipe).

### IC-03 — Join flow completion

- **Purpose**: offers via roster selection, workspace choice and mapping, cancel, attach.
- **Relevant requirements**: FR-002 to FR-005, FR-003a, FR-004a.
- **Affected surfaces**: `internal/membership`, `internal/governance`, `internal/roster`,
  `internal/wake`.
- **Sequencing/depends-on**: IC-01.
- **Risks**: menu stability on a rejoin (agent-bus#12 item 4) and intent supersession (item 5)
  must hold with the new states.

### IC-04 — Republication and acknowledgement standing

- **Purpose**: later revisions, stale acknowledgements, `instruction_changed`, the gate,
  re-acknowledgement, mint recheck, inspect and status, exceptions, programs, own readiness.
- **Relevant requirements**: FR-006 to FR-013a, FR-019; SC-003.
- **Affected surfaces**: `internal/governance`, `internal/membership`, `internal/messaging`,
  `internal/roster`, `internal/api`.
- **Sequencing/depends-on**: IC-01.
- **Risks**: a three-owner transaction; owner interfaces only (P3).

### IC-05 — Identity hardening

- **Purpose**: per-peer lockout, renew with pending-bearer replay, list.
- **Relevant requirements**: FR-014 to FR-016, FR-015a; NFR-004; SC-007.
- **Affected surfaces**: `internal/identity`, `internal/api`, `internal/cli`.
- **Sequencing/depends-on**: IC-01.
- **Risks**: the peer key must be bounded and server-observed (R1-7).

### IC-06 — Slice-1 cleanups N7 and N1

- **Purpose**: generated CLI shapes and honest cli size; membership-owned renewal read.
- **Relevant requirements**: FR-023, FR-024.
- **Affected surfaces**: `internal/cli`, `internal/membership`, `internal/storage`,
  `internal/api`.
- **Sequencing/depends-on**: N7 after IC-01; N1 none.
- **Risks**: the shared cli budget; the schema-location question.

### IC-07 — Wiring, integration and hand-in

- **Purpose**: routes and commands, every CI vector green with zero gaps, sizes, CI on three
  OSes, done evidence.
- **Relevant requirements**: FR-022, FR-025; NFR-001 to NFR-003; SC-002, SC-005, SC-006.
- **Affected surfaces**: `internal/api`, `internal/cli`, `internal/wake`, `cmd/agent-bus`,
  `internal/buildgate`, `.github/workflows`.
- **Sequencing/depends-on**: IC-02 to IC-06.
- **Risks**: api and cli size.

## Hand-in content (planned)

The PR into `main`; the done table (slice plan Done line, slice-1 vectors still passing except
the superseded, each new code with vectors, CI on three OSes, sizes), each with evidence; the
measured size per component against its gate; the contract changes with reasons (from this
mission's `freeze.md` section); and, reported separately (R1-16): the baseline ids (216, 212
CI), the frozen vectors whose expectations are unchanged, those with recorded expectation
changes (D6, D7, D15), the retired (3) and their replacements, the new ids, the measured passes
in the managed CI run, and the unexecuted ci:false ids by name with any independent evidence;
the Spec Kitty findings.

## Risks

| Risk | Handling |
|---|---|
| In-place shared edits beyond the announced list | Open question 1; WP01 posts the exact list at start. |
| cli over its shared gate | WP02 measures first; WP09 waits for the lead; anyone needing cli lines asks first. |
| api and contract near their gates | Measured per WP; stop and report before passing. |
| Slice 5 edits the same contract files | Appends concurrent; in-place edits announced; the mission merging second integrates `main` once on its feature branch (C-008). |
| Move-only shape edits in implementation-owned files | Sanctioned out-of-map edit in WP01 with a one-line reason (open question 3). |

## Open questions for the lead

1. **In-place edits beyond the announced list.** Folding the round-2 items adds in-place edits
   of existing shared text not in the announced WP01 list: `busy` in 26 authenticated HTTP
   response schemas (N2-3, D16), the harness action enum in `schemas/vector.schema.json`
   (N2-5, D18, in WP11), and the store-schema widenings already approved as D5, D9 and D10
   (`membership-join_intents`, `membership-acknowledgements`, `governance-policies`,
   `storage-meta`). Confirm they may be announced with WP01's list (WP11's at its start).
2. **N7 schema location.** If go:embed of the unchanged schema files needs them moved under a
   Go package (for example `internal/contract/schemas`), that package becomes their single
   source and `docs/design` references it: a contract-location change. Not done; WP02 stops
   and asks if it comes to that.
3. **Move-only shape edits.** WP01 must pass `go test ./...` alone, so it moves the membership
   decoder shapes the gates check (from `join.go`, `acknowledge.go` and the family
   declarations) into `internal/membership/shapes.go`, unchanged, as a sanctioned out-of-map
   edit, before updating them. Confirm, or name another owner.
4. **cli figure.** `TestSizeGate` reads cli 3,655 at 8df45d9f; the brief cites about 3,697 of
   3,700 as the shared figure. WP02 reports the gofmt-normalised figure; the lead holds the
   gate (Q2).
