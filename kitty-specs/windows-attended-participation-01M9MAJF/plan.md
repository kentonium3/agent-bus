# Implementation Plan: Windows attended participation and enroll advance

**Branch**: `kitty/mission-windows-attended-participation-01M9MAJF` → merges into `feat/windows-attended-participation` | **Date**: 2026-12-12 | **Spec**: [spec.md](spec.md)
**Input**: the approved spec (73c44b3, lead 05:14Z), the lead's planning rulings (below), and read-only research against 73c44b3 ([research.md](research.md)).
**Target**: merge before **2026-12-18** (lead, 05:14Z). Codex implements. Concerns are sized so each lands in about one Codex work package of a day or less.

## Summary

Windows participants join the Go bus the way they did on Python, by an attended, operator-started Claude. No Windows launcher is involved.

- **`agent-bus launch print`** prints one PowerShell line that starts a new conversation (`--session-id`) or resumes one (`--resume`) with the owner-only wake configuration loaded. It lives in `internal/install` beside the wake publisher and the existing PowerShell renderer, and makes no bus call.
- **`agent-bus enroll advance`** drives one conversation from no membership to ready. It stops only at a real boundary: a project or role choice, operator approval or workspace mapping, instructions to acknowledge, or channel confirmation. It writes joins only through the shared first-join writer, so a rerun or a concurrent attach converges on one join.
- **Hardening:** the wake configuration is already created owner-only on Windows (R-04). This mission makes its read refusal actionable, maps a Defender-style sharing violation to a retryable `busy`, and proves the path on Windows CI.

The one architecture decision, **D-01** (who performs the first join under the print-launch topology), was resolved as **D1** by the lead on 2026-12-12 (05:27Z). The plan was revised the same day for that ruling and for post-plan review round 1; see [Post-plan review](#post-plan-review-codex-gpt-61-sol-round-1).

## Engineering Alignment (confirmed)

Discovery and planning interrogation were minimized on Kent's continuous-drive ruling. The lead ruled on Kent's behalf (2026-12-12), and no planning questions were opened:
- **Join owner:** `enroll advance` performs the first join, then `attach` owns every rejoin. See D-01 for how this meets the launch topology. *Restated 05:27Z:* one join per conversation, and `attach` owns every rejoin, in either order.
- **Hat choice is cut:** single hat per Windows client configuration (C-004).
- **Scope:** the spec's scope only, nothing from its roadmap list.
- **Lead preference (05:14Z):** one shared first-join implementation with attach. This is met by `Client.EnrollJoin` (R-02).
- **D-01 ruling (05:27Z):** "D1 approved: either order, one join, one shared first-join implementation (Client.EnrollJoin used by attach and enroll advance), attach contract unchanged. My earlier ruling was about one writer, not order, so the restated rule (one join per conversation, attach owns every rejoin) keeps its intent. The plan must show a test where attach and enroll advance race on the same conversation and the server ends with exactly one pending intent and one membership (same bearer hash path), not only the sequential order." The race test is N4(d).
- **Spec correction (05:14Z):** "Python import" was removed from the roadmap list. Kent ruled drain-and-start-fresh, so import is out, not deferred. The correction is applied in this plan commit.

Invariants that shape the design: the [data model](data-model.md) invariants I-1 to I-7 (one join per conversation, no rejoin by enrollment, lead only by explicit choice, no self-approval, exact digest, bounded wait, no secrets out). Neither command adds a state, transition or event.

## Technical Context

**Language/Version**: Go 1.27.4 (`go.mod`)
**Primary Dependencies**: Go standard library and the existing `golang.org/x/sys/windows`. No dependency added, upgraded or removed.
**Storage**: unchanged. Reads and writes go through existing owners: the CLI bearer store (pending-join and session entries) and install's wake-file publisher. No new local file or store record.
**Testing**: `go test ./...` on the three-OS CI matrix (`.github/workflows/ci.yml:20-38`), including the real-controller acceptance tests in `internal/api` and the host-shell tests in `internal/install`. Also the slice-1 contract validator and vectors, and the `internal/buildgate` size, link and import gates. Windows ACL rows run in the existing Windows-only CI step (`ci.yml:636-650`).
**Target Platform**: Windows (primary), plus Linux and macOS, where both commands also work and are tested.
**Project Type**: single Go module and the `agent-bus` binary.
**Performance Goals**: `launch print` is local, under 1 s, and makes no network call. `enroll advance` sends at most 5 automatic requests per run (first join, menu answer, workspace re-send, acknowledgement and one reread; revised 2026-12-12), and `--wait` polls at most 1 per second for at most 30 s.
**Constraints**:
- charter P2 (contracts before code), P3 (one writer) and P6 (one JSON document under `--json`);
- no new result codes, so the exact `internal/contract` budget is unchanged;
- the frozen attach contract is unchanged (D1, lead ruling 05:27Z);
- size caps rise only by the measured delta, with the reason, in the same commit;
- no live host changes (C-005).

**Scale/Scope**: 2 new local commands, 1 extracted helper in `internal/cli`, 1 extracted argv helper in `internal/launcher`, 2 refusal mappings in `internal/install`, 2 response schemas, 5 vectors, 4 new owning tests and 1 extended test.

## D-01 First-join order (resolved: D1)

**Resolved 2026-12-12 05:27Z by the lead as D1** (decision `01M9MB4F585ZX9CBKNS94FQ5PH`, resolved through `spec-kitty agent decision resolve`; `decision verify` is clean). The final answer records the lead's note: one join per conversation, `attach` owns every rejoin, and a race test is required (N4(d)). The analysis below is kept as the record. D2 was not chosen, and IC-07 is dropped.

**Post-plan correction to D1 (F-04).** As first written, D1 let `enroll advance` send a *scoped* first join, which does not share a bearer with attach's unscoped one. Under the corrected D1, the first join is always the unscoped request attach sends, and scope is chosen only by answering that menu intent. See [contracts/enroll-advance.md](contracts/enroll-advance.md) (convergence rule).

**Why it was open.** The printed line loads the wake file as an MCP server, so Claude starts `agent-bus attach --conversation C` at launch. With neither a session nor a pending entry, attach sends its first `session.join` immediately after the MCP handshake (`internal/wake/supervisor.go:79-92,360-407`). The ruling's literal order, "`enroll advance` runs before the first `attach`", therefore can't hold in the normal flow unless attach changes. The spec's own edge case assumed attach would only start first in operator-only use.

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

**Recommendation: D1.** It meets FR-010's measurable test and the lead's one-implementation preference, and leaves the frozen attach contract and the timing-sensitive Windows attach path (see #132) untouched. D2 buys only the literal ordering. ~~Tasks wait for the lead's ruling.~~ Ruled D1, 2026-12-12 05:27Z.

## Charter Check

*GATE: checked before Phase 0 and re-checked after Phase 1 design. It passes. D-01 was resolved as D1 on 2026-12-12, and the gate was re-checked after post-plan review round 1.*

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
| ~~Implement IC-01 / IC-02+03 / IC-04+05 / IC-06 (Codex)~~ | judgment | ~~5,000 / 12,000 / 8,000 / 4,000~~ |
| Implement, re-estimated 2026-12-12 after review round 1: IC-01 / IC-02 / IC-03 / IC-08 / IC-04 / IC-05 / IC-06 (Codex) | judgment | 5,500 / 3,000 / 11,000 / 8,000 / 9,000 / 5,500 / 4,000 (total about 46,000, up from 29,000) |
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
| **N1** `TestLaunchPrintViaHostShell` (new) | host shell, `internal/install` | FR-002, FR-003 (line), FR-004 [S] | The printed line hands the provider a different argv than intended: split, expanded or injected arguments; or a wrong `--session-id`/`--resume` selector or reference. It runs the line in PowerShell on Windows and `sh` elsewhere, against the Go test binary as a helper-process `.exe` stand-in. Rows: a new line with a minted reference; a resume line; a workspace containing a space, `$`, `'` and `’`; a wake path containing a space. *Added 2026-12-12 (F-09, F-10):* a wake **file name** containing `$`, a backtick, `;` and `'`, asserting the exact received argv and that a canary file the injected text would create does not exist; CR or LF in the workspace gives `usage_invalid` with nothing printed; a relative `provider_program` is printed absolute and launches correctly after the directory change; and a workspace removed between print and paste stops the line, with the stand-in never started. |
| **N2** `TestLaunchPrintOutputHasNoSecrets` (new) | `internal/install` | FR-005 [S], NFR-002 | A bearer, registration secret or launch proof leaks into stdout or stderr, or `--json` emits more than one document. The fixture plants all three. Runs cover new, resume and an `unsafe_location` refusal, each with and without `--json`. **Positive control:** the same scanner finds the planted bearer in the fixture's bearer file. |
| **N3** `TestEnrollAdvanceBoundaries` (new) | real controller, CLI and attach (`internal/api`, `attachAcceptance`) | FR-009, FR-011 [S], FR-012 [S], FR-013, FR-014, NFR-003 | Rows: (a) a project with worker and lead open picks worker; (b) a project with only lead open stops at `role`, and an explicit `--role lead` joins as lead (positive control); (c) approval granted at 10 s under `--wait 30` stops at the next boundary, with a fake clock, and no `project.configure` or `session.cancel` is ever sent; (d) *(moved 2026-12-12, F-06)* the policy is republished after `enroll advance` reads it and before its acknowledgement reaches the server, through an intercept hook on `governance.acknowledge`. The server's committing refusal is followed by exactly one pinned reread, giving `acknowledgement_required` with the new digest and no second `governance.acknowledge`. In the same row, a `--digest` that differs from the presented one sends no acknowledgement; (e) the no-choice path reaches readiness `ready` in exactly 3 agent commands; (f) *(revised 2026-12-12, F-07)* lead and worker conversations on one client configuration show distinct sessions in `wake status` and distinct acknowledgements in `governance status --conversation C`, and a wake sent to each conversation is delivered on its own attach channel only; (g) all outputs are scanned for the planted bearer and nonce; (h) *(added 2026-12-12, F-05)* a conversation enrolled as worker, rerun with `--project P --role lead`, is refused with `state_conflict` and the unscoped command, with no request sent, and a scoped pending intent for another role is refused the same way. |
| **N4** `TestEnrollAdvanceOneJoinPerConversation` (new) | real controller, CLI and attach (`internal/api`) | FR-008, FR-010 | A second join, intent or membership is created, or a committed join is lost. Rows: (a) the join reply is dropped after the write (intercept), and a rerun gives one intent and one membership; (b) attach started after a pending `enroll advance` resumes that join, with no unpinned `session.join`; (c) attach first, then `enroll advance` adopts attach's menu intent and gives one membership. *Revised and added 2026-12-12 (lead D-01 ruling, F-04, F-01):* (d) **race (the lead's required test):** attach and `enroll advance --project P --role worker` start on one conversation. A barrier in the intercept holds each one's first `session.join` until both have arrived, so both have finished preparing before either dispatches, then releases them in reverse arrival order. A second barrier holds attach's pinned poll together with the menu answer. Asserts: every `session.join` for C carried one `bearer_sha256`; the server holds exactly one pending intent after each release; and after the acknowledgement there is exactly one membership for C, whose session entry's bearer hashes to that same value. *Added 2026-12-12 (post-plan review round 2, lead ruling 05:38Z):* (d2) **dispatch order:** the menu answer commits first and attach's unscoped first join is released after it, carrying the same `bearer_sha256`. Asserts the scoped intent stays current (not superseded), its ID is returned to attach, and no new intent is created. (d3) **negative control:** an unscoped join for C with a *different* bearer hash after the menu answer takes the existing path unchanged (a new intent that supersedes the scoped one, as today), so the adoption is keyed on the hash and widens nothing. (e) the **acknowledgement reply** is dropped after it commits, and a rerun replays the retained attempt and recovers the same session and secret, with no join sent and one membership. |
| **E1** `TestInstallACLWindows` (extend) | Windows CI, `internal/e2e` | FR-006 [S] | A permissive-DACL wake file, or a junction or reparse-point wake file, is accepted. New rows: both are refused with `unsafe_location` (`role` `wake_config`) by `install configure` and `launch print`, and a protected file is accepted. Creation ACLs are already owned here. *Added 2026-12-12:* a permissive-DACL **parent** and a **parent junction** are refused with `path` set to the parent (F-03); and a replacing publication while another handle holds the file open without share-delete gives `busy`, with the file's bytes unchanged (F-08; the strict writer's own property is owned by `TestWriteAtomicStrictRefusesOpenDestination`). |
| Ratchet, unchanged unless Windows CI fails | `internal/wake` | FR-001, FR-003, FR-007 [S] | `TestRestart` (no second membership across restart) and `TestLaunchReadinessKeepsChallengePrivate` (challenge never printed). The existing three-OS `go test ./...` run is FR-001's positive control. |
| Vectors | `docs/design/slice-1-contracts/vectors/cli-local.json` | NFR-001, NFR-002 | `cl-launch-new`, `cl-launch-resume`, `cl-launch-unsafe`, `cl-enroll-wait-range` (`--wait 31` gives `usage_invalid`; FR-013's range is owned here) and `cl-enroll-boundary`. |

**Must-cover security cases:**
- S1, PowerShell-literal argv: N1, including the wake file name's metacharacters, line-break refusal, an absolute executable and a stop on a failed directory change.
- S2, no secret in any output, with a positive control: N2, N3(g).
- S3, permissive or reparse wake file, or its immediate parent, refused, and a protected one accepted, on Windows: E1.
- S4, lead never auto-selected, with the explicit-lead positive control: N3(a,b).
- S5, no self-approval while waiting: N3(c).
- S6, exact-digest acknowledgement, with nothing sent on a changed digest: N3(d).
- S7, readiness challenge private: the existing ratchet.

## Size-gate impact (ESTIMATE, not measured; re-estimated 2026-12-12 after review round 1)

Counts follow `countLines` in `internal/buildgate/gates_test.go`. Current figures were measured on 73c44b3 with `go test -run TestSizeGate ./internal/buildgate`. Additions are planning estimates. Caps rise only by the **measured** delta, with the reason, in the same commit.

| Component | Current / cap | Estimated net change | Projected | Action |
|---|---:|---:|---:|---|
| `cli` (`internal/cli` + `cmd/agent-bus`) | 7,199 / 7,199 (0 headroom) | ~~+190 to +270~~ **+235 to +360**: `enroll advance` ~170–240; `EnrollJoin` with a `fromIntent` parameter +5–10 (F-02); acknowledgement-attempt lookup and replay +25–40 (F-01); scope check +10–20 (F-05); reread on the server's acknowledgement refusal +8–15 (F-06); unscoped first join +0–10 (F-04); grammar rows +4; wiring +5–15 | 7,434–7,559 | raise the cap by the measured delta in the IC-03 and IC-08 commits |
| `install` | 8,268 / 8,469 | ~~+90 to +140~~ **+107 to +175**: `launch print` ~80–120; refusal mappings +10–20; parent check +8–15 (F-03); strict publication +3–8 (F-08); absolute executable, stop on failed directory change, line-break check on the executable +6–12 (F-09) | 8,375–8,443 | within the cap on the estimate, with 26–94 lines left. At the historical 2× skew it breaches; then raise by the measured delta with the reason in the IC-04 or IC-05 commit |
| `launcher` (exact budget) | 797 / 797 | +2 to +6 (`ProviderArgs` extraction) | 799–803 | update the exact budget by the measured delta in the IC-04 commit |
| `wake` | 2,222 / 2,280 | 0 (D1 ruled; D2 not chosen) | 2,222 | none |
| `contract` (exact) | 1,354 / 1,354 | 0 (no new codes) | 1,354 | none |
| `membership` | 5,228 / 5,232 (measured 06108e9) | +1 to +3 (round 2 join fix, IC-08) | 5,229–5,231 | within the cap on the estimate; if the measured delta breaches it, raise by that delta with the reason in the IC-08 commit |
| `platform` | unchanged | 0 | — | none |

`cli` is the only cap certain to rise. `install` may rise too: the review folds added about 17–35 lines, which leaves little margin under the cap. Estimates ran 2–4× low in earlier missions. At that skew, `cli` could grow by +470 to +1,400, and the measured delta, not this estimate, sets each new cap. These are flagged estimates, not commitments.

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
└── decisions/DM-01M9MB4F585ZX9CBKNS94FQ5PH.md   # D-01, resolved D1 by the lead 2026-12-12
```

### Source Code (repository root)

```text
cmd/agent-bus/                  # wiring for the two local commands
internal/cli/                   # enroll advance; Client.EnrollJoin (shared first-join writer); grammar rows
internal/install/               # launch print; wake refusal mappings; render reuse
internal/launcher/              # ProviderArgs (shared provider argv)
internal/wake/                  # unchanged (D1)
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
- **Sequencing/depends-on**: none (D-01 ruled D1, 2026-12-12). *Added 2026-12-12:* the schemas carry `state_conflict` for a scope mismatch, `unsafe_location` with the parent path, and the absolute `executable`. *Added 2026-12-12 (round 2, lead 05:38Z):* `surfaces.md` (session.join reuse rules) gains one sentence: an unscoped join whose `bearer_sha256` equals a pending scoped intent's prospective hash returns that intent instead of superseding it; a different hash is unchanged. The `freeze.md` entry names this.
- **Risks**: The vector harness may not drive attach confirmation. That is why vectors are limited to shape and refusal cases.

### IC-02 — Shared first-join writer

- **Purpose**: Extract `Client.EnrollJoin(ctx, C, scope, fromIntent)` on the `firstAttachJoin` mode and make `AttachJoin` call it. One first-join implementation and one pending-entry writer. *Corrected 2026-12-12 (F-02):* `EnrollJoin` is `Client.join` with a `fromIntent` parameter and keeps `boundJoinRequest`, so `WithLaunch` binding, launch ID and proof are preserved. It does not call bare `joinRequest`.
- **Relevant requirements**: FR-008, FR-010; C-003.
- **Affected surfaces**: `internal/cli/join.go`.
- **Sequencing/depends-on**: none.
- **Risks**: A behaviour change in attach's first join. The extraction must be byte-identical for `fromIntent == ""`. The existing attach acceptance suite and the managed-launch attach tests are the guard.

### IC-03 — `enroll advance`

- **Purpose**: The resumable command in [contracts/enroll-advance.md](contracts/enroll-advance.md): boundary detection, auto worker, explicit lead, bounded wait, exact-digest acknowledgement, and the channel and ready report. *Added 2026-12-12:* the scope check (F-05) and one reread on the server's acknowledgement refusal (F-06). N3 owns them. Convergence and recovery moved to IC-08.
- **Relevant requirements**: FR-008, FR-009, FR-010, FR-011, FR-012, FR-013, FR-014; NFR-002, NFR-003.
- **Affected surfaces**: `internal/cli` (new file, grammar row, help), `cmd/agent-bus` wiring, `internal/buildgate` cli cap (measured).
- **Sequencing/depends-on**: IC-01, IC-02.
- **Risks**:
  - Interleaving with a running attach: IC-08 and N4 own this.
  - `--wait` must use the injectable clock so N3(c) is deterministic on Windows runners, which have known timing flakes (see #132).

### IC-04 — `launch print`

- **Purpose**: Mint or read the wake file and print the PowerShell (or POSIX) line using `launcher.ProviderArgs` and `shellCommand` quoting. *Added 2026-12-12 (F-09, F-10):* make the `LookPath` result absolute and version-check that exact path; stop the line on a failed `Set-Location`; refuse line breaks in the executable path. N1 rows cover them.
- **Relevant requirements**: FR-002, FR-003, FR-004, FR-005; C-002.
- **Affected surfaces**: `internal/install` (handler, `handlers.go`, `render.go` quoting reuse), `internal/launcher/child.go` (`ProviderArgs`), the `internal/cli/commands.go` grammar row, the `internal/buildgate` launcher exact budget.
- **Sequencing/depends-on**: IC-01.
- **Risks**: PowerShell native argument passing (R-03). N1 must use a real `.exe` stand-in, not a `.ps1`.

### IC-05 — Wake file hardening

- **Purpose**: An actionable `unsafe_location` (`role` `wake_config`, `path`) for a permissive or reparse wake file, and `busy` for a sharing violation during publication. Shared by `install configure` and `launch print`. *Added 2026-12-12:* on Windows, check the existing immediate parent with `platform.CheckOwnerOnly` (F-03). Publish replacements with `platform.WriteAtomicStrict`, so `busy` always means unchanged (F-08).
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
- **Sequencing/depends-on**: IC-03, IC-04, IC-05, IC-08 (IC-08 added 2026-12-12).
- **Risks**: Windows attach timing flakes (see #132). A recurrence is reported, not masked.

### IC-07 — Attach first-join deferral (dropped: D-01 = D1, 2026-12-12)

- **Purpose**: Unseated attach with neither entry waits, with no bus write, for the pending entry written by `enroll advance`.
- **Relevant requirements**: FR-010 (literal ordering).
- **Affected surfaces**: `internal/wake/supervisor.go`, `surfaces.md` "First join" (frozen-contract amendment), `internal/api/attach_acceptance_test.go` first-join cases.
- **Sequencing/depends-on**: IC-01, IC-02.
- **Risks**: Operator-only attach no longer joins by itself. The amendment needs the lead's sign-off.

### IC-08 — Convergence and recovery (added 2026-12-12)

- **Purpose**: The two `enroll advance` paths that post-plan review found missing, plus one server-side join fix:
  - the first join is always the unscoped request attach sends, and scope is chosen only by the menu answer, so overlapping attach and `enroll advance` share one bearer and one intent (F-04, the lead's D-01 race requirement);
  - a retained `governance.acknowledge` attempt for `C` is replayed before any other write, so a lost acknowledgement reply recovers the same session and secret (F-01);
  - *(added 2026-12-12, post-plan review round 2, lead ruling 05:38Z)* **late unscoped join adopts the same-hash scoped intent.** In `internal/membership/join.go` (the pending-intent reuse loop, lines 184-185 at 06108e9) an unscoped request reuses a pending intent only when that intent is also unscoped or `offered`. A late attach first join, released after `enroll advance` has answered the menu, therefore falls through to `newJoin` and supersedes the scoped intent (`join.go:316-319`). Fix: an unscoped request whose `bearer_sha256` equals a pending scoped intent's prospective hash adopts that intent (`pendingJoinResult`). A different hash keeps the existing path. Same bearer hash is the same writer, so this widens nothing.
- **Relevant requirements**: FR-008, FR-010; C-003.
- **Affected surfaces**: `internal/cli` (`enroll advance` file; a lookup of unsettled attempts by operation and conversation over the existing attempt journal); `internal/membership/join.go` (reuse condition, about +1 to +3 lines); `internal/api` N4 rows (d), (d2), (d3) and (e) with the intercept barrier.
- **Sequencing/depends-on**: IC-02, IC-03.
- **Risks**: The barrier row must not rely on sleeps, because Windows runners have known timing flakes (#132). The barrier counts arrivals at the intercept and releases on count, not on time. The attempt lookup reads the journal only; a new writer would break C-003.

**WP sizing (re-estimated 2026-12-12, estimate):** 7 concerns (IC-07 dropped, IC-08 added), each about one Codex day or less. The critical path is IC-01 → IC-02 → IC-03 → IC-08 → IC-06, about 4.5 Codex days. IC-04 and IC-05 run in parallel after IC-01. With tasks starting 2026-12-13, that leaves about one day of review and CI slack before the 2026-12-18 target. The margin is thin: one rejected review round on IC-03 or IC-08 consumes it.

## Known limitations

These carry no tests:
- single hat per Windows client configuration (C-004);
- same-user processes can read owner-only files (C-007, see #119);
- CRLF in pasted lines, very long paths and unusual consoles;
- a `claude.cmd` batch shim re-parses `% ^ & | < > !` in operator-chosen paths (R-03);
- the controller's Task Scheduler service token is unchanged;
- *(added 2026-12-12, F-03)* only the wake file's immediate parent is checked, on Windows only. Ancestors above it are not checked. On POSIX the parent is not checked, so existing Linux wake directories such as a 0755 directory are not refused during cutover.

## Post-plan review (Codex gpt-6.1-sol, round 1)

2026-12-12. Reviewer: Codex gpt-6.1-sol, read-only, one effort level lower (findings file kept with the worker's evidence, outside the repository). Fold by architect-alphonso (Claude Opus 5.5). This is round 1 of the two-round cap. Each finding was checked against the code at f83ad54 before folding. **None was rejected: all ten reproduced as described.** Triage follows the lean posture: fold likely findings, and those touching security or data; fold plausible ones only as wording or a row.

| ID | Triage | Verified against | Disposition | Where folded |
|---|---|---|---|---|
| F-01 lost acknowledgement reply | likely | `membership/join.go:88-95,121` (`checkJoinHash` refuses a minted hash); `acknowledge.go:200` (`mint`); `cli/join_test.go:123-145` (`ReplayAttempt`) | **Folded.** Replay the retained acknowledgement attempt for C before any other write (I-9) | contract step 2; IC-08; N4(e) |
| F-02 extraction drops launch binding | likely | `cli/join.go:23-33,59-69` (`boundJoinRequest`, `WithLaunch`); `membership/join.go:115-119` | **Folded.** `EnrollJoin` keeps `boundJoinRequest`; existing managed-launch tests own the regression | R-02 correction; IC-02; contract preamble |
| F-03 parent DACL and junction | plausible, **security** | `install/wakeconfig.go:95-106` (`makeParents` uses `os.Stat`); `platform/owner_windows.go:108-116,144-146` | **Folded**, Windows-only, using the existing `platform.CheckOwnerOnly` on the immediate parent. POSIX and ancestors go to known limitations, to avoid refusing existing Linux wake directories | R-04; IC-05; launch-print contract; E1 rows |
| F-04 overlapping mixed-scope first joins | plausible (it is the lead's race case) | `cli/secrets.go:182-212` (reuse needs a matching scope or `from_intent`); `membership/join.go:180-190,210` | **Folded.** The first join is always unscoped and scope is set only by the menu answer (corrected D1). A barrier row spans preparation and dispatch | contract convergence rule; I-1; IC-08; N4(d) |
| F-05 requested scope ignored | likely | contract steps 1 and 3 as drafted | **Folded.** Local scope check refuses with `state_conflict` and the unscoped command (I-8) | contract step 0; spec edge case; N3(h) |
| F-06 policy change after the read | plausible | `membership/acknowledge.go:129-137` (committing `choice_required`, no policy in the payload) | **Folded cheaply.** One pinned reread, then `acknowledgement_required`; N3(d) moved between read and write | contract step 5; N3(d) |
| F-07 `wake status` lacks digest and binding | likely | `status/wake.go:94-98`; `core/types.go:182-194`; `governance status [conversation:C]` at `cli/slice2.go:7` | **Folded.** FR-014 reworded to `governance status` plus delivered wakes; `wake status` is not expanded | spec FR-014 and US-4; N3(f) |
| F-08 `busy` after mutation | plausible, **data** | `platform/atomic_windows.go:49-56,72-91` (`replaceOpenFile` renames, then flushes) | **Folded.** Replacement uses `WriteAtomicStrict`, so `busy` means unchanged | R-04; IC-05; launch-print contract; E1 row |
| F-09 relative provider path, `;` continues | plausible | `launcher/child.go:276`; `cli/config.go:23` (`provider_program` unconstrained) | **Folded cheaply.** `filepath.Abs` after `LookPath`, version-check that path, stop the line on a failed directory change | R-03; IC-04; launch-print contract; N1 rows |
| F-10 N1 misses the injection boundary | plausible | N1 rows as drafted; `install/render.go:48-70` | **Folded cheaply.** Wake file name with `$`, a backtick, `;` and `'`; line-break refusal row | N1 rows |

**Test budget after the fold:** still 4 new owning tests (N1–N4) plus 1 extension (E1), within NFR-006. Rows were added to existing tests and no new test was created: N1 +4, N3 +1 with 2 rows revised, N4 +2 with 1 row revised, E1 +3.

**Codex's D1-versus-D2 verdict** ("prefer corrected D1") agrees with the lead's ruling. The correction is F-04 plus F-01.

## Post-plan review round 2

2026-12-12. Round 2 of the two-round cap found one defect, fixed on the lead's ruling (05:38Z): a late unscoped attach join with the same bearer hash superseded the scoped intent `enroll advance` had just created by answering the menu (`internal/membership/join.go:184-185`, falling through to `newJoin` at `join.go:316-319`). **Folded:** the same-hash unscoped join adopts the pending scoped intent; a different hash keeps the existing path. Owned by IC-08, with the contract sentence in IC-01 and N4 rows (d2) and (d3). The test budget is unchanged (rows, not tests). The cap is reached; any further finding goes to the lead.
