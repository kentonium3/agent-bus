---
affected_files: []
cycle_number: 1
mission_slug: join-from-session-01MAMWND
reproduction_command:
reviewed_at: '2026-12-24T22:16:41Z'
reviewer_agent: claude::reviewer-renata
wp_id: WP04
---

# WP04 review round 1 (reviewer-renata, Claude Opus 5.5, 2026-12-24)

Verdict: changes requested, one finding at the bar. Everything else checked passes; see the end.

## Finding 1 (likely; meets the bar): an unsafe or unwritable state directory refuses claude instead of falling back

`internal/cli/claude.go:44-48`: in the attached path, an error from `writeClaudeConfig` (an `unsafe_location` from `stateFile` when the client state directory or its `claude/` subdirectory is loose, linked or unwritable, or an `InvokedExecutable` error) goes to `render(...)` and the launcher exits 2 without starting claude. Behind the alias, the operator's everyday `claude` is then refused. Normal operation can reach this: a state directory created loosely, for example by an older client, is enough.

Lead ruling (bus message m-q878h6ryrg2fopgu7xhxejql6t, 2026-12-24): fall back, don't refuse. When the launcher state directory is unsafe or unwritable, or attaching fails for any other reason, the launcher must:
- run plain claude with the operator's args unchanged: no `--session-id`, `--mcp-config` or channel flags, and `AGENT_BUS_CONVERSATION` removed as on the unattached path;
- write nothing into that directory, and prune nothing there;
- print exactly one stderr line saying the bus is not connected and why (the reason code, for example `unsafe_location`), and nothing on stdout.

A bus fault must never stop the operator starting claude.

Owning test: change the existing last row of `TestClaudeStart` (`internal/cli/claude_test.go:363-371`, the start with the MCP directory at 0755). It should assert that the fake started with argv exactly `--resume <named>`, the variable is not set, the exit code is the fake's 7, stderr is the one not-connected line, stdout is empty, and nothing in the directory was written or pruned (the `present(...)` check that is already there). Run `noSecret` on that run too, so the three-sentinel scan covers the fallback line. Don't add a new suite.

**Needs a lead decision before you fix, in the same round:** the ruling says "or attaching fails for any other reason". Read literally, that also covers a client that was never configured (`credential_missing`), which the WP and the current test (`claude_test.go:274-279`) treat as a refusal ("Silent downgrade" in the WP's risks, T019 step 1). Behind the alias, that refusal also stops plain claude for an operator who has not configured the bus. Ask the lead whether the never-configured case falls back as well. If it does, change that row the same way (fake started, args unchanged, one not-connected line naming `credential_missing`, sentinels absent) and keep the row, because the refusal scan is the one place the registration-secret sentinel is checked on stderr.

## Known limits (no change requested)

- `claude.go:57-60`: any `StartPlain` error prints "claude is not on the path.", including an exec failure of a program that was found, such as permission denied. Rare; wording only.
- `claude.go:44` and `57`: on an attached start where the provider is then not found, the MCP file has already been written and the prune has run. Harmless: the file is the launcher's own and is pruned after 30 days.
- The limits the WP already names stand: a session over 30 days may lose its MCP file, an operator MCP server already named `agent-bus` is not handled, and a wrapper named `claude` that calls `agent-bus claude` loops.

## Checked and passing

- The acceptance criteria other than the one above: the attached argv and variable, `--resume` without a minted ref, unattached with the one line and the outer value removed, a silent pass-through with no config, owner-only 0600 and 0700, and identical bytes on a second start.
- The three-sentinel scan: the MCP config, provider argv, stdout and stderr on the attached, pass-through and refusal runs.
- The prune: only regular `<uuid>.json` files over 30 days old, only in a real owner-only directory, never through a link.
- Red-first evidence for the security and data-loss assertions is in `~/agent-notes/join12-wp04/` (red-1, red-2 and the five red-3 mutations).
- Windows Ctrl+C: `signal.Notify` in `claude.go:52-56`.
- The `TestMain` fake-provider seam starts only under the base name `claude`.
- The `cli` cap: +143, with the reason recorded, in the same commit.
- No change outside the owned files apart from the declared cap row.
- gofmt is clean. Re-run on 2026-12-24: the tests in internal/cli, cmd/agent-bus, internal/launcher and internal/wake pass; TestSizeGate passes with cli at 12518 of 12518; the Windows vet is clean.
