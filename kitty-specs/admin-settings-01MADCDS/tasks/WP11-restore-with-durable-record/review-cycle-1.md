---
affected_files: []
cycle_number: 1
mission_slug: admin-settings-01MADCDS
reproduction_command:
reviewed_at: '2026-12-22T17:59:27Z'
reviewer_agent: codex:gpt-6.2-astra:reviewer-renata
wp_id: WP11
---

# WP11 round 1: changes requested

Reviewer: Codex gpt-6.2-astra (effort medium, read-only), 2026-12-22, on 5191fd40. Implementer: Claude Fable 5.2. Triage by the orchestrator. Passed: resume after a crash at every recorded step, one reset and one epoch step, another snapshot refused, the bearer in no output, and the database hashed as it is copied.

## Fix, each with a test that fails first

1. **Settings are never replaced in place** (`restore.go:904`). An edit saved between the read and the replacement is lost. Drop that branch: always move the live file aside to a new name, then create the staged file. The test edits the file between the two steps.
2. **The settings digest comes from the source** (`restore.go:605`, `:612`, `:726`). `build` records the digest of whatever is in the stage. Carry the digest from the verified snapshot, or from the staged migration, and compare the staged bytes with it. A rebuild also compares the snapshot's settings digest with the old record. Extend the changed-bytes test to settings.
3. **A failed directory sync after clearing the record** (`restore.go:828`). The name can be gone from view and come back after a power cut, when the bus has already taken new writes. If the record is no longer visible, sync the root directory again; if that fails, keep the stage and return the error.
4. **An original that can't be prepared isn't an unreadable one** (`restore.go:647`, `:667`). Failing to create the directory, or to open, copy or write, aborts the restore and changes nothing. Only content that can't be read as a store counts as unreadable. Otherwise a full disk could drop the join intents or reuse an old epoch.
5. **Pending check when the lock is taken** (`restore_record.go:197`, `controller_service.go:249`). If the lock is held, read the record without it instead of passing: a running controller has no record. For a service that is still activating, only read the record; don't take the lock, which could make the starting controller fail. A service that keeps restarting beside an unfinished restore must get the restore command.
6. **Stage cleanup** (`restore_record.go:163`). Delete only real directories whose names fit the generated form in the record's schema. A folder such as `restore.stage-backup` stays.
7. **Remove the unused checkpoint** `restorePairingInvalidated`, if nothing uses it.

## Text, granted by the lead (bus m-13if3qm5sui420eeibojrzyu5s)

8. Slice 5 `surfaces.md`, restore steps: a rerun finishes the recorded restore and needs no new confirmation, except when a staged file it still needs is damaged; settings are restored too. List the file in D112.
9. D112's known limits, written for an operator: `install rollback` doesn't check for an unfinished restore. If you roll back and then finish the restore, it replaces the rolled-back store. That store is kept in the bus root as `store.db.replaced-<generation>-<time>`. Check the generation shown for this case, which looks like 0 in `preserveStore`.

## Not taken as asked

- **Finding 5, a missing staged store after the live store is in place.** The live store already has the recorded digest, so finishing gives the complete, verified set, without a second reset. Keep the behaviour. D112 must say it: a confirmation is needed only when a staged file that is still needed is missing or changed. Add the case to `TestRestoreDamagedStage`.
- **Finding 6, one lock from the check to the creation in `settings init`.** After fix 1 a restore moves any such file aside, so nothing is lost.
- **`install configure` on a root whose restore began without a live store** can create a store. The restore then backs it up and replaces it. Rare: one line in the known limits.
