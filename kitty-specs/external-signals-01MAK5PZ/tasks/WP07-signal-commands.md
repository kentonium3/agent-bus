---
work_package_id: WP07
title: Signal commands
dependencies:
- WP06
requirement_refs:
- FR-001
- FR-003
- FR-005
- FR-018
- FR-022
- NFR-004
- NFR-005
- SC-005
planning_base_branch: feat/external-signals
merge_target_branch: feat/external-signals
branch_strategy: Planning artifacts for this mission were generated on feat/external-signals. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/external-signals unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-external-signals-01MAK5PZ
base_commit: 3e2837a4b6da79e68140bd930f792cd20331d45f
created_at: '2026-12-24T10:25:27.018576+00:00'
subtasks:
- T032
- T033
- T034
- T035
- T036
history:
- at: '2026-12-24T05:30:00Z'
  actor: claude-opus-5.6 (tasks author)
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: internal/cli/
create_intent:
- internal/cli/signal.go
- internal/cli/signal_test.go
execution_mode: code_change
model: claude-fable-5-2
owned_files:
- internal/cli/signal.go
- internal/cli/signal_test.go
- internal/cli/commands.go
- internal/cli/commands_test.go
- internal/cli/grammar.go
- internal/cli/grammar_test.go
- internal/cli/help.go
- internal/cli/help_test.go
- internal/cli/secrets.go
- internal/cli/secrets_test.go
- internal/cli/attempts.go
- internal/cli/attempts_test.go
- internal/cli/render.go
- internal/cli/render_test.go
- internal/cli/shapes.go
- internal/cli/shapes_test.go
- internal/cli/bearers.go
- internal/cli/bearers_test.go
- internal/install/issuance_cleanup.go
role: implementer
tags: []
tracker_refs: []
---

# WP07: Signal commands

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile named in the frontmatter, and follow it before reading the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `claude`

## Objective

The admin can issue, revoke and inspect, and a host hook needs one line that works in an account holding nothing but its own secret.

**Done when:** all four commands work against a scratch controller, `signal emit` works from a home directory with no stored credential, and none of the four appears on an everyday surface.

**Requirements:** FR-001, FR-003, FR-005, FR-018, FR-022, NFR-004, NFR-005, SC-005
**Depends on:** WP06

## Context

Mission files are under `kitty-specs/external-signals-01MAK5PZ/`. Read these first:
- `contracts/signals.md`, "Commands"
- `research.md` R-02, R-05 and R-08
- `internal/cli/secrets.go`: how `identity issue` makes a secret and writes `--secret-out`, and how `identity register` reads one from a file
- `internal/wake/surface_test.go`: what the surface scan matches

`data-model.md` and `contracts/signals.md` are the specification. If the code makes a rule in them impossible or wrong, stop and report it.

## Branch Strategy

- **Planning base and merge target**: `feat/external-signals`
- `lanes.json` gives the worktree and branch for this package. Work only there. Never commit to `main`, and never check out in another seat's clone.
- **Start command (run by the orchestrator)**: `spec-kitty agent action implement WP07 --agent claude --mission external-signals-01MAK5PZ`
- Push the lane branch when the package is done.

## Subtasks

### T032 - Issue and revoke

- `signal issue --name ups --type power --secret-out F` follows `identity issue`: the client makes the secret, sends only its hash, and writes the file owner-only once the answer is safe.
- Reuse the existing pending entry and recovery for a lost reply. Several places name `identity.issue` directly; extend each one.
- `signal revoke --producer ID`.

### T033 - Emit

- `signal emit --type power --level urgent --deadline-seconds 600 --credential-file F`.
- Read the secret with the owner-only check. Never print it, log it or put it in an error.
- It needs the account's client configuration and nothing else: no bearer store, no attempt file, no conversation. Prove that it creates no file.
- Refuse a missing or unwanted deadline locally, with the usual usage error.

### T034 - Bounded retry

- Stamp `observed_at` once, before the first try, and send the identical report each time.
- Retry only `bus_unreachable` and `outcome_unknown`, every 2 seconds, for at most 60 seconds in all. Any other answer is final.
- Then exit as the contract says: 0 for `ok` and `unchanged`, 2 for a refusal, 3 when the bus can't be reached.
- Test with a fake clock and a listener that refuses, then drops the reply, then answers. One change is applied.

### T035 - Status output

- `signal status` prints a short table: each signal, each project's stage and who hasn't acknowledged, and each producer that isn't valid. `--json` prints the envelope.
- An invalid producer is shown first, because it means the hook is broken.

### T036 - Class and surfaces

- All four commands are class admin. They appear in the admin help list and nowhere else.
- Fix `SurfaceCommands()`: today any credential other than none or operator counts as callable by a session, so `signal emit` would be scanned as one.
- Update the command, route and result-shape counts.

## Tests

- Tests are required. For each behaviour, write the test first and see it fail.
- Drive time with the injected clock. Never sleep in a unit test.
- Before handing over: `gofmt -l .` prints nothing, and `go vet ./...`, `go build ./...` and `go test ./...` pass. If a contract vector is still red, name the package that turns it green.
- Run the vector gate for every slice whose behaviour changed.
- Raise a size cap in `internal/buildgate/gates_test.go` only by the measured amount, with the reason in the row. That edit is expected in every code package; record it.

## Rules

- Stay within `owned_files`. For a small edit elsewhere, record one line with `spec-kitty agent tasks add-history`.
- Changing what an existing test or vector asserts goes to the lead first, with the spec or contract line that makes the old expectation outdated.
- Scratch roots only. Never touch a live bus root, controller or service, or any token, key or bearer file. Never use `--operator-approved`.
- This repository is public. Use synthetic data and placeholder hosts, and no bare issue numbers in code or docs.
- No new dependency, message kind, refusal code or compatibility path.
- If spec-kitty behaves unexpectedly, stop and report the exact command and error.
- Run heavy commands at nice 19 on at most 16 processors.

**Review bar (Kent), quote it verbatim in every reviewer brief:** "Fix a finding only if (a) normal operation can reach it, or (b) it loses data, kills a live provider, or overwrites a conversation or credential. Everything else is a one-line known limit, with no new test and no extra review round. Reviewers' rare-sequence findings (double lost replies, overlapping concurrent runs, an exact crash between two writes) are notes unless they meet (b)."

## Risks

- `signal emit` is the CLI's first retry loop. Keep it inside this command.
- The hook's account may have no home directory set. The error must say what to set.

## Definition of Done

- Every subtask is done, and the "Done when" statement is shown by a named test.
- All checks under "Tests" pass, or the exceptions are listed.
- The completion note names the files changed outside `owned_files`, the tests added, the measured sizes, and anything not checked.

## Review Guidance

Reviewer: a Claude model other than the implementer's, read-only. The implementer never reviews its own work. Record the models that ran and the date.

1. Run `signal emit` with an empty home that holds only the client configuration and CA file.
2. Search every output and error path for the secret.
3. Does the retry keep the same observed time and deadline?
