# Research: Estate cutover (estate-cutover-01M9ND6C)

Plan-phase design research by a Claude Opus 5.5 planner working read-only.
- **Drafted:** 2026-12-12 against this repository at `main` `90ecc09a` (the mission base), with the
  spec at `b6d72a88`.
- **Revision 2 (2026-12-12):** folds in the lead's rulings on Q1 to Q3, the size-cap deviation and
  the observer blockers, the tranche split, and the independent Codex post-plan review (verdict:
  return for revision; 2 blockers and 5 majors). Each Codex finding was checked against the code
  it cites. Dispositions are at the end of this file.

Every `file:line` is in this repository unless it says "private operations repository". Risks are
ranked likely, plausible or rare (lean-delivery@1).

## Grounding facts that drive the design

- **Three role-admission copies.**
  - The copies: `ProgramView.admits` in `internal/governance/programs.go:13`,
    `ProgramView.admits` in `internal/membership/standing.go:33` and `ProgramPolicy.admits` in
    `internal/messaging/program_access.go:31` are the same eight lines.
  - Call sites:
    - `governance/inspect.go:73`;
    - `governance/programs.go:92` (the stale notice);
    - `membership/standing.go:175,258` (acknowledge, status);
    - `messaging/program_access.go:62,94` (eligibility, access);
    - `messaging/messages.go:382` (role expansion).
  - The API wiring converts the governance view into the other two types
    (`internal/api/wire.go:199-216`).
- **Server components may not import each other.** `serverEdges` allows only `core`, `storage`,
  `contract`, `platform` and `api/op` (`internal/buildgate/gates_test.go:216-221`). Governance's
  in-package tests already import membership (`governance/programs_test.go:14`). So membership
  importing governance would create a test import cycle.
- **A structural guard exists.** `TestLeadGuard` (`internal/buildgate/lead_guard_test.go:17`)
  walks the production sources with `go/ast` and fails on a copied decision.
- **The wake poller never sets a page size.**
  - `readInbox` sends only `wait_seconds` and `after` (`internal/wake/poller.go:119-170`), so the
    server default of 50 applies (`internal/messaging/read.go:14,34`).
  - Any code other than OK ends the pass. `poll` logs it once per episode
    (`internal/wake/supervisor.go:783`) and retries after a heartbeat with the same query
    (`poller.go:104-115`).
  - The existing paging test fails on any explicit `limit` (`internal/wake/poller_test.go:378-382`).
- **One message is far below the CLI response cap.**
  - The cap is 4 MiB (`internal/cli/transport.go:18,169-176`).
  - Request bodies are capped at 256 KiB (`internal/api/intake.go:14`), and message text at 65,536
    characters.
  - So one inbox item is at most about 390 KiB, even if every character is escaped.
- **A held read reruns the whole snapshot.**
  - `execute` re-runs `snapshot` after each notifier wake and at expiry
    (`internal/api/longpoll.go:29-66`).
  - `programRead` scans from `after + 1` each time (`internal/messaging/program_read.go:29-83`).
  - The named deadline test uses a synthetic empty operation with no writes
    (`internal/api/longpoll_test.go:196`).
- **Pipeline order.** Authentication and lockout come first (`internal/api/pipeline.go:98-101`),
  then request decoding (`:102-110`), then replay, then `checkGrant` (`:364`), then the handler.
- **Session listings need no grant.** `governance.status` returns every project session's standing
  (`internal/governance/inspect.go:103-113`). `session.status` lists the project's sessions
  (`internal/membership/sessions.go:310-331`). Revision 1 wrongly said `session.*` returns only the
  caller's own data.
- **Program refusals differ.** An unknown program gives `not_found` and a filtered one gives
  `not_member` (`internal/messaging/program_access.go:82-95`, `internal/membership/standing.go:164-178`).
  Acknowledging a program needs no grant.
- **Policy exceptions.** An exception's rule names a grant and allows or denies it per project,
  role or base (`internal/governance/shapes.go:44-45`, `internal/governance/exceptions.go:30-45`).
  Both export schema versions use the same role shape (`shapes.go:43,122-126`).
- **`message.send` limits.** The `send` grant reaches any eligible recipient, with any
  `send`-allowed kind (`internal/messaging/messages.go:304,433`).
- **Role digests are per role** (`internal/governance/digest.go:10-26`). A change to one role's
  entry makes only that role's holders re-acknowledge.
- **The principal carries its grants and agent** (`internal/api/op/op.go:21-28`).
- **Reads do not renew the lease** (`readPolicy`, `internal/messaging/messages.go:156`).
- **Messages carry the sender session and a creation time** (`internal/messaging/api.go:99-114`,
  `internal/storage/records.go:73`).
  - Project messages, directed or broadcast, are stored with `conversation` equal to the project.
    `obligations.go:85` relies on this.
  - Program messages use `program:<id>`.
  - There is no sender index and no reverse scan.
- **Local CLI dispatch keeps only the first value of each option** (`internal/cli/render.go:38-40`).
- **No skill installer exists.**
  - The target design names the agent skill as an install-owned asset
    (`docs/design/target-design.md:494-503`).
  - Install handlers are registered in `internal/install/handlers.go:16`.
  - `TestProgramMessagingDocCommandsParse` (`internal/cli/program_messaging_doc_test.go:11`)
    already grammar-checks the examples in a document.
- **The superseded-note gate** `TestFR016` (`internal/contracttest/gates/fr016_test.go`) covers
  "reverse export" in two docs. It does not cover "importer" or `target-design.md`.
- **The agent-bus#176 statements and their vectors.**
  - The retry paragraph says sets never hold duplicates
    (`docs/design/slice-1-contracts/surfaces.md:283-292`).
  - The program-delivery reconcile row promises `not_found` to every caller, but the grant check
    comes first (`surfaces.md:1190`).
  - `msg-program-replay` retries in the same order with distinct selectors.
  - `msg-program-isolation` reconciles only as a granted lead.
- **Freeze rows.** The last row on `main` is D87. `TestFreezeRows -update-freeze-rows` pins the
  rows, and the slice-5 schemas are slice-4b pinned.
- **Size headroom (non-test Go lines on `main`).**

  | Component | Lines | Cap |
  |---|---|---|
  | governance | 1,358 | 1,396 |
  | membership | 5,316 | 5,318 |
  | messaging | 2,875 | 2,943 |
  | api | 2,122 | 2,134 |
  | cli plus `cmd/agent-bus` | 7,714 | 7,714 |
  | wake | 2,370 | 2,404 |
  | install | 8,423 | 8,469 |

  The `contract` budget, which includes `internal/core`, is exact.
- **The Python watchdog reads the store** and nudges with a `question` from its own identity. The
  **autostart launcher** calls Python commands and depends on the Python controller unit. Both are
  in the private operations repository.

## Decisions

### R-1 FR-007: one admission predicate in a governance-owned leaf package (tranche 1)

- **Decision:** add `internal/governance/admission` with
  `Admits(projects []string, filter []Entry, project, role string) bool` and `Entry`.
  - The existing filter types become aliases, so `wire.go` compiles unchanged.
  - Add `internal/governance/admission` to `serverEdges`. It is one hunk, separate from the budget
    lines.
  - **The Q1 observer condition** ("the role `observer` is never admitted") is one line in this
    predicate. It is owned by the tranche-2 binding work package, which depends on this one,
    because the reserved role only exists with FR-005.
- **Rationale:** one predicate owned by governance, without the test import cycle.
- **Alternatives:**
  - `internal/core`: it is in the exact budget and does not own role policy;
  - importing governance from membership: a test import cycle;
  - a cross-check of three copies: the drift remains.
- **Owning checks:**
  - an admission table test over the filter shapes;
  - `TestRoleAdmissionGuard`, which fails on any production `admits` method or any
    `slices.Contains` over `.Roles` outside the package. **Positive control:** it reports the three
    copies on `main`.
  - The `msg-program-*` vectors are the regression.

### R-2 FR-008: reduce the page at the same cursor (tranche 1)

- **Decision:** `readInbox` sends an explicit `limit`.
  - On `response_too_large` it halves the limit (50, 25, 12, 6, 3, 1) and retries at the same
    `after` in the same pass.
  - It keeps the candidates collected from earlier pages.
  - The reduced limit stays for the binding until the attach process restarts.
- **Owning check:** one `poller_test.go` case. The fake client serves page 1 normally (cursor 7,
  one delivery). It refuses page 2 at any limit above 3; that page holds a large delivery. It then
  has a later normal delivery.
  - **Asserts:** the retry keeps `after=7`; the page-1 candidate is still notified; every delivery
    is woken exactly once, in the pass of the first refusal.
  - **Positive control:** on `main` the case stalls after page 1.
  - `TestPagingWithAfter` changes its assertion to expect `limit=50`.
- **CLI readers:** the skill teaches the same recovery: the same `--after` with a halved
  `--limit`.

### R-3 One delivery over the limit at page size 1 (lead ruling Q2, accepted)

This cannot happen under today's caps. If it ever does, the poller logs `response_too_large` once
per episode and retries at limit 1 every heartbeat. It never skips. This is a known limitation,
with no test.

### R-4 The NFR-005 bound

Keep 2 poll cycles. The design wakes the next delivery in the same cycle as the first refusal, and
the test asserts that.

### R-5 FR-009: a private scan position per held request (tranche 1)

- **Decision:** add `op.Call.Held *op.HeldScan{Position, Examined}`.
  - `execute` allocates one per held request and shares it across that request's snapshots.
  - `programRead` checks access and eligibility first, then scans from `max(after, Position)+1`.
  - On an empty page it records the last examined key. The public cursor is unchanged.
- **Owning checks:**
  1. **`program_read_test.go` (messaging):** an empty snapshot, then 100 unrelated messages, then a
     second snapshot with `Examined == 100`. Revoking access then gives a refusal with no items.
     **Positive control:** this does not compile on `main`.
  2. **`TestHeldProgramReadUnrelatedCommits` (`internal/api`, Codex finding 5):** a real held
     `program.read` through the long poll, with 100 unrelated project commits and repeated empty
     snapshots. It returns within wait + 1 s on the test clock (NFR-004), with an empty page and an
     unchanged cursor. It reuses the wiring of `TestLongPollUnrelatedTrafficAndLeaseExpiry`.
  3. **One `longpoll_test.go` row:** snapshots of one request share the state, and a second request
     gets a new one.

### R-6 FR-005: restricted observation (tranche 2; contract in `contracts/message-activity.md`)

**Revision 2 replaces revision 1's role-wide `observes` design.** Codex finding 2 and the lead's
ruling apply.

- **Binding (the plan-owned grant shape).** A reserved project role `observer` carries one member,
  `observer: {agent, owners: [session ids]}`. Governance validates the exact shape:
  - grants exactly `observe-activity` and `send`;
  - `limit: 1` and `needs_approval: true`;
  - schema version 2 only;
  - no exception may name `observe-activity` or target `role:observer`.

  Observation and nudges also need `Principal.AgentID == observer.agent`.
  - **Identity:** the agent.
  - **Project:** the policy it lives in.
  - **Owners:** the named sessions.
  - **Rebind and revoke** are a publish that replaces `owners`. Only the observer role's digest
    changes.
- **Why named owners in governance after all.** Revision 1 rejected session ids in governance to
  avoid a publish on every rebind. The lead's ruling makes the rebind an explicit operator act, and
  a publish is exactly that. Per-role digests keep it from disturbing anyone else. The cutover
  store is fresh, so reserving the name `observer` breaks no existing role.
- **Alternatives:**
  - a new operator command and store family for bindings: more surface, schemas, a store family and
    vectors, for the same property;
  - a role-wide `observes`: past and same-role holders stay observable;
  - a grant only;
  - the operator bearer;
  - store reads.
- **Allowlist (finding 1).** A pipeline check runs after decoding and before the grant check. An
  observer principal may call only:
  - `message.activity`;
  - `message.send` (the nudge rule);
  - project-scope `governance.inspect` and `governance.acknowledge`;
  - `session.refresh`, `session.leave`, `session.join` and `identity.renew`.

  Everything else, including any `program:` scope, gets `forbidden` with null data. That closes the
  listing operations and gives one envelope for known and unknown programs.
- **Program exclusion (Q1):** the server rule in the single predicate (R-1). The runbook's
  `role_filter` is defence in depth only.
- **Nudge rule (finding 2):** kind `question`, exactly one `to` from `owners`, no program.
- **Activity (Q3):** every message the owner sent within the project, directed or broadcast,
  including replies and work messages. That is every record with `conversation` equal to the
  project. Program messages do not count.
- **Check order (finding 3):** authentication and lockout; decode (`request_invalid`); allowlist;
  grant (for sessions that are not observers); standing; then binding and owner.
  - The binding and owner step returns **one byte-identical** `forbidden`, null envelope for:
    unknown owners, foreign owners, unapproved owners and agents that are not bound.
  - The `project` query member is removed, so no `not_member` path remains.
- **Exports and digests (finding 3):**
  - the binding is accepted in schema version 2 only;
  - the format-3 store overrides only;
  - a digest test pins legacy v1 and v2 export digests;
  - the existing store reopen vectors run on the format-2 secondary binary.
- **Least privilege.**
  - **Who:** one bound agent in one role.
  - **Where:** its own project.
  - **Whom:** named sessions.
  - **What:** a time, a kind, a match flag and a match time.
  - **Operations:** an explicit allowlist.
  - **Writes:** one kind to the named owners.
  - **Residual risk:** repeated prefix probing can infer the subjects (never the bodies) of a named
    owner's project messages. The spec allows subjects as metadata. This is a known limitation.

### R-7 FR-001: skill sources, split and check (tranche 1)

- **Decision:** the sources are `internal/install/skills/agent-bus/{shared,claude,codex}.md`,
  embedded in the binary.
  - Rendering is: provider frontmatter, a header (hat and absolute executable), `shared.md`, then
    the provider section.
  - `docs/agents/program-messaging.md` is folded into `shared.md` and removed.
- **Check:** `TestAgentInstructionCommandsParse` grammar-checks every fenced `agent-bus ` line.
  **Positive control:** a planted `agent-bus work defer` line and an unknown flag are both
  reported.
- **Budget:** about 6,000 tokens per rendered variant.

### R-8 FR-002: `install skill` (tranche 1; contract in `contracts/install-skill.md`)

- **Decision:** one local command in the install family:
  - preview by default, `--yes` to apply;
  - `--replace <sha256>` for foreign content;
  - **(finding 4)** one structured option `--check-roots <LIST>` in path-list form
    (`filepath.SplitList`), not a repeated flag, because local dispatch keeps only the first value;
  - **(finding 4)** staged publication: stage the new tree in the backup area, move the old tree to
    the backup, move the staged tree in, and restore the old tree on failure.
- **Rationale:** a single structured option needs no change to the shared dispatch, which every
  local command uses.
- **Owning check:** `TestInstallSkill` runs through `cli.MainWithHandlers` with the install
  handlers. It covers:
  - a shadow in the second check root;
  - an injected failure of the publish rename;
  - a byte-identical second run;
  - an untouched credential file;
  - a schema-valid result.

### R-9 FR-010: wording, vectors, importer notes, fresh start (tranche 1)

- **Wording and vectors (finding 6).**
  - D88 supersedes both `surfaces.md` passages: a retry may reorder entries but must keep repeats,
    and the program-delivery reconcile returns `not_found` only to callers holding the `reconcile`
    grant.
  - `msg-program-replay` gains two steps:
    - a program send to `[B, B, C]` retried as `[C, B, B]` replays;
    - a retry as `[B, C]` gets `retry_key_reused`.
  - `msg-program-isolation` gains a reconcile by a session without the `reconcile` grant, which
    gets `forbidden`; the granted lead's step still gets `not_found`.
  - Both vectors pass on the `main` binary, because they document current behaviour. D88 records
    them as freeze deltas, and the freeze-row pin is regenerated.
- **Docs.**
  - `checkFR016` gains an `importer` pattern and `docs/design/target-design.md`.
  - A new generic `docs/design/fresh-start.md`.

### R-10 Private operations repository: two kitty-light PRs

- **PR A, autostart (FR-003, FR-004; tranche 1).**
  - It uses only commands already on `main`: `launch print [--resume]`, a Go readiness call, and
    `message send --kind blocker`.
  - The independent `alert_command` hook stays.
  - The unit depends on the Go controller unit.
  - It has no dependency on this mission's code, so it runs in parallel and merges by 12-16.
- **PR B, watchdog (FR-006; tranche 2).**
  - `message activity` and the constrained nudge send, under the bound observer agent.
  - A `session refresh` each pass, fresh state, owners rebound by publish.
  - It starts on the frozen tranche-2 contract and merges after the tranche-2 PR.
- **Point-cuts for each PR:**
  - post-plan: paula-patterns and debugger-debbie;
  - pre-merge: reviewer-renata and Codex, with a different-model Claude reviewer as the fallback.

### R-11 Tranche split (lead ruling, conditional; the condition holds)

- **The finding.** With FR-005 on the 12-17 path, the critical path does not fit with two WP02
  review rounds. Revision 2's observer work is about +170 to +260 lines across governance,
  api, messaging and cli, and it depends on the contracts and on the predicate.
  - Its earliest start is Sunday afternoon.
  - Two security review rounds end Tuesday afternoon.
  - Integration, the mission review and the post-merge review land on Wednesday.
  - The PR, the three-OS CI and the merge land on Thursday.
  - That leaves no time for the rehearsal, and the watchdog PR could not merge before 12-17.
- **The split.**
  - **Tranche 1 (12-17):** non-observer contracts, agent-bus#173 to agent-bus#176, the skill,
    `install skill`, the fix-forward docs, integration, and private PR A.
  - **Tranche 2 (before 2027-01-05):** the FR-005 contracts, the binding and allowlist, the
    activity read and nudge rule, integration, then private PR B.
- **Freeze rows.**
  - Tranche 1 writes D88 (agent-bus#176) and D89 (`install skill`).
  - Tranche 2 writes one row for observation, binding, allowlist and enums.
  - Each tranche's integration WP renumbers after `main`'s last row at its own merge.
- **Size caps.**
  - Tranche-1 integration raises install, wake, api, messaging, governance and cli by their
    measured deltas.
  - Tranche-2 integration raises governance, api, messaging, cli, storage and the exact `contract`
    budget.

## Codex post-plan review dispositions

| # | Finding | Disposition | Where |
|---|---|---|---|
| 1 | Blocker: the observer can list sessions, join unfiltered programs, and see differing program refusals | **Fixed.** Verified: `inspect.go:103-113` and `sessions.go:310-331` list sessions; `program_access.go:82-95` refusals differ. Answer: the Q1 server rule in the predicate, plus an observer allowlist in the pipeline that refuses listings and any program scope with one envelope. Denial vectors with **no** role filter | R-1, R-6; `msg-activity-allowlist` |
| 2 | Blocker: role-wide `observes` and a broad send | **Fixed.** A binding to agent, project and named owners; rebind and revoke by replacing the publish; a nudge rule of one kind to named owners. The fixture proves that a rebind drops the old owner and that a same-role unnamed owner is refused | R-6; `msg-activity-rebind`, `msg-activity-scope-refused`, `msg-activity-nudge` |
| 3 | Major: check order, envelope identity, exceptions, export versions, digests | **Fixed.** Verified that decode precedes the grant check (`pipeline.go:98-110,364`). The real order is stated; the `project` member is removed; one identical envelope for every owner refusal; exceptions may neither grant nor revoke observation; schema version 2 only; format-3 overrides; a legacy digest pin and the reopen vectors | R-6; contract "Check order" |
| 4 | Major: repeated `--check-root` is lost; replacement is unstaged | **Fixed.** Verified at `render.go:38-40`. One `--check-roots` list option; staged publication with restore; the test drives CLI dispatch with the shadow in the second root and an injected rename failure | R-8; contract |
| 5 | Major: the agent-bus#174 fixture overflows only on page 1; NFR-004 is not asserted in a real scenario | **Fixed.** Verified at `poller_test.go:378-382` and `longpoll_test.go:196`. A later-page overflow with a retained cursor and candidates; the `TestPagingWithAfter` update; a real held-program scenario with 100 commits that owns the NFR-004 deadline | R-2, R-5 |
| 6 | Major: no program-messaging vector edits for agent-bus#176 | **Fixed.** Verified against `msg-program-replay` (same-order retries) and `msg-program-isolation` (a granted reconcile only). Reorder-with-repeats replay, the changed-multiplicity refusal and the grantless reconcile `forbidden`; D88 supersedes both passages and records the deltas; pin regenerated | R-9; WP01 |
| 7 | Major: shared files, dependencies, critical path, weekdays, SC-005 | **Fixed.** Disjoint hunks are named per sanctioned edit. The binding WP depends on the predicate WP. Private PR A and the rehearsal are on the critical path. Weekdays corrected: 2026-12-12 is a Saturday. A deferral at the 12-15 checkpoint needs the SC-005 edit listed in `plan.md` and the lead's approval | plan "Work packages", "Critical path" |

## Amendment 2026-12-12 (evening): install skill deferred to the follow-on mission

Correction 2026-12-12 (evening), per the lead's ruling 19:04Z (WP06 deferred), under Kent's
decision D5 (cutover on 2026-12-13); it mirrors the spec.md and plan.md evening amendments.
**R-8** (`install skill`) and Codex post-plan disposition 4 move to the follow-on mission with
FR-002 and ED-11; they stay here as that mission's starting design, with `contracts/install-skill.md`
(kept by WP01 as contract-first work). In this mission the skill files are installed by the
plain-copy assembly in quickstart.md (evening note), which follows R-7's rendering order. R-11's
tranche-1 list no longer includes `install skill`.
