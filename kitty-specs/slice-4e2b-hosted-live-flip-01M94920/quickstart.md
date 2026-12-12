# Quickstart · Slice 4e.2b verification

Offline (every WP), using the Go 1.27.4 toolchain:
1. The full untagged `go test ./...` and the full tagged `go test -tags hostedintegration ./...`, with CI's fixture binaries where CI sets them.
2. The slice vectorgates (slice-4 is expected at 80 after WP05).
3. `go test ./internal/buildgate/` (caps rise by measured deltas only).
4. The count check: grep for hard-coded counts and ID lists when vectors, IDs or rows change.

Live (once, after WP05, with Kent's explicit go): worker B's runbook, Phases A–F, on the tagged candidate. Turn budget: 11 for Claude Code and 10 for Codex (NFR-001). A red run means no flip for that provider.
