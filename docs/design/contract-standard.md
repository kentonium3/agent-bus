# Contract standard

**Status:** design input for the target design and the slice contracts. Kent
approves the design package; this document does not change the charter.
**Date:** 2026-11-28.
**Author:** Claude Opus 5.5 (architect role).
**Amended:** 2026-11-28 with the target design, under the lead's ruling on this
standard's approval: rules (a) to (d) below are stated here and enforced by the
[state machines](state-machines.md#agreement-with-the-contract-standard), so the
two agree. Required vectors 5 to 7 were added and vector 1 extended. Round 2
of the design review tightened rules (b) and (c) the same day, and a scoped
round 3 added the first-response, start-key, negative-wake and start-replay
details.
**Inputs:** the [research brief](research-brief.md), areas 4 (CLI contracts)
and 5 (schema-first APIs), which this standard adopts; the program charter,
section 9 (principles, cited as "9.6" for principle 6) and section 10 (design
rules); the refreshed architecture review of the current system.

Every surface of the control suite is built to this standard: the command line,
the HTTP API, the event read and records on disk. A surface that cannot follow
a rule here is a design defect to fix, not an exception to document.

The standard is sized for the thin slice (one server and store; join, send,
read, claim and acknowledge; one lead and one worker) and for the seams named
in section 10. Codes for later components (install and update, agent
lifecycle, wake) are catalogued only where a live behaviour already needs them.
Everything else enters the catalogue through the change rule in
[Versioning](#versioning) when its component is rebuilt.

## Contents

1. [The rules in one place](#the-rules-in-one-place)
2. [The envelope](#the-envelope)
3. [Status and honest results](#status-and-honest-results)
4. [Exit codes](#exit-codes)
5. [Streams](#streams)
6. [Refusal catalogue](#refusal-catalogue)
7. [HTTP](#http)
8. [Decoding](#decoding)
9. [Secrets and echo](#secrets-and-echo)
10. [Flags and grammar](#flags-and-grammar)
11. [Retry keys and attempts](#retry-keys-and-attempts)
12. [Versioning](#versioning)
13. [Required vectors](#required-vectors)
14. [Contradictions in the current system, resolved](#contradictions-in-the-current-system-resolved)
15. [Charter conformance](#charter-conformance)

## The rules in one place

| Rule | Charter | Section |
|---|---|---|
| One JSON envelope for every CLI result, HTTP body and event | 9.6, sec. 10 | [Envelope](#the-envelope) |
| Status is `ok`, `refused` or `uncertain`; nothing else | 9.6 | [Status](#status-and-honest-results) |
| Exit code comes from status alone: 0, 2, 3; 1 only when no envelope could be written | 9.6, sec. 10 | [Exit codes](#exit-codes) |
| Exit 0 includes success with approved exclusions | 9.6, sec. 10 | [Exit codes](#exit-codes) |
| Under `--json`, stdout carries exactly one envelope and nothing else | 9.6, sec. 10 | [Streams](#streams) |
| stderr is human text and is never parsed | 9.6 | [Streams](#streams) |
| Every non-`ok` code is catalogued with a next step | 9.6, sec. 10 | [Catalogue](#refusal-catalogue) |
| "Could not check" is `uncertain`, never `false` and never `ok` | 9.6 | [Status](#status-and-honest-results) |
| Every non-2xx HTTP answer carries the envelope; no refusal is a 200 | 9.6 | [HTTP](#http) |
| Requests and reopened records are decoded strictly; responses and events tolerate unknown members | 9.2 | [Decoding](#decoding) |
| No secret, credential or retry key is ever echoed | 9.11 | [Secrets](#secrets-and-echo) |
| One grammar; options in any order after the command; one documented order | sec. 10 | [Flags](#flags-and-grammar) |
| Every write carries a retry key | 9.5 | [Retry keys](#retry-keys-and-attempts) |
| Schema and black-box vectors before implementation | 9.2 | [Versioning](#versioning) |
| A breaking change ships with an explicit migration, never a dual reader | 9.15 | [Versioning](#versioning) |

## The envelope

One envelope carries every result: CLI output under `--json`, every HTTP
response body (2xx and non-2xx), and every event in the event read. There is no
second result shape.

| Member | Type | Required | Meaning |
|---|---|---|---|
| `schema_version` | integer | yes | Envelope version. This standard defines version 1. |
| `operation` | string | yes | Dotted operation name, for example `message.send`, `session.join`, `install.apply`. Stable per operation. Two fixed identifiers cover input that names no operation: `cli.unresolved` (an unknown command token) and `http.unresolved` (an unknown route). Neither carries the unknown token. |
| `status` | `ok` \| `refused` \| `uncertain` | yes | The closed status vocabulary. Decides the exit code. |
| `code` | string | yes | A catalogue code. For `ok` an outcome code (`ok`, `unchanged`, ...). |
| `message` | string | yes | The catalogue's fixed text for `code`. For humans; never parsed; never contains request values. |
| `data` | object or null | yes | Operation-specific result, defined by the operation's schema. `null` when there is nothing to return. |
| `next_step` | object or null | yes | `{ "text": string, "command": string or null }`. Required for every code whose catalogue entry has a next step; `null` only for `ok` and `unchanged`. |
| `warnings` | array | yes | Zero or more `{ "code": string or null, "message": string }`. A warning never changes status. |
| `exclusions` | array | yes | Approved exclusions: `{ "item": string, "approval": string, "reason": string }`. Empty unless the code is `applied_with_exclusions`. |
| `checks` | array | no | Verified facts the result depends on: `{ "name": string, "result": "true" \| "false" \| "could_not_check", "code": string or null }`. |
| `scope` | object | for reads | What was examined: the bus root or origin, the project, the conversation. A read always names its scope, so "nothing found" and "looked in the wrong place" differ. |
| `replayed` | boolean | no | `true` when a verified duplicate retry returned the original result. |
| `attempt` | string | when `uncertain` after a write, and on every replay of an unresolved attempt that does not return `ok`, except a refusal that settles the attempt (slice 1 D117) | A short local attempt reference. Never the retry key. |
| `retry_after_seconds` | integer | with `busy` | When a retry can help. |

Rules:

- `status`, `code` and `message` always agree with the catalogue row for
  `code`. A code never appears with a status other than its catalogue status.
- Operation results go in `data`. A new optional top-level member is added
  only through the change rule in [Versioning](#versioning). Like any optional
  response member, it does not change `schema_version`.
- An operation that changes state reports every record it changed, in one of
  two forms (WP17 XV-19, s6). **Typed members:** when the result returns each
  changed record as its own member (for example `work.finish`: `reply`,
  `obligation` and `delivery`; `message.send`: the message and its
  deliveries; a write that changes one record returns that record), those
  members are the report and there is no `effects` list. **An effects list:**
  a write that changes records it does not return, or that has a preview, lists
  its effects in `data.effects`, each
  `{ "kind": string, "target": string, "result": string }`. The slice's
  surfaces name which form each write uses; the response schemas are closed
  accordingly. In a preview
  (`--dry-run`, or the stderr text shown before confirmation) `result` is
  `will_apply` or `will_keep`. In the result it is `applied`, `kept`,
  `not_attempted` or `unknown`. `applied`, `kept` and `not_attempted` were each
  verified after the operation. `unknown` is allowed only when the status is
  `uncertain` (exit 3): the effect was attempted and could not be verified, for
  example after a lost reply or an unfinished rollback. An `uncertain` result
  still repeats every preview entry. The preview
  and the result list the same entries in the same order. A preview therefore
  says, before confirmation, which objects are removed and which are kept. It
  cannot list an object without saying which. The confirmed change is bound
  to its preview: the preview carries a digest of its effects, the change
  sends it back, and an effect set that changed in between is refused
  (`approval_stale`) with nothing changed, so a confirmation never applies to
  objects the operator did not see (WP17 XV-18). A required vector covers
  destructive removal ([Required vectors](#required-vectors)).

JSON Schema 2020-12 fragment (the complete schema ships with the slice
contracts):

```json
{
  "$schema": "https://json-schema.org/draft/2020-12/schema",
  "$id": "urn:agent-bus:contract:envelope:1",
  "type": "object",
  "required": ["schema_version", "operation", "status", "code", "message",
               "data", "next_step", "warnings", "exclusions"],
  "properties": {
    "schema_version": { "const": 1 },
    "operation": { "type": "string", "pattern": "^[a-z][a-z0-9_]*(\\.[a-z][a-z0-9_]*)+$" },
    "status": { "enum": ["ok", "refused", "uncertain"] },
    "code": { "type": "string", "pattern": "^[a-z][a-z0-9_]{1,47}$" },
    "message": { "type": "string", "maxLength": 300 },
    "data": { "type": ["object", "null"] },
    "next_step": {
      "oneOf": [
        { "type": "null" },
        {
          "type": "object",
          "required": ["text", "command"],
          "properties": {
            "text": { "type": "string", "maxLength": 300 },
            "command": { "type": ["string", "null"], "maxLength": 300 }
          },
          "additionalProperties": false
        }
      ]
    },
    "warnings": {
      "type": "array",
      "items": {
        "type": "object",
        "required": ["code", "message"],
        "properties": {
          "code": { "type": ["string", "null"] },
          "message": { "type": "string", "maxLength": 300 }
        }
      }
    },
    "exclusions": {
      "type": "array",
      "items": {
        "type": "object",
        "required": ["item", "approval", "reason"],
        "properties": {
          "item": { "type": "string" },
          "approval": { "type": "string" },
          "reason": { "type": "string" }
        }
      }
    },
    "checks": {
      "type": "array",
      "items": {
        "type": "object",
        "required": ["name", "result", "code"],
        "properties": {
          "name": { "type": "string" },
          "result": { "enum": ["true", "false", "could_not_check"] },
          "code": { "type": ["string", "null"] }
        }
      }
    },
    "scope": { "type": "object" },
    "replayed": { "type": "boolean" },
    "attempt": { "type": "string", "pattern": "^[a-z0-9]{6,16}$" },
    "retry_after_seconds": { "type": "integer", "minimum": 1 }
  },
  "additionalProperties": false,
  "allOf": [
    { "if": { "properties": { "status": { "const": "ok" } } },
      "then": { "properties": { "code": { "enum": ["ok", "unchanged", "applied_with_exclusions", "restart_required"] } } } },
    { "if": { "properties": { "code": { "const": "applied_with_exclusions" } } },
      "then": { "properties": { "exclusions": { "minItems": 1 } } },
      "else": { "properties": { "exclusions": { "maxItems": 0 } } } },
    { "if": { "properties": { "code": { "const": "busy" } } },
      "then": { "required": ["retry_after_seconds"] } }
  ]
}
```

The envelope schema is closed at the top level for the server's own contract
tests. Clients reading it follow the response rule in [Decoding](#decoding)
and ignore unknown members.

An example refusal, as written to stdout under `--json`:

```json
{
  "schema_version": 1,
  "operation": "message.send",
  "status": "refused",
  "code": "not_member",
  "message": "The session is not a member of this conversation.",
  "data": null,
  "next_step": { "text": "Run next_step.command when one is given; otherwise stop and report it to the project lead.", "command": null },
  "warnings": [],
  "exclusions": []
}
```

## Status and honest results

| Status | Means | The caller may assume |
|---|---|---|
| `ok` | The operation did what was asked, and every effect it reports was verified. | The reported state holds. |
| `refused` | The operation did not take effect, and the system verified that. Nothing changed, or every partial change was rolled back and the rollback was verified. | The state is as it was before the call, or as `data.effects` lists. |
| `uncertain` | The outcome is not known. A write may or may not have taken effect, or a read could not check what it was asked. | Nothing. Reconcile before acting on the result. |

Honest-status rules (9.6):

1. **Status never says more than was verified.** A step that ran but whose
   effect was not checked does not make the result `ok`. If verification is
   part of the operation and could not run, the result is `uncertain`.
2. **"Could not check" is a value.** A fact in `checks` is `true`, `false` or
   `could_not_check`. A read that could not reach what it reports on returns
   `uncertain`, never an empty `ok` and never `false`.
3. **`unchanged` is verified.** `unchanged` is returned only after the
   system read the requested end state and found it already holds. A state
   that prevents the action, such as an operator STOP or a channel that is not
   ready, is a refusal (`operator_stopped`, `channel_not_ready`), never
   `unchanged`. An existing state that cannot be read is `could_not_check`.
   A repeated start of a seat that is still `starting`, before its join is
   verified, is `busy`; a fresh start once the seat is `uncertain` (the
   dispatch's fate unknown) is `uncertain` (`could_not_check`), while a replay
   of the reserving key stays `busy` as long as its reservation is in
   progress. It is never `unchanged` and never exit 0: the
   verified end state is a joined session under the recorded launch, with fresh
   wake readiness and the seat not paused. A start on a paused seat is
   `operator_stopped`. A fresh negative wake observation on a repeated start is
   `channel_not_ready` (refused, exit 2); `could_not_check` (exit 3) is only
   for a fact that could not be read.
4. **Empty is not missing.** A read that examined its scope and found nothing
   returns `ok` with empty data and names the scope it examined. A read whose
   scope does not exist (no bus root at the path, no such project) is
   `refused` with `root_not_found` or `not_found`, and names the scope.
5. **Refused is verified.** An internal fault the binary catches, with an
   unverified outcome, is `uncertain` with `internal_error`, not `refused`.
   A local file-system fault is `uncertain` unless the operation verified that
   it changed nothing.
6. **A rollback is part of the result.** When an operation fails and rolls
   back, the result is `refused` only if the rollback was verified. Otherwise
   it is `uncertain` with `rollback_unverified`.
7. **Partial application is stated, not hidden.** When an operation stops
   with some effects in place and no rollback, the result is `uncertain`. It
   lists the surviving effects in `data.effects`, an effect that may or may not
   have happened as `unknown`, and its next step says how to resume. For an
   update that is `update_incomplete`.
8. **Recorded outcomes follow verification.** An outcome is written to history
   or a journal only after the checks that justify it. A failed start is never
   journalled as a success outcome, not even provisionally.

## Exit codes

The exit code comes from the status alone.

| Exit | When |
|---|---|
| `0` | `status: ok`. Includes `unchanged`, `applied_with_exclusions`, `restart_required` and a verified duplicate retry that replays the original result (`replayed: true`). |
| `2` | `status: refused`. Includes usage errors (`usage_invalid`). |
| `3` | `status: uncertain`. Includes `internal_error` and every lost reply. |
| `1` | No envelope could be written at all, for example stdout closed. Nothing else uses 1. |

No other exit code is produced. A command never exits 0 with a refusal and
never exits 2 for an unverified outcome. The binary recovers panics at the top
level and writes `internal_error`, because the Go runtime's own panic exit
(2) would read as "refused". Signals: an interrupt before any request is sent
is `refused` with `interrupted`; after a write request was sent it is
`uncertain` with `outcome_unknown`. The binary writes the envelope before it
exits in both cases.

**Exclusions.** An exclusion is an item the operator approved leaving out of
an operation *before* it ran, with the approval reference recorded. A result
with approved exclusions and every other item verified is `ok` with
`applied_with_exclusions` and exit 0 (charter section 10). An item that was
not approved, failed, or could not be verified is not an exclusion. It makes
the result `refused` (with that item's code) or `uncertain`.

**A failed update has four distinct results.** Each says what the operator
can rely on:

| Situation | Code | Status, exit | The operator can rely on |
|---|---|---|---|
| Staging failed before the switch | `staging_failed` or `staging_io_failed` | refused, 2 | The current release is untouched. |
| Effects moved, then the operation stopped without rolling back | `update_incomplete` | uncertain, 3 | `data.effects` lists what moved. Re-running the identical command resumes it. |
| The new release failed its check, and the restore was verified | `post_switch_check_failed` | refused, 2 | The new release failed its check; the state before the update was restored and verified. |
| A rollback ran but did not finish or could not be verified | `rollback_unverified` | uncertain, 3 | Inspect the active release. If `data.reason` is `interrupted` or `store_busy`, re-run the identical command to finish the rollback. If it is `snapshot_unusable`, repair the snapshot, then re-run. If it is `store_written`, apply a forward fix. |

## Streams

- **stdout under `--json`:** exactly one envelope, one JSON document followed
  by a newline, and nothing else. This holds for refusals, for empty results
  and for an idle long-poll read that returns nothing.
- **stdout without `--json`:** the human rendering of the same envelope. It is
  not a contract and is never parsed.
- **stderr:** human text only: progress, prompts, previews, diagnostics. It is
  never parsed, carries no contract, and may change in any release.

**The stream rule for consumers.** Only stdout is parsed, and only under
`--json`. A consumer that merges the two streams (for example a shell `2>&1`,
or a harness that captures one combined stream) sees human text before the
JSON and must not treat that as a contract violation. It is consuming the
contract wrongly. Agent instruction text, skills and wrappers read stdout
separately.

Producer rules:

- Under `--json`, the binary never prompts. A step that would ask for
  confirmation is `refused` with `confirmation_required` instead.
- A child process never writes to the parent's stdout. Children run with
  stdout captured or redirected. A wrapper that runs another command returns
  one envelope of its own and never adds a second document after a child's
  output.
- The slice has no follow or watch mode. If a streaming read is added later,
  it gets its own versioned format and option. `--json` keeps meaning one
  document.

**Slice-5 exception (CR-S5-5).** The server's `controller run` stderr carries
the structured log stream. Each line is one
`urn:agent-bus:contract:local.log-line:1` JSON object, as defined by the
[slice-5 structured log contract](slice-5-contracts/surfaces.md#structured-logs).

## Refusal catalogue

One registry, shared by server and client, holds every code. Each entry
carries the code, its status, its exit code, its HTTP status, whether a retry
can help, a fixed message, a next step (an exact command where one exists),
and the owning component. The binary loads the registry from one source file.
The CLI, the HTTP layer and the documentation are generated from it or tested
against it.

**Naming rules.** Codes are lowercase snake_case, ASCII, at most 48
characters, and name the condition (`<object>_<condition>` where that reads
naturally: `lease_not_held`, `release_invalid`). Codes are never numbered,
never carry a component prefix, and never encode the HTTP status. A code means
one thing everywhere. Two conditions that need different next steps get two
codes. Two conditions with the same next step share one, and the message or
`data` names the specific object.

**Owner** is the target component responsible for the condition. The names are
provisional until the target design binds them: `cli` (the client binary),
`api` (the request pipeline), `store` (messages, deliveries, obligations,
sessions), `credentials`, `install` (install, update, rollback), `lifecycle`
(agent lifecycle and wake).

**Next-step placeholders** in angle brackets are filled from the envelope
(`<attempt>`, `<command>`), never from request values.

### Outcomes (`ok`, exit 0)

| Code | HTTP | Retry | Message | Next step | Owner |
|---|---|---|---|---|---|
| `ok` | 200 or 201 | no | The operation completed. | none | any |
| `unchanged` | 200 | no | Already in the requested state; nothing changed. | none | any |
| `applied_with_exclusions` | 200 | no | Applied and verified, except the approved exclusions listed. | Review `exclusions`; each names its approval. | install |
| `restart_required` | 200 | no | Applied and verified; it takes effect after a restart. | Run the restart command in `next_step.command`. | install |

### Request and usage (`refused`, exit 2)

| Code | HTTP | Retry | Message | Next step | Owner |
|---|---|---|---|---|---|
| `usage_invalid` | none (CLI only) | no | The command line is not valid for this command. | `agent-bus <command> --help` for a resolved command path; `agent-bus --help` when the command is unresolved. | cli |
| `request_invalid` | 400 | no | The request does not match its schema. | Correct the member named by `data.pointer`, then send again. | api |
| `request_too_large` | 413 | no | The request exceeds the size limit. | Reduce the request below `data.limit_bytes`. | api |
| `version_unsupported` | 400 | no | The contract or record version is not supported here. | Update the older of client and server to the same release. | api |
| `method_not_allowed` | 405 | no | The route does not accept this method. | Use a method listed in the `Allow` header. | api |
| `unsupported` | 422 | no | This build does not support the requested option, platform or provider. | Choose a supported value from `data.supported`. | any |
| `confirmation_required` | none (CLI only) | no | This change needs confirmation, and none could be asked for. | Review the preview with `--dry-run`, then re-run with `--confirm`. | cli |
| `interrupted` | none (CLI only) | yes | Interrupted before any request was sent; nothing changed. | Run the command again. | cli |

### Credentials and access (`refused`, exit 2)

| Code | HTTP | Retry | Message | Next step | Owner |
|---|---|---|---|---|---|
| `credential_missing` | none (CLI only) | no | No credential is provisioned for this bus. | Ask the operator to provision a credential, then run setup. | credentials |
| `protected_path_unsafe` | none (CLI only) | no | A path that must be private to the current user is not: the credential store, the install root or the release source checkout. | Have the operator repair ownership and owner-only permissions of `data.path` (named, with its role in `data.role`), then re-run. | install |
| `insecure_endpoint` | none (CLI only) | no | The bus origin failed TLS, trust-root or name checks; no credential was sent. | Check the configured origin and trust root with the operator. | credentials |
| `unauthenticated` | 401 | no | The credential is not valid for this bus. | Ask the operator for a current credential. | credentials |
| `session_expired` | 401 | no | The session's lease has ended. | Join again. | store |
| `forbidden` | 403 | no | The credential does not allow this action on this resource. | Ask the operator or lead for the capability in `data.capability`. | credentials |
| `not_member` | 403 | no | The session is not a member of this conversation. | Run next_step.command when one is given; otherwise stop and report it to the project lead. | store |

### State (`refused`, exit 2)

| Code | HTTP | Retry | Message | Next step | Owner |
|---|---|---|---|---|---|
| `root_not_found` | none (CLI only) | no | No bus root exists at the path examined. | Check `--root` against `scope.root_sha256`, the SHA-256 of the path given; initialise a new root with setup. | cli |
| `not_found` | 404 | no | The named object does not exist in the scope examined. | List the scope with the matching read command and check the id. | any |
| `state_conflict` | 409 | no | The object's current state does not allow this change. | Read the current state, decide, and send a new request. | any |
| `retry_key_reused` | 422 | no | This retry key was already used for a different request. | Send the new request with a new retry key. | store |
| `busy` | 409 | yes | Another operation holds this resource. | Retry after `retry_after_seconds`. | any |
| `disabled` | 409 | no | The feature is turned off by configuration. | Enable it with the command in `next_step.command`, if the operator agrees. | any |
| `recipient_unknown` | 422 | no | A recipient is not known in this conversation. | List the conversation's members and correct the recipient. | store |
| `role_vacant` | 409 | yes | No session currently holds the addressed role. | Address the lead, or wait for the role to be assigned. | store |
| `lease_not_held` | 409 | no | The caller does not hold the current lease on this delivery. | Claim again; reconcile any external effect before repeating it. | store |
| `reply_target_invalid` | 422 | no | The reply refers to a request that is unknown, closed or not addressed to the caller. | Read the conversation and reply to an open request. | store |
| `approval_required` | 409 | no | This plan needs operator approval. | Ask the operator to approve the plan digest in `data.plan`. | install |
| `approval_stale` | 409 | no | The approval does not match the current plan. | Plan again and ask for a fresh approval. | install |
| `operator_stopped` | 409 | no | An operator STOP prevents this action. | Ask the operator to lift the STOP, then retry. | lifecycle |
| `channel_not_ready` | 409 | yes | The agent's channel is not ready to receive. | Start the agent session with its channel, then retry. | lifecycle |
| `choice_required` | 409 | no | A decision is needed before this can go ahead; no session or launch was created. | Re-run with one of the commands in `data.choices`. | store |
| `validation_failed` | none (CLI only) | no | An external validator rejected the input. | Read `data.summary`, correct the input, then re-run. | any |
| `declined` | 409 | no | The operator declined this change. | none needed; plan again only if the operator asks. | install |
| `prerequisite_missing` | none (CLI only) | no | A required program is missing or below its minimum version. | Install `data.program` at version `data.minimum` or later. | install |
| `unsafe_location` | none (CLI only) | no | A path is not safe to use: ownership, permissions, link or location. | Repair or move `data.path`, then re-run. | any |
| `record_corrupt` | 500 | no | A stored record failed validation at its own version. | Stop writing; inspect, then restore the record from backup. | store |
| `migration_required` | 409 | no | Stored records are at another version. | Run the migration for `data.from_version`. | store |

### Install, update and rollback (`refused` unless marked, exit from status)

| Code | Status | Retry | Message | Next step | Owner |
|---|---|---|---|---|---|
| `downgrade_refused` | refused | no | The target is older than the current release or its rollback floor. | Choose a release at or above `data.floor`. | install |
| `no_previous_release` | refused | no | There is no previous release to roll back to. | none needed; the current release stays active. | install |
| `protected_path_unsafe` | refused (CLI only) | no | A path in the install root tree or credential store lacks owner-only protection. | Repair ownership and owner-only permissions of `data.path`, then re-run. | install |
| `previous_release_incomplete` | refused | no | The previous release is incomplete and cannot be restored. | Update to a complete release instead of rolling back. | install |
| `release_invalid` | refused | no | The release package failed verification. | Fetch the release again from its source; do not bypass verification. | install |
| `release_untrusted` | refused | no | The release's digest does not match the operator's pin. | Check the pin with the release's publisher out of band; do not bypass it. | install |
| `source_denied` | refused | no | The release source refused access to this client. | Check the release source credential with the operator. | install |
| `staging_failed` | refused | no | The staged release failed verification; the current release is untouched. | Report it; the incomplete release is kept aside for inspection. | install |
| `staging_io_failed` | refused | yes | The new release could not be written while staging; the current release is untouched. | Fix the cause in `data.reason`, then update again. | install |
| `update_incomplete` | uncertain | no | Part of the update was applied and the operation stopped. | Re-run the identical command; it resumes the operation in `data.operation_id`. | install |
| `post_switch_check_failed` | refused | no | The new release failed its check; the state before the update was restored and verified. | Report it; the failed release is kept aside for inspection. | install |
| `rollback_unverified` | uncertain | no | A rollback ran but did not finish or could not be verified. | Inspect the active release. If `data.reason` is `interrupted` or `store_busy`, re-run the identical command to finish the rollback. If it is `snapshot_unusable`, repair the snapshot, then re-run. If it is `store_written`, apply a forward fix. | install |
| `service_unavailable` | refused | no | The user's service manager could not be reached; nothing was registered or stopped. | Fix the cause in data.reason (on Linux, a user session or linger), then run the command again. | install |
| `service_unverified` | uncertain | no | The service manager accepted the request, but the controller's state was not confirmed. | Read data.observed and the log in data.log, then run the command again. | install |
| `controller_unmanaged` | refused | no | A controller for this bus root runs outside install's service unit; nothing was stopped or started. | Stop that controller where it was started, then run the command again. | install |
| `source_unreachable` | uncertain | yes | The release source could not be checked. | Check the source is reachable, then run the check again. | install |

These codes have no HTTP status: install, update and rollback are local file
operations behind one pointer (9.13). If a later surface exposes them over
HTTP, the change rule assigns the status.

#### Errata (slice 6a, 2026-12-01)

- D6 changes the operation example to `install.apply`.
- CR-2 gives `rollback_unverified` separate recovery guidance for an interrupted rollback, an unusable snapshot and a store that requires a forward fix.
- CR-5 (lead ruling 10:25Z) makes the verified failure message cover first-install compensation.
- R2-13 limits `release_untrusted` to a digest mismatch and directs the operator to check the pin out of band.

### Transport and uncertain outcomes (client side)

| Code | Status | HTTP | Retry | Message | Next step | Owner |
|---|---|---|---|---|---|---|
| `outcome_unknown` | uncertain | none | yes | The request was sent and its outcome is not known. | Re-run the same command with `--attempt <attempt>`. | cli |
| `bus_unreachable` | uncertain | none | yes | The bus could not be reached; nothing was checked. | Check the bus is running at the configured origin, then retry. | cli |
| `response_invalid` | uncertain | none | no | The bus's reply was not a valid envelope. | Check that client and server are the same release; report if they are. | cli |
| `redirect_refused` | refused | none | no | The bus answered a read with a redirect, which the client never follows. | Check the configured origin. | cli |
| `response_too_large` | refused | none | no | The reply exceeds the client's read limit. | Narrow the read with `--limit`. | cli |
| `could_not_check` | uncertain | 503 | yes | A check this result depends on could not run. | Run the inspect command in `next_step.command`, then retry. | any |
| `internal_error` | uncertain | 500 | no | An internal fault interrupted the operation; its outcome is unverified. | Inspect state before retrying any write; report with the `operation`. | any |

**Transport reasons are codes, not text.** The client turns every transport
failure into one of these codes. **After a write was sent, the post-send rule
takes precedence over every other client-side code.** If the reply is lost or
unusable, the result is always `outcome_unknown`, exit 3. That covers a
timeout, a connection failure, a redirect, a reply over the size limit, a
malformed reply, and a 4xx or 5xx without an envelope. The CLI, not the
server, attaches the `attempt` reference, because the CLI holds the attempt
record. Its next step names the local
attempt reference, and re-running with it resends the retained retry key
(research brief, area 4). A read keeps its specific code: `bus_unreachable`, `response_invalid`,
`redirect_refused` or `response_too_large`. A 4xx or 5xx answer that carries an envelope is passed
through with the server's own code. There is no generic "HTTP refused" code.

The catalogue has **60 codes**. `choice_required` was added on 2026-11-28 under
the change rule in [Versioning](#versioning), with the slice-1 contracts, which
carry its registry entry and vectors (owner `store`, bound to `membership`).
The other code the target design requested, `acknowledgement_required`, stays
requested until the slice that rebuilds policy republication uses it. The same change gave
`could_not_check` HTTP 503 for the server's own seat checks (a seat start whose
readiness or dispatch fate cannot be read); the CLI passes that envelope
through like any other server envelope. A slice surface emits only the codes its
schema lists, and its vectors cover each of those codes (see
[Versioning](#versioning)).

## HTTP

- **One body.** Every response, 2xx or not, has the envelope as its body,
  `Content-Type: application/json`. There is no second error shape and no
  plain-text error body.
- **Status from the code.** The HTTP status is the catalogue's HTTP column for
  `code`. A refusal is never answered with 200, and a success is never
  answered with a 4xx.
- **Uncertain on the server.** `internal_error` is 500. A server that cannot
  tell whether a write committed says so with `internal_error`. It never
  claims a refusal.
- **No redirects.** The server never redirects a request. The client never
  follows one (see the transport table).
- **401 and 403 stay distinct, and both stay distinct from 409.** 401 means
  no valid credential (`unauthenticated`, `session_expired`). 403 means a valid
  credential that does not allow the action (`forbidden`, `not_member`). 409
  means the current state prevents the action (`state_conflict` and the other
  409 codes). A 409 makes no authorization claim beyond the checks that ran
  before it: a lockout `busy` runs before the credential is verified, so it
  says nothing about the credential. A 401 carries
  `WWW-Authenticate: Bearer`.
- **Authentication failure is opaque.** `unauthenticated` never says whether
  the credential was unknown, wrong, expired, revoked or meant for another
  bus. A lockout after repeated failures is `busy` with a retry hint, the same
  for known and unknown credentials.
- **Opaque end to end.** The client passes a server's 401 or 403 envelope
  through with its own code. It never rewraps a 401 as `forbidden` or a 403 as
  `unauthenticated`. A wrong registration secret is therefore `unauthenticated`
  from the server to the CLI's output.
- **A session subject in a second header (D122).** An operation that declares
  a session subject, today only `seat.adopt`, also takes
  `Agent-Bus-Session-Authorization: Bearer <session bearer>`. No other
  operation accepts the header.
  - There is exactly one value, with the `Bearer` scheme and bearer syntax.
    It must resolve to a session-kind credential whose agent and session
    equal the body's. A missing or second value, or a base, operator or
    registration credential, is `unauthenticated`.
  - Both credentials authenticate before any retry receipt is served. The
    failure counters clear only after both pass, and a failure of either
    counts toward the lockout.
  - The lookup does not revive an away session.
  - A digest is never proof: SHA-256 of a bearer is the server's lookup key,
    and it is refused as a credential.
- **`busy`** carries both `Retry-After` and `retry_after_seconds`.
- **Unknown routes and methods.** An unknown path is `not_found` (404). A
  known path with an unsupported method is `method_not_allowed` (405) with
  `Allow`. The framework's own default bodies are never sent.
- **Rules borrowed from problem details, not the media type.** The code is the
  stable identifier. The message is fixed per code and is not parsed. Clients
  ignore unknown members in responses.
- **Messages never echo request values** (see [Secrets](#secrets-and-echo)).

## Decoding

One unknown-member rule per direction, so every vector has one expected
result:

| Direction | Unknown member | Duplicate member | Case-folded match |
|---|---|---|---|
| Requests (CLI to server, and every file the CLI reads as input) | refused, `request_invalid` | refused | refused |
| Reopened records of the store's own version | refused as corrupt, `record_corrupt` | refused | refused |
| Records of another version | go through their migration, or `migration_required` | refused | refused |
| Responses and events read by clients | ignored | refused (`response_invalid`) | refused (`response_invalid`) |

- Strict decoding happens before schema validation, because a general JSON
  decoder silently folds case and keeps the last duplicate. Required members
  are checked explicitly. A missing member is never filled with a zero value.
- `request_invalid` names the offending member only by a JSON pointer built
  from schema-known names. An unknown member is reported as "an unknown
  member", without its name, because the name is request text.
- Size limits apply before decoding: `request_too_large` for requests, and
  `response_too_large` for replies to reads. A reply to a sent write that
  exceeds the limit, or fails decoding, is `outcome_unknown`, under the post-send
  rule in [Transport](#transport-and-uncertain-outcomes-client-side).

## Secrets and echo

9.11: secrets never appear in output, logs or messages.

1. No message, warning, next step, parser error, log line or suggested command
   contains a credential, a session secret, a retry key, or any request value.
   Messages are fixed per code. `data` on a refusal carries only values the
   catalogue entry defines: pointers, limits, schema-known names, and paths the
   system itself chose.
2. Secrets never travel on the command line, where process listings show
   them. The CLI reads them from owner-only files or from stdin.
3. The retry key never appears in output. Only the attempt reference does,
   and it is useless without the local attempt record.
4. Diagnostics taken from a child process or an upstream reply are not copied
   into output. The envelope names the condition by code.
5. The session bearer in `Agent-Bus-Session-Authorization` (D122) is never
   journaled, is not part of the receipt digest, and never appears in a
   request body, a response, a receipt, an attempt record or a log. A body
   carries only the digest of a replacement credential, and a reply never
   echoes that digest.
6. **Contract test.** A synthetic secret marker is passed in a malformed
   argument, in a simulated upstream error, and as the retry key of a write
   whose reply is lost. The test asserts that neither stdout nor stderr nor the
   log contains it.

## Flags and grammar

One grammar for every command:

```text
agent-bus <command> [<subcommand>] [options] [--] [operands]
```

- **Options come after the command path, in any order.** No option is
  accepted before the command, except `agent-bus --help` and
  `agent-bus --version` on their own. An option means the same thing in every
  position after the command. `--` ends options; an operand that begins with
  `-` goes after `--`.
- **Global options** are defined once and accepted by every command:
  `--json`, `--root <path>` (the bus root on this machine), `--help`. Every
  command accepts them in the same way, so a caller never needs to know which
  parser level owns an option.
- **Command options** belong to the leaf command only.
- **No silent ignoring.** A command uses every option it accepts. An option a
  command does not use is `usage_invalid`, never accepted and ignored.
- **Names.** Long options only, lowercase kebab-case (`--retry-key-file`). Values as
  `--name value` or `--name=value`. A boolean option is a bare flag. A
  negation (`--no-name`) exists only where the default is on. The slice has no
  short options.
- **Documented order.** "Flags in a consistent order" (section 10) is a
  documentation rule, because parsing accepts any order. Help, examples, skills
  and rendered instruction text always list options in one canonical order:
  1. scope: `--root`, `--project`, `--conversation`, `--role`;
  2. the operation's own options, in the order of its schema;
  3. write control: `--retry-key-file`, `--attempt`, `--dry-run`, `--confirm`;
  4. output: `--json`.
- **`--json`** selects the envelope on stdout ([Streams](#streams)). It never
  changes what the command does, only how the result is written.
- **`--dry-run`** writes the plan as `ok` with `data.effects` in the
  `will_apply` and `will_keep` states and changes nothing. **`--confirm`** is required for a
  destructive change when no terminal is available to confirm.

## Retry keys and attempts

9.5: every write carries a retry key.

- `--retry-key-file <path>` supplies a key from an owner-only file, or from
  stdin when the path is `-`. A key is never accepted as an argument value,
  where process listings and shell history would show it. A file that is not
  owner-only is `unsafe_location`. When no key is supplied, the CLI generates
  one. Either way, the CLI records the key in a local attempt record, in
  owner-only storage, before it sends the request. The record keeps the full
  intent, including any body read from stdin or a file, so re-running with
  `--attempt` needs no input again.
- Keys are scoped to the caller's **membership**, the session (a session
  bearer; the registered agent and its conversation for a base bearer), not to
  a session credential: the same key from another caller is a different key,
  and a replay after a rejoin with continuity (same session, rotated bearer) is
  still the same key. A later session of the same conversation, in this
  project or another, is a new membership and a new scope: the CLI refuses to
  re-run an attempt made under another membership (`not_member`, reason
  `membership_changed`), so a lost request is never executed and a saved
  result never released under it (WP17 XV-01, ARCH-02). One exception: keys for `agent-bus start` are scoped to the launcher's
  principal and the seat, because a headless start with `--new` reserves the
  seat before any conversation exists. A second exception: a continuity
  `session join` made with the bearer of an away, gone or rule-retired
  session uses the base bearer's scope (the agent and its conversation), so a
  base-bearer retry after a lost rotation reply finds the same reservation
  ([Retry keys](slice-1-contracts/surfaces.md#retry-keys)).
- Same key and same intent: the caller is authorized again, against current
  credentials and membership, **before** the saved result is released. If the
  caller is still allowed, the original result is returned with
  `replayed: true` and its original code, exit 0 when that was `ok`. If not,
  the current refusal is returned (for example `not_member` after the caller
  lost membership), and the saved result is not disclosed.
- A first response with status `uncertain` (for example HTTP 500
  `internal_error`) does not settle the attempt either: the commit is
  unverified, so the CLI keeps the record, key and intent, and the envelope
  carries the same `attempt` with a next step to re-run with `--attempt`.
- After a lost reply, only `ok` settles the attempt, apart from the D117 rule
  below. Every other replay
  result keeps it pending, because the original write may have committed: a
  refusal for access (`not_member`, `forbidden`, `unauthenticated`,
  `session_expired`), `busy`, `uncertain` with `internal_error`, or another
  lost reply. The envelope carries the same `attempt`, and its next step is to
  re-run with `--attempt <attempt>`, after restoring access where that is the
  cause. When the bus's reply names the command that restores access, the
  envelope keeps that command and the handle stays in `attempt`. One exception: the CLI's own `membership_changed` refusal carries the
  `attempt`, a null command and `data.actor` `operator`, because a re-run
  would meet the same refusal. The operator reconciles that attempt. The caller is never told to send again with a fresh key, which could
  duplicate the original. Where a catalogue next step says "send again" and the
  envelope carries an `attempt`, it means re-running with that attempt
  reference.
- Replaying `agent-bus start` never dispatches again. When the original
  outcome is known, it returns the historical launch receipt with
  `replayed: true` and the seat's current state and readiness, with their
  observation times, in `data.current`, plus a warning when they differ from
  the original result.
- Apart from the D117 rule below, a pending attempt ends without a replay only by `--attempt <attempt>
  --discard`, a local operation the caller runs after reading the
  conversation. It changes nothing on the server.
- One kind of record has its own rule ([slice 1 D117](slice-1-contracts/freeze.md)):
  an unfinished acknowledgement of a first join is kept after a refused
  replay unless the reply shows that its join is over, in which case it is
  settled and the reply carries no `attempt`; it also ends without a replay
  when a later reply shows that, when another acknowledgement of the join
  saves the session, or when the conversation's session is live, which also
  ends an unanswered `session.join` record of a first join; and it
  can't be discarded while no session is saved. The slice 1
  [join flow](slice-1-contracts/surfaces.md#join-flow) has the full rule.
- Same key and a different intent: `retry_key_reused`.
- Same key while the first attempt is still running: `busy` with a retry hint.
- A lost reply is `outcome_unknown` with `attempt`. Re-running the same command
  with `--attempt <attempt>` resends the retained key and intent, so the retry
  settles the outcome. `--attempt` and `--retry-key-file` are never given together.
  Re-running with `--attempt` and a different intent is `usage_invalid`.
- "Same intent" is the fingerprint rule of the research brief (area 5, item
  6): canonical JSON (RFC 8785) over the defined intent fields.

## Versioning

- **Envelope and records.** Every envelope, request, event and persisted
  record carries an integer `schema_version`. Every schema's `$id` carries its
  version (`urn:agent-bus:contract:<name>:<version>`).
- **What is breaking.** A change is breaking if any existing positive vector
  would fail, or any negative vector would change code, against the new build.
  Examples: removing or renaming a member; making an optional request member
  required; changing a code's status, exit or HTTP status; giving a code a new
  meaning.
- **What is not breaking.** Adding an optional response or event member,
  top level or inside `data` (clients ignore it). It does not change
  `schema_version`. The server's closed contract schema is updated in the same
  change. Adding a catalogue code that only a new operation emits.
- **Client and server move together.** One binary per release (9.13) contains
  both. A client that meets a server of another contract version gets
  `version_unsupported`. There are no compatibility windows and no dual
  readers (9.15).
- **Every persisted change** ships with an explicit migration (9.15). That
  includes a changed default that leaves old records valid, because the
  default changes what an old record means. The migration has positive and
  negative vectors. A rollback rehearsal with outstanding deliveries intact
  runs at cutover, and for any migration that can affect outstanding
  deliveries (research brief area 5, item 5).
- **Codes are never reused.** A removed code is marked retired in the registry
  and never gets a new meaning. The same applies to removed member names.
- **Changing the catalogue.** Adding or changing a code is a contract change.
  It lands with its registry entry, its message, its next step, its owner, and
  at least one vector, before the implementation that emits it.
- **Contracts first (9.2).** A surface has its JSON Schema, its vectors and a
  black-box test before it has an implementation. The black-box tests run the
  built binary in a temporary home: input, expected exit code, stdout validated
  against the envelope schema, and an expected stderr pattern. They run on
  Linux, macOS and Windows.
- **Catalogue conformance.** Every code in any public vector resolves to an
  entry in this catalogue. Every code a slice surface can emit has at least one
  vector. A test checks both directions.

## Required vectors

### Current store format in vectors

Use the reserved JSON number `current_format` when a vector means the store
format specified by its contract package. The harness seeds it from the
`format_version` const in the store-meta schema. Slice 5 inherits the anchor
from slice 1. Before executing vectors with a supplied binary, the harness
configures a disposable root once and checks the format the binary wrote to
`storage/meta` against the anchor. A failed probe or a mismatch stops the run
before any vector step. Vectors may read the reserved variable in any step.
Validation and execution reject attempts to capture or overwrite it.

| Use | Vector rule |
|---|---|
| Substitute a JSON number into a request or synthetic response | Set the step's `subst` entry to `"current_format"`, for example `"/http/body/format_version": "current_format"`. |
| Substitute into CLI arguments | Set the step's `subst` entry to a string template, for example `"/cli/argv/6": "template:{current_format}"`. |
| Compare an expected number | Set a body-relative pointer in `expect.vars` or `store.records[i].vars` to `"current_format"`, for example `"/data/store/format": "current_format"`. The matcher requires equality, and schema validation uses the anchor in the expected body. |
| Compare a filename containing the format | Set a body-relative pointer in `expect.templates` to a template such as `"store-f{current_format}-g1-000000000000.db"`. |

Numeric examples at bound pointers stay in the vector body. A literal without a
variable or template rule keeps its existing meaning, including a historical
migration version or a deliberately unsupported version.

### Required cases

The slice's vector set includes at least these cases. They pin the rules
above that are easiest to get wrong:

1. **Replay after lost membership.** A send commits and its reply is lost.
   The caller is then removed from the conversation and re-runs with
   `--attempt`. Expected: `refused`, `not_member`, exit 2, no part of the saved
   result in the output, the same `attempt` in the envelope, and a next step
   that is the join or enrol command the bus's reply supplies, kept as given
   with the handle in `attempt`, or else names `--attempt`; never a fresh key. After access is restored to the
   **same membership** (a rejoin with continuity after the lease ended), the
   same re-run returns the original result with `replayed: true`, exit 0, and
   the conversation holds exactly one copy of the message. After a removal
   and a new membership of the conversation, the re-run is `not_member` with
   reason `membership_changed`, sends nothing, and returns the same `attempt`,
   a null command and `data.actor` `operator`; the attempt is kept. When the
   replay meets `forbidden`, `busy` or `uncertain` with `internal_error`, the
   attempt also stays pending, and the next step is the command to re-run
   `--attempt <attempt>`.
2. **Destructive removal, preview then result.** The preview of a forced
   session removal lists three effects: the session record `will_apply`
   (removed), the session's access `will_apply` (revoked), and its addressed
   mail `will_keep`. The result lists the same three, `applied`, `applied` and
   `kept`, each verified afterwards.
3. **Unknown command carrying a secret.** `agent-bus <token>`, where the token
   contains the synthetic secret marker. Expected: `refused`, `usage_invalid`,
   `operation: cli.unresolved`, next step `agent-bus --help`, and the marker in
   neither stream nor the log. The same case runs for an unknown HTTP route
   (`http.unresolved`, 404).
4. **Unusable reply to a sent write.** A send whose reply is over the size
   limit, a redirect, or a 4xx without an envelope. Expected: `uncertain`,
   `outcome_unknown`, exit 3, with an `attempt`. Re-running with `--attempt`
   settles it.
5. **Uncertain write with an unverified effect.** A forced session removal
   whose access revocation cannot be verified after the reply. Expected:
   `uncertain`, exit 3, and `data.effects` repeating all three preview entries,
   the unverified one as `unknown`.
6. **Repeated start while starting.** Start A's dispatch is held; start B for
   the same seat arrives before A's join is verified. Expected: `busy` with
   `retry_after_seconds`, exit 2, or, for a fresh key once the seat is
   `uncertain`, `uncertain`, exit 3; never `unchanged` or exit 0; exactly one backend session after A is
   released. A repeated start on a paused seat is `operator_stopped`, exit 2.
7. **Wrong registration secret.** Registration with a wrong secret. Expected:
   HTTP 401 `unauthenticated` from the server and `refused`, `unauthenticated`,
   exit 2 from the CLI, never `forbidden`, and no hint of which part was wrong.

## Contradictions in the current system, resolved

The refreshed review found five places where the current system's behaviour
contradicts its own contract or the charter. This standard resolves each one.

1. **Text appears before JSON in an update with `--json`.** In the current
   system the progress text goes to stderr and the JSON to stdout. A consumer
   merging the streams can explain the symptom, and no stdout violation was
   found in the reported path. A separate wrapper path could write two
   documents to stdout. Resolution: the [stream rule](#streams). stderr is human text and
   never parsed; only stdout is parsed, and only under `--json`. Producers
   never let a child process write to stdout.
2. **An applied update with approved exclusions reports a refusal.**
   Resolution: approved exclusions are `ok` with `applied_with_exclusions` and
   exit 0 ([Exit codes](#exit-codes)). Unapproved, failed or unverified items
   are not exclusions and make the result `refused` or `uncertain`. A failed
   start is `update_incomplete` (no rollback attempted), `post_switch_check_failed`
   (restore verified) or `rollback_unverified` (restore unfinished). See the
   four-way table in [Exit codes](#exit-codes). It is never journalled as a
   success outcome.
3. **A forced session removal says it destroys mail it keeps, and returns no
   envelope.** Resolution: every command returns the envelope. State changes
   list their effects in `data.effects` with `applied`, `kept` or
   `not_attempted`. The preview and the result use the same effect list, so the
   preview cannot claim an effect the command does not perform (required
   vector 2).
4. **An identity-scope option is accepted at different parser levels by
   different commands, and silently ignored by some.** Resolution: [one
   grammar](#flags-and-grammar). Global options are accepted by every command
   after the command name. An unused option is `usage_invalid`.
5. **An empty listing and a listing of the wrong root look the same.**
   Resolution: reads name their `scope`. An examined, empty scope is `ok` with
   empty data. A missing root is `root_not_found` with a next step. A scope that
   could not be checked is `uncertain`.

## Charter conformance

Section 9.6 and the section 10 contract-standard rules, point by point:

| Charter text | Where this standard meets it |
|---|---|
| "One envelope" / "one JSON envelope" | [Envelope](#the-envelope): CLI, HTTP bodies and events share it. |
| "Exit code 0 means it worked, including with exclusions" / "exit code 0 for success, including success with exclusions" | [Exit codes](#exit-codes): 0 for every `ok` code, including `applied_with_exclusions`. |
| "Stdout is JSON only under `--json`" | [Streams](#streams): exactly one envelope on stdout under `--json`; human text never on stdout under `--json`. |
| "Every refusal has a catalogued code and a next step" / "a catalogue of refusal codes, each with a next step" | [Catalogue](#refusal-catalogue): every `refused` and `uncertain` code has a next step. Where nothing should be done, the step says so. |
| "Status never says more than was verified, and 'could not check' is distinct from 'false'" | [Status](#status-and-honest-results), rules 1 and 2; `checks` results. |
| "Flags in a consistent order" | [Flags](#flags-and-grammar): one grammar, any-order parsing, one canonical documented order. |
| 9.2 contracts first | [Versioning](#versioning): schema, vectors and black-box test before implementation. |
| 9.5 retry key on every write | [Retry keys](#retry-keys-and-attempts). |
| 9.11 secrets never in output | [Secrets](#secrets-and-echo), with the secret-marker contract test. |
| 9.15 every data change ships with an explicit migration, no compatibility burden | [Versioning](#versioning): every persisted change, including changed defaults. |

This standard departs from no charter principle and proposes no amendment.
Two interpretations are recorded for review. "Consistent order" is read as a
documentation order on top of any-order parsing, following the POSIX
guideline that the order of options should not matter. "Every refusal has a
next step" is extended to `uncertain` results, which need one more.
