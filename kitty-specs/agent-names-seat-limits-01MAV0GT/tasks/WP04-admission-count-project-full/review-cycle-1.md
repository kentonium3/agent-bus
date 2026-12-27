---
affected_files: []
cycle_number: 1
mission_slug: agent-names-seat-limits-01MAV0GT
reproduction_command:
reviewed_at: '2026-12-27T09:30:38Z'
reviewer_agent: claude::reviewer-renata
wp_id: WP04
---

# WP04 review round 1 (2026-12-27)

Verdict on the code at ff6838ba: APPROVE, from reviewer-renata (Claude Opus 5.5, a same-vendor review; the implementer was Fable 5.2). The full notes are in reviews/wp04-review-1.md. WP04 goes back for one approved addition, class O.

## Class O (lead ruling m-9wth4jttwilfjs2x0emo2fsbud)
- In docs/design/slice-4-contracts/vectors/seat-entry.json, vector entry-admission, case reserved-slot:
  - when: "Another conversation joins the role through an ordinary join and acknowledges" becomes "Another conversation joins the role through an ordinary join".
  - expect: "choice_required with limit 1, occupancy 1 and source admin_settings. The reservation is unchanged." becomes "ok with a menu that lists the role as full with limit 1 and 1 holder, and no choice for it. The reservation is unchanged."
- Record it in D135 as class O, one case of prose. Regenerate any pin that moves through its update flag only (freeze rows and the slice-4 contract pins).
- The Go driver TestSeatEntryAdmission/reserved-slot must keep asserting that the reservation is unchanged.
- Change nothing else in the vector.

## Known limits (no change)
- occupancy_test.go:600: T027 is a new test function rather than a row. Accepted.
- occupancy_test.go:273: reserved-slot now refuses at the join. No Go test covers a mint refusing a reservation made between join and acknowledge. Recorded as a known limit.

## Carried to later WPs
- The compile-time check that the governance service satisfies ProjectLimits (the plausible finding at internal/api/wire.go:247) goes to WP06, the first WP that has both WP03 and WP05.
- join.choices still reports role_full when only the project is full. WP05 fixes it.

## Run before for_review
contract-test validate for slice 4; the gates package (TestFreezeRows, the slice-4 pins); gofmt -l; one untagged go test ./....
