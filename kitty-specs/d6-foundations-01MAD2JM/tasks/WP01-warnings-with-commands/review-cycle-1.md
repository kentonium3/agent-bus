---
affected_files: []
cycle_number: 1
mission_slug: d6-foundations-01MAD2JM
reproduction_command:
reviewed_at: '2026-12-21T21:35:44Z'
reviewer_agent: claude::reviewer-renata
wp_id: WP01
---

# WP01 review, round 1: REJECT

Reviewer: Claude Fable 5.2 (claude-fable-5-2), 2026-12-21. Implementer: Codex gpt-6.2-astra. Commit 1193043b.

## Blocker

**F1.** In `docs/design/slice-4a-contracts/vectors/wake-notify.json`, vector `wake-program-event`, step 23, the expected warning command has the literal `--conversation example-conv-worker3`. The step's conversation is the minted `w3.conv`. Running the slice-4a vector gate against a binary built from 1193043b gives: `failed wake-program-event /vectors/6/steps/23: string differs (len 96 vs 112)`. CI runs this gate (`ci.yml:308`). `go test ./...` and `contract-test validate` do not run vectors.

Fix: in that step's `expect.templates`, add `"/warnings/0/command": "agent-bus governance inspect --conversation {w3.conv} --scope program:example-program"`. Then run both vector gates (`ci.yml:144` for slice 1, `ci.yml:308` for slice 4a). They must pass with zero product failures and zero harness gaps.

## Notes (no change needed in WP01)

- F2: The client no longer compares the message for any warning code, while the envelope schema still pins six. That is AD-1 as written. WP05 corrects `surfaces.md:1937`.
- F3: Production never reaches the `render.go` rebuild branch today. Leave it for the lean audit.
- F4: `surfaces.md:691-693` and `state-machines.md:128` still describe a single warning with no command. This goes to WP05 T024.
- F5: The reminder on a program notification sent first is not tested, as before. Rare.

All 16 mutations were caught. NFR-002 holds.
