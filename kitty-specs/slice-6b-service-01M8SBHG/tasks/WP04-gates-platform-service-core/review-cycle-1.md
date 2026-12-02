---
affected_files: []
cycle_number: 1
mission_slug: slice-6b-service-01M8SBHG
reproduction_command:
reviewed_at: '2026-12-01T20:15:19Z'
reviewer_agent: codex:gpt-6.2-astra:reviewer-renata
wp_id: WP04
---

WP04 review cycle 1 (Codex gpt-6.2-astra as reviewer-renata, 2026-12-01). REJECT, with 2 blocking findings. Note: the platform gate of 1,650 is a lead ruling (2026-12-01 20:05Z, '(9): 6b WP04 measured').

## Blocking findings

1. `internal/service/render.go:25` treats the systemd executable path like an ordinary argument. An install under `Sam's Tools` passes `Unit.Check`, but systemd rejects the apostrophe in the parsed executable path. An install under `tools$local` renders as `tools$$local`, and systemd looks up that different executable before it expands arguments. Correct the Linux executable-path rule in the plan and renderer. Return `unrepresentable_path` for paths systemd rejects, preserve literal dollars in executable lookup, and add fixture tests with these characters in `Exe`. The existing quoting test puts them in `BusRoot`. [systemd executable validation](https://github.com/systemd/systemd/blob/main/src/core/load-fragment.c#L930-L934) · [character rules](https://github.com/systemd/systemd/blob/main/src/basic/string-util.c#L1100-L1106) · [executable lookup](https://github.com/systemd/systemd/blob/main/src/core/exec-invoke.c#L6451-L6462)
2. `internal/platform/userfile.go:11` introduces `PublishUserFile`, but no test in the commit calls it. A regression that permits publication through a symlink or changes permissions on an existing service directory would pass the recorded suite. Add the T016 temporary-directory tests for initial publication and replacement, `0600` file mode, unchanged `0755` parent mode, and refusal of writable parents and symlinked parents or targets. On Windows, cover ordinary-directory success, the published file’s owner-only DACL, and reparse-point refusal. Run those cases on their native CI hosts.

## Notes

- All ten files changed by `c35c89f4` are WP04-owned. The wider recorded range adds only Spec Kitty tracking changes. All three required golden vector IDs are present. The changed tests use fixtures, invoke no service manager, and read no process environment. I found no public-hygiene issue in the patch.
- The recorded sizes are platform **1,576 / 1,650**, service **216 / 1,300**, and total **27,989** tracking only. The supplied plan sets platform at **1,550**. I found the request for recalibration `(9)` and the matching commit comment, but no lead decision in the supplied review evidence.
- The orchestrator recorded zero validation errors for slices 1, 5, and 6. I independently checked formatting on every changed Go file. Native macOS and Windows test execution remains unverified by `checks.txt`.

