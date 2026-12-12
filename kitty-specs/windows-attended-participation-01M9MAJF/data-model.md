# Data model: Windows attended participation and enroll advance

This mission adds no store records, no local files and no formats. It adds two commands that read and advance existing state through existing owners (C-003, charter P3).

## Entities

| Entity | Owner (sole writer) | Where it lives | Used by this mission |
|---|---|---|---|
| Conversation reference `C` | Minted by `contract.NewConversationRef` (UUID v4). Written once into the wake file by install's wake publisher | the wake file's `args[2]` | `launch print` mints it (absent file) or reads it. `enroll advance` takes it as `--conversation` |
| Wake configuration (= per-conversation MCP configuration) | `internal/install` wake publisher (`prepareWake` and `publish`), shared by `install configure --wake-config` and `launch print` | an operator-chosen path, owner-only, `local.wake-config` shape | written fresh or read. A permissive file or reparse point is refused with `unsafe_location` (`role` `wake_config`) |
| Pending-join entry (enrollment progress) | CLI bearer store (`writeRun.prepareSecret` under the store lock) | `bearers.json` `pending[]`, `kind` `session` | `enroll advance` and attach write it only through `Client.EnrollJoin` (first join, menu answer, scoped re-send) |
| Join intent | Server, `internal/membership` | bus store | read through the pinned join (`AttachPollRequest`) and advanced only by `session.join` and `governance.acknowledge` |
| Session entry | CLI bearer store (minted on a verified `joined` or acknowledgement result) | `bearers.json` `sessions[]` | `enroll advance` reads it. Once it exists, `enroll advance` sends no join, and attach owns every rejoin |
| Channel nonce | Attach process memory plus the candidate file | `$XDG_STATE_HOME/agent-bus/channel/<C>.nonce` (equivalent client state directory on Windows) | unchanged. `enroll advance` never reads or prints it |

## Boundary mapping (`enroll advance`)

`enroll advance` derives one boundary from local state plus the current intent. The boundary is a view, not stored state.

| Local state for `C` | Intent state (pinned read) | Boundary | Who acts next | Automatic step inside the same run |
|---|---|---|---|---|
| no session, no pending | none | — | — | if a retained `governance.acknowledge` attempt for `C` exists, replay it first (F-01). Otherwise the unscoped first join `EnrollJoin(C, nil, "")`, the same request attach sends. Scope flags apply only as the menu answer (F-04, revised 2026-12-12) |
| pending | `available` (menu) | `project` if more than one project offers an open role and `--project` is absent; `role` if worker is not open, or `--role` is needed | agent | with one project (or `--project`) and worker open (or `--role`): `EnrollJoin(C, {P, R}, menuIntent)`. Lead only on an explicit `--role lead` |
| pending | `choosing_workspace` | `workspace` (operator maps the clone) | operator | re-send the scoped join with the current `workspace_ref`, once per run or poll |
| pending | `awaiting_approval` | `approval` | operator | none (never approves) |
| pending | `awaiting_acknowledgement` | `acknowledgement` (instructions quoted, digest shown) | agent | with `--digest D`: acknowledge only when D equals the digest just read. Otherwise refuse with `acknowledgement_required` and show the current instructions |
| pending | `cancelled` or expired | `restart` | agent | none. Next step: rerun `enroll advance` (a fresh join) |
| session | — | `channel` until `wake status` shows readiness `ready` for this session, then `ready` | agent (confirmation command from the channel prompt) | none: no join write once a session exists. A `--project`/`--role` that differs from the session scope refuses with `state_conflict` (I-8) |

**Invariants**
- I-1 **One join per conversation.** Every join write for `C` goes through `Client.EnrollJoin` → `prepareSecret`, which reuses the prospective bearer for the same conversation and scope, or the same `from_intent`. The server returns the existing intent for a matching bearer hash and refuses a different one (FR-008, FR-010). *Revised 2026-12-12 (F-04):* the first join is always unscoped, from both attach and `enroll advance`, so overlapping first joins share one bearer. Scope is set only by answering that menu intent with `from_intent`. The end state is one pending intent, then one membership, on one bearer hash.
- I-2 **No rejoin by enrollment.** With a session entry present, `enroll advance` sends no `session.join` (FR-010; attach owns rejoin).
- I-3 **Lead by explicit choice.** The automatic role choice is `worker` only. No other role is auto-selected (FR-009, FR-011).
- I-4 **No self-approval.** `enroll advance` never sends `project.configure`, `session.cancel` or an acknowledgement without `--digest` (FR-011).
- I-5 **Exact digest.** The acknowledgement sends the digest of the policy read in the same run. A difference refuses and shows the new instructions (FR-012).
- I-6 **Bounded wait.** `--wait` is 0–30 s. Polls are spaced at least 1 s apart and stop at the first changed boundary, refusal or uncertain result (FR-013).
- I-7 **No secrets out.** Neither command prints a bearer, prospective secret, registration secret, launch proof or channel nonce (FR-005).
- I-8 **Requested scope is honoured or refused** (added 2026-12-12, F-05). An explicit `--project`/`--role` that differs from the conversation's session scope or scoped pending entry refuses with `state_conflict`, and nothing is sent. It is never reported as success for the other scope.
- I-9 **Committed acknowledgements are recovered, not repeated** (added 2026-12-12, F-01). With no session entry, a retained unsettled `governance.acknowledge` attempt for `C` is replayed before any other join or acknowledgement write.

## State transitions owned elsewhere (unchanged)

Intent states and transitions: `docs/design/state-machines.md` and `internal/membership/intents.go`. Session lease, readiness and wake semantics: slice-1 and slice-4a contracts. This mission adds no state and no transition.
