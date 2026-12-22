---
affected_files: []
cycle_number: 1
mission_slug: admin-settings-01MADCDS
reproduction_command:
reviewed_at: '2026-12-22T08:18:17Z'
reviewer_agent: codex:gpt-6.2-astra:reviewer-renata
wp_id: WP03
---

# WP03 round 1: changes requested

Reviewer: Codex gpt-6.2-astra (high, read-only), 2026-12-22, on 4d6dc4be. Implementer: Claude Fable 5.2. Triage by the orchestrator. The full review is in the reviewer's output, given to the implementer.

## Fix now

1. **CLI accepts the two server codes.** Add `admin_setting_in_export` and `role_owner_ambiguous` to `responseCodes` in `internal/cli/client.go`, with a test through `acceptReply` for both. The two local codes stay out. This one edit outside owned_files is allowed.
2. **Vector overrides and shared setup.** `run.go` applies a vector's settings before shared setup, whose join assertions expect the fixture's own values (`commitment-ladder` / `team.json`). Once WP04 serves the file, a correct controller fails in setup. Make the change after setup with an edit and restart, or have setup expect the effective values. Keep the presentation assertions.
3. **Historical roots.** `hc-seat-configure-reopen` and `hc-status-reopen` start a format-3 binary through the ordinary hosted path, so the runner writes a settings file that migration should derive. Mark the root historical before its first start and keep that through migration. Add a test.
4. **No setting name on an everyday command.** `commitment.create` answers a worker with the pointer `/projects/.../role_limits/worker`. C-001 and the mission's `contracts/surfaces.md` win over the design: remove `pointer`. `limit_not_one` carries `limit` only. The next step says in words what clears each condition (the bus administrator allows one holder for the role; the role drops to one holder), and gives the `--owner-seat` command when a holder has a known seat.
5. **D112 and surfaces.md wording.** State AD-2 correctly: `commitment.create` tests the unheld limit at creation; while active or paused role-owned commitments remain, new admissions are held at 1. Raising the limit does not invalidate them. Add the exception for a rule-retired resume (`not_member` / `session_retired`), the missing-file precedence (pending restore and pre-cutover migration come first), the `seat status` repair at late redemption, the class name `everyday`, `controller.status` in both help lists, and the `unsafe_mode` repair. Say that agent-bus#296 later makes the away hold and resume window settings. Repin.
6. **Schemas that accept a wrong or empty result.** Bind data to code and operation:
   - `settings check`: setting names from the closed list; findings that need the store can't accompany `unchecked`; each warning kind requires its members.
   - `governance convert`: `unchecked` has an empty `differs`.
   - `controller.status`: the six new members are required for a cut-over store; `schema_version` is 1.
   - `controller migrate`: `admin_settings` required on a successful run or rerun to format 7 (both slices).
   - Snapshot manifest: digest and size required from format 7, absent before it.
   - `controller start`: add `migration_required` for a pre-cutover store.
   - `controller restore`: accept `{pending: "restore"}` in the enclosing union; confirmation digest per AD-7; no backup required when there was no live store.
   - Over-limit triplet (`limit`, `occupancy`, `source`) required together where it applies; `role_full` bound to `session.join` / `state_conflict` with seat, triplet and command.
   - `admin_settings_invalid`: non-empty `failures`. `admin_settings_missing`: `path`. `admin_setting_in_export`: `members`, `required_version` only for exports. `role_owner_ambiguous`: at least one condition, both allowed. The pending form only on its listed operations.
   - `data.command` only on the CLI operations that need it, never on an HTTP refusal.
   Put these in the operation schemas, not in `common` or the envelope that every MCP tool embeds: about 4.5 KB is left under the cap.
7. **Timer-only republish.** `gov-timer-only-republish` conflicts as soon as WP04 reads the file. Mark it expected red from WP04 until WP05 in contract-tests.md, and update the two rows the review names.

## Not required

- Per-name value ranges and per-reason failure details in the result schemas: the settings file's own schema and `internal/adminsettings` hold them.
- `install apply` (WP09), and floors and export version 3 (WP05), as ruled by the lead.
