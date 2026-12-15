# Research: agent-bus docs phase 1

**Pinned commit**: `267fc8d9` (`main`, 2026-12-15). Every citation below is a repository path, with lines, at that commit. The mission branch adds only `kitty-specs/` files, so the code is identical.

**Method.** Three read-only code surveys (architecture and deployment, the model, collaboration), run on 2026-12-15. Each claim was cited to `file:line`. The planner then rechecked by hand the claims the brief states as known facts. This file is the **claim inventory**: the documents may state only what is listed here, or what a work package adds to it with its own citation. Reviewers check each document against this inventory and the code.

## Decisions

### D1. Describe the code at the pin, not the design
- **Decision:** Every document describes `main` at `267fc8d9`, names the package or command each claim comes from, and records the pin in its footer. Where `docs/design/target-design.md` says otherwise, the document states the difference and links to it (FR-010, FR-011).
- **Rationale:** the brief's rule, and charter principle P6 (honest results).
- **Alternatives considered:** describing the design (rejected: it is partly unbuilt, and the target design says it is superseded by fix-forward work); citing `file:line` in the documents (rejected: it churns with every commit. File and line citations stay here, and the documents cite packages and commands).

### D2. Two of the brief's "known facts", restated as built (lead ruling, 2026-12-15)
- **Version mismatch.** Releases are not compared. There is no client/server version handshake, and `controller status` reports `server.version` without comparing it (`internal/status/controller.go:82`, `internal/cli/client.go:376`). What is checked:
  - The server refuses a versioned request body (a write) whose `schema_version` is not 1 with `version_unsupported` (`internal/contract/shape.go:91-104`, `internal/contract/codes.go:11`). Reads take query parameters and carry no version (`internal/messaging/read.go:12`, `internal/messaging/program_read.go:12`). *Corrected after the post-plan review, F01.*
  - The client validates every reply envelope, which must carry `schema_version` 1, and reports an invalid one as `response_invalid` (`internal/cli/client.go:177,249-252`).
  - A server refuses a store whose format differs from the binary's with `migration_required` (`internal/storage/store.go:126-128`, `internal/storage/format.go:21`).
- **Wording to use:** "Client and server are one binary. The server refuses a write whose body isn't `schema_version` 1 (`version_unsupported`); the client rejects a reply envelope that isn't (`response_invalid`); and a server refuses a store in a different format (`migration_required`). Releases aren't compared, so a client from another release that speaks schema 1 is accepted." This is a difference from `target-design.md:166-168`, listed under FR-011. The lead filed the release-compare gap as public issue 214 (2026-12-15); cite it as a relative link.
- **Store writer.** While it runs, only the server writes the store: `storage.Open` takes an exclusive, non-waiting lock on `store.lock`, and a second opener is refused as `busy` (`internal/storage/store.go:94`, `internal/storage/lock.go:14-48`). Inside the process, each owner's handle is handed out once (`internal/storage/store.go:162-171`). Offline maintenance also writes it, each time with the server stopped and the bus-root lock held:
  - `install apply` migrates it after the pointer swap, and `install rollback` can restore it (`internal/install/apply.go:310-319`, `internal/install/rollback.go:147-200`);
  - `controller migrate` upgrades it (`internal/api/migrate.go:14-19`);
  - `controller restore` builds and resets a replacement database (`internal/install/restore.go:143-205,336`);
  - `controller compact` rewrites it (`internal/install/compact.go`). *Widened after the post-plan review, F04.*
- **Wording to use:** "Only the running server writes the store. Offline maintenance (install apply and rollback, and controller migrate, restore and compact) writes it only while the server is stopped, under the same lock." This is a refinement of the lead-approved wording, made after the post-plan review.

### D3. Governance sources as built (diagram D)
- **Decision:** Draw one compiled source, the Spec Kitty charter export, and program directives as a second input. Draw "role pack" as content carried inside the export's role instructions.
- **Rationale:** the only `governance.Source` is `SpecKittyExport` (`internal/governance/api.go:94-128`, `source.go:40-76`). Export versions 1 and 2 are accepted; version 2 adds `exceptions[]` and `programs[]` (`internal/governance/shapes.go:44-49,122-145`). Program directives are served from `program configure` records (`internal/governance/inspect.go:66-78`). "Role pack", "delegated authority" and "project notes" do not appear in the code.

### D4. Wake as built (diagrams B and C)
- **Decision:** There is no "wake hint" record. Every committed write calls `Notifier.Broadcast()` (`internal/api/observe.go:25-29`), and so do manager deadline sweeps (`internal/manager/sweeper.go:101`). Held long polls wake and re-read (`internal/api/longpoll.go:29-65`). Diagram B says "long poll returns".

### D5. Privacy and links
- **Decision:**
  - Links to public issues are relative (`../../issues/N` from the root, `../../../issues/N` from `docs/`).
  - The owner's handle is never written.
  - Code is cited by repository path.
  - The README's two existing owner-handle references, at lines 102 and 116 (the only pattern hits in any file this mission touches), become relative links.
- **Rationale:** the lead's ruling of 2026-12-15 on the hygiene gate; NFR-001, NFR-002.
- **Verification:** the rendered links are checked on the pushed branch before the PR is opened.

### D6. Diagrams
- **Decision:** 12 hand-written SVG files, starting from the four samples on the approved plan page.
  - Captions are corrected to the code (D2, D4).
  - `font-family` keeps `Instrument Sans` with a `sans-serif` fallback. An SVG shown through an image tag loads no web fonts, so GitHub renders the fallback.
  - The dark panel is a full-size `<rect>`, so both themes look the same (NFR-005).

### D7. README structure
- **Decision:** A new front door goes on top: what it is, status, reading order and the system-at-a-glance diagram. The existing build line, hygiene paragraph, Work section and Windows section stay below it, unchanged apart from the D5 link fix (FR-001).

## Claim inventory

### Architecture and deployment (`docs/architecture.md`, `docs/deployment.md`)

| # | Claim | Source |
|---|---|---|
| A1 | `agent-bus` is one binary. `attach` runs the wake channel (`wake.Main`), `launch-child` runs the seat child, and every other command goes through the CLI dispatcher | `cmd/agent-bus/main.go:22-30`, `cmd/agent-bus/dispatch.go:20-31,72-84` |
| A2 | CLI operations either run locally (no HTTP method) or are HTTPS calls to the server | `internal/cli/render.go:27-58` |
| A3 | The server is `agent-bus controller run --root <bus root>`, calling `api.Run`. The OS service unit runs exactly that command, from `<install>/current/agent-bus` | `internal/cli/render.go:221-224`, `internal/service/manager.go:57`, `internal/install/controller_service.go:150` |
| A4 | The wake channel is an MCP server on stdio (JSON-RPC 2.0) that the provider launches for one conversation. It advertises `experimental.claude/channel` and pushes `notifications/claude/channel` | `internal/wake/mcp.go:18,52-67,150-155`, `internal/launcher/api.go:7` |
| A5 | The manager has no command of its own. It is a sweeper goroutine inside `controller run`, ticking every 250 ms | `internal/api/run.go:118-127,266-287`, `internal/manager/sweeper.go:22` |
| A6 | Top-level command groups: attach, launch, hosted, controller, install, identity, governance, project, program, session, enroll, message, work, wake, seat | `internal/cli/commands.go:135-265`, `internal/cli/slice2.go:3-12`, `internal/cli/seat.go:19-26` |
| A7 | Store engine: embedded bbolt. Each bus root holds `store.db` and `store.lock` | `go.mod:8`, `internal/storage/bolt.go:11-30`, `internal/storage/store.go:15`, `internal/platform/lock_timeout.go:11` |
| A8 | Single writer as in D2 | D2 |
| A9 | Record families, each with one owner: storage (meta, migrations, retry_keys); identity (credentials, credential_by_hash, registration_keys, lockouts); governance (projects, roles, policies, policy_current, approvals, programs); membership (agents, join_intents, acknowledgements, seats, sessions, session_by_conversation, deadlines); messaging (messages, message_ids, deliveries, inbox, cursors, obligations, deadlines, capacity); manager (alerts); status (observations, counters). Roster owns none | `internal/storage/families.go:99`, `internal/identity/shapes.go:48-58`, `internal/governance/shapes.go:184-190`, `internal/membership/shapes.go:104-135`, `internal/messaging/messages.go:151-157`, `internal/messaging/api.go:82`, `internal/manager/alerts.go:14,29`, `internal/status/observations.go:18,109-110`, `internal/roster/roster.go:39` |
| A10 | Packages: api (HTTPS server, routing, auth pipeline), cli (grammar, client, transport, attempt and bearer stores), contract (envelope, refusal codes, strict decoder), core (shared types), governance, hostedtransport (linux/darwin), hygiene, identity, install, launcher, manager, membership, messaging, platform (atomic writes, locks, owner-only files, pointers, paths), roster (eligibility projection), schemacheck (test and gate only), service (launchd, systemd, Task Scheduler), status, storage, wake. buildgate, contracttest and e2e are tests and gates | survey §2; each package's `api.go` |
| A11 | Version handling as in D2 | D2 |
| A12 | Manager writes only its `alerts` family and publishes alert messages through messaging. Its sweeper drives the other owners' deadline rules through their own `Apply`: membership (session_lease, retirement, intent_deadline) and messaging (not_begun, inactive, handover_uncertain) | `internal/manager/alerts.go:106-111`, `internal/manager/publish.go:75-88`, `internal/manager/sweeper.go:105-160`, `internal/membership/rules.go:28-53`, `internal/messaging/stall.go:147-181` |
| A13 | Status: `GET /` is `controller.status` rendered as one HTML page ("Controller status"). It needs an operator bearer. `health.live` and `health.ready` need none | `internal/api/server.go:28,96-101`, `internal/status/page.go:10-60`, `internal/status/status_op.go:26`, `internal/api/health.go:13-17` |
| A14 | Install root `<home>/.local/state/agent-bus/install` (or `$XDG_STATE_HOME/agent-bus/install`) holds `releases/<id>/`, a `current` pointer (a symlink swapped by rename on unix, a junction on Windows), `journal/`, `install-pointer.json` | `internal/install/plan.go:191-198`, `internal/install/apply.go:20,365`, `internal/platform/pointer_unix.go:35-40`, `internal/platform/pointer_windows.go:29-57`, `internal/install/records.go:14,80-81` |
| A15 | Update: `install plan` gives a digest, then `install apply --approve <digest>` stages and verifies the release and swaps the `current` pointer. It then migrates the store if the new release needs it, under the bus-root lock, and rolls back if the migrated store is unhealthy. Each step is journalled, so an interrupted apply resumes. `install rollback` swaps back to the previous release and may restore the store. *Order corrected after the post-plan review, F02* | `internal/install/apply.go:306-325,349-420,470-480`, `internal/install/rollback.go:147-200,353-357`, `internal/install/source.go:74-84` |
| A16 | Machine files: client config `client.json` and the credential store `bearers.json` under `<home>/.config/agent-bus/`; attempt records under `<state>/agent-bus/attempts/` | `internal/platform/client_paths.go:9-32`, `internal/cli/api.go:34-46`, `internal/cli/bearers.go:13-40,79`, `internal/cli/attempts.go:17-30,82` |
| A17 | Bus root also holds `endpoint.json`, `trust-root.crt`, the TLS server certificate and key, and the operator credential file | `internal/install/controller.go:67-73` |
| A18 | `launch print` prints the provider command for a new or resumed conversation and nothing else. `seat start` (operator) launches a seat: `launch-child` starts a detached terminal session. No server-side process starts sessions | `internal/install/launchprint.go:23-104`, `internal/cli/seat.go:24`, `internal/launcher/child.go:90-99`, `internal/launcher/backend.go:96-125` |
| A19 | Hosted seats (`backend: hosted`, linux/darwin) run in a supported local coding-agent host reached over local HTTP. They are switched on per suite with `controller configure --hosted-backend` | `internal/membership/shapes.go:122`, `internal/hostedtransport/`, `internal/cli/commands.go:138` |
| A20 | Transport: HTTPS only, TLS 1.2 minimum, a private CA made by `controller configure`, and the client pins the trust root. Bearer in `Authorization`, retry key in `Idempotency-Key` | `internal/api/run.go:271`, `internal/api/server.go:37-41`, `internal/install/certs.go:16-40`, `internal/cli/transport.go:51-106` |
| A21 | Seams as Go interfaces: `launcher.Backend` (Terminal), `launcher.Provider` (Claude Code only; others `unsupported`), `governance.Source` (SpecKittyExport), `api.Authenticator` (identity.Issuer), `storage.Engine`, `service.Manager`, manager `Publisher`/`RuleSource`/`Leads` | `internal/launcher/api.go:10-29`, `internal/launcher/provider.go:5-10`, `internal/governance/api.go:94-128`, `internal/api/api.go:16-22`, `internal/storage/api.go:113-117`, `internal/service/manager.go:30`, `internal/manager/api.go:18-58` |
| A22 | Platforms: systemd on linux, launchd on darwin, Task Scheduler on windows. Terminal seats, launch-child and hosted seats are linux/darwin only | `internal/service/manager.go:43-52`, `internal/launcher/backend.go:48`, `internal/install/hosted_feature.go:62` |
| A23 | A control suite is one store per controller root, stamped with a hat and a bus origin. Credentials are scoped to origin and hat | `internal/install/controller.go:67-68,232`, `internal/identity/credentials.go:11-14` |

### The model (`docs/concepts.md`)

| # | Claim | Source |
|---|---|---|
| M1 | Agent record: machine, provider (`claude_code` or `codex`), model, declared capabilities (at most 16), and a base credential | `internal/membership/shapes.go:104-106`, `internal/core/types.go:47-54`, `internal/identity/shapes.go:25-28` |
| M2 | Session record: agent, conversation reference, project, role, state, presence, lease and retire deadlines, incarnation, seat, wake preferences. It points to the agent for machine, provider and capabilities | `internal/membership/shapes.go:128-133`, `internal/membership/presence.go:171-181` |
| M3 | A conversation has at most one live session at a time. A join refuses `state_conflict` while one is live | `internal/membership/sessions.go:152`, `internal/membership/join.go:288-289` |
| M4 | Projects and roles come from governance. A role has a limit, capacity, needs-approval flag, instructions and grants. `lead` is special; `worker` is the default in `enroll advance` | `internal/governance/shapes.go:41-43,184-185`, `internal/governance/lead.go:20`, `internal/cli/enroll.go:363-365` |
| M5 | A program groups projects, with directives, a digest and an optional per-project role filter | `internal/governance/shapes.go:190-192`, `internal/governance/programs.go:24-72`, `internal/governance/admission/admission.go:14-24` |
| M6 | Enrolment boundaries in order: project or role, workspace (operator), approval (operator, only if the role needs approval), acknowledgement, channel, ready. `restart` follows a cancelled, expired or superseded intent | `internal/cli/enroll.go:178-326`, `internal/membership/join.go:589-622`, `internal/membership/intents.go:131-221` |
| M7 | Session states: idle and working (live), gone, left, retired. There is no joining state; joining is the intent flow | `internal/membership/shapes.go:130`, `internal/membership/sessions.go:17-18,249` |
| M8 | Lease: refresh and successful reads renew it. On expiry the session becomes gone, its leased claims stall and its pending work is flagged `assignee_gone`. At the retire deadline it becomes retired | `internal/membership/renew.go:20-66`, `internal/membership/expiry.go:49-104` |
| M9 | Rejoin: only while gone and before the retire deadline. State goes back to idle, incarnation increments, the credential is rotated, and instructions are shown again if the digest changed | `internal/membership/join.go:46-55,197-201,522-560` |
| M10 | Server restart keeps everything (the store is durable). Startup catches up deadlines, raises every live lease to at least now plus a lease, and republishes open alerts | `internal/api/run.go:245-248`, `internal/membership/floor.go:11-37` |
| M11 | Governance: `governance plan` compiles, `governance publish` needs the approved digest and expected revision. Digests are SHA-256 over canonical JSON. The effective digest is per role and folds in live exceptions | `internal/governance/publish.go:63-142`, `internal/governance/digest.go:41-47`, `internal/governance/exceptions.go:32-73` |
| M12 | Sessions inspect and acknowledge the exact current digest. Publish marks older acknowledgements stale and sends one `instruction_changed` per new digest to live sessions | `internal/governance/inspect.go:33-83`, `internal/membership/standing.go:96-215`, `internal/messaging/instruction.go:13-38` |
| M13 | Without current standing, sends, replies, assign, begin, defer, finish and program access are refused with `acknowledgement_required` | `internal/messaging/gate.go:10-21` and call sites |
| M14 | Obligation states: open, completed, failed, cancelled. Delivery consumption: pending, leased, stalled, acknowledged, withdrawn | `internal/messaging/messages.go:61-62`, `internal/messaging/deliveries.go:19` |
| M15 | Only `work assign` creates an obligation, and only the current lead with the `assign` grant may assign. Self-assignment is refused; the assignee must be eligible | `internal/messaging/work.go:58-72,105,166`, `internal/governance/lead.go:19-60`, `internal/roster/eligibility.go:28-94` |
| M16 | begin: pending to leased (claim). defer (no external effect): leased to pending. finish: the holder's outcome closes the obligation. cancel: withdraws pending work, or asks cooperatively; force cancels within its guards | `internal/messaging/work.go:148-204,286-359`, `internal/messaging/defer.go:11-78`, `internal/messaging/cancel.go:12-147` |
| M16a | Recovery from stalled (after its holder's session ends): the same holder may `work begin` again, or `work finish`, with recovery evidence. Or `message reconcile --facet consumption --outcome safe_to_retry`, with evidence, returns the delivery to pending. *Added after the post-plan review, F05* | `internal/messaging/work.go:171-190,245-264`, `internal/messaging/reconcile.go:59-84` |
| M17 | Only finish and cancel write obligation state. No deadline touches it; open work never expires | `internal/messaging/work.go:341`, `internal/messaging/cancel.go:82`, `internal/messaging/stall.go:147-171`, `docs/design/state-machines.md:63,473` |
| M18 | Stall rules: not_begun (default 900 s), delivery_stalled, inactive (default 3600 s), assignee_gone, plus a handover_uncertain relay. Each alert goes to the first live lead, once per rule, delivery and episode, and is held until a lead arrives. Stall code writes no obligation state | `internal/messaging/stall.go:45-253`, `internal/messaging/inactive.go:41-138`, `internal/manager/alerts.go:56-111`, `internal/manager/publish.go:90-159` |
| M19 | Grants: send, respond, assign, roster, remove, work, observe, wake, reconcile | `internal/governance/shapes.go:40`, `internal/api/pipeline.go:327-331` |

### Collaboration (`docs/collaboration.md`)

| # | Claim | Source |
|---|---|---|
| C1 | Stored kinds: request, question, progress, blocker, reply, note, proposal, decision, alert, instruction_changed | `internal/messaging/messages.go:35` |
| C2 | `message send` kinds: project scope question, progress, blocker; program scope question, blocker, note, proposal, decision. `blocked` becomes `blocker`; in program scope `progress` becomes `note`. `request` points to `work assign`, `reply` and `response` point to `message reply` | `internal/messaging/messages.go:65-68,302-308,329-389` |
| C3 | Only `work assign` makes a request, only `work finish` (or `message reply` to a non-request) makes a reply, and only the manager sends alerts | `internal/messaging/work.go:58-67`, `internal/messaging/messages.go:250-275` |
| C4 | `message reply` to a request is refused `reply_target_invalid` with the command `work finish` | `internal/messaging/messages.go:524-528` |
| C5 | finish guards: open obligation, the caller holds the claim, leased (or stalled with evidence), `cancelled` only if cancellation was requested. It publishes a reply with the outcome and marks the delivery acknowledged. Acknowledging a request with `message ack` is refused with `work begin` | `internal/messaging/work.go:245-371`, `internal/messaging/ack.go:47-48` |
| C6 | Project addresses: `s-<id>` or `role:<role>`, at most 32. Program addresses: `<project>:lead` or `<project>:worker`; omit `--to` to reach every eligible member. `role:operator` is refused: the bus has no verified route to a human | `internal/messaging/messages.go:32-113,391-488` |
| C7 | `relates_to` (project only, question/progress/blocker) goes to the other party of a request. From the assignee, that is the requester if it is still a live session in the project; otherwise the current lead in the request's recorded role. If there is none, the send is refused `role_vacant`. An explicit `--to` must equal that party. The assignee's progress on leased work resets inactivity. *Succession added after the post-plan review, F06* | `internal/messaging/related.go:13-93` |
| C8 | One delivery per recipient, at least once. Writes carry `Idempotency-Key` and replay a saved result. The client keeps attempt records and reports `outcome_unknown` with an `--attempt` recovery step | `internal/messaging/deliveries.go:64-86`, `internal/api/retry.go:14-31`, `internal/cli/attempts.go:58-64,482` |
| C9 | Wake path as in D4. The wake channel long-polls `message read` (30 s) and pushes one generic notice for project deliveries, and the message text for program deliveries with a `decision_id` | `internal/wake/poller.go:60-185`, `internal/wake/notify.go:26-66` |
| C10 | Channel confirmation: the channel pushes a "Confirm this wake channel" prompt with a nonce; a second `attach` with that nonce confirms it and readiness starts | `internal/wake/confirm.go:19-83`, `internal/wake/attach.go:53-59`, `internal/wake/supervisor.go:660-676`, `internal/wake/timers.go:138` |
| C11 | A wake never changes work: the supervisor only reads, refreshes, reports observations and moves the handover facet | `internal/wake/timers.go:104,170`, `internal/wake/handover.go:16-48` |
| C12 | Wake preferences: `wake` on/off, group progress on/off, conduct. For project deliveries, direct messages wake for every kind, and group messages for blocker, question, request (plus progress if set). Program deliveries ignore the kind filters and are presented whenever wake is on, with the message text. *Scope corrected after the post-plan review, F03* | `internal/membership/wake.go:42-67`, `internal/wake/notify.go:22-56,72-91`, `internal/wake/poller.go:84-88` |
| C13 | MCP tools: 21, among them `reply_to_bus` for program decisions. `message_send` has no `relates_to` or program option; there is no MCP program read or work defer | `internal/wake/tools.go:339-376,520-545` |
| C14 | Envelope: schema_version, operation, status, code, message, data, next_step, warnings, exclusions, optional scope. Exit 0 ok, 2 refused, 3 uncertain. Refusal catalogue in `docs/design/slice-1-contracts/catalogue.json` | `internal/contract/envelope.go:17-31`, `internal/contract/catalogue.go:9-53` |
| C15 | Routes are `/v1/<noun>/<verb>` | `internal/api/routes.go:12-28` |
| C16 | `program read` returns every message in the program's history, with a cursor and a long-poll wait; access needs admission, current project standing and a program acknowledgement | `internal/messaging/program_read.go:39-80`, `internal/messaging/program_access.go:42-101` |

### Differences from `docs/design/target-design.md` (FR-011)

| # | Target design says | Code at the pin | Sources |
|---|---|---|---|
| T1 | A version mismatch is refused, because client and server ship together | Releases are not compared (D2) | `target-design.md:166-168`; D2 |
| T2 | The manager never changes another component's records | Its sweeper drives other owners' deadline rules through their own code | `target-design.md:426-428`; A12 |
| T3 | Hosted seats and Codex are unimplemented | A hosted backend exists, with a per-suite switch. Codex hosted launch is closed in shipped builds | `target-design.md:621-642`; A19, `internal/core/hosted_launch*.go` |
| T4 | Slice 1 runs on Linux under its user service manager | launchd, systemd and Task Scheduler adapters | `target-design.md:621-623`; A22 |
| T5 | Commands including `start`, `review run`, `endpoint move`, `capacity request`, `cutover`, `evidence`, `identity configure` | Not in the command table. Seats launch with `seat start` | `target-design.md:309,485,507,850-866`; A6 |
| T6 | Status pages a browser renders | One HTML page at `/`, operator bearer required | `target-design.md:132,441-442`; A13 |
| T7 | `response` is accepted as a synonym of reply | `response` is refused. (Program `progress` becoming `note` matches the design, `target-design.md:760`; corrected after the WP01 review, R4.) | `target-design.md:732-762`; C2 |
| T8 | The document is marked superseded by fix-forward work | Noted once, in the architecture document | `target-design.md:43` |

## Roadmap sources (`docs/roadmap.md`)

- **Done:** slices 1 to 6 and the cutover from the Python bus (`docs/design/slice-plan.md`, merged PRs).
- **Next:**
  - full stall detection: issue 114;
  - promises and waits: no public issue yet;
  - the Desired Outcomes RFC: not public yet;
  - the Decisions RFC: not public yet.
- **Later:**
  - hosted suites for colleagues: issue 204;
  - Codex parity: issue 200;
  - capability-aware assignment: issue 202;
  - the resource pool: no public issue.
- **Related:** issue 191 (the docs should say a work request is answered by `work finish`) is covered by `docs/collaboration.md`. Cited only as related.

## Open items

- Resolved 2026-12-15: the lead filed the release-compare gap (T1) as public issue 214. Cite it as a relative link in `docs/architecture.md` (under the T1 difference) and in `docs/roadmap.md`.
