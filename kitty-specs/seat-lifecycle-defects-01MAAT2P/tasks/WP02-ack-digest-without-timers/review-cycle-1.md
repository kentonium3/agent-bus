---
affected_files: []
cycle_number: 1
mission_slug: seat-lifecycle-defects-01MAAT2P
reproduction_command:
reviewed_at: '2026-12-21T02:50:52Z'
reviewer_agent: codex:gpt-6.2-astra:reviewer-renata
wp_id: WP02
---

Reviewer: Codex gpt-6.2-astra (high), cross-vendor, 2026-12-20. Round 1 of 2: REJECT (test only; production change matches D94).

**REJECT** — round 1. The production change matches D94. One required test needs a correction.

**Likely — the program digest test can pass while missing the regression T011 names.** After the timer-only publish, the test reads the program digest stored before the change. It next runs `program.configure` only after changing the directives. If reconfiguration started including project timers in the digest, both assertions would still pass. Both seats also acknowledge only project scope, so neither can receive a program-scope notice. Reuse this fixture with one acknowledged program holder and program standing wired. After changing the timers, submit the identical program configuration and assert `unchanged`, the original digest, and zero notices. Keep the directive edit as the positive control. [publish_test.go:497] · [publish_test.go:525] · [programs.go:59]

I found no mixed digest path across export, inspect, republication, enrolment, `notified_digest`, wake tools, or the bundle. Published role digests retain the complete role entry and v2 exceptions and programs. Effective digests retain applicable live exceptions, with program directives acknowledged separately. The approval comparison still uses the full project digest and returns `approval_stale` for an old approval after a timer change.

I independently reproduced all three D94 role pins, the unchanged project pin, and the exception pin change from `bf0c5e79…` to `10478bff…` by removing only `expiry`. The recorded red run shows failures for all nine timer fields and notices to both seats. I did not rerun Go tests in the read-only sandbox.
