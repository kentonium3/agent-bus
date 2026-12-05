# Quickstart · Slice 4e.2a2 verification

Offline only. Use the Go 1.27.4 toolchain with `GOTOOLCHAIN=local GOPROXY=off GOWORK=off`.

1. Full untagged suite: `go test ./...`
2. Full tagged suite: `go test -tags hostedintegration ./...` with both provisioned binaries, plus `-tags contractclock` where it applies.
3. Slice vectorgate, exactly as CI runs it.
4. Size gate: `go test ./internal/buildgate/` (caps rise only by measured deltas, in the same commit).
5. Count check: after adding vectors, IDs or rows, grep for hard-coded counts and ID lists.

The tagged suite proves, for both providers: stop, closeout, release (evidence and lost-handle), pruning, the two-homes claim, two successive resumes, the paused-work refusal and the own-run check with arm/abandon.
