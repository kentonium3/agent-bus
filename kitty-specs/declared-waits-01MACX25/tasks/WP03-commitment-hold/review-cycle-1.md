---
affected_files: []
cycle_number: 1
mission_slug: declared-waits-01MACX25
reproduction_command:
reviewed_at: '2026-12-21T22:34:57Z'
reviewer_agent: codex
wp_id: WP03
---

# WP03 review cycle 1: REJECT (reviewer Codex gpt-6.2-astra, high, 2026-12-21; implementer Fable 5.2)

Full review: ~/agent-bus-work/da71c6be/i114/w2/wp03-review.md

## Blocking (likely)

1. **A wait met during an operator pause leaves the old episode open.** A quiet commitment waits on another commitment, the operator pauses it, and the dependency is kept. `holdEnded` then calls `noteProgress`, which updates `last_progress_at` but skips the ladder reset because `Pause != nil`. The commitment still reads `quiet`, and an arriving lead can receive the old quiet alert after the wait was met (internal/manager/ladder.go:213, internal/manager/progress.go:44).
   Fix: for a met wait, close the episode and set `clock_start` to the event time, while preserving the pause, its `since`, and the episode counter. Extend `commitment-wait` to assert both the closed episode and the unchanged away-limit deadline.

2. **Running an advertised action verbatim can close a commitment with fabricated evidence.** The read returns `--evidence-ref REF` or `--reason T` in a field documented as an exact command. Both literals pass validation, so an authorized caller who runs keep or withdraw unchanged closes the commitment for good and ends its related waits (internal/manager/lifecycle.go:266, :279, :104).
   Fix (orchestrator's choice of shape, lean): for an action that needs caller input, leave the required flag out of `command`, and name it in a new member, e.g. `needs: ["--evidence-ref"]` (keep) or `needs: ["--reason"]` (withdraw). Running the command unchanged then fails in the CLI's required-flag check, before any request. Actions that need no input, such as `resume`, keep an executable command. Update the schema and the `commitment-end` steps that assert `actions`.

## Notes (not blocking; do not fold unless trivial)
- A pre-upgrade retained abandonment has no stored cause, so the empty cause selects no-progress wording. Neutral wording for an unknown cause is cheap; fold it if it is a one-liner (ladder.go:294).
- The fixed texts assume a progress window elapsed, or that the lead was already told (messages.go:281). Leave as a note.
- A conversation ref starting with `--` breaks the generated command; `--conversation=<ref>` avoids it (ladder.go:299). Leave as a note.
- The operator read rebuilds a request and rescans commitments per active row (lifecycle.go:265). Leave as a note.
