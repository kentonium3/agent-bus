# Slice-2 surfaces (input to WP01)

Plan-level list. WP01 writes the normative schemas, catalogue entries and `surfaces.md`
text; this file names what they must cover.

## New operations

| Operation | Route | Owner | Caller | Keyed |
|---|---|---|---|---|
| `session.offer` | POST `/v1/session/offer` | membership | lead (grant) or operator | yes |
| `session.cancel` | POST `/v1/session/cancel` | membership | the intent's agent (base bearer) | yes |
| `governance.inspect` | GET `/v1/governance/inspect` | governance | session (own scope) or operator | no |
| `governance.status` | GET `/v1/governance/status` | governance | project member or operator | no |
| `program.configure` | POST `/v1/program/configure` | governance | operator | yes |
| `program.status` | GET `/v1/program/status` | membership | program member or operator | no |
| `identity.renew` | POST `/v1/identity/renew` | identity | the credential's holder | yes |
| `identity.list` | GET `/v1/identity/list` | identity | operator | no |
| `controller.migrate` | local, server stopped | storage | operator (local) | n/a |

## Changed operations

| Operation | Change |
|---|---|
| `session.join` | `choosing_workspace` result and workspace choices; offer acceptance |
| `project.configure` | approve a workspace mapping bound to an intent |
| `governance.publish` | revisions after 1 (republication); `unsupported` removed |
| `governance.acknowledge` | session form and program scope |
| `message.send`, `message.reply`, `work.assign`, `work.begin`, `work.finish` | `acknowledgement_required` gate |
| every authenticated route | lockout check before verification (`busy`) |

## Codes

- New: `acknowledgement_required` (refused, exit 2, HTTP 409, owner membership).
- Newly emitted by new paths: `busy` (lockout), `choice_required` (offer and workspace
  choices), `migration_required` (format 1 store).
- New system message body: `instruction_changed`.
