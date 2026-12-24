# Data model: Admin settings file and admin role

## Admin settings file (`<bus root>/admin-settings.json`)

Shape, bounds and failure reasons follow the design's "The file" section. The schema is `local/admin-settings.schema.json`.

| Member | Type | Rule |
|---|---|---|
| `schema_version` | integer | Required, exactly 1 |
| `hat` | string | Required. Equals the hat in `endpoint.json` |
| `defaults.<timer>` | integer | Optional. The 14 timers, with today's bounds |
| `projects.<id>.<timer>` | integer | Optional. Overrides `defaults` |
| `projects.<id>.role_limits.<role>` | integer 1–64 | Optional. Built-in 1 |
| `projects.<id>.role_capacity.<role>` | integer 0–64 | Optional. Built-in 0 |
| `program_floors.<id>` | object | Optional. `commitment_unresponsive_windows`, `lead_absent_seconds` |

**Effective value:** project entry, else `defaults`, else built-in. **Floors:** the highest floor among a project's programs still applies as a minimum.

**Built-ins:** lease 90, heartbeat 30, observation 30, handover 300, join intent 1800, launch join 120, retirement 604800, not begun 900, inactive 3600, commitment window 3600, unresponsive windows 3, abandoned 86400, away limit 259200, lead absent 600.

**Related files in the root**

| File | Written by | Meaning |
|---|---|---|
| `admin-settings.superseded-<sha12>.json`, with a suffix if taken | migrate | A different file found at the cutover. Never used as active settings, overwritten or deleted by the bus |
| `restore.pending.json` | restore | Durable record of a confirmed restore (plan AD-7). Schema: `local/restore-pending.schema.json`. Blocks start, `settings init`, migrate and compact |

## Store format 7

| Family | Change |
|---|---|
| `governance/policies` | Export version 3: no `expiry`, `roles[].limit` or `roles[].capacity`. Digests recomputed. The repo list is kept |
| `governance/roles` | Role entry without `limit` and `capacity` |
| `governance/programs` | No `floors`. Digest recomputed with an explicit format tag |
| `membership/acknowledgements` | `digest` and `notified_digest` remapped |
| migration journal | Optional `admin_settings_sha256` |
| `membership/sessions`, `membership/join_intents` | Unchanged |

**Invariants**
- Revision, generation and timestamps of every converted record are preserved.
- An acknowledgement is current after the step exactly when it was current before it, at the cutover and after each exception expires. This holds for projects and programs.

## Migration outcomes at the publish step

| State found | Outcome |
|---|---|
| No file | Publish the derived file |
| Identical file | Adopt it |
| Different file | Move it aside create-only, publish the derived file, report both paths |
| Crash after the rename aside, before publishing | The rerun finds no file and publishes |
| Crash after publishing, before the commit | The rerun adopts the file and converts |

## Admission

| Session state | Holds a slot | Compared with the limit |
|---|---|---|
| live, away, gone | yes | no |
| rule-retired and resuming (mission B) | no, by mission B's contract | yes |
| none (new join, offer, mint, new reservation) | no | yes |

**Occupancy:** counted sessions plus reservations that would add a holder and whose launch deadline hasn't passed, excluding the caller's own.

**Limit used:** the effective limit, or 1 while the role owns active commitments.

## Lease renewal

`deadline = max(stored, now + effective lease)` on every renewal path. Restart floor: `max(stored, now + max(effective lease, 90 s))`. A confirmed seat stop is not a renewal and may shorten. A replay renews only for the caller's current live binding and incarnation.

## Snapshot manifest

Gains `admin_settings: {sha256, size}` for stores at format 7 or later. The snapshot's name is derived from the store and settings digests together. Older manifests have no such member.

## Command registry

Each entry gains `class`: `everyday`, `operator` or `admin`.
