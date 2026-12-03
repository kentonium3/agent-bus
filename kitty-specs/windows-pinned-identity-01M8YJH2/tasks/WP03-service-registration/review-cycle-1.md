---
affected_files: []
cycle_number: 1
mission_slug: windows-pinned-identity-01M8YJH2
reproduction_command: spec-kitty agent tasks move-task WP03 --to approved --mission windows-pinned-identity-01M8YJH2 --agent claude:sonnet:reviewer-renata
reviewed_at: '2026-12-03T21:08:04Z'
reviewer_agent: claude:sonnet:reviewer-renata
wp_id: WP03
---

Approved by claude:sonnet:reviewer-renata: approval:WP03

WP03 review (Claude Sonnet, reviewer-renata, 2026-12-03). Security property: swap/TOCTOU detection on Windows.
Implementer: claude:opus (tests 1f6b409, fix 0f416d0). Reviewer independent.
VERDICT: APPROVE. No blockers.
- RegisteredBusRoots captures with CaptureIdentity. Both verified opens and the stat fail through unpinned(), which reports and returns the error, and repair maps that to unsafe before the walk. The owner-only shortcut re-captures and errors after a swap. Per-record report-and-exclude is unchanged. Hook hygiene is correct. Controls go through the real install.repair and assert the walk. The fixtures assert equal owner, DACL and contents with a different ID.
Notes: (plausible) the owner-only shortcut recheck has no test, because the fixtures keep the DACL owner-only; (rare) unpinned() now also reports non-swap open failures on Windows, which is harmless; (rare) A-B-A in the shortcut is an accepted non-goal.
The legacy red is inferred from the code, pending Windows evidence on PR #130.

Windows evidence: red at 1f6b409 (both registration swap arms fail, controls pass); green at 44826ae (internal/service ok on Windows, including the folded owner-only shortcut test). Unrelated in the same job: TestCompactRehearsal (internal/e2e) message.send 15 s timeout in the load phase.
