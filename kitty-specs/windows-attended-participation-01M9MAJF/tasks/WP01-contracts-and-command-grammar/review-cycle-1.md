---
affected_files: []
cycle_number: 1
mission_slug: windows-attended-participation-01M9MAJF
reproduction_command:
reviewed_at: '2026-12-12T06:34:27Z'
reviewer_agent: claude:opus:reviewer
wp_id: WP01
---

# WP01 review, round 1 (claude:opus:reviewer, independent of the codex:gpt-6.1-sol implementer, 2026-12-12)

Verdict: changes requested. There is one blocking contract defect (R1-1). Fold R1-2 and R1-3 in the same round because each is a one-line schema change. R1-4 to R1-6 are notes only.

Evidence. These checks pass: `contract-test validate docs/design/slice-1-contracts` (0 errors), the gates, cli, buildgate and vectorgate tests, and the size gate (cli 7203/7203, +4 measured and honest). Against a freshly built binary, `contract-test run --cli <bin> --only <6 new ids>,cl-configure` gives cl-configure passed. The five command vectors fail at the launch/enroll step with `internal_error` (not built). `join-late-unscoped-same-hash` fails at step 1 because a different intent id comes back (supersede happens today). The vectors are well formed and non-vacuous.

## R1-1 (likely, contract error): cl-launch-new and cl-launch-resume cannot pass on Windows

- Location: `vectors/cli-local.json`, the `launch print` steps of `cl-launch-new` and `cl-launch-resume` (the `vars` on `/data/executable` and `/data/argv/4`).
- Problem: the schema requires `data.executable` and `data.wake_config_file` to be contract paths (`abs_path`, `^/`, which is `/C:/...` on Windows), and `argv[4]` to be the native F (`C:\...`).
  - `/data/executable` is compared to `provider.program`. That variable is not a path var (`internal/contracttest/run/target.go:26-35` marks only root, workspace.dir and similar), so `VarPath` gives no contract-path alternative and the comparison fails on Windows.
  - `/data/argv/4` is compared to `launch.wake`. That value is bound from `/data/wake_config_file`, so it is in contract form, and it is compared to the native argv. This also fails on Windows.
  - Both comparisons hold on Linux and macOS only.
  - The Slice-1 vector gate runs on windows-latest (`.github/workflows/ci.yml`, "Slice-1 vector gate"), and Windows is this mission's primary platform. So after WP05 these two vectors stay red on Windows, and WP05 does not own the vector or harness files needed to fix them.
- Fix (implementer's choice; this keeps the assertions and changes only the path forms):
  - Add `provider.program` to the path-var set in `run/target.go`. That is one line, and it is safe because `VarPath` is only an alternative spelling.
  - Express the argv[4] check in native form. For example, bind `/data/argv/4` from a native template of `{root}.launch/wake.json`, or add a native-spelling path variable for F. Do not just ignore `argv/4`.
  - Re-pin D83 / freeze-rows through the gate.
  - If you cannot test this on Windows, say so in the hand-in.

## R1-2 (plausible, cheap): `busy` puts retry_after_seconds in data, but the house convention puts it on the envelope

- Location: `schemas/cli/launch.print.response.schema.json`, the `busy` branch.
- Problem: the envelope already requires top-level `retry_after_seconds` on `busy` (envelope `allOf`). `contract.Refusal.RetryAfter` renders there, and no other CLI schema puts it in `data`. The new schema also requires `data == {"retry_after_seconds": 1}` (additionalProperties false). That forces WP06 to duplicate the value or to diverge from how every other busy result is rendered. The normative contract table says "data: retry_after_seconds 1", so the schema follows the draft literally; the draft itself is the miss.
- Fix: make `busy` data `refusal_data` (or null) and rely on the envelope's top-level `retry_after_seconds`. Record the deviation from the contract table as a one-line ruling or correction, the same way as the 5d03b4b correction. If the lead prefers the literal table, accept as is with a note.

## R1-3 (plausible, cheap): launch.print omits `internal_error`

- Location: the `launch.print` code enum.
- Problem: any unexpected local fault renders `internal_error`. Today's not-built path already does: `agent-bus launch print ... --json` returns `internal_error`, exit 3. The new schema rejects that document. `install.configure`, `controller.run` and the new `enroll.advance` schema all list `internal_error`.
- Fix: add `"internal_error"` to the enum.

## Notes (rare; no change required)

- **R1-4.** `join-late-unscoped-same-hash` is the only HTTP-step vector in the `cli` suite `cli-local.json`, and its index row sits under "Local commands". Every other join vector lives in `join.json`. It also duplicates the behaviour N4(d2) owns (posture rule 2). It is acceptable as a sanctioned sixth vector; consider moving it to `join.json` later (out-of-map for WP01).
- **R1-5.** The `cl-enroll-boundary` steps for conversations ...13 and ...14 pin pass-through of `not_found` and `choice_required`, which goes beyond the contract's two listed assertions. The acknowledgement choice label "Acknowledge the presented instructions" is implementation-chosen text that WP03 must now match. Both are fine; WP03 should know about them.
- **R1-6.** The `gates_test.go` cli row replaced the previous calibration comment (2026-12-11 lead recalibration history), and the inserted blank line re-aligns every later row. It is harmless, but the history now lives only in git.

## Checks that passed

- Both schemas match the contracts, including the 5d03b4b correction: `next_step` is null on ok/unchanged (enforced by the envelope), and the commands are in `data.command` / `data.next_command`.
- No secret-bearing member, and no new result codes.
- `instructions` is required exactly at `acknowledgement`, and `acknowledgement_required` forces boundary `acknowledgement`.
- The `install.configure` `unsafe_location` `oneOf` is exclusive, because `refusal_data.role` has no `wake_config`.
- The surfaces.md sections are faithful condensations, and the `session.join` sentence matches the round-2 ruling verbatim in substance.
- The D83 row and the freeze-rows pin pass the gate.
- The grammar rows and help work, and the not-built path returns one JSON document.
- The out-of-map edits are justified and named in the commit:
  - `commands_test.go` is the mechanical table pin.
  - The `cl-launch-unsafe/windows` exclusion is legitimate. A POSIX mode fixture cannot express a Windows DACL, and the Windows unsafe-file and unsafe-parent refusals are owned by E1 `TestInstallACLWindows` (plan S3), so the exclusion hides no gap.
