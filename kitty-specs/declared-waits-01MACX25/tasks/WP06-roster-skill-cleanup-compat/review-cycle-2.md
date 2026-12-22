---
affected_files: []
cycle_number: 2
mission_slug: declared-waits-01MACX25
reproduction_command:
reviewed_at: '2026-12-22T04:49:07Z'
reviewer_agent: codex
wp_id: WP06
---

# WP06 review cycle 2 — Codex gpt-6.2-astra (high), 2026-12-21. VERDICT: REJECT (round 2 of 2; the lean cap is reached)

**Blocking finding**

1. **Likely — the Waits skill tells a session agent to run an operator command.** On `renewal_limit`, the frozen response names `operator` in `data.capability`, tells the caller to ask for help, and supplies `wait renew --project …`. The revised instruction says “run it.” Without `--conversation`, the CLI selects the operator bearer. Replace that sentence with “Follow `next_step.text`. If it asks for the operator, pass the supplied command to the operator.” The deadline, declared-ref, `met`, and subject-read guidance agree with the vectors. All nine Waits examples parse. [Skill instruction](/home/kgale/repos/agent-bus/.worktrees/declared-waits-01MACX25-lane-f/internal/install/skills/agent-bus/shared.md:142) · [Frozen refusal](/home/kgale/repos/agent-bus/.worktrees/declared-waits-01MACX25-lane-f/docs/design/slice-1-contracts/vectors/wait-end.json:490) · [CLI bearer selection](/home/kgale/repos/agent-bus/.worktrees/declared-waits-01MACX25-lane-f/internal/cli/attempts.go:242)


Orchestrator: fold exactly the reviewer's replacement sentence plus the 'For an external wait' qualifier. With the cap reached there is no third review round; the orchestrator verifies the diff and records an arbiter approval.
