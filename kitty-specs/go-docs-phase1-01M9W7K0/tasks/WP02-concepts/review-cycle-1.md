---
affected_files: []
cycle_number: 1
mission_slug: go-docs-phase1-01M9W7K0
reproduction_command:
reviewed_at: '2026-12-15T08:10:45Z'
reviewer_agent: codex:gpt-6.1-sol:reviewer-renata
wp_id: WP02
---

# WP02 review, round 1

Reviewer: Codex CLI 0.177.4, model gpt-6.1-sol, read-only, 2026-12-15. Verdict: changes requested. Findings verified by the orchestrator.

1. **WP02-R1 — WRONG — plausible — `docs/concepts.md:111`**  
   **Finding:** “If no lead is live, it is held until one arrives” incorrectly includes `handover_uncertain`. That alert is dropped when no lead is live.  
   **Evidence:** `internal/manager/alerts.go:56–64` returns without storing it; `internal/manager/publish.go:109` excludes it from deferred publication.  
   **Suggested fix:** Limit the holding guarantee to the four work stall rules; state that handover uncertainty is relayed only to a currently live lead.

2. **WP02-R2 — WRONG — likely — `docs/concepts.md:117–118`**  
   **Finding:** The table restricts `delivery_stalled` and `assignee_gone` to going `gone` at lease expiry. Explicit leave and removal also trigger these alerts immediately.  
   **Evidence:** `internal/membership/sessions.go:303` invokes departure for leave; `internal/membership/remove.go:129–144` changes the session state and calls both stall hooks. `internal/messaging/stall.go:63–70` raises `delivery_stalled`; `internal/messaging/inactive.go:95–105` raises `assignee_gone`.  
   **Suggested fix:** Include leave and removal in both rows, and replace “At lease expiry” with “When the session expires, leaves or is removed.”

3. **WP02-R3 — WRONG — plausible — `docs/diagrams/d-where-definitions-live.svg:47`**  
   **Finding:** The caption says all “work” is refused without current acknowledgement. `work cancel` remains available, so this overstates the guard and disagrees with the precise command list in `docs/concepts.md:74`.  
   **Evidence:** `internal/messaging/work.go:36` registers cancellation; `internal/messaging/cancel.go:12–83` authorizes and performs it without `requireStanding`.  
   **Suggested fix:** Name the guarded operations: sends, replies, assign, begin, defer, finish and program access.

Both deliberate departures from the brief match the code. All four SVGs pass structural lint. File links and anchors resolve, allowing the accepted cross-WP exceptions; the issue link has the required relative form. No privacy findings.

VERDICT: changes requested.
