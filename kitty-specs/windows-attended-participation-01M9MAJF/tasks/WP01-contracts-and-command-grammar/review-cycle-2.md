---
affected_files: []
cycle_number: 2
mission_slug: windows-attended-participation-01M9MAJF
reproduction_command:
reviewed_at: '2026-12-12T06:49:02Z'
reviewer_agent: claude:opus:reviewer
wp_id: WP01
---

# WP01 review, round 2 (claude:opus:reviewer, independent of the codex:gpt-6.1-sol implementer, 2026-12-12)

Verdict: changes requested, on one finding (R2-1). The R1-1 fix trades the separator problem for a parent-DACL problem, so cl-launch-new and cl-launch-resume still cannot pass on Windows. This is the cap round. After this, the lead decides whether to fix, accept with a note, or park.

## Round-1 items

- **R1-1, executable half: fixed.** `provider.program` is now in `x.pathVars` (target.go:37), so `VarPath` offers the contract-path spelling for `/data/executable`. The provider_test assertion names the risk.
- **R1-1, argv[4] half: fixed for separators, but see R2-1.** `/data/argv/4` is now a native template, not the contract-form `launch.wake`.
- **R1-2: fixed.** The busy `data` is `refusal_data`. The dated contract correction 83a74e7 and the surfaces.md row agree.
- **R1-3: fixed.** `internal_error` is in the enum.
- **R1-6: fixed.** The cli row carries the prior calibration history, and there is no column re-alignment. One leftover: the `install` row moved below `launcher`, and the original order is not restored. That is cosmetic and needs no action.

## R2-1 (likely, contract/vector error): the new wake path has a permissive parent on Windows

- **Location:** `vectors/cli-local.json`. The `cl-launch-new` and `cl-launch-resume` steps use `template:{root}.launch-wake.json` in both the `/cli/argv/4` substitution and the `/data/argv/4` template.
- **Problem:** the old path was `{root}.launch/wake.json`. Its parent, `{root}.launch`, does not exist, so `install/wakeconfig.go` `makeParents` creates it owner-only through `platform.CreateOwnerOnlyDir`. The new path is `{root}.launch-wake.json`, so F's immediate parent is now the harness's `x.tmp`. That directory already exists and is created by `os.MkdirTemp("", "contract-test-")` (run.go:318), which leaves an inherited, unprotected DACL on Windows.
  - The launch-print contract (F-03, 2026-12-12) says that on Windows, when F's existing immediate parent fails `platform.CheckOwnerOnly`, the result is `unsafe_location` with `path` set to the parent.
  - `checkOwnerDACL` (platform/owner_windows.go:290) requires `SE_DACL_PROTECTED` and owner-only ACEs. An inherited %TEMP% child fails both.
  - So once WP06 lands the F-03 parent check, both vectors return `unsafe_location` on windows-latest instead of `ok`/`unchanged`. WP05 and WP06 do not own the vector or harness files, so they cannot fix this.
  - Linux and macOS are unaffected, because the parent is not checked on POSIX and `x.tmp` is 0700 there.
- **Fix (suggested; implementer's choice):** keep a non-existent subdirectory as the parent, so the product creates it owner-only, and express F as a native path variable instead of a template:
  - In `run/target.go`, add `"launch.wakefile": filepath.Join("launch", "wake.json")` to the seeded path map. It must be joined under `x.tmp` the same way as the others, which gives `x.tmp/launch/wake.json` with native separators and marks the variable in `pathVars`. Also add the name to the known-variable list in `internal/contracttest/validate/vars.go:74`.
  - In the vectors, use `"/cli/argv/4": "launch.wakefile"` and `"/harness/args/wake_config": "launch.wakefile"` as substitutions, and `"/data/argv/4": "launch.wakefile"` under `vars` instead of `templates`.
  - This avoids both the mixed-separator problem, whatever `launch print` does with `filepath.Clean`, and the permissive parent. Alternatively, go back to `{root}.launch/wake.json` and pin in the contract that argv[4] is F verbatim (not cleaned). That is weaker, because it relies on WP05 not cleaning F.
  - Re-pin D83 / freeze-rows if the freeze text changes. If you cannot run this on Windows, say so in the hand-in.

## Notes (rare; no change required)

- In `provider_test.go` (`TestProviderProgramSeed`), the new `pathVars` assertion runs before the `err` check from `setupTarget`. On a setup failure it reports a misleading message instead of the error. Cosmetic.

## Checks that passed (2026-12-12, Linux)

- `contract-test validate docs/design/slice-1-contracts`: errors=0 (schemas=156, vectors=331).
- `contract-test run --cli <fresh build> --only cl-configure,<6 new>`: cl-configure passed. The five command vectors fail at the launch or enroll step with `internal_error` (not built). `join-late-unscoped-same-hash` fails at step 1 with a different intent id (supersede happens today). All failures are for the right reason.
- `go test -count=1 ./internal/contracttest/... ./internal/buildgate/... ./internal/cli`: all ok. gofmt is clean.
