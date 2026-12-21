---
affected_files: []
cycle_number: 2
mission_slug: seat-lifecycle-defects-01MAAT2P
reproduction_command:
reviewed_at: '2026-12-21T01:48:35Z'
reviewer_agent: codex:gpt-6.2-astra:reviewer-renata
wp_id: WP01
---

Reviewer: Codex gpt-6.2-astra (high), cross-vendor, 2026-12-20. Verdict: REJECT, round 2 of 2 (cap reached; lead decides).

**REJECT** — WP01, round 2 of 2, commit `88a11e3f`. Three likely findings meet the blocking cap.

| Rank | Location | Finding |
|---|---|---|
| Likely | `vectors/governance-republish.json:7859`, `:8124`, `:14260` | Three inspect responses require `acknowledgement_stale` for `worker3`. The exception targets `worker.base` only. `worker3` acknowledged the unchanged worker role on its own base, so its reads should return `warnings: []` both before and after expiry. Keep the warning for the affected `worker` and correct `contract-tests.md:485`. |
| Likely | `freeze.md:349`; `docs/design/slice-5-contracts/vectors/retention.json:1114`, `:1143`, `:1600`, `:1628`, `:2615` | D102 says slice-5 bodies are partial matches. The harness applies the listed pointer rules and then compares the entire body (`internal/contracttest/match/body.go:139`). These five refresh expectations omit `data.expiry` and leave it unmasked, so a correct WP06 heartbeat will fail all five. Update the expectations and the affected stored-receipt checks, including `retention.json:1214`. The timer-only vector itself correctly pins the published expiry on both heartbeat and rejoin. |
| Likely | `surfaces.md:1075`, `:2020`; `docs/design/slice-4a-contracts/surfaces.md:159` | The revised attach instructions still conflate a fresh continuity rejoin with replay of a saved rotation. Line 2020 says both return `joined`, although a pre-cutover receipt can replay `awaiting_acknowledgement` with a null session. Line 1075 still prescribes exit 2 on expiry, and slice 4a still requires fresh confirmation. Specify promotion only for a verified `joined` result, preserve settlement of a saved waiting receipt, and limit confirmation to the process-start rule. |

Two plausible findings are nonblocking.

- `contract-tests.md:439`, `:444`, `:449`, `:450` — The WP06 dependency belongs on `msg-program-held-revoked` and `msg-program-role-filter`, which assert the warning. The room-wide and isolation vectors expect empty warnings.
- `vectors/store-migrate.json:1726`, `:1746` — The lead and worker receive the same synthetic old digest. Distinct values would let the existing preservation assertions catch a digest copied between sessions. **B1 passes** for both new migration vectors.

The replacement bearers, stale send and defer replays, two ordered program notices, timer digest comparisons, single instruction-change notice, and affected worker’s expiry warnings match the rulings. The fixed refusal text, `data.stale`, current-session omission, delivery lookup, and required `workspace_missing.data.path` also check out. The migration vectors cover delivery-byte preservation and corrupt-store rollback, with the agreed snapshot and restore checks assigned to WP03.

I reviewed read-only. `git diff --check` passed. I did not run `go test`.
