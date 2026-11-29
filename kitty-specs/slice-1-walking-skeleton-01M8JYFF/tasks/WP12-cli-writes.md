---
work_package_id: WP12
title: 'CLI writes: attempts, two-file protocol, secrets, join selection, recovery, N6, policy cache'
dependencies:
- WP11
requirement_refs:
- FR-013
- FR-015
- FR-019
planning_base_branch: feat/slice-1-walking-skeleton
merge_target_branch: feat/slice-1-walking-skeleton
branch_strategy: Planning artifacts for this mission were generated on feat/slice-1-walking-skeleton. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/slice-1-walking-skeleton unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-slice-1-walking-skeleton-01M8JYFF
base_commit: 3e8850c74d1b582d986839365c04a94592c3398b
created_at: '2026-11-29T09:34:38.582511+00:00'
subtasks:
- T071
- T072
- T073
- T074
- T075
- T076
history:
- at: '2026-11-29T06:55:40Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: internal/cli/
create_intent:
- internal/cli/attempts.go
- internal/cli/attempts_test.go
- internal/cli/secrets.go
- internal/cli/secrets_test.go
- internal/cli/join.go
- internal/cli/join_test.go
- internal/cli/recovery.go
- internal/cli/recovery_test.go
- internal/cli/remove.go
- internal/cli/remove_test.go
- internal/cli/policycache.go
- internal/cli/policycache_test.go
execution_mode: code_change
model: gpt-6.2-sol
owned_files:
- internal/cli/attempts.go
- internal/cli/attempts_test.go
- internal/cli/secrets.go
- internal/cli/secrets_test.go
- internal/cli/join.go
- internal/cli/join_test.go
- internal/cli/recovery.go
- internal/cli/recovery_test.go
- internal/cli/remove.go
- internal/cli/remove_test.go
- internal/cli/policycache.go
- internal/cli/policycache_test.go
role: implementer
tags: []
tracker_refs: []
---

# Work Package Prompt: WP12 - CLI writes: attempts, two-file protocol, secrets, join selection, recovery, N6, policy cache

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile specified in the frontmatter, and behave according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `codex`

If no profile is specified, run `spec-kitty agent profile list` and select the best match for this work package's `task_type` and `authoritative_surface`.

---

## Objective

Build the write half of the `agent-bus` CLI in `internal/cli`: durable attempt records and the
`--attempt`, `--discard` and `--retry-key-file` controls; the ordered two-file publication
protocol between the bearer store and the attempt record; prospective secrets and their promotion;
`session join` bearer selection with the stale-entry rule, rotation recovery and membership
binding; the N6 stderr line; destructive `session remove`; and the per-conversation policy cache
(CR-3 option a). Everything is unit-tested against in-process fakes and an `httptest` TLS server.

## Context

- **Precondition.** WP01 passed its per-WP review and its Codex interface-gate review (I-1 to
  I-15); treat its `api.go` files as frozen. WP11 (CLI core) is merged into this lane: grammar, help, command
  table, client config, bearer store and lock (N4), raw TLS transport with byte-count outcomes,
  connection and bearer binding, `--root`, envelope acceptance, rendering and exit codes. WP12
  builds on WP11's code and never edits it.
- **Who depends on WP12.** WP13 (first integrated path: issue, register, join, acknowledge, send
  run through these code paths, then the `http-only` vector gate). WP14 (`agent-bus attach`) calls
  `cli.Client` and `cli.Local` for bearer selection, attempts, pending entries and rotation
  recovery, and reads the policy cache WP12 writes. WP15 runs every CI vector (210 with CR-5),
  which includes all of `vectors/cli.json`, `cli-join.json` and `cli-recovery.json`.
- **Stub convention** (plan "Stub convention"). WP01 wrote `internal/cli/api.go` (frozen:
  `Main(args []string, stdin io.Reader, stdout, stderr io.Writer) int`, `type Client`, `type
  Local`, constructors, and the methods wake calls) and `internal/cli/stub_wp12.go`, which holds
  exactly the methods WP12 implements (attempts, secrets, join, recovery, remove, policy cache),
  each returning `contract.ErrNotBuilt`. You delete `stub_wp12.go` (a sanctioned out-of-plan edit
  of a WP01 file; record it in the hand-off) and add your own files, so every intermediate state
  compiles. **The method set and signatures in `stub_wp12.go` are your
  contract with WP11 and WP14.** If one is missing or wrong, that is an interface amendment: STOP
  and report to the orchestrator, who approves and records it. Never edit `api.go`, another WP's
  file or a frozen file unilaterally.
- **Helpers you consume** (frozen in WP01, built in WP02/WP11):
  `platform.WriteAtomic(path, data, perm)` (temp 0600 in the same dir, fsync, rename, dir fsync;
  Windows `MoveFileEx` write-through), `platform.CreateOwnerOnly`, `platform.CheckOwnerOnly`,
  `platform.Lock(path) (Unlock func() error, err error)`, `contract.IntentSHA256(op, body)`,
  `contract.Canonical`, `contract.Decode` with the `local.attempt` and `local.bearer-store`
  shapes, `contract.Envelope` with its optional `attempt`, and WP11's bearer store, transport,
  connection binding and renderer.
- **Import edges.** `cli -> core, contract, platform, launcher` only (`TestImportGraph`). No
  import of `api`, `storage` or any server component.
- **Authoritative sources.** Plan sections "CLI attempt store and bearer store" (all of it, incl.
  N6) and "Attach" ("Timing source for a replacement process", CR-3); surfaces.md "CLI" (Which
  bearer, stale-entry rule, Prospective secrets, Attempts, Membership binding, Local inputs on
  replay, Retry-key files, Destructive commands, Local files), "Sessions" (Rotation recovery,
  `session.remove`), "Join flow" (steps 3-6, acknowledge mint guards), "The wake channel" step 3
  (nonce candidate); schemas `schemas/local/attempt.schema.json` and
  `schemas/local/bearer-store.schema.json`. The post-plan review sections "round 1" (#11, #12,
  #20, #21) and "round 2" (R1 #11) override earlier plan text.

### Key plan rules, copied (plan "CLI attempt store and bearer store")

- **Locations.** `$XDG_CONFIG_HOME/agent-bus/` (`client.json`, `bearers.json`,
  `bearers.json.lock`) and `$XDG_STATE_HOME/agent-bus/` (`attempts/`, `channel/`, `policy/`). When
  the variable is unset: `$HOME/.config` and `$HOME/.local/state` on every OS. Directories 0700,
  files 0600; any other mode is `unsafe_location` with the role (`attempts` for the attempts
  directory). Use WP11's location resolver; do not re-derive paths.
- **Bearer store.** Every read-modify-write takes the exclusive lock on `bearers.json.lock` from
  before the read through the durable publication of the replacement; never across network I/O.
  Before clearing or replacing an entry, compare it under the lock with the entry the caller used,
  and keep a changed entry. Readers read without the lock.
- **Two files, an ordered protocol** (round 1 #11): "(1) under the lock, publish `bearers.json`
  with the pending entry keyed by the attempt reference; (2) publish `attempts/<ref>.json` as
  `recorded`; (3) only then send. A pending entry with `intent` null and no attempt record is an
  **interrupted preparation** (a pending entry whose `intent` is set belongs to a verified join
  awaiting acknowledgement and is kept, round 2 #11): nothing was sent, and the next locked write
  of the store removes it. On a verified result: (a) promote under the lock (base entry, session
  entry) or write `--secret-out` (atomic, 0600); (b) for `governance acknowledge`, publish the
  nonce candidate **before** publishing the minted session entry; (c) only then settle (remove)
  the attempt. A crash between (a) and (c) leaves the attempt; `--attempt` replays, and promotion
  is idempotent."
- **Attempts.** Reference: 10 random lowercase letters and digits. Retry key: 32 random bytes
  base64url (unless `--retry-key-file`). `intent_sha256` is `contract.IntentSHA256(op, body)`,
  the same normalization the server's step 6 uses.
- **Settlement.** "A reply settles only when it is a valid envelope naming the operation sent,
  with the route's HTTP status for `ok`, and the operation's result shape (`Open`, so additive
  fields are kept) validates; a valid server refusal settles as that refusal (except under
  `--attempt`, which keeps it `pending_reconciliation`). An unusable success is `outcome_unknown`
  for a write and `response_invalid` for a read. A failed replay keeps the attempt's key, body and
  membership binding." WP11's transport reports the write outcome (zero bytes, partial, complete);
  WP12 maps it to the attempt state.
- **N6** (amended 2026-11-29, round 1 #21): see T075; the line text is exact.

### Bearer-lock rule: no lost secret (orchestrator decision D4; read this)

Another CLI process's locked write may sweep a pending entry between the pending-entry and
attempt-record publications. The rule below makes that harmless. Follow it exactly:

1. Under the lock, publish `bearers.json` with the pending entry keyed by the attempt reference,
   then release the lock. The lock is held only for the bearer-store read-modify-write.
2. Publish `attempts/<ref>.json` as `recorded` (outside the lock).
3. **Before sending**, take the lock again and re-read the store (WP11's `withBearersLocked`, no
   change published). If the pending entry for this attempt reference is gone (another process
   removed it as an interrupted preparation), delete the attempt record and end as `interrupted`:
   nothing was sent, so nothing is lost. Otherwise release the lock and send.
4. The interrupted-preparation sweep removes only under the lock, and only entries with `intent`
   null and **no attempt record present**. Once step 2 has published the record, no sweep can
   remove the entry, so a secret that may reach the server always has its pending entry.

The lock is never held across network I/O, and never across the attempt-record publication.
Commands that register no secret skip steps 1 and 3. Test: `TestSweepBeforeRecordInterrupts`
(T072).

## Owned files

You own exactly these files (whole-file ownership):

- `internal/cli/attempts.go`, `attempts_test.go`: attempt records, references, retry keys,
  `--attempt`, `--discard`, `--retry-key-file`, the publication sequence and settlement.
- `internal/cli/secrets.go`, `secrets_test.go`: prospective secrets, pending entries, promotion,
  `--secret-out`, the channel nonce candidate.
- `internal/cli/join.go`, `join_test.go`: `session join` and `governance acknowledge` bearer
  selection, stale-entry rule, supersession cleanup, the N6 line.
- `internal/cli/recovery.go`, `recovery_test.go`: rotation recovery and membership binding.
- `internal/cli/remove.go`, `remove_test.go`: destructive `session remove`.
- `internal/cli/policycache.go`, `policycache_test.go`: `$XDG_STATE_HOME/agent-bus/policy/<C>.json`.

**Sanctioned out-of-plan edit:** delete `internal/cli/stub_wp12.go` (WP01's file). spec-kitty may
print an `ACTIVE_WP_SCOPE_VIOLATION` warning for it; record the deletion in the hand-off. No other
WP01 file may be edited. A needed extra file in `internal/cli` is a small out-of-map edit, recorded
with a one-line rationale in the hand-off.

Test-file rule: each WP owns the `_test.go` of each source it owns. `internal/cli/helpers_test.go`
and `internal/cli/api.go` are WP01's and frozen; reuse the helpers, do not edit them. If you need
a shared test helper, put it in one of your own `_test.go` files.

**Read but do not edit:** `internal/cli/api.go`, `internal/cli/helpers_test.go`, WP11's files
(`grammar.go`, `help.go`, `commands.go`, `config.go`, `bearers.go`, `transport.go`, `connect.go`,
`client.go`, `render.go` and their tests), `cmd/agent-bus/*`, `internal/contract/**`,
`internal/platform/**`, `internal/launcher/api.go`, `internal/wake/**`, everything under
`docs/design/slice-1-contracts/`, and this mission's `plan.md`, `spec.md`, `research.md`,
`data-model.md`.

## Boundaries

- Public repo: no host, machine or tailnet names, IPs (documentation ranges only), personal paths, account names, emails, session ids, secrets or tokens. Use placeholders.
- Never print the process environment (no env, printenv, set, export -p, full `go env`, os.Environ dumps). Check one named variable at a time, and only whether it is set.
- Wait on background jobs by PID (`wait $pid`), never with `pgrep -f`.
- Edit only the WP's owned files. Run no git write commands, no spec-kitty commands and no network calls; the modules are cached. Go is `GOTOOLCHAIN=go1.27.4`.
- No product code in cmd/contract-test or internal/contracttest (mission B owns those).
- Frozen contracts: change docs/design only where the WP says (CR-1, CR-2, freeze notes).

WP12 additions:

- WP12 changes nothing under `docs/design`.
- Tests set `XDG_CONFIG_HOME`, `XDG_STATE_HOME` and `HOME` with `t.Setenv` to `t.TempDir()`
  paths; never read or touch the real account's files. Servers are `httptest` TLS on loopback only
  (NFR-005).
- stdout and stderr never contain a bearer, a retry key, a channel nonce, a registration secret
  or caller-supplied text (bodies, subjects, paths, unknown tokens). Bus-minted ids are allowed on
  stderr. Assert this in tests that exercise each write path.

## Branch Strategy

- Planning base and merge target: `feat/slice-1-walking-skeleton`. Mission branch:
  `kitty/mission-slice-1-walking-skeleton-01M8JYFF`.
- Execution worktrees are allocated per computed lane from `lanes.json`; never pick a base branch
  by hand.
- Implementation command (run by the orchestrator, not by you; you run no spec-kitty commands):
  `spec-kitty agent action implement WP12 --agent codex --mission slice-1-walking-skeleton-01M8JYFF`

### Subtask T071: Attempt records, `--attempt`, `--discard`, `--retry-key-file`

**Purpose**: every keyed command writes a durable `local.attempt` record before sending and can
be resent or discarded by reference (surfaces.md "Attempts", "Retry-key files").

**Steps**:
1. Attempt reference: 10 characters from `[a-z0-9]` via `crypto/rand` (no modulo bias). On the
   rare collision with an existing `attempts/<ref>.json`, draw again.
2. Retry key: 32 bytes from `crypto/rand`, base64url without padding (43 chars), unless
   `--retry-key-file` gave one. It must match the record's `retry_key` pattern
   `^[A-Za-z0-9_-]{16,128}$`.
3. Record shape (`urn:agent-bus:contract:local.attempt:1`, all required members):
   `schema_version` 1, `attempt`, `operation`, `state`, `retry_key`, `scope` {`origin`,
   `conversation_ref`, `project`, `session`}, `intent` {`method` "POST", `path`, `body`},
   `intent_sha256`, `local` {`channel_nonce`, `secret_out`, `registration_secret_file`,
   `registration_secret_sha256`, null when unused}, `created_at`, `updated_at`. Never write
   `dispatch` (reserved). `scope.project` and `scope.session` come from the conversation's session
   entry for a session-bearer command at that moment; both null for base, operator and registration
   commands. The `body` is the full body, including one read from stdin.
4. Write with `platform.WriteAtomic(<state>/agent-bus/attempts/<ref>.json, data, 0600)`. Create
   the attempts directory 0700 if absent; a wrong mode on the directory or a record is
   `unsafe_location`, `data.role` `attempts`. Decode records you read with `contract.Decode` and the
   attempt shape; never trust an unvalidated file.
5. States: `recorded` before send; republish `sent` after the last request byte is written; `unknown`
   when any byte was written and no usable envelope came back; `pending_reconciliation` when a
   replay answers anything other than `ok`. Settlement removes the file (state `settled` is never
   left on disk in slice 1; removal is the settlement). `--discard` removes it.
6. `--attempt A`: load `attempts/A.json`; resend the retained `intent` with the retained key. It
   takes no other option except `--json` and `--discard`: any other option, or an unknown
   reference, is `usage_invalid` with command `agent-bus <command path> --help` (vector
   `cli-discard` steps 2 and 6). `--attempt` with `--retry-key-file` is `usage_invalid` (step 4).
   If WP11's grammar already enforces part of this, call it; do not duplicate a check that would
   give a different code.
7. `--attempt A --discard`: remove the record (and its pending entry, T073) and return `ok` with
   `data` `{"attempt": A, "effects": [{"kind": "attempt", "target": A, "result": "applied"}]}`;
   nothing is sent (`cli-discard` step 5).
8. `--retry-key-file F|-`: open F once, then `Fstat` on the open handle: regular file, owned by
   the caller, mode exactly 0600; else `unsafe_location`, `data.role` `retry_key_file`
   (`cli-retry-key-file` step 4), nothing sent. `-` reads stdin, which counts toward the "at most
   one stdin option" rule (two `-` values are `usage_invalid`, WP11's grammar). Strip one trailing
   newline. On Windows use the platform owner-only check on the open handle's path.
9. Output: an envelope carrying `attempt` uses `contract.Envelope` with the attempt and command
   `agent-bus <command path> --attempt <ref>`, catalogue text unchanged. The retry key never
   appears on stdout or stderr (`cli-lost-reply` stderr asserts, R-32).

**Files**: `internal/cli/attempts.go`, `internal/cli/attempts_test.go`.

**Validation**: tests for reference alphabet and length; key length and alphabet; record decodes
against the shape; 0600/0700 modes; `--attempt` option rules; discard result exactly as above;
retry-key file 0600 accepted, 0640 refused with `retry_key_file`, symlink to a 0600 file refused
(not regular after open is fine to test as a FIFO or directory where the OS allows);
`intent_sha256` equals `contract.IntentSHA256` for a reordered `to` list.

**Edge cases**: the same retry key reused by a second command gives the server's
`retry_key_reused` unchanged (`cli-retry-key-file` step 2), and the first send's refusal settles
(removes) the attempt.

### Subtask T072: Two-file publication protocol and settlement

**Purpose**: the ordered sequence that keeps a prospective secret and its attempt recoverable
across a crash at any point, and the settlement table (plan "Two files, an ordered protocol",
"Settlement"; surfaces.md "Attempts" table).

**Steps**:
1. Implement one internal sequence used by every keyed command:
   `prepare` (lock; sweep interrupted preparations; publish `bearers.json` with the pending entry
   if the command registers a secret; unlock) -> `record` (publish `attempts/<ref>.json`
   `recorded`, no lock) -> `recheck` (secret-registering commands only: lock, re-read, entry gone
   -> delete the record, `interrupted`; unlock) -> `send` (WP11 transport; on the last byte,
   republish `sent`) -> `settle` (promotion under the lock, nonce candidate first for
   acknowledge, then remove the attempt). See "Bearer-lock rule" above.
2. Interrupted-preparation sweep, on every locked write of the store: remove each pending entry
   whose `intent` is null **and** whose `attempts/<attempt>.json` does not exist. Never remove a
   pending entry whose `intent` is set (a verified join awaiting acknowledgement; round 2 #11).
3. Map WP11's transport outcome to the surfaces.md table:

   | First send's outcome | Result | Attempt |
   |---|---|---|
   | complete `ok`, `unchanged` or `refused` envelope (usable) | that envelope | removed |
   | complete `uncertain` envelope | it plus `attempt` and `--attempt` command | kept, `unknown` |
   | any byte written, then lost / cut / timed out / redirected / over 4194304 bytes / not a valid envelope / 4xx-5xx without one / partial write / interruption after writing began | `outcome_unknown` (exit 3), `attempt`, command; `data` null except `session remove` (T075) | kept, `unknown` |
   | SIGINT/SIGTERM before any byte | `interrupted` (exit 2) | removed |
   | pending entry gone at the pre-send re-check (nothing sent) | `interrupted` (exit 2) | removed |
   | connect failure before any byte | `bus_unreachable` (exit 3) | removed |

   When an attempt is removed for `interrupted` or `bus_unreachable`, remove its pending entry in
   the same locked publication.
4. Usability check before settling an `ok`/`unchanged`: the envelope names the operation sent, the
   HTTP status equals the route's `ok` status, and `data` validates against the operation's result
   shape (open objects). Otherwise it is `outcome_unknown` with the attempt kept
   (`cli-invalid-success-receipt`, `cli-unusable-reply`). Use WP11's acceptance helpers if they
   expose this; the settlement decision is yours.
5. Under `--attempt`: `ok` settles; any other result (server refusal or uncertain) keeps the
   attempt as `pending_reconciliation` and the envelope gets `attempt` and the `--attempt` command
   (`cli-replay-not-ok` steps 4, 6, 8, 11). A failed replay keeps key, body and scope unchanged.
6. Crash injection: add an unexported test hook in `attempts.go`, for example
   `var crashPoint func(step string)` called after each publication, nil in production. Name the
   points: `pending`, `recorded`, `sent`, `promoted`, `nonce`, `session_entry`, `settled`.

**Files**: `internal/cli/attempts.go`, `internal/cli/attempts_test.go` (sequence tests may also
live in `secrets_test.go` and `join_test.go`).

**Validation** (plan WP12 row: "crash between every publication pair; concurrent conversations;
invalid success receipt; replay not ok"):
- A crash injected after each named point, followed by a fresh `Client`, gives: after `pending`
  only, the entry is removed by the next locked write and nothing was sent; after `recorded` or
  `sent`, `--attempt` resends and settles once; after `promoted`, `--attempt` replays and
  promotion is idempotent (no duplicate entry); after `nonce`, the replay rewrites the candidate
  and then publishes the session entry.
- Two processes (or two goroutines with separate `Client`s, plus one real subprocess test using
  the test binary) updating different conversations concurrently keep both entries.
- `TestSweepBeforeRecordInterrupts` (D4): a second process's (or second `Client`'s) locked write
  between steps 1 and 2 (after `pending`, before `recorded`) sweeps the pending entry; the first
  command then ends `interrupted` at the re-check, its attempt record is deleted and the test
  server sees 0 requests. A sweep after `recorded` leaves the entry in place and the send goes
  ahead.
- `cli-invalid-success-receipt`: a 201 `ok` whose `data` is `{}` is `outcome_unknown`, attempt
  kept; the replay settles it.
- `cli-replay-not-ok` replay codes (403 `forbidden`, 409 `busy`, 503 `could_not_check`) keep the
  attempt `pending_reconciliation` with the command.
- `cli-partial-write`: one byte written then the connection dropped is `outcome_unknown`,
  state `unknown`; the replay commits once.

**Edge cases**: `cli-kill-after-send`: a kill between `recorded` and `sent` is admissible; both
states resend (OI-20). `cli-first-uncertain`: an `uncertain` 500 keeps the attempt.

### Subtask T073: Prospective secrets, promotion, `--secret-out`, nonce candidate

**Purpose**: a new secret is durable in the bearer store before the request that registers its
hash is sent, and is promoted only on a verified result (surfaces.md "Prospective secrets",
"Local inputs on replay"; plan steps (a)-(c)).

**Steps**:
1. Commands that register a new secret's hash: `identity issue` (kind `registration`),
   `identity register` (kind `base`), `session join` (kind `session`). Generate the secret with
   `crypto/rand` (32 bytes, base64url without padding, unless WP11 or `contract` already exports a
   generator: then use it) and send `bearer_sha256` = lowercase hex SHA-256 of the secret.
2. Pending entry (bearer-store schema, all required): `attempt`, `kind`, `intent` (null until a
   verified join), `conversation_ref` (null for `registration`/`base`), `scope` ({`project`,
   `role`} or null), `bearer`, `replaces_session` (the old session id for a continuity rejoin, else
   null). Published in step (1) of T072.
3. Promotion on a verified result, under the lock, in one publication each:
   - `identity issue` `ok`: write the secret to `local.secret_out` with `platform.WriteAtomic(...,
     0600)` (path made absolute when recorded), then remove the pending entry, then settle. On
     replay, the same (`rec-issue-lost`: the replay publishes the committed secret at the retained
     path).
   - `identity register` `ok`: set the store's `base` entry {`id`, `agent`, `bearer`} from the
     result and the pending secret, remove the pending entry, settle. Record
     `local.registration_secret_file` and `registration_secret_sha256` (SHA-256 of the file's
     content at the first send). On replay, re-read the file; missing or a different SHA-256 is
     `credential_missing` (exit 2), attempt retained, nothing sent (R-26). `rec-register-lost`.
   - `session join` verified (`ok`): record the returned `intent.id` and `intent.scope` on the
     pending `session` entry; settle the join attempt. On `joined` with a `session` (continuity
     rejoin), replace the conversation's stored session entry's bearer and remove the pending
     entry in one publication.
   - `governance acknowledge` `ok`: if `local.channel_nonce` is set, first write the candidate
     (step 4); then in one publication add the session entry {`conversation_ref`, `session`,
     `project`, `role`, `bearer`} from the result and the pending entry whose `intent` equals the
     acknowledged intent, and remove that pending entry; then settle.
   Promotion is idempotent: re-applying it after a crash yields the same store.
4. Channel nonce candidate: `$XDG_STATE_HOME/agent-bus/channel/<C>.nonce`, one line, owner-only
   (dir 0700, file 0600), via `platform.WriteAtomic`. `--channel-nonce` stays local: never sent,
   kept in the attempt's `local.channel_nonce`, never on stdout or stderr (R-10, R-20;
   `rec-ack-nonce-lost` stderr asserts). The candidate is written **before** the minted session
   entry is visible to attach. If `api.go` declares a `Local` method for writing the candidate
   (used by WP14 for `attach --channel-nonce`), implement it here.
5. Supersession cleanup: after a verified `ok` join for conversation C that returns intent X,
   remove in the same publication every pending `session` entry of C whose `intent` is set and is
   not X (an unscoped menu entry superseded by its scoped choice included). Entries with `intent`
   null belong to in-flight attempts and are left to the T072 sweep.
6. Reuse: a later join of the same conversation and scope (scope null for the menu) reuses the
   existing pending `session` entry's bearer, so `bearer_sha256` matches the intent's prospective
   hash (Join flow step 5). Re-key that entry's `attempt` to the new attempt reference in the
   step-(1) publication; keep its `bearer`, `intent` and `scope`.
7. `--discard` removes the attempt's pending entry together with the record.

**Files**: `internal/cli/secrets.go`, `internal/cli/secrets_test.go`.

**Validation**: `cli-join-lost-first-reply` as a unit test (lost first join reply, `--attempt`
returns the committed intent, acknowledge promotes the pending secret, a session-bearer read
authenticates with it); the issue and register replays above; acknowledge writes the nonce
before the session entry (crash at `nonce`); a join -> restart -> another conversation's write ->
acknowledge sequence keeps the pending entry with `intent` set (round 2 #11); secret-out file mode
0600; no secret on stdout or stderr.

### Subtask T074: Join bearer selection, stale-entry rule, rotation recovery, membership binding

**Purpose**: which bearer each command uses, and how the CLI recovers when the stored session
bearer no longer works (surfaces.md "Which bearer", stale-entry rule; "Sessions", Rotation
recovery; "Membership binding").

**Steps**:
1. Bearer selection: a command with `--conversation C` uses the session bearer stored for C;
   `governance acknowledge` uses the base bearer; **`session join`** uses the session bearer stored
   for C when the store holds one (a gone session's own bearer is the proof of continuity; set the
   pending entry's `replaces_session` to that session id), else the base bearer. A command without
   `--conversation` uses the operator bearer; `identity register` uses the registration secret
   file. A needed bearer not stored is `credential_missing` (exit 2), nothing sent
   (`cli-credential-missing`). `session join --launch-id L` sends `launch_id` without
   `launch_proof` and returns the server's `unsupported` unchanged (`cli-join-launch-id-unsupported`).
2. Join answers with the stored session bearer:
   - `unauthenticated`: rotation recovery first (step 4). If ruled out or refused, the stale-entry
     rule (step 3).
   - `not_member`: the stale-entry rule.
   - `forbidden` with `data.capability` `base`: send `GET /v1/session/status` with the same session
     bearer and its stored `project` and `session` as query parameters. Only a verified
     `not_member` confirms departure: then the stale-entry rule. Any other probe result leaves the
     entry in place and returns the original join refusal (and T075's N6 line when the probe shows
     the exact stored session live). `cli-replay-not-ok` steps 0 and 13 (three requests: join,
     probe, one base-bearer retry).
3. Stale-entry rule, under the lock: remove the session entry only if it still equals the one
   used for the refusal; if it changed, keep it and return the original refusal. Otherwise clear
   the pending join's `replaces_session` in the same publication, then send the same join once
   with the base bearer and the **original retry key** (both bearers share the join's retry scope;
   the refusal left the key free). Return the base-bearer result. The first refusal is not shown
   and does not settle the attempt; the base-bearer result settles it per T072.
4. Rotation recovery (R-05, R-35): when the stored session bearer for C answers
   `unauthenticated`, look for a pending `session` entry for C whose `replaces_session` equals the
   stored session's id. Replay that entry's attempt as `session join --attempt` does: the retained
   request and key with the stored session bearer, then once with the base bearer if that answers
   `unauthenticated`. On a verified `joined` result, promote the pending bearer (T073), settle the
   rotation attempt, and proceed with the triggering command using the promoted bearer
   (`rec-rejoin-rotation-lost`). For a `Client` used by attach (WP14), the no-match or refused case
   returns the refusal so attach exits 2; expose that through whatever mode or option `api.go`
   declares.
5. `session join --attempt` for a lost rejoin reply uses the same bearer sequence (session bearer,
   then base bearer once on `unauthenticated`).
6. Membership binding, before resending any session-bearer attempt: the conversation's current
   session entry must have the attempt's `scope.project` and `scope.session`. A continuity rejoin
   keeps both, so the retry goes ahead (`cli-lost-begin` step 7). Any other session is `not_member`
   (exit 2) with `data` `{"reason": "membership_changed"}`, `attempt`, and command `agent-bus
   <command path> --attempt <ref> --discard`; nothing is sent (`cli-replay-not-ok` steps 17-18).
   When the entry is still the attempt's own (even if the server has since retired it), the replay
   is sent and the server's refusal is returned (`cli-replay-not-ok` step 11).

**Files**: `internal/cli/join.go`, `internal/cli/recovery.go`, and their tests.

**Validation**: a fake TLS server scripted per case: probe live -> original refusal, entry kept;
probe `not_member` -> base-bearer retry with the same `Idempotency-Key`, entry removed and
`replaces_session` cleared; entry changed under the lock by another writer -> kept, original
refusal; rotation recovery success then the triggering command uses the promoted bearer; rotation
replay refused -> stale-entry rule for join; membership binding refusal sends zero requests.

**Edge cases**: for a **non-join** command whose session bearer answers `unauthenticated` and
rotation recovery finds no match or is refused, surfaces.md "Sessions" says the CLI "removes the
stale entry and re-joins with the base bearer", while the "CLI" section defines the stale-entry
rule only for joins. Do not invent an automatic join with a guessed scope: return the original
`unauthenticated` envelope, leave the entry, and record the open point in your hand-off for the
orchestrator.

### Subtask T075: N6 stderr line and destructive `session remove`

**Purpose**: FR-019's stderr guidance on the session-bearer `forbidden` path, and the
confirmation-bound removal (surfaces.md "Destructive commands", "Sessions" `session.remove`).

**Steps**:
1. N6 (plan, amended 2026-11-29): print on stderr only when a join sent with the stored session
   bearer answered `forbidden` (`data.capability` `base`) **and** the status probe confirms that
   the exact stored session (same session id) is `idle` or `working`. Exact text, one line:

   `agent-bus: this conversation still has a live session <session id>; run agent-bus session leave with the same --conversation before joining another scope.`

   It names no caller text. stdout keeps the original refusal envelope unchanged. A base-bearer
   `state_conflict` (join step 3 carries its own CR-1 command; steps 4 or 5) prints nothing extra.
2. `session remove` with neither `--dry-run` nor `--confirm`: `confirmation_required`, nothing
   sent (`cli-remove-confirm` step 0).
3. `--dry-run`: send the dry run (unkeyed, no attempt record, no Idempotency-Key) and return it.
4. `--confirm`: send the dry run; write the preview to stderr (bus-minted ids and effect kinds
   only); compute the SHA-256 of the RFC 8785 form (`contract.Canonical`) of the preview's
   `effects`; then send the keyed removal (attempt recorded per T071/T072) with
   `expected_effects_sha256` set to that digest. A changed effect set returns the server's
   `approval_stale` unchanged. `--attempt` resends the retained removal body with that digest
   (R-30).
5. Lost keyed-removal reply (`outcome_unknown`): read `session status` for the target's project
   with `session` = target and `include_departed=true`, with the same bearer. If the session is
   `retired`: `session_record` `applied`, `addressed_mail` `kept`; `access` and every `work_claim`
   `unknown`. If the read fails or shows the session live: every entry `unknown`. Return
   `outcome_unknown` (exit 3), `data.effects` in preview order, with `attempt` and command
   (`cli-remove-unknown-effect` step 1); the replay settles (step 2).

**Files**: `internal/cli/join.go` (N6), `internal/cli/remove.go`, and their tests.

**Validation**: N6 printed exactly once, byte-equal, for a live exact session; not printed when
the probe shows another session id, `gone`, `not_member`, an error, or for any `state_conflict`;
remove: neither flag sends zero requests; `--confirm` sends dry run then keyed removal whose digest
equals the dry run's `effects_sha256`; lost reply verification for retired, live and failed reads.

### Subtask T076: Policy cache (CR-3 option a)

**Purpose**: give a replacement attach process its timer values (plan "Attach", "Timing source
for a replacement process"; data-model row for `policy/<C>.json`).

**Steps**:
1. Whenever a verified `session join` result for conversation C carries a non-null `policy`
   (`{"digest", "policy"}`), write `$XDG_STATE_HOME/agent-bus/policy/<C>.json` holding exactly the
   role policy's `expiry` object (`data.policy.policy.expiry`: `session_lease_seconds`,
   `heartbeat_seconds`, `retirement_seconds`, `observation_interval_seconds`, and any other member
   the `expiry` definition in `schemas/common.schema.json` has), serialised with
   `contract.Canonical`, via `platform.WriteAtomic(..., 0600)`; directory 0700. A continuity
   rejoin returns `policy: null`: leave the cache as it is.
2. Implement the reader that `api.go` declares for WP14 (for example on `Local`): returns the
   decoded expiry or an error when the file is missing, unreadable, of the wrong mode or invalid.
   WP14 owns the fallback (state-machines.md values, 30 s heartbeat and readiness, with one stderr
   diagnostic); WP12 only reports the error.
3. A cache write failure does not change the verified join's result or exit code (the join
   already settled); write one stderr diagnostic naming no path. Record this choice in the
   hand-off (the plan is silent on it).

**Files**: `internal/cli/policycache.go`, `internal/cli/policycache_test.go`.

**Validation**: written on an `awaiting_acknowledgement` join with policy; untouched by a
`joined` continuity rejoin; mode 0600; reader round-trips; missing, 0644 and corrupt files are
errors.

## Acceptance commands

```sh
export GOTOOLCHAIN=go1.27.4
test -z "$(gofmt -l .)"
go vet ./...
go test ./...      # runs the size, module and import-graph gates in internal/buildgate
go test ./internal/cli/...
go test -v -run TestSizeGate ./internal/buildgate
```

`go test ./internal/cli/...` must include the plan row's named cases: crash between every
publication pair; concurrent conversations; invalid success receipt; replay not ok. The vectors
themselves run later (WP13 `http-only`, WP15 `all-ci`); you cannot run them here without a server,
so model the cited vector steps as unit tests against an `httptest` TLS server.

## Size budget

- Plan row: WP12 adds about 1,300 lines; the `cli` component (`internal/cli` and
  `cmd/agent-bus`) stays at or under 2,550 expected, gate 3,200. `cli` is the second-tightest
  component (80% expected) and is measured at the end of WP12.
- Measure: `GOTOOLCHAIN=go1.27.4 go test -v -run TestSizeGate ./internal/buildgate`; paste the
  table into the hand-off.
- Rule (plan "Size gate per component"): a WP whose package passes 90% of its gate (cli 2,880
  lines) stops and reports before adding more.

## Definition of Done

- T071: attempt records written durably with the exact shape; reference, key, `intent_sha256`
  rules tested; `--attempt`, `--discard`, `--retry-key-file` behave as `cli-discard` and
  `cli-retry-key-file`; no retry key on stdout or stderr.
- T072: the ordered protocol per the D4 bearer-lock rule (lock only per bearer-store
  read-modify-write, pre-send re-check, `TestSweepBeforeRecordInterrupts`); the
  interrupted-preparation sweep; the settlement table; crash-injection tests at every named point;
  concurrent-conversation test; invalid-success-receipt, partial-write and replay-not-ok tests.
- T073: pending entries for all three kinds; promotion for issue, register, join, rejoin and
  acknowledge; nonce candidate before the minted session entry; supersession cleanup; reuse of a
  pending secret; registration-file digest check on replay.
- T074: bearer selection per command; probe on `forbidden`/`base`; stale-entry rule with the
  original key; rotation recovery; membership binding refusal with zero requests sent.
- T075: N6 line byte-exact and only on the confirmed path; `session remove` confirmation, digest
  binding and lost-reply verification.
- T076: policy cache written on verified joins with policy, reader for WP14.
- `internal/cli/stub_wp12.go` is deleted (sanctioned, in the hand-off); every exported signature WP01 declared is unchanged; no
  file outside the owned list is modified.
- All acceptance commands pass on Linux; Windows-specific code paths compile (`GOOS=windows go
  vet ./internal/cli/`).
- The hand-off lists the size table, the non-join stale-entry open point, and the policy-cache
  write-failure choice.
- Per-subtask completion is recorded by the orchestrator with
  `spec-kitty agent tasks mark-status <Txxx> --status done` (event-sourced), not by ticking a box.

## Risks

- **Losing a prospective secret** (data loss: a committed credential with no local secret).
  Mitigation: the D4 rule (pre-send re-check of the pending entry under the lock; sweep removes
  only `intent` null entries with no attempt record); crash tests at every point.
- **Replaying under another membership** (security). Mitigation: membership binding before every
  session-bearer resend; test asserts zero requests.
- **Clearing a changed entry** after a concurrent rejoin. Mitigation: compare-before-replace under
  the lock; test with a second writer.
- **Secret or nonce leakage to stdout/stderr.** Mitigation: renderer from WP11 plus explicit
  stderr assertions in every write-path test.
- **Interface drift with WP11 or WP14.** Mitigation: implement only `stub_wp12.go`'s method set;
  stop and report any needed change.
- **cli size gate.** Mitigation: measure after T072 and T074; stop at 90% (2,880 lines).
- **Windows rename and ownership.** Mitigation: rely on `platform` helpers only; no direct
  `os.Rename` or mode math in WP12 code.

## Reviewer Guidance

Reviewer: Claude (Sonnet), at most 2 review rounds. Lean rule C-005: a finding blocks only if it
is likely in normal use, or if it could lose or corrupt data, leak a secret or break security.

Check:
- the publication order (pending -> recorded -> re-check -> send -> sent -> promote / nonce ->
  session entry -> settle); the lock covers only each bearer-store read-modify-write, never the
  attempt-record publication or network I/O; a missing entry at the re-check ends `interrupted`;
- the sweep never removes a pending entry with `intent` set or with an existing attempt file;
- settlement matches the surfaces.md table, including `pending_reconciliation` under `--attempt`
  and usability checks on `ok`;
- the stale-entry rule compares the entry under the lock and resends with the original retry key;
- rotation recovery's bearer sequence, and that attach mode does not apply the stale-entry rule;
- membership binding sends nothing on a changed session;
- the N6 line text is byte-exact and printed only on the confirmed live path;
- `session remove --confirm` binds the keyed removal to the digest of the preview it printed;
- no bearer, retry key, nonce, registration secret or caller text on stdout or stderr;
- `--retry-key-file` uses `Fstat` on the already-open handle;
- `stub_wp12.go` deleted, `api.go` and WP11 files untouched, imports within `cli -> core,
  contract, platform, launcher`;
- the cli size stays under 2,880 lines.
