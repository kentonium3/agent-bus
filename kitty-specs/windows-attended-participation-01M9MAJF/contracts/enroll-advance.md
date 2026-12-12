# Contract draft: `agent-bus enroll advance` (v1)

Status: planning draft. Under charter P2, the first work package publishes this as:
- `docs/design/slice-1-contracts/schemas/cli/enroll.advance.response.schema.json` (`urn:agent-bus:contract:cli.enroll.advance.response:1`);
- a `surfaces.md` section under the join flow;
- vectors;
- a `freeze.md` change-log entry.

All of these land before the implementation. Decision D-01 was resolved as D1 by the lead on 2026-12-12 (05:27Z): either order, one join, one shared first-join implementation, and the attach contract is unchanged. See [plan.md](../plan.md#d-01-first-join-order-resolved-d1).

## Grammar

```text
agent-bus enroll advance --conversation C [--project P] [--role R] [--digest D] [--wait S] [--json]
```

- Operation id `enroll.advance`. Local orchestration over existing operations: `session.join` (through `Client.EnrollJoin`, the shared first-join writer), the pinned read, `governance.acknowledge` and `wake.status`. Its retry keys are internal and fresh per write. `--retry-key-file` and `--attempt` are not offered; resumption comes from the pending-join entry.
- `--wait S`: integer 0–30, default 0. Any other value → `usage_invalid`.
- `--role lead` is the only way to take the lead role (FR-011).

## Algorithm (one run)

*Revised 2026-12-12 after post-plan review round 1 (F-01, F-02, F-04, F-05, F-06). Every join below goes through `Client.EnrollJoin(ctx, C, scope, fromIntent)`. That is the extracted body of today's `AttachJoin`: `boundJoinRequest` with `firstAttachJoin`, so launch binding is kept (F-02). `AttachJoin` becomes `EnrollJoin(ctx, C, scope, "")`.*

0. **Scope check (F-05).** Read `ReadConversation(C)`. If `--project` or `--role` is given and differs from the session's scope or from a pending entry's scope (a scoped intent), refuse with `state_conflict`. `next_step.command` is `agent-bus enroll advance --conversation C` without the scope flags. Nothing is sent. A pending unscoped (menu) entry matches any requested scope.
1. **Session present:** no join write. Read `wake.status --conversation C` and return `channel` or `ready`.
2. **Retained acknowledgement (F-01):** with no session entry, look in the attempt journal for an unsettled `governance.acknowledge` attempt whose `scope.conversation_ref` is `C`. If one exists, replay it with `ReplayAttempt` before sending any join or new acknowledgement. Replay is the only path that can recover a committed acknowledgement, because the minted bearer hash refuses every later join (`checkJoinHash`). On `ok`, go to step 1. A definite refusal settles the attempt, and the run continues at step 3.
3. **No pending entry:** send the **unscoped** first join `EnrollJoin(C, nil, "")`. This is the same request attach's first join sends. It is never scoped, even when `--project` and `--role` are both given (F-04). Under the bearer-store lock, `prepareSecret` reuses an existing unscoped entry's prospective bearer for `C`. So whichever of attach and `enroll advance` prepares second carries the same bearer hash, and the server returns the existing pending menu intent for that hash.
4. **Pending entry and its intent:** send the pinned read. **Pending entry with no intent** (lost reply): re-send `EnrollJoin` with the entry's scope, which reuses its bearer.
5. Loop while the boundary is automatic (at most 5 requests per run):
   - **Menu (`available`):** choose the project: `--project`, else the only project offering an open role, else stop at `project`. Choose the role: `--role`, else `worker` if offered, else stop at `role`. Then answer the menu with `EnrollJoin(C, {P, R}, menuIntent)`. That answer reuses the menu entry's bearer through `from_intent`, and attach adopts the scoped candidate through its existing pinned-resume path.
   - **`choosing_workspace`:** send one scoped re-send with the current `workspace_ref`. If the state is unchanged, stop at `workspace`.
   - **`awaiting_acknowledgement` with `--digest D`:**
     - if D equals the presented digest, acknowledge (`intent`, `digest`; no nonce). On `ok`, go to step 1 (session).
     - if D differs, refuse with `acknowledgement_required` and show the current instructions. Nothing is sent.
     - **if the server refuses the acknowledgement with its committing `choice_required` (the policy changed after this run's read; F-06):** send one pinned reread and return `acknowledgement_required` with the new instructions and digest. Do not acknowledge again in this run.
6. If `--wait S` is above 0 and the boundary is `approval` or `workspace`: poll the request in R-01 at least 1 s apart until the deadline. Stop at the first change, refusal or `outcome_unknown`.

**Convergence rule (D1, F-04).** Attach and `enroll advance` converge because the first join is always the same unscoped request, prepared under one lock with one reused bearer. Scope is chosen only by answering that one menu intent. Two scoped and unscoped first joins can therefore never mint different secrets. Both processes derive `workspace_ref` the same way from the workspace. A different workspace is the existing `choice_conflict`, not a second intent.

**Late unscoped join (added 2026-12-12, post-plan review round 2, lead ruling 05:38Z).** If attach's unscoped first join reaches the server *after* `enroll advance` has answered the menu, the pending intent is already scoped. The server's `session.join` reuse rule therefore gains one case: an unscoped request whose `bearer_sha256` equals a pending scoped intent's prospective hash returns that intent (`ok`, the pending-join result) instead of superseding it. A request with a different hash keeps the existing path. The fix is in `internal/membership/join.go` (IC-08); the `surfaces.md` sentence and `freeze.md` entry land in IC-01. N4 rows (d2) (same hash: the scoped intent stays current) and (d3) (different hash: unchanged path) own it.

## Result (`--json`: exactly one JSON document on stdout)

| Code | When |
|---|---|
| `ok` | any boundary reached, including `ready` |
| `usage_invalid` | bad `C`, slug or digest form; `--wait` outside 0–30; `--digest` together with `--project` or `--role` |
| `acknowledgement_required` | `--digest` differs from the presented digest, or the server refused the acknowledgement because the policy changed after the read (one pinned reread follows). `data` carries the new boundary, nothing is acknowledged |
| `state_conflict` | `--project`/`--role` differ from the conversation's session or pending scope (local, step 0, with the unscoped rerun command); or the server refuses for a live session in another scope (passed through with its command) |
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

The vectors own the result shape and the usage refusal. The behaviours (auto-worker, explicit lead, bounded wait, exact digest, scope mismatch, ready in three runs, one join per conversation in either order or overlapping, lost-acknowledgement recovery) are owned by the Go acceptance tests in the plan's test budget, not repeated here.


## Correction 2026-12-12 (WP01 implementation finding; orchestrator ruling, reported to the lead)

The frozen envelope (`docs/design/slice-1-contracts/schemas/envelope.schema.json`, the `code: ok` branch) requires `next_step: null` on `ok`, and the same holds for `unchanged`. Wherever this contract puts a command in `next_step.command` on an `ok` or `unchanged` result, that command goes in `data` instead: `data.command` for `launch print`, and `data.next_command` for `enroll advance`. `next_step` stays null on those results. Non-ok results (refusals, `outcome_unknown`, and boundary codes the envelope allows a next step on) keep `next_step.command` as written. The frozen envelope is not amended.
