---
affected_files: []
cycle_number: 1
mission_slug: slice-6c-machine-01M8TQB2
reproduction_command:
reviewed_at: '2026-12-02T13:48:33Z'
reviewer_agent: codex:gpt-6.2-astra:reviewer-renata
wp_id: WP08
---

**Blocking findings**

1. **Likely — the Windows audit can pass with required ACL checks missing.** The first install walk starts after `newSmokeAllocation` has completed apply. By then the `.staging-*` release and `.copy-*` installer directories have been renamed. The later failed-release walk checks the quarantined directory after rename. Neither walk observes the temporary directories and their executables under their original names, and the test never interrupts and resumes an apply. Add deterministic observations at those publication and replay boundaries. Make the test fail when a required observation is missing, and emit a fixed stage label for each successful check. [install_acl_windows_test.go:21](/home/kgale/src/agent-bus/.worktrees/slice-6c-machine-01M8TQB2-lane-h/internal/e2e/install_acl_windows_test.go:21) · [plan.md:148](/home/kgale/src/agent-bus/.worktrees/slice-6c-machine-01M8TQB2-lane-h/kitty-specs/slice-6c-machine-01M8TQB2/plan.md:148)

2. **Plausible — a Windows test failure can disclose an environment-derived path in CI output.** The new atomic-temp test passes filesystem errors directly to `t.Fatal`. A Windows `*os.PathError` from temp creation includes the full path under the runner’s temp directory. The workflow publishes verbose test output through `tee`. Replace the raw errors with fixed operation labels and, if needed, a numeric Windows error code. [atomic_windows_test.go:19](/home/kgale/src/agent-bus/.worktrees/slice-6c-machine-01M8TQB2-lane-h/internal/platform/atomic_windows_test.go:19) · [ci.yml:475](/home/kgale/src/agent-bus/.worktrees/slice-6c-machine-01M8TQB2-lane-h/.github/workflows/ci.yml:475)

**Notes**

- **Likely — native acceptance evidence is still outstanding.** The specified `wp08/checks.txt` was absent. The available `integ3.txt` records local checks and cross-builds, and `vg3.out` records successful local vector runs. I could not verify a Windows ACL path matrix, Linux and Windows real-manager passes, or the macOS outcome for this commit. Keep `kentonium3/agent-bus#21` open pending that evidence.
- **Plausible — one ownership exception needs recording.** The driver’s implementation prompts authorize the three vector integration fixes and the non-Windows skip. I found no explicit sanction for editing the existing `internal/platform/pointer_windows_test.go`. Its temporary-junction assertion serves T033 directly. Record the exception or move the assertion into a WP08-owned platform test. [pointer_windows_test.go:37](/home/kgale/src/agent-bus/.worktrees/slice-6c-machine-01M8TQB2-lane-h/internal/platform/pointer_windows_test.go:37)

The new service rehearsal checks both CI opt-in variables before probing the manager and uses the existing allocation guard. I found no raw manager-output path in the new rehearsal. Lead cut 3 accounts for the omitted whole-install removal vector and rehearsal. I made no writes and ran no service tests.

REJECT
