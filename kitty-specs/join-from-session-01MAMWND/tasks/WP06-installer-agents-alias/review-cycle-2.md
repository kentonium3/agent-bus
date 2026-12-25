---
affected_files: []
cycle_number: 2
mission_slug: join-from-session-01MAMWND
reproduction_command:
reviewed_at: '2026-12-25T00:39:22Z'
reviewer_agent: codex
wp_id: WP06
---

# WP06 review, cycle 2: rejected

Reviewer: Codex gpt-6.2-astra, medium effort, read-only, 2026-12-24. Raw output: ~/agent-notes/agent-bus-go-p5/join12/codex-review-WP06-r2.out. Lead ruling m-5g2lctw3jmigfc22e7om3390sp: fix both, one more round.

Codex confirmed every round-1 fix and the Office4 layout guard.

## Fix these

1. **The final SKILL.md entry is followed and read without checking it.** Location: internal/install/agentskills.go:221 and :236. This touches credential handling. The re-read after registration follows a final SKILL.md that is a symlink, and ignores read errors. A link swapped in during registration can copy the file it points at into skill-backups, then get replaced by a regular file. A new skill edit that was made unreadable can be lost.
   - Fix: Lstat the final entry just before the replace. Refuse a non-regular entry, and refuse a failed read of an existing file, with the existing skill refusal. Write nothing at that target, and don't follow the link.
   - Test: one red-then-green test in TestConfigureAgentsBacksUp. Use the registration fixture to swap SKILL.md for a link to a sentinel "credential" file mid-run. Assert a refusal, no backup containing the sentinel, and that the link is still a link.

2. **The refusal text is wrong after a late write failure.** Location: internal/cli/render.go:249. Every skill refusal says "nothing was written". That is false when the skill write fails after the config and the registration are already written, for example on a full disk or with fix 1's late refusal.
   - Fix: reserve "nothing was written" and the replace-the-link advice for the preflight refusal. A late refusal gets wording valid at that stage, saying that the registration and client config are in place, and that a re-run is safe once the cause is fixed. No new test is needed beyond asserting the wording where fix 1's test already reaches it.
