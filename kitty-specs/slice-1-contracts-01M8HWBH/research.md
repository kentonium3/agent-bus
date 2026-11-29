# Research: Slice 1 contract freeze

Each entry gives the decision, the rationale, and the alternatives considered.

## R1. `abs_path` without a counted repeat over 1000 (FR-014)

- **Decision.** `"abs_path": {"type": "string", "maxLength": 4096, "pattern": "^/[^\\r\\n  ]*$"}`.
  - In the JSON file, ` ` and ` ` are JSON escapes, so the decoded pattern holds the literal
    U+2028 and U+2029 characters.
  - `\r` and `\n` are regex escapes.
  - `maxLength` counts code points, so 4096 equals the old `/` plus 0 to 4095 characters.
- **Rationale.**
  - ECMA-262 `.` excludes exactly `\n`, `\r`, U+2028 and U+2029, so the class keeps the meaning of the
    old `.`.
  - Go RE2 caps counted repeats at 1000, and it does not accept the `\uXXXX` regex escape. Literal
    characters in a class are valid in both dialects.
  - The shim in `internal/schemacheck` then becomes dead code and is deleted.
- **Alternatives.**
  - Keep the shim. Rejected: it is a special case keyed on one exact string, and it breaks silently if
    the pattern is edited.
  - Write `\x{2028}`. Rejected: that is RE2-only and invalid in ECMA-262.

## R2. Regex dialect in general

- **Decision.** Package patterns must be valid in both ECMA-262 and RE2. The Go validator compiles them
  with Go `regexp` through the library's default engine and reports any compile failure as an error.
- **Rationale.** The phase-4 server is Go, so a pattern RE2 cannot compile is unimplementable.
- **Alternatives.** An ECMA regex engine module. Rejected under NFR-005.

## R3. Validation without retrieval (FR-011 check 2)

- **Decision.** Build a loader map from every `*.schema.json` under the package's `schemas/`, keyed by
  `$id`. Any URL not in the map is an error, so a remote `$ref` fails with "no local schema". The
  2020-12 metaschema is the copy bundled with `santhosh-tekuri/jsonschema/v6`, so no fetch is needed.
- **Rationale.** This matches the Python validator's registry with retrieval disabled, and it gives
  NFR-004 zero network requests.
- **Alternatives.** An HTTP loader with an allowlist. Rejected, because nothing needs it.

## R4. The eight checks, as the package README states them

1. Each schema validates against the 2020-12 metaschema.
2. Every `$ref` resolves inside the local registry.
3. Every vector and fixture file validates against `vector.schema.json`.
4. Every request instance, expected envelope and stored record validates against the schema it names.
5. A record marked `schema_valid: false` fails its schema.
6. Every code is consistent with `catalogue.json`: status, message, next-step text, HTTP status and exit
   code.
7. The coverage rules hold (README "Coverage rules").
8. Every variable is defined before use: by `bind`, `on_launch`/`read_file`/`set_time` `into`, fixture
   variables, or `read_attempt`.

The index check comes on top: every vector id appears in exactly one `contract-tests.md` table row, and
every row names an existing id.

- **Decision.** WP11 implements exactly these, with one Go test per negative control (FR-012). The README
  wording is the specification. When the README and the old tool disagree, the README wins, and the
  difference is recorded in WP11's fragment.
- **Rationale.** C-003: this repository is the single source of truth.

## R5. The runner's `pending` semantics (FR-013, F6)

- **Decision.** Results are `passed`, `failed` or `pending`, and the exit code is 1 only when some vector
  is `failed`. A vector is `pending` when it hits the first step the runner cannot execute, with the
  reason as the first such step's class:
  - `no-target` (neither `--cli` nor `--server`);
  - `managed-only` (external mode, but the fixture chain starts the server);
  - `harness:<action>`, for `fake_provider*`, `fake_terminal*`, `relay*`, `proxy_*`, `fault_injector`,
    `reboot_client`, `attempt_files_assert`, `rule_sweep_hold`, `provider_*` and `attach_restart`;
  - `store` (for `store` and `store_write` steps);
  - `os:<goos>` (for a signal step on Windows).

  The `pending` decision is made before any step runs, by a static scan of the fixture chain and the
  vector, so a vector never half-runs and then reports `pending`. With no target, every slice-1 vector
  is `pending: no-target`, because every fixture chain starts with the `root` fixture's
  `controller configure`.
- **Rationale.** P6: never claim more than was verified. A static scan also keeps the phase-3 run cheap
  and deterministic.
- **Alternatives.** Run until the first unsupported step. Rejected: it gives partial side effects and a
  misleading result.

## R6. Matching rule order (FR-013)

- **Decision.** Apply `bind`, `ignore`, `vars`, `templates`, then `differs`, in that order, to
  JSON-pointer subtrees. Then compare with exact structural equality: object member sets, array length
  and order, and JSON number equality on decoded values (`json.Number` compared as a decimal string
  after normalisation). After the comparison, validate both expected and actual against
  `expect.schema`.
- **Rationale.** This is the README order. Exact equality matches "no extra members".
- **Alternatives.** None. The README fixes it.

## R7. Self-test isolation (FR-013)

- **Decision.** Self-tests run against `httptest.NewTLSServer` and a tiny CLI double. The double is built
  from `internal/contracttest/run/testdata/fakecli` with `go build` into `t.TempDir()`, or run with
  `go run`, so it works on Windows. They use their own minimal vectors with their own fixture set, not
  the real package.
- **Rationale.** This keeps the runner's correctness independent of the package's semantics, and avoids
  POSIX-only behaviour.

## R8. Where the gates live (SC-001, SC-006, FR-016)

- **Decision.** Go tests in `internal/contracttest/gates` that read the real tree from the module root.
  - The freeze-id list is embedded from the spec.
  - The scope gates are regex scans over `docs/design/slice-1-contracts/`.
  - The FR-016 check finds every line in `data-model.md` and `slice-plan.md` that matches, case-insensitively,
    `reverse\s+export|rolling_back` across line wraps, and requires that its enclosing passage begins with the exact note.
    A passage is the nearest preceding heading, or for a table, the line before the table.
  - Each gate has a seeded positive control under `testdata/`, so that it is not vacuous (FR-008).
- **Rationale.** These tests run on all three operating systems through the existing `go test` step, with
  no shell scripts to port.

## R9. The slice-4 package is deferred (F1)

- **Decision.** `validate --deferred` runs every check, prints each error prefixed `warning:`, prints the
  counts, and exits 0. CI runs it on `slice-4-contracts`.
- **Rationale.** Changes to the slice-1 shared schemas must not force slice-4 rework now.

## R10. Supply chain

There is no dependency change, so the `DIRECTIVE_051` controls do not apply. The existing
`santhosh-tekuri/jsonschema/v6` v6.0.3 is pinned in `go.sum`, and no adversarial-squad pass is
required, because no security-impacting dependency decision is made.

## Round-1 review

The post-plan review amendments in plan.md (A5, A7, A8 and N3) refine R3, R5 and R8. Where they differ,
plan.md wins.
