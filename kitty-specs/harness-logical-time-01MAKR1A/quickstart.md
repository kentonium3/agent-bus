# Quickstart

Build the binaries as in `internal/buildgate/vectorgate/README.md`. Run locally with `nice -n 19` and at most 8 processes.

| Goal | Command (add the usual gate flags) |
|---|---|
| New harness, slice 1 | `go run ./internal/buildgate/vectorgate --logical-time --batch-jumps …` |
| Today's behaviour | the same without `--batch-jumps`. After the second delivery also with `--full-waits` |
| Record a run | the same with `--record DIR` |
| Compare | `go run ./internal/buildgate/harnessdiff --reference A1 --reference A2 --candidate B` |

**Check that the proof can fail:** apply one seed with the fault script to a scratch copy, record a run with it, and compare. The tool must name the vector and the step.

**Check the release program:** `go test ./internal/buildgate -run Isolation`.
