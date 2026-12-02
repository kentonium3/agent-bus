---
affected_files: []
cycle_number: 1
mission_slug: slice-6b-service-01M8SBHG
reproduction_command:
reviewed_at: '2026-12-02T02:59:14Z'
reviewer_agent: codex:gpt-6.2-astra:reviewer-renata
wp_id: WP12
---

WP12 review cycle 1 (Codex gpt-6.2-astra, low). Driver dispositions (worker B, lean):
- The blocking finding is OVERRULED by the driver's WP12 ruling: the verified macOS GUI-domain gap covers the compatibility check. The journal encode/decode is platform-independent Go and is exercised on Linux and Windows CI. No change.
- The 'rare diagnostic disclosure' note: FIX, because the lead made R1-10 strict for anything reaching public CI logs. Make the physicalTempDir failure diagnostic fixed text. That's a sanctioned edit of internal/e2e/tempdir_test.go if it isn't WP12-owned.
- The 'plausible coverage gap' note: a follow-up, not fixed.

## Blocking findings

**Likely on a macOS runner without a GUI domain** — `internal/e2e/install_compat_test.go:22` calls `serviceSmokeEnv` before either pre-6b reader runs. A verified missing GUI domain therefore skips **all** of `TestInstallCompat`, and `.github/workflows/ci.yml:268` accepts that skip. T051 permits the gap for controller start, but still requires the pinned binary to read a closed 6b journal with controller steps. Separate the reader checks from the real-manager restart check. Produce the journal through the HEAD apply test seam on a runner without a GUI domain, run both pinned reader commands, and scope the permitted skip to the restart subtest.

## Notes

- **Plausible coverage gap** — `internal/e2e/service_smoke_test.go:73` starts the allocated unit directly through systemd while the store lock is held. That exercises the exit-2 restart policy, but skips T050’s separate assertion about the public `controller start` refusal. Assert the documented refusal first, then keep the direct systemd probe.
- **Rare diagnostic disclosure** — `internal/e2e/service_helpers_test.go:73` calls `physicalTempDir`, whose error path at `internal/e2e/tempdir_test.go:13` prints the raw filesystem error. If symlink resolution fails, that error can include the runner’s environment-derived temporary path. Use a fixed diagnostic for this failure. I found no raw manager output printed by the new smoke or compatibility tests.
- **Verification** — Commit `3b41667f` changes exactly the four owned files. Both new test entry points check the two CI opt-in variables before any manager call. The supplied checks record local validation and cross-builds. They do not establish three-runner CI success or PASS results for the eight real-manager vectors on Linux and Windows.

