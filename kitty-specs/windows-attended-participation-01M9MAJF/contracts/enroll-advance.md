# Contract draft: `agent-bus enroll advance` (v1)

Status: planning draft. Under charter P2, the first work package publishes this as:
- `docs/design/slice-1-contracts/schemas/cli/enroll.advance.response.schema.json` (`urn:agent-bus:contract:cli.enroll.advance.response:1`);
- a `surfaces.md` section under the join flow;
- vectors;
- a `freeze.md` change-log entry.

All of these land before the implementation. The section depends on decision D-01 ([plan.md](../plan.md#d-01-first-join-order-open)); this draft is written for the recommended D1.

## Grammar

```text
agent-bus enroll advance --conversation C [--project P] [--role R] [--digest D] [--wait S] [--json]
```

- Operation id `enroll.advance`. Local orchestration over existing operations: `session.join` (through `Client.EnrollJoin`, the shared first-join writer), the pinned read, `governance.acknowledge` and `wake.status`. Its retry keys are internal and fresh per write. `--retry-key-file` and `--attempt` are not offered; resumption comes from the pending-join entry.
- `--wait S`: integer 0–30, default 0. Any other value → `usage_invalid`.
- `--role lead` is the only way to take the lead role (FR-011).

## Algorithm (one run)

1. Read `ReadConversation(C)`.
   - With a session entry: no join write. Read `wake.status --conversation C` and return `channel` or `ready`.
2. With no pending entry: send `EnrollJoin(C, scope, "")`. `scope` is set only when both `--project` and `--role` are given.
3. With a pending entry and its intent: send the pinned read. With a pending entry and no intent (lost reply): re-send `EnrollJoin` with the entry's scope, which reuses its bearer.
4. Loop while the boundary is automatic (at most 4 iterations):
   - **Menu (`available`):** choose the project: `--project`, else the only project offering an open role, else stop at `project`. Choose the role: `--role`, else `worker` if offered, else stop at `role`. Then `EnrollJoin(C, {P, R}, menuIntent)`.
   - **`choosing_workspace`:** send one scoped re-send with the current `workspace_ref`. If the state is unchanged, stop at `workspace`.
   - **`awaiting_acknowledgement` with `--digest D`:**
     - if D equals the presented digest, acknowledge (`intent`, `digest`; no nonce). On `ok`, go to step 1 (session).
     - if D differs, refuse with `acknowledgement_required` and show the current instructions.
5. If `--wait S` is above 0 and the boundary is `approval` or `workspace`: poll the request in R-01 at least 1 s apart until the deadline. Stop at the first change, refusal or `outcome_unknown`.

## Result (`--json`: exactly one JSON document on stdout)

| Code | When |
|---|---|
| `ok` | any boundary reached, including `ready` |
| `usage_invalid` | bad `C`, slug or digest form; `--wait` outside 0–30; `--digest` together with `--project` or `--role` |
| `acknowledgement_required` | `--digest` differs from the presented digest. `data` carries the new boundary, nothing is acknowledged |
| `state_conflict` | the conversation has a live session in another scope (server refusal, passed through with its command) |
| `outcome_unknown` | an inner write's outcome is unknown. `next_step.command` is the same `enroll advance` command (a rerun converges by I-1) |
| other bus or local refusals | passed through unchanged (`credential_missing`, `bus_unreachable`, `insecure_endpoint`, …) |

Success `data`:

```json
{
  "conversation_ref": "<C>",
  "boundary": "project | role | workspace | approval | acknowledgement | restart | channel | ready",
  "actor": "agent | operator | none",
  "intent": {"id": "j-…", "state": "…", "scope": {"project": "…", "role": "…"} },
  "session": "<session id> | null",
  "choices": [{"label": "…", "command": "<exact command or null>", "approver": "agent | operator"}],
  "instructions": {"project": "…", "role": "…", "digest": "<64 hex>", "quoted": "<instructions.Quote text>"},
  "waited_seconds": 0
}
```

- `instructions` appears only at `acknowledgement`. `quoted` uses `internal/wake/instructions.Quote`, the same rendering attach uses.
- At `project` and `role`, `choices[].command` holds `enroll advance` commands. Lead appears only as an explicit `--role lead` command.
- At `approval` and `workspace`, `choices` repeats the server's operator commands verbatim, with `approver` `operator`.
- At `channel`, `choices` names the confirmation command the attach channel prompt carries (`agent-bus attach --conversation C --channel-nonce <from the prompt>`); the nonce itself is never in the output.
- `next_step.command` is the agent's next `enroll advance` command when one exists.
- Human output: one status line, the quoted instructions when present, and the next command.

## Secrets (FR-005, I-7)

No bearer, prospective secret, registration secret, launch proof or channel nonce appears on stdout or stderr. Digests and intent IDs aren't secrets.

## Black-box cases (vectors)

| Vector id | Asserts |
|---|---|
| `cl-enroll-wait-range` | `--wait 31` → `usage_invalid`, one JSON document, no request sent |
| `cl-enroll-boundary` | a project with an open worker role → `ok`, `boundary` `acknowledgement`, `instructions` present, the schema validates, and no prospective bearer appears in the output |

The vectors own the result shape and the usage refusal. The behaviours (auto-worker, explicit lead, bounded wait, exact digest, ready in three runs, one join per conversation in either order) are owned by the Go acceptance tests in the plan's test budget, not repeated here.
