# Parked: seat-adoption-01MAHM91 (#338, slice 3)

Parked 2026-12-24 by Kent's decision, relayed by the lead in m-wkty3s3vg0iky4x2i7c2kwwynr: re-aligning on his outcome list. Nothing was consolidated, merged or deleted. Every lane and the mission branch are pushed to origin (kentonium3/agent-bus).

## State of each work package

| WP | State | Lane / commit | Built by / reviewed by |
|---|---|---|---|
| WP01 contracts + D122 | approved | lane-a, 38da4df9 | Fable 5.2 / Opus 5.5 |
| WP02 session subject header | approved | lane-b, 510cc5f4 | Fable 5.2 / Opus 5.5 |
| WP03 store format 8 + pending mark | approved | lane-c, d3624e8d + 7a3f0ca8 | Fable 5.2 / Opus 5.5 |
| WP04 seat.adopt server | approved | lane-d, 1e00c255 | Fable 5.2 / Opus 5.5 |
| WP05 adopted restart | approved | lane-e, 9334f682 | Fable 5.2 / Opus 5.5 |
| WP06 client credential handover | approved | lane-f, 1a7d8220 | Fable 5.2 / Opus 5.5 |
| WP07 seat add --conversation | approved | lane-g, fd1ae9fe | Fable 5.2 / Opus 5.5 |
| WP08 start + recovery | approved | lane-h, b619c7ce | Fable 5.2 / Opus 5.5 |
| WP09 docs, help, secret scan | in_progress, claimed; **no code written** | lane-i at 159d3d06 (WP01-08 merged in) | stopped at orientation |
| WP10 acceptance | planned | lane-j not created | |

All WPs passed review on the first round. The slice-4 vectorgate on lane-h fails only `adopt-secret-scan`, which is WP09's.

## What is next, in order
1. **Finish WP09** in lane-i. Re-enter with `spec-kitty agent action implement WP09 --mission seat-adoption-01MAHM91 --agent claude --profile implementer-ivan`. The items handed to it:
   - the surfaces.md note that an absent `adoption` member means the seat is unmarked;
   - the attempt-record scan checks bearers only, since the replacement's bearer_sha256 is allowed (plan.md:161);
   - the scan covers the post-join bearer;
   - the `start --help` and surfaces.md :288 wording for `--provider-exited` and `start --attempt A [--discard]`;
   - remove the contract-tests.md and vector-note markers;
   - regenerate the pins.
2. WP10 acceptance, then `spec-kitty accept`.
3. `spec-kitty consolidate`. The #8480 reopen-and-incorporate route is pre-approved, with a merge-only re-review.
4. Pre-merge Codex high **security** review (C-003), then post-merge Codex high.
5. Integrate after #354 lands:
   - rebase onto #354;
   - renumber store format 8 to 9 (list in the worker's renumber-8-to-9.md);
   - take #354's migrate.go fix and b02ec0dd;
   - merge main (now e2480f8c: #414, #417, #389);
   - re-measure every size cap.
6. Open the PR into main. The lead merges.

## Known traps
- **#8511:** a claim whose lane has two dependency lanes is refused with "cannot auto-merge dependency lane". It has happened three times (WP04, WP07, WP08). Lead ruling: do the plain merge plus text-conflict resolution only, commit it, then re-run implement. Any other edit goes in a WP commit. The usual conflict files are `internal/contracttest/gates/testdata/slice4b-contract-pins.txt` (take one side; the WP regenerates it) and `docs/design/slice-4-contracts/contract-tests.md` (keep both lanes' marker removals).
- **#8520:** re-running implement with a resolved but *uncommitted* dependency merge silently aborts and resets the merge. Always commit the merge first.
- **WP09 seams** (implementer's reading, not yet tried):
  - `crashPoint` and `invokeSeatChild` are unexported in internal/cli;
  - `seat add --conversation` runs a launch-child `--check`, which the install tests answer from their TestMain, but `internal/api/main_test.go` is not a WP09 file;
  - surfaces.md and vectors/seat-adoption.json are outside WP09's owned files and need an add-history note.
- **Send path:** `seat.adopt` must be sent only through `Client.Adopt`. A generic Call or ReplayAttempt omits the session header (WP06 known limit).
- **Slice-4 base binary:** the slice-4 vectorgate needs `AGENT_BUS_4C_BASE_BIN`, the format-3 base binary built from pin 8a5cd96c. The build scripts are in the worker's wp03 to wp08 gate directories.
- **Slice-1 flake:** slice-1 has a load flake ("server exited before readiness"). Re-run slice-1 alone.
- **Stale marker:** the "Expected red until WP08" in vectors/seat-entry.json:654 belongs to the earlier seat-entry mission (#334), not this one.

## How to resume
1. Read this note, `status.json`, and the worker's notes file `consolidate-notes.md` (on Office4, in ~/agent-bus-work/da71c6be/i338/). The notes file holds every ruling and every known limit per WP, with reviewer and model.
2. Fetch all `kitty/mission-seat-adoption-01MAHM91*` branches. The lane worktrees live under `.worktrees/seat-adoption-01MAHM91-*`.
3. Continue from step 1 of "What is next".

Rulings in force:
- format: #354 takes 8, #338 takes 9 and integrates after #354 (m-vk5z9lf54g6d074pstspafnyfv);
- departure-first applies to adopt-marked seats only (D122);
- review bar 12-22;
- two review rounds at most.
