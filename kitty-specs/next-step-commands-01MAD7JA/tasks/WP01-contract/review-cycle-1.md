---
affected_files: []
cycle_number: 1
mission_slug: next-step-commands-01MAD7JA
reproduction_command:
reviewed_at: '2026-12-21T21:53:16Z'
reviewer_agent: codex:gpt-6.2-astra:reviewer-renata
wp_id: WP01
---

# WP01 review, round 1: changes requested

Reviewer: Codex gpt-6.2-astra, high effort, read-only, 2026-12-21.

1. **Blocker · plausible security failure.** The state machine says that a reply naming a work request gets a `work finish` command containing the request ID. It omits the recipient check that the slice-1 contract requires. An implementation following this passage could confirm that a guessed request ID exists by returning a command to a caller who never received the request. Qualify the sentence so only the caller holding the delivery gets the command. Other callers get `reply_target_invalid` with a null command. [state-machines.md:477](/home/kgale/src/agent-bus-w5/.worktrees/next-step-commands-01MAD7JA-lane-a/docs/design/state-machines.md:477) · [surfaces.md:1190](/home/kgale/src/agent-bus-w5/.worktrees/next-step-commands-01MAD7JA-lane-a/docs/design/slice-1-contracts/surfaces.md:1190)

2. **Blocker · likely on ordinary retries.** Required vector case 1 says `forbidden`, `busy` and `uncertain` keep “the same next step” immediately after defining that step as null for `membership_changed`. A client following this wording would omit the retry command on `busy`, contrary to the vector. Replace “the same next step” with “the command to re-run `--attempt <attempt>`.” Carry the local `membership_changed` exception into the two remaining blanket replay statements in the state machine. [contract-standard.md:762](/home/kgale/src/agent-bus-w5/.worktrees/next-step-commands-01MAD7JA-lane-a/docs/design/contract-standard.md:762) · [cli.json:754](/home/kgale/src/agent-bus-w5/.worktrees/next-step-commands-01MAD7JA-lane-a/docs/design/slice-1-contracts/vectors/cli.json:754) · [state-machines.md:732](/home/kgale/src/agent-bus-w5/.worktrees/next-step-commands-01MAD7JA-lane-a/docs/design/state-machines.md:732) · [state-machines.md:785](/home/kgale/src/agent-bus-w5/.worktrees/next-step-commands-01MAD7JA-lane-a/docs/design/state-machines.md:785)

**Verified.** Structural comparison against `723027e0` found no changed `ignore` entries across all six vector files. The frozen-field exception pins exact replacements at named steps, including the separately pinned governance vector. The changed vectors compare exact commands after template expansion, so the old command strings would mismatch. The D111 pin matches. The program-address rule gives `relates_to` precedence and returns null. Enrolment step 2 skips both a journal-scoped session and a continuity predecessor file, including an unreadable one, before choosing the newest candidate.

**Ran.** `git diff --check` and `gofmt -d` were clean. Both slice validators, `go test ./internal/contracttest/...`, and `go vet ./internal/contracttest/...` stopped before execution because Go could not create `/tmp/go-build…` on the read-only filesystem. I could not independently verify a red-to-green run. I did not run the expected later-package wake mirror or binary vectorgate checks.

changes requested