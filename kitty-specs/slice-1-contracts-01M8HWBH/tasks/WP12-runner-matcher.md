---
work_package_id: WP12
title: 'Runner: matcher'
dependencies: []
requirement_refs:
- FR-013
planning_base_branch: feat/slice-1-contracts
merge_target_branch: feat/slice-1-contracts
branch_strategy: Planning artifacts for this mission were generated on feat/slice-1-contracts. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/slice-1-contracts unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-slice-1-contracts-01M8HWBH
base_commit: 47894d3ba2e4f7b8f945ee81dda8bab0330156f6
created_at: '2026-11-28T21:44:27.000511+00:00'
subtasks:
- T065
- T066
- T067
- T068
- T069
history:
- at: '2026-11-28T20:43:01Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: internal/contracttest/match/
create_intent: []
execution_mode: code_change
model: ''
owned_files:
- internal/contracttest/match/**
role: implementer
tags: []
tracker_refs: []
---

# Work Package Prompt: WP12 - Runner: matcher

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile specified in the frontmatter, and behave according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `codex`

If no profile is specified, run `spec-kitty agent profile list` and select the best match for this work package's `task_type` and `authoritative_surface`.

---

## Objective

Build the Go package `internal/contracttest/match`: the pure, side-effect-free half of the contract-test
runner. It substitutes variables into a step before it runs (including the typed forms `unix_ms:` and
`argv:`), and it decides whether an HTTP or CLI result matches a vector's `expect` block, under the
package README's rules, with no network, process or schema code of its own.

## Context

- **Why this WP exists.** FR-013 (spec): `contract-test run` "applies the matching rules `ignore`,
  `bind`, `vars`, `templates` and `differs`", and its acceptance is "a self-test vector with a wrong
  expected body must fail". The plan splits the runner into one package per concern so that WP11
  (`model`, `load`, `validate`), WP12 (`match`) and WP13 (`run`, executor) own disjoint directories
  (plan, "Structure Decision"; IC-04 "Contract-test runner").
- **Wave.** Wave 1, lane group 0, in parallel with WP01, WP02 and WP11. No dependencies.
- **Who depends on it.** WP13 (executor) depends on WP11 and WP12. WP13 will call this package's API
  to substitute steps, match responses and capture bound variables. Design the API for that caller.
- **Isolation from WP11.** WP11 writes `internal/contracttest/model` in parallel. This package **must
  not import `internal/contracttest/model`** (or `load`, `validate`, `run`). Define your own small input
  types on `json.RawMessage` / `any`, with JSON tags that match `vector.schema.json` so WP13 can decode
  a step's raw `expect` and `subst` members straight into them.
- **Fork ruling F6 (copied).** "The runner does HTTP and CLI steps plus simple harness actions. Fake
  provider, terminal, relay and fault actions report `pending`." Pending decisions are WP13's; this
  package only matches what was actually executed.
- **Research R6, matching rule order (copied, decision).** "Apply `bind`, `ignore`, `vars`, `templates`,
  then `differs`, in that order, to JSON-pointer subtrees. Then compare with exact structural equality:
  object member sets, array length and order, and JSON number equality on decoded values
  (`json.Number` compared as a decimal string after normalisation). After the comparison, validate both
  expected and actual against `expect.schema`." Rationale: this is the README order; exact equality
  matches "no extra members".
- **A4 (copied).** "OI-44 stays WP01's, with the run-time check implemented by WP12." OI-44's contract
  (dispositions table): "The literal `example` infix is reserved for vectors and never minted by a
  conforming server (README by WP01); the runner's run-time check is WP12's."
- **A8 (copied, the part that is yours).** WP01 adds "a typed substitution `unix_ms:<variable>`, which
  turns an RFC 3339 variable into an integer of Unix milliseconds, for WP10's R-40 and OI-5 key
  assertions." WP01 writes the README text; WP12 implements it.
- **R2-4 (copied).** "For R-13, `choice.command` is a string. WP01 adds the typed substitution
  `argv:<variable>`, which splits the documented join command grammar on single spaces (its tokens
  never contain spaces). It replaces the `argv` array from that pointer on, and the runner substitutes
  the configured binary for `agent-bus` as for every CLI step, with no shell. WP12 implements the
  substitution, and WP06 writes the vector."
- **A15 narrow-check fix for R2-4 (copied; supersedes "replaces the `argv` array from that pointer on").**
  "WP01 (the contract text, in its README fragment) and WP12 (the implementation): `argv:<variable>`
  expands in place of exactly one array element and keeps the arguments after it. The documented join
  grammar is validated, and the configured binary is called directly." WP06's vector "expands
  `/cli/argv/0` in `["<choice>", "--json"]` and asserts the join envelope."
- **A14 (copied, the parts that bind you).** One owner per file for the whole mission. WP12 owns
  exactly `internal/contracttest/match/**`. Whole-package checks (coverage, index, cross-references,
  scope gates) are WP14 gates, not this WP's acceptance.
- **Data model (copied).** "`Vars` `map[string]Value`: `Value` keeps the JSON kind, so an integer
  substitutes as an integer. Secret values are flagged and never printed (P11)."
- **Where the contract text lives today.** `docs/design/slice-1-contracts/README.md` sections
  "Variables" (line ~124), "Running a step" (line ~170) and "Matching an expectation" (line ~199). The
  `unix_ms:` and `argv:` forms are not in the README yet: WP01 adds them in a README fragment that
  WP14 splices later. Implement them from this prompt.

## Owned files

- `internal/contracttest/match/**` (create the directory; Go sources, `_test.go` files and `testdata/`).

Read but do not edit:
- `docs/design/slice-1-contracts/README.md` ("Variables", "Running a step", "Matching an expectation").
- `docs/design/slice-1-contracts/schemas/vector.schema.json` (`$defs/expect_fields`, the `http_step` and
  `cli_step` `expect` shapes, `subst`).
- `docs/design/slice-1-contracts/surfaces.md` ("Choices" under the join section: the join command grammar).
- `docs/design/slice-1-contracts/vectors/*.json` (real usage of `bind`, `differs`, `templates`, `vars`).
- `kitty-specs/slice-1-contracts-01M8HWBH/{spec,plan,research,data-model}.md`.

Edit only these files. A change anywhere else goes as a change request in your `fragments/WP12-freeze.md`.
**Note:** WP12's `owned_files` does not include a `fragments/WP12-*` file (see Risks). Do not create
one. If you need a change outside `internal/contracttest/match/`, write it as a
`CR-WP12-k | target: <file/section> (owner WPmm) | change: <one paragraph> | reason: <id>` line in your
review handoff note, and the lead routes it.

## Ids closed by this WP

| Id | Status | Disposition | Location to record |
|---|---|---|---|
| (none) | - | WP12 owns no freeze row. OI-44's row is WP01's; WP12 delivers its run-time check. | - |

Contributes to: OI-44 (run-time check, T068), R-13 (`argv:` substitution, T068), R-40 and OI-5
(`unix_ms:` substitution, T068). FR delivered: **FR-013 (matching)**. FR-013 execution and pending
are WP13's.

## Branch Strategy

- Planning base: `feat/slice-1-contracts`. Merge target: `feat/slice-1-contracts`.
- Execution worktrees are allocated per computed lane from `lanes.json`; never pick a base branch by hand.
- Implementation command:
  `spec-kitty agent action implement WP12 --agent <name> --mission slice-1-contracts-01M8HWBH`

Suggested file layout (yours to adjust inside `internal/contracttest/match/`): `doc.go`, `value.go`
(Value, Env, secrets), `pointer.go` (RFC 6901), `equal.go` (T065), `body.go` (T066), `http.go` and
`cli.go` (T067), `subst.go` (T068), `*_test.go` and `testdata/` (T069).

### Subtask T065: Exact structural equality (R6)

**Purpose.** The comparison every body, record and `vars` check rests on: same members at every level,
no extra members, same array lengths and order, same values.

**Steps.**
1. Decode every JSON document (expected and actual) with a strict decoder of your own:
   `json.Decoder` with `UseNumber()`, walking tokens so that it **rejects duplicate object member names**
   (a duplicate could hide an extra member) and **rejects trailing data** after the first value.
   Result type: `any` built from `map[string]any`, `[]any`, `string`, `json.Number`, `bool`, `nil`.
2. Implement `Equal(a, b any) (ok bool, diff Mismatch)`:
   - objects: same key set (report the first missing or extra member by pointer, keys in sorted order
     so the report is deterministic); then recurse;
   - arrays: same length (report the length difference), then element by element in order;
   - numbers: compare `json.Number` by exact decimal value. Parse each with `new(big.Rat).SetString`
     (accepts `1`, `1.0`, `1e0`, `-0`); equal when `Cmp == 0`. So `1` equals `1.0` and `100` equals
     `1e2`; `1` never equals `"1"`;
   - strings: byte equality (no Unicode normalisation); booleans and null: kind and value;
   - different JSON kinds are unequal, reported as `kind differs (number vs string)`.
3. `Mismatch` is a struct `{Pointer, Reason string}` implementing `error`. It is the one failure type of
   the package. **Its text never contains a string value** from either document: for strings it gives
   only lengths (`string differs (len 26 vs 27)`); for numbers, booleans and null it may give the
   values. This makes secret leakage impossible by construction (Standing rules; data model P11).
4. Implement RFC 6901 JSON pointers in `pointer.go`: `""` is the whole document, `~1` is `/`, `~0` is
   `~`, array indices are decimal with no leading zero, `-` is refused. Provide `Get(doc, ptr)`,
   `Set(doc, ptr, v)` (replace an existing member or element; insert a member when the parent object
   exists) and `Parse(ptr) ([]string, error)`. A malformed pointer is a vector error, not a panic.

**Files.** `equal.go`, `pointer.go`, `decode.go`, `equal_test.go`, `pointer_test.go`.

**Validation.** Table tests: `{"a":1}` vs `{"a":1,"b":2}` fails at `/b` (extra member); `[1,2]` vs
`[2,1]` fails at `/0`; `1` vs `1.0` passes; `1` vs `"1"` fails (kind); duplicate key in actual fails to
decode; trailing `{}` after a document fails to decode; pointer `/a~1b/0` resolves `{"a/b":[7]}` to 7.

### Subtask T066: bind, ignore, vars, templates, differs, then equality, then the schema hook

**Purpose.** The README "Body comparison" algorithm, exactly in its order.

**Steps.**
1. Define the input type (JSON tags as in `vector.schema.json` `$defs/expect_fields` and the CLI
   `expect` variants):
   ```go
   type Expectation struct {
       Schema            string            `json:"schema,omitempty"`
       Body              json.RawMessage   `json:"body,omitempty"`
       Ignore            []string          `json:"ignore,omitempty"`
       Bind              map[string]string `json:"bind,omitempty"`      // pointer -> variable
       Vars              map[string]string `json:"vars,omitempty"`      // pointer -> variable
       Templates         map[string]string `json:"templates,omitempty"` // pointer -> text
       Differs           map[string]string `json:"differs,omitempty"`   // pointer -> variable
       Status            *int              `json:"status,omitempty"`
       Exit              *int              `json:"exit,omitempty"`
       Headers           map[string]string `json:"headers,omitempty"`
       ElapsedMinSeconds *float64          `json:"elapsed_min_seconds,omitempty"`
       StderrNotContains []string          `json:"stderr_not_contains,omitempty"`
       Killed            *bool             `json:"killed,omitempty"`
       StdoutClosed      *bool             `json:"stdout_closed,omitempty"`
   }
   ```
   Decoding must not reject unknown members (the schema is the authority, A7).
2. `MatchBody(exp Expectation, actual []byte, env Env, opt Options) (Result, error)`:
   1. Decode expected (`exp.Body`) and actual strictly (T065). Keep an untouched copy of each for step 7.
   2. **bind** (pointer -> variable): the actual subtree must exist; store it in `Result.Bound[variable]`
      (flag it secret by name, T068); it is not compared.
   3. **ignore** (pointers): the actual subtree must exist; it is not compared.
   4. **vars** (pointer -> variable): `Equal(actual[ptr], env.Lookup(variable))` must hold.
   5. **templates** (pointer -> text): the actual value must be a string equal to the text with each
      `{name}` replaced by the variable's value (T068 `ExpandTemplate`).
   6. **differs** (pointer -> variable): the actual value must not `Equal` the variable's value; then
      the variable is rebound to the actual value (README: "the same pointer is also bound").
   After each rule passes for a pointer, copy the actual subtree into the working expected document at
   that pointer (`Set`), so the equality pass treats it as equal. A pointer missing from **actual** is a
   failure (`Mismatch{Pointer, "member missing"}`). Apply rules in exactly this order, and within one rule
   in sorted pointer order. Variables bound by this step's `bind` are visible to its later `vars`,
   `templates` and `differs` (look them up in `Result.Bound` before `env`).
   7. **Equality:** `Equal(workingExpected, actual)`.
   8. **Schema hook:** if `exp.Schema != ""` and `opt.ValidateSchema != nil`, call
      `opt.ValidateSchema(exp.Schema, originalExpected)` and then `(exp.Schema, actual)`; a non-nil error
      fails the match, wrapped so the message names which side failed (`expected` or `actual`). The
      package contains **no schema code**: WP13 passes a callback built on the existing schema compiler.
      If the hook is nil the step is not schema-checked (WP13 must supply it; say so in the doc comment).
3. `Result` is `{Bound map[string]Value}`. It is returned only on success; the caller (WP13) commits
   `Bound` into its variable table only when the whole step matched.
4. Run the OI-44 check (T068) on every value captured by `bind` or rebound by `differs`.

**Files.** `body.go`, `body_test.go`.

**Validation.** Tests for each rule alone and together; a rule on a missing actual pointer fails; an
extra member outside any rule pointer fails; `vars` with a wrong value fails; `differs` with an equal
value fails and with a different value rebinds; the hook receives both documents in the order
expected-then-actual and its error fails the match.

### Subtask T067: Header matching and CLI matching

**Purpose.** The README "Matching an expectation" rules for HTTP and CLI steps (copied below).

**Steps.**
1. HTTP input type: `type HTTPResponse struct { Status int; Header http.Header; Body []byte;
   Elapsed time.Duration }`. `MatchHTTP(exp, resp, env, opt) (Result, error)`:
   - `exp.Status` must equal `resp.Status` (required for HTTP steps; nil is a vector error).
   - README: "`expect.headers` lists headers that must be present with exactly that value, except `*`
     (present) and `=retry_after_seconds` (equal to the body's `retry_after_seconds`)." Header names are
     case-insensitive (`http.Header.Values` with canonical keys). Exact value means one header field
     whose value equals the text byte for byte. For `=retry_after_seconds`, the decoded body must hold a
     top-level integer member `retry_after_seconds`, and the header's value is its decimal text.
   - README: "`Content-Type: application/json` is required on every response and is not repeated."
     Parse with `mime.ParseMediaType`; the media type must be `application/json` (see Risks on params).
   - `elapsed_min_seconds`: `resp.Elapsed` must be at least that many seconds.
   - then `MatchBody`.
2. CLI input type: `type CLIResult struct { Exit int; Stdout, Stderr []byte; Killed bool;
   StdoutClosed bool; Elapsed time.Duration }`. `MatchCLI(exp, res, env, opt) (Result, error)` with the
   three `expect` variants of `cli_step` in `vector.schema.json`:
   - `{"killed": true}` (optionally `stderr_not_contains`): passes only when `res.Killed`; stdout is not
     compared.
   - `{"exit": 1, "stdout_closed": true}`: passes only when `res.Exit == 1` and `res.StdoutClosed`;
     "nothing else" is compared.
   - otherwise `exit` (0, 2 or 3 in the schema) must equal `res.Exit`, and README: "stdout must hold
     exactly one JSON document and one newline, compared with `expect.body`." Require stdout to be the
     bytes of one JSON value followed by exactly one `\n` and nothing else (no second newline, no `\r\n`,
     no leading bytes). Then `MatchBody` on the document.
   - `elapsed_min_seconds` applies to CLI steps too when present.
   - README: "stderr is never compared, except `stderr_not_contains`": each listed string must not occur
     in stderr. On failure report the **index** of the offending entry, never the string or stderr.
3. Export `StderrNotContains(stderr []byte, needles []string) error` for reuse by WP13's
   `stderr_assert` action (R2-6, A15), which resolves variable values into needles; same reporting rule.

**Files.** `http.go`, `cli.go`, `http_test.go`, `cli_test.go`.

**Validation.** Header `*` passes when present and fails when absent; `Allow: POST` passes on exact and
fails on `POST, GET`; `=retry_after_seconds` with body 5 and header `5` passes, header `6` fails;
missing or `text/plain` Content-Type fails; stdout `{"a":1}` without a trailing newline fails, with two
newlines fails; killed and stdout_closed variants; a `stderr_not_contains` hit fails and its message
does not contain the needle.

### Subtask T068: Typed substitutions, argv expansion, OI-44 check, secrets

**Purpose.** README "Running a step", step 1 (Substitute), plus the forms added by A8 and R2-4/A15.

**Steps.**
1. Values and variables:
   ```go
   type Value struct { V any; Secret bool } // V as decoded by T065: keeps the JSON kind
   type Env interface { Lookup(name string) (Value, error) }
   type MapEnv map[string]Value
   func IsSecretName(name string) bool // `(bearer|proof)[0-9]*$` on the last dot-separated part
   ```
   An `Env` (not a bare map) lets WP13 generate secrets and `o.` ids on first use (README "Variables").
   An unknown variable is an error naming the variable, never a value.
2. `Substitute(step any, subst map[string]string, env Env) (any, error)` on the decoded step document.
   Each key is a JSON pointer into the step (`/http/body/to/0`, `/cli/argv/5`, `/harness/args/path`)
   that must already exist (it holds the placeholder). Source forms:
   - `<variable>`: the variable's value, **keeping its JSON kind** (an integer stays a `json.Number`).
   - `sha256:<secret>`: lowercase hex SHA-256 of the secret's UTF-8 string value; the result is a string
     and is not itself secret.
   - `template:<text>`: `ExpandTemplate(text, env)`; each `{name}` (name `[A-Za-z0-9_.-]+`) is replaced by
     the variable's string value, or a number's decimal text; any other kind, or an unknown name, is an
     error. Existing usage: `"template:ab-{launch.c}"`, `"{m.r}/{worker.session}"`.
   - `unix_ms:<variable>` (A8): the variable must be a string in RFC 3339 (`time.RFC3339Nano` parse);
     the result is the integer count of Unix milliseconds as a `json.Number`
     (`2000-01-01T00:00:00.000Z` -> `946684800000`). Sub-millisecond digits are an error, not truncated.
   - `argv:<variable>` - **Narrow-check fix (R2-4, 2026-11-28):** "Expand `argv:<variable>` in place of
     one array element, preserving trailing arguments. Validate the documented join grammar and invoke
     the configured binary directly." Concretely:
     - the pointer must name one element of an array of strings (in practice `/cli/argv/<n>`);
     - the variable's value must be a string; split it on single spaces (`strings.Split(s, " ")`); an
       empty token (double, leading or trailing space) is an error;
     - validate the join grammar from surfaces.md "Choices": `agent-bus session join` followed by
       flag/value pairs, flags only from `--conversation`, `--project`, `--role`, `--from-intent`, each at
       most once, every value non-empty and not starting with `--`; anything else is an error that
       names the offending token position (not its text);
     - replace that one element with the tokens and keep every element after it, so
       `["<choice>", "--json"]` with `/cli/argv/0` becomes
       `["agent-bus","session","join","--conversation","C","--project","P","--role","R","--from-intent","I","--json"]`;
     - no shell is involved anywhere. The leading `agent-bus` token stays in argv[0]; WP13 replaces it
       with the configured binary exactly as for every CLI step. State this split in the doc comment.
   Ordering: resolve every pointer against the **unexpanded** step; apply all non-`argv:` entries first,
   then `argv:` entries in descending index order so lower indices stay valid.
3. **OI-44 run-time check.** A value the server minted never contains the literal infix `example`.
   For every string value captured by `bind` or rebound by `differs` (T066), if it contains `example`,
   fail with `Mismatch{Pointer, "server-minted value contains the reserved infix \"example\" (OI-44)"}`
   (no value in the message). `Options.NotMinted func(variable string) bool` lets the caller exempt a
   variable that binds an echoed input rather than a minted value; default nil means no exemption.
4. Secrets: `Result.Bound` values are flagged with `IsSecretName`. No function in the package prints,
   logs or formats a value whose `Secret` is true; `Value` implements `fmt.Formatter`/`String()` as
   `<secret>` when secret, so an accidental `%v` cannot leak.

**Files.** `value.go`, `subst.go`, `subst_test.go`.

**Validation.** Integer variable substitutes as a number (re-encoded JSON shows `5`, not `"5"`);
`sha256:` of a known string gives the known digest; `unix_ms:` of `2000-01-01T00:00:00.000Z` is
`946684800000`; the A15 argv example above; a choice with a double space, an unknown flag, or a
non-`session join` command fails; a bound `s-example...` value fails OI-44 and an exempted one passes;
`fmt.Sprintf("%v", secretValue)` does not contain the secret.

### Subtask T069: testdata and table tests, including a wrong expected body that must fail

**Purpose.** FR-013's acceptance: "a self-test vector with a wrong expected body must fail". Each rule
gets a passing case and a failing negative control.

**Steps.**
1. Create `internal/contracttest/match/testdata/cases.json`: an array of
   `{"name", "kind": "body"|"http"|"cli"|"subst", "expect", "actual", "vars", "want": "pass"|"fail",
   "reason_contains"}`, where `actual` for http/cli is the input struct in JSON form and `vars` values
   carry their JSON kind. Drive it from one table test, plus Go-only tests where JSON is awkward.
2. Include at least:
   - **`wrong-expected-body`**: a realistic success envelope
     (`{"status":"ok","code":"ok","message":"The operation completed.","data":{...},"next_step":null,"warnings":[],"exclusions":[]}`)
     with one changed value in `expect.body`; `want: fail`, pointer named in the reason;
   - extra member, missing member, array order, number `1` vs `1.0` (pass);
   - every rule (bind, ignore, vars, templates, differs) passing and failing, and the rule-order case
     where `bind` feeds a later `vars` in the same step;
   - header `*`, exact, `=retry_after_seconds`, Content-Type missing;
   - CLI stdout framing, killed, stdout_closed, stderr_not_contains;
   - `unix_ms:`, `argv:` (pass and the three grammar failures), OI-44 fail and exemption.
3. **Secret-leak test:** a case where a variable named `worker.session_bearer` holds a sentinel and the
   body mismatches at that pointer; assert `!strings.Contains(err.Error(), sentinel)`. Repeat for
   `StderrNotContains` and an `argv:` grammar error.
4. Testdata hygiene: only placeholder-style values (`example-project`, `bus.example.test`, `s-...`
   ids). No host, account or path from any real machine. Only server-minted test values that are meant
   to pass OI-44 must avoid the infix `example`.
5. Tests must be OS-neutral (no paths, signals or processes) so they pass on Linux, macOS and Windows
   (NFR-001).

**Files.** `testdata/cases.json`, `cases_test.go`, plus the per-file tests above.

**Validation.** `GOTOOLCHAIN=go1.27.4 go test ./internal/contracttest/match/...` passes, and mutating
the `wrong-expected-body` case to `want: pass` makes the test fail (try it locally, then revert).

## Acceptance criteria

1. `GOTOOLCHAIN=go1.27.4 go vet ./...` passes.
2. `GOTOOLCHAIN=go1.27.4 go test ./...` passes (includes `./internal/contracttest/match/...`).
3. `GOTOOLCHAIN=go1.27.4 go test ./internal/schemacheck/...` passes (untouched by this WP).
4. `GOTOOLCHAIN=go1.27.4 go run ./cmd/hygiene` reports no hits (the operator may supply a private
   pattern list with `--patterns <file>`; never print or copy that file's contents).
5. `go list -deps ./internal/contracttest/match | grep -c 'internal/contracttest/model'` prints `0`, and
   the package imports only the standard library (no new module in `go.mod`, NFR-005).
6. The `wrong-expected-body` case exists and fails (FR-013 negative control).
7. Rule order is exactly bind, ignore, vars, templates, differs, then equality, then the schema hook,
   with a test proving `bind` precedes `vars` within one step (R6).
8. No error string produced by the package contains a string value from a body, stderr, or a secret
   variable; the secret-leak tests pass.
9. **Narrow-check fix (R2-4, 2026-11-28):** `argv:<variable>` expands in place of exactly one array
   element and keeps the arguments after it; the documented join grammar is validated; the configured
   binary is called directly (no shell; `agent-bus` left in argv[0] for WP13 to replace). Test:
   `/cli/argv/0` in `["<choice>", "--json"]` expands to the join tokens followed by `--json`.
10. `unix_ms:` (A8) and the OI-44 check (A4) have passing and failing tests.
11. Nothing outside `internal/contracttest/match/` changed (`git diff --name-only feat/slice-1-contracts`).
12. No `validate --files` run is required: WP12 owns no package file (A14).

## Definition of Done

- All acceptance criteria hold on the lane worktree.
- Each subtask is marked complete with
  `spec-kitty agent tasks mark-status <Txxx> --status done` (T065, T066, T067, T068, T069); that is the
  completion evidence.
- Exported identifiers have doc comments that state the README rule they implement, so WP13 can wire
  them without reading this prompt.
- Commits are scoped to the owned path and end with your harness's attribution line.

## Risks

- **No fragment file is owned.** The brief's standard text says to raise change requests in
  `fragments/WP12-freeze.md`, but WP12's `owned_files` is only `internal/contracttest/match/**` and it
  owns no freeze id. Raise any change request in the review handoff note instead (see Owned files).
- **`argv:` text not yet in the README.** WP01 writes it in a README fragment in parallel. If WP01's
  grammar wording differs from this prompt (for example it also admits the awaiting-approval
  `agent-bus project configure ...` command), follow this prompt and flag the difference for the lead.
- **`differs` rebinding.** README says "the same pointer is also bound" without naming the variable.
  Real vectors (`store.json`: `bind` then `differs` then `vars` on `gen.before`) read best as "rebind the
  same variable"; implement that and note it in the doc comment.
- **OI-44 false positives.** A `bind` may capture an echoed input (e.g. `example-project`) rather than a
  minted value. The `NotMinted` option and string-scalar-only scope keep this narrow; WP13 decides the
  exemption list.
- **Content-Type parameters.** The README requires `application/json`; it does not say whether
  `; charset=utf-8` is allowed. Accept parameters on the media type and say so in the doc comment;
  revisit if WP09's text pins it.
- **Expected-side pointers.** If a rule pointer is absent from `expect.body` but its parent exists,
  `Set` inserts the member; if the parent is absent too, fail as a vector error naming the pointer.
- **Lean rule.** Do not build pending logic, HTTP clients or process runners here; that is WP13.

## Reviewer Guidance

Per-WP gate (plan "Per-WP gate", adapted by A14 for a runner WP):
1. `go vet ./...` and `go test ./...` pass.
2. No `contract-test validate` step applies (WP12 owns no package file); instead confirm the package
   does not import `internal/contracttest/model` and uses only the standard library.
3. The WP touched only `internal/contracttest/match/**`.
4. WP12 owns no freeze row; confirm the OI-44 check, `unix_ms:` and the R2-4 `argv:` expansion each
   have a test that fails on a wrong input.
5. Hygiene passes on the changed files.

Also check: rule order matches R6 exactly; the `wrong-expected-body` case fails; no error path formats a
string value or a secret; `Equal` treats `1` and `1.0` as equal and rejects extra members.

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
