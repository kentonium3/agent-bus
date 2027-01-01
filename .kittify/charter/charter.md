# agent-bus Project Charter

This is the project charter for `kentonium3/agent-bus`, a Go system that coordinates
authorized coding agents. It condenses the program charter, kept in the owner's private
planning repo. Anything not restated here is governed by that program charter; where the
two differ, the program charter wins until this file is amended.

## Architecture principles

- **P1 Deterministic core, judgment at the edge.** Every mechanical decision is made by the
  system and exposed as a command or API; agents call it and interpret the result. The bus
  returns state, codes and the next step: the exact command when it can be determined
  mechanically, otherwise the explicit choices or the actor who decides. An agent never has to
  infer state or its next step from prose (Directive 6; see
  `docs/reviews/directive-6-2026-12-21.md`). Designs
  list every agent-facing step with its classification and estimated token cost.
- **P2 Contracts first.** Every surface (CLI, HTTP, event stream, files on disk) has a
  versioned JSON Schema and a black-box contract test before it has an implementation.
- **P3 One writer per piece of state.** Each record has one owning component; everything else
  reads it through that owner's API.
- **P4 Explicit state machines.** Sessions, seats, messages, obligations and deliveries have
  named states and allowed transitions, enforced in one place.
- **P5 Idempotent, at-least-once.** Every write carries a retry key. Delivery is at least once
  with deduplication, so a retry or restart never loses or doubles work.
- **P6 Honest results.** One envelope. Exit 0 means it worked, including with exclusions.
  Stdout is JSON only under `--json`. Every refusal has a catalogued code and a next step.
  Status never claims more than was verified; "could not check" is distinct from "false".
- **P7 Nothing hidden.** All state is inspectable through the read API. Stale state expires by
  rule, never only by hand.
- **P8 Deep modules, small surfaces.** Few components, narrow interfaces, one way to do each
  thing.
- **P9 API first.** UIs, dashboards and agent skills are clients of the documented API, with no
  private paths.
- **P10 Seams named, not speculated.** Lifecycle backends, provider adapters, governance sources
  and credential issuers are interfaces from day one, with only the implementations the
  current slice needs.
- **P11 Least privilege.** Each credential carries only the capabilities its holder needs.
  Secrets never appear in output, logs or messages. Transport uses TLS on a private network.
- **P12 Local first, few dependencies.** No metered or cloud dependencies for core operation.
  Prefer the Go standard library; justify every third-party module.
- **P13 One binary per OS and architecture.** Install, update and rollback are plain file
  operations behind one pointer.
- **P14 Observable by default.** Structured logs, health and a few useful counters for every
  component, readable through the API.
- **P15 Velocity over compatibility; fix forward.** No backward-compatibility burden. Every
  data change ships with an explicit migration, and cutover has a tested restore to the
  pre-cutover state. Amended 2026-11-28: after the first write to a new system or store,
  recovery is a forward fix and downtime is acceptable. Amended
  2027-01-01: an upgrade never loses messages, and a failed upgrade is recovered without losing
  the messages written after it. Do not build machinery to carry new data back to an older
  system. Production is one operator, so a bad upgrade may cost time.
- **P16 Deletion is progress.** Transitional code has an owner and a removal date. Designs track
  a deletion budget against the size of the predecessor Python system.
- **P17 One self-contained system.** agent-bus is one self-contained, shippable Go system.
  Bus functions are never host scripts; a function the system lacks is a design discussion,
  not a script (agent-bus#237).
- **P18 Admin settings stay off agent surfaces.** The admin role installs, configures and
  maintains the suite, separately from the operator. Admin settings and admin commands never
  appear on operator or agent surfaces; those surfaces show only the effective values a session
  is already given (agent-bus#252; see `docs/design/admin-settings.md`).

## Design rules

- **Mechanical steps become commands.** Anything an agent does mechanically becomes a command
  it calls; the agent keeps judgment.
- **One contract standard.** One JSON envelope; exit 0 for success, including success with
  exclusions; stdout JSON only under `--json`; a catalogue of refusal codes with next steps;
  flags in a consistent order.
- **API first UI.** The UI is a client of the documented read API and event stream. The first
  UI is plain server-rendered pages served from the binary; the framework is chosen later.
- **Seams shaped now, built later.** Agent lifecycle backends, provider adapters, governance as
  data (a program default plus project exceptions, compiled from the Spec Kitty charter, which
  owns the content), and credentials that allow hosted suites and accounts.
- **Core semantics in the first slice.** Leases (working, idle, gone), no lost messages,
  obligations discharged, stall detection, a lead roster for assignment, unified message
  kinds, and stale-session expiry.
- **Boundary.** Spec Kitty owns mission state. The bus carries assignment, wake, replies and
  acknowledgements, and never duplicates mission state.

## Public-repo hygiene

Secrets, tokens, credential and token paths, tailnet names, and IP addresses outside the
scanner's allowed ranges block pushes. Run the hygiene check before pushing.
CI checks the worktree and scans commit messages and added lines in every commit in a PR's range.
The owner's email, local paths, account and machine names, session IDs, and UUIDs are permitted.
Write docs, examples, tests, issues, PR text, and upstream reports in general terms.
Use placeholders such as `bus.example.test` and `<repo>/`.
Keep machine-specific runbooks outside this repository.

## Review rule

- **Mechanical checks** (coverage, ID matching, cross-references, artifact consistency,
  formatting) go to a script, or failing that a cheap model.
- **Judgment reviews** (design soundness, correctness, failure modes, security) use a model at
  the author's tier or higher, preferably from another vendor.
- The implementer and the reviewer of a work package are always different models.
- A cheaper model never stands in for a judgment review. If no reviewer at the right tier is
  available, the item is parked and the run moves on.

## Lean rule

Strong reviews look for real design misses, not rare or theoretical cases. Working code
first; real use shows which edge cases matter.

- A finding is a **blocker** only if it is likely in normal use, or could lose or corrupt
  data, leak a secret, or cause a security failure.
- Any other edge case is a **note** with a one-line handling (document it, refuse with a clear
  code, or defer it to an issue) and does not block.
- Review rounds are capped at two per checkpoint. If blockers remain, the lead decides: fix,
  accept with a note, or park. Repeat rounds on the same point need a new reason.
- Designs size for the current slice and its seams. Speculative work goes on the roadmap.

## Amendments

Only the owner changes this charter or the program charter. Proposed departures from a
principle are raised as amendments for approval, never taken silently.

- 2026-12-21: P1 amended to cite Directive 6, and P17 (agent-bus#237) and P18
  (agent-bus#252) added. Kent approved 2026-12-21, relayed by the lead.
