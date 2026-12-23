---
affected_files: []
cycle_number: 2
mission_slug: seat-lifecycle-resume-01MAD34E
reproduction_command:
reviewed_at: '2026-12-22T01:27:11Z'
reviewer_agent: codex:gpt-6.2-astra:reviewer-renata
wp_id: WP02
---

Reviewer: Codex gpt-6.2-astra, effort high, 2026-12-21, round 2  
VERDICT: REJECT

- **B1 / A10 — fixed.** Case 2 omits project, role and workspace. Both retired sessions are eligible, so removing the conversation-equality check would allow a join where the vector requires `409 state_conflict`. Both sessions read back at incarnation 1 and subsequently resume with their original bearers. `join.json:20178,20187,20465,20549`
- **B2 — fixed.** The stale profile sends `session refresh` and must return exit 2, `session_retired`, and the exact enrol command. Swallowing the refusal fails the response assertion. Retrying with the base bearer fails the one-request assertion. The command executes, and the direct-join count and delayed newer-binding readback remain. `join.json:18417,18423,18447,18459,18559,19080`
- **B3 — fixed.** Actual revocation requires `401 unauthenticated`, credential recovery and `WWW-Authenticate: Bearer`. The index names WP08. `departures.json:805,815,822`, `contract-tests.md:302`
- **B4 — fixed.** The slice-4 fixture establishes a ready seat and a live same-role peer, then checks overdue assignment refusal and both roster projections. Package-local fixture resolution supports the placement. `seat-ready.json:1803,1927,2014,2074`, `preflight.go:128`
- **B5 — fixed but wrong.** The tie checks stage `none`, episode 0 and `clock_start == held_until`. Its zero-alert assertion queries the wrong store family. `commitment-ladder.json:8992,9027,9185`
- **S1 — fixed.** The reviewer leaves before the worker’s base bearer names its held conversation in the now-free reviewer role. `join.json:16751,16864,16872`
- **S2 — fixed.** `ses-remove-away` names WP08 and `cli-replay-not-ok` names WP09. `slice-1-contracts/contract-tests.md:156,315`
- **S3 — fixed.** The migration vector captures the gone reviewer’s format-4 deadline and requires that exact value on the same format-5 row. `store-migrate.json:2925,3233`
- **Note — fixed.** The coordination hand-in records both slice-4a additions. The D109 pin file adds only `dep-revoke`, and its digest matches. `status.events.jsonl:75` (coordination branch), `frozen-superseded-d109.txt:8`
- **A1 — correct.** The prose includes the away counter and limits ended sessions to `left` and `retired`. The vector verifies the original aged receipt survives a retention pass while its session remains away. `slice-5-contracts/surfaces.md:52,171,186`, `retention.json:2293,2296,2298`

### Findings

- **Blocker / plausible — `commitment-ladder.json:9185`.** `manager/alerts` excludes `commitment_abandoned` by schema. The zero count therefore passes even if the live lead receives a spurious abandonment message. Count `messaging/messages` filtered by `/alert/rule = commitment_abandoned` and `/alert/commitment = cm.w1`. `manager-alerts.schema.json:57`, `internal/manager/ladder.go:180`, `internal/messaging/messages.go:294`
- **Should-fix / plausible — A4 partly applied.** `work-away-no-alarm` now accepts either order and checks one stored alert per rule and target. Its sibling `work-assignee-gone` still requires `delivery_stalled` before `assignee_gone` for the same `held_until` transition. A contract-correct reversed publication still fails CI. Remove the positional requirement from those reads. `work-stall.json:6325,6357,6408,2397,2429,2894,2926`

Verification used read-only source inspection and saved gate results. The mutation outcomes above were traced from assertions, without executing modified implementations.
