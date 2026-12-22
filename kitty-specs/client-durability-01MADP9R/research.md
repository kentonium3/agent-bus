# Research: Client durability follow-ups

Read at `main` 421ecfd3 on 2026-12-22. Findings come from reading the code. Nothing here has been reproduced yet; the red tests will do that.

## R-1: Which saves still use the weak fallback

- **Decision**: change the secret file and the three proof writes in `secrets.go`.
- **Rationale**: `WriteAtomic` on Windows falls back to a rename it can't confirm, but only when the destination exists and is open. A proof written by `prepareSecret` has a new random name, so there it is unlikely. A proof written by `retainAcknowledgement` can already exist on a retry. `--secret-out` can name any existing file.
- **Left alone (C-006)**: seat start proofs and epochs, hosted journals, the nonce, the policy cache and launch files. They haven't been traced in depth. A credential loss found there is filed separately.

## R-2: Where to flush a credential that is already in place

- **Decision**: in `withBearersLockedThen`, when the callback changes nothing.
- **Rationale**: every path named in agent-bus#278 ends in that early return: `promoteRenewal`, the registration and session branches of `promote`, and `InstallOperator`. It also covers `retainAcknowledgement`. One line under the lock can't be forgotten by the next path.
- **Alternatives considered**: a flush in each branch (five places, easy to miss one); always rewriting the store (a full write each time, and on Windows a new way to fail when a reader holds the file).
- **Cost**: one flush of a folder that usually has nothing to write.

## R-3: Who sees a new error from that flush

| Caller | Effect of a failed flush |
|---|---|
| `promote`, `promoteRenewal` | `outcome_unknown`; the attempt is kept |
| `settle` | see AD-9 |
| `retainAcknowledgement` | first run: settles and returns the error, nothing sent; recovery: returns the error, attempt kept |
| `InstallOperator` | the install command fails and can be run again |
| `dropCancelledJoin`, the stale-join fallback in `join.go` | same as a failed store save today |
| `AdoptJoinCandidate`, `launch_child.go` | returns the error; the operation can be run again |

A failed folder flush means a failing disk, so an error is the right answer in each case.

## R-4: Comparing folders

- **Decision**: compare by file identity, along the path as given and along the deepest existing folder with links resolved.
- **Rationale**: text comparison misses letter case and links. Resolving only the deepest existing folder also handles a link to a subfolder with a missing part below it. `filepath.EvalSymlinks` doesn't pass through Windows junctions (noted in `internal/contracttest/releasefixture/path.go`), but `os.Stat` follows them, so the first chain covers a junction to either folder.
- **Accepted gaps**, each a one-line comment: a Windows junction or a Linux bind mount that points to a *subfolder* of a client folder. Both need a deliberate set-up.
- **Accepted refusal**: a path that starts inside a client folder is refused even if a link there leads outside.
- **Hard links**: a hard link to `bearers.json` from outside is safe. The save replaces the link, not the file it shares.

## R-5: Test layouts

- **Result**: no test, vector or document puts the secret file in a client folder. The harness gives each actor separate `config` and `state` folders and puts `worker4-registration` outside them. The end-to-end tests use a separate temporary folder. The hosted test uses the folder above the client's (`home/registration`, with the client in `home/agent-bus`), which stays allowed.

## R-6: Making a discard repeatable

- **Decision**: confirm the store, save the record as `discarded`, clean the store, then delete the record (AD-10).
- **Rationale**: the state is already in the attempt schema and in `state-machines.md`, but the client never saved it. Once the store is confirmed and the record is marked, the record isn't needed for recovery. Every failure then leaves a record that the same command can finish.
- **Rejected in round 1**: clearing the join intent first. It left a usable record without its recovery check, and an unconfirmed deletion could be sent again.
- **Changed in round 2**: a discard used to drop an entry that a poll had taken over from a waiting join. The bus then refuses a new join, because the live intent holds the old hash. The entry now stays if it has an intent and nothing else holds its credential, see R-11.

## R-7: Recovering a record whose first save failed

- **Finding**: `sent` is saved after the last request byte (OI-20), so it can't protect the send. The first save's flush is the only protection, and a recovery doesn't repeat it.
- **Decision**: flush the attempts folder before a recovery sends (AD-4).

## R-8: Post-plan review, 2026-12-22

Plan at a30a19f4, written by Claude Opus 5.6. Reviewers: Codex gpt-6.2-astra (xhigh), REJECT; debugger-debbie on Claude Fable 5.2, REJECT; paula-patterns on Claude Fable 5.2, APPROVE with notes.

| Finding | From | Disposition |
|---|---|---|
| Custom next-step text breaks the closed envelope | Codex 9, debbie 2 | Fixed: AD-7 |
| A discard deletes the record before the store is confirmed | debbie 1 (proven in a copy) | Fixed: AD-10, with a row in the flush table |
| A discard reports `ok`, and the record can be sent again | Codex 3, debbie 4, paula 2 | Fixed: the marker in AD-10 |
| A recovered join leaves an entry that no sweep collects | Codex 6, debbie 3, paula 1 | Fixed: AD-10 is shared |
| Clearing the intent first loses a recovery check | Codex 2 | Fixed: AD-10 replaced |
| A folder whose creation wasn't confirmed is trusted | Codex 4 | Accepted as a known limit, see R-10 |
| `seatWrite` sends an unconfirmed record | Codex 5 | Fixed: AD-3 |
| Enrolment settles outside the lock | Codex 7 | Fixed: AD-12 |
| A link to a subfolder with a missing part passes the check | Codex 8 | Fixed: AD-6 |
| Registration deletes a pending session renewal | Codex 1 | Fixed: AD-5, by lead ruling |
| Launch profiles hold a credential store outside both folders | paula 3 | Out of scope by lead ruling. Follow-up: agent-bus issue 284 |
| The flush of an existing secret file isn't needed | debbie 5 | Removed: FR-005 is folded into FR-001 |
| Other roles aren't in the schema either | paula 4 | Filed separately after the mission's plan is approved |
| Tests that can't fail for the right reason, and a missing seam | Codex, debbie 7 | Fixed: test budget |

## R-9: Taking the attempt lock first

- **Finding**: `lockAttempt` has four callers in production code, and none of them holds the store lock. A nested recovery (`replayRotation`) takes only locks of attempts that were already in the store when this command read it, so two commands can't wait for each other.
- **Trial**: in a scratch copy with only AD-11 applied, `go test ./internal/cli/` passed, except `TestConcurrentJoinDiscardInterrupts`, which discards inside the gap in the same process and so waits for its own lock.

## R-10: Second review round, 2026-12-22

Revision 3995bfb3. Reviewer: Codex gpt-6.2-astra (xhigh), REJECT. This was the last round the charter allows, so the lead decided on what follows (m-f32z3c1kw6vox5qsvbnahsq3gc): accept findings 4 and 6, and run one more pass on AD-10 only.

| Finding | Disposition |
|---|---|
| 1. Marking the record before an unconfirmed store is confirmed can lose a renewed credential | Fixed: step 1 of AD-10 |
| 2. Discarding a poll can block a waiting join | Fixed: AD-10 keeps an entry that has an intent |
| 3. A recovered join can leave an entry that the next join reuses | Fixed: the sweep rule in AD-10 |
| 4. Removing a folder isn't enough to recover from an unconfirmed creation | **Accepted by the lead**, see the known limits in plan.md. The earlier fix is removed. It takes a crash or disk error in the moment a client folder is first created, and then a power loss before the disk writes that folder out |
| 5. Holding the lock until the command ends would block the seat paths | Fixed: AD-11 and the contract text cover ordinary writes and enrolment only |
| 6. Removing a lock file can let two seat starts with the same key overlap | **Accepted by the lead**, see the known limits in plan.md. It exists today. It takes a reused retry key after a choice refusal, a recovery of that old reference, and a second start, all at once. Two equal random references are too unlikely to handle |
| Notes: passive readers, reading again under the lock, an early folder check, tests at the real failure points | Folded in |

## R-11: Narrow review of AD-10, 2026-12-22

Revision 2a3c7e85, AD-10 only, by order of the lead. Reviewer: Codex gpt-6.2-astra (xhigh), REJECT. The lead accepted the changes below without another plan pass (m-nbyfh0qkzdm3b34e73144neljz). The WP04 code review checks each one, by Codex and by reviewer-renata on Opus.

| Finding | Disposition |
|---|---|
| 1. A marked record's entry without an intent still supplies the next join | Fixed: a marked record counts as gone (AD-4), so the sweep drops the entry |
| 2a. Keeping every entry with an intent can pin an outdated menu id | Fixed: the entry stays only if nothing else holds its credential |
| 2b. Discarding an acknowledgement that the bus accepted can strand the join | Accepted: this is what a discard means today, and the contract will say so |
| 3. `dropCancelledJoin` can delete a newer join's entry | Outside AD-10 and exists today. Filed as agent-bus issue 285 |
| 4. The sweep of promoted entries can drop one that a live record needs | Fixed: that sweep is removed. `prepareSecret` skips an installed credential instead |
| 5. A recovered join offers to send a refused request again | Fixed: it returns the older receipt |
| Suggested: one owner for each waiting join, with polls borrowing its credential | Not taken. The rule in AD-10 gives the same result for a discard without a store change |
