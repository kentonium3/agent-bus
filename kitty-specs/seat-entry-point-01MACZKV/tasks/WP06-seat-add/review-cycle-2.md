---
affected_files: []
cycle_number: 2
mission_slug: seat-entry-point-01MACZKV
reproduction_command:
reviewed_at: '2026-12-22T23:50:01Z'
reviewer_agent: codex:gpt-6.2-astra:reviewer-renata
wp_id: WP06
---

VERDICT: CHANGES REQUIRED

1. **FIXED — Marker collision.** Exclusive creation fails before the clone is published. The regression checks that the tracked marker retains its original contents. `internal/install/seatadd.go:393`, `internal/install/seatadd.go:401`, `internal/install/seatadd_test.go:493`
2. **FIXED — Existing conversation.** A checkpointless add refuses any non-nil `conversation_ref` before generating a conversation or writing the seat. `internal/install/seatadd.go:247`, `internal/install/seatadd.go:144`
3. **Security property CONFIRMED — No operator bearer reaches the seat environment through `seat add`.** The grammar excludes `--attended`. Both seat writes use `terminal`, and an old attended checkpoint fails the recipe comparison. The printed line invokes `start --seat` in the operator profile. Terminal dispatch creates a separate profile, rejects an operator credential there, copies the base credential, and sets the provider’s XDG roots to that profile. `internal/cli/seat_add.go:7`, `internal/install/seatadd.go:80`, `:155`, `:161`, `:178`, `:191`, `:321`, `internal/cli/launch_child.go:98`, `:111`, `:143`, `:172`, `internal/launcher/backend.go:107`
4. **NOT FIXED — Base credential in the selected launch account.** With `--workspace` and a configured launch account, add checks the operator’s bearer store. Start switches accounts and reads the launch account’s store. An operator with a base can therefore save and approve a seat whose printed command cannot join. The success fixture also uses `example-base`, which fails the launch child’s 16-character minimum, and never runs the printed command. **Meets (a).** Check the base under the account start will use before saving, direct registration to that account, and exercise the printed line through a join to the intended seat. `internal/install/seatadd.go:267`, `:288`, `internal/launcher/child.go:51`, `internal/cli/launch_child.go:48`, `internal/cli/attempts.go:55`, `internal/install/seatadd_test.go:112`
5. **FIXED — Native Windows workspace.** Launch print recognizes drive-absolute and UNC paths before legacy decoding, so an explicit workspace is compared with the seat’s recorded path. `internal/install/launchprint.go:134`, `:188`, `:193`, `:200`
6. **FIXED — Project and role.** Governance inspection runs before the explicit-workspace branch and before the first checkpoint. An unknown role leaves the seat name available for the corrected command. `internal/install/seatadd.go:140`, `:150`, `:257`, `:267`, `internal/governance/inspect.go:58`
7. **FIXED — Clone refusal and retry.** A failed `git clone` returns the frozen `prerequisite_missing` code, forwards Git’s stderr, includes a diagnostic in the refusal, and prints a retry using the checkpoint’s project, role, seat, and resolved repo. `internal/install/seatadd.go:345`, `:350`, `:375`, `internal/install/seatadd_recovery_test.go:79`

**New MUST-FIX**

- **(a) Missing terminal can still result in seat writes.** On a fresh `--workspace` add with a separate launch account, add checks the operator’s terminal program. If that program exists but the launch account’s configured program is missing, add still records and approves the seat. A retry after an ordinary clone failure also skips the terminal check entirely, so it can approve the workspace after the terminal is removed. Check availability in the account start will use, before either fresh or resumed provisioning can write or return a launch line. `internal/install/seatadd.go:138`, `:156`, `:178`, `:297`, `internal/cli/launch_child.go:27`
- **(a) The missing-terminal retry breaks valid workspace paths.** For `--workspace '/home/lee/My Projects'`, the printed retry splits the path into two arguments. Render the workspace as one shell-quoted argument when constructing the recovery command. `internal/install/seatadd.go:268`, `:299`

**NOTES**

Reviewed `d4437a47..c619dc3a` read-only. `git diff --check` passed. Go tests were not run. The round-1 staging-marker crash window remains a known limit.

Reviewer: Codex · requested profile `gpt-6.2-astra` · reasoning effort `medium`.
## Orchestrator note (Claude Opus 5.5, 2026-12-22)
Reviewer: Codex gpt-6.2-astra, reasoning effort medium, round 2. Builder: Claude Fable 5.2.
Security property confirmed. Items 1, 2, 5, 6 and 7 are fixed. Still open: item 4 for a configured launch account, the terminal check for the launch account and on a resumed add, and quoting of the --workspace path in the rerun command.
A round 3 needs the bus lead's ruling (review round cap); asked.
