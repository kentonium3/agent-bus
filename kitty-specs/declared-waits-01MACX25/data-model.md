# Data model: Declared waits

## `manager/waits` (new, additive), keyed `{project, id}`

```json
{
  "schema_version": 1,
  "id": "wt-01mb…",
  "project": "example",
  "subject": {"commitment": "cm-01ma…"},
  "awaited": {"kind": "external", "ref": "ci:run-4711"},
  "reason": "PR checks for the waits branch",
  "declared_by": {"seat": "worker-a", "role": "worker"},
  "declared_at": "2026-12-22T10:00:00Z",
  "deadline": "2026-12-22T12:00:00Z",
  "renewals": 0,
  "spell_start": "2026-12-22T10:00:00Z",
  "state": "open",
  "end": null
}
```

**`subject`:** exactly one of the following.
- `{"commitment": "cm-…"}`: an active commitment of the project.
- `{"request": "m-…", "delivery": "d-…"}`: a request and the declarer's own delivery on it. The obligation must be begun or held by the declarer.

**`awaited.kind` and `awaited.ref`:**

| kind | ref | Met when | Failed when |
|---|---|---|---|
| `operator` | opaque decision label | the operator clears with a `decision_ref` | never |
| `commitment` | `cm-…` in the same project | that commitment is kept | it is withdrawn |
| `obligation` | `m-…` (a request in the same project) | the request completes | it fails or is cancelled |
| `external` | opaque, exact-match string | `event.report` with an equal ref in the project | never |

**`declared_by`:** a seat with a role, or `"operator"`. It never holds a credential id.

**`renewals`:** this wait's own non-operator renewals. The renewal **budget** is the sum of `renewals` over every wait, in any state, with the same `{project, subject, awaited.kind, awaited.ref}`. It is computed by a scan in the declaring or renewing transaction, and a renew is refused once the sum reaches `wait_renewals`. Operator extensions do not count. (Post-plan fold 2: replaces inheritance.)

**`spell_start`:** for a commitment subject, the start of the continuous hold this wait joined: the current spell's start if the commitment was already held at declare, otherwise `declared_at`. For a request subject it is `declared_at`. (Post-plan fold 1.)

**`state`:** `open` | `met` | `cleared` | `expired` | `failed`.

**`end`:** `null` while open. Otherwise:
```
{"at", "by": seat-or-"operator"-or-"rule", "event_ref"?, "decision_ref"?, "reason"?}
```

`end.reason` (1-512) holds the reason given on `wait.clear`, when one was given (2026-12-21, analysis fix U1).

### State machine

```mermaid
stateDiagram-v2
    [*] --> open: wait.declare
    open --> open: wait.renew (deadline moves; renewals+1 unless operator)
    open --> met: event.report (exact ref) / commitment kept / request completed / operator decision_ref
    open --> cleared: wait.clear / subject ended (kept, withdrawn, request closed by holder)
    open --> expired: sweep at deadline (rule wait_expired)
    open --> failed: awaited commitment withdrawn / awaited request failed or cancelled
    met --> [*]
    cleared --> [*]
    expired --> [*]
    failed --> [*]
```

### Invariants

1. **One writer:** manager. Every transition happens in the transaction that causes it:
   - a keep or withdraw (manager);
   - a request close (messaging calls `Waits.Closed` inside `closeWork`'s transaction);
   - a report;
   - a sweep.
2. **Expiry leaves the due set:** applying an expiry writes `state=expired`, so the wait is no longer due, and the sweep cannot loop.
3. **Monotonic deadlines:** `deadline > declared_at`. A non-operator deadline is at most `wait_max_seconds` (`wait_operator_max_seconds` for kind `operator`) after the time of the declare or renew.
4. **Same project:** `subject` and any `awaited` record reference are in the wait's `project`. Otherwise `not_found`.
5. **Opaque refs:** refs, reasons and decision refs are stored as given, up to 512 bytes, and compared only for equality.

## Derived hold (no stored field)

- **A commitment is held when:** `pause != nil`, or there is at least one `open` wait with `subject.commitment == id`.
  - **Spell start:** the minimum of `pause.since` and the open waits' `spell_start`. An operator pause set while waits hold records `pause.since` as the current spell start, so handovers in either direction keep the original start. (Post-plan fold 1.)
  - **While held:** the only due stage is `commitment_abandoned` at `spell_start + away_limit`.
- **A delivery is held when:** at least one `open` wait has `subject.delivery == d`. While held, it has no `inactive` deadline.
- **Last-hold rule (both subjects):** when a wait ends, it becomes terminal at once. Re-arming, resuming, raising or entering quiet happens only if no other hold remains on the subject. (Post-plan fold 3.)

## Hold-end transitions (commitment ladder)

| Ladder stage at hold end | Ended by met | Ended by clear | Ended by expiry or failure (and no other hold) |
|---|---|---|---|
| none | progress: `clock_start = now` | `clock_start = now` | enter `quiet` now (owner prompt and lead alert) |
| quiet / unresponsive | progress: episode closes, stage `none` | keep stage, `entered_at = now` | keep stage, `entered_at = now` |
| abandoned | progress: episode closes | no change | no change |

## Request hold-end (delivery)

| Ended by | Effect |
|---|---|
| met | if no hold remains: `Requests.Resume(d, event time)` |
| clear | if no hold remains: `Requests.Resume(d, now)` |
| expiry / failure | if no hold remains: `Requests.Raise(d)`, which does `EpisodeSeq++`, marks the stall and raises the `inactive` alert to the holder and the lead |
| request closed by the holder | `Waits.Closed`: the wait is `cleared`, with no alert |
| request released (`work.defer`, reconciliation) | `Waits.Released`: the delivery's waits are `cleared`, with no alert |

Every callback first checks, through `Requests.Holder`, that the obligation is open and the delivery is leased to the wait's declarer. If not, the wait is cleared and nothing else changes. (Post-plan fold 4.)

## Widened in place

- *(Superseded 2026-12-21 (Kent's ruling on agent-bus#252, relayed by the lead 2026-12-21): the policy is NOT widened. The three caps are code constants in `internal/manager/waits.go` with the defaults below; gap until #252.)* ~~**`governance/policies.expiry`** gains three optional members:~~
  - `wait_max_seconds`: integer, 60–604800, default 86400;
  - `wait_operator_max_seconds`: integer, 60–604800, default 259200;
  - `wait_renewals`: integer, 0–10, default 1. Stored as a pointer, so an explicit 0 differs from omission (post-plan fold 5).

  Omitted members leave the policy digest unchanged.
- **`common#commitment_view`** gains `waits`: an array of open wait ids, `omitempty`, so pre-upgrade replayed receipts still validate (post-plan fold 6).
- **`work.read` item** gains `waits`: every open wait on this delivery, each as `{id, awaited, deadline, renewals}`, `omitempty` (post-plan fold 3).
- **Roster candidate** gains `waits`: an array of open wait ids declared by or held for that member, `omitempty`.

## Internal rule

`core.RuleWaitExpired = "wait_expired"`. It is the sweep key for an open wait's deadline, owned by manager, and is not stored as an alert. Its order is after the commitment rules (R-03 tie).
