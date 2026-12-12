# Implementation Plan: Windows attended participation and enroll advance

**Branch**: `kitty/mission-windows-attended-participation-01M9MAJF` → merges into `feat/windows-attended-participation` | **Date**: 2026-12-12 | **Spec**: [spec.md](spec.md)
**Input**: the approved spec (73c44b3, lead 05:14Z), the lead's planning rulings (below), and read-only research against 73c44b3 ([research.md](research.md)).
**Target**: merge before **2026-12-18** (lead, 05:14Z). Codex implements. Concerns are sized so each lands in about one Codex work package of a day or less.

## Summary

Windows participants join the Go bus the way they did on Python, by an attended, operator-started Claude. No Windows launcher is involved.

- **`agent-bus launch print`** prints one PowerShell line that starts a new conversation (`--session-id`) or resumes one (`--resume`) with the owner-only wake configuration loaded. It lives in `internal/install` beside the wake publisher and the existing PowerShell renderer, and makes no bus call.
- **`agent-bus enroll advance`** drives one conversation from no membership to ready. It stops only at a real boundary: a project or role choice, operator approval or workspace mapping, instructions to acknowledge, or channel confirmation. It writes joins only through the shared first-join writer, so a rerun or a concurrent attach converges on one join.
- **Hardening:** the wake configuration is already created owner-only on Windows (R-04). This mission makes its read refusal actionable, maps a Defender-style sharing violation to a retryable `busy`, and proves the path on Windows CI.

One architecture decision is open: **D-01**, who performs the first join under the print-launch topology. The plan is written for the recommended D1 and states the D2 delta.

## Engineering Alignment (confirmed)

Discovery and planning interrogation were minimized on Kent's continuous-drive ruling. The lead ruled on Kent's behalf (2026-12-12), and no planning questions were opened:
- **Join owner:** `enroll advance` performs the first join, then `attach` owns every rejoin. See D-01 for how this meets the launch topology.
- **Hat choice is cut:** single hat per Windows client configuration (C-004).
- **Scope:** the spec's scope only, nothing from its roadmap list.
- **Lead preference (05:14Z):** one shared first-join implementation with attach. This is met by `Client.EnrollJoin` (R-02).
- **Spec correction (05:14Z):** "Python import" was removed from the roadmap list. Kent ruled drain-and-start-fresh, so import is out, not deferred. The correction is applied in this plan commit.

Invariants that shape the design: the [data model](data-model.md) invariants I-1 to I-7 (one join per conversation, no rejoin by enrollment, lead only by explicit choice, no self-approval, exact digest, bounded wait, no secrets out). Neither command adds a state, transition or event.

## Technical Context

**Language/Version**: Go 1.27.4 (`go.mod`)
**Primary Dependencies**: Go standard library and the existing `golang.org/x/sys/windows`. No dependency added, upgraded or removed.
**Storage**: unchanged. Reads and writes go through existing owners: the CLI bearer store (pending-join and session entries) and install's wake-file publisher. No new local file or store record.
**Testing**: `go test ./...` on the three-OS CI matrix (`.github/workflows/ci.yml:20-38`), including the real-controller acceptance tests in `internal/api` and the host-shell tests in `internal/install`. Also the slice-1 contract validator and vectors, and the `internal/buildgate` size, link and import gates. Windows ACL rows run in the existing Windows-only CI step (`ci.yml:636-650`).
**Target Platform**: Windows (primary), plus Linux and macOS, where both commands also work and are tested.
**Project Type**: single Go module and the `agent-bus` binary.
**Performance Goals**: `launch print` is local, under 1 s, and makes no network call. `enroll advance` uses at most 4 automatic join steps per run, and `--wait` polls at most 1 per second for at most 30 s.
**Constraints**:
- charter P2 (contracts before code), P3 (one writer) and P6 (one JSON document under `--json`);
- no new result codes, so the exact `internal/contract` budget is unchanged;
- the frozen attach contract is unchanged under D1;
- size caps rise only by the measured delta, with the reason, in the same commit;
- no live host changes (C-005).

**Scale/Scope**: 2 new local commands, 1 extracted helper in `internal/cli`, 1 extracted argv helper in `internal/launcher`, 2 refusal mappings in `internal/install`, 2 response schemas, 5 vectors, 4 new owning tests and 1 extended test.

## D-01 First-join order (open)

[NEEDS CLARIFICATION: D-01 first-join order — the printed launch line starts attach at Claude startup, so attach's first join runs before the agent can run enroll advance; choose D1 (either order, one shared writer) or D2 (attach defers its first join until enroll advance writes)] <!-- decision_id: 01M9MB4F585ZX9CBKNS94FQ5PH -->

**Why it is open.** The printed line loads the wake file as an MCP server, so Claude starts `agent-bus attach --conversation C` at launch. With neither a session nor a pending entry, attach sends its first `session.join` immediately after the MCP handshake (`internal/wake/supervisor.go:79-92,360-407`). The ruling's literal order, "`enroll advance` runs before the first `attach`", therefore can't hold in the normal flow unless attach changes. The spec's own edge case assumed attach would only start first in operator-only use.

**D1 (recommended): either order, one join.**
- Attach keeps its first (menu) join, unchanged.
- `enroll advance` pins the pending intent from `ReadConversation(C)` and answers the menu with `from_intent` and a scope through the same writer, `Client.EnrollJoin`.
- Attach already follows a CLI-created candidate through its pinned resume path. If `enroll advance` runs first instead, attach resumes its entry.
- FR-010's acceptance test ("an attach started after a pending advance must resume that join") holds as written.
- Cost: none in `internal/wake`. The spec's rule sentence would read "one join per conversation; `attach` owns every rejoin".
- Side effect: under both D1 and D2 the agent also sees attach's channel notifications. Under D1 that includes the menu, an estimated +150 tokens (see the P1 table).

**D2: attach defers.**
- Unseated attach with neither entry polls local state, with no bus write, until `enroll advance` writes the pending entry, then follows it.
- Cost: an amendment to the frozen attach contract (`docs/design/slice-1-contracts/surfaces.md` "First join"), an estimated +20–40 lines in `internal/wake` (58 headroom), updates to the existing first-join cases in `internal/api/attach_acceptance_test.go`, and one more concern (IC-07).
- Operator-only attach then needs a separate `session join`.

**Recommendation: D1.** It meets FR-010's measurable test and the lead's one-implementation preference, and leaves the frozen attach contract and the timing-sensitive Windows attach path (see #132) untouched. D2 buys only the literal ordering. **Tasks wait for the lead's ruling.**

## Charter Check

*GATE: checked before Phase 0 and re-checked after Phase 1 design. It passes except for the open D-01.*

| Charter requirement | Planning and design check |
|---|---|
| P1 deterministic core, judgment at the edge | Boundary detection, auto-choice, digest comparison and polling are deterministic in `enroll advance`. The agent keeps judgment for project and role choice and for reading instructions. See the [P1 table](#p1-agent-steps-and-token-estimates). |
| P2 contracts first | [contracts/](contracts/) holds versioned v1 drafts. IC-01 publishes the schemas, `surfaces.md` sections, 5 vectors and the `freeze.md` entry before any implementation. |
| P3 one writer | Pending-join entries: the CLI bearer store via `Client.EnrollJoin` only (R-02). Wake files: install's wake publisher only. Session entries and rejoin: unchanged, attach. |
| P4, P5 state machines, idempotency | No new states. Every write keeps the CLI's retry keys. A rerun converges by bearer-hash reuse (I-1). |
| P6 honest results | Only catalogued codes; `--json` prints exactly one document (NFR-002). Boundaries are `ok` with `data.boundary`, like `session.join` today. A changed digest is `acknowledgement_required`. |
| P8, P10 deep modules, seams | Two thin commands over existing owners. The argv shape is shared through `launcher.ProviderArgs`, so print-launch and the managed launcher can't drift. |
| P11 least privilege, no secrets | `launch print` reads no credential. `enroll advance` never prints a bearer, proof or nonce. Owner-only wake files with an actionable refusal. Tested with a planted-secret positive control. |
| P12 few dependencies | None added (R-07). |
| P16 deletion | See [P16](#p16-transitional-code-and-deletion-budget). |
| Review rule | Codex implements. Each WP review uses a different model, at the same tier or higher, one effort level lower (C-006). Post-plan: paula-patterns and debugger-debbie, plus the Codex post-plan checkpoint. Pre-merge: reviewer-renata, plus a Codex code review of the merged diff. Every brief names the security properties FR-004, FR-005, FR-006, FR-011 and FR-012, and quotes the lean posture block verbatim. |
| Lean rule | Two rounds per checkpoint. Rare cases go to known limitations (the `claude.cmd` shim, CRLF and long paths, same-user processes). The test budget below is fixed before work starts. |
| Public-repo hygiene | Fixtures and docs use `bus.example.test`, `<repo>/` and generic names. Run the hygiene check before pushing. |

The project charter tightens the lean posture (contracts first, black-box vectors) and does not relax it.

### P1 agent steps and token estimates

The P1 table and NFR-003 cover the participant agent inside the Windows conversation. Operator steps are human. Estimates are agent context tokens per step (command plus the output read). `I` is the role's instruction text, typically 300–1,500 tokens.

| # | Step | Who | Class | Tokens (est.) | In a no-choice run? |
|---|---|---|---|---:|---|
| O1 | `install configure` (once per account) | operator | mechanical | 0 (human) | — |
| O2 | `launch print`, paste the line | operator | mechanical | 0 (human); ~250 if a lead agent runs it for a worker | — |
| P0 | Attach channel notifications arrive (menu under D1, instructions) | passive | — | ~150 + I | yes (not a command run) |
| A1 | `enroll advance --conversation C` | agent | mechanical call, judgment reading the boundary | ~250 + I at the acknowledgement boundary | **run 1** |
| A2 | Choose a project, rerun with `--project P` | agent | judgment | ~400 | no |
| A3 | Choose a role, rerun with `--role R` (lead only here) | agent | judgment | ~400 | no |
| A4 | Approval or workspace wait: `--wait 30`, repeated | agent | mechanical | ~200 per run | no |
| A5 | Read the instructions and decide to acknowledge | agent | judgment | I (counted in A1) | yes (no extra run) |
| A6 | `enroll advance --conversation C --digest D` | agent | mechanical | ~200 | **run 2** |
| A7 | `attach --conversation C --channel-nonce N` from the channel prompt | agent | mechanical | ~120 | **run 3** |
| A8 | After a restart: confirm the channel again (A7) | agent | mechanical | ~120 | per restart |

A ready enrollment with no choice takes **3 agent command runs** (A1, A6, A7), within NFR-003's cap of 3, for about 720 + 2·I tokens including passive notifications (about 2,300 at I = 800). Each choice adds one run of about 400, and each approval poll about 200.

Mission delivery (agent tokens per action):

| Action | Class | Tokens (est.) |
|---|---|---:|
| Implement IC-01 / IC-02+03 / IC-04+05 / IC-06 (Codex) | judgment | 5,000 / 12,000 / 8,000 / 4,000 |
| WP review, first round, per WP (different model, one effort lower) | judgment | 3,500–5,000 |
| Post-plan review (2 agents plus Codex), per round, 2-round cap | judgment | 6,000 each |
| Pre-merge review (reviewer-renata plus Codex) on the merged diff | judgment | 8,000 each |
| Run tests and CI, measure sizes, advance workflow steps | mechanical | 0 for command execution |

### P16 transitional code and deletion budget

- **Transitional code: none planned.** Neither command carries a compatibility path or a temporary flag.
  - The existing `session join`, `governance inspect` and `governance acknowledge` commands stay as operator and fallback tools, not transitional code.
  - If D2 is chosen, the deferral is permanent behaviour, not transitional.
  - Any transitional code a WP finds necessary must name its owner (the lead) and a removal date before the 2026-12-18 merge. It is reported as an overrun in the lean audit.
- **Deletion budget:** 0 predecessor Python lines are touched or claimed here. The Python `restart --print` and enrollment flows retire with the Python bus at cutover (drain-and-start-fresh, 05:14Z), outside this mission. The net production deletion in this mission is the argv duplication removed by `launcher.ProviderArgs`.

## Test budget (NFR-006)

The layers are fixed before work starts:
- **contract vectors** (charter-mandated, P2) own shapes and usage refusals;
- **Go owning tests** own behaviour: 4 new, plus 1 extension;
- **existing owners** are ratcheted, not rewritten.

One owning test per behaviour, at one layer. Behaviour owned by a vector is not repeated in Go. Each new test is one top-level `Test` function whose table rows each name the risk they guard.

| Test | Layer and package | Owns | Risk it guards |
|---|---|---|---|
| **N1** `TestLaunchPrintViaHostShell` (new) | host shell, `internal/install` | FR-002, FR-003 (line), FR-004 [S] | The printed line hands the provider a different argv than intended: split, expanded or injected arguments; or a wrong `--session-id`/`--resume` selector or reference. It runs the line in PowerShell on Windows and `sh` elsewhere, against the Go test binary as a helper-process `.exe` stand-in. Rows: a new line with a minted reference; a resume line; a workspace containing a space, `$`, `'` and `’`; a wake path containing a space. |
| **N2** `TestLaunchPrintOutputHasNoSecrets` (new) | `internal/install` | FR-005 [S], NFR-002 | A bearer, registration secret or launch proof leaks into stdout or stderr, or `--json` emits more than one document. The fixture plants all three. Runs cover new, resume and an `unsafe_location` refusal, each with and without `--json`. **Positive control:** the same scanner finds the planted bearer in the fixture's bearer file. |
| **N3** `TestEnrollAdvanceBoundaries` (new) | real controller, CLI and attach (`internal/api`, `attachAcceptance`) | FR-009, FR-011 [S], FR-012 [S], FR-013, FR-014, NFR-003 | Rows: (a) a project with worker and lead open picks worker; (b) a project with only lead open stops at `role`, and an explicit `--role lead` joins as lead (positive control); (c) approval granted at 10 s under `--wait 30` stops at the next boundary, with a fake clock, and no `project.configure` or `session.cancel` is ever sent; (d) the policy is republished between show and `--digest`, giving `acknowledgement_required` with the new digest and no `governance.acknowledge`; (e) the no-choice path reaches readiness `ready` in exactly 3 agent commands; (f) lead and worker conversations on one client configuration show distinct sessions, digests and wake bindings in `wake status`; (g) all outputs are scanned for the planted bearer and nonce. |
| **N4** `TestEnrollAdvanceOneJoinPerConversation` (new) | real controller, CLI and attach (`internal/api`) | FR-008, FR-010 | A second join or membership is created. Rows: (a) the join reply is dropped after the write (intercept), and a rerun gives one intent and one membership; (b) attach started after a pending `enroll advance` resumes that join, with no unpinned `session.join`; (c) D1 only: attach first, then `enroll advance` adopts attach's menu intent and gives one membership. Under D2, row (c) becomes "attach waits, with no bus write". |
| **E1** `TestInstallACLWindows` (extend) | Windows CI, `internal/e2e` | FR-006 [S] | A permissive-DACL wake file, or a junction or reparse-point wake file, is accepted. New rows: both are refused with `unsafe_location` (`role` `wake_config`) by `install configure` and `launch print`, and a protected file is accepted. Creation ACLs are already owned here. |
| Ratchet, unchanged unless Windows CI fails | `internal/wake` | FR-001, FR-003, FR-007 [S] | `TestRestart` (no second membership across restart) and `TestLaunchReadinessKeepsChallengePrivate` (challenge never printed). The existing three-OS `go test ./...` run is FR-001's positive control. |
| Vectors | `docs/design/slice-1-contracts/vectors/cli-local.json` | NFR-001, NFR-002 | `cl-launch-new`, `cl-launch-resume`, `cl-launch-unsafe`, `cl-enroll-wait-range` (`--wait 31` gives `usage_invalid`; FR-013's range is owned here) and `cl-enroll-boundary`. |

**Must-cover security cases:**
- S1, PowerShell-literal argv: N1.
- S2, no secret in any output, with a positive control: N2, N3(g).
- S3, permissive or reparse wake file refused, protected accepted, on Windows: E1.
- S4, lead never auto-selected, with the explicit-lead positive control: N3(a,b).
- S5, no self-approval while waiting: N3(c).
- S6, exact-digest acknowledgement, with nothing sent on a changed digest: N3(d).
- S7, readiness challenge private: the existing ratchet.

## Size-gate impact (ESTIMATE, not measured)

Counts follow `countLines` in `internal/buildgate/gates_test.go`. Current figures were measured on 73c44b3 with `go test -run TestSizeGate ./internal/buildgate`. Additions are planning estimates. Caps rise only by the **measured** delta, with the reason, in the same commit.

| Component | Current / cap | Estimated net change | Projected | Action |
|---|---:|---:|---:|---|
| `cli` (`internal/cli` + `cmd/agent-bus`) | 7,199 / 7,199 (0 headroom) | +190 to +270 (`enroll advance` ~170–240, `EnrollJoin` extraction +5–10, two grammar rows +4, wiring +5–15) | 7,389–7,469 | raise the cap by the measured delta in the IC-03 commit |
| `install` | 8,268 / 8,469 | +90 to +140 (`launch print` ~80–120, refusal mappings +10–20) | 8,358–8,408 | within the cap |
| `launcher` (exact budget) | 797 / 797 | +2 to +6 (`ProviderArgs` extraction) | 799–803 | update the exact budget by the measured delta in the IC-04 commit |
| `wake` | 2,222 / 2,280 | 0 under D1 (+20 to +40 under D2) | 2,222 (2,242–2,262) | within the cap |
| `contract` (exact) | 1,354 / 1,354 | 0 (no new codes) | 1,354 | none |
| `platform`, `membership` | unchanged | 0 | — | none |

`cli` is the only cap expected to rise. Its estimate ran 2–4× low in earlier missions, so the measured delta, not this estimate, sets the new cap.

## Project Structure

### Documentation (this mission)

```text
kitty-specs/windows-attended-participation-01M9MAJF/
├── spec.md
├── plan.md
├── research.md
├── data-model.md
├── quickstart.md
├── contracts/
│   ├── launch-print.md
│   └── enroll-advance.md
└── decisions/DM-01M9MB4F585ZX9CBKNS94FQ5PH.md   # D-01 (deferred to the lead)
```

### Source Code (repository root)

```text
cmd/agent-bus/                  # wiring for the two local commands
internal/cli/                   # enroll advance; Client.EnrollJoin (shared first-join writer); grammar rows
internal/install/               # launch print; wake refusal mappings; render reuse
internal/launcher/              # ProviderArgs (shared provider argv)
internal/wake/                  # unchanged under D1 (D2: first-join deferral)
internal/api/                   # N3, N4 acceptance tests (attachAcceptance fixture)
internal/e2e/                   # E1 Windows ACL rows
internal/buildgate/             # measured cap updates
docs/design/slice-1-contracts/  # schemas/cli/*.response.schema.json, surfaces.md, vectors, freeze.md
README.md                       # "Windows attended participation (unaccepted)" and known limitations
```

**Structure Decision**:
- Enrollment orchestration goes in `internal/cli`, which owns the bearer store and `Client`.
- The launch line goes in `internal/install`, which owns the wake publisher and renderer.
- The argv shape goes in `internal/launcher`.
- No new package and no import-graph change: `install` already imports `cli` and `launcher`, and `cli` already imports `wake/instructions`.

## Complexity Tracking

No charter violation needs justification. The one cap raise, `cli`, follows the amendment rule: measured delta, reason, same commit.

## Implementation Concern Map

### IC-01 — Contracts first

- **Purpose**: Publish the v1 response schemas, the `surfaces.md` sections, 5 vectors and the `freeze.md` entry for `launch.print` and `enroll.advance` before any implementation (P2).
- **Relevant requirements**: NFR-001, NFR-002; the shapes for FR-002 to FR-014.
- **Affected surfaces**: `docs/design/slice-1-contracts/{schemas/cli,surfaces.md,vectors/cli-local.json,freeze.md}`, and the `install.configure` schema's `unsafe_location` role enum (`wake_config`).
- **Sequencing/depends-on**: D-01 ruling (wording of the enroll section); none otherwise.
- **Risks**: The vector harness may not drive attach confirmation. That is why vectors are limited to shape and refusal cases.

### IC-02 — Shared first-join writer

- **Purpose**: Extract `Client.EnrollJoin(ctx, C, scope, fromIntent)` on the `firstAttachJoin` mode and make `AttachJoin` call it. One first-join implementation and one pending-entry writer.
- **Relevant requirements**: FR-008, FR-010; C-003.
- **Affected surfaces**: `internal/cli/join.go`.
- **Sequencing/depends-on**: none.
- **Risks**: A behaviour change in attach's first join. The extraction must be byte-identical for `fromIntent == ""`. The existing attach acceptance suite is the guard.

### IC-03 — `enroll advance`

- **Purpose**: The resumable command in [contracts/enroll-advance.md](contracts/enroll-advance.md): boundary detection, auto worker, explicit lead, bounded wait, exact-digest acknowledgement, and the channel and ready report.
- **Relevant requirements**: FR-008, FR-009, FR-010, FR-011, FR-012, FR-013, FR-014; NFR-002, NFR-003.
- **Affected surfaces**: `internal/cli` (new file, grammar row, help), `cmd/agent-bus` wiring, `internal/buildgate` cli cap (measured).
- **Sequencing/depends-on**: IC-01, IC-02.
- **Risks**:
  - Interleaving with a running attach under D1. N4 owns this.
  - `--wait` must use the injectable clock so N3(c) is deterministic on Windows runners, which have known timing flakes (see #132).

### IC-04 — `launch print`

- **Purpose**: Mint or read the wake file and print the PowerShell (or POSIX) line using `launcher.ProviderArgs` and `shellCommand` quoting.
- **Relevant requirements**: FR-002, FR-003, FR-004, FR-005; C-002.
- **Affected surfaces**: `internal/install` (handler, `handlers.go`, `render.go` quoting reuse), `internal/launcher/child.go` (`ProviderArgs`), the `internal/cli/commands.go` grammar row, the `internal/buildgate` launcher exact budget.
- **Sequencing/depends-on**: IC-01.
- **Risks**: PowerShell native argument passing (R-03). N1 must use a real `.exe` stand-in, not a `.ps1`.

### IC-05 — Wake file hardening

- **Purpose**: An actionable `unsafe_location` (`role` `wake_config`, `path`) for a permissive or reparse wake file, and `busy` for a sharing violation during publication. Shared by `install configure` and `launch print`.
- **Relevant requirements**: FR-006; the spec edge cases on permissive files and Defender.
- **Affected surfaces**: `internal/install/wakeconfig.go`, `internal/e2e/install_acl_windows_test.go` (E1).
- **Sequencing/depends-on**: IC-01 (role enum).
- **Risks**: The Windows ACL test runs under the runner's admin token. Ordinary-user ACL acceptance stays manual, in the lead's native acceptance.

### IC-06 — Windows proof and docs

- **Purpose**:
  - Confirm the three-OS run of the attach suite and the new tests.
  - Label Windows attended participation **unaccepted** in the README and release notes until the lead's Office3 acceptance.
  - Record the known limitations.
- **Relevant requirements**: FR-001, NFR-005, NFR-007; C-004, C-005, C-007.
- **Affected surfaces**: `README.md`; release-note text; `.github/workflows/ci.yml` only if a new test needs an explicit Windows step (none is expected, since `go test ./...` covers them).
- **Sequencing/depends-on**: IC-03, IC-04, IC-05.
- **Risks**: Windows attach timing flakes (see #132). A recurrence is reported, not masked.

### IC-07 — Attach first-join deferral (only if D-01 = D2)

- **Purpose**: Unseated attach with neither entry waits, with no bus write, for the pending entry written by `enroll advance`.
- **Relevant requirements**: FR-010 (literal ordering).
- **Affected surfaces**: `internal/wake/supervisor.go`, `surfaces.md` "First join" (frozen-contract amendment), `internal/api/attach_acceptance_test.go` first-join cases.
- **Sequencing/depends-on**: IC-01, IC-02.
- **Risks**: Operator-only attach no longer joins by itself. The amendment needs the lead's sign-off.

## Known limitations

These carry no tests:
- single hat per Windows client configuration (C-004);
- same-user processes can read owner-only files (C-007, see #119);
- CRLF in pasted lines, very long paths and unusual consoles;
- a `claude.cmd` batch shim re-parses `% ^ & | < > !` in operator-chosen paths (R-03);
- the controller's Task Scheduler service token is unchanged.
