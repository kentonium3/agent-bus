---
affected_files: []
cycle_number: 1
mission_slug: declared-waits-01MACX25
reproduction_command:
reviewed_at: '2026-12-22T00:35:55Z'
reviewer_agent: codex
wp_id: WP04
---

# WP04 review cycle 1 — Codex gpt-6.2-astra (high), 2026-12-21. Implementer Fable 5.2. VERDICT: REJECT

Fold the three blocking (likely) findings. Notes are recorded for the cleanup issue, not this cycle.

**Blocking findings**

1. **Likely — expiry and failure notify only the lead.** When a worker’s last wait expires or its dependency fails, the worker gets no inbox message. `Raise` calls the existing stall hook, whose publisher addresses the lead alone. **Answer to open question 1: no.** A stall the holder can discover through `work.read` does not satisfy US1 scenario 3 or FR-005. Deliver the wait-triggered `inactive` alert once to each distinct holder and lead. Update the existing `work-wait` expiry and failure steps to check both inboxes. They currently check the lead’s inbox and the holder’s read projection. [inactive.go:91](/home/kgale/repos/agent-bus/.worktrees/declared-waits-01MACX25-lane-d/internal/messaging/inactive.go:91) · [publish.go:79](/home/kgale/repos/agent-bus/.worktrees/declared-waits-01MACX25-lane-d/internal/manager/publish.go:79) · [US1 scenario 3](/home/kgale/repos/agent-bus/.worktrees/declared-waits-01MACX25-lane-d/kitty-specs/declared-waits-01MACX25/spec.md:67)
2. **Likely — meeting a wait leaves the previous inactive episode open.** Let a request go inactive, declare a wait without sending progress, then report its event. `met` and `cleared` both call `Resume`, which changes the activity timestamp only on a local copy. `work.read` still shows the old stall immediately after the report. A full silent window later, the old episode key suppresses the new alert. FR-009 says meeting the wait closes the episode. Give `met` its progress semantics: persist the event time, clear the old stall, advance the episode, and arm from the event under the last-hold rule. Exercise this sequence in `work-wait`. [waits.go:449](/home/kgale/repos/agent-bus/.worktrees/declared-waits-01MACX25-lane-d/internal/manager/waits.go:449) · [inactive.go:59](/home/kgale/repos/agent-bus/.worktrees/declared-waits-01MACX25-lane-d/internal/messaging/inactive.go:59) · [FR-009](/home/kgale/repos/agent-bus/.worktrees/declared-waits-01MACX25-lane-d/kitty-specs/declared-waits-01MACX25/spec.md:148)
3. **Likely — clearing an already-inactive request changes its reported stall onset.** **Answer to open question 2: keeping the episode and deduplicating its alert is correct under FR-007.** The defect is that when the resumed timer fires, `stallInactive` overwrites `stall.since` before the manager deduplicates the alert. The holder then sees a new onset while the episode’s alert retains its original time. Preserve the original `since` when the same inactive episode is already recorded. [inactive.go:83](/home/kgale/repos/agent-bus/.worktrees/declared-waits-01MACX25-lane-d/internal/messaging/inactive.go:83) · [alerts.go:87](/home/kgale/repos/agent-bus/.worktrees/declared-waits-01MACX25-lane-d/internal/manager/alerts.go:87) · [work-read-facts contract](/home/kgale/repos/agent-bus/.worktrees/declared-waits-01MACX25-lane-d/docs/design/slice-1-contracts/contract-tests.md:779)

