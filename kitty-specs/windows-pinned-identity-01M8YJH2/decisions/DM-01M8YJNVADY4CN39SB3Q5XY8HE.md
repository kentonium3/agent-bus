# Decision Moment `01M8YJNVADY4CN39SB3Q5XY8HE`

- **Mission:** `windows-pinned-identity-01M8YJH2`
- **Origin flow:** `plan`
- **Slot key:** `plan.testing.swap-hook-tag`
- **Input key:** `swap_hook_tag`
- **Status:** `resolved`
- **Created:** `2026-12-03T18:29:13.165214+00:00`
- **Resolved:** `2026-12-03T18:29:55.136368+00:00`
- **Opened by:** `cli`
- **Other answer:** `true`

## Question

Swap hooks are compiled out of production by a build tag, so Windows CI must run the swap tests with that tag. Which: (A) a new tag 'swaphook' plus one CI step on the test job, go test -tags swaphook over the touched packages on all 3 OS (the red run shows on windows); (B) reuse the existing contractclock tag and add the touched packages to the existing line-41 step, which runs on every OS.

## Options

- A: new swaphook tag + CI step
- B: reuse contractclock
- Other

## Final answer

Neither (lead ruling 2026-12-03 18:29Z): no build tag. Use an unexported package-level hook var (nil in production, one nil check), set only from that package's _test.go. Plain go test ./... runs the swap tests on every OS, skipping off Windows. FR-009 and NFR-004 are withdrawn.

## Rationale

_(none)_

## Change log

- `2026-12-03T18:29:13.165214+00:00` - opened
- `2026-12-03T18:29:55.136368+00:00` - resolved (final_answer="Neither (lead ruling 2026-12-03 18:29Z): no build tag. Use an unexported package-level hook var (nil in production, one nil check), set only from that package's _test.go. Plain go test ./... runs the swap tests on every OS, skipping off Windows. FR-009 and NFR-004 are withdrawn.")
