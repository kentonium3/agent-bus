---
affected_files: []
cycle_number: 1
mission_slug: next-step-commands-01MAD7JA
reproduction_command:
reviewed_at: '2026-12-21T22:54:13Z'
reviewer_agent: codex:gpt-6.2-astra:reviewer-renata
wp_id: WP03
---

# WP03 review, round 1: changes requested

Reviewer: Codex gpt-6.2-astra, high effort, read-only, 2026-12-21.

1. **Blocker · rare, security-relevant.** An optional assignee lookup can reveal that a hidden session exists. An unknown ID gets `request_invalid` with `'<assignee>'`. For an existing foreign or departed session, `Members.Session` also reads its last wake notification. If that record has an unreadable timestamp, `visibleAssignee` propagates the error and the API returns `internal_error`. The caller can distinguish the two IDs. The smallest fix is to leave the assignee as a placeholder whenever this optional lookup fails and return the original wrong-kind refusal. Add one lookup-error row to the existing refusal table. [messages.go:432](/home/kgale/src/agent-bus-w5/.worktrees/next-step-commands-01MAD7JA-lane-c/internal/messaging/messages.go:432) · [readiness.go:49](/home/kgale/src/agent-bus-w5/.worktrees/next-step-commands-01MAD7JA-lane-c/internal/status/readiness.go:49)

2. **Note · plausible regression.** The finish command is correctly behind the recipient check, but the owning test uses a *discussion* for its nonrecipient case. Moving the request-specific finish branch above the recipient check would disclose a work request and still pass this test. Change that existing row from `discussion.ID` to `request.ID`, keeping `otherID`, `reply_target_invalid`, and the empty command. This covers the mission’s explicit security case with no additional test. [messages_test.go:435](/home/kgale/src/agent-bus-w5/.worktrees/next-step-commands-01MAD7JA-lane-c/internal/messaging/messages_test.go:435)

3. **Note · rare limitation.** A valid conversation reference can start with `--`. For a conversation named `--help`, the returned `--conversation --help` makes the CLI display help. Record this as a shared command-builder limitation for WP02. The CLI already accepts `--conversation=--help`. [shapes.go:17](/home/kgale/src/agent-bus-w5/.worktrees/next-step-commands-01MAD7JA-lane-c/internal/membership/shapes.go:17) · [grammar.go:41](/home/kgale/src/agent-bus-w5/.worktrees/next-step-commands-01MAD7JA-lane-c/internal/cli/grammar.go:41)

`authorize` is untouched. Only `message.send` registers `Explain`. It runs after successful authorization and before the grant check, performs reads only, and does not renew the lease. A related message gets no program-send command. The builders receive no subject or body text. The removal preview uses the caller’s conversation, and the operator form is unchanged.

**An ordinary project publish cannot hit the new missing-recipient error.** `MarkStale` loads each live recipient, skips missing sessions, and hands the selected IDs to the notifier in the same transaction. The program notice’s format string and arguments are byte-identical to the base. [standing.go:167](/home/kgale/src/agent-bus-w5/.worktrees/next-step-commands-01MAD7JA-lane-c/internal/membership/standing.go:167) · [publish.go:187](/home/kgale/src/agent-bus-w5/.worktrees/next-step-commands-01MAD7JA-lane-c/internal/governance/publish.go:187)

**Verification.** I reviewed `f4bc7911..4c985f30`, ran `git diff --check` and `gofmt -l`, and independently counted the three build-gate limits. All matched exactly — membership 5,530, messaging 3,719, and API 2,151. The gate edit is justified. The WP04/WP05 files came from coordination history. The changed positive assertions compare full commands against literals that differ from the base implementation.

I attempted the four-package test run and `go vet` with cached Go 1.27.4. Both stopped before execution because `/tmp/go-build…` was read-only. I did not independently reproduce the pre-change failures, full-suite result, or vectorgate results. No files were edited.

changes requested
Orchestrator: fix 1 and 2. Finding 3 is the limitation recorded in research.md R-7; no change.
