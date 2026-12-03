# Data Model · Slice 4c hosted launch foundations

The bbolt format stays 3. The existing seat, reservation, receipt and delivery families retain ownership. The suite feature file is the durable addition.

| Entity | Owner and key | Durable shape or boundary |
|---|---|---|
| Hosted feature record | Install, `<suite-root>/hosted-feature.json` | Closed v1 object `{schema_version, hat, origin, enabled, program, home}`. Hat and origin bind the suite. Program and home are trusted absolute paths. First enable requires both. Disable retains them. Publish atomically with mode 0600. Absent means default off. |
| Suite fence | Platform lock, stable `<suite-root>/hosted-feature.lock` | Shared from the protected admission read through its refusal decision. Exclusive across configure's protected read, disable snapshot and atomic publication. Released on every exit. It is process-scoped exclusion with no persisted switch step or switch journal. |
| Controller hosted status | Status, suite-scoped projection | `{setting, source, health}`. `setting` is on/off/unknown, `source` is default/feature_record, and `health` is ok/unsafe/unreadable/corrupt. Unusable records are unknown with their health. No program/home, proof, bearer or visibility/capability fields. |
| Eligible hosted start | HTTP request, server-owned seat ID | After authorization, keyed replay and eligibility, the protected feature read and local ownership checks determine the refusal. No launch ID or receipt is allocated. |
| Configured seat, reservation and receipt | Membership and storage, existing seat/launch IDs and keyed operator receipt | Only the pair allowlist changes. A seat has at most one reservation. Preserve seat configuration, saved conversation/title, hold epoch and historical receipt. Fresh hosted starts and resumes cannot commit while `HostedLaunchAllowed()` is false. Existing receipts can replay without a new check or effect. The same policy refuses legacy hosted bind/readiness/report/stop effects. Unresolved reservations continue to block duplicate work. |
| Attempt and local reservation journal | 4b CLI, attempt ref and `launches/<launch_id>.journal` | Keep current v1 fields and original optional target. Terminal dispatch retains the existing launch lock and owner-protected atomic write. |
| Ordinary delivery | Messaging, existing delivery ID and recipient | Preserve pending and consumed state under existing inbox and work authority. No queue arm, outcome facet, detail field or ledger in 4c. |

## Switch and reopen invariants

Disable serializes with admission. Live hosted sessions, dispatches and unresolved reservations block disable until cleared. An absence of a record means off and needs no write on an already-off request once blockers are checked. An interrupted replacement leaves a complete committed version. Repeat against that version, preserving other suites, threads, rosters, reservations and deliveries.

Strictly reopen base format-3 data and candidate writes. Validate both original D63 journal forms against the journal schema. Confirm status and receipts after reopen and validate the unchanged delivery shape. Keep `disabled` counters and log code closure. Existing operation/rule names suffice.
