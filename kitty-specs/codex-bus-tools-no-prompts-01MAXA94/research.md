# Research: Codex uses the bus tools without per-command approval

Mission `codex-bus-tools-no-prompts-01MAXA94`. Planning research, 2026-12-28, on the mission
branch at base `1fbd861f`. All file:line references are to that tree. Inputs: `spec.md`, the
agent-bus#429 findings and the approval-mode probe (both outside the repository, summarised in the spec's
*Settled facts*).

Security property of the mission: **pre-approval** (which bus tools Codex runs without asking
the operator). Decisions A and C change or bound it; B, D and E support it.

---

## A. readOnlyHint ruling per tool (FR-010)

### What the code does

- Every bus tool except the two join tools is served by the CLI client against an HTTP
  operation (`internal/cli/commands.go:285-371`, `internal/cli/slice2.go:6-10`). Ten of the 22
  are `GET`s with a session bearer: `message.read`, `message.plan`, `message.delivery`,
  `work.read`, `project.roster`, `session.status`, `governance.inspect`, `governance.status`,
  `program.status`, `wake.status`. The other twelve, `wake.configure` included, are keyed
  `POST`s.
- **Every session `GET` renews the session's lease on the server.** `internal/api/pipeline.go:116`
  sets `renewRead := get && !scanning && !operation.PureRead && !admit`, and
  `pipeline.go:405-406` calls `h.renewRead(call)`, which runs
  `membership.(*Service).RenewRead` (`internal/api/renew.go:46-50`,
  `internal/membership/renew.go:18-21`): the session record's revision, generation and
  `updated_at` advance and the lease window moves (`renew.go:29-48`). A held poll
  (`message_read` with `wait_seconds`) renews when it returns items (`pipeline.go:203-206`).
  The only operation exempt is `seat.status`, marked `PureRead` (`internal/api/run.go:160`;
  `op.go:108` "skip lease renewal"), and no tool serves it.
- The renewal is designed behaviour, not incidental: README "Known limits" says a joined Codex
  session "has no heartbeat: its lease is renewed by its own reads, so an idle one lapses to
  away" (`README.md`, Codex bullets). Other participants see its effect: the session stays live
  in `session.status`, `project.roster` and `wake.status` instead of going away.
- Authorisation can also apply due transitions (lapses) on any call
  (`pipeline.go:117-122`, "Authorization applied what was due").
- **Cursor:** no read advances it. `message.read` only loads the stored cursor
  (`internal/messaging/read.go:93`); only `message_ack --cursor` raises it
  (`commands.go:320`).
- **Delivery handover:** `message.read` returns `deliveryView(d)` projections and writes no
  delivery (`read.go:29-97`); the `handover` member it shows is a read of existing state.
  Handover changes are `message_reconcile` (POST) and `wake.handover_*` (no tool).
- **Client files:** a `GET` is not keyed (`define(..., false, ...)` at `commands.go:319-370`),
  so it writes no attempt record; the bearer store is read without the write lock
  (`internal/cli/bearers.go:80-94`). The policy cache is written only on writes
  (`internal/cli/policycache.go:104-106`, `writeRun.cachePolicy`). Probe 2 of agent-bus#429 confirms the
  reads pass every local check inside the read-only sandbox.
- **Presence/observation:** no read records presence. `wake.status` declares
  `RenewOnSuccess` for a session (`internal/status/wake.go:21-29`), but that rule is applied
  only to `POST`s (`pipeline.go:490-493`); its renewal comes from the read path above.

### The two candidate rules, per tool

| Tool | Method | Server write on a normal call | Client write | R1: any durable write counts | R2: lease renewal is liveness bookkeeping |
|---|---|---|---|---|---|
| message_send, message_reply, reply_to_bus | POST | message, deliveries, retry record, lease | attempt record, bearer lock | no hint | no hint |
| message_ack | POST | delivery consumption, cursor, lease | attempt record | no hint | no hint |
| message_reconcile | POST | delivery consumption/handover facet, lease | attempt record | no hint | no hint |
| work_assign, work_begin, work_defer, work_finish, work_cancel | POST | obligations, deliveries, lease | attempt record | no hint | no hint |
| governance_acknowledge | POST | acknowledgement, lease | attempt record, policy cache | no hint | no hint |
| wake_configure | POST | wake preferences, lease | attempt record | no hint | no hint |
| message_read | GET | lease renewal (non-empty held poll or plain read) | none | no hint | **true** |
| message_plan, message_delivery, work_read | GET | lease renewal | none | no hint | **true** |
| project_roster, session_status | GET | lease renewal | none | no hint | **true** |
| governance_inspect, governance_status, program_status | GET | lease renewal | none | no hint | **true** |
| wake_status | GET | lease renewal | none | no hint | **true** |
| join_form, join_acknowledge | local | (unchanged, D134: all four hints false) | bearer store | unchanged | unchanged |

R1 gives no new hint. R2 gives `readOnlyHint: true` to ten tools.

### Decision A

- **Decision:** rule **R1**. A tool gets `readOnlyHint: true` only if a normal call makes no
  durable write anywhere, server or client. Lease renewal counts. Under R1 no bus tool gets the
  hint; the descriptors stay exactly as D134 froze them (only the join tools carry
  `annotations`, all four hints false).
- **Rationale:** the MCP definition is "the tool does not modify its environment". The renewal
  is a durable write (revision, generation, `updated_at`, lease window) and is visible to every
  other participant: it is the only thing that keeps an attended Codex session from lapsing to
  away. Calling such a tool read-only would tell a client that honours the hint something
  false. The spec says "if in doubt, no hint", and FR-010 says a tool that changes any of these
  does not get the hint. The hint has no effect on the outcome this mission is for: `approve`
  runs a tool whatever its hint (probe table), so the 21 tools run with no prompt either way.
- **Consequences:** no change to the frozen slice-4a `mcp-tools.schema.json` descriptors for
  annotations, to `tools.go` `frozenToolDescriptors` for annotations, or to
  `internal/wake/tools_test.go:56-62`, which already pins "only the join tools carry
  annotations" and becomes the ratchet for this ruling. `internal/wake/testdata/tool-schema-bundles.json`
  holds only input and output schemas (`tools_test.go:69-105`), so annotations never touch it.
- **Alternatives considered:** R2 (ten read tools get the hint). Rejected: it labels a
  liveness write as no write, and gives nothing on Codex once `approve` is written. A middle
  rule ("only renewal a caller cannot avoid") was considered and rejected for the same reason.
- **Revisit when** an operation becomes `PureRead` and a tool serves it, or MCP defines a hint
  for idempotent bookkeeping.
- **Ruling needed:** FR-010 is tagged "no-op passable: no". Under R1 its delivery is the
  recorded ruling (D136) plus the existing ratchet test, and no descriptor changes. The lead
  confirms that this satisfies FR-010, or rules R2.
- **Ruled 2026-12-28 (post-plan r1 fold 1): R1.** An interim R2 ruling was reversed after the
  post-plan review: under R2 the hint would remove the Codex prompt for the ten read tools
  outside the installer's list (on every existing install at binary upgrade, before configure
  runs, and under an operator's `auto` or `writes`). Pre-approval stays one control, the
  installer's list. FR-010 is delivered by this ruling in D136 and the ratchet above.

---

## B. FR-011 refusal shape

### Where a client write maps an I/O failure to `unsafe_location`

All in `internal/cli` unless named. `unsafeLocation(role)` is `config.go:70-72`.

| Site | Write that fails inside Codex | Role today |
|---|---|---|
| `bearers.go:116-119` `withBearersLockedThen`: `platform.Lock(path)` | open O_RDWR or create of the bearer-store lock (read-only bind) | `bearer_store` |
| `bearers.go:110` `ensureDirectory(l.configDir, "config")` -> `config.go:103-107` | mkdir of a missing client config dir | `config` |
| `bearers.go:130-133` `syncAttemptDirectory` | fsync of the dir | `bearer_store` |
| `bearers.go:151` `saveBearerStore` (`platform.WriteAtomicStrict`) | temp create, rename | raw error today (not a refusal) |
| `policycache.go:13-29` `stateFile(..., writing=true)` -> `ensureDirectory` | mkdir of the state dir or a role dir | the role (`attempts`, `attach`, `policy`, `channel`, ...) |
| `attempts.go:136-145` `writeRecord` | attempt record write | `attempts` |
| `attempts.go:169-179` `lockAttemptWithin` | attempt lock create | `attempts` |
| `attempts.go:195-198` `settle` (`unlinkAttempt`) | unlink | `attempts` |
| `attempts.go:120-125` `confirmAttempt`, `secrets.go:383-386` `savePredecessor` | fsync, write | `attempts` |
| `attach_hold.go:19-32` `HoldConversation` (also the Codex mode hold, `internal/wake/codex.go:49`) | attach lock create | `attach` |
| `attach_wait.go:88-101`, `:106-117` | wait file write, remove | `attach`, `attempts` |
| `enroll_request.go:186-195` `putEnrollRequest`, `:210-213` remove | write (raw error), remove | raw error, `enroll_request` role |
| `config.go:180-200` `WriteConfig` | write (raw error) | raw error |
| `policycache.go:67-79` `writePolicy` | write (raw error) | raw error |
| `secrets.go:796` `withChannelLock(writing=true)` | lock create | `channel` |

Check sites (`checkLocation`, `checkPath`, `checkProvisioningPath`, `ReadOwnerFile` failures,
decode failures) are **not** write sites and keep `unsafe_location` exactly.

*Post-plan r1 fold 2 (2026-12-28): the table above is the survey, not the change.* The new
code is raised only at the bearer-store rows (lock, config-dir mkdir, `saveBearerStore`), the
attempt-store rows (`writeRecord`, `newReference`'s directories, `lockAttemptWithin`) and
`WriteConfig`, and only under a `Local` marked as a participant's. *(Post-plan r2 N3,
2026-12-28: `WriteConfig` is cut; no marked operation reaches it. Role `config` stays through
the config-directory create at `bearers.go:110`.)* The attach, enrol-request,
policy and channel rows, fsync and unlink keep what they return today. `ensureDirectory` is
reached by every `stateFile(..., true)` caller (seat, launcher, status line, Claude), which is
why the mark is on the `Local` and not in `stateFile`. See plan.md *Post-plan review r1
folds*, item 2, for the operation list, the unchanged callers and the consumer trace.

### Telling a refused write from an unsafe location

- The ownership and mode checks fail with a `*os.PathError` wrapping **`os.ErrPermission`**
  (`internal/platform/owner_unix.go:145`, also `:110`, `:120`, `:130`; Windows
  `owner_windows.go:183-310`). `errors.Is(syscall.EACCES, fs.ErrPermission)` is also true, so
  **`errors.Is(err, fs.ErrPermission)` cannot be used**: it would reclassify a wrong-owner or
  wrong-mode file as "not writable" and break C-004.
- The classifier matches the **errno** instead: `errors.As(err, &errno)` with
  `errno` a `syscall.Errno` equal to `EROFS`, `EACCES` or `EPERM`. `os.ErrPermission` is an
  `errors.New` value, never a `syscall.Errno`, so a check failure never matches. A symlink
  (`O_NOFOLLOW` -> `ELOOP`), a directory in place of a file (`EISDIR`) or a FIFO (check failure)
  stays `unsafe_location`.
- Every existing location is owner-checked before it is opened for write
  (`checkProvisioningPath` before `platform.Lock`, `bearers.go:113-115`; `ensureDirectory` checks
  after creating, `config.go:103-107`; `stateFile` checks the leaf, `policycache.go:27-29`), so an
  `EACCES` at the write means the location passed every safety check and the file system or a
  sandbox denied the write. That is the agent-bus#429 case.
- **Windows is left unchanged** (keeps `unsafe_location`): `ERROR_ACCESS_DENIED` is also what a
  rename over a file another process holds open returns, so it does not identify a read-only
  location. Windows is untested in the spec. Recorded as a known limit.

### Options

1. **New catalogued code** `location_not_writable`: own message and next step. 
2. **`reason` on `unsafe_location`** (for example `reason: not_writable`), as `codex_config` does.

Facts that decide it:

- The next step is fixed per code: the client rejects a reply whose `next_step.text` is not the
  catalogue text for its code (`internal/cli/client.go:285-286`), and the envelope pins it per
  code (`envelope.schema.json`, the `unsafe_location` clause: "Repair or move data.path, then
  re-run."). A reason cannot give the case its own next step, and these refusals carry no
  `data.path`, so the existing text points the reader nowhere.
- The spec requires a code other than `unsafe_location`: US3 scenario 1 ("not
  `unsafe_location`") and SC-003 ("never reports `unsafe_location`").
- A reason would change the frozen `refusal_data.reason` enum in `schemas/common.schema.json`,
  and the hosted `seat.start` validator requires exactly one `role` member in an
  `unsafe_location` reply (`client.go:304-315`).

### Decision B

- **Decision:** a new catalogued code **`location_not_writable`**: status `refused`, exit 2,
  `http` null (client-local, never sent by the server), `retry` false, owner `cli`.
  - Message: "A client directory could not be written: the file system is read-only or write
    access is denied."
  - Next step: "From a sandboxed agent such as Codex, use the agent-bus MCP tools; otherwise ask
    the operator to make the client directory in data.role writable, then re-run."
    *Reworded 2026-12-28 (post-plan r1 note 12; `data.role` names a role, not a directory):*
    "From a sandboxed agent such as Codex, use the agent-bus MCP tools; otherwise ask the
    operator to make the client config or state directory writable (data.role names the part
    that failed), then re-run."
  - `data`: `{"role": <role>}`, the same role vocabulary as `unsafe_location` for that site.
    No path, no file name, no value (NFR-003).
- **Mapping:** one helper next to `unsafeLocation` in `internal/cli/config.go`,
  `writeRefusal(role string, err error) error`: `location_not_writable` when the error carries a
  write-denied errno (Unix: EROFS, EACCES, EPERM), else `unsafeLocation(role)`. It replaces
  `unsafeLocation(role)` only at the write sites in the table above. At the four raw-error
  write sites (`saveBearerStore`, `WriteConfig`, `putEnrollRequest`, `writePolicy`) it maps only
  a write-denied errno and returns any other error unchanged, as today.
  *Narrowed 2026-12-28 (post-plan r1 folds 2 and 5):* the helper also requires the
  participant mark on the `Local`, and sees only the errno of the mutating call (open for write
  or create, mkdir, rename, write), never a `Stat`/`Lstat` or check error. It applies at the
  bearer store, the attempt store and `WriteConfig` only; `putEnrollRequest` and `writePolicy`
  are unchanged. At the two raw-error sites kept (`saveBearerStore`, `WriteConfig`) a
  non-matching error is still returned unchanged.
  *Narrowed 2026-12-28 (post-plan r2 N3):* `WriteConfig` is not a leaf site; the only raw-error
  site kept is `saveBearerStore`.
- **Rationale:** P6 (a catalogued code and a next step that is true for the case), the spec's
  acceptance text, and the least change to frozen shared schemas.
- **Alternatives considered:** a reason on `unsafe_location` (rejected above); reusing
  `staging_io_failed` (install-owned, wrong message, retry true).
- **Coverage (the main contract risk).** `internal/contracttest/validate/coverage.go:62-102`
  requires every code listed in a CLI response schema to be asserted by at least one CLI
  vector; a delegation does not satisfy that loop, and Go-test delegations are limited to the
  join codes (`internal/contracttest/gates/delegation_test.go:31-34,124-126`). A vector can
  produce the code portably on Unix: `make_dir` a parent with mode `0500`, point the actor's
  state dir (`XDG_STATE_HOME` through the CLI step's `env`, `internal/contracttest/run/cli.go:60-110`)
  at a missing child of it, and run a keyed write: creating the state dir fails with `EACCES`.
  An unmapped directory mode is skipped on Windows by preflight (`os:windows`,
  `internal/contracttest/run/preflight_test.go:30-40`), which matches the Unix-only mapping. If the
  runner cannot route the actor there, the fallback (a gate change admitting a seam Go test)
  needs a ruling; see plan *Open rulings*.
- **Which response schemas list the code:** every CLI response schema whose command reaches a
  reclassified write site (all keyed writes; `enroll.advance`, `session.join`, `session.refresh`,
  `session.leave`, `governance.acknowledge`; `attach`/wake schemas that hold the conversation).
  Read commands do not write and do not list it. Where a path is unclear, list the code: a
  listed code that is never returned is harmless, a returned code that is not listed breaks the
  contract.
  *Replaced 2026-12-28 (post-plan r1 fold 2):* exactly the 12 slice-1 schemas of the marked
  operations: `message.send`, `message.reply`, `message.ack`, `message.reconcile`,
  `work.assign`, `work.begin`, `work.defer`, `work.finish`, `work.cancel`,
  `governance.acknowledge`, `enroll.advance`, `session.join`. No slice-4, slice-4a, slice-5 or
  slice-6 schema, and not slice-4a `mcp-tools.schema.json`.
- **D133 touch:** D133's attach fallback prints "one line on stderr that names only the refusal
  code" for "an unsafe or unwritable state directory"; an unwritable one now names
  `location_not_writable`. D136 records it.
  *Withdrawn 2026-12-28 (post-plan r1 fold 2):* attach runs on an unmarked `Local`, so D133's
  stderr line is unchanged; D136 says D133 is unchanged.

### Frozen surfaces touched by B

*Superseded 2026-12-28 by plan.md, Post-plan review r1 folds, item 2 (contract changes by
name); kept as the pre-fold survey.*
`docs/design/slice-1-contracts/catalogue.json` (86 -> 87 codes), `schemas/envelope.schema.json`
(code enum and the code's if/then clause), each listed CLI response schema under
`docs/design/slice-1-contracts/schemas/cli/` (and slice-4a/slice-4 CLI schemas whose commands
reach the sites), slice-4a `schemas/local/mcp-tools.schema.json` (the two join tools' explicit
code enums), `internal/wake/tools.go` (`frozenToolDescriptors` and the `toolSchemaDefinitions`
copies of the changed CLI schemas, kept equal by `tools_test.go:36-52,188`),
`internal/wake/testdata/tool-schema-bundles.json` (output bundles that embed the envelope enum),
`internal/contracttest/gates/frozen_fields_test.go` (code lists, as D135 did at `:1315`),
`internal/contract/codes.go` and `catalogue.go`, `slice-1-contracts/surfaces.md`,
`contract-tests.md`, a new CLI vector, and the pins in `slice4b-contract-pins.txt`
(`catalogue.json`, `envelope.schema.json`, and the pinned CLI schemas
`enroll.advance`, `session.join`, `governance.inspect` if they change) and `freeze-rows.txt`.

---

## C. Configure changes (FR-002, FR-003, FR-004, FR-006, FR-007, FR-008)

### Current behaviour (`internal/install/codexconfig.go`)

- `codexJoinTools = {"join_form", "join_acknowledge"}` (`:36`).
- `planCodexEntry` (`:94-170`): reads the whole file, finds the entry by line, decides the
  case. For our own entry (`replaced`), `tools = found.tools`, each `{name, mode}` with `mode`
  the raw value as written, or empty when the subtable has no `approval_mode` (`:127-129`,
  `:281-282`). The legacy Python entry (`replaced_legacy`) starts with no tools (`:130-131`).
  Then each join tool **missing** from `tools` is appended with `"approve"` (`:136-140`), and the
  entry text is regenerated: main keys, `env`, then every tool subtable in order, with
  `approval_mode` only when `mode` is set (`:141-153`). Equal bytes give `unchanged`.
- `findCodexEntry` (`:226-330`) refuses forms it cannot rewrite. Any key in the main table other
  than `command`, `args`, `tool_timeout_sec`, and any key in a `tools.<t>` subtable other than
  `approval_mode`, sets `extra`, and our own entry with `extra` is refused `unsupported_form`
  before any write (`:129-131`, R2-6).
- Backup only for `replaced` and `replaced_legacy` (`backUp`, `:489-523`).
- Removal: no removal path touches `config.toml`. `internal/install/remove.go` has no Codex
  reference; D133/D134 define none.

### Decision C

- **The list.** Replace `codexJoinTools` with one ordered list of the 23 names that get
  `"approve"` when the operator has not set them: `join_form`, `join_acknowledge`, then the 21 in
  descriptor order (`message_send`, `message_reply`, `reply_to_bus`, `message_read`,
  `message_ack`, `message_plan`, `message_delivery`, `message_reconcile`, `work_assign`,
  `work_begin`, `work_defer`, `work_finish`, `work_cancel`, `work_read`, `project_roster`,
  `session_status`, `governance_acknowledge`, `governance_inspect`, `governance_status`,
  `program_status`, `wake_status`), and a held-out list `{"wake_configure"}` that the installer
  never writes. Kent's ruling on `wake_configure` is a one-entry move between the two lists.
- **Unset means no subtable.** The existing loop rule is kept and widened: a listed tool whose
  `tools.<t>` subtable is **absent** gets `[...tools.<t>]` + `approval_mode = "approve"`,
  appended after the tools already present, in list order. A subtable that is **present** keeps
  its value, with or without `approval_mode`, whatever its value
  (`approve`, `prompt`, `auto`, `writes`, anything). *Corrected 2026-12-28 (post-plan r1 note
  9; earlier text said "kept exactly as written"):* the entry is regenerated on `replaced`, so
  comments and blank lines inside it are dropped and spacing is normalised; the value is kept
  and the backup holds the old text. This is today's join-tool rule applied to
  23 names. The installer never writes a header with no value, so a bare subtable is the
  operator's own; keeping it is the conservative reading of FR-006. Recorded consequence: to
  opt a tool out persistently, set `approval_mode = "prompt"`; deleting the subtable lets the
  next configure add `approve` again.
- **wake_configure:** nothing is written for it. A subtable the operator wrote for it is kept as
  written (the same present-is-kept rule), `approve` included (spec edge case).
- **Unknown tool names** (an old or misspelled `tools.<t>`): kept as written, as today.
- **Legacy Python entry:** replaced whole, as today; its subtables are a different server's and
  are dropped; the new entry carries the 23 values. Unchanged from D134.
  *Changed 2026-12-28 (post-plan r1 fold 4):* the legacy entry's present `tools.<t>` subtables
  are kept, as for `replaced` (`c.result, tools = "replaced_legacy", found.tools`), so an
  operator `prompt` under the legacy entry is not replaced by `approve` (FR-006). One test.
- **`default_tools_approval_mode` (and `enabled_tools`, `disabled_tools`, any other main-table
  key) set by the operator in our entry:** still refused `unsafe_location`/`codex_config`/
  `unsupported_form` before any write, as today (R2-6). Writing per-tool `approve` under an
  operator's default would override their choice tool by tool, so the refusal, which changes
  nothing, is the safe answer. The installer never writes that key. Recorded in D136.
- **Cases:** `created` writes 23 `approve` values and none for `wake_configure`. A pre-mission
  entry (join tools only) becomes `replaced`, with D134's backup, gaining the 21 values and
  keeping every operator value. A just-configured file is `unchanged`: byte-identical, no
  backup (NFR-002). `replaced_legacy` as above. `foreign_entry` is still refused before any write.
- **Readback** is unchanged (command and args only).
- **NFR-001 ratchet:** a test in `internal/install` reads the served tool names from the frozen
  slice-4a `mcp-tools.schema.json` (`properties.tools.const[*].name`; install cannot import
  `internal/wake`'s unexported table) and fails unless approve-list and held-out list are
  disjoint, their union is exactly the 24 served names minus nothing, and a created entry has
  exactly 23 `approval_mode = "approve"` lines.
- **C-001, C-002:** a test asserts the created and replaced entries carry no sandbox key and no
  rules file is written (the installer writes only `config.toml` and the backup).

### D133/D134 amendment

- Location: `docs/design/slice-1-contracts/freeze.md`, table *Phase-5 contract changes
  (slice-2)*, new row **D136** after D135 (`freeze.md:377`), and "**Amended by D136**" appended to
  D134's last cell (as D135 did). D133 gains no text change: D136 states that D133 is unchanged
  except that its attach-fallback stderr line can now name `location_not_writable`
  (decision B), and that D133's provider-settings exception from D134 is unchanged (C-003).
  *Superseded 2026-12-28 (post-plan r2 N2; withdrawn already by r1 fold 2, see decision B):*
  D136 says "D133 is unchanged, its attach-fallback stderr line included", and that D133's
  provider-settings exception from D134 is unchanged (C-003).
- D136 content: the 23-name list and the held-out `wake_configure` with Kent's 2026-12-27
  ruling; the present-is-kept rule with its opt-out consequence; unknown names kept; the
  refusal of a user `default_tools_approval_mode`; the readOnlyHint ruling (R1, descriptors
  unchanged, D134's "only these two carry annotations" stands; the interim R2 ruling and why it
  was reversed); the new code with its message, next step, data, Unix-only mapping, the
  participant-only scope and operation list, and the catalogue count 87; the `replaced_legacy`
  fold; removal unchanged (no removal
  path touches `config.toml`); the codex-cli 0.171.0 probe evidence; the files changed.
  *Added 2026-12-28 (post-plan r2 N5):* a known-limits line: on `replaced_legacy`, a legacy
  entry's `default_tools_approval_mode`, and any tool value written as a dotted key or inline
  table, is dropped, not refused (only `[...tools.<t>]` subtables are kept); the backup keeps
  the old text.
- Also changes: `surfaces.md` *The entry* table row for `approval_mode`
  (`docs/design/slice-1-contracts/surfaces.md:4286`, "Every other tool keeps Codex's normal
  approval") and the *Reinstall* paragraph (`:4288-4291`).

### Pinned tests and goldens

| Pin | Changes? | Why |
|---|---|---|
| `TestFreezeRows` / `internal/contracttest/gates/testdata/freeze-rows.txt` | yes | new D136 row; D134 row gains "Amended by D136". Regenerate with `go test ./internal/contracttest/gates/ -run TestFreezeRows -update-freeze-rows` |
| `TestSlice4bContractPins` / `slice4b-contract-pins.txt` | yes, from B only | lines 2 (slice-1 `catalogue.json`), 5 (`enroll.advance`), 8 (`session.join`), 10 (`envelope.schema.json`); no other line (post-plan r1 fold 2). `-update-slice4b-pins` |
| `internal/wake/testdata/tool-schema-bundles.json` | yes, from B only | output bundles carry the envelope code enum and the changed CLI schemas. Not from A (annotations are not bundled) |
| slice-4a `mcp-tools.schema.json` | no (post-plan r1 fold 2) | the join tools run in the unmarked MCP server and never return the new code; the other tools reference the CLI schemas by URN. Not from A |
| `tools_test.go:56-62` (only join tools carry annotations) | no | ruling R1 keeps it; it is the FR-010 ratchet |
| `codexconfig_test.go` fixtures `codexApprove` (`:73`) and the reinstall test (`:478-494`) | yes | the created and replaced entries gain the 21 values |
| `internal/buildgate/gates_test.go:30-50` line budgets | yes, one WP (WP02) | rows `install` (C), `cli` and `contract` (B; `contract` is exact), `wake` (B, if `tools.go` lines change), `status` (if `counters.go` changes) |

---

## D. Docs and skill (FR-001, FR-012, FR-013)

- **Installed Codex skill:** `internal/install/skills/agent-bus/codex.md`, rendered by
  `renderSkill` (`internal/install/skills.go:20-48`) as frontmatter + header + `shared.md` +
  the provider part, and installed under `<home>/.agents` (`agentskills.go:113-116`). Today the
  Codex part tells the seat to use `CODEX_THREAD_ID` and the shell CLI for the inbox and work
  (`codex.md` sections *conversation reference* and *manual participation*), which is the route
  that fails in the sandbox. `shared.md` is CLI-oriented and shared with Claude.
- **Change:** `codex.md` opens with *Codex: use the bus tools*: in Codex, do all bus work with
  the agent-bus MCP tools; never run the `agent-bus` shell CLI (it fails in Codex's sandbox with
  `location_not_writable` or `bus_unreachable`); the shell examples in this skill name the
  tool by its command, `agent-bus message read` being `message_read` (dots and spaces become
  underscores); the tools take no conversation argument, the thread is the conversation. The
  *conversation reference* section goes. *Manual participation* becomes tool calls
  (`message_read` with `wait_seconds` and `after`, `work_read` with `view: assigned`).
  `shared.md` is unchanged (Claude uses it).
- **Commands with no tool:** `program read`, `session refresh`, `session leave`, `capacity *`,
  `commitment *`, `wait *`, `event report` have no MCP tool (`tools.go:629-653`). The skill says:
  when the work needs one, tell the operator and stop; do not run the shell CLI. This is a
  known limit and an open item for the lead (plan *Open rulings*).
  *Added 2026-12-28 (post-plan r2 N1):* the skill sentence must pass
  `internal/cli/agent_instructions_test.go:119-150` (any `wait list|declare|renew|clear` or
  `event report` needs ` --conversation <C>` right after it): name them without a command form
  ("the wait commands", "event reporting") or write each with ` --conversation <C>`.
- **Operator docs:** today the Codex setup is documented only in `README.md` (Known limits,
  "this is the one place the command is documented") and `docs/concepts.md:46`. Add
  `docs/operator/codex.md`: the supported route (the MCP tools through
  `install configure --agents codex`), the pre-approval list and the held-out tool, how to opt a
  tool out (`approval_mode = "prompt"`), and **the shell route, not set up by default**:

  | Codex setting | What it opens |
  |---|---|
  | `sandbox_workspace_write.writable_roots` listing the client config directory and the client state directory (with `sandbox_mode = "workspace-write"`) | the model can rewrite, replace or delete the bearer store and the attempt records, its own and every other conversation's on this profile |
  | `sandbox_workspace_write.network_access = true` | all outbound network from every sandboxed command, not only the bus |
  | a `prefix_rule(pattern = ["<agent-bus executable>"], decision = "allow")` in a Codex rules file | every `agent-bus` subcommand, operator commands included, runs outside the sandbox with no prompt |

  Known limit: Codex's read-only sandbox can read the files in the client config directory,
  the bus credential files included; Kent accepted this as a same-user trust boundary
  (C-005, docs only). Directories are named generically; no token path or file name appears
  (NFR-003, charter hygiene).
- README Known-limits bullets on Codex link the page and replace "the Codex sandbox refuses
  (agent-bus#429)" with the new code; `docs/concepts.md:46` gains one sentence on
  pre-approval and a link.
- Tests: `internal/install/launchprint_test.go:553-579` already reads all three skill files; add
  a check that the rendered Codex skill names the MCP route and that `codex.md` has no
  `agent-bus` shell block.
  *Changed 2026-12-28 (post-plan r2 N1):* the new checks go in a new test file in
  `internal/install` (WP03), not `launchprint_test.go`, which no WP owns. WP03 also owns
  `internal/cli/agent_instructions_test.go`: `TestAgentInstructionCommandsParse` (`:19-31`)
  requires at least 3 fenced `agent-bus` commands in `codex.md`; its minimum becomes 0 and the
  floor of 1 does not apply to `codex.md`.

---

## E. FR-005 live probe recipe

- **Never** use or read `~/.codex`, never a scratch `CODEX_HOME` with copied login state.
  Use the real Codex home's login through `codex exec` and give the server entry with `-c`
  overrides, as the approval-mode probe did.
- **Entry text:** *changed 2026-12-28 (post-plan r1 fold 6):* generated, not copied. A test in
  `codexconfig_test.go` runs `planCodexEntry` on an empty scratch home and, when an environment
  variable names an output file, writes the `created` entry there; a shell step converts that
  file mechanically. No hand conversion and no `install configure` into any home. The earlier
  text follows. The exact `created` entry the new installer writes, taken from the WP's
  golden in `codexconfig_test.go` (equal to `contracts/codex-entry.toml`), converted line by
  line: each `[mcp_servers.agent-bus.tools.<t>]` + `approval_mode = "approve"` becomes
  `-c 'mcp_servers.<name>.tools.<t>.approval_mode="approve"'`; `command`, `args`,
  `tool_timeout_sec` likewise; `env.AGENT_BUS_CLIENT_DIR` points at a fresh scratch client dir
  (0700), so the server has no session and contacts no bus.
- **Server name:** use `agent-bus-probe`, not `agent-bus`. `-c` merges over the real
  `config.toml`, which we do not read; an operator value already there for `agent-bus` could
  change the result unseen. A name nothing else uses isolates the probe; the subtables are
  byte-for-byte the installer's. (Recorded deviation; see plan *Open rulings*.)
- **Calls:** `codex exec --json -s read-only --skip-git-repo-check -C <scratch workdir>` with a
  prompt to call one writing pre-approved tool (`message_send`, harmless: the unbound server
  refuses it before any write, D134 unbound rule), one reading tool (`message_read`), and
  `wake_configure`. For SC-001, one run per pre-approved tool or one prompt naming all 21.
- **Ground truth:** the `--json` event stream. *Added 2026-12-28 (post-plan r1 fold 6):* every
  MCP event used as evidence must name the server `agent-bus-probe`; `-c` merges over the real
  `config.toml`, so a real `agent-bus` entry may also start, and an event from it voids the
  run. A pre-approved call shows an MCP tool result
  carrying an agent-bus envelope (the admission refusal of an unbound server), which proves
  Codex ran it with no prompt. `wake_configure` shows "MCP tool call requires approval, but
  approval policy is never" and no result. Record codex-cli version, the date and the exact
  override list (no paths beyond the scratch dir; no environment dump).
- Never join a live session; never touch the live bus.
