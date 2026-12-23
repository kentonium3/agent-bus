---
affected_files: []
cycle_number: 1
mission_slug: admin-settings-01MADCDS
reproduction_command:
reviewed_at: '2026-12-22T11:51:06Z'
reviewer_agent: codex:gpt-6.2-astra:reviewer-renata
wp_id: WP05
---

# WP05 round 1: changes requested

Reviewer: Codex gpt-6.2-astra (high, read-only), 2026-12-22, on 15efd8b9. Implementer: Claude Fable 5.2. Triage by the orchestrator.

## Fix

1. **Converter hides invalid rules** (`convert.go:49`). A version 1 file with an exception was invalid before and becomes publishable with that exception active. Check the restrictions of the source version before rewriting it. Refuse an unknown member inside `expiry` or a role at its pointer instead of dropping it with the parent.
2. **Output file** (`internal/cli/governance_convert.go:33` and its test at 55). Create it with `platform.CreateOwnerOnly`, and check it in the test with `platform.CheckOwnerOnly`: the current mode-bit assertion can't hold on Windows.
3. **Repair quoting on Windows** (`governance_convert.go:78`). Use the repository's existing OS-aware quoting (see `internal/install/render.go`; move or inject it if the import rules require that) instead of a second quoting function.
4. **Long stale-approval repair** (`governance.publish.response.schema.json:144`, CLI). Allow `data.command` for `approval_stale` and add one validated case above 300 characters.
5. **MCP surface scan** (`surface_test.go:122` and `:263`). This guards the owner's rule, so close both gaps: scan decoded keys and string values instead of serialized JSON, and send a planted tool descriptor through the same collector that the real tools use, so that the test fails if schema collection is removed.
6. **File list.** D112 lacks the two gate test files, the two pin files and tool-schema-bundles.json. The commit message of daa2df77 lacks the removed `schemas/inputs/governance-export-v2.schema.json`: name it in the message of the fix commit. Repin.
7. **Timer-only republish.** After the restart, plan the unchanged export once and compare it with `timer.a`, to catch an approval that drifts with a timer.

## Not required, with reasons

- **`repos` dropped on publish.** Mission C's approved WP03 (its lane-c) adds the list to publication, storage and the approval digest. Adding it here would create a second version. This mission checks it after the merge; it is recorded on WP13.
- **Byte-for-byte output.** The converter must keep rules, values and member order, and it does. Reindenting is acceptable.
- **Links in the input or parent path.** The operator names both files on their own computer.
- **A file name that starts with two hyphens.** Rare.
