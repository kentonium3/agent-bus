# Required check names and execution evidence

These names are case-sensitive. Each has one producer on PRs and pushes to main. The 16 existing non-sharded matrix rows always expand on their named native runner, with fail-fast disabled. Three Ubuntu reducers own the slice-1 names. The companion supplies the twentieth check.

| Exact check name | Producer job ID | Runner |
|---|---|---|
| Slice-1 vector gate (windows-latest) | `s1_windows` | ubuntu-latest |
| Slice-1 vector gate (ubuntu-latest) | `s1_ubuntu` | ubuntu-latest |
| Slice-1 vector gate (macos-latest) | `s1_macos` | ubuntu-latest |
| Slice-4a vectors (windows-latest) | `vectors-slice4a` | windows-latest |
| Slice-4a vectors (ubuntu-latest) | `vectors-slice4a` | ubuntu-latest |
| Slice-4a vectors (macos-latest) | `vectors-slice4a` | macos-latest |
| Slice-5 vectors and rehearsals (windows-latest) | `vectors-slice5` | windows-latest |
| Slice-5 vectors and rehearsals (ubuntu-latest) | `vectors-slice5` | ubuntu-latest |
| Slice-5 vectors and rehearsals (macos-latest) | `vectors-slice5` | macos-latest |
| Slice-6 vectors and rehearsals (windows-latest) | `vectors-slice6` | windows-latest |
| Slice-6 vectors and rehearsals (ubuntu-latest) | `vectors-slice6` | ubuntu-latest |
| Slice-6 vectors and rehearsals (macos-latest) | `vectors-slice6` | macos-latest |
| test (windows-latest) | `test` | windows-latest |
| test (ubuntu-latest) | `test` | ubuntu-latest |
| test (macos-latest) | `test` | macos-latest |
| Slice-4 native tmux (ubuntu-latest) | `native-tmux-slice4` | ubuntu-latest |
| Slice-4 native tmux (macos-latest) | `native-tmux-slice4` | macos-latest |
| Slice-4 vectors (ubuntu-latest) | `vectors-slice4` | ubuntu-latest |
| Slice-4 vectors (macos-latest) | `vectors-slice4` | macos-latest |
| all-pending | `all-pending` in the companion | ubuntu-latest |

## Family switches

The selection job publishes seven string outputs named `test`, `slice1`, `slice4`, `slice4a`, `tmux`, `slice5`, `slice6`. Only a real PR, a successful `select`, a complete set of seven valid switches and the literal string `0` for this family authorize omission. A missing or malformed switch invalidates the set. Use strict string comparison, e.g. `toJSON(needs.select.outputs.slice4) == '"0"'`, to avoid Actions' numeric coercion. On a selection failure publish no omissions and run everything. Output scope comes from the current run's direct dependency; there is no attempt token. See [selection rules](path-rules.md).

A vector-family omission applies to all its OS rows. For `test`, zero omits only Windows and macOS on prose PRs. **Ubuntu always runs the entire original test job**, including its whole-tree and applicable range hygiene scans. Any ordinary Go change runs the full test job on all three OSes. `all-pending` always runs and has no switch.

The 16 fixed native matrix rows and three reducers always instantiate. Override implicit upstream success so a failed selector still starts full work. Keep the existing OS coverage, family commands, pins, build tags, repetitions, service setup, failure probes, summaries and artifact controls. No workflow-level path filters or selection condition on a required name.

## Required work evidence

Each native row finishes with an `always()` verdict using the same event, selector result and family value as its work guard. On selected rows require raw success for every applicable action below. On intentionally omitted rows require the listed work steps to have actually skipped. A missing ID or unexpected skip, failure or cancellation cannot pass. OS-specific substeps remain scoped to their original OS. Checkout, tool installation and fixture-build failures already fail the job. The baseline `go build ./...` below is itself a verification gate. Preserve pipe failures and all existing positive PASS and anti-skip controls. No required work step uses `continue-on-error`.

| Family | Work whose silent omission fails the named row |
|---|---|
| `test` | `format`, `build`, `vet`, `test_all` (unchanged go test ./...), `hosted_catalogue`, `managed_clock`, `buildgate_named`, `stoppedstore`, `validate_1`, `validate_4`, `validate_4a`, `validate_5`, `validate_6`. Windows also requires `windows_refusals`, `windows_fallback`; Ubuntu requires `hygiene` in every case. |
| `slice4` | `offline_hosted`, `hosted_integration`, `origin_repeat`, `active_parked`, `gate4` including its pinned and current vector/step probes. |
| `slice4a` | `gate4a`. |
| `tmux` | `native_smoke`, including positive PASS on the provisioned tmux executable. |
| `slice5` | `gate5`, `rehearsals5`. |
| `slice6` | `gate6`, `service_smoke`, `rollback_timing`; Windows additionally requires `acl_audit`. |

Keep full-run diagnostic summaries and the existing uploads `slice4-vectors-<matrix.os>` and `slice4-native-tmux-<matrix.os>` on their original paths, including missing-file handling. Summaries report SHA and family disposition. A diagnostic success cannot repair failed work. The separate unconditional companion validates frozen slice 1 and runs `TestFrozenRunMatchesIndex`. Its single local call from CI supplies the same coverage on nightly/manual. Direct PR/main runs must produce exactly one `all-pending`.

## Slice 1

Each non-required slot calls `.github/workflows/slice1-shard.yml` directly, on its own native runner. Each reducer depends on `select` and the literal calls for its OS.

| Reducer | Direct slot job IDs, in index order |
|---|---|
| `s1_windows` | `s1_windows_1`, `s1_windows_2`, `s1_windows_3`, `s1_windows_4` |
| `s1_ubuntu` | `s1_ubuntu_1`, `s1_ubuntu_2`, `s1_ubuntu_3` |
| `s1_macos` | `s1_macos_1`, `s1_macos_2` |

When scheduled, each worker runs the unchanged managed gate on its assigned IDs and exports its own result as `outputs.manifest`. Preserve the targeted migration failure diagnostic on the owning slot. The reducer validates the latest direct slot conclusions and their manifests against the current run ID, SHA, slot, OS and full frozen inventory. An older producing attempt from the same run and SHA is valid when it is that slot's latest successful output. A latest failure, cancellation or missing result fails the reducer. On an authorized omission all the OS's calls must be skipped with no manifests. See [shard verification](shard-cli.md).

Acceptance checks all 20 literal names exactly once on full and reduced PRs. Suppressing a selected gate/test step must make its named row fail. The separate skipped-matrix naming probe is non-authoritative.
