---
affected_files: []
cycle_number: 3
mission_slug: admin-settings-01MADCDS
reproduction_command:
reviewed_at: '2026-12-22T13:52:36Z'
reviewer_agent: codex:gpt-6.2-astra:reviewer-renata
wp_id: WP08
---

# WP08 narrow check of fix 1: one small commit

Reviewer: Codex gpt-6.2-astra (high, read-only), 2026-12-22, on 442de9bf. The restart fix works; one rare point remains. The lead ruled (bus m-hsys6vv0m9scj4agfrzkkn4xp6): one commit, written by Opus, then approve with no further Codex check. **This commit is not Codex-reviewed**; the post-merge review at xhigh covers it.

1. `cli.ProbeRootStatus` (`internal/cli/root_status.go:44`) reads the reply case-sensitively, so a second member `Store` can't replace `store`. One test that fails first. Run the update commands' tests too, since they share this reader.
2. `internal/install/settings_test.go:207` expects the POSIX `&&`. Use the expectation for the running platform.

Notes not taken up: a trust file that is a FIFO (rare); a `settings init` line without `--install-root`, because init doesn't know the install root.
