---
affected_files: []
cycle_number: 1
mission_slug: external-signals-01MAK5PZ
reproduction_command:
reviewed_at: '2026-12-24T06:59:01Z'
reviewer_agent: claude::reviewer-renata
wp_id: WP02
---

# WP02 review, round 1: changes requested

Reviewer: Claude Opus 5.6, 2026-12-24. Implementer: Claude Fable 5.2. The migration, shapes, wording and rule order are sound. The findings are in existing `internal/install` code that assumes "a store below the current format has no settings file yet". Format 8 is the first step for which that is false.

## 1. Restoring a format-7 snapshot always fails with `internal_error` (blocking)

- `internal/install/restore.go`, `stage` (about 376 to 392) and `migrateStaged` (403 to 443). The failing check is about line 612, `candidate.settings == ""`.
- The snapshot's settings are staged only when its format is the current one, and `migrateStaged` makes settings only in the 6-to-7 step.
- **Fix:** when the snapshot's format is `migrate.SettingsFormat` or later, write its settings to the staged file before migrating, and set the candidate's settings digest from the manifest afterwards.
- **Test:** restore a format-7 snapshot through the product path, and check that the snapshot's own settings value is in force.

## 2. `install apply` can stop a bus that it can't start again (blocking)

- `internal/install/apply.go:154`, `!u.needsMigration()`. A missing or invalid settings file is only found by the migration, after the controller has stopped. The old binary then refuses to start as well.
- **Fix:** check the settings before the stop whenever the store's format is `migrate.SettingsFormat` or later.
- **Test:** add 7-to-8 cases to `TestApplyRefusesBrokenSettingsBeforeTheStop`: missing and invalid are refused with no service action, and a good file upgrades.
- Correct the comment at 144 to 147, and the sentence in slice-6 `surfaces.md` that starts "A store below the target format is left out".

## 3. The repair for a missing settings file goes in a circle

- `internal/install/settings.go:149`. On a format-7 store with no settings file, `controller migrate` says to run `controller settings init`, which refuses and says to run `controller migrate`.
- **Fix:** let `settings init` write the file when the store's format is at least `SettingsFormat` and below the current one.
- **Test:** init and then migrate succeed on a format-7 store without the file.
- Three existing tests build their old store as `CurrentFormat - 1`, which used to mean 6: `TestSettingsInitCreatesOnlyAnAbsentFile`, `TestSettingsInitBesideARunningController` and `TestMigrateCommandNamesARootTheMigratorAccepts`. They need `SettingsFormat - 1`. **Change them only after the project lead approves.**

## 4. Look for the same assumption elsewhere

Search `internal/install`, `internal/api` and `internal/cli` for every use of the current format, `needsMigration` and `SettingsFormat`, and say for each whether it holds for a format-7 store. Check `install rollback` from format 8 to 7 with a real format-7 binary.
