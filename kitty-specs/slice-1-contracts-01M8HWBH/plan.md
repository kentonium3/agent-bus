# Implementation Plan: Slice 1 contract freeze

**Branch**: `kitty/mission-slice-1-contracts-01M8HWBH` (consolidates into `feat/slice-1-contracts`; the PR to `main` goes from `feat/slice-1-contracts`) | **Date**: 2026-11-28 | **Spec**: [spec.md](spec.md)
**Input**: Mission specification from `kitty-specs/slice-1-contracts-01M8HWBH/spec.md`

## Summary

Freeze `docs/design/slice-1-contracts/` by closing or retiring all 61 tracked ids, and move the
headless-launch surface to `docs/design/slice-4-contracts/`. Ship `cmd/contract-test`, a Go black-box
runner. Its `validate` ports the Python validator's eight checks plus the index check, and `run`
executes HTTP and CLI steps and reports everything else as `pending`.

The work is split into 14 WPs across 3 waves:

- **Wave 1.** One groundwork WP pre-decides every shared schema, catalogue and harness change (fork F5),
  in parallel with the slice-4 move and two runner WPs.
- **Wave 2.** Eight contract WPs, each owning disjoint sections, schema files and vector files, plus the
  runner executor.
- **Wave 3.** One freeze WP merges the per-WP freeze fragments, applies the change requests, and runs
  the gates.

## Technical Context

**Language/Version**: Go 1.27.4 (`go.mod`; local runs use `GOTOOLCHAIN=go1.27.4`)
**Primary Dependencies**: `github.com/santhosh-tekuri/jsonschema/v6` v6.0.3, already in `go.mod`. It provides Draft 2020-12 with a custom loader, so retrieval stays disabled. Everything else is the Go standard library: `net/http`, `net/http/httptest`, `os/exec`, `encoding/json`, `regexp`. There are no new modules (NFR-005).
**Storage**: N/A. The contracts are JSON and Markdown files under `docs/design/`, and the runner reads them. `store` and `store_write` steps report `pending` in phase 3, because the store format belongs to phase 4.
**Testing**: `go test ./...`. It covers the runner's self-tests against an in-process `httptest` TLS server and a tiny vector set under `internal/contracttest/**/testdata/`, the ported negative controls, and the scope-gate and freeze-table tests in `internal/contracttest/gates`, which read the real tree. CI also runs `go run ./cmd/contract-test validate` on both packages and the hygiene check.
**Target Platform**: CI on Linux, macOS and Windows (GitHub Actions matrix). The runner is a developer and CI tool.
**Project Type**: single (one Go module)
**Performance Goals**: `validate` takes under 30 s on the slice-1 package on a CI runner (NFR-004). Run time does not matter in phase 3.
**Constraints**: Public repo hygiene (C-001). No server, store or launch implementation (C-002, NFR-003). No network access during validation. Self-test fixtures avoid POSIX-only semantics (`abs_path`, signals, file modes) so that Windows passes.
**Scale/Scope**: About 200 slice-1 vectors in about 23 suites, 41 slice-4 vectors, about 125 slice-1 schemas after the move, and 61 freeze rows. New Go code is roughly 2,500 to 4,000 lines, tests included.

## Charter Check

| Principle or rule | How the plan complies |
|---|---|
| P2 Contracts first | The mission *is* the contract freeze. The runner exists before any implementation. |
| P6 Honest results | The runner never reports a vector it did not execute as passed. `pending` always carries a reason. `validate` exits 1 on any error, and `--deferred` downgrades errors to warnings only for a package declared deferred. |
| P8 / P10 Small surfaces, named seams | The `launch_id` member stays as a seam and a non-null value is refused (`unsupported`). The seat and handover store schemas stay as the named seam. |
| P12 Few dependencies | No new module. |
| P15 Fix forward | The package has no `rolling_back` or reverse export (FR-008), and the older passages outside the package are marked superseded (FR-016). |
| P16 Deletion is progress | The `compilePattern` shim is deleted (FR-014). Freeze fragments are deleted once merged into `freeze.md`. |
| Public-repo hygiene | The hygiene check runs on `kitty-specs/` and the package before every push. The freeze table holds ids and one-line dispositions only (F8). |
| Review rule | Mechanical checks are Go tests (gates). The freeze judgment review is by the model that did not write most of the package (SC-007). Implementer and reviewer are different models for every WP. |
| Lean rule | Applied to the post-plan review and every WP review. |

There are no violations, so Complexity Tracking is empty.

## Engineering Alignment (the lead's fork rulings, applied)

| Fork | Ruling | Where it lands |
|---|---|---|
| F1 | The slice-4 package is validated in CI as deferred: warnings, never a failure. | FR-011 `--deferred`; FR-015 CI step (WP11) |
| F2 | `launch_id` stays as a seam; a non-null value is `unsupported`. `join-launch-and-scope` and `join-unknown-launch` are rewritten. | FR-018 (WP06); 9 rewritten vectors in total |
| F3 | `install configure` refuses an old provider with `prerequisite_missing` and `data.minimum`. The poll-only override is a flag on `work assign`. | FR-007: WP04 (floor), WP08 (`work assign --allow-not-wake-ready`, request member `allow_not_wake_ready`) |
| F4 | `install configure` mints a random conversation reference into the per-conversation MCP config. The server mints none. | FR-017 (WP04); the wake-config argument shape is decided by WP01 |
| F5 | WP01 pre-decides the shared schemas and catalogue. Parallel WPs own disjoint files, and the final WP merges fragments. | C-004; ownership tables below |
| F6 | The runner does HTTP and CLI steps plus simple harness actions. Fake provider, terminal, relay and fault actions report `pending`. | FR-013 (WP12, WP13) |
| F7 | R-16 is fixed outside this repository and recorded as closed externally. | FR-020 (WP14) |
| F8 | The public freeze table holds the id, status, one-line disposition and location only. | FR-010 (WP14) |
| F9 | FR-008 is scoped to `slice-1-contracts/`. Each reverse-export or `rolling_back` passage in `docs/design/data-model.md` and `docs/design/slice-plan.md` gets the superseded note, and the passages stay. | FR-008, FR-016 (WP14) |
| F10 | Retired with a reason counts as frozen. | FR-009 |
| F11 | `docs/design/` in this repository is the single source of truth. | C-003 |
| F12 | OI-43 is accepted (`client.json` `response_timeout_seconds`). OI-47 is retired: help is text only, never JSON. | FR-019; WP01 (schema field), WP05 (text and vector) |

## Project Structure

### Documentation (this mission)

```
kitty-specs/slice-1-contracts-01M8HWBH/
├── spec.md
├── plan.md              # this file
├── research.md
├── data-model.md        # runner model, freeze row, fragment and change-request formats
├── quickstart.md
├── contracts/README.md  # pointer: the contracts are docs/design/slice-1-contracts/
├── checklists/requirements.md
└── tasks/               # created by /spec-kitty.tasks, not by this command
```

### Source Code (repository root)

```
cmd/contract-test/main.go            # validate | run (subcommands)
internal/contracttest/
├── model/      # Go types for vector files, fixtures, catalogue, steps, expectations
├── load/       # package loader: walks schemas/, vectors/, fixtures/, catalogue.json, contract-tests.md
├── validate/   # checks 1-8 + index check; counts; --deferred
├── match/      # body matcher: bind, ignore, vars, templates, differs; header and CLI matching
├── run/        # executor: fixtures, HTTP and CLI steps, simple harness actions, pending reasons
└── gates/      # tests over the real tree: scope gates (SC-006), freeze table (SC-001), FR-016 notes
internal/schemacheck/                # compilePattern shim removed (FR-014)
docs/design/slice-1-contracts/       # frozen package (+ freeze.md; freeze/ fragments removed at freeze)
docs/design/slice-4-contracts/       # new, deferred package, same layout
.github/workflows/ci.yml             # + contract-test validate on both packages
```

**Structure Decision**: single Go module. The runner lives under `internal/contracttest` with one package
per concern, so that WP11, WP12 and WP13 own disjoint directories. Gates are Go tests and not shell
scripts, so they run on all three operating systems and need no extra tooling.

## Work package split (input for /spec-kitty.tasks)

### Shared-file rule (C-004)

- **Written only by WP01:** `catalogue.json`, `schemas/vector.schema.json`, `schemas/envelope.schema.json`,
  and the cross-cutting `schemas/common.schema.json` `$defs`. WP14 also writes them, but only to apply
  change requests. WP01 makes every shared change this plan implies:
  - `abs_path` (FR-014);
  - `refusal_data.minimum` (FR-007);
  - the `common.expiry` caps of 3600 on `heartbeat_seconds` and `observation_interval_seconds` (OI-39);
  - the launch-free `local/wake-config` arguments, which carry the conversation reference minted by
    `install configure` and no `--launch-id` (FR-003, FR-017);
  - `local/client-config` `response_timeout_seconds`, integer 1 to 3600, default 30 (OI-43);
  - harness changes in `vector.schema.json`: a `fake_provider` `version` argument; the fake provider
    starting attach from the wake configuration that `install configure` wrote; a destination double
    with no deduplication (R-06); a relay `partial_write` mode (OI-42); removal of the launch-only
    actions `on_launch`, `fake_terminal*` and `write_cli_state.launch_account`.
- **After WP01,** a WP edits a `common.schema.json` `$def` only if the table below assigns it to that WP.
  New types go in the WP's own operation schema as local `$defs`.
- **Exclusive section ownership.** `surfaces.md`, `contract-tests.md` and `README.md` are owned by
  section (tables below). A single row of the CLI command table counts as a section. A WP that needs a
  change elsewhere writes a **change request** in its fragment `freeze/WPnn.md`, and WP14 applies it.
- **New vectors** go in the WP's own suite files (new files are allowed), with their `contract-tests.md`
  rows in the WP's own section.
- **Each WP writes its freeze rows only into its own fragment.**

### WP table

| WP | Owns (exclusive) | Requirements and ids | Deps | Size |
|---|---|---|---|---|
| **WP01** Shared groundwork | `catalogue.json`; `schemas/{vector,envelope}.schema.json`; `schemas/common.schema.json` (cross-cutting `$defs`); `schemas/local/wake-config.schema.json`; the `response_timeout_seconds` member of `schemas/local/client-config.schema.json` (field only); `vectors/fixtures/{root,project,team,team_cli}.json`; README except Layout and the launch prerequisites; the `contract-tests.md` intro paragraph; `internal/schemacheck`; `freeze/` skeleton and fragment template | FR-014, FR-015 (README text); OI-19, OI-39 (schema), OI-44; the shared halves of FR-003, FR-007, FR-017, FR-019 | none | M |
| **WP02** Slice-4 move | new `docs/design/slice-4-contracts/**`; removal of the 41 vectors and of `seated`; the 19 seat and handover HTTP and CLI schemas; surfaces Seats, Handover and Terminal backend, the `start` and `launch-child` text and CLI rows, "Not in slice 1" and the Contents list; contract-tests sections Seats, seat-launched worker, handover facet, Persisted seat vectors and Fixtures, plus the start and terminal half of the wake-channel section; README Layout and launch prerequisites; in wave 1 only, `store.json` (`st-c1` rewrite, `st-c2` and `st-i` removal), `work.json` (`work-reconcile-destination` rewrite) and `join.json` (`join-launch-wrong-principal` removal) | FR-001, FR-002 (2 of 9) | none | M |
| **WP11** Runner: load and validate | `internal/contracttest/{model,load,validate}`; `cmd/contract-test` (`validate`); `.github/workflows/ci.yml` (the validate step) | FR-011, FR-012, FR-015 (CI) | none | L |
| **WP12** Runner: matcher | `internal/contracttest/match` and its `testdata` | FR-013 (matching) | none | M |
| **WP03** Attach | surfaces "The wake channel: agent-bus attach" and the `attach` CLI row; contract-tests wake-channel section (the attach half); `vectors/cli-start.json`, which may be renamed `cli-attach.json` | FR-003, FR-002 (5 of 9), FR-007 (readiness); R-04, R-21, R-28; OI-1, OI-22, OI-38, OI-39 (text) | 01, 02 | L |
| **WP04** Local operations | surfaces Local operations, the `install configure` and `controller *` CLI rows; contract-tests Local commands; `vectors/cli-local.json`; `schemas/local/{client-config,endpoint}.schema.json` (except WP01's field); `schemas/cli/{install,controller}.*` | R-08, R-25, R-33; FR-007 (floor), FR-017; OI-63 (owner) | 01, 02 | M |
| **WP05** CLI and sessions | surfaces CLI section (grammar, streams, attempts and the rows not listed elsewhere) and Sessions; contract-tests CLI grammar and Session refresh; `vectors/{cli,session}.json`, new `cli-recovery.json`; `schemas/local/{attempt,bearer-store}.schema.json`; `schemas/http/session.{refresh,leave,remove,status}.*`; `schemas/cli/*` except work, message, join, install, controller and identity/governance/project; `schemas/cli/cli.unresolved.*` | R-05, R-10, R-20, R-26, R-30, R-32, R-35; OI-20, OI-42, OI-43 (text and vector), OI-47 (retire); FR-019 | 01, 02 | L |
| **WP06** Join, identity and governance | surfaces Identity operations, Governance and project operations, Join flow, the identity/governance/project/join CLI rows; contract-tests Registration keys, Policy plan and publish, Project configuration, Controller-driven join flow; `vectors/{join,identity,project,governance}.json`, new `cli-join.json`; `schemas/{http,cli}/{identity,governance,project.configure,session.join}.*`; `schemas/inputs/*` | FR-004, FR-018, FR-002 (2 of 9); R-01, R-13, R-19, R-24; OI-29, OI-31, OI-32, OI-37, OI-48, OI-52, OI-60 | 01, 02 | M |
| **WP07** Messaging | surfaces Messages and the `message *` CLI rows; contract-tests Send, read, acknowledge; `vectors/messaging.json`; `schemas/{http,cli}/message.*`; the `delivery_detail` and `delivery_view` `$defs` | R-02, R-15, R-17, R-31, R-36; OI-54, OI-55, OI-58 | 01, 02 | M |
| **WP08** Work and roster | surfaces Work, Roster, Stall alerts and the `work *` and `project roster` CLI rows; contract-tests Assignment and Roster; `vectors/{work,roster}.json`; `schemas/{http,cli}/{work.*,project.roster.*}`; `schemas/events/alert.schema.json` | FR-006, FR-007 (override); R-06, R-11, R-29; OI-53, OI-62 | 01, 02 | M |
| **WP09** HTTP pipeline | surfaces "The envelope in slice 1", Transport, Request pipeline, Retry keys and Health; contract-tests HTTP rules; `vectors/http-common.json`; `schemas/http/{error,health.*,http.unresolved.*}` | OI-27, OI-45, OI-46 | 01, 02 | S |
| **WP10** Rules, leases and store | surfaces "Expiry, rules and timing", Observations and Stored records; contract-tests Leases, Wake readiness observations, Leave and revocation, Persisted-record vectors, Strict reopen and Fault rehearsals; `vectors/{lease-expiry,store,store-reopen,observation,departures,rehearsal}.json`; `schemas/store/*`; `schemas/http/observation.report.*` | FR-005; R-38, R-40; OI-5, OI-36, OI-50, OI-51, OI-56, OI-61 | 01, 02 | M |
| **WP13** Runner: executor | `internal/contracttest/run`; `cmd/contract-test` (`run`) | FR-013 (execution, pending) | 11, 12 | M |
| **WP14** Freeze and consistency | `freeze.md` (merged from the fragments, which are then deleted); applies the change requests; the final Contents lists; the vector counts in the README Layout; `internal/contracttest/gates` (SC-001, SC-006, FR-016 note checks); the FR-016 notes in `docs/design/{data-model,slice-plan}.md`; validates both packages with the Go runner; records R-16 and OI-57 | FR-008, FR-009, FR-010, FR-016, FR-020; SC-001 to SC-006 | all | M |

**Changes from the drafted split** (the WP numbering is unchanged):

1. CLI command-table rows follow the CLI schema split:
   - `work *` and `project roster` go to WP08;
   - `message *` goes to WP07;
   - the identity, governance, project and join rows go to WP06;
   - `controller *` goes to WP04, alongside `install configure`;
   - WP05 keeps the rest.

   Without this, the WP08 override flag (F3) would have had to edit a WP05 row.
2. Surfaces sections the draft left unassigned:
   - Observations goes to WP10;
   - Health goes to WP09;
   - "Not in slice 1" goes to WP02.

   Shared schema files the draft left unassigned:
   - `envelope.schema.json` goes to WP01;
   - `events/alert` goes to WP08;
   - `inputs/*` goes to WP06;
   - `local/endpoint` goes to WP04;
   - the remaining `http/session.*` schemas go to WP05.
3. The OI-43 `client.json` field is a WP01 shared change, because `client-config` is owned by WP04 while
   OI-43 is WP05's. OI-47 is now a retirement (F12).
4. WP06 takes FR-018 and the two F2 join rewrites. WP04 takes FR-017.
5. WP14 takes FR-016 and the gates package. The gates are Go tests and not shell scripts.
6. **Known-red handoff.** WP02 moves the seat schemas that the 5 kept attach vectors still reference, and
   WP01 removes `on_launch` and `fake_terminal*` from the vector schema. So after wave 1,
   `vectors/cli-start.json` is expected to fail validation until WP03 lands. WP02's fragment lists that
   file as known-red. Every other file must validate after each WP. WP14 requires zero errors.
7. **Slice-4 snapshot.** WP02 copies the bootstrap `common`, `envelope` and `vector` schemas, the
   `catalogue.json`, and the fixtures that `seated` extends into `slice-4-contracts/`, so the package is
   self-contained. Slice-1 shared `$defs` that only slice-4 uses (`seat_view`, `launch_proof`,
   `backend`, and so on) are left in place. Pruning them is not in scope.

### Waves

- **Wave 1 (4 in parallel):** WP01, WP02, WP11, WP12.
- **Wave 2 (9 in parallel):** WP03 to WP10, plus WP13 once WP11 and WP12 have merged.
- **Wave 3:** WP14 alone.

The maximum width is 9 and there are 14 WPs. WP11 lands in wave 1, so wave-2 WPs check their work with
`go run ./cmd/contract-test validate docs/design/slice-1-contracts` (known-red files excepted).

### Per-WP gate (used by every WP review)

1. `go vet ./...` and `go test ./...` pass.
2. `contract-test validate` on slice 1 reports no error outside the known-red list.
3. The WP touched only its owned files and its own fragment.
4. Every id the WP owns has a row in its fragment, and each `closed` row that changes behaviour names a
   vector or schema change that fails on the old text.
5. Hygiene passes on the changed files.

### Vector estimate

- **Slice 4:** 41, fixed.
- **Slice 1:** 173 + about 30 new, so about 203. By WP: WP03 +4, WP04 +3 (old provider, mismatched
  tuple, conversation reference), WP05 +5 (OI-47 needs none now), WP06 +5, WP07 +3, WP08 +4, WP09 +3,
  WP10 +3.
- **Rewritten:** 9.

## Freeze-table strategy

- **Fragment.** Each WP writes `docs/design/slice-1-contracts/freeze/WPnn.md`, containing a freeze-rows
  table and a change-requests list (formats in [data-model.md](data-model.md)). WP01 creates the
  directory and the template.
- **Merge (WP14).** WP14 concatenates the rows into `freeze.md`, sorted R-ids then OI-ids in numeric
  order, and applies each change request, recording it as applied or rejected with a reason. It then
  deletes `freeze/`.
- **Gate.** `internal/contracttest/gates` embeds the 61-id list from the spec. It fails on:
  - a missing, extra or duplicate id;
  - a status other than `closed` or `retired`;
  - a `closed` row with no location;
  - any cell that matches the hygiene patterns, which are checked by the hygiene tool.
- **Public form (F8).** Each row holds the id, status, a one-line disposition, and the package location
  (a file and a section or vector id). It holds no evidence links, private SHAs or reviewer text. R-16
  is `closed` with the location "outside this repository (audit document)". OI-57 is `retired`, as
  not a contract item.

### Proposed dispositions (one line each; the WP may refine the wording, not the status)

| Id | St | Disposition | WP |
|---|---|---|---|
| R-01 | C | Launch half retired by K-01; rest closed by the OS-account boundary statement (FR-004) | WP06 |
| R-02 | C | `message.send` carries the expected session and project; a retry under different membership is refused before recipient resolution; vector | WP07 |
| R-04 | C | Covered by R-21: a muted replacement attach is never ready; vector | WP03 |
| R-05 | C | On `unauthenticated`, CLI rejoin and restarted attach first replay a pending rotation attempt; vector in `cli-recovery.json` | WP05 |
| R-06 | C | Non-deduplicating destination double; accepted once, finished as failed with evidence, executed once; vector | WP08 |
| R-08 | C | `install configure` refuses an operator bearer whose provisioning tuple differs from the store, before any write; vector | WP04 |
| R-10 | C | The attempt keeps the local nonce through a lost acknowledgement, so `--attempt` finishes the confirmation; vector | WP05 |
| R-11 | C | `recovered_result` evidence allowed for `failed`, carrying the destination failure receipt; vector shared with R-06 | WP08 |
| R-13 | C | Verbatim CLI vector running the displayed menu command, in `cli-join.json` | WP06 |
| R-15 | X | Remainder accepted as OI-54; a wrong reply to a work parent is refused with `work finish` | WP07 |
| R-16 | C | Closed outside this repository (audit document fix), recorded here | WP14 |
| R-17 | C | `message send` to `role:operator` is slice 1's explicit human handoff; vector | WP07 |
| R-19 | C | The stale-answer branch returns the policy or the exact read command before asking for acknowledgement; vector | WP06 |
| R-20 | C | Covered by R-10 | WP05 |
| R-21 | C | Confirmation persisted only after the nonce comparison; reconnect needs a fresh verified confirmation; vector | WP03 |
| R-24 | C | As R-01 (K-16) | WP06 |
| R-25 | C | Same fix as R-08 | WP04 |
| R-26 | C | The attempt record keeps the issuance output path and the registration-secret file association; vectors for a lost issue reply and a lost register reply | WP05 |
| R-28 | C | Same fix as R-21, plus a wrong-nonce negative vector | WP03 |
| R-29 | C | `work finish` accepts the effect key; the retry vector uses a job reference the double issued | WP08 |
| R-30 | C | `--confirm` carries the digest of the preview seen; the schema requires a digest when `dry_run` is false | WP05 |
| R-31 | C | The `message.ack` success schema and vector use the standard `{kind,target,result}` effects form | WP07 |
| R-32 | C | The stderr exclusion lists of the root and lost-write vectors hold the digest and retry-key variables | WP05 |
| R-33 | C | Same fix as R-08 | WP04 |
| R-35 | C | Covered by R-05 | WP05 |
| R-36 | C | A nonparty gets a receipt-metadata-only delivery view (`oneOf`); the vector fills evidence and notes and asserts they are absent | WP07 |
| R-38 | C | Request-time expiry applies the whole lease transition (session `gone` and held claims `stalled`) in one transaction; vector | WP10 |
| R-40 | C | The `st-b` assertion checks the exact renewed deadline key and the absence of the old key, before ack | WP10 |
| OI-1 | C | `last_notified_at` is the server `received_at` of the latest notification observation; asserted exactly | WP03 |
| OI-5 | C | The deadline-index key part equals the captured deadline in Unix milliseconds | WP10 |
| OI-19 | C | Monotonicity applies to the harness clock base; `offset_seconds` may go back (README Timing) | WP01 |
| OI-20 | C | After a crash at the relay reply, `recorded` and `sent` are both admissible and `--attempt` resolves either | WP05 |
| OI-22 | C | Attach's first readiness report goes out right after nonce confirmation, then every interval | WP03 |
| OI-27 | C | Pipeline order: bearer kind first, then `session_expired` or `not_member` on session routes only | WP09 |
| OI-29 | C | A fresh key with a different prospective hash on a pending same-scope intent is `state_conflict` with `data.intent`; vector | WP06 |
| OI-31 | C | An approval is consumed only on a successful mint; a failed slot check leaves it intact; vector | WP06 |
| OI-32 | C | Live-session exclusivity is keyed by (agent, conversation); the conversation reference comes from `install configure` (F4); vector | WP06 |
| OI-36 | C | Equal-deadline rule order: `session_lease`, `retirement`, `not_begun`, `delivery_stalled` | WP10 |
| OI-37 | C | `waiting_since` restarts when the intent returns to `available`; `roster-available` asserts it after a return to `available` | WP08 |
| OI-38 | C | As OI-1 | WP03 |
| OI-39 | C | `heartbeat_seconds` and `observation_interval_seconds` capped at 3600 (schema by WP01); attach uses each for its own purpose | WP03 |
| OI-42 | C | Any request bytes written means `outcome_unknown` and the attempt is retained; vector with the relay partial-write mode | WP05 |
| OI-43 | C | Client response deadline: `client.json` `response_timeout_seconds` (default 30, field by WP01) for non-wait calls, wait + margin for long polls; vector | WP05 |
| OI-44 | C | The literal `example` infix is reserved for vectors and never minted by a conforming server (README by WP01); the runner's run-time check is WP12's | WP01 |
| OI-45 | C | A duplicate array item is `request_invalid` with the second occurrence's pointer and reason `duplicate_item`; vector | WP09 |
| OI-46 | C | A POST without `Content-Type: application/json` is `request_invalid` with a `content_type` diagnostic, after the method check and before the body; vector | WP09 |
| OI-47 | X | Help is text only, never JSON (F12) | WP05 |
| OI-48 | C | A proposed hash belonging to a different credential is `state_conflict` with no mapping change; vector | WP06 |
| OI-50 | X | Counters are slice 5; no `status/counters` record is contractual in slice 1 | WP10 |
| OI-51 | C | `intent_sha256` is a digest for keyed sends and null for rule-created messages; `st-a1` asserts it | WP10 |
| OI-52 | X | The machine binding and grant ceiling land with `identity configure` in slice 2; K-16 makes the OS account the slice-1 boundary | WP06 |
| OI-53 | C | Documented: the lead re-reads the roster before assigning; assignment rechecks project, grant, lead, capacity and readiness, and the override waives readiness only; vector with an ineligible assignee plus the override | WP08 |
| OI-54 | X | Accepted: a wrong choice is refused with the `work finish` command | WP07 |
| OI-55 | X | A lost local record is resolved by the recipient; sent-history read is a later slice | WP07 |
| OI-56 | C | A strict reopen-time bound is the pass criterion of the phase-4 load test ("not per-commit") | WP10 |
| OI-57 | X | Not a contract item; tracked outside this repository | WP14 |
| OI-58 | C | After the worker left, `message delivery` on an acknowledged reply returns the full reply to the lead; vector | WP07 |
| OI-60 | C | K-16 (FR-004) | WP06 |
| OI-61 | C | K-17 (FR-005) | WP10 |
| OI-62 | C | K-18 (FR-006) | WP08 |
| OI-63 | C | K-19 (FR-007): floor WP04, override WP08, readiness after nonce WP03 | WP04 |

The table has 61 rows: 28 R-ids and 33 OI-ids. Seven are retired: R-15, OI-47, OI-50, OI-52, OI-54,
OI-55 and OI-57.

## Implementation Concern Map

### IC-01 — Shared contract groundwork

- **Purpose**: Decide every cross-cutting schema, catalogue and harness change once, before parallel work begins.
- **Relevant requirements**: FR-014, FR-015, FR-003/007/017/019 (shared halves)
- **Affected surfaces**: `catalogue.json`, `schemas/{common,envelope,vector}.schema.json`, `schemas/local/wake-config`, README, `internal/schemacheck`
- **Sequencing/depends-on**: none
- **Risks**: Under-deciding forces change requests later; over-deciding pre-empts the owning WPs' design.

### IC-02 — K-01 narrowing and slice-4 package

- **Purpose**: Move headless launch out of slice 1 intact and leave a self-contained deferred package.
- **Relevant requirements**: FR-001, FR-002
- **Affected surfaces**: `docs/design/slice-4-contracts/**`, the removed vectors, schemas and sections
- **Sequencing/depends-on**: none
- **Risks**: Known-red `cli-start.json` until IC-03; dangling cross-references in surfaces.

### IC-03 — Contract closures by surface family

- **Purpose**: Close or retire the 61 ids, each with a vector or schema change that fails on the old text.
- **Relevant requirements**: FR-002 to FR-007, FR-009, FR-017 to FR-019
- **Affected surfaces**: section-owned parts of surfaces.md and contract-tests.md; per-family vectors and schemas
- **Sequencing/depends-on**: IC-01, IC-02
- **Risks**: The attach and CLI-recovery coupling (R-05 is exercised through attach but owned by CLI). R-05's attach vector stays in `cli-recovery.json`.

### IC-04 — Contract-test runner

- **Purpose**: Validate packages offline, and execute vectors black-box against a server and CLI.
- **Relevant requirements**: FR-011 to FR-013, FR-015
- **Affected surfaces**: `cmd/contract-test`, `internal/contracttest/**`, CI
- **Sequencing/depends-on**: none (the executor depends on load and match)
- **Risks**: Go RE2 versus ECMA-262 patterns; Windows path and signal semantics; reporting `pending` falsely as passed.

### IC-05 — Freeze and gates

- **Purpose**: Merge fragments, apply change requests, enforce SC-001 and SC-006, and mark the superseded passages.
- **Relevant requirements**: FR-008 to FR-010, FR-016, FR-020
- **Affected surfaces**: `freeze.md`, `internal/contracttest/gates`, `docs/design/{data-model,slice-plan}.md`
- **Sequencing/depends-on**: IC-01 to IC-04
- **Risks**: Conflicting change requests; hygiene of the freeze text.

## Risks

- **WP03 and WP05 coupling.** Attach restart and rotation recovery span both. WP05 defines the recovery
  rule in Sessions and CLI attempts, and WP03 references it without restating it.
- **`abs_path` is POSIX-only.** The self-test fixtures stay free of `abs_path`, modes and signals. CLI
  steps that need a signal report `pending: os:windows` on Windows.
- **Regex dialect.** Schema patterns are ECMA-262, but the validator compiles them with Go RE2. `validate`
  reports any pattern RE2 rejects as an error, and the package must hold RE2-compatible patterns only
  (see research.md R1).
- **Hygiene.** The README "Offline validation" section and the `contract-tests.md` intro currently name a
  tooling path outside this repository. WP01 replaces both with the Go runner.

## Post-plan review amendments (round 1, 2026-11-28)

The reviewer was Codex `gpt-6.2-astra` at reasoning effort `max`, a different vendor from the plan's
author (Claude Opus 5.5). The verdict was BLOCKERS: 13 blockers and 6 notes. All 13 are folded in
below. **Where these amendments and the WP table above differ, the amendments win.**

- **A1 (B1) Handover is split, not moved whole.**
  - The effect key (the hex SHA-256 of `["handover", <delivery id>]`), the rule that external effects
    for a delivery carry it, and the `message.reconcile` consumption rows stay in slice 1. They move
    into the Messages section (WP07), because `work-reconcile-destination` and R-06, R-11 and R-29 rely
    on them.
  - Only the `wake.handover_*` operations, the handover facet states and the handover rows of the
    reconcile table move to slice 4 (WP02).
  - WP02 writes the retained text as a change request against Messages, and WP07 applies it in wave 2.
    WP07's ownership covers this, so WP14 is not needed.
- **A2 (B2) The slice-4 package is closed under its dependencies.**
  - WP02 copies every fixture in the moved vectors' chains (`root`, `project`, `team`, `team_cli`,
    `seated`).
  - It also copies every schema those vectors and fixtures name, transitively through `$ref`: the 19
    moved schemas plus the roughly 47 shared ones, as a snapshot, with R1 applied to the copied
    `abs_path`.
  - WP14's gate checks the sets directly, independent of the deferred exit status: the moved vector ids
    are exactly the 41, and none of them is left in slice 1.
- **A3 (B3) The move keeps slice 1 coverage-valid.**
  - WP02 removes or rewrites the index rows of moved vectors: `join-launch-wrong-principal` and the
    `st-c2` and `st-i` rows.
  - The move leaves four catalogue codes with no slice-1 vector. Each one is either removed or given a
    new vector:
    - `lease_not_held`, `operator_stopped` and `channel_not_ready` are removed from the slice-1
      catalogue and envelope by WP01, unless a WP keeps one. WP03 may keep `channel_not_ready` for
      attach, and must then add a vector.
    - `prerequisite_missing` stays, and its vector is WP04's provider-floor vector.
  - The coverage check is added to the known-red list for these codes until WP04 and WP03 land.
  - R-02 changes the `message.send` request schema. The 55 schema-labelled sends in six retained suites
    must still validate, so WP07 makes the new members **optional** with a defined absent meaning (no
    membership expectation). Only the R-02 vector sets them. That keeps the other suites' files
    untouched.
  - R-30 changes `session.remove`. WP05 owns the schema, and the nine non-dry-run removals live in WP05
    files (`session.json`, `cli.json`). If any of them sits in another WP's file, WP05 raises a change
    request.
- **A4 (B4) One owner per row.** The dispositions table is updated: OI-39 is WP03's, OI-43 WP05's, OI-37
  WP08's (asserted after a return to `available`), and OI-44 stays WP01's, with the run-time check
  implemented by WP12.
- **A5 (B5) The runner separates managed and external runs.** The flags are mutually exclusive (spec FR-013), and the data model is updated to match:
  - **Managed mode (`--cli PATH`).** The runner itself runs the `root` fixture's
    `controller configure` and `server_start` with that binary, one fresh bus root per vector. It
    binds `server.listen` to a free loopback port it picks, and stops only processes it started.
    `--listen-host` defaults to `localhost`.
  - **External mode (`--server URL`).** For vectors that do not need a managed server, against an
    already-running bus. Vectors whose fixture chain starts the server are `pending: managed-only` in
    this mode.
  - With neither flag, every vector is `pending: no-target`.
  - The CLI's connection runs through the runner's relay when one is armed. Otherwise `relay.connect` is
    a transparent pass-through that keeps the TLS origin and trust root, so ordinary CLI traffic is
    verified end to end.
  - The relay itself is a harness action, so it is `pending` in phase 3 (F6). The pass-through is part
    of WP13.
  - WP13's self-tests exercise a root-fixture chain against the doubles.
- **A6 (B6) There is one effective deadline after a restart (K-17).**
  - For a session whose lease ran out while the server was down, both the sweep and request-time expiry
    use max(lease deadline, ready + one session lease) (spec FR-005).
  - WP10 updates "Expiry, rules and timing" and README Timing (through a change request to WP01's
    section). It rewrites `st-c1`, whose meaning was "restart applies expired rules before ready", so
    that it asserts the deferral.
  - The new vector refreshes one session in the window and lets another expire after it.
- **A7 (B7) The Go model follows the wire format.**
  - `catalogue.codes` is an array and is indexed after decoding.
  - Vector steps carry the extra members the schema allows (`request_schema`, `note`, and so on).
  - `http` may be a list or null where the schema says so.
  - The loader decodes into types derived from `vector.schema.json` and does not reject unknown members
    on its own; the schema check is the authority.
  - The index check reads only tables whose first column header is `Vector`, so the Fixtures table is
    not read as vectors.
  - Check 2 walks every `$ref` in every schema, including unused `$defs`, and resolves each target and
    fragment. Its negative control is a broken `$ref` inside an unused definition.
  - WP11 tests against the real package as well as `testdata/`.
- **A8 (B8) Shared schema support for the new assertions (WP01).**
  - Add `duplicate_item` and `content_type` to the `refusal_data` reason enum.
  - Add a step-level way to omit the default `Content-Type` on an HTTP step, `omit_content_type: true`,
    for WP09's OI-46 vector.
  - Add a typed substitution `unix_ms:<variable>`, which turns an RFC 3339 variable into an integer of
    Unix milliseconds, for WP10's R-40 and OI-5 key assertions.
  - The README "Running a step" text for these is WP01's.
- **A9 (B9) `install configure` is per conversation (spec FR-017).** It takes a configuration destination
  per conversation. A repeat against the same destination reuses the stored reference and returns
  `unchanged`. WP04 tests two destinations sharing one bearer store.
- **A10 (B10) F2 is reachable.**
  - WP06 edits `session.join` so that a non-null `launch_id` is refused as `unsupported` before the
    proof and scope rules, and adds `unsupported` to the join response schema.
  - The request schema stops requiring proof alongside `launch_id`, and the refusal is semantic.
  - WP09 states the precedence (decode, then `unsupported`, then scope) in the Request pipeline section,
    through a change request to WP09 raised by WP06.
  - The vectors cover a non-null id alone and with scope.
- **A11 (B11) R-32 cannot pass while leaking.**
  - The root and lost-write vectors use a retry key known before the send (`--retry-key`, bound from a
    fixture variable), so `stderr_not_contains` has the value up front.
  - Alternatively, a post-step check `stderr_not_contains_vars` runs after `read_attempt` binds the key;
    WP01 adds it to the vector schema.
  - WP13's self-test uses a CLI double that leaks the key, and the vector must fail.
- **A12 (B12) The override is narrow (spec FR-007).**
  - `--allow-not-wake-ready` waives only the wake-readiness reason.
  - Project, grant, lead and capacity checks still apply.
  - WP08 adds the vector with an ineligible assignee plus the override.
- **A13 (B13) Hygiene and pending in CI.**
  - SC-005 is reworded: the self-tests run on 3 operating systems, and hygiene runs in the Linux CI job
    and before every push, as today.
  - WP11 adds a CI step `contract-test run docs/design/slice-1-contracts`. It asserts exit 0 and that
    the `--json` summary has `passed: 0` and `pending` equal to the vector count (SC-004).

### Notes (not blocking), with handling

- **N1.** The counts reconcile: 214 = 173 + 41, and 14 + 5 schemas move. WP06's project CLI rows are
  narrowed to `project configure`, and `project roster` is WP08's.
- **N2.** WP01 replaces the shim test with schema tests for `\n`, `\r`, U+2028 and U+2029, and for 4,096
  and 4,097 code points.
- **N3.** The pending preflight (research R5) also scans nested `background`, `schedule` and `on_launch`
  steps and Windows-only dependencies (modes, signals) before any side effect. The CLI double is built
  with `go build`, so exit codes are preserved.
- **N4.** WP04 records where the provider floor's evidence lives, and tests below, at and above it.
- **N5.** Superseded by round-2 amendment R2-4.
- **N6.** The FR-016 scan is case-insensitive and matches `reverse\s+export` across line wraps within a
  passage.

## Post-plan review amendments (round 2, 2026-11-28, final round)

The reviewer was Codex `gpt-6.2-astra` at reasoning effort `max`. The verdict was BLOCKERS:
- B1, B2, B4, B8, B9, B12 and B13 are resolved.
- B3, B5, B6, B7, B10 and B11 are not yet resolved.
- There are 5 new blockers.

All of them are folded in below. That reaches the two-round cap, so the lead decides whether these
folds need another look (lean rule). These amendments win over round 1 and over the WP table.

- **R2-1 (B3 and new 1) Wave-3 schema tightening.**
  - Two schema changes touch vectors in many WPs' files, so WP14, the sole writer in wave 3, applies them
    mechanically as pre-decided change requests.
  - **R-02.** `message.send` sends carry the expected session and project members as **required**. This
    reverses A3's "optional", because an optional member would let a retry under a replacement session
    deliver to another project.
    - WP07 writes the rule text and the R-02 vector in wave 2. The vector switches projects and asserts
      zero deliveries.
    - WP14 adds the members to every schema-labelled send in every suite and makes them required.
  - **R-30.** WP05 writes the digest rule and its vectors in its own files. WP14 adds the digest to the
    four non-dry-run removals outside WP05's files (in `messaging.json`, `work.json` and `store.json`)
    and then makes the digest required.
  - Until WP14 runs, both schemas keep the members optional, so every wave-2 gate can pass.
- **R2-2 (B5).** Covered by A5 plus the mutually exclusive flags. Spec FR-013 and the data model are
  updated.
- **R2-3 (B6).** The deadline floor max(lease deadline, ready + one session lease) applies to every
  session not yet `gone` at startup, including a live lease with seconds left (spec FR-005). WP10 adds
  that case to the K-17 vector.
- **R2-4 (B7 and new 4).**
  - The data model is corrected: the catalogue's `http` is `[]int` or null, and a step's `http` is always
    an object.
  - For R-13, `choice.command` is a string. WP01 adds the typed substitution `argv:<variable>`, which
    splits the documented join command grammar on single spaces (its tokens never contain spaces). It
    replaces the `argv` array from that pointer on, and the runner substitutes the configured binary for
    `agent-bus` as for every CLI step, with no shell. WP12 implements the substitution, and WP06 writes
    the vector.
- **R2-5 (B10).** WP06 removes both schema exclusions (launch with project, and launch with
  `from_intent`) from `session.join.request`. It adds `unsupported` to both the HTTP and the CLI join
  response enums, and gives the scoped vector a schema label. The CLI's proof-file precheck is skipped
  when no proof is given, so the server's `unsupported` reaches the caller.
- **R2-6 (B11) R-32 without new CLI surface.**
  - A11's `--retry-key` is withdrawn: it is not in the CLI and would put the key in argv.
  - WP01 adds a harness action `stderr_assert` (`step`: the label of an earlier CLI step,
    `not_contains_vars`). It checks that step's captured stderr after `read_attempt` has bound the retry
    key.
  - WP05 uses it on the original lost send, and checks the supplied root path separately on the
    unkeyed read.
  - WP13's self-test uses a leaking CLI double, and the vector fails.
- **R2-7 (new 2).** WP06 adds an unknown-`from_intent` join vector, so `session.join` keeps its
  `not_found` assertion after `join-unknown-launch` is rewritten.
- **R2-8 (new 3) Pre-decided cross-section edits are owned directly, not by change request.**
  - WP09 owns the A10 precedence text in Request pipeline (decode, then `unsupported`, then scope) from
    the start.
  - WP02 leaves the retained effect-key and reconciliation paragraphs (A1) in a stub section
    "Effect key and reconciliation". WP07 moves them into Messages and deletes the stub.
  - Change requests remain for needs nobody foresaw.
- **R2-9 (new 5).** The CI step `contract-test run` with the all-pending assertion moves from WP11 to
  WP13. WP11 keeps only the `validate` steps.

### Round-2 note

- The `root` fixture runs `install configure` for an account only, with no conversation destination.
  WP04 documents that form: it configures the account and mints no conversation reference.

## Tasks-phase amendment

- **A14, 2026-11-28: file-level ownership, fragments merged by WP14, because spec-kitty ownership is per
  file; registry row 130.** (Coordinator ruling at the tasks phase, Option B.) This wins over the
  WP table, the shared-file rule, "Freeze-table strategy", A1, A3, A6, R2-1, R2-8 and R2-9 where they
  differ. The earlier text stays as the record.
  - **Why.** spec-kitty checks `owned_files` per file. Two WPs with no dependency path between them may
    not own the same file (`validate_no_overlap`), and any two WPs owning the same file, even in
    sequence, are put in one lane (`compute_lanes` rule 1). Section ownership of `surfaces.md`,
    `contract-tests.md` and `README.md` gave 58 overlap errors and one serial lane for WP01 to WP10
    and WP14. Registry row 130 says to keep independent lanes off the same file.
  - **One owner per file, for the whole mission.** No file is handed from a wave-1 WP to a wave-2 WP.
    - **WP14 only:** slice-1 `surfaces.md`, `contract-tests.md`, `README.md`, and the new `freeze.md`,
      plus `internal/contracttest/gates/**`, `docs/design/data-model.md` and `docs/design/slice-plan.md`.
    - **WP01 only:** `catalogue.json`, `schemas/{vector,envelope,common}.schema.json`,
      `schemas/local/{wake-config,client-config}.schema.json` (the whole file),
      `schemas/http/message.send.request.schema.json`, `schemas/http/session.remove.request.schema.json`,
      `vectors/fixtures/{root,project,team,team_cli}.json` and `internal/schemacheck/**`.
    - **WP02 only:** `docs/design/slice-4-contracts/**`; the slice-1 files that move whole (`seat.json`,
      `seat-ready.json`, `store-seat.json`, `handover.json`, `fixtures/seated.json`, and the 14 HTTP and
      5 CLI seat and handover schemas), which it deletes from slice 1.
    - **Files that keep some vectors** belong to their wave-2 owner, who removes or rewrites the moved
      vectors there. `cli-start.json` (16 moved, 5 rewritten) is WP03's; `store.json` (`st-c2` and `st-i`
      removed, `st-c1` rewritten) is WP10's; `work.json` (`work-reconcile-destination`) is WP08's;
      `join.json` (`join-launch-wrong-principal` removed) is WP06's. WP02 copies those vectors into the
      slice-4 package from the base tree and never edits these files.
    - Every other schema and vector file goes to the WP whose family it is, as listed in each WP's
      `owned_files`. The probe checked that each existing file in the package has exactly one owner.
  - **Fragments.** A WP that needs a change in a WP14-owned file writes it as a fragment, named
    `docs/design/slice-1-contracts/fragments/WPnn-<topic>.md` (or `.json`). Each WP owns only its own
    `fragments/WPnn-*` files. A fragment's header names the target file, the section heading (or the CLI
    table row), and the mode: `replace`, `add-after "<heading>"` or `remove`. The body is the complete
    new text. A later WP that targets a section an earlier WP's fragment also targets says it builds on
    that fragment, and WP14 applies fragments in dependency order. Freeze rows, known-red entries and
    change requests go in `fragments/WPnn-freeze.md`, in the formats in data-model.md. That file
    replaces `freeze/WPnn.md`, and no `freeze/` skeleton or template file is created. Fragments never go
    under `kitty-specs/`.
  - **WP14 splices.** It applies every section fragment and change request, records each change request
    as applied or rejected in `freeze.md`, merges the freeze rows, and then deletes `fragments/`. Two
    WP14 edits fall outside its `owned_files` and are recorded out-of-map edits, each with a one-line
    rationale in the commit message: deleting `fragments/`, and applying an unforeseen change request
    to a file another WP owns. The commit guard runs in `warn` mode, and a WP14 gate test checks that
    `fragments/` is gone.
  - **Pre-decided by WP01, so that no wave-2 WP edits a WP01 file.** These are in addition to the list
    under "Shared-file rule", A8, R2-4 and R2-6:
    - **R-02 (replaces R2-1's wave-3 step).** `message.send.request` gets the members `session` (a
      `session_id`) and `project` (a `slug`), and both are required. Each wave-2 owner adds them to every
      schema-labelled send in its own files: `cli-start.json`/`cli-attach.json` (WP03), `http-common.json`
      (WP09), `messaging.json` (WP07), `work.json` (WP08), and `lease-expiry.json` and `store.json` (WP10).
    - **R-30.** `session.remove.request` requires `expected_effects_sha256` when `dry_run` is false. Each
      owner adds the digest to its non-dry-run removals: `cli.json` and `session.json` (WP05),
      `messaging.json` (WP07), `work.json` (WP08) and `store.json` (WP10).
    - **`refusal_data`.** It gets `minimum` (FR-007), `intent` (OI-29), and the reasons `duplicate_item`
      and `content_type` (A8).
    - **R-36.** `delivery_detail` becomes a `oneOf` of the full detail (for a party) and a
      receipt-metadata-only view with no `evidence` or `notes` (for a nonparty).
    - **R-11.** `evidence` admits `recovered_result` for a delivery finished as `failed`, carrying the
      destination failure receipt.
    - **A3.** `lease_not_held`, `operator_stopped` and `channel_not_ready` are removed from
      `catalogue.json` and `envelope.schema.json`. Slice 1 keeps no vector for them. A wave-2 owner
      removes any of the three from its own files.
    - **Fixtures.** The `root` fixture's `install configure` stays account-only and mints no
      conversation reference (round-2 note).
  - **Runner files.** `cmd/contract-test/main.go` (WP11) dispatches subcommands through a registry, and
    each subcommand registers itself from its own file. WP11 owns `main.go`, `main_test.go`, `validate.go`
    and `validate_test.go`. WP13 owns `run.go` and `run_test.go`. WP11 owns `.github/workflows/ci.yml` (the
    validate steps). WP13 adds its all-pending `run` check as its own workflow,
    `.github/workflows/contract-test-run.yml`, which replaces R2-9's edit to `ci.yml`.
  - **Per-file acceptance (`--files`).** WP11 adds `contract-test validate --files <path>[,<path>...]`. It
    runs the same load and checks 1 to 6 and 8, but reports and exits on findings only for the named
    package-relative files. The whole-package checks (check 7 coverage and the index check) are skipped
    under `--files`. A wave-2 WP's acceptance is:
    - `validate --files` on its own vector and schema files reports no error;
    - `go test ./internal/schemacheck/...` passes;
    - hygiene passes;
    - every target section that its fragments name exists in the target file.

    The index, coverage, cross-reference and scope checks, and a zero-error `validate` of the whole
    package, are WP14 gates.
  - **Probe (spec-kitty build 7d4680135).** `validate_no_overlap` reports 0 errors, and
    `find_overlap_pairs` reports 0 pairs. `compute_lanes` with lanes topology gives 14 lanes in 3
    parallel groups:
    - group 0: WP01, WP02, WP11, WP12 (width 4);
    - group 1: WP03 to WP10 and WP13 (width 9);
    - group 2: WP14.
- **A15, 2026-11-28: narrow-check fixes routed to the owning WPs under A14.** Codex `gpt-6.2-astra` at
  reasoning effort `max` ran a narrow check of R2-1 to R2-9 and found 3 blockers and 3 notes. Under
  the lead's ruling these do not reopen the plan. Each fix goes into the prompt of the WP that owns the
  file under A14, as an acceptance criterion labelled "Narrow-check fix (R2-n, 2026-11-28)".
  - **R2-1 (blocker).** A14 has already spread the migration across the file owners, so WP14 only
    gates it.
    - Every owner of a `message.send` request inspects every retained send in its own files, unlabelled
      negatives included, and supplies the expected session and project (WP03, WP07, WP08, WP09, WP10).
    - `hc-unknown-kind` and `hc-missing-member` are in `http-common.json`, so WP09 is the new owner
      (formerly WP14). They assert `/kind` with `format` and `/body` with `missing`, respectively.
    - Successful non-dry-run removals are bound to their preview digest. WP01 owns the schema rule
      (required only when `dry_run` is false); WP05, WP07, WP08 and WP10 do the bindings in their own
      files.
    - WP07 keeps the send rule and WP05 the removal rule.
    - WP14's gate checks the whole package.
  - **R2-4 (blocker).**
    - WP01 (the contract text, in its README fragment) and WP12 (the implementation): `argv:<variable>`
      expands in place of exactly one array element and keeps the arguments after it. The documented
      join grammar is validated, and the configured binary is called directly.
    - WP06: the vector expands `/cli/argv/0` in `["<choice>", "--json"]` and asserts the join envelope.
  - **R2-6 (blocker).**
    - WP01: CLI steps get an optional vector-local `label`, and `stderr_assert.step` must name exactly
      one unique earlier CLI step.
    - WP05: label the original lost send, check its stderr for `lostatt.retry_key` after `read_attempt`,
      and check the supplied root path separately on the unkeyed read.
    - WP13: capture stderr by label and fail on an unresolved reference. Prove both pass and fail with a
      relay-free Go CLI double. Report the step label without printing the key or the captured stderr.
  - **Notes.**
    - R2-2 (WP13): the synopsis shows the target group as optional. User Story 4's "a server URL and a
      CLI binary" reads as "or", per FR-013. The spec text is unchanged; this line records the reading.
    - R2-5 (WP06): the `session.join.request` project/role pairing rule applies only to launch-free
      joins, so FR-018's precedence also holds for partial scope.
    - R2-8 (WP01): WP01 owns the pre-decided README Timing edit, as part of its README fragment. That
      covers OI-19 and the A6/R2-3 deadline floor, replacing A6's change request from WP10. WP10 writes
      no README fragment.
