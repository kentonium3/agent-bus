---
affected_files: []
cycle_number: 1
mission_slug: slice-6c-machine-01M8TQB2
reproduction_command:
reviewed_at: '2026-12-02T10:44:04Z'
reviewer_agent: codex:gpt-6.2-astra:reviewer-renata
wp_id: WP06
---

**Blocking findings**

1. **Plausible · security defect** — `internal/service/record.go:272` trusts `bus_root` from a record before verifying its owner or that it represents a valid registration. `internal/install/repair.go:96` also accepts the install root itself as a nested bus. If `units` was writable before repair, a foreign-owned record naming the install root and matching its public name hash can make repair skip the entire tree, including that record. Repair can then report success with unsafe permissions still present. Verify the directory and record owners by handle, validate the registration against this install, and require a strict descendant before honoring an exclusion. Add a regression where the forged record names the install root and repair refuses before pruning.

2. **Rare · data loss** — `internal/install/prune.go:159` strips `.staging-` and then `.failed-` from the same name. An unknown directory named `.staging-.failed-<valid-operation-id>` therefore qualifies for recursive deletion. If it contains `agent-bus` or the release manifest, repair can delete those files despite the requirement to preserve unknown layouts. Strip exactly one recognized prefix and validate the entire remainder. Test that the double-prefixed directory and its contents survive.

**Notes**

- **Plausible** — `internal/install/repair.go:94` reports `units` for every registration-read failure. A symlink or special object at `units/<unit>.json` leaves the operator with a valid directory to inspect and no indication of the offending entry. Return the specific path alongside a sanitized error.
- **Plausible** — `internal/install/repair.go:68` grants execute permission to any regular file named `agent-bus` anywhere below `releases` or `installer`, including unknown nested layouts. Restrict executable recognition to the immediate binary in a recognized layout. Reuse that classification during pruning.
- **Likely · size** — The supplied run fails the size gate at install 6,775, platform 1,767 and service 2,006 lines. WP06 added 399 install lines against the revised target of 260. Two concrete cuts are to consolidate candidate classification and permission-mode selection across repair and prune (estimated 8–12 lines), and combine the final journal/file deletion branches in `pruneCandidate` with their type checks (estimated 4–6 lines). Neither requires weakening ownership checks or retention pins.
- The only out-of-map files were the sanctioned service record implementation and test. I found no changed test that invokes a real OS manager, no raw manager output or environment dump, and no public-hygiene violation under the current charter. The supplied evidence records schema validation and cross-builds. It does not establish native Windows execution or the two end-to-end vector results. The scoped-removal replay followed by rollback remains assigned to WP08.

REJECT
