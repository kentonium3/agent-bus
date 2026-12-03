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

## Observe Windows red-then-green in CI

1. Land the hook and test changes first on the implementation branch, with the old caller captures still in place. Use the draft PR's existing `test (windows-latest)` job and its `go test ./...` step. Caller regressions must compile against the old production APIs.
2. Before applying the fix, record the PR head SHA, run and job links, test and subtest names, and the actual refusal assertion that failed for each caller. Include successful no-swap control evidence. Go's default output can omit passing subtests and packages, so use the focused verbose command on Windows to capture the controls where necessary. Keep that log with the evidence and identify its revision and runner. For a passing hosted swap on the old head, check that the fixture proved the legacy ID load failed before the swap.
3. Land the platform and caller fixes, preserving the test expectations and fixtures, then record the green SHA and corresponding Windows run. Check that each case ran, refused the replacement and passed its no-swap control. Review the replacement DACL bytes and the root handoff, confirmed-absence and capture-error cases.
4. Verify the final head against the full Windows/Linux/macOS build, vet and test matrix, the slice vector gates, the package size gates and the production identity audit. Save the red and green evidence together for review of swap/TOCTOU detection on Windows.

Plain `go test ./...` discovers the tests through the existing workflow. [CI workflow](../../.github/workflows/ci.yml) · [Implementation plan](plan.md)
