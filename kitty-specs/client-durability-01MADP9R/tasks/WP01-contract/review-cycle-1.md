---
affected_files: []
cycle_number: 1
mission_slug: client-durability-01MADP9R
reproduction_command:
reviewed_at: '2026-12-22T02:29:34Z'
reviewer_agent: codex:gpt-6.2-astra:reviewer-renata
wp_id: WP01
---

# WP01 review, round 1: REJECT

Reviewer: Codex gpt-6.2-astra (high), 2026-12-22. Range 96d9d4d3..8b1b31c3. The orchestrator checked the findings and asks for all seven to be fixed. They are wording only.

WP01 has contract wording blockers in recovery, settlement, and the `--secret-out` refusal. The schema and frozen fixtures pass the read-only comparison.

| Severity | File and line | Why it matters | Smallest fix |
|---|---|---|---|
| **BLOCKER · plausible** | [surfaces.md:2027](docs/design/slice-1-contracts/surfaces.md:2027) | “A later save drops the pending entry” omits the condition that makes this safe. If deletion was visible but unconfirmed, the record can reappear after power loss. A waiting join can also still need its pending credential after its record is settled. | Say that a later sweep drops an entry due for cleanup only after confirming the record’s deletion. Preserve entries needed by a waiting join. |
| **BLOCKER · plausible** | [state-machines.md:301](docs/design/state-machines.md:301) | “While the record exists” promises that replay returns the committed result. The new row four lines above says a durable `discarded` record can still exist and must never be sent. An operator recovering after an interrupted discard gets cleanup and an unknown-reference response. | Qualify the reconciliation sentence with “while an unresolved, non-discarded record exists.” Use the same qualification for offering a replay in [surfaces.md:2024](docs/design/slice-1-contracts/surfaces.md:2024). |
| **BLOCKER · plausible** | [surfaces.md:2133](docs/design/slice-1-contracts/surfaces.md:2133) | “Nothing is sent” and “no attempt is recorded” are true for a first-run refusal **before sending**. AD-6 also checks immediately before writing the secret file. If the folder link changes between checks, the bus may already have accepted the issuance and the attempt already exists. Treating that as a fresh refusal could lead the operator to issue a second credential. | Scope those guarantees to the pre-send check. State that promotion checks the destination again before writing and keeps the issuance recoverable if that check fails. |
| **BLOCKER · plausible** | [surfaces.md:1953](docs/design/slice-1-contracts/surfaces.md:1953) | The unconditional same-scope reuse rule conflicts with AD-10. After recovered-join cleanup fails, a pending entry can hold the credential already installed for the conversation. Reusing it causes the bus to refuse the next join. | Add the AD-10 exception to the reuse sentence. Skip a pending candidate whose credential is already installed for that conversation. |
| **BLOCKER · plausible** | [surfaces.md:1093](docs/design/slice-1-contracts/surfaces.md:1093) | The first sentence directs the client to proceed with the triggering command. The next sentence directs a triggering join to return the older receipt. Following both literally can send the refused join again. The passage also omits the operator’s recovery command when its record could not be marked. | Limit “proceed with the triggering command” to non-join commands. For a triggering join, return the older receipt unchanged and print `--attempt <ref> --discard` on stderr if marking failed, as AD-10 specifies. |
| **NOTE · plausible** | [surfaces.md:2130](docs/design/slice-1-contracts/surfaces.md:2130) | The replay choice says to discard and issue again, but its description omits where the new file should go. An operator can repeat the same refusal. | Include “to a file outside the client’s config and state folders” in the recovery choice, as in AD-7. |
| **NOTE · rare** | [surfaces.md:2127](docs/design/slice-1-contracts/surfaces.md:2127) | “With links and letter case resolved” reads as a complete guarantee. The design explicitly accepts gaps for a Windows junction or Linux bind mount targeting a protected **subfolder**. It also refuses a path starting inside a protected folder even when a link leads outside. | Describe the check on both the supplied and resolved paths, with one sentence for the two accepted limits. |

The discard sequence, waiting-join exception, credential-loss warning, final-confirmation `ok`, and `recorded`/`sent` discard transitions match the design. The refusal data fits the closed `identity.issue` schema. Each choice requires a positive `number`, a `label`, a `command` that may be null, and an `approver` that may be `operator`. Omitting `path` above 4096 characters is valid.

I verified that `client_directory` is the only common-schema change and the only change in all 22 affected tool output bundles. D115 has the requested date and issue references, and its pin matches the row. It is the sole freeze-row addition. Its settlement summary should carry the corrected replay qualification. I did not run the Go suites or change any files.

> **Lean delivery (Kent, 2026-12-05).** Working code first; real use shows which edge cases matter. Reviews look for real design misses, not licence to engineer for rare or theoretical cases.
> 1. Triage every finding as likely, plausible or rare. Fix likely ones, and any that could lose or corrupt data, leak a secret or weaken security. Fold plausible ones only when cheap (wording or one test). Rare ones get one line in known limitations or one follow-up issue: no defence, no test.
> 2. Every test names the risk it guards. One owning test per behaviour, at one layer. Don't duplicate what upstream or project CI already covers.
> 3. Budget tests up front: the plan states the test layers and must-cover security cases before work starts.
> 4. Caps: two review rounds per checkpoint (one for test-only or tooling fixes); after the cap the lead decides fix, accept with a note, or park. Harden test tools only when they actually gave a wrong result.
> 5. Quote this rule verbatim in every reviewer and test-author prompt. Paraphrase is where drift starts.
> 6. Lean audit at each mission or slice end: cut untested or non-normal-use machinery, and record any overrun with its reason.
> Project charters may tighten or relax this; say so explicitly.

REJECT