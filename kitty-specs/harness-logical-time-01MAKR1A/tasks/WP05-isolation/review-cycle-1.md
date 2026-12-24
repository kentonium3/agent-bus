---
affected_files: []
cycle_number: 1
mission_slug: harness-logical-time-01MAKR1A
reproduction_command:
reviewed_at: '2026-12-24T14:12:06Z'
reviewer_agent: claude:claude-opus-5-6:reviewer-renata
wp_id: WP05
---

# WP05 review, round 1: changes requested

**Issue 1 (blocking): the route path is not found in an arm64 program.**
`internal/buildgate/catchup_isolation_test.go:47` and `:165`; cause in `internal/contracttest/clockwire/catchup_contractclock.go:99`.

- On arm64 the compiler turns `r.URL.Path != CatchUpRoute` into number comparisons. The bytes `/_contract/catch-up` are then nowhere in the program, not even in the `contractclock` build.
- `macos-latest` in CI is arm64. `TestCatchUpIsolation/contractclock/program/route_path` fails there every time: `text "/_contract/catch-up" in the program = false, want true`.
- It also breaks check 2 of the contract: on arm64 the search of the release program for the path and for `/_contract/` cannot find this comparison.
- Measured: tagged builds for linux, darwin and windows on arm64 have 0 hits; the same three on amd64 have 1.
- To repeat on Linux: `go test -c -o bg.test ./internal/buildgate`, then in `internal/buildgate` run `GOOS=darwin GOARCH=arm64 bg.test -test.v -test.run '^TestCatchUpIsolation$/.*/(files|program)'`. The test then cross-builds the programs.
- Smallest fix, tried in a scratch copy: in `catchup_contractclock.go` add `var catchUpPath = CatchUpRoute` with a comment that says why, and compare with `catchUpPath`. The text is then found on linux/amd64, linux/arm64, darwin/arm64 and windows/amd64, the darwin/arm64 run passes, and the tagged clockwire tests pass. The route and the contract stay the same. This is a noted out-of-map edit in WP04's file.
- Run the command above for darwin/arm64, darwin/amd64 and windows/amd64 before the hand-over and give the output.

**Issue 2 (not blocking, one line, please take it along): `NoSync` set directly under a new name.**
`internal/storage/bolt_nosync_test.go`, `TestDeferSyncCallers`.

- A new untagged `internal/storage/fast.go` with `db.NoSync = true`, called from `run.go`, is stopped only by the line cap. The same holds for `fast_windows.go`. A cap is raised by hand and is no isolation check.
- Fix, tried: add `".NoSync"` to the list of searched names. It flags the new file and passes on the present code.
