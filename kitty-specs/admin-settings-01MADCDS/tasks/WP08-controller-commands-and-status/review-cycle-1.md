---
affected_files: []
cycle_number: 1
mission_slug: admin-settings-01MADCDS
reproduction_command:
reviewed_at: '2026-12-22T12:34:38Z'
reviewer_agent: codex:gpt-6.2-astra:reviewer-renata
wp_id: WP08
---

# WP08 round 1: changes requested

Reviewer: Codex gpt-6.2-astra (high, read-only), 2026-12-22, on 09825d7e. Implementer: Claude Fable 5.2. Triage by the orchestrator.

## Fix

1. **Failed configure deletes another writer's settings file** (`internal/install/controller.go:247`, data loss). The path joins the rollback list before `Create` succeeds. Roll the file back only when this call created it and it still holds the bytes this call wrote. Test: create a sentinel file from the first-operator callback; it must survive the failed configure.
2. **Store held by a running controller** (`internal/install/settings.go:63`, `:79`, `:103`). The format is then unknown and the flag is ignored. `settings init` can write defaults beside an old store, and a restart can stop a running controller that the new binary then refuses to replace.
   - Start: for the owned controller, establish the format while it runs, with the live probe the repository already has, before anything is stopped. An older format gets `migration_required` with the migrate command, and the controller keeps running.
   - Init: use the same probe. Refuse with `busy` only if the format can't be established. An admin whose running controller lost its file must still have a way to recreate it without stopping the controller first.
   - If no usable live probe exists, stop and report that; don't invent a protocol.
3. **Migrate command on a direct `controller run`** (`internal/api/run.go:89`, `run_test.go:612`). AD-10 and T040 require it. Give it for formats that `controller migrate` accepts, from the same decision that start uses. Format 0 and newer formats keep a null command, as `st-older-format` and `st-newer-format-3` pin.
4. **Symlinked root** (`controller_service.go:94`, `settings.go:32`). When the supplied spelling would be refused by the repair command, use the resolved root in it.
5. **Long repair command** (`refusal.go:47`, and the init response schema at 109). The text must point to the field that holds the command. Allow `data.command` for `migration_required` in the init response. Validate one rendered refusal with a long root against each affected local schema.
6. **Windows permission repair** (`refusal.go:36`). An explicit grant to a second account survives the advertised `icacls` command, so the next check refuses again. Print a repair that removes explicit grants too, for example a reset before the inheritance change. Pin the text in a unit test and say that it was not run on Windows.
7. **Tests that fail on Windows CI or at format 7** (`install/settings_test.go:144`, `:173`; `api/settings_status_test.go:88`; `status/controller_test.go:425`, `:435`). Compare with contract paths. Use a fixture that fits the format for the omission case, and a settings reader for the format 7 case, so WP09 can raise the format.
8. **Plain start of a running, unchanged unit** (`controller_service.go:94`). Slice 6 promises `unchanged`. Validate only when the call would start, stop or replace the controller.
9. **Service log codes** (the lead's grant, bus m-qmw7t4o1ynul2cubss0e3kslub). Add `admin_settings_missing` and `admin_settings_invalid` to `docs/design/slice-5-contracts/schemas/local/log-line.schema.json` and to the logger registry in `internal/api/observe.go`. Change the two expectations in `TestRunRequiresAValidSettingsFile`, and repin.

List every contract file and pin you change in the commit message **and in D112**, including the init response schema from item 5.

## Not required, with reasons

- **Status scans each project's commitments once per role.** Known limitation; revisit if a large root shows it.
- **`settings check` on an old store with no file names init first.** Init then names the migration: one extra step, no harm.
- **`install apply` doesn't validate the file.** Codex agrees it is outside this package; WP09 decides it with the apply row.
