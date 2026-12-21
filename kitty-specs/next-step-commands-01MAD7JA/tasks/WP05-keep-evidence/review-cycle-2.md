---
affected_files: []
cycle_number: 2
mission_slug: next-step-commands-01MAD7JA
reproduction_command:
reviewed_at: '2026-12-21T22:18:14Z'
reviewer_agent: codex:gpt-6.2-astra:reviewer-renata
wp_id: WP05
---

# WP05 review, round 2: changes requested

Reviewer: Codex gpt-6.2-astra, high effort, read-only, 2026-12-21.

1. **Blocker · plausible evidence loss.** A stale join can leave an earlier intent looking like a first join. A same-scope retry copies the old candidate’s `Intent` and can remove the original candidate. The stale-join fallback then clears `ReplacesSession` but keeps that inherited intent. If the fallback reply is lost, an acknowledgement for the old intent can be sent without a session or predecessor marker. If its reply is also lost, enrolment accepts the unmarked candidate as proof of a first join and deletes the journal on a definite replay refusal. The new stale-session test clears `Sessions` directly, leaving the candidate’s `ReplacesSession` intact, so it misses this path. **Smallest fix:** clear the inherited `Intent` in the same update that clears `ReplacesSession`. Let a successful base join supply the new intent. Exercise that transition in the existing retention test. [Candidate reuse](/home/kgale/src/agent-bus-w5/.worktrees/next-step-commands-01MAD7JA-lane-e/internal/cli/secrets.go:194) · [Stale-join fallback](/home/kgale/src/agent-bus-w5/.worktrees/next-step-commands-01MAD7JA-lane-e/internal/cli/join.go:417) · [Ownership check](/home/kgale/src/agent-bus-w5/.worktrees/next-step-commands-01MAD7JA-lane-e/internal/cli/enroll_recover.go:100)

2. **Blocker · rare evidence loss.** The late-marker check protects only a **refused** replay. In the accepted overlap, the original key can also return a successful continuity acknowledgement. `promote` accepts that response when the predecessor is present, and `finish` calls `settle` before `ReplayAttempt` returns to enrolment. That deletes both the journal and its predecessor. The late-marker regression always returns HTTP 409, so it catches the refusal case only. **Smallest fix:** recheck enrolment eligibility under the attempt lock, after acknowledgement retention and before dispatch can reach `finish`. Extend the overlap test with a successful continuity receipt and assert that the journal and predecessor survive. [Enrolment replay](/home/kgale/src/agent-bus-w5/.worktrees/next-step-commands-01MAD7JA-lane-e/internal/cli/enroll_recover.go:57) · [Continuity response handling](/home/kgale/src/agent-bus-w5/.worktrees/next-step-commands-01MAD7JA-lane-e/internal/cli/secrets.go:396) · [Successful settlement](/home/kgale/src/agent-bus-w5/.worktrees/next-step-commands-01MAD7JA-lane-e/internal/cli/attempts.go:509)

**First-join recovery and contract.** An attempt with no matching candidate at scan time is skipped. An ordinary lost first-join acknowledgement retains its original candidate and remains eligible. The API acceptance test checks that replay recovers the exact committed session and bearer without sending another join. Enrolment step 2 accurately describes the scan and refusal recheck, but its promise to leave earlier-session attempts for the operator is stronger than the implementation. The changes otherwise stay within WP05’s scope. [First-join acceptance test](/home/kgale/src/agent-bus-w5/.worktrees/next-step-commands-01MAD7JA-lane-e/internal/api/enroll_join_acceptance_test.go:188) · [Enrolment contract](/home/kgale/src/agent-bus-w5/.worktrees/next-step-commands-01MAD7JA-lane-e/docs/design/slice-1-contracts/surfaces.md:972)

**Verification.** I inspected `git diff b71c4092..HEAD`, commit `b27df62b`, the mission requirements, and the candidate, replay, and settlement paths. `git diff --check` and `gofmt -l` were clean. I attempted offline `go test` and `go vet` for `internal/cli`, `internal/api`, `internal/buildgate`, and `internal/contracttest/gates` with Go 1.27.4. Both stopped before execution because `/tmp/go-build…` was read-only. The findings are from source inspection. I did not run `internal/wake`.

changes requested
## Lead ruling (m-s1u8x2fiq34dhfbkcga7zwyq1s, 2026-12-21)

Fix finding 1: it is evidence loss. Accept finding 2: a successful replay settles the attempt under the frozen state machine; add a note that cites the state-machines.md attempt row. A narrow third round is approved, on fix 1 and the note only.
