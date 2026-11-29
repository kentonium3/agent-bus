# Data model: Slice 1 contract freeze

This mission has no persisted data of its own. These are the runner's in-memory model and the formats of
the freeze artifacts. The contract package's own data model (stored record families, schemas) is
`docs/design/slice-1-contracts/` and is not restated here.

## Runner command line

```text
contract-test validate [--deferred] <pkg>
contract-test run (--cli PATH [--listen-host HOST] | --server URL) [--only ID[,ID...]] [--json] <pkg>
```

- **Managed mode (`--cli PATH`).** `PATH` is the `agent-bus` binary under test. It plays three roles:
  server (`controller run`, started by `server_start`), CLI and wake channel. The runner runs each
  vector's fixture chain with a fresh bus root, and binds `server.listen` to a free port on
  `--listen-host` (default `localhost`). It starts and stops only processes it started.
- **External mode (`--server URL`).** An already-running bus. A vector whose fixture chain starts a
  server is `pending: managed-only`.
- **Neither flag.** Every vector is `pending: no-target`. This is the phase-3 CI run (SC-004). Giving both flags is a usage error (exit 2).
- **CLI connections.** The CLI's `connect` points at the runner's relay endpoint. With no relay action
  armed, the relay is a transparent pass-through that preserves the TLS origin and trust root, so the
  connection is still verified. Relay actions themselves are `pending: harness:relay` in phase 3.
- **Exit codes.** `validate` exits 0 or 1, and with `--deferred` it always exits 0. `run` exits 1 only
  when some vector is `failed`, and 2 on a usage error.
- **Output.** Human-readable text by default. `--json` gives one JSON document with the per-vector results
  and the counts (`passed`, `failed`, `pending`).

## Model (package `internal/contracttest/model`)

| Type | Fields | Notes |
|---|---|---|
| `Package` | `Root`, `Catalogue`, `Schemas map[$id]Schema`, `Fixtures map[name]Fixture`, `Suites []Suite`, `Index map[vectorID][]IndexRow` | Loaded once. `$id` keys come from the files, never from the network. |
| `Catalogue` | `Codes []CodeEntry` (wire order; indexed by code after decoding), `Warnings []WarningEntry` | `CodeEntry`: code, status, exit, `http` (`[]int` or null, as in `catalogue.json`), retry, message, next_step, owner. |
| `Fixture` | `Name`, `Extends *string`, `Steps []Step`, `Vars` | The chain is resolved by `Extends`, and a cycle is an error. |
| `Suite` | `File`, `Suite`, `Title`, `Surface`, `Setup`, `Vectors []Vector` | One per `vectors/*.json`. |
| `Vector` | `ID`, `Title`, `Cites []string`, `Setup *string`, `CI *bool`, `Steps []Step` | `Setup` overrides the suite setup. `ci: false` is a rehearsal. |
| `Step` | exactly one of `HTTP`, `CLI`, `Harness`, `Store`, `StoreWrite`; plus `Subst map[pointer]source`, `Expect *Expect` | Decoded after schema validation into types derived from `vector.schema.json`. Members the schema allows (`request_schema`, `note`, and so on) are kept, and unknown members are not rejected by the decoder, because the schema is the authority. A step's `http` member is always an object. |
| `Expect` | `Status`, `Exit`, `Headers`, `Body json.RawMessage`, `Schema`, `Bind`, `Ignore`, `Vars`, `Templates`, `Differs`, `StderrNotContains`, `ElapsedMinSeconds`, `Killed`, `StdoutClosed` | Store-step fields: `Bucket`, `Family`, `Where`, `KeyParts`, `Count`, `Records`. |
| `Vars` | `map[string]Value` | `Value` keeps the JSON kind, so an integer substitutes as an integer. Secret values are flagged and never printed (P11). |

## Results

| Type | Fields |
|---|---|
| `VectorResult` | `ID`, `File`, `Outcome` (`passed`, `failed` or `pending`), `Reason` (for pending: `no-target`, `managed-only`, `harness:<action>`, `store`, `os:<goos>`; for failed: step index and message) |
| `ValidateReport` | `Schemas`, `Files`, `Vectors`, `Steps`, `Instances` (counts), `Errors []Finding`, `Deferred bool` |
| `Finding` | `File`, `Pointer`, `Check` (1 to 8, or `index`), `Message` |

**Invariant.** A `VectorResult` is `passed` only if every step of its fixture chain and of the vector
executed and matched. A vector that contains any step the runner cannot execute is decided `pending`
before execution (research R5).

## Freeze row (`freeze.md` and fragments)

```markdown
| Id | Status | Disposition | Location |
|---|---|---|---|
| R-21 | closed | Confirmation persisted only after the nonce comparison | surfaces.md "The wake channel"; vector `attach-wrong-nonce` |
```

- **Id** is `R-nn` or `OI-nn` and must be in the spec's Freeze Id List.
- **Status** is `closed` or `retired`.
- **Disposition** is one line, with no links.
- **Location** is the file and section, or the vector or schema id. It is required when the status is
  `closed`, and when the status is `retired` it holds the reason's target, such as "slice 5". For R-16 it
  is "outside this repository".
- **Invariant.** One row per id across all fragments, and in `freeze.md` exactly the 61 ids.

## Fragment (`docs/design/slice-1-contracts/freeze/WPnn.md`; superseded by plan amendment A14, 2026-11-28: fragments live under `docs/design/slice-1-contracts/fragments/<WP>-*`)

```markdown
# WPnn freeze fragment

## Rows
<freeze rows table, as above>

## Known-red
- `vectors/cli-start.json`: references moved seat schemas until WP03 (WP02 only)

## Change requests
- CR-WPnn-1 | target: `surfaces.md` "Transport" (owner WP09) | change: <one paragraph> | reason: <id>
```

WP14 records each change request in `freeze.md` under "Applied change requests", as applied or
rejected with a one-line reason, and then deletes `freeze/`.

## Ownership map (lifecycle of a file during the mission)

```mermaid
stateDiagram-v2
    [*] --> Wave1Owner: WP01 or WP02 or WP11 or WP12
    Wave1Owner --> Wave2Owner: wave-1 WP merged (for example store.json moves from WP02 to WP10)
    Wave2Owner --> WP14: change requests only
    WP14 --> Frozen: gates green
```
