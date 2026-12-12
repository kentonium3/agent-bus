# Mission Review Report: program-messaging-01M9MAJM

**Reviewer**: Claude Opus 5.5 (claude-opus-5-5), read-only post-merge review
**Date**: 2026-12-12
**Mission**: `program-messaging-01M9MAJM`, "Program messaging parity"
**Baseline commit**: `98388b5`
**Merged commit**: `991e5d1` (squash), then status, retrospective and flatten commits on `feat/program-messaging`
**WPs reviewed**: WP01 to WP06, all `done`, none with a force count on its approval path.
**Posture**: lean-delivery@1 applied verbatim. Each finding is ranked likely, plausible or rare.

Recorded by the orchestrator from the reviewer's returned text. The reviewer ran read-only and did not write this file itself.

## Scope and method

- Read `spec.md` with every amendment and ruling (amendments win), `plan.md`, `tasks.md`, the six WP prompts, `acceptance-matrix.json`, the status log and review-cycle files. The mission diff against `98388b5` without `kitty-specs` touches 88 files. The reviewer also read the WP review reports and the T034, T037 and T039 evidence, which are held outside the repository.
- Code read in full:
  - messaging: `program_access.go`, `program_read.go`, and the program paths of `messages.go`, `deliveries.go`, `read.go`, `ack.go` and `instruction.go`;
  - governance: `notifyProgramChange`;
  - membership: `Authorize`;
  - wake: `poller.go`, `notify.go` and the `reply_to_bus` handler.
- Tree equivalence: `git diff 13d304cf 991e5d1 -- . ':!kitty-specs'` shows only the three WP06 files (`docs/agents/program-messaging.md`, `internal/cli/program_messaging_doc_test.go`, `internal/messaging/send_selector_test.go`). The joined-candidate gate (T039) therefore covers all merged product code.
- Re-run on the merged tree, all passing:
  - `gofmt -l .` (empty);
  - `go vet ./...`;
  - `go test -count=1` on messaging, governance, membership, wake, cli, storage, buildgate and contracttest;
  - the targeted `internal/api` tests (`TestProgramSendRollback`, `TestTransportTable`, `TestLongPoll*`, `TestRoutedOperationLogSchema`);
  - `contract-test validate` on slices 1, 4, 4a, 5 and 6, with errors=0 (vectors 340, 82, 29, 83 and 76).
- Not re-run: the real-binary vectorgates. For those the review relies on T039 on code-equivalent `13d304cf`.

## Gate results

| Gate | Result |
|---|---|
| Contract tests | PASS: validate errors=0; `go test ./internal/contracttest/...` ok |
| Real-binary vectorgates (T039) | slice-4 passed (82) with 0/0/0; 4a passed (29); 5 passed (76); 6 passed (56), 2 declared linux exclusions; slice-1 passed (335) with 1 failure |
| Architectural tests | PASS: buildgate caps and layering, `go vet`; every cap raised by its measured delta, with a reason |
| Cross-repo E2E | N/A. The NFR-005 upgrade run (9/9) and T039 stand in |
| Issue matrix | N/A |

The slice-1 failure was `rec-attach-rotation-lost` (step 9, timeout under host load). It is not a program vector, it passed 3/3 when rerun alone, and it belongs to an attach-timing class already seen on base `98388b5`. CI on the PR is the authority.

## FR coverage

| ID | Owning tests | Adequacy |
|---|---|---|
| FR-001 | `msg-program-kinds`, `msg-program-three-projects` | ADEQUATE |
| FR-002 | `msg-program-send-addressed`, `-three-projects`, `-address-refused`; `program_access_test.go` | ADEQUATE |
| FR-003 | `msg-program-room-wide`; `TestSendWithoutSelectorRefused` | ADEQUATE |
| FR-004 | `msg-program-address-refused` | ADEQUATE |
| FR-005 | `msg-program-history`, `TestProgramReadShape`, `ScanFrom` test | ADEQUATE |
| FR-006 | `msg-program-listen`, `msg-program-held-revoked` (mutant-verified) | ADEQUATE |
| FR-007 | `msg-program-reply` | ADEQUATE |
| FR-008 | `wake-program-event`, poller program case | ADEQUATE (RISK-3) |
| FR-009 | `TestReplyToBus` (fake client) | PARTIAL (RISK-2) |
| FR-010 | `TestReplyToBus`; `msg-program-reply`, `msg-program-replay` | ADEQUATE |
| FR-011 | `msg-program-replay`, `TestProgramSendRollback` | ADEQUATE |
| FR-012 | `msg-program-delivery-view` | ADEQUATE |
| FR-013 | `msg-program-access`, `msg-program-role-filter`, `program_access_test.go` | ADEQUATE |
| FR-014 | `msg-program-role-filter`, `governance/programs_test.go` | ADEQUATE (RISK-1) |
| FR-015 | `msg-program-isolation`; frozen `messaging.json` vectors | ADEQUATE |
| FR-016 | `TestProgramMessagingDocCommandsParse` | ADEQUATE (the notice check is a prefix match, rare) |

| NFR | Owning evidence |
|---|---|
| NFR-001 | Isolation, inbox, delivery-view, access, role-filter and held-revoked vectors; `ho-program-excluded`; `wake-program-event` |
| NFR-002 | Closed exact bodies; the exact wake sequence; `TestReplyToBus` asserts the derived key never appears |
| NFR-003 | `TestProgramSendRollback` |
| NFR-004 | `TestLongPollDeadlineWithEmptyResult`, `TestLongPollDeadline` (`program.read` case) |
| NFR-005 | The one-time T037 upgrade run, 9/9 (ruling PD-14) |
| NFR-006 | `TestFreezeRows`, the frozen ID list, T039. The only changed existing vector is `identity-lockout-class-agent`, under D83 |

## Drift findings

- **DRIFT-1 (rare).** `internal/contracttest/validate/validate_test.go` gained a Transport row for `GET /v1/program/read` (36 to 37) in WP01. No WP owned that file. The edit is mechanical and correct. No action.
- **DRIFT-2 (rare).** The planning text names `identity-lockout-all-routes` as the amended vector. Freeze row D83 and the code amend `identity-lockout-class-agent`, which is correct because `program.read` is an agent-class route. The planning text is stale. Correction recorded here.
- **DRIFT-3.** Product size overran: about +892 against +525 to +725. The lead accepted it, and the reasons are recorded per cap. Candidate for a later audit: the `eligible()` recheck in `internal/messaging/program_read.go:38-47`, whose false branch cannot be reached after `Authorize`.
- **DRIFT-4 (plausible, cheap).** Maintainer and operator limitations live only in `plan.md`. Fix: list them in the PR body.

## Risk findings

- **RISK-1 (plausible, configuration).** A project with no `role_filter` entry admits all of its roles, which is the contracted behaviour. A mistyped role admits nobody. Recommendation: add a cutover checklist line saying that for a leads-only program, every project gets `["lead"]`, confirmed with `program status`.
- **RISK-2 (rare).** `reply_to_bus` has not been exercised against the real keyed write path. Its key is fixed per (tool, session, decision id), so a second, different reply gets `retry_key_reused`. Recommendation: add one sentence to the agent doc pointing to `message reply` for a further reply, and make one manual call during the cutover rehearsal.
- **RISK-3 (plausible, accepted).** Pending program events are presented again on every rebind. This is documented, and agents should acknowledge with `message ack`.
- **RISK-4 (rare, process).** The WP05 cycle-2 record holds only the reopen note. The reruns are in the orchestrator's notes, and T039 covers the merged WP05.

Cross-WP: the admission predicate exists in three copies (agent-bus#173, cutover mission). `internal/buildgate/gates_test.go` was shared across lanes and reconciled by the WP05 reopen. No route or export was dropped.

## Security notes

- Namespace isolation: the `program:<id>` conversation makes every existing project check fail closed.
- Revocation is applied on every read and replay path, including each held-read snapshot. Handover and reconcile return `not_found` for program deliveries.
- Wake content is framed as data. A body cannot forge a header line. `meta` carries only `decision_id` and `delivery`.
- `reply_to_bus` replies only to the registered message, as the bound session, with a derived key that is never printed.
- `not_member` versus `not_found` reveals whether a program id exists (rare, documented).
- No credential, bearer, nonce or raw retry key appears in any new output path.

## Final verdict

**PASS WITH NOTES.** No blocking or likely finding is open.

Open items, all non-blocking:
1. Cutover checklist line for leads-only `role_filter` (RISK-1).
2. One doc sentence about further replies, plus a manual `reply_to_bus` call during rehearsal (RISK-2).
3. Maintainer and operator limitations in the PR body (DRIFT-4).
4. The D83 naming correction, recorded above (DRIFT-2).
5. Root-cause the attach-timing flakes. They occur on base too.
6. Cutover: agent-bus#173 and Go skill packaging (PD-9).

Reviewer: Claude Opus 5.5 (claude-opus-5-5), 2026-12-12
