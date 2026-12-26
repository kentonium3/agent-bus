---
work_package_id: WP02
title: Read-only join choices, server and client (IC-02)
dependencies:
- WP01
requirement_refs:
- FR-004
- C-006
planning_base_branch: feat/operator-join-form
merge_target_branch: feat/operator-join-form
branch_strategy: Planning artifacts for this mission were generated on feat/operator-join-form. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/operator-join-form unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-operator-join-form-01MAQW4B
base_commit: 96a4e742cb2061fd3430223a98434f3b4d54faaa
created_at: '2026-12-26T02:48:45.122830+00:00'
subtasks:
- T008
- T009
- T010
- T011
- T012
phase: Phase 2 - Foundations
agent: claude
history:
- at: '2026-12-26T01:01:58Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: internal/membership/
create_intent:
- internal/membership/joinchoices.go
- internal/membership/joinchoices_test.go
- internal/cli/joinchoices.go
- internal/cli/joinchoices_test.go
- docs/design/slice-1-contracts/vectors/join-choices.json
execution_mode: code_change
model: claude-fable-5-2
owned_files:
- internal/membership/joinchoices.go
- internal/membership/joinchoices_test.go
- internal/membership/api.go
- internal/api/routes_test.go
- internal/cli/joinchoices.go
- internal/cli/joinchoices_test.go
- docs/design/slice-1-contracts/vectors/join-choices.json
- docs/design/slice-1-contracts/contract-tests.md
- internal/contracttest/gates/testdata/frozen-vector-ids.txt
role: implementer
tags: []
tracker_refs: []
---
# Work Package Prompt: WP02 - Read-only join choices, server and client (IC-02)

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile in the frontmatter (`implementer-ivan`, role `implementer`, agent `claude`) and follow its guidance before reading the rest of this prompt.

If no profile is specified, run `spec-kitty agent profile list` and select the best match for this work package's `authoritative_surface`.

---

> **Task-time rulings (plan.md, "Task-time rulings" T-1..T-14) govern this prompt where they differ.**

## Objective

Add the read-only server operation `join.choices` (`GET /v1/join/choices`, agent credential) and the CLI client method that `attach` will call. For every published role of every project the agent may see, it returns `{project, role, accepting, reason?}`. It writes nothing: no intent, no supersede, no waiting-pool entry (C-006). The operator's join form (WP05) is built from it.

Read first, in this order:
- `kitty-specs/operator-join-form-01MAQW4B/plan.md`: D1 (pair order), D2 (this operation), and "Round-2 folds" R2-new2 (accepting comes from the admission occupancy). The round-2 folds govern where they differ.
- `kitty-specs/operator-join-form-01MAQW4B/contracts/join-form-tool.md`, section "HTTP and CLI operation `join.choices`".
- `kitty-specs/operator-join-form-01MAQW4B/research.md` R6 (fullness is per role today).
- The schemas WP01 froze: `docs/design/slice-1-contracts/schemas/http/join.choices.{request,response}.schema.json` and `schemas/cli/join.choices.response.schema.json`, and the `join.choices` section WP01 wrote in `docs/design/slice-1-contracts/surfaces.md`. They are the contract. If they disagree with this prompt, the schemas win; tell the lead.

Requirements: FR-004 (the data side: not-accepting pairs are listed, never dropped), C-006.

## Context

- Today the only way to see choices is an unscoped `enroll advance`, which can start or supersede a join and enter waiting pools (PR-1). That is why this read exists (plan, Complexity Tracking).
- The server's join menu (`internal/membership/choices.go:42-65`, `joinMenu`) decides open or full by `occupied[scope].Holders < role.Limit`. That count leaves out seat reservations and the reduced limit of a role that owns commitments. R2-new2 rules that `join.choices` must answer as admission does: `roleOccupancy` (`internal/membership/occupancy.go:90-111`) counts holders plus live reservations (`occupancy.count()`, `:21`) against the settings limit, reduced to 1 while the role owns commitments (`RoleCommitments`, `:103-108`). A role the policy no longer has is full (limit 0).
- The server's menu stays unchanged. Do not refactor `joinMenu` onto the new code in this WP.
- WP05 consumes the client method; WP04 and WP08 do not touch this code.

## Branch Strategy

- Planning/base branch: `feat/operator-join-form`. Final merge target: `feat/operator-join-form`, then a PR into `main`.
- Execution worktrees are allocated per computed lane from `lanes.json`; do not pick a base by hand.
- Implement with: `spec-kitty agent action implement WP02 --agent <name> --mission operator-join-form-01MAQW4B`
- Work only in the lane worktree that command gives you. Never commit to the mission branch directly.

## Roles and workflow limits

- **Implementer**: Fable 5.2. **Reviewer**: a different model, assigned by the lead. A review by the implementing model does not count.
- Run no Spec Kitty command beyond the WP lifecycle (claim, `mark-status`, move to `for_review`).
- Never hand-edit `lanes.json`, `status.json` or `status.events.jsonl`. If a Spec Kitty command fails or behaves unexpectedly, stop and tell the lead the exact command and output.
- Never push to `main`, never `git stash`. Questions for Kent go to the lead.

## Owned files (exact; disjoint from every other WP)

- `internal/membership/joinchoices.go` (new), `internal/membership/joinchoices_test.go` (new)
- `internal/membership/api.go` (one line: add the op to `Service.Ops`, `api.go:135-136`)
- `internal/api/routes_test.go` (the `TestTransportTable` count and one row)
- `internal/cli/joinchoices.go` (new), `internal/cli/joinchoices_test.go` (new)
- `docs/design/slice-1-contracts/vectors/join-choices.json` (new)
- `docs/design/slice-1-contracts/contract-tests.md`
- `internal/contracttest/gates/testdata/frozen-vector-ids.txt`

WP02 owns the last two files for the mission. Sanctioned out-of-map edits by others, recorded in their hand-offs: WP04 and WP07 may amend a row of `contract-tests.md` when a vector they change names old behaviour, and WP04 may add a row to `frozen-vector-ids.txt` only if it adds a vector id.

Not yours: `internal/membership/choices.go`, `occupancy.go` (call them, do not change them), `internal/cli/commands.go` and `help.go` (WP01 added the `join.choices` row), every schema file (WP01).

## Tests this WP owns (plan.md "Test budget")

| Test or vector | Layer | Risk it guards |
|---|---|---|
| `TestJoinChoicesWritesNothing` | membership (L2) | Reading choices writes something (C-006); a full or reserved role is shown as accepting (R2-new2); a not-accepting pair is dropped (FR-004) |
| `TestTransportTable` (existing, one row and the count) | api | The route is missing or on the wrong method or bearer |
| `TestJoinChoicesClient` | cli | The client mis-decodes the pairs WP05 builds the form from |
| Vector `jc-choices-read` (in `join-choices.json`) | L3 | The wire shape drifts from the frozen schema |

One owning test per behaviour. Do not duplicate the membership assertions at the api or cli layer.

## Review posture

**Lean delivery (Kent, 2026-12-05).** Working code first; real use shows which edge cases matter. Reviews look for real design misses, not licence to engineer for rare or theoretical cases.
1. Triage every finding as likely, plausible or rare. Fix likely ones, and any that could lose or corrupt data, leak a secret or weaken security. Fold plausible ones only when cheap (wording or one test). Rare ones get one line in known limitations or one follow-up issue: no defence, no test.
2. Every test names the risk it guards. One owning test per behaviour, at one layer. Don't duplicate what upstream or project CI already covers.
3. Budget tests up front: the plan states the test layers and must-cover security cases before work starts.
4. Caps: two review rounds per checkpoint (one for test-only or tooling fixes); after the cap the lead decides fix, accept with a note, or park. Harden test tools only when they actually gave a wrong result.
5. Quote this rule verbatim in every reviewer and test-author prompt. Paraphrase is where drift starts.
6. Lean audit at each mission or slice end: cut untested or non-normal-use machinery, and record any overrun with its reason.
Project charters may tighten or relax this; say so explicitly.

**Amendments in force:**
- Tightened: Codex reviews run one effort level lower (Kent, 2026-12-01).
- Tightened: size caps in `internal/buildgate` are soft; a cap is raised only by the measured delta, with the reason, in the same commit (Kent, 2026-12-01).
- Tightened: the design spike sizes for the thin slice and its seams; anything speculative goes in the roadmap-fit list.

posture: lean-delivery@1 body:sha256:b80b2dba46e1504ac6ac985259cd10397063614701de8a131603f35ef4bdc2cc block:sha256:0a96fb54ddae735f2b77f55a7b66623cf80746b6a6242690ae01d846de39634e

Review bar: Fix a finding only if (a) normal operation can reach it, or (b) it loses data, kills a live provider, or overwrites a conversation or credential. Everything else is a one-line known limit, with no new test and no extra review round.

---

## Subtask T008 - The owning test, written first

**Purpose**: pin C-006 and the accepting rule before the code exists, and see it fail.

**Steps**:
1. Create `internal/membership/joinchoices_test.go`. Reuse the fixtures in `helpers_test.go` and the patterns of `choices_test.go` and `occupancy_test.go` (read both first): a store, a policy with published roles, holders, a seat reservation.
2. Name the test `TestJoinChoicesWritesNothing` and open it with a `// Risk:` comment naming C-006, R2-new2 and FR-004.
3. The fixture has:
   - project `example-harbor` with `lead` (vacant) and `worker` (limit 2, one holder);
   - project `example-meadow` with `lead` held by a session and `worker` full (holders equal the limit);
   - project `example-orchard` with a custom role (for example `reviewer`) whose last slot is taken by a live seat reservation and no holder, so `Holders < Limit` but `roleOccupancy(...).open()` is false;
   - one role of a project that owns commitments with a settings limit above 1 and one holder, so the reduced limit (1) makes it full (`occupancy.go:103-108`);
   - one open intent of another conversation (so "every intent unchanged" is a real check).
4. Before the call, record the store revision and every intent record (read them through the same storage reads the other membership tests use). Call the operation's handler as the agent.
5. Assert:
   - the store revision and every intent are byte-for-byte unchanged, and no waiting-pool entry exists;
   - one pair per published role, none dropped, including the full-only project `example-meadow`;
   - order: projects in the policy's published project order, and within a project `lead` first, then the other roles in the server's published order (D1);
   - `accepting` and `reason`: vacant lead true with no reason; held lead false with `lead_taken`; full worker false with `role_full`; the reserved last slot false with `role_full`; the commitment-reduced role false with `role_full`;
   - `reason` is absent on every accepting pair.
6. Run it on the WP base and record the failure (it does not compile yet: the handler is missing). That is the fail-first evidence for the hand-off.

**Reason values**: the enum is `lead_taken`, `role_full`, `not_open` (plan D2 and `contracts/join-form-tool.md`). `data-model.md` agrees (`not_open`); an earlier draft line is stale and the plan governs. Use whatever WP01 froze in the response schema; if WP01 froze something else, stop and tell the lead. `not_open` is for a role published but not open to joins for a reason other than fullness or a held lead, if the policy has such a state (check `s.deps.Policies.Roles` and `Role`); if no such state exists today, say so in the hand-off and do not invent one.

**Files**: `internal/membership/joinchoices_test.go` (new, about 150 lines).

**Validation**:
- [ ] The test fails on the base for the missing handler, not for a fixture mistake.
- [ ] The reserved-slot and commitment rows would pass with the menu's holder count and fail with `roleOccupancy`: confirm by reasoning in the hand-off, not by a second test.

## Subtask T009 - The operation in `internal/membership/joinchoices.go`

**Purpose**: implement D2 as a pure read.

**Steps**:
1. Add `func (s *Service) joinChoicesOp() op.Op` returning `{Name: "join.choices", Method: "GET", Bearers: <the agent class>, Owner: "membership", OK: 200, PureRead: true, Shape: <the query shape>, Handle: s.joinChoices}`.
   - Model it on `seat.questions` (`internal/membership/seats.go:93`), the existing `PureRead` GET.
   - The bearer: the agent credential before any join. `session.join` uses `op.Base | op.Session` (`join.go:106-108`). Use the same mask unless WP01's surfaces text says otherwise; a bare agent has only the base credential.
   - The query shape is whatever WP01 froze in `schemas/http/join.choices.request.schema.json` (expected: no members).
2. Register it: append `s.joinChoicesOp()` in `Service.Ops` (`api.go:135-136`). One line.
3. `joinChoices` runs in a read transaction:
   - Visibility: list exactly the projects and roles the join menu would show this agent. `joinMenu` lists every role from `s.deps.Policies.Roles(tx)`; use the same source, so the two can never disagree about what exists.
   - For each role, call `s.roleOccupancy(tx, scope, "", tx.Now())` and use `o.open()`. Do not loop `roleOccupancy` per role if it rescans holders each time and the policy is large; computing `occupancies` once and applying the limit rule once is fine, but the limit rule must be the one in `roleOccupancy` (settings limit, 1 while the role owns commitments, 0 when the policy lost the role). Prefer extracting nothing: call `roleOccupancy`, and note its cost as a known limit if it rescans.
   - Lead: `lead` not accepting gives `lead_taken`. Any other full role gives `role_full`.
   - Order as in T008.
4. The result data is `{pairs: [...]}` exactly as frozen. No message text names an admin setting (P18): do not reuse `fullRoleMessage` (`choices.go:23`), which does.
5. Write nothing. No `staleAnswer`, no intent touch, no retry key (the op is not keyed).

**Files**: `internal/membership/joinchoices.go` (new, about 60 lines), `internal/membership/api.go` (one line).

**Validation**:
- [ ] `TestJoinChoicesWritesNothing` is green.
- [ ] `go test ./internal/membership/` is green, including the hosted-tag files (see Gates).

## Subtask T010 - The route

**Purpose**: expose the op on the HTTP transport and pin it in the route table.

**Steps**:
1. The api package builds routes from `app.Ops` (`internal/api/routes_test.go:12-17`). Check that `wire` picks up membership ops with no extra registration; if a route table elsewhere lists paths by hand, the path is `/v1/join/choices`.
2. In `TestTransportTable`: the count goes from 70 to 71, and add the row `{"join.choices", "GET", "/v1/join/choices", 200}`.
3. If the api package has a bearer or lockout table per op (`TestProducerRoutesAreExclusiveAndLocal`, `explain_refusal_test.go`), read whether a new op needs a row there. Add nothing that is not required for green.

**Files**: `internal/api/routes_test.go`.

**Validation**:
- [ ] `<GO> test -count=1 -run TestTransportTable ./internal/api/` is green.

## Subtask T011 - The client method and the vector

**Purpose**: give attach a typed read, and pin the wire shape with a vector.

**Steps**:
1. `internal/cli/joinchoices.go`: `func (c *Client) JoinChoices(ctx context.Context, conversation string) ([]JoinChoice, error)` with `type JoinChoice struct { Project, Role string; Accepting bool; Reason string }` (JSON tags as frozen).
   - Use `c.Call(ctx, Request{Operation: "join.choices", Conversation: conversation})` (`client.go`, `Call`), so the CLI row WP01 added and its bearer selection are the one path (P9). Read how `Call` picks the agent bearer for a conversation with no session.
   - Return the refusal unchanged when the code is not `ok`. Do not map codes here; WP05 maps.
2. `internal/cli/joinchoices_test.go`, `TestJoinChoicesClient` with a `// Risk:` comment: a fake server answer with one accepting and one not-accepting pair decodes in order with reasons; an absent `reason` decodes to empty.
3. `docs/design/slice-1-contracts/vectors/join-choices.json`, vector id `jc-choices-read`: one project with a vacant lead and an open worker, one project with a held lead; an agent with its base credential reads `GET /v1/join/choices`; the body matches the frozen response schema with the expected pairs. Model the step on an HTTP GET step such as `capacity.json` (step at about line 33: `http.actor`, `method`, `path`, `auth.bearer`, `query`, `request_schema`, `note`, `expect`). Each step's `note` names the risk it guards. Use the base credential reference the join vectors use (`join.json`).
4. Add `jc-choices-read` to `internal/contracttest/gates/testdata/frozen-vector-ids.txt` following the file's order rule (read `frozen_ids_test.go`, `readFrozenIDs`).
5. `contract-tests.md`: add the row for `vectors/join-choices.json` in the slice-1 table, in the style of the neighbouring rows. `TestLinks` checks the link.
6. **Fail-first**: build a `contractclock` binary from the WP base and run the slice-1 vectors with the vectorgate command of the slice-1 job in `.github/workflows/ci.yml` (`go build -tags contractclock -o <bin> ./cmd/agent-bus`, then `go run ./internal/buildgate/vectorgate --logical-time --bin <bin> ... docs/design/slice-1-contracts`; copy the exact flags from the workflow). `jc-choices-read` must fail on the base at the request (unknown route), and pass on your branch. Save both step results for the hand-off.

**Files**: `internal/cli/joinchoices.go` (new, about 40 lines), `internal/cli/joinchoices_test.go` (new), the vector file (new), the two gate and doc files.

**Validation**:
- [ ] `go run ./cmd/contract-test validate docs/design/slice-1-contracts` is green.
- [ ] `TestFrozenVectorIDs` and `TestLinks` are green.
- [ ] The vector fails on the base and passes on the branch.

## Subtask T012 - Caps and gates

Run the gates below and raise three cap rows by measured delta.

## Size caps (the cap rule)

Caps live in `internal/buildgate/gates_test.go` (owned by WP08). The gate counts non-test `.go` lines. `launcher` and `contract` must equal their caps exactly; every other row must not exceed its cap.

- Raise a cap only by the measured delta of this WP, in the same commit as the code, with a `// <mission> WP02: measured +N (old -> new, exact) for <reason>` note in the row's existing style.
- Expected: `membership` about +60, `api` about +0 to +30 (only if api code changes), `cli` about +40. These are estimates; the measured numbers go in.
- Never raise a cap ahead of its code, and never touch another package's row. The edit to your own rows is the sanctioned out-of-map edit; record it in the hand-off with the measured counts.
- WP02 runs in parallel with WP03 (`wake`) and WP07 (`install`). Your rows are `membership`, `api` and `cli`; touch no other line of the file.

## Freeze pins (the freeze-pin rule)

- This WP changes no `freeze.md` row. If one changes, run `<GO> test ./internal/contracttest/gates/ -run TestFreezeRows -update-freeze-rows` and commit the pin in the same commit. Never hand-edit a pin.
- No file in `internal/contracttest/gates/testdata/slice4b-contract-pins.txt` changes here. If the slice-4b pin test fails, something outside your owned files changed: stop and report.

## Safety rules (every one applies)

- Never print the environment: no `env`, `printenv`, `set` or `os.Environ` dump, in a shell, a test log or a failure message. Check one named variable, set or not.
- Never read credential, bearer, token or stage files. Tests make their own sentinel values in a temporary directory.
- No live host change. Never touch the live bus or its files, the real `~/.claude`, `~/.agents`, `~/.codex` or shell rc files. Tests use `t.TempDir()` and `t.Setenv`.
- Fixture values use `example-` names.
- Cite issues as `agent-bus#N`, never a bare number with a hash sign.

## Gates before `for_review`

Run all of these in the lane worktree and report each result in the hand-off. A gate you cannot run is named with the reason; it is never reported as passed.

`<GO>` is:

```sh
PATH=/home/kgale/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.27.4.linux-amd64/bin:$PATH GOTOOLCHAIN=local nice -n 19 go
```

1. `gofmt -l .` prints nothing. `<GO> vet ./internal/membership/... ./internal/api/... ./internal/cli/...` is clean, and `GOOS=windows <GO> vet ./internal/cli/...` is clean.
2. Targeted tests, untagged: `<GO> test -p 16 -count=1 ./internal/membership/ ./internal/api/ ./internal/cli/`.
3. Targeted tests with their tags. Both packages have combined-tag files (`internal/api/hosted_renew_test.go` is `hostedintegration && contractclock`), so run the tags together: `<GO> test -p 16 -count=1 -tags hostedintegration,contractclock ./internal/membership/ ./internal/api/`, and `-tags contractclock ./internal/api/`.
4. Anything that counts the touched packages:
   - `go run ./cmd/contract-test validate docs/design/slice-1-contracts`
   - `<GO> test -count=1 ./internal/contracttest/gates/` (frozen ids, links, freeze rows, slice-4b pins)
   - `<GO> test -count=1 -v -run 'TestSizeGate|TestLinkedModules|TestImportGraph' ./internal/buildgate`
   - the slice-1 vectorgate run of T011 step 6 on a `contractclock` build of the branch, with `nice -n 19`.
5. One untagged `<GO> test -p 16 ./...` over the whole module, green, before the WP is called verified.

Then commit with a scoped `git add` of the files you changed (no `git add -A`), run `spec-kitty agent tasks mark-status T008 T009 T010 T011 T012 --status done --mission operator-join-form-01MAQW4B`, and move the WP to `for_review`.

## Definition of Done

- [ ] `TestJoinChoicesWritesNothing` was seen failing on the base and is green; it covers unchanged revision and intents, full and full-only projects, a taken lead, a full worker, custom roles, a reserved last slot and the commitment-reduced limit.
- [ ] `join.choices` is a `PureRead` GET registered in `Service.Ops`; it writes nothing and names no admin setting.
- [ ] `TestTransportTable` counts 71 routes and has the `join.choices` row.
- [ ] `(c *Client) JoinChoices` returns typed pairs; `TestJoinChoicesClient` is green.
- [ ] Vector `jc-choices-read` failed on the base, passes on the branch, is in `frozen-vector-ids.txt` and `contract-tests.md`.
- [ ] `gofmt -l` is clean; `go vet` and `GOOS=windows go vet ./internal/cli/...` are clean.
- [ ] Targeted tests with their tags (`hostedintegration,contractclock` together) and one untagged `go test ./...` are green.
- [ ] Cap rows `membership`, `api` (if moved) and `cli` are raised only by the measured delta, with the reason, in the same commit as the code.
- [ ] If a `freeze.md` row changed (none expected): `TestFreezeRows -update-freeze-rows` was run and the pin committed.
- [ ] `mark-status` recorded T008 to T012 as done.

## Risks

- **Wrong occupancy source (likely).** The menu's `Holders < Limit` (`choices.go:54`) is the obvious code to copy and is wrong here (R2-new2). The test's reserved-slot and commitment rows guard it.
- **A hidden write (plausible).** A helper that "refreshes" an intent or calls `staleAnswer` would break C-006. Read every function you call.
- **Visibility drift (plausible).** If `join.choices` lists roles the menu would not, the form offers pairs that the scoped join refuses. Use the same role source.
- **Reason naming.** `not_open` everywhere (T-1).
- **Cost of `roleOccupancy` per role (rare).** It rescans holders and seats per call. Acceptable for the thin slice; note it as a known limit if measured slow.

## Reviewer guidance

- Check that the test would fail with the menu's holder count: the reserved slot and the commitment-reduced role must read as not accepting.
- Check that no function on the read path writes, and that the op is `PureRead`.
- Check the order (projects in policy order, lead first) and that no pair is dropped.
- Check that no output text names an admin setting (P18).
- Check that the cap deltas match a measurement and touch only `membership`, `api` and `cli`.
