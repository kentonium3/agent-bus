---
affected_files: []
cycle_number: 3
mission_slug: slice1-gate-3os-01M8SJ76
reproduction_command:
reviewed_at: '2026-12-01T22:07:36Z'
reviewer_agent: codex:gpt-6.2-astra:reviewer
wp_id: WP02
---

# WP02 reopened: Check-in B run 1 failed on Windows (PR #94, run 46753645680, head 082caf8)

Windows slice-1 vectorgate: 315 passed, 3 excluded, 0 gaps, 3 product failures, all in the new Windows harness file-mode code:
- cl-configure (cli-local.json /vectors/0/steps/4): "cannot perform make_dir"
- cl-install (cli-local.json /vectors/4/steps/1): "cannot perform loosen_config_dir"
- cli-retry-key-file (cli.json /vectors/9/steps/3): "cannot perform write_file"
Windows go test: internal/contracttest/run TestHarnessFixtureModes (harness_test.go:306, "cannot perform make_dir") and TestChannelCandidateAssertsOwnerAndNonce (provider_test.go:1077, "cannot perform write_file").
Linux and macOS: all green. This code was only compile-checked locally, so this is its first real Windows execution.
