# Quickstart: Verify Windows pinned file identity

## Run locally

From the repository root with Go 1.27.4, run the focused suite on Windows to exercise the swap paths on a filesystem that supports the fixture renames and junctions.

```sh
go test -count=1 -v ./internal/platform ./internal/install ./internal/service
go test -count=1 -v -run '^TestSizeGate$' ./internal/buildgate
go vet ./...
go test ./...
```

The same commands work on Linux and macOS. The Windows swap cases skip there, and the shared and Unix regressions still run. A cross-platform compile or vet can check build coverage. The Windows execution establishes the swap behavior.

Run the final size check after IC-01’s platform WP applies the approved 1,910-line platform gate in `internal/buildgate/gates_test.go`.

## Observe Windows red-then-green in CI

1. Add the tests and hooks with the old production behavior in place. Run the draft PR’s existing `test (windows-latest)` job. All 8 pairs must compile against the old APIs. For each hosted case, place the old-head hook between the successful path `Lstat` and the legacy self-comparison. Confirm that the lazy reopen resolves the twin in the swap arm and the original in the unchanged arm. Use the real record verifier or lock acquisition in both arms. [Hosted fixture design](research.md#swap-fixtures-and-behavioral-red-evidence)
2. Record the old head SHA, Windows run and job links, test and subtest names, intended failure assertion and passing no-swap control for each pair. Capture focused verbose Windows CI output if the job’s default output omits the controls. Check that the failure at the second registration open is the missing unsafe report even if repair already aborts there.
3. Apply the fixes and move the hosted hook to the equivalent boundary after coherent capture. Keep the fixture twins and behavioral assertions. Record the fixed SHA and Windows evidence that all 16 arms passed. Verify the repair entry keeps its DACL, the replacement evidence and root are refused, both registration mismatches stop repair before traversal, and the staging replacement remains intact with zero discard or publication attempts. For the hosted capture-error case, verify that acquisition was never attempted. Run the confirmed-absence control separately.
4. Verify the final head against the full Windows/Linux/macOS build, vet and test matrix, slice vector gates, package size gates and production identity audit. Apply the audit acceptance check to the sites retained by the 18:45Z ruling. Keep the red and green evidence together for review of swap/TOCTOU detection on Windows.

Plain `go test ./...` discovers the tests through the existing workflow. [CI workflow](../../.github/workflows/ci.yml) · [Pair inventory and size estimates](plan.md)
