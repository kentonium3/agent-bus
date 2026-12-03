---
affected_files: []
cycle_number: 1
mission_slug: slice-4c-hosted-01M8XF22
reproduction_command:
reviewed_at: '2026-12-03T11:05:54Z'
reviewer_agent: codex:gpt-6.2-astra:reviewer-renata
wp_id: WP02
---

## Blocking findings

1. **Plausible · environment-value disclosure.** `internal/install/hosted_feature_test.go:322` passes a path derived from `AGENT_BUS_4C_SWITCH_ROOT` to `snapshot`. If the record is missing or inaccessible, `internal/install/controller_test.go:54` prints the raw `*os.PathError`, including the environment value, to `go test` output. The ownership check and second snapshot at lines 347–349 have the same exposure. Use fixed failure messages for these operations. Verify with a sentinel fixture root and a missing record that the test fails and the sentinel is absent from captured output.

2. **Rare · lock identity defect.** `internal/install/hosted_feature.go:183–196` accepts whichever regular file occupies the lock path after `LockWithin` returns when the lock was initially absent. If that first lock file is replaced between acquisition and `Lstat`, admission can hold a shared lock on the original inode while configure acquires an exclusive lock on its replacement. Both then proceed. The later configure check also accepts the replacement because it was recorded as `lockInfo`. Verify the pathname against the **locked descriptor** after acquisition, including on first creation. Add a deterministic replacement test that expects `unsafe_location` and verifies release.

## Notes

- **Likely · size.** The recorded delta is 340 production Go lines across install (+326) and status (+14), above WP02’s 150–225 estimate. Install measures 7,951 against a 7,700 ceiling. The carry notes assign recalibration and the four integrated vectors to WP04. The recorded slice 1, 5 and 6 validations each report zero errors.
- All ten changed files are in WP02’s ownership map. I found no real OS service registration in the changed tests and no manager output path in the changed code.
- **Likely · public-hygiene rule conflict.** The commit message contains a session URL. `.kittify/charter/charter.md:73` permits session IDs, while `.kittify/charter-packs/directive/agent-bus-principles.directive.yaml:25` prohibits them. Omit the session trailer from the public commit to satisfy both rules.

REJECT
