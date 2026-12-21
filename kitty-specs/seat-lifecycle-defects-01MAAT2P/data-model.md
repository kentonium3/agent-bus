# Data Model: Seat lifecycle defects

No new stored entities. One store format step (3 → 4) changes what existing acknowledgement records hold. Revised after post-plan review round 1.

## Policy digest (unchanged)

- **What**: the operator's approval and change-detection digest for a project policy (`ProjectDigest`).
- **Inputs**: `schema_version`, `project`, `expiry`, all `roles`, and for v2 non-empty `exceptions` and `programs`.
- **Invariant**: any change to any published field, timers included, changes it. Publish approval (`approved_digest`) compares against it.

## Acknowledgement digest (changed)

- **What**: the digest a session acknowledges for project scope, per role (`RoleDigests`) and per session as the effective role digest after live exceptions.
- **Inputs after this mission**: `schema_version`, `project`, one `role` (`role`, `limit`, `capacity`, `needs_approval`, `instructions`, `grants`), and for v2 non-empty `exceptions` (the effective digest drops `programs`, as today). **`expiry` is removed.**
- **Invariant**: a publish that changes only `expiry` leaves every acknowledgement digest unchanged.
- **Program scope**: the program directive digest (`program`, `projects`, `directives`, `role_filter`) is unchanged and holds no timers.

## Acknowledgement record (format 4)

- **Fields used**: session, scope (`project` or `program:<P>`), `digest`, `notified_digest`, acknowledged time.
- **Standing**: `current` when `digest` equals the digest now served for the scope; `stale` otherwise.
- **What standing gates after this mission**: project standing gates nothing. Program standing gates only the caller of program send, reply and history.
- **Format 3 → 4 step (revised after round 2)**: every project-scope record keeps its old, valid SHA-256 `digest`. The digest no longer matches the new formula, so the record reads stale through the existing comparison. The step sets `state` to `stale` and clears `notified_digest` if the shape allows an empty value. If it does not, the field is left as it is: the served digest differs, so notice deduplication still lets the next notice through. No new value form is introduced, so the stored shapes keep their SHA-256 patterns. Program-scope records are unchanged. Re-running the step changes nothing.

## Program eligibility (split)

| Predicate | Requires | Used for |
|-----------|----------|----------|
| Admitted recipient | live lease; program admits the project and role | resolving send addresses (direct, qualified role, broadcast); listing, reading and acknowledging program deliveries; program-change notices |
| Participant | admitted recipient plus current program acknowledgement | the caller of program send, reply and history read |

Neither predicate needs project standing.

## Stale-standing reference

- **In a refusal that still depends on standing** (participant gate only): the refusal message names the session, role and scope whose acknowledgement is stale, e.g. `Session s-… (worker) has not acknowledged the current directive for program:<P>.` The same values appear in `data.stale: [{session, role, scope}]`. *(Superseded 2026-12-20, FR-005 amendment in spec.md: the stale party goes only in `data.stale`; the catalogue message is fixed text.)*
- **In the `acknowledgement_stale` warning**: `{code, message}` only, with the fixed catalogue text that points to `session status` (warnings carry only catalogue messages).
- **In `session status`**: a new `stale_acknowledgements: [{scope, next_step}]` lists each of the caller's stale scopes with the exact inspect command. `attach` reads it to put the per-scope reminder into wake notifications.

## Operational timers (new refresh path)

- **What**: the project's `expiry` values the client uses (heartbeat, observation interval, lease).
- **Refresh**: the session refresh (heartbeat) response and the continuity rejoin response both carry the current `expiry`. The client policy cache updates on any difference, and the supervisor restarts the dependent workers.
- **Invariant**: a timer-only publish reaches every live seat within one heartbeat, with no acknowledgement.

## Roster candidate (changed)

- A stale acknowledgement no longer excludes a candidate from assignment. The included-candidate shape gains an optional informational `notes` array, which may contain `acknowledgement_not_current`. The schema change is listed in contract-deltas K-4.

## Seat workspace (read path changed)

1. The conversation has a bus seat with a workspace: that workspace is used. An explicit `--workspace` must match it, or the command refuses with `workspace_mismatch`.
2. No bus seat: an explicit `--workspace` is used and written to the wake config's new optional `workspace` field (an absolute path). Otherwise the recorded `workspace` is used. Otherwise the command refuses with `workspace_unknown`.
3. The bus cannot be asked: the recorded wake-config workspace is used, with a `workspace_unverified` warning.
4. The chosen path must exist and be a directory, or the command refuses with `workspace_missing`. The current directory is never a source.

**Amended 2026-12-20 (lead ruling m-260g0loit6brcmb0iiaslj71ih):** `workspace_mismatch` is dropped from this mission. Attended seats have `seat: null` until mission C creates seats, so the check could never fire, and mission C enforces it (agent-bus#238). An explicit `--workspace` is used as given. With the bus unreachable it carries no warning: `workspace_unverified` applies only to the fallback to the recorded workspace.

## Channel confirmation (process-local) and server launch challenge

- **Channel confirmation**: `none`, `outstanding(handle)` or `confirmed`. It is held by the supervisor for the life of the process. The transitions are in plan.md AD-9: one prompt from `none` only; elapsed deadlines and rejoins never prompt.
- **Server launch challenge**: read from the server after every successful binding. While the channel is `confirmed`, the readiness reporter runs with the current session, credentials and challenge. A server challenge refresh never prompts.
- **Invariant**: at most one outstanding prompt per supervisor process (NFR-001).
