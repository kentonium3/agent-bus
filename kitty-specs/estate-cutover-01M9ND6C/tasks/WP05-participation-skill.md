---
work_package_id: WP05
title: Participation skill and example check (FR-001)
dependencies: []
requirement_refs:
- FR-001
- SC-001
- C-012
- NFR-001
planning_base_branch: feat/estate-cutover
merge_target_branch: feat/estate-cutover
branch_strategy: Planning artifacts for this mission were generated on feat/estate-cutover. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/estate-cutover unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-estate-cutover-01M9ND6C
base_commit: 9930252a1bc26b20f5cfdd51e42721a6c1a11bc2
created_at: '2026-12-12T16:17:37.737251+00:00'
subtasks:
- T019
- T020
- T021
- T022
- T023
agent: codex
history:
- at: '2026-12-12T15:57:40Z'
  actor: claude-opus-5.5 (tasks author)
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: internal/install/skills/agent-bus/
create_intent:
- internal/install/skills/agent-bus/shared.md
- internal/install/skills/agent-bus/claude.md
- internal/install/skills/agent-bus/codex.md
- internal/cli/agent_instructions_test.go
execution_mode: code_change
owned_files:
- internal/install/skills/agent-bus/shared.md
- internal/install/skills/agent-bus/claude.md
- internal/install/skills/agent-bus/codex.md
- internal/cli/agent_instructions_test.go
- internal/cli/program_messaging_doc_test.go
- docs/agents/program-messaging.md
role: implementer
tags: []
tracker_refs: []
---

# WP05: Participation skill and example check (FR-001)

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile specified in the frontmatter, and behave according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `codex`

If no profile is specified, run `spec-kitty agent profile list` and select the best match for this work package's `task_type` and `authoritative_surface`.

---

## Objective

Write the one `agent-bus` participation skill that Claude and Codex sessions load after cutover.
It has shared Go mechanics and short provider sections, and it teaches **only commands the shipped
binary accepts** (FR-001, SC-001, C-012). Concretely:
- Fold the existing program-messaging guidance (`docs/agents/program-messaging.md`) into the
  shared source and delete the old file, so there is one source of program guidance (ED-10).
- Generalize the existing grammar test so it checks every runnable example in every skill source,
  with a planted-bad positive control.

The sources live in `internal/install/skills/agent-bus/`. WP06 embeds and renders them; this WP
writes only the Markdown sources and the test.

## Context

Read first, under `kitty-specs/estate-cutover-01M9ND6C/`:
1. `tasks.md`: the renumbering table. plan.md calls this WP "WP06", and calls `install skill`
   (now WP06) "WP07".
2. `spec.md`: FR-001 (the full content list: the skill **must** teach each item), C-012, SC-001,
   NFR-001, and User Story 1 if present.
3. `research.md`: decision R-7 and the grounding facts "No skill installer exists" and "Local CLI
   dispatch keeps only the first value of each option".
4. `data-model.md`: "Participation skill".
5. `plan.md`: ED-10, and "Agent-facing steps and token cost" (budget: the rendered skill is at most
   about 6,000 tokens).
6. `contracts/install-skill.md`: "Rendered skill", the order WP06 concatenates in.

Code anchors (base `main` `90ecc09a`):
- `internal/cli/commands.go:133-260` and `internal/cli/slice2.go` (`governance.inspect`,
  `program.read`, `program.status` and the other slice-2 commands): the command table. These are
  the operations and options that exist. Session commands include `enroll.advance`, `session.join`, `session.refresh`,
  `session.leave`, `session.status`, `governance.inspect`, `governance.acknowledge`,
  `message.send` (with `program`), `message.reply`, `message.read`, `message.ack`,
  `message.delivery`, `message.plan`, `program.read`, `work.read`, `work.begin`, `work.finish`,
  `work.cancel`, `work.assign`, `launch.print`, `attach` and `wake.configure`. **Read the table
  for the exact option names.**
- `internal/cli/program_messaging_doc_test.go`: `TestProgramMessagingDocCommandsParse`. It uses a
  placeholder replacer, fenced-block scanning, `parseArgs` (`internal/cli/grammar.go:20`), and
  "unknown placeholder" errors. Generalize it.
- `docs/agents/program-messaging.md` (184 lines): sections "Before you start", "Send", "Read and
  listen", "Your inbox", "Reply", "Delivery check", "Wake for Claude", "Codex participants", "When
  your access changes", "Refusals you may see" and "Known limitations". Fold all of it in.
- `internal/cli/launch_child.go:125`: sessions started by `launch print` already have the hat's
  configuration environment. The skill says never to change it.
- `internal/messaging/read.go`: `message.read` accepts `limit` and `after`. `program.read` takes
  the same pair, which is the CLI page recovery that WP03 relies on.
- The message kinds are `request`, `question`, `progress`, `blocker`, `reply`, `note`, `proposal`,
  `decision`, `alert` and `instruction_changed` (`common.schema.json` `kind`).

## Standing rules (binding)

- Commit only in this WP's lane worktree. Never commit on `kitty/mission-*`. Run no Spec Kitty
  command yourself.
- No live host changes (C-011). Never touch the Python bus, a live Go root, an installed client,
  a provider home, any Codex home, or any bearer, token or state file. Never print the process
  environment.
- **Public-repo hygiene, critical here:** the skill is public. It contains no local absolute
  paths, hostnames, IPs, tailnet names, machine labels, hat names of real machines, or real
  project or session names. Use placeholders (`<C>`, `<P>`, `<S-ID>`, and so on). Run
  `go run ./cmd/hygiene` before push.
- Write issues as agent-bus#NNN, never as a bare number.
- No Python bus vocabulary as instructions: no `onboard`, `restart`, `program-send`,
  `read-work` or `project-send`. A sentence may say "there is no restart command; use
  `launch print --resume`".
- `gofmt -l .` must print nothing before every push.
- **Size caps (lead ruling):** Markdown does not count. The test is a test. This WP records "no
  product size delta" unless it touches Go product code, which it must not.
- **Freeze rows:** none.

## Lean posture

Read `~/agent-notes/agent-bus-go-p5/pm-plan/posture.txt` before you start and apply it. The block,
verbatim:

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

## Go environment

```sh
export GOTOOLCHAIN=local GOPROXY=off GOWORK=off
go version   # must print go1.27.4
```

If the default `go` is older, put a Go 1.27.4 toolchain first on `PATH`, for example the one in
your module cache's toolchain directory. Never download one.

## Writing rules for the skill text

- The audience is an agent. Use short imperative sentences, one idea each, with commands in fenced
  blocks.
- **Every command** in a fenced block starts with `agent-bus `, followed by the operation words
  and `--option value` pairs. That is the line the grammar test checks.
  - The rendered header (WP06) tells the agent to run the installed executable at its absolute
    path. So in examples, `agent-bus` stands for that executable.
  - Never write a relative path or a shell alias.
- Placeholders come from one table, defined once at the top of `shared.md`. Start with the old
  test's set (`<C>`, `<P>`, `<D>`, `<M>`, `<F>`, `<K>`, `<SEQ>`, `<N>`, `<S>`, `<project>`,
  `<S-ID>`), and add what you need: `<R>` role, `<REQ>` request message id, `<DEL>` delivery id,
  `<O>` outcome, `<WAKE>` wake-config file. Keep the test's replacer in sync.
- Role doctrine (how a lead or worker should behave) stays in the served governance instructions.
  The skill teaches mechanics only.
- **Budget:** a rendered variant (frontmatter, header, `shared.md` and its provider section) stays
  under about 4,500 words, about 6,000 tokens. Measure it with `wc -w` over the concatenation.

## Subtasks

### Subtask T019: `shared.md`, part 1: executable, hat, enrolment, standing, work and discussion

**Purpose:** the mechanics every session needs, in FR-001's order.

**Content (headings are a suggestion; keep them short):**
1. **Executable and hat.**
   - Always run the installed absolute executable named in the header.
   - The hat's configuration is already selected by the launch environment. Never change or
     export configuration variables, and never pass another hat's files.
2. **Conversation identity.**
   - `--conversation <C>` comes only from the launch or channel context (the attach channel or
     the launch command). Never invent or reuse one.
3. **Enrolment.**
   - Run `agent-bus enroll advance --conversation <C>`, and follow its `next_command` exactly.
   - Acknowledge **exactly** the digest it presents, with `agent-bus governance acknowledge
     --conversation <C> --digest <D>`.
   - Choose the lead role only when explicitly told to.
   - Stop and ask the operator at an approval or uncertainty boundary (`confirmation_required`,
     `approval_stale`, `choice_required`). Never guess.
4. **Standing.** Use `agent-bus session refresh --conversation <C>` (and `--presence`), `session
   status` and `session leave`. Reads do not renew the lease, so refresh while working.
5. **Work.**
   - `agent-bus work read --conversation <C> --view assigned`, and `--view requested`.
   - `work begin --delivery <DEL>`.
   - Related discussion: `message send --kind question|progress|blocker|note` and `message reply`.
   - `work cancel --request <REQ>` and `work finish --request <REQ> --outcome <O> --body-file -`.
   - **Only `finish` completes work.** Discussion never does, and a `progress` message does not
     close a request.
6. **Messages.**
   - `message send --kind <K> --to <R or S-ID> --subject <T> --body-file -`;
   - `message read --conversation <C> [--after <SEQ>] [--limit <N>] [--wait <S>]`;
   - `message ack --delivery <DEL>`;
   - `message reply --reply-to <M> --body-file -`.

Check every option against `commands.go` and `slice2.go`. For example: does `work read` take `--view`? Does
`message read` take `--wait`? Use exactly what the table says.

**Files:** `internal/install/skills/agent-bus/shared.md` (part 1).

### Subtask T020: `shared.md`, part 2: programs, delivery and retry recovery, page recovery, launch

**Purpose:** fold in the program guidance and the recovery rules.

**Content:**
1. **Programs**, folded from `docs/agents/program-messaging.md`:
   - inspect and acknowledge program scope;
   - send with `--program <P>`;
   - bounded `program read` and listen (`--wait`, `--after`, `--limit`);
   - correlated replies;
   - "when your access changes";
   - the refusals. Keep every command line from the old file that is still true.
2. **Delivery check and retry-key recovery.**
   - After an uncertain write (a timeout, `outcome_unknown` or `interrupted`), never send a new
     message. Re-run the **same** command, so the CLI reuses its retry key, or inspect with
     `agent-bus message delivery --message <M>`.
   - A retry may reorder `--to` entries but must keep repeats (agent-bus#176).
3. **Governance changes.** On `instruction_changed` or `acknowledgement_required`, run `governance
   inspect`, then acknowledge the new digest, then continue.
4. **Oversized pages (agent-bus#174).** If `message read` or `program read` returns
   `response_too_large`, repeat it with the **same** `--after` and half the `--limit` (50, 25, 12,
   6, 3, 1). Never advance `--after` past an unread item.
5. **Restart and resume.** There is no restart command. A provider session is started or resumed
   by the operator's `agent-bus launch print --wake-config <WAKE> [--resume]`. Inside a session,
   never start another session for the same conversation.

**Files:** `internal/install/skills/agent-bus/shared.md` (part 2).

### Subtask T021: Provider files (frontmatter plus provider section)

**Purpose:** short provider-specific sections. WP06 renders the frontmatter, then a header, then
`shared.md`, then the provider section.

**Steps:**
1. `claude.md`:
   - **Frontmatter:** YAML with `name: agent-bus` and a one-line `description` saying when to load
     the skill ("participate in the agent bus: enrol, read and act on work, discuss, and message
     programs").
   - Then a `---` separator line that WP06 splits on. Document the separator in a one-line comment
     in each file.
   - **Section "Claude: attach channel":**
     - wake notifications arrive through the attach channel;
     - `reply_to_bus` answers **program** messages only, and refuses project events;
     - project work goes through the CLI commands in the shared section.
2. `codex.md`:
   - **Frontmatter:** the same keys, in the Codex skill format. Check the Codex `SKILL.md`
     frontmatter fields; `name` and `description` are the common subset.
   - **Section "Codex: manual participation":** Codex has no wake channel. Read manually with
     `message read` and a bounded `--wait`, and poll work with `work read`.
3. Keep each provider section under about 300 words.

**Files:** two new files.

### Subtask T022: `TestAgentInstructionCommandsParse` and its positive control

**Purpose:** SC-001. Every runnable example in both variants parses with the shipped command table.

**Steps:**
1. Create `internal/cli/agent_instructions_test.go` with
   `TestAgentInstructionCommandsParse`. Name the risk in a comment: "an agent instruction names a
   command or option the Go CLI refuses, which fails participation at cutover (C-012)".
   - Glob `../install/skills/agent-bus/*.md`, reading files by path only. `internal/cli` must
     **not** import `internal/install`.
   - Factor the scanning into a helper `checkInstructionCommands(t testing.TB, name string, doc
     []byte) (count int)`. It reports, with `file:line`:
     - an unknown placeholder;
     - a `parseArgs` refusal;
     - an empty operation.
   - Assert a minimum example count per file: at least 25 for `shared.md`, at least 1 for each
     provider file. Adjust to the real counts, and keep the minimum close to them.
   - Keep the old test's specific checks that the program inspect and acknowledge lines exist,
     now applied to `shared.md`.
2. **Positive control** in the same test: run the helper on an in-memory document with two fenced
   lines, `agent-bus work defer --conversation <C>` (an unknown operation) and
   `agent-bus message read --conversation <C> --bogus 1` (an unknown option). Assert that both
   lines are reported. Use a recording `testing.TB` stub so the control does not fail the real
   test.
3. Delete `internal/cli/program_messaging_doc_test.go`. Its coverage moves here.

**Files:** the new test (about 90 to 130 lines); one test file deleted.

**Validation:** `go test ./internal/cli -run TestAgentInstructionCommandsParse -v`.

### Subtask T023: Remove the old doc; budget and secret checks

**Steps:**
1. Delete `docs/agents/program-messaging.md`.
   - `grep -rn "program-messaging.md\|docs/agents" --exclude-dir=.git --exclude-dir=kitty-specs .`
     must find nothing left. On `main`, only the deleted test refers to it.
   - Remove the `docs/agents/` directory if it becomes empty.
2. Measure the budget:
   `cat claude.md shared.md | wc -w` and `cat codex.md shared.md | wc -w` (plus about 60 words for
   the header). Each must be under about 4,500 words. Record both counts in the handoff.
3. Run `go run ./cmd/hygiene` and read the skill once for anything secret-shaped (NFR-001): no
   bearer, token, nonce, raw retry key or credential path.
4. Run the untagged `go test ./...` once.
5. **FR-001 checklist:** in the handoff, map each FR-001 item to the heading that teaches it:
   - the executable and hat;
   - conversation identity;
   - `enroll advance` and the exact digest;
   - lead only when explicit;
   - stop at boundaries;
   - work read, begin, discussion, cancel and finish;
   - program send, read and listen;
   - correlated replies;
   - delivery inspection and retry-key recovery;
   - the Claude attach channel and `reply_to_bus`;
   - manual Codex participation;
   - recovery after governance changes, oversized pages and uncertain writes;
   - `launch print` and resume.

## Verification (literal commands)

```sh
gofmt -l .
go test ./internal/cli -run TestAgentInstructionCommandsParse -v
go test ./internal/cli
go test ./...
go run ./cmd/hygiene
```

## Definition of Done

- The driver records T019 to T023 done.
- `shared.md`, `claude.md` and `codex.md` exist and cover every FR-001 item (checklist in the
  handoff).
- `TestAgentInstructionCommandsParse` passes over all three files, and its in-test positive
  control reports both planted lines. The old test is deleted.
- `docs/agents/program-messaging.md` is deleted, and nothing references it.
- Both rendered-size estimates are under about 4,500 words.
- Hygiene is clean, and the untagged suite is green.

## Risks

| Rank | Risk | Mitigation |
|---|---|---|
| likely | An example uses an option that does not exist | The grammar test; read `commands.go` while writing |
| plausible | Python restart or onboard vocabulary leaks in | The standing rule; reviewer grep for `onboard\|restart\|program-send` |
| plausible | The skill grows past the budget | Measure in T023; cut prose, not commands |
| plausible | Machine-specific detail in a public file | Placeholders only; hygiene; reviewer read |
| rare | Provider tool names (`reply_to_bus`) drift | Prose, not checked (plan R-7) |

## Reviewer Guidance

- Walk FR-001's list against the headings, and check that each item is taught with a runnable
  example where one exists.
- Spot-check five examples by hand against `commands.go` and `slice2.go`.
- Read for the hard boundaries: only finish completes work; acknowledge the exact digest; never
  change the hat; stop at approval or uncertainty.
- Check that the positive control really runs, and that the minimum counts are close to the real
  counts.
- **Reviewer:** Claude (Opus or Sonnet, per the plan's routing), never the implementer's model.
  Record the model and the date. Paste the lean posture block verbatim into the review prompt. Two
  review rounds per checkpoint.

## Implementation command

```bash
spec-kitty agent action implement WP05 --agent codex --mission estate-cutover-01M9ND6C
```

## Branch Strategy

- **Planning base and final merge target:** `feat/estate-cutover`.
- **Worktrees:** allocated per computed lane from `lanes.json`. This WP is in plan lane C, day 1
  (Sun 12-13), and WP06 follows it in the same lane.
- Never commit on `kitty/mission-*`; commit only in this WP's lane worktree.
