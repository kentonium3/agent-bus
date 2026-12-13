# Data model: Estate cutover

There is no new store family and no format step.
- **Tranche 1** stores nothing new.
- **Tranche 2** widens two format-3 governance records in place with one optional member (D51,
  D66, D77, D85 precedent).

Everything else is derived per call, held in memory for one request or one attach process, or
written as files by the installer. Owners follow P3.

Revised 2026-12-12: the observer binding replaces the role-wide `observes` list (lead ruling;
Codex findings 1 to 3), and the installer takes one `check-roots` list (Codex finding 4).

## Entities

### Role entry (`core.RoleEntry`; stored in `governance/roles` and `governance/policies`; owner governance; tranche 2)

| Field | Type | Change |
|---|---|---|
| `role`, `limit`, `capacity`, `needs_approval`, `instructions` | as today | — |
| `grants` | unique `grant` values | the enum gains `observe-activity` |
| `observer` | optional `{agent: agent_id, owners: unique session_id, 0..16}` | **new, optional**, omitted when absent |

Invariants. `governance.plan` and `governance.publish` refuse a violation with `request_invalid`:
- `observer` and `observe-activity` appear only on the role named `observer`.
- That role has exactly the grants `observe-activity` and `send`, `limit: 1`, `needs_approval: true`
  and the `observer` member.
- Only a schema-version-2 export may define the role.
- No exception rule names `observe-activity`, and no exception scope is `role:observer`.
- The role digest covers `observer` only when present, so roles without it keep their digests.

Changing the binding changes only the observer role's digest (`digest.go:10-26`), so only the
observer re-acknowledges.

### Observer binding (part of the role entry; not a separate record)

| Bound to | How |
|---|---|
| Identity | `observer.agent`; the role is `limit: 1` and needs approval |
| Project | the policy that holds the role |
| Owners | `observer.owners`, session ids |

`observable(caller, owner)` is true when all of these hold:
- the caller's role is `observer`;
- `caller.agent == observer.agent`;
- `owner` is in `observer.owners`;
- the owner session exists in the caller's project.

The owner's liveness does not matter, so a departed owner's history stays observable until a
publish removes it.

`nudgeable(caller, send)` is true when all of these hold:
- `observable(caller, send.to)`;
- `send.kind == question`;
- there is exactly one `to`;
- there is no `program`.

**Lifecycle.**
- **Bind:** publish an export with the role.
- **Rebind:** publish a replaced `owners`.
- **Revoke one owner:** publish without it.
- **Revoke all:** `owners: []`, or remove the role.

**Admission.** `admission.Admits(…, role = "observer")` is always false. No program ever includes
an observer.

### Observer allowlist (code table in `internal/api`; not stored)

A principal whose grants include `observe-activity` may call only:
- `message.activity`;
- `message.send`;
- `governance.inspect` and `governance.acknowledge` with project scope;
- `session.refresh`, `session.leave`, `session.join`;
- `identity.renew`.

Anything else gets `forbidden` with null data.

### Observation record (response only; never stored; tranche 2)

| Field | Type | Source |
|---|---|---|
| `owner` | session id | the request |
| `latest` | `{at: time, kind: kind}` or null | the newest message with `conversation == project` and `sender.session == owner` |
| `match` | optional `{since: time, matched: bool, at: time or null}` | the first such message with `created_at >= since` and a trimmed, case-insensitive subject prefix match |

What counts is every project message the owner sent, directed or broadcast, including replies and
work messages. Program messages do not count. The record never carries a body, subject,
recipients, message id, sequence or program activity.

### Role-admission entry (`admission.Entry`; owner governance; `internal/governance/admission`; tranche 1)

| Field | Type |
|---|---|
| `project` | slug |
| `roles` | role slugs |

`Admits(projects, filter, project, role)`:
- false if `project` is not in `projects`;
- false if `role` is `observer` (added in tranche 2);
- otherwise the entry for `project`, if any, decides by membership of `role`;
- otherwise true.

`governance.RoleFilterEntry`, `membership.RoleFilterEntry` and `messaging.ProgramRoles` become
aliases of `admission.Entry`. No stored shape changes.

### Held scan state (`op.HeldScan`; in memory, one per held request; tranche 1)

| Field | Type | Meaning |
|---|---|---|
| `Position` | uint64 | the last message key examined by an empty snapshot of this request |
| `Examined` | int | the records examined in the last snapshot (a test observation) |

Lifecycle:
- `execute` creates it before the first snapshot of a held request;
- every snapshot of that request shares it;
- it is dropped when the request returns.

The public `cursor` is unchanged. Access and eligibility are checked on every snapshot, before the
scan.

### Wake page state (in memory, one per attach binding; tranche 1)

| Field | Type | Meaning |
|---|---|---|
| `limit` | int, 1..50 | the page size sent on `message.read`; starts at 50 |

Transitions:
- `response_too_large` halves it (50, 25, 12, 6, 3, 1) and retries at the same `after` in the same
  pass, keeping the candidates from earlier pages;
- at 1, a further refusal is logged once per episode and retried at the next heartbeat. It is never
  skipped (lead ruling Q2);
- it never increases until the attach process restarts.

### Participation skill (files in the repository, embedded in the binary; tranche 1)

| Source | Content |
|---|---|
| `internal/install/skills/agent-bus/shared.md` | all Go mechanics: enrolment, work, discussion, program messaging, recovery |
| `internal/install/skills/agent-bus/claude.md` | the Claude frontmatter; the attach channel; program-only `reply_to_bus` |
| `internal/install/skills/agent-bus/codex.md` | the Codex frontmatter; manual read and bounded listen |

The rendered `SKILL.md` is, in order: the provider frontmatter, a header (hat and absolute
executable), `shared.md`, then the provider section.

### Skill installation target (files on the operator's machine; tranche 1)

| Item | Path | State |
|---|---|---|
| Installed skill | `<target>/agent-bus/SKILL.md` | absent, identical or different |
| Check roots | each entry of `check-roots`, then `/agent-bus/SKILL.md` | must be absent |
| Staging | `<target>/../agent-bus-skill-backups/staging-<random>/agent-bus/` | removed after publication |
| Backup | `<target>/../agent-bus-skill-backups/<UTC>-<sha12>/agent-bus/` | created only on a replace |

Transitions on apply:

| From | Condition | To |
|---|---|---|
| absent | no check root holds the skill | staged, then published (identical) |
| identical | — | identical; no write |
| different | `replace` equals its SHA-256 | staged; old tree moved to the backup; staged tree published |
| different | `replace` is missing or wrong | unchanged; `state_conflict` |
| any | a check root holds the skill | unchanged; `state_conflict` |
| any | a symlink on the path | unchanged; `unsafe_location` |
| staged | the publish rename fails | old tree restored from the backup; `internal_error` |

Exactly one visible `agent-bus` skill per effective discovery context holds when the operator lists
every other root of that context in `check-roots`. The private runbook lists the roots per machine,
provider and hat.

## Outside this repository (private operations repository)

- **Autostart manifest entry (tranche 1):** the label, Go configuration directory, conversation
  binding, workspace and role; the manifest-level alert identity and `alert_command`. Validation
  refuses Python-only fields.
- **Watchdog project entry (tranche 2):** the project, the promise source, and the observer
  hat and session. **Promise:** the schema is unchanged. `owner` becomes a Go session id, and it
  must also be listed in the governance binding's `owners`. Monitoring state starts fresh.
