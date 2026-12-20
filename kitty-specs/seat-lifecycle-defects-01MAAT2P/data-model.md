# Data Model: Seat lifecycle defects

No new stored entities. This mission changes how existing records are computed, read and used.

## Policy digest (unchanged)

- **What**: the operator's approval and change-detection digest for a project policy (`ProjectDigest`).
- **Inputs**: `schema_version`, `project`, `expiry`, all `roles`, and for v2 non-empty `exceptions` and `programs`.
- **Invariant**: any change to any published field, timers included, changes it. Publish approval (`approved_digest`) compares against it.

## Acknowledgement digest (changed)

- **What**: the digest a session acknowledges for a scope. Per role (`RoleDigests`), and per session as the effective role digest after live exceptions.
- **Inputs after this mission**: `schema_version`, `project`, one `role` (`role`, `limit`, `capacity`, `needs_approval`, `instructions`, `grants`), and for v2 non-empty `exceptions` (the effective digest drops `programs`, as today). **`expiry` is removed.**
- **Invariant**: a publish that changes only `expiry` leaves every acknowledgement digest unchanged.
- **Program scope**: the program directive digest (`program`, `projects`, `directives`, `role_filter`) is unchanged and holds no timers.

## Acknowledgement record (migrated)

- **Fields used**: session, scope (`project` or `program:<P>`), `digest`, `notified_digest`, acknowledged time.
- **Standing**: `current` when `digest` equals the acknowledgement digest now served for the scope; `stale` otherwise. This mission makes project standing **advisory** (it gates nothing). Program standing gates only program send, reply and history.
- **Migration (one-time, idempotent)**: for each record, compute the old-formula digest for its scope at the current policy. If the stored digest equals it, replace it with the new-formula digest (and the same for `notified_digest`). Otherwise leave the record unchanged. A record that cannot be evaluated is left unchanged and logged.

## Stale-standing reference (new data shape, in refusals and warnings)

```json
{"session": "s-…", "role": "worker", "scope": "project"}
```

- In a refusal that still depends on standing: `data.stale` is an array of these, naming whose standing failed (FR-005).
- In the `acknowledgement_stale` warning: the caller's own stale scopes, each with `next_step` naming the inspect command for that scope (FR-004).

## Roster entry (changed)

- A stale acknowledgement no longer excludes a candidate. An included entry may carry `reasons: ["acknowledgement_not_current"]` as information. The exclusion reason set no longer contains it for assignment.

## Seat workspace (read path changed)

- **Sources, in order**: explicit `--workspace` → bus seat record `workspace` (when the conversation has a seat) → wake-config `workspace` (new optional field, absolute path, written when `launch print` is given `--workspace`) → refuse `workspace_unknown`.
- **Invariant**: the current directory is never a source. A chosen path must exist and be a directory, or the command refuses with `workspace_missing`.

## Confirmation challenge (lifetime changed)

- **Fields**: handle (nonce), challenge text, outstanding/confirmed.
- **Lifetime**: one per wake supervisor process, kept across rejoins. Before this mission it lasted one `live` call.
- **Transitions**: none → outstanding (challenge sent) → confirmed (matching answer). A non-matching answer is discarded (D93). A rejoin keeps the state: outstanding stays outstanding with no new prompt; confirmed reports readiness for the new session. A launch-bound readiness expiry while confirmed starts one new challenge.
- **Invariant**: at most one outstanding challenge per supervisor (NFR-001).
