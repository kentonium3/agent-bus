# Contract deltas: guard-bypasses-01MAFF8S (freeze row D120, amends D107)

One wire change (K-11, the lead's Q2-B ruling: refusal data only). Everything else is text and description only:

| ID | Where | Change |
|---|---|---|
| K-1 | `slice-1-contracts/surfaces.md`, remembered request (~1068) and the local-files list (~2497) | The path becomes `enroll-request/<sha256-hex(C)>.json`. Removal happens only while the triggering session is still saved. |
| K-2 | surfaces.md, last-named-scope bullet (~1072) | The guard also runs at every first-join replay, which keeps the attempt; under the store lock with a first-join send's local record; and inside `retainAcknowledgement`'s lock. |
| K-3 | surfaces.md, steps 0 and 5 (~1090, ~1096) | Auto-pick applies only when open choices and `full_roles` together name one project. With no `full_roles`, the run stops at `project`. |
| K-4 | surfaces.md, convergence rule (~1093, ~1104) | Exception: attach's launch-bound first join carries the last named scope. |
| K-5 | surfaces.md, `state_conflict` row (~1115) | Adds the replay and launch-join sources. |
| K-6 | surfaces.md, Known limitations (~1146-1166) | Removes D6-03 to D6-06, D6-11 and #303. Keeps D6-08 and D6-12. Adds the residuals in research.md §7. |
| K-7 | surfaces.md, wake channel | attach's launch join carries the named scope and logs the refusal. The wording depends on Q2. |
| K-8 | `slice-1-contracts/freeze.md` | New row D120 after the last row of "Phase-5 contract changes (slice-2)", plus a rollout note: "finish or cancel any in-progress enrolment before upgrading; an orphaned old-name request file is ignored and can be deleted". |
| K-9 | `internal/contracttest/gates/testdata/freeze-rows.txt` | D120 pin. |
| K-10 | `schemas/local/enroll-request.schema.json` | Title path and description only. `$id` and members are unchanged. |

| K-11 | `session.join` launch refusal (`state_conflict`), its catalogue text and two slice-1 vectors | Data is returned only when there is no `attach_handle`, the launch proof matched, and `seatPrincipal` accepted the caller. Then the scope-mismatch refusal carries the existing `refusal_data.choices` with one choice: `{number: 1, approver: "agent", label: "Join as this seat's reserved scope, <role> in <project>", command: "agent-bus enroll advance --conversation <C> --project <P> --role <R>"}`. Every other launch refusal stays bare. There is no schema change. Ruled by the lead on 2026-12-22 (m-pu5z4v5gp5szap13auweg4pz3x; shape m-8yubta3tomf9mig960xvvov7h0). One vector shows the choice on the proof-bearing form, and one shows its absence on the hosted-handle form. |
