---
affected_files: []
cycle_number: 1
mission_slug: slice-4e1-live-harness-01M90B4B
reproduction_command:
reviewed_at: '2026-12-04T12:03:22Z'
reviewer_agent: codex:gpt-6.2-astra:reviewer-renata
wp_id: WP02
---

## reviewer-renata · Codex gpt-6.2-astra · 2026-12-04 · WP02 cycle 1

1. **Likely · blocking — The documented live invocation selects the wrong repository root.** At [hosted_live_guard_test.go:56](cmd/agent-bus/hosted_live_guard_test.go#L56), `../..` assumes the working directory is `cmd/agent-bus`. The quickstart launches the compiled test binary from the repository root. From this lane root, `../../go.mod` resolves to `/home/kgale/src/agent-bus/go.mod`, so the check succeeds while protecting the main checkout’s `.t3` and overlooking the lane’s `.t3`. From the main checkout root, the same calculation refuses every base if the grandparent lacks `go.mod`. Resolve the enclosing module from the actual working directory and test both launch locations.

2. **Plausible — The partial-input assertion can hang after its timeout.** At [hosted_tty_test.go:142](cmd/agent-bus/hosted_tty_test.go#L142), the test reads the blocking slave before checking whether `Poll` reported readable input. If the newline never becomes readable, the subtest can stall until the outer Go test timeout. Check `POLLIN` before reading and use a nonblocking descriptor for the readback.

3. **Rare — A foreground signal during restoration can leave echo disabled.** At [hosted_tty_test.go:51](cmd/agent-bus/hosted_tty_test.go#L51), the fresh context protects the restore command from Go context cancellation. A terminal-generated SIGINT can still reach the `/bin/stty` child directly through the foreground process group. If it exits before applying the saved mode, the helper discards the code but leaves the terminal altered. The PTY rows signal only the Go child after the prompt. A bounded retry of the saved mode would cover a transient interrupted restore.

This was a static, read-only review. Linux execution and Darwin build checks are driver-reported. Darwin PTY execution remains pending.

REJECT
