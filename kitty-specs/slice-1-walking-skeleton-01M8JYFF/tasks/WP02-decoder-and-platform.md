---
work_package_id: WP02
title: Contract decoder, shapes, RFC 8785 and intent; platform helpers
dependencies:
- WP01
requirement_refs:
- FR-002
- FR-003
- FR-018
planning_base_branch: feat/slice-1-walking-skeleton
merge_target_branch: feat/slice-1-walking-skeleton
branch_strategy: Planning artifacts for this mission were generated on feat/slice-1-walking-skeleton. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/slice-1-walking-skeleton unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-slice-1-walking-skeleton-01M8JYFF
base_commit: 8b1d2f24bc8879857ea8924b5dd5545909aa41b4
created_at: '2026-11-29T08:46:28.742916+00:00'
subtasks:
- T011
- T012
- T013
- T014
- T015
- T016
history:
- at: '2026-11-29T06:55:40Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: internal/
create_intent:
- internal/contract/decode.go
- internal/contract/decode_test.go
- internal/contract/shape.go
- internal/contract/shape_test.go
- internal/contract/canonical.go
- internal/contract/canonical_test.go
- internal/contract/intent.go
- internal/contract/intent_test.go
- internal/platform/atomic.go
- internal/platform/atomic_test.go
- internal/platform/clock.go
- internal/platform/clock_test.go
- internal/platform/atomic_unix.go
- internal/platform/atomic_windows.go
- internal/platform/owner_unix.go
- internal/platform/owner_windows.go
- internal/platform/owner_test.go
- internal/platform/lock_unix.go
- internal/platform/lock_windows.go
- internal/platform/lock_test.go
execution_mode: code_change
model: gpt-6.2-sol
owned_files:
- internal/contract/decode.go
- internal/contract/decode_test.go
- internal/contract/shape.go
- internal/contract/shape_test.go
- internal/contract/canonical.go
- internal/contract/canonical_test.go
- internal/contract/intent.go
- internal/contract/intent_test.go
- internal/contract/shapetest/**
- internal/platform/atomic.go
- internal/platform/atomic_test.go
- internal/platform/clock.go
- internal/platform/clock_test.go
- internal/platform/atomic_unix.go
- internal/platform/atomic_windows.go
- internal/platform/owner_unix.go
- internal/platform/owner_windows.go
- internal/platform/owner_test.go
- internal/platform/lock_unix.go
- internal/platform/lock_windows.go
- internal/platform/lock_test.go
role: implementer
tags: []
tracker_refs: []
---

# Work Package Prompt: WP02 - Contract decoder, shapes, RFC 8785 and intent; platform helpers

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile specified in the frontmatter, and behave according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `codex`

If no profile is specified, run `spec-kitty agent profile list` and select the best match for this work package's `task_type` and `authoritative_surface`.

---

## Objective

Implement the shared library half that WP01 froze as stubs: the strict JSON decoder and the
shape DSL in `internal/contract` (pipeline step 4 for request bodies and GET queries, plus the
stored-record and machine-file modes), RFC 8785 canonical JSON and the retry-key intent digest,
the test-only shape-vs-schema conformance helper `internal/contract/shapetest`, and the
`internal/platform` helpers (atomic replace, owner-only create and check, file lock, Clock) on
POSIX and Windows.

## Context

- **Precondition.** WP01 passed its per-WP review and its Codex interface-gate review (I-1 to
  I-15); treat every file it wrote (each `api.go`, `helpers_test.go` and
  `internal/contract/{codes,catalogue,envelope,refusal,ids,time}.go`) as frozen.
- **`contract.Refusal.Scope`.** WP01 declared `Scope *contract.Scope` on `contract.Refusal`
  (rendered by `RefusalEnvelope`; used by the CLI and `controller run` for `root_not_found`). The
  decoder never sets it: every refusal this WP builds leaves `Scope` nil.
- **Who depends on this WP.** WP03 (storage marshals every value with `contract.Canonical`,
  decodes every record on strict reopen with the decoder, and keys the retry registry by the hex
  SHA-256 of the RFC 8785 form of `[scope, key]`) and WP11 (bearer store, client config and
  lock through `platform`, envelope acceptance through `Open` shapes). Every server component
  (WP04 to WP09) writes its shapes as Go literals in this DSL and holds them to the schemas with
  `shapetest.AssertMatches`. WP10 calls `Decode` at step 4 and `IntentSHA256` at step 6; WP12
  computes the same `IntentSHA256` for attempt records. Get the semantics exactly right: a wrong
  pointer or reason here fails dozens of vectors later.
- **No JSON Schema engine in the binary** (plan "Strict decoding without a JSON Schema engine
  (criterion 3)"; research D-01). The decoder works from hand-written shape tables; a test-only
  helper compares each shape with its schema. `TestImportGraph` fails if
  `internal/contract/shapetest`, `internal/schemacheck` or any `jsonschema` module is reachable
  from `./cmd/agent-bus`, so `shapetest` may be imported only from `_test.go` files.
- **Stub convention** (plan "Stub convention"). WP01 wrote `internal/contract/stub_wp02.go` and,
  in `internal/platform`, `api.go` plus whichever of `stub_wp02.go`, `stub_wp02_unix.go` and
  `stub_wp02_windows.go` it needed, whose declarations return `contract.ErrNotBuilt` or zero
  values. You delete each of these stubs (a sanctioned out-of-plan edit, see Owned files) and
  add the real files, keeping **every exported identifier and signature that WP01 declared
  exactly as declared** (they are what `op.Op.Shape`, storage and the CLI already compile
  against). If a declared signature cannot express what this prompt requires, STOP and report
  to the orchestrator: that is an interface amendment, never a unilateral edit. Where WP01's
  stub and the plan text below differ in a name, WP01's stub wins; report the difference.

### Decoder rules (plan "Strict decoding without a JSON Schema engine", copied)

`contract.Decode(data []byte, s *Shape) (any, *Refusal)` does the pipeline's step 4 in one pass:

1. Tokenise with `encoding/json.Decoder` (`UseNumber`), building an ordered tree; reject
   trailing data (`not_json`), and a repeated member name in any object (`duplicate_member` at
   the containing object's pointer). Invalid UTF-8 is `not_json`.
2. `schema_version` (when the shape declares it): missing, not an integer, then not 1
   (`version_unsupported`).
3. Members of each object in schema order: a name equal to a member's only when case-folded
   (`case_folded`) or unknown (`unknown_member`) at the object's pointer; then the first missing
   required member; then the first member in document order with the wrong type or out of range,
   length, pattern or enumeration (`type` or `format`); arrays with `Unique` report
   `duplicate_item` at the second occurrence's pointer.
4. Combination rules are a per-shape `Check func(obj) *Refusal` hook (the join and remove rules).

```go
type Kind uint8 // String, Integer, Boolean, Null-able, Object, Array, Any(JSON value, for evidence notes)
type Shape struct {
    Kind      Kind
    Members   []Member           // objects, in schema order
    Open      bool               // unknown members allowed (CLI acceptance of server envelopes, R8 additive)
    Items     *Shape             // arrays
    Unique    bool
    Nullable  bool
    Enum      []string
    Pattern   *regexp.Regexp     // RE2; the schemas' patterns are RE2-compatible (no counted repeat over 1000)
    MinLen, MaxLen, Min, Max int64 // zero means unset where the schema has none; flags mark set bounds
    Version   bool               // object carries schema_version const 1
    Check     func(obj *Object) *Refusal
}
type Member struct{ Name string; Shape *Shape; Required bool }
```

"Integers are checked with `json.Number` and `strconv.ParseInt`; the slice-1 schemas use no
non-integer number, so a fractional number is `type`. GET queries use the same members with
every value a string, parsed per member kind. The same decoder, with `Report` returning a
`record_corrupt` or a local `unsafe/invalid` refusal instead of `request_invalid`, decodes stored
records, the governance export inside `governance.publish`, and the machine files
(`client.json`, `bearers.json`, attempt records, `endpoint.json`, wake configuration)." (plan,
same section.)

The frozen wire text for these refusals is surfaces.md "The request pipeline", step 4: every
decoding refusal is `request_invalid` (400) with `data` `{"pointer": <JSON pointer>, "reason":
<reason>}`, except an integer `schema_version` other than 1, which is `version_unsupported` (400,
`data` null). GET: "an unknown parameter is `unknown_member` at `""`; a parameter given twice is
`duplicate_member` at `/<name>`". (A GET with a body, `not_allowed` at `""`, is WP10's pipeline
check, not the decoder's.)

### Intent normalization (surfaces.md "Retry keys", copied)

"The intent is the operation name and the request body after normalization: optional members
that are absent take their stated defaults (`subject`, `work_ref`, `evidence`, `cursor`,
`presence`, `from_intent` and `expected_effects_sha256` absent mean null; `remove` absent means
false; `dry_run` and `capabilities_declared` are required, so they are never absent),
`launch_proof` is replaced by its SHA-256 (so no reservation stores the secret), and the sets
`to`, `deliveries` and `capabilities_declared` are sorted. Two intents are the same when the RFC
8785 forms of `[<operation>, <normalized body>]` are equal." `intent_sha256` is the lowercase hex
SHA-256 of that RFC 8785 form (`common.schema.json` `$defs/sha256`, `^[0-9a-f]{64}$`), and the
plan requires one normalization table shared by the server (step 6) and the CLI (attempt
records), so client and server cannot disagree (plan "CLI attempt store and bearer store",
Attempts).

### Platform (plan "Project Structure", "CLI attempt store and bearer store"; research D-05)

- `WriteAtomic`: temp file 0600 in the same directory, fsync, rename, directory fsync; on Windows
  `MoveFileEx` with write-through and no directory flush.
- `CreateOwnerOnly` and the owner-only check: POSIX files 0600 and directories 0700 owned by the
  caller; Windows a protected DACL granting only the current user. N4 (FR-018):
  `bearers.json.lock` is created with `platform.CreateOwnerOnly` and checked like the store; WP11
  maps a failed check to `unsafe_location`, role `bearer_store`.
- `Lock`: exclusive OS file lock through `golang.org/x/sys` (`unix.Flock` / `windows.LockFileEx`);
  held by the CLI from before reading `bearers.json` through durable publication of the
  replacement, never across network I/O.
- `Clock`: the time source (`api` samples `Now` per request through it; `manager.Ticker` ticks
  with it). Provide the system implementation WP01 declared.
- File names are the owned ones: `atomic.go` (shared temp-file logic), `atomic_unix.go` /
  `atomic_windows.go` (rename and flush), `owner_unix.go` / `owner_windows.go`, `lock_unix.go` /
  `lock_windows.go`, `clock.go`, each OS file build-constrained with `//go:build`.
- The platform process probe is deferred (research D-13): do not build it.

## Owned files

Exactly the frontmatter's `owned_files`, all new:

- `internal/contract/decode.go`, `decode_test.go`, `shape.go`, `shape_test.go`, `canonical.go`,
  `canonical_test.go`, `intent.go`, `intent_test.go`.
- `internal/contract/shapetest/**`: the whole test-tooling package, its own tests and any
  `testdata/`. Not counted by the size gate.
- `internal/platform/atomic.go`, `atomic_test.go`, `atomic_unix.go`, `atomic_windows.go`,
  `clock.go`, `clock_test.go`, `owner_unix.go`, `owner_windows.go`, `owner_test.go`,
  `lock_unix.go`, `lock_windows.go`, `lock_test.go`.

**Sanctioned out-of-plan deletions** (spec-kitty may print ACTIVE_WP_SCOPE_VIOLATION; record each
in the hand-off): delete `internal/contract/stub_wp02.go` and every `internal/platform/stub_wp02*.go`
that WP01 created. No other edit to a WP01 file is sanctioned; a change to an `api.go` is an
interface amendment: STOP and report.

**Extra files.** A file not listed above, in `internal/contract` or `internal/platform`, is a small
out-of-map edit: add it only if needed, and record it in the hand-off with a one-line rationale.
`internal/contract/` has no owned `testdata/` directory: raw-byte fixtures live as Go byte
literals in `decode_test.go`.

**Read but do not edit:** `internal/contract/{codes,catalogue,envelope,refusal,ids,time}.go`
and `catalogue.json` (WP01); every `api.go` and `helpers_test.go`; `internal/core/*`; `internal/api/op/*`;
`internal/schemacheck/*` (on `main`); `internal/contracttest/**` and `cmd/contract-test/**`
(mission B); `go.mod`, `go.sum` (WP01); `docs/design/slice-1-contracts/**` (frozen; read
`surfaces.md` "The request pipeline", "Retry keys", "Stored records", "CLI" Local files,
`schemas/`, `vectors/`).

## Boundaries

- Public repo: no host, machine or tailnet names, IPs (documentation ranges only), personal paths, account names, emails, session ids, secrets or tokens. Use placeholders.
- Never print the process environment (no env, printenv, set, export -p, full `go env`, os.Environ dumps). Check one named variable at a time, and only whether it is set.
- Wait on background jobs by PID (`wait $pid`), never with `pgrep -f`.
- Edit only the WP's owned files. Run no git write commands, no spec-kitty commands and no network calls; the modules are cached. Go is `GOTOOLCHAIN=go1.27.4`.
- No product code in cmd/contract-test or internal/contracttest (mission B owns those).
- Frozen contracts: change docs/design only where the WP says (CR-1, CR-2, freeze notes).

WP02 additions:

- This WP changes nothing under `docs/design`.
- No module is added, removed or upgraded (DIRECTIVE_051). `golang.org/x/sys` is already a direct
  requirement after WP01; `github.com/santhosh-tekuri/jsonschema/v6` is already required and may
  be used only by `shapetest` (test tooling).
- `internal/platform` imports only the standard library and `golang.org/x/sys`;
  `internal/contract` imports only the standard library (`core` imports `contract`, so `contract`
  must never import `core`). `TestImportGraph` enforces the allowed edges.
- The two-process lock test re-executes the test binary with arguments; it does not pass state
  through new environment variables and never logs the environment.

## Branch Strategy

- Planning base and merge target: `feat/slice-1-walking-skeleton`. Mission branch:
  `kitty/mission-slice-1-walking-skeleton-01M8JYFF`.
- Execution worktrees are allocated per computed lane from `lanes.json`; never pick a base branch
  by hand.
- Implementation command (run by the orchestrator, not by you; you run no spec-kitty commands):
  `spec-kitty agent action implement WP02 --agent codex --mission slice-1-walking-skeleton-01M8JYFF`

### Subtask T011: Tokeniser and ordered tree

**Purpose.** Turn bytes into an ordered JSON tree, detecting the raw-byte faults that a parsed
`map` would hide.

**Steps.**
1. In `decode.go`, check `utf8.Valid(data)` first: `encoding/json` silently replaces invalid
   UTF-8 with U+FFFD, so invalid UTF-8 must be caught before tokenising -> `not_json`, pointer `""`.
2. Tokenise with `json.NewDecoder(bytes.NewReader(data))`, `UseNumber()`, walking `Token()`
   recursively into the tree type WP01 declared (`Object` with members in document order, arrays,
   `json.Number`, strings, bools, null). Keep, per object, the member order and the pointer.
3. Empty input, a syntax error, or a second value after the first (`dec.More()` / a further
   `Token()` not returning `io.EOF` after skipping whitespace) -> `not_json` at `""`.
4. Duplicate member: track names per object; a repeated exact name -> `duplicate_member` at the
   **containing object's** pointer (`""` for the top level, `/a/0` for an object inside array
   `a`). Because "not JSON" precedes "duplicate member" in surfaces.md step 4, finish tokenising
   the whole document before reporting a duplicate (a document with a duplicate and a later
   syntax error is `not_json`). Report the first duplicate in document order.
5. Build JSON pointers with RFC 6901 escaping (`~` -> `~0`, `/` -> `~1`) and decimal array
   indices.

**Files.** `internal/contract/decode.go`, `decode_test.go`.

**Validation.** Byte-fixture tests in `decode_test.go`: trailing `{}`  after a document; trailing
whitespace only (valid); `\xff` inside a string; a lone `{`; empty body; duplicates at the top
level, inside a nested object (`/a`), and inside an object in an array (`/a/1`); duplicate plus
a later syntax error (`not_json`). Each asserts the exact `(code, pointer, reason)`.

**Edge cases.** Escaped duplicate names (`"a"` and `"a"`) are duplicates (compare decoded
strings). Very deep nesting needs no special limit beyond the 262144-byte body cap enforced by
WP10.

### Subtask T012: Shape/Member DSL and member checks in order

**Purpose.** The shape types and the per-object check order that produces exactly one refusal.

**Steps.**
1. In `shape.go`, implement the DSL as WP01 declared it (fields above: `Kind`, `Members`, `Open`,
   `Items`, `Unique`, `Nullable`, `Enum`, `Pattern`, bounds with set flags, `Version`, `Check`).
   The plan's `Null-able` in the `Kind` comment is the `Nullable` flag; follow WP01's constants.
2. `schema_version` (only when `Version` is set on the object shape): missing -> `missing` at
   `/schema_version`; present but not an integer (for example the string `"1"`) -> `type` at
   `/schema_version`; an integer other than 1 -> `version_unsupported` (data null). Vectors:
   `hc-wrong-type-version`, `hc-version`.
3. For each object, in this order:
   a. scan member names in document order: a name that is not a member's name but equals one
      under case folding (`strings.EqualFold`) -> `case_folded`; any other unknown name ->
      `unknown_member`; both at the **object's** pointer, never naming the member
      (`hc-case-folded`, `hc-unknown-member`). An `Open` shape accepts unknown members and skips
      this step.
   b. the first required member missing, **in schema order** -> `missing` at the member's pointer
      (`hc-missing-member`: `/body`).
   c. members in **document order**: wrong JSON type (or null without `Nullable`) -> `type`;
      string length (count Unicode code points with `utf8.RuneCountInString`, as JSON Schema
      does), pattern, enumeration, integer minimum/maximum, array item count -> `format`
      (`hc-unknown-kind`: `/kind`, `format`). Recurse into an object or array member at this
      point, so a nested object's own a-b-c apply at its position.
   d. arrays with `Unique`: an item JSON-equal to an earlier item -> `duplicate_item` at the
      second occurrence (`hc-duplicate-item`: `/to/1`). Compare with the canonical form from
      T014 so objects compare by value.
4. Integers: `strconv.ParseInt(string(num), 10, 64)`; a syntax failure (`1.5`, `1e2`, `1.0`) is
   `type`; a range failure is `format`.
5. Run the object's `Check` hook last, only when the object passed a-d (T013).

**Files.** `internal/contract/shape.go`, `shape_test.go`, `decode.go`.

**Validation.** Table tests in `shape_test.go` using small literal shapes, one row per rule, each
asserting `(code, pointer, reason)`; include the exact bodies of the `hc-*` vectors above
(`docs/design/slice-1-contracts/vectors/http-common.json`) against a hand-written
`message.send` shape in the test.

**Edge cases.** The plan leaves cross-depth ordering open (an unknown member in a nested object
versus a missing top-level member): use the per-object recursion of step 3 and document it in a
doc comment; the schema agreement test compares only valid/invalid, not reasons. `1.0` is valid
under JSON Schema `type: integer` but `type` here: a deliberate, stricter divergence; keep it out
of the shapetest mutation set.

### Subtask T013: Check hooks, GET query decoding, Report modes, raw-byte fixtures

**Purpose.** The remaining entry points and modes that later WPs call.

**Steps.**
1. **Check hooks.** Call `Shape.Check(obj)` with the decoded `*Object` after the object's own
   member checks pass; a non-nil refusal is returned as is. Give `Object` the accessors WP01
   declared (member lookup by name, presence, pointer) so hook writers can produce exact
   pointers. The owner hooks themselves (`session.join`, `session.remove`, `identity.revoke`,
   `project.configure`, `observation.report`, `local.wake-config`, `status/observations`) are
   written by their owner WPs; you test the plumbing with sample hooks that reproduce two
   surfaces.md rules: "`launch_proof` without `launch_id` is pointer `/launch_id`, reason
   `missing`", and "a `session.remove` ... with `dry_run` true and that member is the same
   pointer, reason `not_allowed`".
2. **GET queries.** Through the entry point WP01 declared (if none exists, STOP and report): input
   is the raw parsed query keeping repeats (`url.Values`, from `url.ParseQuery`). A name given
   more than once -> `duplicate_member` at `/<name>` (`hc-get-params` step 2: `/kind`); an unknown
   name -> `unknown_member` at `""` (step 1); no `schema_version` rule; every value is a string
   parsed per the member's kind (an `Integer` member parses the string, failure `type`), then
   the usual `format` checks. The result feeds `op.Call.Query map[string]string`.
3. **Report modes.** Implement the mode WP01 declared so the same decoder returns, instead of
   `request_invalid`: for stored records `record_corrupt` with `data.bucket` and `data.family`
   (surfaces.md "Local operations", `controller run`), and for machine files the refusal the
   caller supplies (the contract names it per file: for example `unsafe_location` with
   `data.role`, or `state_conflict` for an invalid wake file in `install configure`). The
   pointer and reason are not leaked into those refusals' `data` unless surfaces.md names them.
4. **Raw-byte fixtures.** In `decode_test.go`, a table of `[]byte` fixtures with exact expected
   pointers: duplicates at depth 0, 1 and 2; trailing data; invalid UTF-8 in a key and in a value;
   `hc-not-json`'s and `hc-duplicate-member`'s `body_text` copied from the vector file. These are
   separate from the schema agreement test because a parsed object has already lost duplicates
   (plan, "Owner checks the schemas express as branches").

**Files.** `internal/contract/decode.go`, `decode_test.go`, `shape.go`.

**Validation.** `go test ./internal/contract/ -run 'Decode|Query|Report|Check'`.

**Edge cases.** An empty query against a shape with required members -> `missing` at the first
required member; a query parameter with an empty value is the string `""` and is checked
normally.

### Subtask T014: RFC 8785 Canonical and IntentSHA256

**Purpose.** One canonical JSON form for stored values, digests and the retry-key intent.

**Steps.**
1. `canonical.go`: implement `contract.Canonical` with WP01's signature. Supported: null,
   booleans, strings, integers, arrays, objects (research D-02, integer-only). If the signature
   takes a Go value, marshal it with `encoding/json`, re-tokenise with `UseNumber`, then
   serialise the tree, so structs, maps and `json.RawMessage` all work.
2. Object keys sorted by **UTF-16 code units** (convert with `utf16.Encode([]rune(key))` and
   compare), not by UTF-8 bytes; no whitespace.
3. Strings: escape `"` and `\`; `\b \t \n \f \r` as two-character escapes; other code points
   below U+0020 as `\u00xx` with lowercase hex; everything else literal UTF-8. Do **not** use
   `json.Marshal` for strings: it escapes `<`, `>`, `&`, U+2028 and U+2029.
4. Numbers: integer syntax only; `-0` serialises as `0`; a fraction or exponent is an error.
   Reject magnitudes above 2^53-1 (RFC 8785 serialises IEEE-754 doubles; not stated in the plan,
   record it in a doc comment).
5. `intent.go`: `IntentSHA256(op, body)` with WP01's signature: decode the body (`UseNumber`),
   apply the normalization table for that operation, then the lowercase hex SHA-256 of
   `Canonical([op, normalized])`. Table from the request schemas: `subject` (message.send,
   observation.report, work.assign), `work_ref` (work.assign), `evidence` (message.reconcile,
   work.begin, work.finish), `cursor` (message.ack), `presence` (session.refresh), `from_intent`
   (session.join), `expected_effects_sha256` (session.remove): absent -> null. `remove` absent ->
   false: no slice-1 request schema has a `remove` member, so keep the row in the table with a
   comment. `launch_proof` (session.join) -> lowercase hex SHA-256 of the proof string's UTF-8
   bytes. Sort `to` (message.send), `deliveries` (message.ack) and `capabilities_declared`
   (identity.register) as strings in UTF-16 order. Defaults apply only to the operation's own
   members.

**Files.** `internal/contract/canonical.go`, `canonical_test.go`, `intent.go`, `intent_test.go`.

**Validation.** RFC 8785 examples (section 3.2.3 sorting and 3.2.2 string sample):
- keys `"€"`, `"\r"`, `"דּ"`, `"1"`, `"😀"`, `"\u0080"`, `"ö"` come out
  in the order `\r`, `1`, `\u0080`, `ö`, `€`, the emoji, `דּ` (the emoji's surrogate pair
  sorts before U+FB33);
- `{"literals":[null,true,false],"string":"€$\u000F\u000aA'B"\\\\"\/"}` ->
  `{"literals":[null,true,false],"string":"€$\u000f\nA'B\"\\\\\"/"}`;
- the RFC's full sample with its `numbers` array returns an error (integer-only).
Intent tests: a reordered `to` gives the same digest; an absent `subject` equals an explicit
`"subject": null`; a `launch_proof` body's canonical form never contains the proof; different
operations with the same body differ; the digest matches `^[0-9a-f]{64}$`.

**Edge cases.** Member order of the input never affects output; an `Any` value (evidence notes)
canonicalises recursively.

### Subtask T015: `internal/contract/shapetest` AssertMatches

**Purpose.** Hold every owner's Go shape to its frozen JSON Schema without linking a schema
engine into the binary (plan "Conformance").

**Steps.**
1. API: `AssertMatches(t testing.TB, s *contract.Shape, schemaID string)` (plan signature, `t`
   as `testing.TB` so a recorder can test it). Locate the module root (walk up to `go.mod`) and
   read `docs/design/slice-1-contracts`.
2. Compiler. The plan says "imports `internal/schemacheck`", but `schemacheck` exports only
   `Check(contractsDir string) error` and has no per-instance API; it is not yours to edit. Build
   the compiler in `shapetest` with `github.com/santhosh-tekuri/jsonschema/v6` directly, mirroring
   `schemacheck`'s loader (Draft 2020-12, every `schemas/**/*.schema.json` registered under its
   `$id`, no remote loading, default regexp engine). Record this deviation in the hand-off. Do
   not depend on `internal/contracttest/*` packages (mission B, still changing).
3. Instances: walk every vector file and `vectors/fixtures/**` as generic JSON. Use each step
   whose `request_schema` equals `schemaID`: `http.body` for POST, `http.query` for GET (`{}` when
   absent); skip `body_text` steps (raw bytes, covered by T013). Also `expect.body` where
   `expect.schema` equals the id, `store.records[i].body` where `store.records[i].schema` equals
   it, and `store_write.record` where `urn:agent-bus:contract:store.<bucket>.<family>:1` equals it
   and `schema_valid` is not false. Query values that are arrays (a repeated parameter) go to the
   Go side as repeats and to the schema side as the array.
4. Mutations of each instance, at every object it contains: drop each required member; add an
   unknown member; add a case-folded copy of a member name; swap each member's type (string <->
   integer, boolean -> string, object/array -> string, null -> integer); duplicate each item of a
   unique array.
5. For the base instances and every mutation, decode with the Go shape and validate with the
   schema; fail with the vector id, pointer and both verdicts when one says valid and the other
   invalid. For an `Open` shape skip the unknown and case-folded mutations (deliberate leniency).
6. Fail if no instance at all uses `schemaID` (a typo must not pass silently).

**Files.** `internal/contract/shapetest/*.go` and its tests.

**Validation.** `shapetest_test.go`: a correct hand-written `message.send` request shape passes
against `urn:agent-bus:contract:op.message.send.request:1`; the same shape with one required
member made optional, or with a wrong pattern, makes `AssertMatches` report a failure through a
recording `testing.TB`; the index-record schema `urn:agent-bus:contract:store.membership.deadlines:1`
(`{"schema_version":1}` only) passes with a one-member shape. Vector count for orientation: every
CI vector (210 with CR-5) is readable by the walker.

**Edge cases.** Combination rules (`allOf`, `if/then/else`, `oneOf`, `dependentRequired`,
`prefixItems`) are expressed by `Check` hooks in the owner's shape; mutations exercise them.

### Subtask T016: `internal/platform`

**Purpose.** OS-level file safety for the store root, the CLI's configuration and state, and the
bearer-store lock, on Linux, macOS and Windows.

**Steps.**
1. Implement the bodies for the functions `internal/platform/api.go` declares; delete every
   `stub_wp02*.go` there.
2. `WriteAtomic`: create a temp file in the target's directory (`os.CreateTemp`, then mode 0600 on
   POSIX), write, `Sync`, close, rename over the target, then open the directory and `Sync` it
   (POSIX). Windows: `windows.MoveFileEx(from, to, MOVEFILE_REPLACE_EXISTING|MOVEFILE_WRITE_THROUGH)`,
   no directory flush, and the temp file gets the owner-only DACL before rename. Remove the temp
   file on any failure.
3. `CreateOwnerOnly` and the owner-only check: POSIX files 0600, directories 0700 (set with
   `Chmod`/`Fchmod` after create so the umask cannot matter), owner uid equal to `os.Getuid()`;
   check `Mode().Perm()` exactly. Windows (`owner_windows.go`): set a protected DACL granting only
   the current token user (`SetSecurityInfo`/`SetNamedSecurityInfo` with
   `PROTECTED_DACL_SECURITY_INFORMATION`), and check that the owner is the current user and the
   DACL is protected with only that user's ACEs. Return the errors WP01 declared; callers map
   them to `unsafe_location`.
4. `Lock` (`lock_unix.go`: `unix.Flock(fd, LOCK_EX)`; `lock_windows.go`: `windows.LockFileEx` with
   `LOCKFILE_EXCLUSIVE_LOCK`), opening the lock file through `CreateOwnerOnly` (N4). Unlock
   releases it; closing the process releases it.
5. `Clock`: the system clock implementation WP01 declared (no fake clock is required here; tests
   in other packages use their own).

**Files.** The owned `internal/platform` files listed under Owned files, with build
constraints.

**Validation.**
- Lock contention between two processes: the test re-executes `os.Args[0]` with
  `-test.run=TestLockHelperProcess` and the lock path as an argument after `--`; the child takes
  the lock, prints one line, holds it until stdin closes; the parent proves its own acquisition
  waits (or a try-acquire fails, per the declared API) until the child releases. Wait on the child
  with `cmd.Wait()`.
- `CreateOwnerOnly` creates 0600 files and 0700 directories; a 0644 file or 0755 directory fails
  the check (POSIX; skip on Windows via `runtime.GOOS`); Windows test checks the DACL.
- `WriteAtomic` replaces an existing file, leaves no temp file behind on success or on an injected
  failure, and the result is 0600.

**Edge cases.** macOS `t.TempDir()` lives under a symlinked path; compare files, not path
strings. Directory `Sync` returns an error on some filesystems: treat `EINVAL` on directory sync
as success only if WP01's API documents it; otherwise return it.

## Acceptance commands

```sh
export GOTOOLCHAIN=go1.27.4
test -z "$(gofmt -l .)"
go vet ./...
go test ./...      # runs the size, module and import-graph gates in internal/buildgate
go test ./internal/contract/... ./internal/platform/...
```

Recommended extra checks (compile the Windows and macOS code without running it; no network):

```sh
export GOTOOLCHAIN=go1.27.4
GOOS=windows GOARCH=amd64 go vet ./internal/platform/... ./internal/contract/...
GOOS=darwin GOARCH=arm64 go vet ./internal/platform/...
```

## Size budget

- Plan row: contract +480 (component total 950 of a 1,100 gate, `internal/core` counted under
  contract); platform 400 of a 1,140 gate. `shapetest` is excluded from the gate.
- `contract` is the tightest component (86% expected). Measure with
  `GOTOOLCHAIN=go1.27.4 go test -v -run TestSizeGate ./internal/buildgate`.
- Rule (plan "Size gate per component"): a WP whose package passes 90% of its gate (contract
  990 lines) stops and reports before adding more.

## Definition of Done

- T011: invalid UTF-8, trailing data and syntax errors are `not_json` at `""`; duplicates are
  `duplicate_member` at the containing object's pointer, after full tokenisation.
- T012: `schema_version`, `case_folded`/`unknown_member`, `missing` (schema order),
  `type`/`format` (document order), `duplicate_item` each tested with exact pointers, including
  the `hc-*` vector bodies.
- T013: Check hooks run after member checks; GET query rules (`/<name>` duplicate, `""` unknown);
  `record_corrupt` and caller-supplied machine-file modes; raw-byte fixture table.
- T014: RFC 8785 examples pass; non-integers error; intent normalization table with tests for
  sorting, defaults and the `launch_proof` hash.
- T015: `AssertMatches` passes a correct shape, fails a seeded wrong one, and fails on an unused
  schema id; nothing imports `shapetest` from non-test code.
- T016: atomic replace, owner-only create and check, lock and Clock on POSIX and Windows; the
  two-process lock test passes.
- `internal/contract/stub_wp02.go` and every `internal/platform/stub_wp02*.go` are deleted and
  recorded in the hand-off; every exported signature WP01 declared is unchanged.
- All acceptance commands pass; the size table is in the hand-off.
- Per-subtask completion is recorded by the orchestrator with
  `spec-kitty agent tasks mark-status <Txxx> --status done` (event-sourced), not by ticking a box.

## Risks

- **Pointer or reason drift** fails many vectors later. Mitigation: every rule has a table test
  citing the surfaces.md sentence or vector id.
- **UTF-8 replacement by `encoding/json`** hides invalid input. Mitigation: `utf8.Valid` first.
- **UTF-16 key order** differs from byte order only for non-BMP versus high-BMP keys. Mitigation:
  the RFC example with the emoji and U+FB33.
- **Shape/schema disagreement** hidden by a weak mutation set. Mitigation: the seeded-failure
  test of `AssertMatches`.
- **Windows behaviour untested locally.** Mitigation: cross-compile vet; three-OS CI runs the
  tests; keep Windows code small and isolated in `_windows.go` files.
- **Contract size gate** (86% expected). Mitigation: measure after T014 and after T013; stop at 90%.

## Reviewer Guidance

Reviewer: Claude (Sonnet), at most 2 review rounds. Lean rule C-005: a finding blocks only if it
is likely in normal use, or if it could lose or corrupt data, leak a secret or break security.

Check:
- the step-4 order and every pointer against surfaces.md "The request pipeline" and the
  `hc-unknown-member`, `hc-duplicate-member`, `hc-case-folded`, `hc-missing-member`,
  `hc-wrong-type-version`, `hc-version`, `hc-not-json`, `hc-get-params`, `hc-unknown-kind` and
  `hc-duplicate-item` vectors;
- unknown member names are never echoed in refusals;
- `Canonical` avoids `json.Marshal` string escaping and sorts by UTF-16;
- the intent table matches surfaces.md "Retry keys" and never stores `launch_proof` raw;
- no exported signature from WP01's stubs changed, and no frozen file was edited;
- `contract` imports only the standard library, `platform` only it and `golang.org/x/sys`;
  `shapetest` and `jsonschema` are unreachable from `./cmd/agent-bus` (`TestImportGraph` green);
- owner-only checks compare exact permission bits and the owner; the Windows DACL is protected;
- the lock test uses two real processes and leaks no environment;
- the contract size stays under 990 lines.
