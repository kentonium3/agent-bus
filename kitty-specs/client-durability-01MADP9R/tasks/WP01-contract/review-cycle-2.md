---
affected_files: []
cycle_number: 2
mission_slug: client-durability-01MADP9R
reproduction_command:
reviewed_at: '2026-12-22T02:36:22Z'
reviewer_agent: codex:gpt-6.2-astra:reviewer-renata
wp_id: WP01
---

# WP01 review, round 2: REJECT

Reviewer: Codex gpt-6.2-astra (high), 2026-12-22. Fix commit 31b1037d. This was the last round the charter allows.

Two wording blockers remain in `31b1037d`. One leaves the cleanup condition incomplete. The other gives two outcomes for the same `--secret-out` failure.

| Round-one finding | Status | What the revised contract says |
|---|---|---|
| 1. Pending-entry cleanup | **Not closed** | A waiting join keeps its entry, and deletion must be confirmed. The alternative `discarded` branch still omits confirmation of the marker. |
| 2. Replay of a discarded record | **Closed** | The replay and attempt-offer rules exclude `discarded` records. Recovery of a marked record performs cleanup. D115 carries the qualification. |
| 3. Pre-send versus pre-write refusal | **Closed for the reported protected-folder case** | A pre-send refusal sends nothing. A failure just before writing returns `outcome_unknown` and keeps the attempt. The adjacent owner-only sentence introduces a separate conflict below. |
| 4. Reuse of an installed join credential | **Closed** | The same-scope reuse rule now excludes the conversation’s installed session credential. |
| 5. Join that recovers an older rotation | **Closed** | The triggering join returns the older receipt unchanged. If marking its own record fails, stderr gives the discard command. Only a non-join command proceeds with the promoted bearer. |
| 6. Destination after discard and reissue | **Closed** | The recovery choice directs the operator to a file outside both client folders. |
| 7. Scope of folder protection | **Closed** | The text covers the supplied and resolved paths, both subfolder-alias gaps in R-4, and refusal of an inside path whose link leads outside. |

**BLOCKER · plausible — Cleanup can act on an unconfirmed discard marker.** AD-4 requires the attempts-folder flush to succeed for either an absent record or a marked one. The revised sentence requires confirmation only for deletion. If the marker is visible after a failed flush, a sweep following this wording could drop the pending credential before power loss restores the unmarked record. The smallest fix is “once the attempts folder confirms either deletion of the record or its `discarded` marker.” Apply the same wording to D115 and refresh its pin. [surfaces.md:2033](docs/design/slice-1-contracts/surfaces.md:2033) · [freeze.md:355](docs/design/slice-1-contracts/freeze.md:355) · [plan.md:41](kitty-specs/client-durability-01MADP9R/plan.md:41)

**BLOCKER · plausible — The owner-only check has two stated outcomes at promotion.** AD-6 includes the owner-only check in the check repeated before writing. If permissions change after sending, line 2151 promises `outcome_unknown` with the attempt kept, while the next sentence promises `unsafe_location` for that same failed check. The distinction matters because the bus may already have issued the credential. The smallest fix is to begin the last sentence with “Before sending, an `F` that fails the owner-only check …”. The preceding sentence then governs promotion failures. [surfaces.md:2152](docs/design/slice-1-contracts/surfaces.md:2152) · [plan.md:43](kitty-specs/client-durability-01MADP9R/plan.md:43)

REJECT
