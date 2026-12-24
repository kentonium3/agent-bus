# Research: Seat restart and adoption (vertical slice 2)

Facts were read at main 94058895 (MAIN, with mission B) and at the mission C land ref d542d516 (C). Two read-only research passes ran on 2026-12-23, and the key points were checked by hand.

## R-1 Base

- **Decision**: specify against main plus C. Implement after C lands on main, then rebase.
- **Rationale**: the C ref doesn't contain mission B's landing (5c2179a7 isn't an ancestor, and there's no `internal/membership/resume.go`). On C, sessions are never `away`, and there's no resume window on the server. C's CLI was written for B's refusals.
- **Alternatives considered**: merging main into a slice-2 branch now. Rejected: C's own final PR does that merge.

## R-2 Why restart fails today

- **Lease still live.** `decideStart` (C `internal/cli/start_decision.go:46-63, 190-199`) skips the auto-stop when no reboot was seen and the bound session is `idle` or `working`. It refuses `could_not_check` with the next step `session stop --seat S --launch L --epoch N`. A provider killed a minute ago leaves exactly that state.
- **Gone only.** `resumeSeat` (MAIN `internal/membership/seat_join.go:18-65`) matches only `State == "gone"`. An `away` session, or one retired by rule within the window, fails with `state_conflict`, never B's `session_retired`.
- **Removed.** C's CLI answers a deliberate retirement with `state_conflict` naming `seat add … --seat <new>` (`start_decision.go:335-351`).
- **Decision** (revised in round 1): AD-2, AD-3, AD-5, AD-6 and AD-7.

## R-3 Probe safety (A1)

- **How the probe works.** The terminal probe runs `tmux -S $HOME/.ab-tmux/bus has-session -t =ab-<launch>` through the launch child (C `internal/launcher/backend.go:127-161`).
- **When it reads absent.** Only on exit 1 with "can't find session", "no server running" or "error connecting (No such file)", or when the recorded boot id differs from the current one (`seat_evidence.go:167-169`). A different HOME gives an endpoint mismatch, which reads `unknown` (`child.go:191-194, 344-345`).
- **No PID.** Terminal launches record no provider PID. `ProcessIdentity` is used only for attended launches (`seat_evidence.go:157-165`; `seat_attempt.go:565`).
- **Decision**: AD-4 and KL-1, a known limit, per the lead's ruling (m-dumnvqgipwzjopjoqoerjhej6e). A PID would need reading the pane PID at dispatch, recording it in the journal and probing it, about 30–40 lines.

## R-4 Rejoin, credentials and the launch profile

- **What B's rejoin needs.** A Session principal for the same agent and conversation (MAIN `join.go:47-70`). It replaces the session credential and revokes the old one (`join.go:609`; `identity/credentials.go:224-243`).
- **The launch profile.** It is `<launch HOME>/.ab-tmux/agent-<hex16 sha256(origin\0hat\0title)>/agent-bus`. It holds a copy of the launch account's base credential, the session entries and the launch material (C `launch_child.go:85-174`). A resume launch requires a session entry for the conversation there.
- **No operator rotation.** No operator operation rotates a given session's credential. `identity.renew` (Base or Session) rotates the caller's own credential.
- **Settled in round 1.** `identity.renew` refuses a gone session (`session_expired` before the handler runs), and an away session that renews becomes live (MAIN `api/pipeline.go:308-370`, `membership/sessions.go:244-263`). So rotation at adoption is done by the adoption transaction itself (S1, AD-10).

## R-5 Adoption

- **Same agent.** A hand-joined session's bearer lives in the default client profile, and its agent is that profile's base credential's agent. That is the same agent as the seat's launch profile on the same account (`launch_child.go:155-174`).
- **Three blocks today.**
  - The launch profile has no session entry.
  - `joinLaunch` requires a Session principal.
  - `resumeSeat` requires a launch-bound intent.

  Also, `configureSeat` accepts a joined conversation only for `attended` (C `seats.go:348-357`).
- **Rerun.** Adoption checkpoints like `seat add` (`provision.json`). The credential step reruns from where the entry is:
  - in the source only: move it;
  - in both: delete the source;
  - in the target only: renew if not yet renewed.
- **Decision** (revised in round 1): AD-8 to AD-14. agent-bus#330 is closed as superseded (A4).

## R-6 Size estimate (NFR-002), revised after round 1

These are non-test Go lines added, measured against merged main plus C. Every cap at the C ref is at its limit, so caps are raised only by measured deltas in the owning commit.

| Slice | Component | Estimate |
|---|---|---:|
| Restart | `internal/membership` (release to away, disposition, B-rule resume, expected conversation) | 85 |
| Restart | `internal/cli` (auto-stop, follow disposition, recovery step, help) | 50 |
| Restart | `internal/wake` (launch-bound join first) | 35 |
| Restart | round 2: restart release helper, replacement-base check, eligibility recheck (membership); new reservation vs. current binding (wake) | +60 |
| **Restart total** (after round 2) | | **230** |
| Adoption | `internal/membership` (adoption transaction with proof and rotation, adopted resume, ownership checks) | 110 |
| Adoption | `internal/install` (adoption path, checkpoint steps) | 120 |
| Adoption | `internal/cli` (flags, workspace reference check, profile write, `--provider-exited`) | 105 |
| **Adoption total** | | **335** |

Owning tests, one per risk:
- restart: claims kept across a restart; an away session resumes through the launch join; the disposition is followed; fresh doesn't overwrite a newer conversation;
- adoption: the old bearer is refused; a non-operator is refused; the wrong owner is refused; the secret field is never rendered or logged; a live session is untouched; `--provider-exited` never bypasses a seat that has a launch record.

## R-7 Revocation

- **What revoke does.** `identity.revoke` retires every session of the agent as deliberate (MAIN `identity/ops.go:149-173`; `presence.go:165-188`). `renew` refuses a revoked credential, and `register` always creates a new agent.
- **Decision** (revised in round 1): AD-7. Revocation returns `recover`, with the credential-recovery next step. After registration, the next start gets `fresh`.

## R-8 Post-plan review round 1 (Codex gpt-6.2-astra, high, 2026-12-23)

Verdict REJECT: 9 blockers, 1 should-fix and 1 note, in `slice2/postplan-r1.md` (orchestrator notes). Dispositions, confirmed by the lead (m-lhtnei6f0jfmt0xc2prjqetzwr):

| # | Finding | Disposition |
|---|---|---|
| 1 | The release made the session gone and stalled its claims | Folded: AD-3 releases to away through B's `lapse`; R1 claims before the kill |
| 2 | Attach refreshes an away session in place and skips the launch join | Folded: AD-5 |
| 3 | The client recomputes B's window; the revoked path was unclear; R4 kept the provider alive | Folded: AD-6 disposition; AD-7 recover; quickstart R4 kills first |
| 4 | Move-then-renew can't rotate at stopped adoption (`renew` refuses a gone session; an away session goes live) | Folded: S1, AD-10 (lead D1) |
| 5 | Operator authority and session ownership | Folded: AD-9; locked `0600` writes; compare before delete |
| 6 | Adoption confused with a launch binding; a hand-started provider has no journal | Folded: AD-11 target via `session.seat`; AD-13 `--provider-exited` (lead D2 (a)) |
| 7 | The workspace path can't be recovered; the checkpoint could return another conversation's line | Folded: AD-8 `--workspace` required, checked against the reference; AD-14 |
| 8 | Contracts incomplete; the runner needs every case | Folded: IC-01 and IC-05 surfaces; the adoption case moves out of `entry-restart` |
| 9 | Estimate omitted work | Folded: R-6 revised (restart 170, adoption 335) |
| 10 | A fresh start could overwrite a newer conversation (clause b) | Folded: AD-7 `expected_conversation` |
| 11 | A renamed session or moved pane | Note: added to KL-1 |

## R-9 Post-plan review round 2 (Codex gpt-6.2-astra, high, 2026-12-23; last round)

Verdict REJECT. Round-1 findings 7 and 11 are closed, and the others are partly closed. In `slice2/postplan-r2.md`.

Folded (restart):
- new finding 1: the stored deadline key, plus a restart-only helper (AD-3);
- new finding 2: a new reservation vs. the current binding (AD-5);
- new finding 3: server-first fresh after re-registration, with B's in-window refusals kept (AD-6, AD-7);
- round-1 finding 10: the eligibility recheck in the transaction (AD-7).

Adoption findings 4 to 7, and adoption's share of 8 and 9, change the adoption credential protocol. They are held for the lead's scope decision before folding (m-lhtnei6f0jfmt0xc2prjqetzwr scope guard). Two were verified against source: the proposed proof `SHA-256(bearer)` is the credential lookup key (MAIN `identity/issuer.go` `bearerHash`), and `lapse(at)` deletes the lease key at `at` (MAIN `expiry.go:155-170`).

## R-10 Adoption design as of round 1 (deferred to agent-bus#338; lead ruling m-kb1rtrgku9000s60w5rmab65w9, 2026-12-23)

Kept as input for agent-bus#338. **Not** a design for this mission. Round-2 findings 4 to 7 (`slice2/postplan-r2.md`) apply to it.

- **AD-8 Command (Q1; round 1, finding 7).** The adoption command is `seat add --project P --role R --conversation C --workspace W`. `--workspace` is required for adoption: a hand join records only a reference hash of the canonical workspace root (`cli/join.go:152-166`).
  - The CLI checks W against the recorded reference. A mismatch refuses `workspace_mismatch`.
  - A missing `--workspace` refuses `choice_required`, with the exact rerun `seat add … --conversation C --workspace <path>`.
- **AD-9 Authority and ownership (round 1, finding 5).**
  - Adoption runs with the operator credential and calls `seat.configure` as operator **before** any local credential change.
  - The CLI reads the source session entry for C from the default client profile and checks that it names exactly this bus (origin, hat, trust root), this project and role, and this machine's base agent and provider.
  - The server checks the same against the stored session: it must be unseated, and of the seat's project, role and agent.
  - A non-operator caller is refused `forbidden`, and the wrong owner `state_conflict`. Both are catalogued.
- **AD-10 Rotation at adoption, S1 (D1; round 1, finding 4).**
  - **The server call.** For a session that isn't live, the adoption `seat.configure` call carries `adopt: {session, proof}`. The proof is the SHA-256 of the old session bearer, which proves possession. In **one server transaction** it:
    1. checks the proof against the stored credential hash;
    2. records the seat (terminal, conversation C, workspace W, approval), with `session.seat = seat` and `bound_session` left unset (AD-11);
    3. rotates the session credential (`ReplaceSession`), leaving presence, state and claims unchanged, so the old bearer is revoked at once;
    4. returns the new bearer **once** in `adopted_credential`.
  - **The schema.** That field is marked secret (`"x-secret": true`), never logged, never in diagnostics or checkpoints, and never rendered in text output. The text output stays one launch line.
  - **The CLI write.** The CLI writes the new bearer only to the seat's launch profile `bearers.json`. It initializes that profile's base first, writes owner-checked, locked and `0600`, and then deletes the source entry, only if it still equals the entry read.
  - **A live session** gets no rotation at adoption, because rotating would cut off the running provider. The seat is recorded and `start --seat S` refuses `session_live` (AD-13). Its credential step runs at the first `start --seat S` after the provider has stopped, through the same transaction, called by start. Until then the old provider keeps access: known limit KL-5.
  - **Security property, named in the post-plan and pre-merge reviews:** once adoption's credential step has run (at adoption, or at the first start for a live session), only the seat's launch profile holds a usable credential for that session. The `adopted_credential` field is secret, returned once, never logged and never rendered.
- **AD-11 Adoption target, not a launch binding (round 1, finding 6).**
  - Adoption records the target as `session.seat = seat` only. `bound_session`, the reservation and readiness are untouched, so the first launch redeems normally (`seat_join.go:78-86, 229-244`).
  - `resumeSeat` accepts that adopted session (no launch-bound intent) once, for the seat's first launch. A successful launch-bound rejoin then binds it through `bindSeat`, as for any seat.
- **AD-12 No new store format.** `session.seat`, the seat's conversation and backend, and the credential hash all exist. `expected_conversation`, `adopt` and `adopted_credential` are request and response fields, not stored ones.
- **AD-13 Exit proof for a seat with no launch record (D2 (a)).** An adopted seat with no launch journal starts only when its session is gone or retired. An away or live session refuses `could_not_check` with the next step `start --seat S --provider-exited`.
  - The flag declares that the provider has exited. With it, start proceeds for an away session (rotation, then launch).
  - It never bypasses the gone or retired check on a seat that has a launch record, and it never overrides `session_live` for a live lease.
- **AD-14 Checkpoint (round 1, finding 7).** `provision.json` pins the adoption mode and the requested conversation in the recipe. An adoption of C2 never returns the completed line of C1 (`install/seatadd.go:119-129`). A rerun resumes from the recorded step:
  - configured but not rotated: rotate;
  - rotated but the seat profile not yet written: refuse `could_not_check` with an operator recovery step, because the new credential was returned once;
  - written: delete the source.
