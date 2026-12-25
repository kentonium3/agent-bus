---
affected_files: []
cycle_number: 1
mission_slug: join-from-session-01MAMWND
reproduction_command:
reviewed_at: '2026-12-25T02:12:12Z'
reviewer_agent: claude::reviewer-renata
wp_id: WP07
---

# WP07 review, round 1: REJECT

Reviewer: reviewer-renata on Claude Opus 5.5, 2026-12-24 (implementer: Claude Fable 5.2; different model, same vendor).
Reviewed: lane-g 318d7b5c (code identical at b0eae2fb; the later commits touch only status files). Owned-file diff d48ad27b..318d7b5c on internal/buildgate/gates_test.go: empty, as the hand-off says.

## Required fix (meets the review bar)

**Issue 1 (likely): CI repository hygiene fails on this tree.** `go run ./cmd/hygiene` exits 1 (re-run by the reviewer in the lane worktree):

    internal/cli/claude_test.go:163: api_token
    internal/install/agentskills_test.go:213: api_token
    internal/install/agentskills_test.go:359: api_token
    exit status 1

The secret_assignment detector flags test sentinel values assigned to secret-like names. CI runs this step on every Linux PR run (.github/workflows/ci.yml, step `hygiene`), so the PR is red as it stands. Normal operation reaches it.

Fix, per the lead's ruling m-0di6dlh2qpmbxgpipcvy5mq60k (2026-12-24, sanctioned and dated out-of-map edit for WP07): rename the sentinel values so they start with `example-`. Rename only; no detector change, no exception list entry, no other edit.
- internal/cli/claude_test.go:161-163 (the three values in the `sentinels` map; WP04's file).
- internal/install/agentskills_test.go:213 (`operator` and `secret` consts) and :359 (`credential` const) (WP06's file).

Check after the rename: `go run ./cmd/hygiene` exits 0; `gofmt -l .` is empty; `go test -p 16 -count=1 ./internal/cli ./internal/install` is green; record the edit in the hand-off and in report section 8 as WP07's out-of-map edit with the ruling id. The range form (`--range origin/main..HEAD`) still reads the older commits (627dc42, 8ebd615, c9fb3b3, a388b98, 8055bc4, d48ad27); report section 6.0 already says it passes only if the landing squashes. Keep that sentence, and re-run the range scan on the landed branch head before calling CI green.

## Report wording fixes (pr-report.md, outside the repo; the lead edits)

- **Section 4, first table row (known deviation 6, plausible).** "The agent is registered when the registration secret is given." The scratch run (home/steps/22-o4-default.json) passed no secret and got `registration: missing` with `registration_command` `agent-bus identity register --registration-secret-file <FILE> --provider claude_code --model <MODEL>`. State the outcome seen: "Succeeds without a registration secret: `registration: missing`, and the output gives the register command to run next. With the secret it registers (section 6.3, line 1)."
- **Section 3 (plausible).** "Kent chooses which of the three sites to change" contradicts "At each site, replace ..." and the lead's three-site edit (lines 285, 300, 302). Drop the sentence, or say all three sites change.
- **Section 9 (rare).** WP07's reviewer: "reviewer-renata on Claude Opus 5.5, 2026-12-24, round 1 REJECT (hygiene)", then the round-2 result.

Checked and correct in the report: all nine T042 items present; the Office4 "decline --alias" note; the three-site edit with `/home/kgale/agent-bus-go/install/current/agent-bus claude "$@"`; the --continue / bare --resume words match quickstart section 5; the CLAUDE_CONFIG_DIR once-per-tree rule with the command form and the linked-tree refusal.

## Verified (no action)

- Caps: TestSizeGate re-run, measured = cap for launcher 1543 (exact), install 10906, cli 12641. Sums from the row comments: launcher 1330+213; install 10422+48+383+32+21; cli 12375+143+7+31+64+15+6. Each equals the measured count. membership, wake, contract, platform unchanged.
- gofmt clean. `go test -p 16 -count=1 ./internal/cli ./internal/install ./internal/buildgate ./internal/launcher` green (reviewer re-run).
- gates/summary.txt spot-checked: vector gates vg-1 439, vg-4a 40, vg-5 81, vg-4-base 60, vg-4 104, all zero product failures; both-tags exit 1 matches base-both-tags.txt on 340b8e50 with the same messages, and is reported with its command.
- C-002: the real profile mtimes now match profile-before.txt. C-005: no dotfiles change.
- Anti-pattern checklist: 1 dead code N/A (no code); 2 synthetic fixture N/A; 3 silent empty return N/A; 4 FR coverage N/A (FR-010 owned by WP01); 5 frozen surface PASS (no diff); 6 locked decision PASS; 7 shared-file ownership PASS (no cap row moved; the hygiene rename is ruled); 8 production fragility N/A.

## Known limits (below the bar; one line each, no fix asked)

- `go test -tags hostedintegration,contractclock ./internal/launcher ./cmd/agent-bus` fails on this branch and on base 340b8e50 alike (launcher test import cycle; TestHostedCreateVector/hc-hosted-pairing-restore fixture failure); CI never runs it in that form. Follow-up for the lead to place.
- The hygiene scan with the private patterns (a CI secret) was not run locally.
- Quickstart section 3 is waiting on the operator; nothing there is reported as passed.
