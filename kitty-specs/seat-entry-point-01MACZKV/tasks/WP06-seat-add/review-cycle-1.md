---
affected_files: []
cycle_number: 1
mission_slug: seat-entry-point-01MACZKV
reproduction_command:
reviewed_at: '2026-12-22T23:04:45Z'
reviewer_agent: codex:gpt-6.2-astra:reviewer-renata
wp_id: WP06
---

VERDICT: CHANGES REQUIRED

1. **MUST-FIX (b) — Publishing the clone can overwrite an operator-owned file.** `internal/install/seatadd.go:373` writes `.agent-bus-seat` with `os.WriteFile`. If the checked-out repo already contains that name, the write truncates a tracked file or follows a symlink and truncates its target with the operator’s permissions. Create the marker exclusively with `O_CREATE|O_EXCL|O_WRONLY` and refuse the collision before publishing the workspace. Verify that a pre-existing target retains its contents.

2. **MUST-FIX (b) — A fresh local checkpoint can replace an existing seat’s conversation.** `internal/install/seatadd.go:248` accepts a vacant seat with no session, even when it already has a `conversation_ref`. Before the first launch, an operator using a second state directory can add the same seat with the same explicit workspace. The first configure then replaces the conversation at `internal/membership/seats.go:325`, leaving the original wake file pointing at the old one. On a checkpointless add, refuse an existing conversation reference before minting a new one. Cover the sequential two-profile case.

3. **MUST-FIX (a) — An attended provider inherits operator authority.** The printed line at `internal/install/seatadd.go:157` starts in the operator profile. The attended path writes launch material into that profile at `internal/cli/seat_attempt.go:537` and passes the inherited environment to the provider at `internal/launcher/foreground.go:26`. An agent running an ordinary operator-only CLI command therefore has the operator bearer available by default. Reuse the terminal backend’s base-only launch profile for attended starts, put the proof there, and set the child’s XDG roots to that profile. Verify from the child that a session join succeeds and an operator-only command lacks credentials.

4. **MUST-FIX (a) — A successful add can print a line that cannot join.** `internal/install/seatadd_test.go:99` installs only an operator bearer, and the success test at `internal/install/seatadd_test.go:239` checks the command text without running it. That profile can provision an attended seat, but the first join needs a base bearer and returns `credential_missing` at `internal/cli/attempts.go:309–314`. Check the selected launch profile’s base credential before committing the recipe and give the registration next step if it is missing. Run the success case through the printed start command and assert that the provisioned conversation joins the intended seat.

5. **MUST-FIX (a) — Windows launch print can accept the wrong workspace.** `internal/install/launchprint.go:187` decodes the seat workspace as a slash-rooted contract path. An attended seat stores a native path such as `C:\work` at `internal/install/seatadd.go:311`. Decoding fails, so even a successful authenticated seat lookup becomes “unknown” and a different explicit workspace is accepted. Handle native absolute Windows paths before applying legacy contract-path decoding. Make the fixture at `internal/install/launchprint_test.go:411` return the native value the server actually serves.

6. **MUST-FIX (a) — A mistyped role can strand an explicit-workspace add.** `internal/install/seatadd.go:256` returns from resolution after checking the directory. With `--seat desk --role wrker --workspace DIR`, the command saves the checkpoint before the server rejects the unknown role. Correcting the role then hits `state_conflict` against that checkpoint. Validate the project and role before saving, including for `--workspace`. The regression check is that the corrected command succeeds using the same seat name.

7. **MUST-FIX (a) — A failed clone gives recovery instructions the checkpoint rejects.** `internal/install/seatadd.go:359` maps a Git failure on an already-listed repo to `repo_unknown`. After an ordinary network or authentication failure, its advice to select another repo or pass `--workspace` leads to `state_conflict`. Preserve Git’s diagnostic and give the operator the same `seat add` recipe to retry after restoring access. `internal/install/seatadd_recovery_test.go:79` currently pins the misleading refusal.

**NOTE —** `internal/install/seatadd.go:356–357` has a crash window between creating staging and writing its ownership marker. The retry safely refuses the unmarked directory. Under the stated bar, leave this as a known limit.

I reviewed `9e0f9548..d4437a47`. The read-only sandbox denied creation of Go’s temporary build directory, so the package tests did not run.

Reviewer: Codex. Requested review profile: `gpt-6.2-astra`, reasoning effort `medium`. Exact runtime attribution was unavailable.
## Orchestrator triage against the review bar (Claude Opus 5.5, 2026-12-22)
Reviewer: Codex gpt-6.2-astra, reasoning effort medium, round 1. Builder: Claude Fable 5.2.
- Fix in round 2: 1 (marker exclusive create: (b), cheap), 2 (refuse an existing conversation_ref on a checkpointless add: (b), conversation overwrite), 4 (check the launch profile's base credential before committing and give the registration next step; prove the printed line joins: (a)), 5 (Windows native workspace path in launch print: (a) on Windows), 6 (validate project and role before saving the checkpoint, also with --workspace: (a)), 7 (a clone failure keeps git's diagnostic and gives a retry of the same recipe: (a)).
- Item 3 (an attended provider inherits the operator profile): the behaviour comes from WP04's attended start (97f8f818, approved), and seat add reaches it with --attended or when no terminal program exists. Sent to the lead as the FR-014 trigger named in cut ruling 2.
- NOTE (known limit, no test): the crash window between creating staging and writing its marker; a retry refuses the unmarked directory safely.
