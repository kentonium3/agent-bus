---
affected_files: []
cycle_number: 1
mission_slug: join-from-session-01MAMWND
reproduction_command:
reviewed_at: '2026-12-25T00:15:09Z'
reviewer_agent: codex
wp_id: WP06
---

# WP06 review, cycle 1: rejected

Reviewer: Codex gpt-6.2-astra, medium effort, read-only, 2026-12-24. The implementer was Fable 5.2 (different vendor). Triage against the review bar is by the orchestrator, lab-worker-b, on Claude Opus 5.5. Codex's raw output is in ~/agent-notes/agent-bus-go-p5/join12/codex-review-WP06.out.

## Fix these (they meet the bar)

1. **The busy retry delay is lost.** Location: internal/cli/agent_register.go:19. A normal `busy` reply from identity.register is returned under install.configure with `retry_after_seconds: 0`. That breaks the shared response schema and tells the caller to retry immediately.
   - Fix: keep the validated refusal's retry delay, and any contract fields that apply. Still drop paths and other refusal data, as deviation 4 intended.
   - Test: add a `busy` reply with a nonzero delay to TestConfigureAgentsRegisters and assert the outer JSON carries the delay.

2. **An operator's rc or skill edit made during registration is overwritten (data loss).** Location: internal/install/alias.go:70 and :111, internal/install/agentskills.go:140 and :220. The rc and old skill are read before registration and replaced after it.
   - Fix, smallest that works: just before each replace, re-read the target. If the rc changed since the snapshot, refuse the alias write with the existing rc_file refusal; the operator re-runs. If the skill changed, back up the bytes actually being replaced, not the earlier snapshot.
   - Don't add descriptor binding or a TOCTOU-proof directory walk. That is beyond the bar.
   - Test: use the existing registration fixture to change the rc and the skill between the snapshot and the write. TestAliasOnlyWithFlag owns the rc case (assert the operator's edit survives) and TestConfigureAgentsBacksUp owns the skill case (assert the backup holds the replaced bytes).

3. **Check this, and fix only if it is real.** Location: internal/install/agentskills.go:172. Codex says an existing backup with the expected name but different contents is overwritten.
   - If the 12 hex digits in `<provider>-<12hex>.md` come from the backed-up content, a same-name file normally holds the same bytes. Then reuse a verified match, refuse a mismatch with the existing skill_backup refusal, and record the rest as a limit.
   - If the name does not come from the content, make it so (or refuse on an existing file) so a prior backup is never overwritten.
   - A leftover first backup after a later refusal is harmless; it is a known limit, not a fix.

## Known limits (record them, no change, no new test)

- Overlap and containment compare path spellings. A Claude config root linked to the Codex root, or a trust-root path that aliases an existing SKILL.md, is not detected. Rare.
- The skill-backups directory gets no link or ownership check of its own, and a client state dir placed inside a provider skills tree passes. Rare.
- `--wake-config` naming the same file as a skill destination is not refused. Rare operator error.
- A checked directory swapped for a link between the check and the write is not caught (already deviation 2).
- registration_command names claude_code on a Codex-only install (contract literal).
- Text output keeps the data dump and adds lines (additive contract).
