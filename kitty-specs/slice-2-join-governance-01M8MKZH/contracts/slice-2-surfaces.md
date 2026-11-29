# Slice-2 surfaces (input to WP01)

Plan-level list. WP01 writes the normative schemas, catalogue entries and `surfaces.md`
text; this file names what they must cover. All changes need the lead's approval of the
differences in `plan.md` first.

## New operations

| Operation | Route | Owner | Caller | Keyed |
|---|---|---|---|---|
| `session.offer` | POST `/v1/session/offer` | membership | the operator, or a live lead session of the target project (R1-11); names the intent by the roster selection handle (N2-4) | yes |
| `session.cancel` | POST `/v1/session/cancel` | membership | the intent's agent (base bearer) | yes |
| `governance.inspect` | GET `/v1/governance/inspect` | governance | session (own scope) or operator | no |
| `governance.status` | GET `/v1/governance/status` | governance | project member or operator | no |
| `program.configure` | POST `/v1/program/configure` | governance | operator | yes |
| `program.status` | GET `/v1/program/status` | membership | program member or operator | no |
| `identity.renew` | POST `/v1/identity/renew` | identity | an eligible bearer, renewing itself (R1-8) | yes; a lost reply is replayed with the pending new bearer and the original key and body (R1-9) |
| `identity.list` | GET `/v1/identity/list` | identity | operator | no |

`controller.migrate` (local, server stopped) and its contract are the merged seam's
(8df45d9f); slice 2 adds only its own `store-migrate.json` vectors, using the
`load_store_fixture` harness action (N2-5).

## Changed operations

| Operation | Change |
|---|---|
| `session.join` | `choosing_workspace` result and workspace choices; optional workspace reference; offer acceptance; digest recheck at mint and rejoin (R1-12) |
| `project.configure` | approve a workspace mapping bound to an intent |
| `governance.plan`, `governance.publish` | export version 2 accepted beside version 1; revisions after 1; `unsupported` removed |
| `governance.acknowledge` | session form bound to the authenticated session and scope; program scope; reworded `wake_not_observed` |
| `session.status` | readiness member for the caller's own session only; peers stay roster-only (N2-6) |
| `project.roster` | waiting-agent entries carry a selection handle for `session.offer` (N2-4) |
| `message.send`, `message.reply`, `work.assign`, `work.begin`, `work.finish` | `acknowledgement_required`; `work.assign` typed roster exclusion (R1-13) |
| every authenticated route | lockout check before verification, keyed per server-observed peer (R1-7); `busy` in every authenticated response schema; `Retry-After` equals `retry_after_seconds` (N2-3) |

## Codes

- New: `acknowledgement_required` (refused, exit 2, HTTP 409, owner membership), in the
  catalogue, the shared envelope's code enum, the gated writes' response schemas and the
  CLI's own code list (N2-2).
- Newly emitted by new paths: `busy` (lockout), `choice_required` (offer and workspace
  choices), `migration_required` (format 1 store, through the seam).
- New system message body: `instruction_changed`.
- Reworded warning: `wake_not_observed` names `project.roster` (catalogue, envelope `const`,
  32 frozen literals; R1-2).
- Harness action: `load_store_fixture` (WP11, N2-5).
