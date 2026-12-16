---
affected_files: []
cycle_number: 1
mission_slug: single-attach-per-conversation-01M9ZE2C
reproduction_command:
reviewed_at: '2026-12-16T13:17:51Z'
reviewer_agent: codex:gpt-6.1-sol:reviewer-renata
wp_id: WP01
---

# WP01 review, round 1 — Codex gpt-6.1-sol (read-only), 2026-12-16

1. **Likely — the vector does not prove “no bus request” or an untouched lease.** `docs/design/slice-1-contracts/vectors/cli-attach.json:1628` runs the duplicate without recording requests or taking the required before/after status snapshots. The final check at `:1805` explicitly ignores `lease_deadline`. A duplicate that refreshes the session or makes a read request before refusing can pass, provided the holder still receives the wake. **Fix:** capture status immediately before and after refusal and compare the relevant fields; add request observation attributable to the duplicate, accounting for legitimate holder traffic. This closes the explicit F-4/T005 gap.

2. **Plausible — literal CI coverage credits substituted codes.** `internal/contracttest/validate/coverage.go:130` immediately credits `expect.StderrCode`, bypassing the substitution exclusions applied to envelope codes below it. For example, a step declaring `stderr_code: conversation_held` with `subst: {"/expect/stderr_code": "template:busy"}` executes an assertion for `busy`, while `LiteralCICodes` credits `conversation_held`. This can falsely satisfy the coverage gate. **Fix:** exclude substitutions covering `/expect/stderr_code`, including substitutions inherited from enclosing steps, before granting literal coverage. One regression test should guard this false-credit risk. Fixture exclusion itself remains intact.

3. **Plausible — static validation misses uncatalogued stderr codes.** `docs/design/slice-1-contracts/schemas/vector.schema.json:466` accepts any matching identifier, while `checkCatalogue` (`internal/contracttest/validate/semantic.go:58`) skips expectations without `body.code`. Consequently, a misspelled `stderr_code` passes catalogue validation, contrary to the contract standard’s bidirectional conformance rule. The runtime matcher rejects unknown codes when supplied a catalogue, so this is a validation gap rather than a successful runtime false match. **Fix:** validate literal `stderr_code` values against the catalogue alongside envelope codes.

The catalogue message, remedy, owner, D92, and surfaces paragraph agree with the mission contract. The schema requires `stdout_empty: true`; the current vector asserts it correctly. The existing CLI timeout is 90 seconds, comfortably above the 10-second refusal wait.

Focused Go tests could not run: Go failed creating `/tmp/go-build…` because the filesystem is read-only. No files were edited and no Spec Kitty commands were run.
