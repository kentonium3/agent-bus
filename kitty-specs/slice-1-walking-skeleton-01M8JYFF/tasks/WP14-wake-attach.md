---
work_package_id: WP14
title: 'Wake: agent-bus attach (MCP stdio)'
dependencies:
- WP12
- WP13
requirement_refs:
- FR-015
planning_base_branch: feat/slice-1-walking-skeleton
merge_target_branch: feat/slice-1-walking-skeleton
branch_strategy: Planning artifacts for this mission were generated on feat/slice-1-walking-skeleton. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/slice-1-walking-skeleton unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-slice-1-walking-skeleton-01M8JYFF
base_commit: a785d39ff07c98ddd05fd43154a438ea8b31f801
created_at: '2026-11-29T11:07:18.338970+00:00'
subtasks:
- T083
- T084
- T085
- T086
- T087
history:
- at: '2026-11-29T06:55:40Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: internal/wake/
create_intent:
- internal/wake/mcp.go
- internal/wake/mcp_test.go
- internal/wake/attach.go
- internal/wake/attach_test.go
- internal/wake/supervisor.go
- internal/wake/supervisor_test.go
- internal/wake/confirm.go
- internal/wake/confirm_test.go
- internal/wake/timers.go
- internal/wake/timers_test.go
- internal/wake/poller.go
- internal/wake/poller_test.go
- internal/wake/fakes_test.go
execution_mode: code_change
model: gpt-6.2-sol
owned_files:
- internal/wake/mcp.go
- internal/wake/mcp_test.go
- internal/wake/attach.go
- internal/wake/attach_test.go
- internal/wake/supervisor.go
- internal/wake/supervisor_test.go
- internal/wake/confirm.go
- internal/wake/confirm_test.go
- internal/wake/timers.go
- internal/wake/timers_test.go
- internal/wake/poller.go
- internal/wake/poller_test.go
- internal/wake/fakes_test.go
role: implementer
tags: []
tracker_refs: []
---

# Work Package Prompt: WP14 - Wake: agent-bus attach (MCP stdio)

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile specified in the frontmatter, and behave according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `codex`

If no profile is specified, run `spec-kitty agent profile list` and select the best match for this work package's `task_type` and `authoritative_surface`.

---

## Objective

Build `agent-bus attach` in `internal/wake`: an MCP stdio server (JSON-RPC 2.0, one message per
line) that keeps one conversation's session live, delivers the join menu, the role instructions
and the channel-nonce challenge to the provider, confirms the channel by nonce comparison, sends
the heartbeat and readiness reports, and hints pending deliveries, with exit codes 0 (stdin EOF)
and 2 (refused join or ended session). Every bus request and every bearer-store or attempt write
goes through `cli.Client` and `cli.Local`.

## Context

- **Why this WP exists.** FR-015 (spec.md): "As a provider, I want `agent-bus attach` as an MCP
  stdio server: handshake, the three session paths, instructions and nonce confirmation,
  heartbeat and readiness, wake hints, exit codes." Attach is slice 1's only wake path (User Story
  4). Acceptance for FR-015 is "`cli-attach` vectors (pending until the harness's fake provider
  lands) and attach unit tests". **WP14's acceptance is its unit tests** against an in-process
  fake MCP peer and an `httptest` TLS server. The `cli-attach` vectors and
  `rec-attach-rotation-lost` stay `pending` (harness gap) until the harness mission's fake
  provider lands; WP15 and the orchestrator run them, not you.
- **Preconditions.** WP01 passed its per-WP review and its Codex interface-gate review (I-1 to
  I-15); treat its `api.go` files as frozen.
  WP12 (CLI writes: attempts, pending entries, promotion, rotation recovery, nonce candidate,
  policy cache) and WP13 (install, launcher seams, first integrated path) are merged into your
  base. So `cli.Client`, `cli.Local` and `launcher.ClaudeCode` are real code, not stubs.
- **Who depends on WP14.** WP15 (final integration) runs every CI vector (210 with CR-5) and
  reports harness gaps; the attach vectors are among the gaps until the fake provider lands. A
  product failure WP15 finds in attach comes back to WP14 through the orchestrator.
- **Stub convention** (plan "Stub convention"). WP01 wrote `internal/wake/api.go` (frozen) with
  `Main(args []string, stdin io.Reader, stdout, stderr io.Writer) int`, and
  `internal/wake/stub_wp14.go` holding its body, returning `contract.ErrNotBuilt` or exit 2. You
  delete `stub_wp14.go` and add your own files, so every intermediate state compiles. That
  deletion is a **sanctioned out-of-plan edit** (the stub is WP01's file): spec-kitty may print an
  ACTIVE_WP_SCOPE_VIOLATION warning for it, which is expected; record it in the hand-off. It is
  the only edit to a WP01 file you may make. A change to a frozen `api.go` (wake's, cli's or
  launcher's) or to another WP's file is an **interface amendment**: STOP and report to the
  orchestrator, who approves and records it here. Never edit it unilaterally.
- **Import rule** (plan "Inter-component interfaces" plus orchestrator decision D3 item 9,
  enforced by `TestImportGraph`, checked by gate item I-3): `wake -> cli, launcher, contract`,
  plus the standard library. The `wake -> contract` edge is frozen in WP01's allowed-import
  table, so you may use `contract`'s refusal-code constants (and `contract.ErrNotBuilt`) instead
  of string literals when you inspect the refusal `cli.Client` returns. wake does **not** import
  `core`, `platform` or `storage`; owner-only file writes, path derivation and random ids for bus
  requests are `cli`'s. If you find you need any other edge (for example `wake -> platform` for
  file helpers), STOP and report it; do not widen the table.
- **Interfaces consumed** (frozen by WP01, implemented by WP11/WP12). WP01's T006 declares in
  `internal/cli/api.go`: "`type Client` (bearer selection, attempts, transport; used by wake) and
  `type Local` (local operations: client config, bearer store, install writes), with their
  constructors and the methods wake calls (a request call returning the parsed envelope; local
  state reads)". Read the actual signatures in `internal/cli/api.go` before writing any code and
  use only those. WP12's prompt adds: the policy-cache reader ("for example on `Local`") returns
  the decoded expiry or an error when the file is missing, unreadable, of the wrong mode or
  invalid; a `Client` used by attach returns the refusal on a failed rotation recovery so attach
  exits 2 ("through whatever mode or option `api.go` declares"); and WP12 implements the nonce
  candidate writer if `api.go` declares a `Local` method for it (used by `attach
  --channel-nonce`). If any capability below has no declared method, that is an interface
  amendment: STOP and report.
- **Provider seam** (plan "Seams"): `launcher.Provider` with `ChannelMethod() string`;
  `launcher.ClaudeCode` returns `notifications/claude/channel`. Take the notification method from
  `launcher.ClaudeCode.ChannelMethod()` rather than a second literal. Attach launches nothing
  (`launcher.Terminal` stays `unsupported`; no fake terminal, lead ruling).

### Plan "Attach (MCP stdio)", copied (revised 2026-11-29, round 1 #13)

> `wake.Main(args, stdin, stdout, stderr)`. Concurrency:
> - one **stdin reader** goroutine (JSON-RPC requests, `ping`, EOF -> exit 0);
> - one **stdout writer** goroutine owning stdout; every notification and response goes through
>   its channel, so lines never interleave;
> - one **supervisor** goroutine owning the session state machine (`reconnect`, `resume`, `first
>   join`), started after the handshake;
> - independent **timers**: heartbeat (`session.refresh` every `heartbeat_seconds`, keyed, also
>   while the channel is unconfirmed), readiness (`observation.report` immediately on the first
>   nonce equality, then every `observation_interval_seconds`; unkeyed, random `observation_id`),
>   local state poll every `heartbeat_seconds` (scoped join; candidate file
>   `$XDG_STATE_HOME/agent-bus/channel/<C>.nonce`, deleted on either outcome; constant-time
>   comparison; a mismatch sends a fresh confirmation request);
> - a **poller** goroutine for the wake long poll, with its own cancellable context, so a 30 s
>   `message.read` never blocks a heartbeat, a ping or EOF. It pages with `after` while `more`,
>   hints each not-yet-hinted pending delivery once per process, reports `wake_notification`, and
>   waits `heartbeat_seconds` before the next read when a page held only hinted deliveries.
>
> All requests go through `cli.Client` and `cli.Local`, so bearer selection, attempts, pending
> entries and rotation recovery are the CLI's code. The nonce is 32 random bytes base64url, in
> memory only. Exit 0 on stdin EOF, 2 after a refused join or an ended session.

**Timing source for a replacement process, CR-3 option (a)** (approved by the lead 2026-11-29):
a reconnect has no policy in hand (`session.refresh` returns only the session view; a continuity
join returns `policy: null`). The CLI (WP12) writes the verified role policy's `expiry` to
`$XDG_STATE_HOME/agent-bus/policy/<C>.json` whenever a verified join result for C carries
`policy`, and attach reads it on reconnect. "When the cache is missing or unreadable, attach falls
back to the documented slice-1 timer values (`docs/design/state-machines.md:691`: heartbeat 30 s
within a 90 s lease; the table states no observation interval, so readiness reports also use
30 s) and writes one stderr diagnostic saying it is using the fallback and why. It never fails
silently and never runs without a heartbeat." Follow-up for a server-side source: issue #10.

**Data model rows** (data-model.md): `channel/<C>.nonce` is one line, `cli` writes candidates,
`wake` reads and deletes. The channel nonce and its confirmation live only in the attach process.
The hinted-delivery set is per process; a restart may hint again.

**Sections to consult for detail:** surfaces.md "The wake channel: agent-bus attach" (steps 1-6,
the normative text; quoted in the subtasks below), "Sessions" (Rotation recovery), "CLI" (Which
bearer, pending entries, Local inputs on replay, bearer-store lock), "Observations", "Messages"
(`message.read`: paging, `wait_seconds`); schemas `schemas/http/observation.report.request.schema.json`,
`session.refresh.request.schema.json`, `message.read.request.schema.json` and their responses,
`schemas/common.schema.json` `$defs/expiry`, `observation_id` (`^o-[0-9a-z]{26}$`),
`conversation_ref`; `schemas/local/wake-config.schema.json`; vectors `vectors/cli-attach.json` (9
vectors) and `vectors/cli-recovery.json` `rec-attach-rotation-lost`; contract-tests.md "The
per-conversation wake channel: agent-bus attach".

## Owned files

You own exactly these 13 new files (the frontmatter `owned_files`), each test beside its source:

- `internal/wake/mcp.go`, `internal/wake/mcp_test.go`: JSON-RPC framing, handshake, stdin reader,
  stdout writer.
- `internal/wake/attach.go`, `internal/wake/attach_test.go`: the body of `Main`, argument
  parsing, wiring of the goroutines; end-to-end runs against the fakes.
- `internal/wake/supervisor.go`, `internal/wake/supervisor_test.go`: the three session paths,
  exit decisions.
- `internal/wake/confirm.go`, `internal/wake/confirm_test.go`: instructions, nonce, candidate
  comparison.
- `internal/wake/timers.go`, `internal/wake/timers_test.go`: heartbeat, readiness, timing source
  (CR-3).
- `internal/wake/poller.go`, `internal/wake/poller_test.go`: long poll, paging, hints,
  `wake_notification`.
- `internal/wake/fakes_test.go`: the fake MCP peer and the `httptest` TLS bus.

Sanctioned out-of-plan edit: **delete `internal/wake/stub_wp14.go`** (WP01's file; expect an
ACTIVE_WP_SCOPE_VIOLATION warning; record it in the hand-off). If you need one more file in
`internal/wake`, that is a small out-of-map edit: add it and record it with a one-line rationale
in the hand-off.

Frozen, WP01's, **do not edit**: `internal/wake/api.go` and
`internal/wake/helpers_test.go` (reuse its helpers if useful).

**Read but do not edit:** `internal/cli/**` (api.go and WP11/WP12 files), `internal/launcher/**`,
`internal/contract/**`, `internal/platform/**`, `cmd/agent-bus/*` (WP01 routes `attach` to
`wake.Main`), `internal/buildgate/**`, everything under `docs/design/`, and this mission's
`plan.md`, `spec.md`, `research.md`, `data-model.md`.

## Boundaries

- Public repo: no host, machine or tailnet names, IPs (documentation ranges only), personal paths, account names, emails, session ids, secrets or tokens. Use placeholders.
- Never print the process environment (no env, printenv, set, export -p, full `go env`, os.Environ dumps). Check one named variable at a time, and only whether it is set.
- Wait on background jobs by PID (`wait $pid`), never with `pgrep -f`.
- Edit only the WP's owned files. Run no git write commands, no spec-kitty commands and no network calls; the modules are cached. Go is `GOTOOLCHAIN=go1.27.4`.
- No product code in cmd/contract-test or internal/contracttest (mission B owns those).
- Frozen contracts: change docs/design only where the WP says (CR-1, CR-2, freeze notes).

WP14 additions:

- WP14 changes nothing under `docs/design`.
- Tests set `XDG_CONFIG_HOME`, `XDG_STATE_HOME` and `HOME` with `t.Setenv` to `t.TempDir()` paths;
  never read or touch the real account's files. The fake bus is an `httptest` TLS server on
  loopback only (NFR-005), with a test certificate for a placeholder name such as
  `bus.example.test`.
- stdout is the MCP transport: it carries only JSON-RPC lines, never an envelope or a diagnostic.
  Neither stdout nor stderr ever carries a bearer, a retry key or a registration secret; the
  nonce appears only inside the two channel notifications on stdout, never on stderr. Assert this
  in tests.
- No goroutine leaks: every goroutine stops when `Main` returns (tests run with `-race` locally
  where available and check that `Main` returns promptly after stdin EOF).

## Branch Strategy

- Planning base and merge target: `feat/slice-1-walking-skeleton`. Mission branch:
  `kitty/mission-slice-1-walking-skeleton-01M8JYFF`.
- Execution worktrees are allocated per computed lane from `lanes.json`; never pick a base branch
  by hand.
- Implementation command (run by the orchestrator, not by you; you run no spec-kitty commands):
  `spec-kitty agent action implement WP14 --agent codex --mission slice-1-walking-skeleton-01M8JYFF`

### Subtask T083: MCP stdio JSON-RPC: handshake, stdin reader, single stdout writer

**Purpose**: the transport half of attach (surfaces.md wake channel step 1 and the transport
paragraph; plan "Attach", stdin reader and stdout writer).

**Steps**:
1. Argument parsing in `Main`: exactly `attach --conversation <C>` (as written by
   `local.wake-config`: `args` `["attach", "--conversation", C]`), or `attach --conversation <C>
   --channel-nonce <N>` (see T085). Whether `args[0]` is `"attach"` depends on how WP01's
   `cmd/agent-bus/main.go` calls `wake.Main`; read it and match. `C` must match
   `^[A-Za-z0-9._:-]{1,128}$`. Bad arguments: exit 2 with one stderr line that does not echo the
   caller's token.
2. Framing: one JSON-RPC 2.0 message per line on stdin and stdout (newline-delimited, no
   embedded newlines; `encoding/json` output has none). Read with a `bufio.Reader` and a line cap
   generous enough for MCP traffic (for example 1 MiB); a line over the cap or not valid JSON gets
   a JSON-RPC error `-32700` (parse error) with `id` null and the reader continues.
3. Requests and answers:
   - `initialize` -> result exactly `{"protocolVersion": "2025-06-18", "capabilities":
     {"experimental": {"claude/channel": {}}}, "serverInfo": {"name": "agent-bus", "version":
     <release>}}`. Use the release string the binary already has (look for a version constant in
     `cmd/agent-bus` or `cli`; if none is reachable from `wake` under the import table, use a
     package constant and note it in the hand-off).
   - `notifications/initialized` -> no answer; this ends the handshake and starts the supervisor.
   - `ping` -> result `{}`.
   - `tools/list` -> result `{"tools": []}` (slice 1 has no tools).
   - Any other request with an `id` -> error `-32601` (method not found). Any other notification
     (no `id`) -> ignored. Echo the request's `id` exactly as received (number or string; keep it
     as `json.RawMessage`).
4. The **stdin reader** goroutine owns stdin. On EOF (or a read error) it signals shutdown: the
   supervisor, timers and poller contexts are cancelled, in-flight HTTP calls are abandoned, and
   `Main` returns **0** (surfaces.md step 6). EOF wins over an exit-2 decision that has not yet
   been taken; once the supervisor decided exit 2, that decision stands.
5. The **stdout writer** goroutine owns stdout: every response and every notification is a value
   sent on one channel; the writer marshals and writes it followed by `\n`. Nothing else writes
   stdout, so lines never interleave. A write error ends attach like EOF (the provider is gone).
6. Notifications use method `launcher.ClaudeCode.ChannelMethod()` (`notifications/claude/channel`)
   with `params` `{"content": ..., "meta": {...}}` exactly as T085 and T087 give.
7. Diagnostics go to stderr only, one line each, prefixed `agent-bus: ` as the CLI does, naming no
   path, bearer, nonce or caller text (bus-minted ids are allowed).
8. A completed handshake makes no readiness claim (surfaces.md step 3, last sentence).

**Files**: `mcp.go`, `mcp_test.go`, and the `Main` body in `attach.go`.

**Validation** (`mcp_test.go`, with an in-process fake peer over `io.Pipe`):
- `initialize` answer byte-equal to the frozen object (decode and compare structurally, member
  for member); `ping` and `tools/list` answers; unknown method `-32601`; malformed line `-32700`.
- Many notifications from several goroutines plus ping answers never interleave (each stdout line
  decodes as one JSON object).
- Closing stdin returns 0 within a short bound even while a fake `message.read` is held open.

**Edge cases**: requests before `initialize` are answered (ping) but the supervisor starts only
after `notifications/initialized`; a second `initialize` gets the same answer and does not start a
second supervisor.

### Subtask T084: Supervisor: the three session paths and exit codes

**Purpose**: choose and drive the session path from local state (surfaces.md step 2), through
`cli.Client` / `cli.Local` only.

**Steps** (surfaces.md step 2, quoted):
1. **Reconnect.** "With a session entry for `C`, attach sends `session.refresh` with that
   session's own bearer and without presence. On `ok`, the session is live. On `session_expired`,
   attach rejoins with continuity by the CLI's `session join` rule, using the gone session's own
   bearer and installing the pending replacement secret on the verified `joined` result. On
   `unauthenticated`, attach first applies the recovery rule in Sessions and CLI attempts (R-05).
   A remaining `not_member` or `unauthenticated` ends attach with exit 2 and a diagnostic on
   stderr." The continuity join and the recovery replay are `cli.Client`'s code (WP12): call it;
   do not rebuild pending entries, attempts or the bearer sequence in wake. Rotation recovery in
   attach mode never applies the stale-entry rule: a refused or missing recovery exits 2
   (surfaces.md Rotation recovery: "while attach exits 2"). After a reconnect or a continuity
   rejoin the session is live but the channel is unconfirmed: request confirmation (T085).
2. **Resume a join.** "With a pending join and no session entry for `C`, attach uses the base
   bearer and a fresh retry key to join for the pending entry's scope and prospective secret
   hash, without `from_intent`. Join step 5 returns the pending intent in its current state with
   its choices and policy. Attach sends instructions when the intent is
   `awaiting_acknowledgement`, or the menu when it is `available`. The pending entry remains until
   mint or supersession under the CLI's pending-entry rules."
3. **First join.** "With neither entry, attach sends `session.join` for `C` with the base bearer
   and no scope, storing the prospective session secret in the pending entry. It sends the menu
   result in one `notifications/claude/channel` notification listing the choice commands
   verbatim, with `params.meta` equal to `{"intent": <intent id>}`. When the conversation runs a
   choice command, the CLI records the scoped join for `C`. Attach checks local state every
   `heartbeat_seconds` and takes the resume path when it sees that scoped join." Menu content: the
   choice commands from the join result, verbatim, one per line after a short `agent-bus:` lead
   line (vector `attach-wake-hint` asserts `notification_menu_choice` equals a choice command such
   as `agent-bus session join --conversation <C> --project <project> --role <role> --from-intent
   <intent id>`). `meta` holds only `intent`.
4. **Waiting for the mint.** While the intent is `awaiting_acknowledgement` (instructions sent),
   poll local state every `heartbeat_seconds` (`cli.Local` read). When the minted session entry
   for C appears (governance acknowledge promotes it), the session is live: run the candidate
   check (T085) first, then start the heartbeat (T086) and the poller (T087). A menu answered with
   a new scoped join switches to the resume path (step 2) on the next poll.
5. **Exit 2** with one stderr line naming the code (and bus-minted ids only) when: a join is
   refused (any refusal `cli.Client` returns from `session.join`, for example `not_member`,
   `forbidden`, `state_conflict`, `unauthenticated` for a revoked base bearer); recovery leaves
   `not_member` or `unauthenticated`; a heartbeat or read answers `not_member` (the session was
   left, removed or retired: an ended session). Exit 2 cancels the timers and the poller, flushes
   the stdout writer, and returns.
6. **Live-session expiry while running.** A heartbeat or held read that answers
   `session_expired` means the session is `gone`, not ended: take the reconnect rule's
   `session_expired` branch (continuity rejoin through `cli.Client`), then request confirmation
   with a fresh nonce. The plan states this rule only for start-up; apply the same supervisor
   function and record the choice in the hand-off.
7. **Transport outcomes.** `bus_unreachable` and `outcome_unknown` are not refusals: do not exit.
   Write one stderr diagnostic per episode (not per retry) and retry the same step after
   `heartbeat_seconds`; the CLI keeps the attempt, so the retry is the CLI's replay with the same
   key (vector `rec-attach-rotation-lost` relies on a lost rejoin reply being recovered by the
   next process). Record this choice in the hand-off (the plan is silent on it).
8. The supervisor is the only goroutine that changes session state (path, live session id,
   outstanding nonce, confirmed flag); the timers and the poller read it through the supervisor
   (channels or a mutex-guarded snapshot) and report results back to it.

**Files**: `supervisor.go`, `supervisor_test.go`.

**Validation** (fake bus + fake peer; local state written into the temp XDG dirs with the CLI's
own writers where `cli.Local` exposes them, otherwise as fixture files matching
`schemas/local/client-config.schema.json` and `bearer-store.schema.json`, mode 0600 in 0700 dirs):
- first join: one menu notification, `meta` exactly `{"intent": <id>}`, choice commands verbatim;
- scoped join appears -> resume path -> instructions notification;
- reconnect `ok` -> confirmation request, heartbeat runs;
- reconnect `session_expired` -> continuity rejoin through `cli.Client` -> same session id;
- reconnect `unauthenticated` with no matching pending rotation -> exit 2, stderr names the code;
- join refused -> exit 2; heartbeat `not_member` -> exit 2;
- `bus_unreachable` on first refresh -> no exit, retried after `heartbeat_seconds`.

### Subtask T085: Instructions and nonce confirmation

**Purpose**: certify the channel only in the process that compared the nonce (surfaces.md step
3; R-04, R-21, R-28).

**Steps**:
1. Nonce: 32 bytes from `crypto/rand`, encoded `base64.RawURLEncoding` (43 characters, no
   padding). Held only in process memory: never written to a file by wake, never on stderr.
2. **Instructions** (intent `awaiting_acknowledgement`, from the first join or the resume path),
   one notification, exactly:
   `{"jsonrpc": "2.0", "method": "notifications/claude/channel", "params": {"content": "agent-bus:
   your instructions as <role> in <project> follow. <the role's instructions, verbatim>
   Acknowledge them by running: agent-bus governance acknowledge --conversation <C> --intent
   <intent id> --digest <role digest> --channel-nonce <nonce>", "meta": {"intent": <intent id>,
   "digest": <role digest>, "channel_nonce": <nonce>}}}`. Role, project, instructions and digest
   come from the join result's `policy` (and intent); keep the instructions byte-for-byte.
3. **Confirmation request** ("On reconnect, rejoin with continuity, or an acknowledgement outside
   the channel"), one notification, exactly:
   `{"jsonrpc": "2.0", "method": "notifications/claude/channel", "params": {"content": "Confirm
   this wake channel by running: agent-bus attach --conversation <C> --channel-nonce <nonce>",
   "meta": {"channel_nonce": <nonce>}}}`. Each request uses a **fresh** nonce and replaces the
   outstanding one.
4. **Candidate check** (local state poll every `heartbeat_seconds`, and once immediately when the
   session becomes live): read `$XDG_STATE_HOME/agent-bus/channel/<C>.nonce` through the `cli`
   path helper or reader that `api.go` declares; if a candidate exists, **delete it on either
   outcome**, then compare with the outstanding nonce using `crypto/subtle.ConstantTimeCompare`
   (equal lengths first; a length mismatch is a mismatch). Equality confirms the channel for this
   process only, and triggers the immediate readiness report (T086). A mismatch leaves readiness
   unreported and sends a new confirmation request with a fresh nonce. Compare "before sending
   another challenge" (surfaces.md): never issue a new nonce while an unchecked candidate is
   waiting.
5. **Out-of-band acknowledgement.** `governance acknowledge` writes the candidate before the
   minted session entry becomes visible, so when attach first sees the entry, an in-channel
   acknowledgement has left a candidate. No candidate at that moment, or a mismatch, means the
   acknowledgement came from outside the channel or carried a wrong nonce: send a confirmation
   request. Vectors: `attach-ack-out-of-band` (readiness `wake_unknown`), `attach-wrong-nonce`
   (zero `wake_readiness` observations stored).
6. **Muted replacement.** A replacement process starts unconfirmed and keeps refreshing; it never
   reports readiness unless its own comparison succeeds, so the predecessor's readiness ages out
   (`attach-muted-replacement`). Confirmation is never persisted or inherited.
7. **`attach --conversation C --channel-nonce N`** (the command the confirmation request names):
   write `N` as the candidate through the `cli.Local` writer WP12 implements, then exit 0 with no
   output on stdout or stderr, without starting MCP or contacting the bus ("The option stays local
   to the CLI"). If `api.go` declares no such writer, STOP and report (interface amendment).
   Validate `N` against the nonce form (43 base64url characters) before writing; an invalid value
   is exit 2 with a stderr line that does not echo it.

**Files**: `confirm.go`, `confirm_test.go` (and the `--channel-nonce` branch in `attach.go`).

**Validation**:
- instructions and confirmation notifications decode to exactly the frozen objects;
- nonce length 43, alphabet `[A-Za-z0-9_-]`, two nonces differ;
- matching candidate: file deleted, readiness report sent immediately;
- wrong candidate: file deleted, no readiness report, a new confirmation request with a different
  nonce;
- no candidate when the minted entry appears: confirmation request, no readiness;
- `--channel-nonce` writes the candidate (mode 0600) and exits 0 with empty stdout and stderr;
- the nonce never appears on stderr in any test.

### Subtask T086: Timers: heartbeat, readiness, timing source (CR-3)

**Purpose**: keep the lease and report readiness on independent schedules (surfaces.md step 4;
OI-22, OI-39; plan CR-3).

**Steps**:
1. **Timing source**, decided once per live session, in this order:
   (a) the `policy.expiry` of the join result in hand (first join or resume path carries
   `policy`); (b) the per-conversation cache through the `cli` reader (WP12,
   `$XDG_STATE_HOME/agent-bus/policy/<C>.json`); (c) the fallback: `heartbeat_seconds` 30 and
   `observation_interval_seconds` 30, with **one** stderr diagnostic, for example `agent-bus:
   no cached role policy for this conversation (<reason class: missing | unreadable | invalid>);
   using the slice-1 default timers (heartbeat 30 s, readiness 30 s).` Name no path. Never fail
   and never run without a heartbeat. Values come from `$defs/expiry` (`heartbeat_seconds` and
   `observation_interval_seconds`, integers 1 to 3600).
2. **Heartbeat**: once the session is live, `session.refresh` with body `{"schema_version": 1}`
   (no `presence`) every `heartbeat_seconds`, **including while the channel is unconfirmed**.
   Refresh is keyed (Idempotency-Key): use the `cli.Client` keyed-write call so the key and attempt
   are the CLI's. Use a `time.Ticker` (or timer reset after each tick) independent of the poller:
   a held `message.read` must never delay it. A tick that finds the previous refresh still in
   flight skips rather than queues. Results go to the supervisor (T084 steps 5-7).
3. **Readiness**: on the first nonce equality, send `observation.report` immediately, then every
   `observation_interval_seconds`, on its own ticker (not tied to the heartbeat;
   `attach-readiness-timing` uses heartbeat 2 s and observation interval 4 s). Body, exactly the
   frozen shape (`op.observation.report.request:1`): `{"schema_version": 1, "observation_id":
   "o-<26 chars [0-9a-z]>", "subject": "wake_readiness", "value": "ready", "observed_at": <RFC
   3339 UTC time in the contract's time format>, "interval_seconds":
   <observation_interval_seconds>}`. A new random `observation_id` per report (crypto/rand,
   base36 lowercase, 26 characters); **no Idempotency-Key** (use the unkeyed call the `cli` API
   declares for this operation). Before confirmation, attach sends no readiness observation. After
   a continuity rejoin or a new confirmation request, readiness stops until the next equality.
4. The time format for `observed_at` must match `$defs/time` in `common.schema.json`; use the
   `cli` helper if one is exposed, otherwise format to the same pattern and test it against the
   schema pattern.
5. Timers stop on exit, on EOF, and while the session is not live.

**Files**: `timers.go`, `timers_test.go`.

**Validation**:
- policy from the join result wins over the cache; cache read on reconnect; missing, 0644 and
  corrupt cache each give the fallback with exactly one stderr line (assert the count);
- heartbeat requests carry an Idempotency-Key and no `presence`; readiness requests carry none
  and a fresh `observation_id` matching `^o-[0-9a-z]{26}$`;
- readiness: zero reports before equality, one immediately after, then at the observation
  interval, independently of the heartbeat interval;
- heartbeat continues while unconfirmed.

**Edge cases**: tests may lower an unexported time unit (default `time.Second`) so intervals run
in milliseconds, but the values sent on the wire (`interval_seconds`, `wait_seconds`) stay the
integer seconds from the policy.

### Subtask T087: Poller, hints, and the end-to-end tests

**Purpose**: wake the provider for pending mail without starving anything else (surfaces.md step
5; plan "Attach", poller), and the WP's acceptance tests.

**Steps**:
1. One poller goroutine with its own cancellable context, started when the session is live and
   cancelled on exit, EOF, or loss of the live session.
2. Loop: `message.read` with `wait_seconds` `30` (query values are strings: `"30"`), no `kind`
   filter, default `limit`; "while `more` is true it continues with `after` set to the last item's
   sequence". Each cycle starts from no `after` (the whole inbox); `after` is a page token only.
   The client response deadline is the wait plus `response_timeout_seconds` (the CLI's).
3. Hints: for items whose `delivery.consumption` is `pending` and whose delivery id this process
   has not hinted, send one notification, exactly: `{"jsonrpc": "2.0", "method":
   "notifications/claude/channel", "params": {"content": "agent-bus: new deliveries are pending;
   run agent-bus message read.", "meta": {"deliveries": [<delivery ids>]}}}`, one notification per
   cycle listing every newly hinted id in read order; then report `observation.report`
   `{"subject": "wake_notification", "value": "notified", ...}` with the same body rules as T086
   (fresh `observation_id`, `interval_seconds` = `observation_interval_seconds`, no key). Record
   the ids in the per-process hinted set. A hint changes no delivery state; a restarted process may
   hint again. `leased` and `stalled` items are never hinted.
4. "When a read returns only deliveries already hinted, the next read waits `heartbeat_seconds`
   first" (the long poll answers at once while matches exist, so without this the poller would
   spin). An empty idle answer (`ok`, empty `items`) re-polls at once.
5. Read results: `session_expired` or `not_member` go to the supervisor (T084); transport outcomes
   retry after `heartbeat_seconds`; a `wake_notification` report failure is a stderr diagnostic,
   not an exit.
6. **Fakes for the tests** (your `_test.go` files):
   - Fake MCP peer: drives `Main` through `io.Pipe` for stdin and stdout, sends `initialize` and
     `notifications/initialized`, collects every notification, can run the confirmation command
     itself (calls `Main` with `--channel-nonce`, like a cooperative provider) or stay muted.
   - Fake bus: `httptest.NewUnstartedServer` with a TLS certificate generated in the test for
     `bus.example.test`, started on loopback; the client config's origin is
     `https://bus.example.test:<port>`, `connect` is the listener address, the trust root file is
     the test CA PEM. It answers `session.join`, `session.refresh`, `observation.report` and
     `message.read` with envelopes valid for their response schemas, records every request
     (method, path, headers, body) and can hold `message.read` open until its context ends. If
     your test files may import `internal/schemacheck` (test-only), validate the fake's replies
     against the response schemas so the fake cannot drift; otherwise copy reply bodies from the
     vectors' expected envelopes.
7. **Named tests** (plan WP14 row, plus the dispatch's named cases):
   - `TestHandshake` (T083).
   - `TestWrongNonce`: wrong candidate -> deleted, no readiness, fresh confirmation request.
   - `TestRestart`: a second `Main` on the same XDG state reconnects with `session.refresh`, keeps
     the session id, requests confirmation, hints pending mail again.
   - `TestMutedReplacement`: first process confirmed and reported readiness; replacement never
     confirms, keeps refreshing, sends zero readiness reports.
   - `TestPollNeverDelaysHeartbeat`: fake bus holds `message.read` for 30 s; with heartbeat 2 s
     the bus records at least two refreshes within about 5 s of real time, `ping` is answered, and
     stdin EOF returns 0 promptly. (Use real seconds here: this test is the guard on the goroutine
     model.)
   - `TestHintOnce`: two cycles returning the same pending delivery -> one hint, one
     `wake_notification`; the second cycle waits `heartbeat_seconds`; a new pending delivery is
     hinted.
   - `TestPagingWithAfter`: `more: true` -> next read carries `after` = last item's sequence.
   - `TestTimerFallback`: no cache on reconnect -> 30 s values and exactly one diagnostic.

**Files**: `poller.go`, `poller_test.go`, `attach_test.go`, `fakes_test.go`.

**Validation**: `GOTOOLCHAIN=go1.27.4 go test ./internal/wake/...` passes on Linux; keep the
whole package's test time reasonable (aim under 60 s; only the starvation test needs real seconds).

## Acceptance commands

```sh
export GOTOOLCHAIN=go1.27.4
test -z "$(gofmt -l .)"
go vet ./...
go test ./...      # runs the size, module and import-graph gates in internal/buildgate
go test ./internal/wake/...
go test -v -run TestSizeGate ./internal/buildgate
GOOS=windows go vet ./internal/wake/
GOOS=darwin go vet ./internal/wake/
```

`go test ./internal/wake/...` must include the plan row's cases: handshake, wrong nonce, restart
and muted replacement against a fake MCP peer and an `httptest` TLS server, and a 30 s poll that
never delays a 2 s heartbeat. The `cli-attach` vectors are not part of WP14's acceptance: they stay
`pending` until the harness mission's fake provider lands.

## Size budget

- Plan row: wake about 900 production lines; gate 1,900 (`internal/wake`, non-test `.go` files,
  raw lines).
- Measure: `GOTOOLCHAIN=go1.27.4 go test -v -run TestSizeGate ./internal/buildgate`; paste the
  table into the hand-off.
- Rule (plan "Size gate per component"): a WP whose package passes 90% of its gate (wake 1,710
  lines) stops and reports before adding more.

## Definition of Done

- T083: handshake answers exactly as frozen; ping, tools/list, unknown method and parse errors;
  one stdout writer; EOF -> exit 0 promptly with a held read.
- T084: three session paths through `cli.Client`/`cli.Local` only; menu with `meta` `{"intent"}`
  only and verbatim commands; resume on a scoped join; exit 2 on a refused join, failed recovery
  or `not_member`; continuity rejoin on `session_expired`; transport outcomes retried.
- T085: 32-byte base64url nonce in memory only; both notification texts exact; candidate deleted
  on either outcome; constant-time compare; mismatch -> fresh request, no readiness;
  `--channel-nonce` writes the candidate and exits 0 silently.
- T086: timing source order (join policy, cache, fallback with one diagnostic); keyed heartbeat
  every `heartbeat_seconds` also while unconfirmed; unkeyed readiness immediately on equality,
  then every `observation_interval_seconds`, never before confirmation.
- T087: independent poller with paging, once-per-process hints of `pending` deliveries only,
  `wake_notification` report, `heartbeat_seconds` back-off on hinted-only pages; all named tests
  pass.
- `internal/wake/stub_wp14.go` deleted (recorded in the hand-off as the sanctioned edit);
  `internal/wake/api.go`, `helpers_test.go` and every file not in `owned_files` untouched, apart
  from any recorded out-of-map file; imports within `wake -> cli, launcher, contract` (+ stdlib).
- No bearer, retry key or registration secret on stdout or stderr; no nonce on stderr.
- All acceptance commands pass on Linux; Windows and macOS vet cleanly.
- Hand-off lists: the size table; the `session_expired`-while-running and transport-retry choices;
  any interface amendment requested; the `serverInfo.version` source; the stub deletion and any
  out-of-map file.
- Per-subtask completion is recorded by the orchestrator with
  `spec-kitty agent tasks mark-status <Txxx> --status done` (event-sourced), not by ticking a box.

## Risks

- **Starvation** (a held read blocking heartbeat, ping or EOF, so the lease lapses). Mitigation:
  separate goroutines and contexts; `TestPollNeverDelaysHeartbeat` with real seconds.
- **False readiness** (security of the wake claim: a muted or replaced channel reported ready).
  Mitigation: confirmation only in-process after constant-time equality; never persisted; tests
  for wrong nonce, out-of-band acknowledgement and muted replacement.
- **Bearer or nonce leakage.** Mitigation: all requests through `cli.Client`; stderr assertions in
  every test; nonce only in the two notifications.
- **Duplicating CLI logic** (bearer sequence, attempts, pending entries in wake), which would
  diverge from WP12 and could lose a rotated secret. Mitigation: call `cli` only; any gap is an
  interface amendment, not a reimplementation.
- **Interleaved stdout lines** corrupting the MCP stream. Mitigation: single writer goroutine;
  concurrency test.
- **Goroutine leaks or a hung exit.** Mitigation: one root context cancelled by EOF or exit 2;
  tests assert `Main` returns.
- **Import-table pressure** (wanting `platform`, `core` or `storage`; `contract` is allowed).
  Mitigation: stop and report.
- **Slow or flaky timing tests.** Mitigation: unexported time unit for most tests; real time only
  for the starvation test, with generous bounds.

## Reviewer Guidance

Reviewer: Claude (Sonnet), at most 2 review rounds. Lean rule C-005: a finding blocks only if it
is likely in normal use, or if it could lose or corrupt data, leak a secret or break security.

Check:
- the `initialize` result, the menu, instructions, confirmation and hint notifications against
  surfaces.md "The wake channel" text, member for member;
- the goroutine model: one stdin reader, one stdout writer, one supervisor, independent heartbeat
  and readiness tickers, a poller with its own context; no shared mutable state without
  synchronisation (`go test -race` where available);
- the heartbeat runs while unconfirmed and is never blocked by the poller;
- readiness is sent only after a constant-time equality in this process, immediately and then at
  the observation interval; no readiness after a mismatch, a rejoin or in a replacement process;
- the candidate file is deleted on both outcomes and the nonce never reaches stderr or a file
  written by wake;
- the CR-3 timing order and the single fallback diagnostic; heartbeat never disabled;
- every bus request and local-state write goes through `cli.Client` / `cli.Local`; no bearer
  handling, attempt files or bearer-store writes in wake;
- exit codes: 0 on EOF, 2 on refused join, failed recovery or `not_member`; transport outcomes do
  not exit;
- hints only for `pending` deliveries, once per process, with the `heartbeat_seconds` back-off;
  paging with `after` while `more`;
- changed files are the owned files plus the recorded `stub_wp14.go` deletion; `api.go` and
  `helpers_test.go` untouched; imports within `wake -> cli, launcher, contract`;
- wake size under 1,710 lines.
