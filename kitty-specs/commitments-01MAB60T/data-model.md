# Data model: Commitments and the absence ladder

The store stays at format 3. The three manager families are new and additive (`Additive: true`), so an existing store opens without them. Every widened member below is optional or additive, so existing records validate unchanged. A store holding the new members is refused by an older binary with `record_corrupt`. Recovery to an older binary uses a `controller snapshot` taken before the first candidate write (freeze row D85; a same-format update takes no automatic snapshot). Times are RFC 3339 UTC with milliseconds (`common.schema.json` `timestamp`). Every record carries the store's `RecordMeta` (id, revision, created/updated, `last_change`).

## manager/commitments (owner: manager), key `[project, id]` — new

| Member | Type | Meaning |
|---|---|---|
| `id` | `^cm-[0-9a-z]{26}$` | Commitment id (research F-02) |
| `project` | slug | The commitment's project |
| `owner` | `{role: slug}` or `{seat: slug}`, exactly one | A role whose policy limit is 1, or a seat configured for the project. Never a session id |
| `statement` | text 1–2000 | What the scope commits to keep moving toward. Opaque |
| `tracks` | array, 0–32 unique strings of 1–200 | Tracked refs, compared with a request's `work_ref` for equality only (C-003) |
| `created_by` | session id or `"operator"` | Creator |
| `state` | `active` \| `kept` \| `withdrawn` | Lifecycle state |
| `pause` | null or `{source, reason, since}` | Away hold. `source` ∈ {`operator`} (the FR-015 seam's discriminator); `reason` text 1–2000; `since` time |
| `last_progress_at` | time or null | Last progress (work step on a tracked ref, or a tagged message) |
| `ladder` | object, below | Escalation state of the current episode |
| `end` | null or `{by, at, evidence_ref}` or `{by, at, reason}` | Set when kept (`by` the owner's session, `evidence_ref` 1–200) or withdrawn (`by` a session id or `"operator"`, `reason` 1–2000) |

`ladder`:

| Member | Type | Meaning |
|---|---|---|
| `stage` | `none` \| `quiet` \| `unresponsive` \| `abandoned` | Current stage |
| `episode` | integer ≥ 0 | Increments each time the stage leaves `none`; 0 before the first episode |
| `clock_start` | time | Start of the stall window: creation, the last progress while not paused, or the last resume |
| `due_at` | time or null | Computed deadline of the current stage (NFR-007 is asserted against it); null at `none` |
| `entered_at` | time or null | Transaction time at which the current stage was applied and its alerts published; later stages anchor to it (post-plan fold 5, 2026-12-21); null at `none` |
| `owner_prompt` | message id or null | The quiet-stage prompt to the owner's session; null when not sent |
| `owner_unreachable` | boolean | True when the owner had no live session at quiet (the lead's alert says so) |
| `lead_alert` | null or `{rule, message}` | The current stage's lead alert for quiet and abandoned. `rule` ∈ {`commitment_quiet`, `commitment_abandoned`}; `message` null means retained for the next lead |
| `step` | operator-step id or null | The step made at unresponsive in this episode |

**Invariants**

- `state ≠ active` ⇒ `end` is set, `pause` is null, and the ladder is never evaluated again.
- `stage = none` ⇔ `due_at`, `entered_at`, `owner_prompt`, `lead_alert` and `step` are all null, and `owner_unreachable` is false.
- At most one stage alert per recipient per episode: a stage is entered once, and its alert ids are written in the same transaction (NFR-002).
- `owner_prompt` and `lead_alert.message` never name the same message. When the owner session is the lead session, only `lead_alert` is set (one alert).
- The ladder never writes outside `manager/*` except through `PublishAlert` (C-002).

**Transitions** (deadlines are computed at `Due` time from the effective thresholds W, N, A, L; research F-09)

```mermaid
stateDiagram-v2
    [*] --> none: create (clock_start = now)
    none --> quiet: not paused and clock_start + W<br/>episode+1, prompt owner, tell lead
    quiet --> unresponsive: not paused and entered_at + N×W<br/>operator step, tell lead
    unresponsive --> abandoned: not paused and entered_at + A<br/>reassignment proposal to lead
    none --> abandoned: paused and pause.since + L<br/>episode+1, proposal to lead
    quiet --> abandoned: paused and pause.since + L
    unresponsive --> abandoned: paused and pause.since + L
    quiet --> none: progress or resume
    unresponsive --> none: progress or resume
    abandoned --> none: progress or resume
    none --> none: progress (clock_start = at) / pause (clock held) / resume (clock_start = resume)
    none --> [*]: keep / withdraw
    quiet --> [*]: keep / withdraw
    unresponsive --> [*]: keep / withdraw
    abandoned --> [*]: keep / withdraw
```

- **Pause** sets `pause` and holds the clock. No quiet or unresponsive stage is entered while it holds. Only the away-limit abandon can fire.
- **Resume** clears `pause`, sets `clock_start` to the resume time and returns the stage to `none`.
- **Progress while paused** sets `last_progress_at` only; it does not end the hold.
- **Keep and withdraw** are allowed from any stage, paused or not.

## manager/operator_steps (owner: manager), key `[project, id]` — new

| Member | Type | Meaning |
|---|---|---|
| `id` | `^os-[0-9a-z]{26}$` | Step id |
| `project` | slug | Project raised |
| `cause` | `commitment_unresponsive` \| `lead_absent` | Why |
| `subject` | commitment id (`cm-`) or the project slug | What |
| `episode` | integer ≥ 1 | The commitment episode, or the lead-absence episode |
| `created_at` | time | The due instant |
| `lead_message` | message id or null | The lead alert this step produced; null means retained for the next lead |

**Invariants:** at most one step per `(cause, subject, episode)`. A step is immutable except that `lead_message` is filled once. An unresponsive step's retained alert is current only while its commitment is still `unresponsive` in that episode. A `lead_absent` step's retained alert is always current.

## manager/lead_absence (owner: manager), key `[project]` — new

| Member | Type | Meaning |
|---|---|---|
| `project` | slug | Project |
| `episode` | integer ≥ 1 | Increments on each opening |
| `since` | time | When the project's last live lead departed, or when a commitment was created with no live lead |
| `outcome` | null \| `raised` \| `ended` | null while pending; `raised` when a step was made (stays raised for the rest of the continuous absence); `ended` when the deadline found a live lead or nothing to watch, or when a lead goes live after a raise |
| `step` | operator-step id or null | Set with `raised` |

**Transitions:**

- **Open:** `LeadDeparted` with no other live lead, or `commitment.create` with no live lead, and only when no record is `null` or `raised` (one record per continuous absence, post-plan fold 1). A departure of an already-gone session is ignored. Sets `since`, `episode + 1`, `outcome = null`, `step = null`.
- **Deadline at `since + lead_absent_seconds` (effective):**
  - no live lead at the due instant, and the project has an active commitment or an open obligation: `raised`, with one step and one retained lead alert;
  - otherwise: `ended`.

## Widened shapes (format 3, in place)

| Record / shape | Change |
|---|---|
| `messaging/messages` `relates_to` | `{request}` or `{commitment: cm-}`, exactly one (runtime `Check`, schema `oneOf`). Existing records unchanged |
| `messaging/messages` `alert`; event `alert` | `rule` enum + `commitment_quiet`, `commitment_unresponsive`, `commitment_abandoned`, `lead_absent`. `delivery` required only for delivery rules. New optional `commitment` (`cm-`), `project` (slug) and `owner_unreachable` (true only). `request` stays required (null on the new rules), and `episode` stays required |
| `governance/policies` `policy.expiry` | Optional `commitment_window_seconds`, `commitment_abandoned_seconds` and `commitment_away_limit_seconds` (1–31536000); `commitment_unresponsive_windows` (1–100); `lead_absent_seconds` (1–31536000). Omitted members serialize as before, so digests are unchanged |
| `governance/programs` | Optional `floors {commitment_unresponsive_windows? (1–100), lead_absent_seconds? (1–31536000)}`, at least one member when present. Omitted, so existing program digests are unchanged |
| `manager/alerts` | **Unchanged** (research F-11) |

## Read projections

- **`commitment_view`** (common definition): every record member above, plus `owner_session` (session id or null), the owner's live session resolved at read time.
- **Roster `candidate`:** optional `commitments` (array of `cm-` ids), present only when the session owns active commitments in the project.
- **`program_view`:** optional `floors`.

## Effective thresholds (manager)

| Threshold | Effective value |
|---|---|
| W | policy `commitment_window_seconds`, or 3600 |
| N | max(policy `commitment_unresponsive_windows`, or 3; every program floor) |
| A | policy `commitment_abandoned_seconds`, or 86400 |
| L | policy `commitment_away_limit_seconds`, or 259200 |
| T (lead absent) | max(policy `lead_absent_seconds`, or 600; every program floor) |

The floors come from each program whose `projects` contains the project.
