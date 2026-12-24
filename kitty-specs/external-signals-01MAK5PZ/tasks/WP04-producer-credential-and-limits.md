---
work_package_id: WP04
title: Producer credential and its limits
dependencies:
- WP02
requirement_refs:
- FR-018
- FR-019
- FR-020
- FR-021
- NFR-004
- SC-005
planning_base_branch: feat/external-signals
merge_target_branch: feat/external-signals
branch_strategy: Planning artifacts for this mission were generated on feat/external-signals. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/external-signals unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-external-signals-01MAK5PZ
base_commit: 56884e92e8d1c8a0d0a084918666c422f3e75e75
created_at: '2026-12-24T07:18:55.170416+00:00'
subtasks:
- T016
- T017
- T018
- T019
- T020
history:
- at: '2026-12-24T05:30:00Z'
  actor: claude-opus-5.6 (tasks author)
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: internal/identity/
create_intent:
- internal/identity/producer.go
- internal/identity/producer_test.go
- internal/api/local_peer.go
- internal/api/local_peer_test.go
- internal/api/producer_test.go
execution_mode: code_change
model: claude-fable-5-2
owned_files:
- internal/identity/producer.go
- internal/identity/producer_test.go
- internal/identity/ops.go
- internal/identity/ops_test.go
- internal/identity/issuer.go
- internal/identity/issuer_test.go
- internal/identity/credentials.go
- internal/identity/credentials_test.go
- internal/identity/lockout.go
- internal/identity/lockout_test.go
- internal/identity/list.go
- internal/identity/list_test.go
- internal/identity/reset_test.go
- internal/api/op/**
- internal/api/pipeline.go
- internal/api/pipeline_test.go
- internal/api/intake.go
- internal/api/intake_test.go
- internal/api/lockout.go
- internal/api/lockout_test.go
- internal/api/local_peer.go
- internal/api/local_peer_test.go
- internal/api/producer_test.go
- internal/api/routes_test.go
role: implementer
tags: []
tracker_refs: []
---

# WP04: Producer credential and its limits

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile named in the frontmatter, and follow it before reading the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `claude`

## Objective

A new kind of caller exists that can do one thing, from one host, and whose failures touch nobody else.

**Done when:** all seven security tests below exist, each was seen to fail first, and they pass.

**Requirements:** FR-018, FR-019, FR-020, FR-021, NFR-004, SC-005
**Depends on:** WP02

## Context

Mission files are under `kitty-specs/external-signals-01MAK5PZ/`. Read these first:
- `plan.md`, IC-03, and `research.md` R-02 to R-05
- `internal/api/pipeline.go` from line 246: the order of checks
- `internal/identity/issuer.go` and `lockout.go`
- `docs/design/slice-1-contracts/surfaces.md`, "The request pipeline"

`data-model.md` and `contracts/signals.md` are the specification. If the code makes a rule in them impossible or wrong, stop and report it.

## Branch Strategy

- **Planning base and merge target**: `feat/external-signals`
- `lanes.json` gives the worktree and branch for this package. Work only there. Never commit to `main`, and never check out in another seat's clone.
- **Start command (run by the orchestrator)**: `spec-kitty agent action implement WP04 --agent claude --mission external-signals-01MAK5PZ`
- Push the lane branch when the package is done.

## Subtasks

### T016 - The credential

- New bearer kind `Producer`, stored in `identity/credentials` with the admin's name for it as `subject`, `capabilities` such as `signal:power`, and no expiry.
- `signal.issue` (operator credential, retry key required) takes the hash of a secret the client made. It never sees or returns the secret. The hash must be unused.
- `signal.revoke` takes the credential id. Repeating it answers `unchanged`. A session, base or operator credential id is `not_found`, so this command can't revoke anything else.
- Two valid credentials may share a name, so a new one can be installed before the old one is revoked.

### T017 - Who may call what

- Lookup accepts `producer`, and returns its types with the principal.
- A route accepts only the kinds it declares, so existing routes refuse a producer without changes. Prove it with a test over the whole route table, so a future route is covered too. The two public health routes are the only exemption.
- The wrong-kind refusal names the kind the route wants. Today it would say "operator" on a producer route.
- The type check (`type_not_issued`) belongs to the emit handler in WP05. Provide the lookup it needs.

### T018 - Same host only

- Add a local-only mark to the operation type. For a marked operation, compare the peer's address with loopback and with the connection's own local address.
- Do this **before** the lockout and credential checks. A remote caller must not be able to raise a lockout counter.
- Compare parsed addresses, not strings: IPv4 inside IPv6 and zone suffixes must match their plain form. If either address can't be read, refuse.
- Refuse with `forbidden`, reason `not_local`. Never read a forwarded-for header.

### T019 - Lockout class

- Give producer routes their own class. Without it they fall into `agent`, and a broken hook would lock out every agent on the host.
- Test both ways: a producer lockout leaves an agent and the operator working, and an agent lockout leaves the producer working.

### T020 - Security tests

Each test names the risk it guards. Write it first and see it fail.

1. A producer is refused on every other route that needs a credential.
2. Session, base, registration and operator credentials are refused on the producer route.
3. A producer is refused for a type it wasn't issued. Test the lookup here; WP05 tests the handler.
4. A peer on another address is refused, and leaves no lockout record.
5. A producer lockout doesn't affect agents or the operator.
6. A revoked credential is refused, and so is one issued before a restore. The epoch and revocation already cover the family; the test proves this kind isn't an exception.
7. The secret and its hash appear in no response, log line or error.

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

- **This is the mission's security core.** The reviewer attacks it by name, and the post-merge review does so again.
- A producer-only route doesn't exist until WP05. Use a test-only operation in this package's tests.
- Route counts in `routes_test.go` change here and again in WP05 and WP06. Later packages record that edit.

## Definition of Done

- Every subtask is done, and the "Done when" statement is shown by a named test.
- All checks under "Tests" pass, or the exceptions are listed.
- The completion note names the files changed outside `owned_files`, the tests added, the measured sizes, and anything not checked.

## Review Guidance

Reviewer: a Claude model other than the implementer's, read-only. The implementer never reviews its own work. Record the models that ran and the date.

1. Name one request a stolen producer secret can make besides emitting its own type.
2. Trace a remote request through the pipeline. What does it touch before it is refused?
3. What happens to a hook that keeps retrying after a restore?
