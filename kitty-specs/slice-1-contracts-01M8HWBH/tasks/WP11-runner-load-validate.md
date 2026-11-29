---
work_package_id: WP11
title: 'Runner: load and validate'
dependencies: []
requirement_refs:
- FR-011
- FR-012
- FR-015
- NFR-004
- NFR-005
- SC-003
planning_base_branch: feat/slice-1-contracts
merge_target_branch: feat/slice-1-contracts
branch_strategy: Planning artifacts for this mission were generated on feat/slice-1-contracts. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/slice-1-contracts unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-slice-1-contracts-01M8HWBH
base_commit: 78b30cb16edeeb6d1a8e313a027421b2eb6f4527
created_at: '2026-11-28T21:44:25.540230+00:00'
subtasks:
- T058
- T059
- T060
- T061
- T062
- T063
- T064
history:
- at: '2026-11-28T20:43:01Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: internal/contracttest/
create_intent:
- cmd/contract-test/main.go
- cmd/contract-test/main_test.go
- cmd/contract-test/validate.go
- cmd/contract-test/validate_test.go
execution_mode: code_change
model: ''
owned_files:
- internal/contracttest/model/**
- internal/contracttest/load/**
- internal/contracttest/validate/**
- cmd/contract-test/main.go
- cmd/contract-test/main_test.go
- cmd/contract-test/validate.go
- cmd/contract-test/validate_test.go
- .github/workflows/ci.yml
role: implementer
tags: []
tracker_refs: []
---

# Work Package Prompt: WP11 - Runner: load and validate

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile specified in the frontmatter, and behave according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `codex`

If no profile is specified, run `spec-kitty agent profile list` and select the best match for this work package's `task_type` and `authoritative_surface`.

---

## Objective

Build the offline half of the Go contract-test runner: a package model, a loader, and a validator that
implements the package README's eight checks plus the index check, exposed as
`go run ./cmd/contract-test validate [--deferred] [--files p1,p2] <pkg>`, with Go negative controls and
CI steps for both contract packages. No network, no new modules, no server code.

## Context

This mission freezes `docs/design/slice-1-contracts/` and moves the headless-launch surface to a new,
deferred package `docs/design/slice-4-contracts/`. The validator that the package README
("Offline validation") currently names is a Python script that lives outside this repository. FR-011
replaces it with a Go runner in this repository, because `docs/design/` here is the single source of
truth (fork F11, C-003).

**Wave and dependants.** WP11 is wave 1 (lane group 0, in parallel with WP01, WP02 and WP12). Nothing in
wave 1 can use your runner. Every wave-2 contract WP (WP03 to WP10) uses your `validate --files` as its
acceptance check, and WP13 (executor) builds on your `model` and `load` packages and registers a `run`
subcommand from its own `cmd/contract-test/run.go`. WP14 runs a zero-error whole-package `validate` and
adds gates in `internal/contracttest/gates`. Design your exported API for those consumers: a stable
`load.Load(dir) (*model.Package, []model.Finding)` style entry point, an exported subcommand registry,
and a `validate.Run(pkg, opts) model.ValidateReport` style entry point. Exact names are yours.

**The tree you validate is in motion.** WP01 (shared schemas), WP02 (slice-4 move) and WP12 run at the
same time and are not merged into your base. After wave 1 the slice-1 tree is known-red: for example
`vectors/cli-start.json` references seat schemas WP02 moves away and uses `on_launch`, which WP01
removes from `vector.schema.json`. So your real-package test must load slice 1 and assert counts > 0
**without** asserting zero errors. Zero errors is WP14's gate.

### Rulings and amendments that apply (copied from plan.md)

- **F1.** The slice-4 package is validated in CI as deferred: warnings, never a failure.
- **F11.** `docs/design/` in this repository is the single source of truth.
- **Research R2 (regex dialect).** Package patterns must be valid in both ECMA-262 and RE2. The Go
  validator compiles them with Go `regexp` through the library's default engine and reports any compile
  failure as an error. Do not install a custom regexp engine and do not special-case any pattern (the
  `compilePattern` shim in `internal/schemacheck` is being deleted by WP01 under FR-014).
- **Research R3 (no retrieval).** Build a loader map from every `*.schema.json` under the package's
  `schemas/`, keyed by `$id`. Any URL not in the map is an error, so a remote `$ref` fails with
  "no local schema". The 2020-12 metaschema is the copy bundled with
  `github.com/santhosh-tekuri/jsonschema/v6`, so no fetch is needed (NFR-004: zero network requests).
- **Research R4 (the eight checks; the README is the specification).**
  1. Each schema validates against the 2020-12 metaschema.
  2. Every `$ref` resolves inside the local registry.
  3. Every vector and fixture file validates against `vector.schema.json`.
  4. Every request instance, expected envelope and stored record validates against the schema it names.
  5. A record marked `schema_valid: false` fails its schema.
  6. Every code is consistent with `catalogue.json`: status, message, next-step text, HTTP status and
     exit code.
  7. The coverage rules hold (README "Coverage rules").
  8. Every variable is defined before use: by `bind`, `on_launch`/`read_file`/`set_time` `into`,
     fixture variables, or `read_attempt`.

  Plus the index check: every vector id appears in exactly one `contract-tests.md` table row, and every
  row names an existing id. When the README and the old tool disagree, the README wins. Record each
  such difference in a doc comment in `internal/contracttest/validate/doc.go` (WP11 owns no fragment;
  lanes never write under `kitty-specs/`).
- **Research R9 (deferred).** `validate --deferred` runs every check, prints each error prefixed
  `warning:`, prints the counts, and exits 0.
- **A7 (the Go model follows the wire format).** `catalogue.codes` is an array and is indexed after
  decoding. Vector steps carry the extra members the schema allows (`request_schema`, `note`, and so
  on). The loader decodes into types derived from `vector.schema.json` and does not reject unknown
  members on its own; the schema check is the authority. The index check reads only tables whose first
  column header is `Vector`, so the Fixtures table is not read as vectors. Check 2 walks every `$ref` in
  every schema, including unused `$defs`, and resolves each target and fragment; its negative control is
  a broken `$ref` inside an unused definition. WP11 tests against the real package as well as
  `testdata/`.
- **R2-4 (data model correction).** The catalogue's `http` is `[]int` or null, and a step's `http` is
  always an object. (WP01 also adds the typed substitution `argv:<variable>`; WP12 implements it. Your
  check 8 must recognise it as a variable reference.)
- **A8 (WP01 schema additions you must tolerate).** `omit_content_type: true` on an HTTP step; the typed
  substitution `unix_ms:<variable>`; refusal reasons `duplicate_item` and `content_type`.
- **R2-6 and A15 (WP01 additions you must tolerate).** A harness action `stderr_assert` (`step`: the
  label of an earlier CLI step, `not_contains_vars`), and an optional vector-local `label` on CLI steps.
  `stderr_assert.not_contains_vars` names variables, so check 8 covers it.
- **R2-9 and A14 (runner files and CI).** The CI `contract-test run` all-pending step belongs to WP13,
  in its own workflow `.github/workflows/contract-test-run.yml`. WP11 keeps only the `validate` steps in
  `ci.yml`. A13's "WP11 adds `contract-test run` to CI" is superseded: do not add it.
- **A14 (file-level ownership, `--files`).** `cmd/contract-test/main.go` (WP11) dispatches subcommands
  through a registry, and each subcommand registers itself from its own file. WP11 owns `main.go`,
  `main_test.go`, `validate.go` and `validate_test.go`; WP13 owns `run.go` and `run_test.go`. WP11 adds
  `contract-test validate --files <path>[,<path>...]`: it runs the same load and checks 1 to 6 and 8,
  but reports and exits on findings only for the named package-relative files. Check 7 (coverage) and
  the index check are skipped under `--files`. Wave-2 acceptance is `validate --files` on the WP's own
  files; the index, coverage and zero-error checks are WP14 gates.

### Repository facts you build on (verified)

- `go.mod`: module `github.com/kentonium3/agent-bus`, `go 1.27.4`, requires
  `github.com/santhosh-tekuri/jsonschema/v6 v6.0.3` (the only allowed third-party module, NFR-005).
- `internal/schemacheck/check.go` already shows the library pattern: a `map[string]any` loader whose
  `Load` returns `no local schema for %q` for unknown URLs, `jsonschema.NewCompiler()`,
  `DefaultDraft(jsonschema.Draft2020)`, `UseLoader(...)`, and `jsonschema.UnmarshalJSON` for decoding
  (keeps numbers exact). Copy ideas, never import it (WP01 owns and edits it). Its test finds the module
  root by walking up to `go.mod`; reuse that approach for your real-package test.
- Every slice-1 schema (144 files today) has `$schema` `https://json-schema.org/draft/2020-12/schema`
  and a URN `$id` such as `urn:agent-bus:contract:vector:1`, `urn:agent-bus:contract:common:1`,
  `urn:agent-bus:contract:op.message.ack.response:1`, `urn:agent-bus:contract:cli.message.ack.response:1`,
  `urn:agent-bus:contract:store.storage.retry_keys:1`. `$ref`s use those URNs with JSON-pointer
  fragments, e.g. `urn:agent-bus:contract:common:1#/$defs/time`; `vector.schema.json` uses local
  `#/$defs/expect_fields`.
- Store family schemas: `schemas/store/<bucket>-<family>.schema.json` with `$id`
  `urn:agent-bus:contract:store.<bucket>.<family>:1`. Use the `$id`, not the file name, to map a
  `store_write` `bucket`/`family` to its schema.
- `catalogue.json` top level: `schema_version`, `title`, `source`, `codes` (40 entries, array), and
  `warnings` (array of `{code, message}`). A code entry: `code`, `status`, `exit`, `http` (e.g.
  `[200, 201]` or `null`), `retry`, `message`, `next_step` (string or null), `owner`.
- Envelope (`urn:agent-bus:contract:envelope:1`) requires `schema_version`, `operation`, `status`,
  `code`, `message`, `data`, `next_step` (object with `text` and `command`, or null), `warnings`,
  `exclusions`.
- Operation response schemas list their codes at `allOf[*].properties.code.enum` and their operation at
  `allOf[*].properties.operation.const`.
- Suite file top level: `schema_version`, `suite`, `title`, `surface` (`http|cli|store|rehearsal`),
  `setup`, `vectors`. Fixture file: `schema_version`, `fixture`, `title`, `extends`, `steps` (there is
  no `vars` member; "fixture variables" are the variables bound by the fixture chain's steps).
- Step kinds (`vector.schema.json` `$defs`): `http_step` (`http` object, optional `request_schema`,
  `subst`, `note`, `expect` with `status`), `cli_step` (`cli` object, `expect` one of: expect fields +
  `exit` in `[0,2,3]`, `{killed, stderr_not_contains}`, `{exit: 1, stdout_closed: true}`),
  `harness_step` (`harness.action` enum, `harness.args` object), `store_step`, `store_write_step`
  (`bucket`, `family`, `key`, `record` or `raw_text`, optional `schema_valid`). `expect_fields`:
  `schema`, `body`, `ignore`, `bind`, `vars`, `templates`, `differs`, and more.
- Slice 1 today: 23 suite files with 214 vectors, 5 fixtures (`root`, `project`, `team`, `team_cli`,
  `seated`). After WP02, `seat*.json`, `store-seat.json`, `handover.json` and `seated` leave slice 1.
- `contract-tests.md` has 22 tables headed `| Vector | ... |` (ids in backticks in column 1) and one
  `| Fixture | Extends | Establishes |` table that the index check must ignore.
- `.github/workflows/ci.yml` has one `test` job on a 3-OS matrix (`ubuntu-latest`, `macos-latest`,
  `windows-latest`) running `go vet ./...`, `go test ./...` and a Linux-only hygiene step.

## Owned files

- `internal/contracttest/model/**`
- `internal/contracttest/load/**`
- `internal/contracttest/validate/**`
- `cmd/contract-test/main.go`, `cmd/contract-test/main_test.go`
- `cmd/contract-test/validate.go`, `cmd/contract-test/validate_test.go`
- `.github/workflows/ci.yml`

Edit only these files. A change anywhere else goes as a change request in your `fragments/WP11-freeze.md`.
(WP11 has no fragment in its `owned_files`, so in practice: do not edit anything else; describe any
needed outside change in your PR/commit message and in `validate/doc.go`, and tell the reviewer.)

Read but never edit: `docs/design/slice-1-contracts/**` (README.md "The harness", "Variables",
"Vector files", "Running a step", "Matching an expectation", "Harness actions", "Offline validation",
"Coverage rules"; `catalogue.json`; `schemas/**`; `vectors/**`; `contract-tests.md`),
`docs/design/slice-4-contracts/**` (may not exist on your base), `internal/schemacheck/**`, `go.mod`,
`go.sum`, `cmd/hygiene/**`. Never write under `kitty-specs/`. Do not create `cmd/contract-test/run.go`
(WP13) or `internal/contracttest/match/**` (WP12) or `internal/contracttest/gates/**` (WP14).

## Ids closed by this WP

WP11 owns no freeze id; it delivers requirements only.

| Id | Status | Disposition | Location to record |
|---|---|---|---|
| (none) | - | WP11 closes no R- or OI- id | - |

FRs delivered: **FR-011** (`validate`, eight checks plus index, counts, exit codes, `--deferred`),
**FR-012** (negative controls in Go), **FR-015** (the CI half: `validate` on both packages; the README
text half is WP01's), **NFR-004** (offline, under 30 s on slice 1), **NFR-005** (no new modules).

## Branch Strategy

- Planning base branch: `feat/slice-1-contracts`. Merge target: `feat/slice-1-contracts`.
- Execution worktrees are allocated per computed lane from `lanes.json`; never pick a base branch by hand.
- Implementation command:
  `spec-kitty agent action implement WP11 --agent <name> --mission slice-1-contracts-01M8HWBH`

### Subtask T058: `internal/contracttest/model` types

**Purpose.** Go types for a loaded package that follow the wire format (A7, R2-4), shared by `load`,
`validate` and WP13's executor.

**Steps.**
1. Create `internal/contracttest/model/model.go` with a package doc comment. Types (names may vary,
   fields must not lose information):
   - `Package{Root string; Catalogue *Catalogue; Schemas map[string]*Schema /* by $id */; Fixtures
     map[string]*Fixture; Suites []*Suite; Index map[string][]IndexRow; Files []string /* package-relative,
     slash-separated */}`.
   - `Schema{ID, File string; Doc any /* jsonschema.UnmarshalJSON result */}`.
   - `Catalogue{SchemaVersion int; Title, Source string; Codes []CodeEntry; Warnings []WarningEntry;
     byCode map[string]int}` with a method `Code(name string) (CodeEntry, bool)` built after decoding.
     `CodeEntry{Code, Status string; Exit int; HTTP []int /* nil when JSON null */; Retry bool;
     Message string; NextStep *string; Owner string}`. `WarningEntry{Code, Message string}`.
   - `Fixture{File, Name string; Extends *string; Steps []Step}`.
   - `Suite{File, Suite, Title, Surface, Setup string; Vectors []Vector}`.
   - `Vector{ID, Title string; Cites []string; Setup *string; CI *bool; Note string; Steps []Step;
     Pointer string /* e.g. /vectors/3 */}`.
   - `Step{Kind string /* http|cli|harness|store|store_write */; HTTP *HTTPStep; CLI *CLIStep;
     Harness *HarnessStep; Store *StoreStep; StoreWrite *StoreWriteStep; RequestSchema string;
     Subst map[string]string; Note string; Expect *Expect; Raw json.RawMessage; Pointer string}`.
     `Raw` keeps the whole step so members the model does not name (for example `label`,
     `omit_content_type`, anything WP01 adds) are never lost.
   - `HTTPStep` is always an object: `Actor, Method, Path string; Auth json.RawMessage;
     IdempotencyKey *string; Headers map[string]string; Query map[string]json.RawMessage;
     Body json.RawMessage; BodyText *string; PadToBytes *int`.
   - `CLIStep{Actor string; Argv []string; StdinText *string; StdinHold, StdoutClosed bool;
     Env map[string]string; Signal json.RawMessage; Label string}`.
   - `HarnessStep{Action string; Args json.RawMessage}` plus a helper to decode `Args` to `map[string]any`.
   - `Expect{Status, Exit *int; Headers map[string]string; Body json.RawMessage; Schema string;
     Bind, Vars, Templates, Differs map[string]string; Ignore []string; StderrNotContains []string;
     ElapsedMinSeconds *float64; Killed, StdoutClosed bool}` and store-step fields (`Bucket`, `Family`,
     `Where`, `KeyParts`, `Count`, `Records []StoreRecord{Schema string; Body json.RawMessage;
     Bind map[string]string; Ignore []string}`).
   - `IndexRow{File string; Line int; Section string; VectorID string}`.
   - Results: `Finding{File, Pointer, Check, Message string}` (`Check` is `"1"`..`"8"` or `"index"`
     or `"load"`), `ValidateReport{Schemas, Files, Vectors, Steps, Instances int; Errors []Finding;
     Deferred bool}`.
2. Decode with `encoding/json` into these types **without** `DisallowUnknownFields`. Use
   `json.RawMessage` wherever the schema allows any JSON (`body`, `query` values, `auth`, `args`) so
   integers stay exact for WP12/WP13. A custom `UnmarshalJSON` on `Step` sets `Kind` from whichever of
   `http`, `cli`, `harness`, `store`, `store_write` is present; zero or several present is a decode
   error (the schema check reports the same thing authoritatively; the decoder must not panic).
3. Keep secrets out of `String()`/`%v` output: do not add methods that format variable values.

**Files.** `internal/contracttest/model/model.go`, `internal/contracttest/model/model_test.go`.

**Validation.** Unit tests: a catalogue with `"http": null` decodes to `nil` and `[200, 201]` to two
ints; `Code("ok")` finds the entry; a step with an unknown member `label` decodes and keeps it in `Raw`;
a step with two kinds returns an error; `"exit": 2` survives as int.

### Subtask T059: `internal/contracttest/load`

**Purpose.** Read one package directory into a `model.Package` with no network access (R3, NFR-004).

**Steps.**
1. `Load(dir string) (*model.Package, []model.Finding)`. Never stop at the first problem: collect
   findings with `Check: "load"` and a package-relative, slash-separated `File` (`filepath.ToSlash`,
   for Windows).
2. Walk `schemas/` for `*.schema.json` (regular files only; anything else is a finding). Decode with
   `jsonschema.UnmarshalJSON`. Require a string `$id`; a missing or duplicate `$id` is a finding naming
   both files. Key `Schemas` by `$id` with any fragment removed.
3. Read `catalogue.json` into `model.Catalogue` and build the by-code index; a duplicate code is a
   finding.
4. Walk `vectors/fixtures/*.json` as fixtures (keyed by `fixture`) and every other `vectors/*.json` as a
   suite. A file whose top level has neither `suite` nor `fixture` is a finding. A duplicate fixture
   name or a duplicate suite name is a finding.
5. Resolve fixture chains through `extends`; an unknown name or a cycle is a finding.
6. Parse `contract-tests.md` into `Index`: scan Markdown tables; a table counts only when its header
   row's **first cell, trimmed, equals `Vector`** (A7). For every body row, take the first cell, strip
   surrounding backticks and spaces, record `IndexRow{File: "contract-tests.md", Line, Section: nearest
   preceding "## " heading, VectorID}`. Skip the separator row. The `| Fixture | Extends | Establishes |`
   table is ignored.
7. Record `Files` (every package-relative path read) so `--files` can verify names.
8. Expose `FindModuleRoot(start string) (string, error)` (walk up to `go.mod`) for tests and gates.
9. Provide a compiler constructor used by `validate`: a `map[string]any` loader keyed by every schema's
   `$id`, whose `Load(url)` returns the document or `fmt.Errorf("no local schema for %q", url)`.
   Never register an HTTP or file loader. The metaschema comes from the library's bundled copy.

**Files.** `internal/contracttest/load/load.go`, `load/index.go`, `load/load_test.go`, and
`load/testdata/**` (a minimal package).

**Validation.** Tests over `load/testdata/minimal/` (two schemas, one fixture chain, one suite, a
`contract-tests.md` with a `Vector` table and a `Fixture` table): counts match; the Fixture table rows are
not in `Index`; a fixture cycle and a duplicate `$id` each give one finding. Also a test that loads
`docs/design/slice-1-contracts` from the module root and asserts schemas, suites, fixtures and index rows
are each > 0.

### Subtask T060: `internal/contracttest/validate` checks 1 to 4

**Purpose.** The schema-level checks (research R4 1-4, R2, R3, A7).

**Steps.**
1. `validate.Run(pkg *model.Package, opts Options) model.ValidateReport`, `Options{Files []string;
   Deferred bool}`. Each check is its own function returning `[]model.Finding`; `Run` concatenates them
   in check order and sorts by `File`, then `Pointer`, for deterministic output.
2. **Check 1, metaschema.** Compile every schema through one `jsonschema.NewCompiler()` with
   `DefaultDraft(jsonschema.Draft2020)`, the local loader from T059, and **no** `UseRegexpEngine` call
   (the default engine is Go `regexp`; an RE2 compile failure, e.g. a counted repeat over 1000, is an
   error, R2). Also validate each schema document against the bundled 2020-12 metaschema so that a
   malformed keyword (e.g. `"type": "not-a-type"`) is a check-1 finding.
3. **Check 2, every `$ref`.** Walk every schema document recursively, including `$defs` nobody
   references (A7). For each `$ref`: resolve it against the enclosing `$id` (`net/url` `Parse`
   relative to the base for `#/...` refs); the document part must be a key in the loader map (else
   `no local schema for "<url>"`, which also covers remote `https://` refs); the fragment, if any, must
   be a JSON pointer that resolves inside that document (else `unresolved $ref "<ref>": no target at
   <pointer>`). Pointer is the JSON pointer of the `$ref` member in its file (e.g.
   `/$defs/unused/$ref`).
4. **Check 3, vector files.** Validate every suite and fixture document (raw JSON, not the decoded model)
   against `urn:agent-bus:contract:vector:1`. Report each leaf error with the instance location as
   `Pointer`. If that schema is absent, one finding and skip.
5. **Check 4, instances.** For each step, using the raw step JSON:
   - `request_schema` present on an HTTP step with a `body`: validate `http.body` against it;
   - `expect.schema` with `expect.body`: validate `expect.body` against it;
   - `store` step: validate each `records[i].body` against `records[i].schema`;
   - `store_write` with `record`: validate against the family schema
     `urn:agent-bus:contract:store.<bucket>.<family>:1` unless `schema_valid` is `false` (check 5
     handles that case);
   - nested steps inside harness `args.steps` (`background`, `schedule`, `on_launch`) get the same
     treatment, with pointers into `args/steps/<n>`.
   A named schema that is not in the package is a finding. Count every instance validated in
   `ValidateReport.Instances`. Validate placeholders as written: the README guarantees placeholders are
   schema-valid, so do not substitute.
6. Count `Schemas`, `Files` (schema + vector + fixture files), `Vectors`, `Steps` (including nested
   steps and fixture steps) and `Instances`.

**Files.** `internal/contracttest/validate/validate.go`, `validate/schema.go`, `validate/doc.go`.

**Validation.** Unit tests per check over small `testdata/` packages (see T062). The default engine
claim is tested by a schema with `"pattern": "^a{0,1001}$"`, which must give a check-1 finding.

### Subtask T061: checks 5 to 8 and the index check

**Purpose.** The semantic checks.

**Steps.**
1. **Check 5.** Every `store_write` with `schema_valid: false` must **fail** its family schema; a
   record that passes is a finding `record marked schema_valid:false passes <schema id>`. Real example:
   `vectors/store-reopen.json` vector `st-corrupt` writes `governance/projects` with `example_extra`.
2. **Check 6, catalogue consistency.** For each expected envelope (an `expect.body` object holding a
   string `code`): the code must be in `catalogue.codes`; `body.status` equals the entry's `status`;
   `body.message` equals `message`; `body.next_step.text` equals `next_step` (when `next_step` is null
   in the catalogue, `body.next_step` must be null); on an HTTP step `expect.status` is in `http`
   (an entry whose `http` is null may not appear on an HTTP step); on a CLI step `expect.exit` equals
   `exit`. Do the same for each item of `body.warnings` that carries a `code` (against
   `catalogue.warnings` `message`). Skip a field whose expected value is a placeholder governed by that
   step's `ignore`/`vars`/`templates` pointer. Message text: `code "<c>": status "<x>" != catalogue "<y>"`.
3. **Check 7, coverage (README "Coverage rules").** Skipped when `opts.Files` is non-empty.
   - Every catalogue code appears as an expected `body.code` in at least one vector or fixture step.
   - For every operation response schema (`allOf[*].properties.operation.const` plus
     `allOf[*].properties.code.enum`), every listed code has a vector step whose expected body has that
     `operation` and `code`, except the shared-layer codes `request_invalid`, `request_too_large`,
     `version_unsupported`, `method_not_allowed`, `unauthenticated`, `forbidden`, `internal_error`,
     `retry_key_reused`, `session_expired`, `not_member`, which need one vector anywhere.
   - For a CLI response schema (`urn:agent-bus:contract:cli.*`), a code also listed by the matching
     HTTP operation schema (`op.<operation>`) is covered by its HTTP vector; the remaining client-side
     codes need one CLI vector each, anywhere.
   - `internal_error` is satisfied by a CLI vector whose expected body carries it.
   Name the operation, code and schema `$id` in each finding.
4. **Check 8, variables defined before use.** Walk the fixture chain (base first) then the vector's
   steps in order, nested `background`/`schedule`/`on_launch` steps in place. Defined set starts with
   the README's harness-provided names (`root`, `server.listen`, `other.listen`, `relay.connect`,
   `missing.root`, `loose.root`, `closed.addr`, `workspace.dir`, `provider.program`, `worker.keyfile`,
   `worker.keyfile2`, `worker4.regfile`). Always-defined by pattern: secrets (names ending in `bearer`
   or `proof`, optionally followed by digits) and minted names starting with `o.`. Definitions: every
   `expect.bind` and `expect.differs` value and store `records[].bind` (defined after the step); harness
   `into` on `read_file`, `set_time`, `proxy_start`; `read_attempt` defines `<into>` and
   `<into>.retry_key`; `on_launch` defines `<into>`, `<into>.conv`, `<into>.intent`, `<into>.digest`,
   `<into>.nonce` (keep this: the slice-4 package still uses `on_launch` even after WP01 removes it from
   slice 1); `fake_provider` with `into` (WP01's argument shape) defines the same four
   `<into>.conv`, `<into>.intent`, `<into>.digest`, `<into>.nonce` (pre-applies WP03's CR-WP03-3,
   orchestrator note 2026-11-28); `provider_handover` `into` defines `<into>` and `<into>.receipt`.
   Uses: `subst` values (plain name, `sha256:<name>`, `unix_ms:<name>`, `argv:<name>`,
   `template:<text>` with each `{name}`), `expect.vars`, `expect.templates` `{name}`s, `http.auth.bearer`,
   and `not_contains_vars` on `server_log_assert` and `stderr_assert`. A use before definition is
   `variable "<name>" used before it is defined` at the step pointer. Never print a variable's value.
5. **Index check.** Skipped when `opts.Files` is non-empty. Every vector id in every suite has exactly
   one `IndexRow` (missing: `vector "<id>" has no row in contract-tests.md`; repeated:
   `vector "<id>" has 2 rows in contract-tests.md (lines a, b)`); every row names an existing id
   (`contract-tests.md row names unknown vector "<id>"`). A vector id repeated across suites is a
   finding `duplicate vector id "<id>"` (report this in check 3's slot or as `index`; it must run under
   `--files` too, for the named files).
6. In `doc.go`, document each place where you followed the README over the old tool's observable
   behaviour, or where the README was silent and you chose (e.g. check-8 implicit variables such as
   `write_cli_state` reading `<actor>.base`, which are not checked).

**Files.** `internal/contracttest/validate/semantic.go`, `validate/coverage.go`, `validate/vars.go`,
`validate/index.go`, `validate/doc.go`.

**Validation.** Each rule has a passing and a failing testdata case (T062). Run against the real tree and
inspect the findings by hand: they should be explainable by the known-red wave boundary (moved schemas,
`on_launch`, removed codes), not by runner bugs. Note any finding you believe is a real package defect
in your PR text for WP14.

### Subtask T062: negative controls (FR-012) and the real-package test

**Purpose.** Prove every check can fail, with its message (FR-012, A7).

**Steps.**
1. Build one minimal **valid** package under `internal/contracttest/validate/testdata/base/` (a vector
   schema small enough to read, a common schema, one response schema with an operation and two codes, a
   catalogue, one fixture, one suite with two vectors, a `contract-tests.md` with a `Vector` table and a
   `Fixture` table). A test asserts it validates with zero findings.
2. Each negative control is a copy-and-mutate in a table-driven test (mutate in `t.TempDir()` from
   `base`, or keep a small `testdata/neg-<name>/` overlay). Each asserts the exact check and a message
   substring:
   - unresolved `$ref` (unknown URN) -> check 2, `no local schema`;
   - remote `$ref` (`https://example.invalid/schema`) -> check 2, `no local schema`;
   - broken `$ref` inside an **unused** `$defs` entry (valid URN, bad pointer) -> check 2,
     `unresolved $ref`;
   - wrong status (expected envelope `status` differs from the catalogue) -> check 6, `status`;
   - variable used before definition -> check 8, `used before it is defined`;
   - duplicate vector id -> `duplicate vector id`;
   - id missing from the index -> index, `has no row`;
   - id repeated in the index -> index, `has 2 rows`;
   - also: a `schema_valid: false` record that passes (check 5), an uncovered catalogue code (check 7),
     an RE2-incompatible pattern (check 1), an index row naming an unknown id.
3. A `--files` test: with two broken files, `Options{Files: ["vectors/a.json"]}` reports only `a.json`'s
   findings, and the index/coverage controls produce nothing.
4. Real-package test: load `docs/design/slice-1-contracts` from the module root, run `Run`, assert
   `Schemas`, `Files`, `Vectors`, `Steps`, `Instances` are each > 0, and `t.Log` the error count. Do
   **not** assert zero errors (wave-1 known-red; zero errors is WP14's gate). If
   `docs/design/slice-4-contracts` exists, do the same with `Deferred: true`; skip otherwise.
5. Time the real-package run in the test and fail above 30 s (NFR-004).
6. Testdata avoids `abs_path`, file modes and signals, so the tests pass on Windows.

**Files.** `internal/contracttest/validate/validate_test.go`, `validate/testdata/**`.

**Validation.** `GOTOOLCHAIN=go1.27.4 go test ./internal/contracttest/...` passes; temporarily break a
control's expectation and watch it fail.

### Subtask T063: `cmd/contract-test` (`main.go`, `validate.go`)

**Purpose.** The CLI entry point (FR-011, R9, A14).

**Steps.**
1. `main.go`: `package main`; an exported-in-package registry
   `var commands = map[string]command{}` with `func register(name string, c command)` where
   `command{Usage string; Run func(args []string, stdout, stderr io.Writer) int}`. `main` calls
   `os.Exit(dispatch(os.Args[1:], os.Stdout, os.Stderr))`. `dispatch`: no args or an unknown
   subcommand prints a usage line listing the registered names (sorted) to stderr and returns 2.
   `main.go` must not mention `run`; WP13 adds `run.go` with `func init() { register("run", ...) }`.
2. `validate.go`: `func init() { register("validate", ...) }`. Flags via `flag.NewFlagSet("validate",
   flag.ContinueOnError)` with output discarded: `--deferred` (bool), `--files` (comma-separated
   package-relative paths, slash-separated; trim spaces; drop empty items). Exactly one positional
   argument `<pkg>`; otherwise usage error, exit 2. Flags must precede `<pkg>`.
3. Behaviour:
   - Load, then `validate.Run`. Print each finding on its own line to stdout as
     `error: <file>[<pointer>]: check <n>: <message>`; with `--deferred` the prefix is `warning:`.
   - Then print one counts line:
     `schemas=<n> files=<n> vectors=<n> steps=<n> instances=<n> errors=<n>`.
   - Exit 1 if there is any error, else 0. With `--deferred`, always exit 0 (F1, R9), including when the
     package directory does not exist (print one `warning:` line; slice 4 appears only once WP02
     merges).
   - Without `--deferred`, a missing package directory is exit 1 with an `error:` line.
   - `--files` naming a path not in the loaded package is an `error:` finding for that path (exit 1).
4. Never print variable values, file contents or the environment.

**Files.** `cmd/contract-test/main.go`, `main_test.go`, `validate.go`, `validate_test.go`.

**Validation.** `main_test.go`: unknown subcommand -> 2 with usage on stderr; no args -> 2; a
test-registered fake command is dispatched. `validate_test.go` (call the command function directly with
buffers, pointing at `internal/contracttest/validate/testdata/base`): valid -> 0 and the counts line;
a broken copy -> 1 with `error:` lines; the same with `--deferred` -> 0 with `warning:` lines;
`--files` scoping; two positional args -> 2.

### Subtask T064: `.github/workflows/ci.yml`

**Purpose.** FR-015 (CI half), F1.

**Steps.**
1. In the existing `test` job, after `go test ./...`, add two steps that run on every matrix OS:
   ```yaml
      - name: Validate slice-1 contracts
        run: go run ./cmd/contract-test validate docs/design/slice-1-contracts
      - name: Validate slice-4 contracts (deferred)
        run: go run ./cmd/contract-test validate --deferred docs/design/slice-4-contracts
   ```
2. Do not touch the hygiene step or the matrix. Do not add a `contract-test run` step (WP13 owns that in
   `.github/workflows/contract-test-run.yml`, R2-9 as replaced by A14).
3. Slice-1 validate is expected red until WP14 lands; CI runs on the mission PR after WP14. Say so in
   your commit message so no reviewer reads a red lane-level CI run as a WP11 defect.

**Files.** `.github/workflows/ci.yml`.

**Validation.** The YAML parses (keep two-space indentation consistent with the file); both commands run
locally with the expected exit codes (slice 1: whatever the known-red tree gives; slice 4 deferred: 0).

## Acceptance criteria

1. `GOTOOLCHAIN=go1.27.4 go vet ./...` passes.
2. `GOTOOLCHAIN=go1.27.4 go test ./...` passes, including every negative control in T062 and the
   real-package test (counts > 0, no zero-error assertion, under 30 s).
3. `GOTOOLCHAIN=go1.27.4 go test ./internal/schemacheck/...` passes (you did not touch it).
4. `GOTOOLCHAIN=go1.27.4 go run ./cmd/hygiene` passes (CI-equivalent; the operator may supply a private
   pattern list with `--patterns <file>`; never print or copy that file's contents).
5. `GOTOOLCHAIN=go1.27.4 go run ./cmd/contract-test validate internal/contracttest/validate/testdata/base`
   exits 0 and prints the counts line.
6. `GOTOOLCHAIN=go1.27.4 go run ./cmd/contract-test validate docs/design/slice-1-contracts` runs to
   completion, prints the counts line with every count > 0, and exits 0 or 1 (known-red allowed).
7. `GOTOOLCHAIN=go1.27.4 go run ./cmd/contract-test validate --deferred docs/design/slice-4-contracts`
   exits 0 whether or not the directory exists.
8. `GOTOOLCHAIN=go1.27.4 go run ./cmd/contract-test validate --files vectors/http-common.json docs/design/slice-1-contracts`
   reports findings only for `vectors/http-common.json` and skips coverage and the index check.
9. `GOTOOLCHAIN=go1.27.4 go run ./cmd/contract-test nosuch` exits 2.
10. `grep -n '"run"' cmd/contract-test/main.go` prints nothing.
11. `git diff --stat feat/slice-1-contracts...HEAD` lists only owned files; `go.mod` and `go.sum` are
    unchanged (NFR-005).
12. No network: grep the new code for `net/http`; it must not appear under
    `internal/contracttest/{model,load,validate}` or in `cmd/contract-test/validate.go`.
13. `.github/workflows/ci.yml` has exactly the two validate steps added and no `contract-test run`.

No "Narrow-check fix (R2-n, 2026-11-28)" item is assigned to WP11 by A15.

## Definition of Done

- All acceptance criteria hold and the work is committed on the lane branch.
- Completion evidence for each subtask is recorded with
  `spec-kitty agent tasks mark-status <Txxx> --status done` (T058 to T064).
- `validate/doc.go` lists the README-over-old-tool choices.

## Risks

- **Moving tree.** WP01 and WP02 change the schemas while you work. Build against `testdata/` for
  correctness; use the real tree only for smoke counts.
- **Coverage-rule interpretation.** README "Coverage rules" is prose; the HTTP/CLI pairing by operation
  name is an interpretation. Document it in `doc.go` so WP14 can adjust it if the frozen package
  disagrees.
- **Check-8 false positives.** Implicit variable use by `write_cli_state` and fixture-provided variables
  (`<actor>.base`, `operator.id`) are not checked; over-strict rules would block WP14's zero-error gate.
- **Library metaschema check.** Make sure compile errors from `santhosh-tekuri/jsonschema/v6` surface as
  check-1 findings, not panics; wrap and attribute them to the schema file.
- **Windows.** Paths from `filepath.WalkDir` must be normalised to `/` before they are reported or
  compared with `--files`.
- **Brief/plan facts noted while writing this prompt.** research.md R4 says to record README-vs-tool
  differences in "WP11's fragment", but WP11 owns no fragment under A14; use `validate/doc.go`.
  data-model.md lists a `Vars` field on `Fixture` and a `contract-test validate [--deferred] <pkg>`
  synopsis without `--files`; the wire format has no fixture `vars` member, and A14 adds `--files`.
  The work-package note "on_launch is removed by WP01" holds for slice 1 only; the slice-4 package keeps
  `on_launch`, so check 8 must still understand it.

## Reviewer Guidance

Per-WP gate (plan.md "Per-WP gate", adapted by A14 for a runner WP):

1. `go vet ./...` and `go test ./...` pass.
2. `contract-test validate` runs on slice 1 and reports counts; errors are allowed only where they come
   from the wave-1 known-red tree (no runner panics, no findings caused by the runner misreading a valid
   file). The whole-package zero-error check is WP14's.
3. The WP touched only its owned files (no fragment exists for WP11).
4. WP11 owns no freeze id; instead check that every FR-012 negative control exists, fails for the
   stated reason, and that the A7 controls (broken `$ref` in an unused `$def`; `Vector`-headed tables
   only) are present.
5. Hygiene passes on the changed files.

Also check: no `UseRegexpEngine` and no pattern special case; no HTTP or file loader for schemas; `main.go`
free of `run`; `--deferred` always exits 0; `--files` skips check 7 and the index check; no new modules.

## Standing rules

```
- Lean rule (C-005): a review finding blocks only if it is likely in normal use, or could lose or
  corrupt data, leak a secret or break security. At most 2 review rounds per checkpoint.
- Never print the process environment: no env, printenv, set, export -p, or os.environ dumps. To check
  one variable, test whether that single named variable is set, without printing its value.
- Public-repository hygiene (C-001): no host, machine or account names, IPs, personal paths, emails,
  session ids, secrets or token paths in any file, commit message or PR text, and do not name the
  private sibling repository. Use generic placeholders.
- Stay inside owned_files. Never write under kitty-specs/.
- No new third-party Go modules (NFR-005). No server, store or launch implementation (C-002, NFR-003).
- Commit messages end with the attribution line your harness requires.
```
