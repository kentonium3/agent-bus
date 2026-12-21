# Mission review: go-statusline-01MAAR8K (agent-bus#223)

Date: 2026-12-20. Implementer: Claude Opus 5.5. Branch: feat/go-statusline.

## Review record

| Point | Reviewer (model) | Rounds | Result |
|---|---|---|---|
| WP01 wake.self op | Codex gpt-6.2-astra | 2 | Approved; round 1 asked for an exact retire_deadline assertion |
| WP02 contract and design text | Codex gpt-6.2-astra | 2 | Approved; round 1 fixed 4 vector and wording points |
| WP03 statusline command | Codex gpt-6.2-astra | 3 | Round 3 approved by the lead after the cap (m-selr6f2s8cu4yitcwbd31ckf3q); it passed all four bearer-digest checks |
| Acceptance | Codex gpt-6.2-astra (verifier) | 1 | FR-001..008 and FR-010 pass; FR-009 deferred to the PR body |
| Post-merge | Codex gpt-6.2-astra | 1 | 4 plausible and 2 rare findings, none likely; frozen wording corrected (finding 1), the rest kept as known limitations |
| Post-merge (extra) | reviewer-renata, Claude Sonnet 5.5 | 1 | CLEAN; 2 rare notes |

## Fidelity

- FR-001..FR-008 and FR-010 are verified against code and tests (acceptance matrix).
- FR-009 is met by the PR body, which carries the per-OS statusLine settings.
- FR-010 grew during review: the marker now also matches the refused bearer's SHA-256 digest, and runs take turns on a lock file. Spec and data model are amended and dated. The frozen slice-4a surfaces.md is the authoritative text.

## Known limitations (accepted as notes)

1. A counted refusal whose reply never arrives (the provider ended the run), or a marker that could not be written, can add another lockout failure on the next run. The frozen text states this bound.
2. Synchronous local reads (trust root) and the marker flush do not observe the 2 s deadline, so a stalled mount can hold the hook longer.
3. If the provider closes stdout before the line is written, the shared output path exits 1. Exit 0 and empty stderr hold for valid invocations with an open stdout. `statusline --bogus` is a usage error.
4. wake-self-busy follows the existing wake-status-busy and wake-prefs-busy pattern. Under a wall clock, fixture heartbeats could clear the counter, and the vector does not tell an agent-class counter from a per-route one. It passes under CI's --logical-time.
5. Rare: a redraw delayed past a bearer rotation can delete the newer bearer's marker. Invalid UTF-8 in an ignored stdin field is tolerated. A peer holding the lock for the full 2 s shows `bus unreachable` rather than `not live` for one redraw.
