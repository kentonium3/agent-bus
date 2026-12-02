---
affected_files: []
cycle_number: 1
mission_slug: slice-6b-service-01M8SBHG
reproduction_command:
reviewed_at: '2026-12-01T19:23:06Z'
reviewer_agent: codex:gpt-6.2-astra:reviewer-renata
wp_id: WP02
---

WP02 review cycle 1 (Codex gpt-6.2-astra as reviewer-renata, 2026-12-01; Claude review suspended by Kent's ruling until Dec 3). REJECT, with 2 blocking findings:

1. `docs/design/slice-6-contracts/surfaces.md:348` requires an `inactive` or `failed` unit to confirm a stop. A normal macOS stop uses `bootout`, which unloads the label, so the manager reports `absent`. An implementation following this text would return `service_unverified` after a successful stop and stall an update. Fix: state the per-manager quiescence conditions from plan R1-2. For launchd, the label is unloaded, the process has ended and the store lock is free. For systemd and Windows, the state is inactive/failed (or Ready/Disabled), with no activation pending and the lock free.

2. `internal/contracttest/gates/slice6b_definitions_test.go:27` rejects CRLF, but `.gitattributes` leaves the three goldens subject to checkout conversion. With `core.autocrlf=true`, every line becomes CRLF and `TestSlice6bDefinitions` fails. Fix: add `docs/design/slice-6-contracts/units/** text eol=lf` to `.gitattributes`. This is a sanctioned out-of-map edit of `.gitattributes`, which no 6b WP owns. Keep the byte check.

Notes (non-blocking): the schemas, goldens, run-bound stop request, journal steps and native_abs_path markers all match the plan.
