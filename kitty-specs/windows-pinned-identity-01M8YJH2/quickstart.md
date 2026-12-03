# Quickstart: Verify Windows pinned file identity

## Run locally

From the repository root with Go 1.27.4, run the focused suite on Windows to exercise the swap paths on a filesystem that supports the fixture renames and junctions.

```sh
go test -count=1 -v ./internal/platform ./internal/install ./internal/service
go test -count=1 -v -run '^TestSizeGate$' ./internal/buildgate
go vet ./...
go test ./...
```

The same commands work on Linux and macOS. The swap entry points live in portable `_test.go` files and skip when `runtime.GOOS != "windows"`. The shared and Unix regressions still run. A cross-platform compile or vet can check build coverage. The Windows execution establishes the swap behavior.

Run the final size check after IC-01’s platform WP applies the approved 1,910-line platform gate in `internal/buildgate/gates_test.go`.

## Observe Windows red-then-green in CI

1. For each of WP02–WP05, add that WP’s tests and caller hook in a test-only commit that preserves its legacy production behavior. Run the draft PR’s existing `test (windows-latest)` job on that commit. The WP’s assigned pairs must compile, fail their intended swap assertions and pass their unchanged controls. For each hosted case, place the old-head hook between the successful path `Lstat` and the legacy self-comparison. Confirm that the lazy reopen resolves the twin in the swap arm and the original in the unchanged arm. Use the real record verifier or lock acquisition in both arms. [Hosted fixture design](research.md#swap-fixtures-and-behavioral-red-evidence)
2. For each pair, record its WP’s test-only SHA, Windows run and job links, test and subtest names, intended failure assertion and passing no-swap control from that same SHA. Capture focused verbose Windows CI output if the job’s default output omits the controls. Check that the failure at the second registration open is the missing unsafe report even if repair already aborts there.
3. Apply the fixes and move the hosted hook to the equivalent boundary after coherent capture. Keep the fixture twins and behavioral assertions. Record the final integrated SHA and Windows evidence that all 16 arms passed together. Verify the repair entry keeps its DACL, the replacement evidence and root are refused, both registration mismatches stop repair before traversal, and the staging replacement remains intact with zero discard or publication attempts. For the separate hosted lock regression, verify zero acquisition attempts after a non-absence capture error and successful acquisition on confirmed absence. For the separate hosted-record regression, verify unsafe on a non-absence capture error and the existing absent projection on confirmed absence.
4. Verify the final head against the full Windows/Linux/macOS build, vet and test matrix, slice vector gates, package size gates and production identity audit. Apply the audit acceptance check to the sites retained by the 18:45Z ruling. Keep the red and green evidence together for review of swap/TOCTOU detection on Windows.

Plain `go test ./...` discovers the tests through the existing workflow. [CI workflow](../../.github/workflows/ci.yml) · [Pair inventory and size estimates](plan.md)
