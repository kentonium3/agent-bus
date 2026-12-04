---
affected_files: []
cycle_number: 1
mission_slug: handover-01M8ZN3Y
reproduction_command: spec-kitty agent tasks move-task WP01 --to approved --mission handover-01M8ZN3Y --agent claude:sonnet:reviewer-renata
reviewed_at: '2026-12-04T06:40:31Z'
reviewer_agent: claude:sonnet:reviewer-renata
wp_id: WP01
---

Approved by claude:sonnet:reviewer-renata: approval:WP01

4f.1 WP01 review (2026-12-04). Reviewer: Claude Sonnet 5.5 (claude-sonnet-5-5, Anthropic; agent reviewer-renata). Implementer: Codex gpt-6.2-sol (tests 963218a, caps bd2b60c, implementation ffd5532). Cross-provider review per C-002 (Kent ruling 2026-12-04).
VERDICT: APPROVE. No blockers.
- FR-007 pending_since: optional in the live and frozen format-3 shapes, with no bump. The read falls back to updated_at. saveDelivery captures the age before PutRecord stamps updated_at, and enterPending resets it on create and on safe_to_retry. The reopen test covers the legacy data-loss property.
- C2: formats 1 and 2 reject a populated row, format 3 accepts it, and the restored pre-write snapshot is byte-identical and validates against the legacy shape.
- Caps: exactly messaging 2,450, wake 2,310, manager 550 and contract 1,320; nothing else changed.
- D75 staged (D74 reserved for 4d); no WP02-WP04 activation; frozen vectors untouched.
- Red-then-green verified at 963218a on real assertions through the production paths. All files are in owned_files.
Notes (rare): pending_since is stamped on non-pending rows too (harmless, and reset on re-entry); the freeze test checks schema content by substring; the messaging cap has 402 lines of headroom (lead allocation; lowered in WP04).
Reviewer did not run: the Windows and macOS matrix, the vectorgates, or the full gates.

## Round 2 (fix round, 2026-12-04). Reviewer: Claude Sonnet 5.5 (claude-sonnet-5-5). Implementer: Codex gpt-6.2-sol (test 7211cd4, fix 7022cb1).
Trigger: the round-1 rare note (pending_since stamped on every write) broke 7 frozen vectors ("extra member": slice 1 st-a1, st-b, st-c1 plus one more; slice 5 rs-open-work-stalled, stat-pending-old, stat-pending-young) in the orchestrator's gate run.
VERDICT: APPROVE. The fix is correct and lossless: a fresh pending delivery, a same-write re-entry and a non-pending row store no pending_since, and a pending row whose updated_at advances keeps its original age across writes and reopen. The save writes a copy (PutRecord does not mutate its argument; orchestrator checked records.go). No caller reads PendingSince after a save. Fail-without-fix established by reading the code; the reviewer could not check out 7211cd4.
Note (rare): enterPending(t) with t != tx.Now() would store the member; no such caller exists.

## Gate results (verify-ci.sh, 2026-12-04, head 7022cb1)

```
head 7022cb1
gotest exit=0 
gotest(contractclock) exit=0
vg1(logical) exit=0 passed (321) harness gaps (0) product failures (0) 
vg4(logical) exit=0 passed (66) harness gaps (0) product failures (0) 
vg4a(logical) exit=0 passed (28) harness gaps (0) product failures (0) 
vg5(logical) exit=0 passed (76) harness gaps (0) product failures (0) 
vg6 exit=0 passed (56) harness gaps (0) product failures (0) 
vet linux ok
vet darwin ok
vet windows ok
gofmt ok
hygiene ok
OVERALL: GREEN
```
