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

- **Decision**: compare by file identity, along both the path as given and the resolved path.
- **Rationale**: text comparison misses letter case and links. `filepath.EvalSymlinks` doesn't pass through Windows junctions (noted in `internal/contracttest/releasefixture/path.go`), but `os.Stat` does follow them. Checking both paths covers a junction to either folder.
- **Accepted gap**: a Windows junction that points to a subfolder of a client folder isn't detected. It needs a deliberate set-up by the same user. It gets a one-line comment.
- **Hard links**: a hard link to `bearers.json` from outside is safe. The save replaces the link, not the file it shares.

## R-5: Test layouts

- **Result**: no test, vector or document puts the secret file in a client folder. The harness gives each actor separate `config` and `state` folders and puts `worker4-registration` outside them. The end-to-end tests use a separate temporary folder. The hosted test uses the folder above the client's (`home/registration`, with the client in `home/agent-bus`), which stays allowed.

## R-6: Making a discard repeatable

- **Decision**: clear the join intent first, then settle (AD-10).
- **Rationale**: once the record is gone, an entry with an intent looks exactly like a join that is waiting for approval. Letting `--discard` act on a missing record would allow an old reference to delete such a join.
- **Alternatives considered**: a new "discarding" record state (a schema change for a rare fault); dropping the entry before the record (breaks C-001: a record that reappears would have no secret).

## R-7: Recovering a record whose first save failed

- **Finding**: `sent` is saved after the last request byte (OI-20), so it can't protect the send. The first save's flush is the only protection, and a recovery doesn't repeat it.
- **Decision**: flush the attempts folder before a recovery sends (AD-4).
