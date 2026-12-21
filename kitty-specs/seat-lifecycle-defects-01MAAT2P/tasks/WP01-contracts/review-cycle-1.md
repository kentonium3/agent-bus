---
affected_files: []
cycle_number: 1
mission_slug: seat-lifecycle-defects-01MAAT2P
reproduction_command:
reviewed_at: '2026-12-21T01:04:33Z'
reviewer_agent: codex:gpt-6.2-astra:reviewer-renata
wp_id: WP01
---

Reviewer: Codex gpt-6.2-astra (high), cross-vendor, 2026-12-20. Verdict: REJECT, round 1 of 2.

**REJECT** — WP01, round 1, commit `3f6a82e6`. Several vectors would still fail after the owning WPs implement the agreed behavior.

| Rank | Location | Finding |
|---|---|---|
| Likely | `vectors/governance-republish.json:3557`, `vectors/join-workspace.json:2727` | Both vectors rejoin successfully with `worker.session_bearer3`, then use the replaced `worker.session_bearer` for an inspect or status read expecting HTTP 200. Correct bearer rotation makes both reads return `unauthenticated`. Use the replacement bearer for the assertions. |
| Likely | `vectors/work-defer.json:1546`, `vectors/governance-republish.json:653` | The defer repeats the actor, body and key that succeeded at line 657. It must return the saved `pending` result with `replayed: true`, even after cancellation. D96 incorrectly freezes HTTP 409. The send vector has the converse gap: its successful replay occurs **after** acknowledgement, leaving the stale-caller replay gate untested. Move that replay before acknowledgement. |
| Likely | `vectors/program-messaging.json:14354` | `msg-program-notice-project-stale` changes the lead’s project instructions and then its program directives. Its inbox read filters only by `instruction_changed` and expects exactly one item. Correct delivery produces two. Assert both notices, or read past the project notice before checking the program notice. |
| Likely | `surfaces.md:2017`, `surfaces.md:2077` | The attach instructions still tell a fresh continuity rejoin to exit 2 after an instruction change and to request a fresh confirmation nonce. Following them would recreate both the interrupted session and the repeated prompt. Align these passages with D96/D101 and distinguish any retained startup receipt. |
| Likely | `freeze.md:342`, `contract-tests.md:624` | D95 describes the format-4 migration, but WP01 supplies no K-2 migration vector. WP03 explicitly requires executing WP01’s sequence at `WP03-store-format-4-migration.md:197`. A migration that loses a pending delivery or fails strict reopen has no new contract vector to catch it. Add the lifecycle/cutover and corrupt-record expectations now, with execution owned by WP03. |
| Likely | `vectors/governance-republish.json:3095`, `:3546`, `:3605` | The timer-only vector binds the second approval digest without comparing it to the first. Its instruction-change half ignores the changed worker digest and ends without reading the inbox. Pin the approval-digest change, the worker-digest change and exactly one `instruction_changed` delivery. |
| Likely | `vectors/governance-republish.json:12529`, `:12578` | `gov-notice-expiry-identical` explicitly asserts that exception expiry changed the worker’s effective digest, yet requires `warnings: []` on its inspect and inbox reads before re-acknowledgement. A correct AD-6 implementation will fail both reads. Update the expectations and map the vector to WP06. |
| Likely | `schemas/http/session.refresh.response.schema.json:56`, `schemas/http/session.join.response.schema.json:94` | The HTTP and CLI schemas accept a successful heartbeat or resumed session without `expiry`. That response can leave the client using obsolete timers. Require `expiry` on refresh success and on a join returning a resumed session. |
| Likely | `schemas/http/session.status.response.schema.json:74`, `freeze.md:345` | The status schema describes an empty stale-scope array for a current session, and WP06 explicitly calls for one. D98 and the vectors require omission. WP06 following its prompt will fail the current-session control. Align the HTTP, CLI and MCP descriptions, freeze row and vector on one wire result. |
| Likely | `vectors/program-messaging.json:14007`, `docs/design/contract-standard.md:80` | A stale history reader gets “before this write” and no party in the message. K-5 requires the session, role and scope in both the message and `data.stale`, while the contract standard requires fixed catalogue text. This needs a lead ruling. If the party belongs only in `data.stale`, amend K-5 and use fixed text that applies to history too. |
| Likely | `contract-tests.md:448`, `:451–453`, `:479` | Four program vectors marked red until WP05 also require WP06’s read warning. `gov-republish` additionally expects that warning through the CLI, whose acceptance belongs to WP08. Record these dependencies so correct WP05 and WP06 implementations are judged against the right expectations. |
| Plausible | `vectors/program-messaging.json:13364`, `schemas/cli/launch.print.response.schema.json:198` | Two small contract gaps remain. The stale-recipient case reads the inbox and acknowledges a delivery but never calls `message.delivery`, so its old 404 could survive. Separately, `workspace_missing` accepts `data: null` although its recovery text sends the operator to `data.path`. One lookup and a required `path` cover these cases. |

**B1’s digest shape is sound.** The format-3 source, documented acknowledgement schema and runtime shape require a 64-character lowercase hexadecimal `digest` and allow `notified_digest` to be absent. D95 retains the existing digest, sets `state` to `stale` and removes the optional member. I found no new digest value form. I independently reproduced the unchanged project approval pin with `expiry` included and all three role pins with `expiry` excluded. The prose also excludes `expiry` from the effective acknowledgement digest.

The D94–D102 row hashes match their pins. The frozen-field exception is scoped to named steps, the catalogue count moves by the two new refusal codes, and the measured contract size is 1,374 lines, exactly four above the previous cap. I reviewed read-only and did not run `go test`.

Orchestrator ruling on the K-5 item: the record settles it. contract-standard.md:80 requires fixed catalogue text (the AD-6 precedent), so K-5 is amended: the stale party goes only in data.stale, and the catalogue message is fixed text that also covers history.
