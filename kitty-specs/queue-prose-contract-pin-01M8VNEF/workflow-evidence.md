# Workflow evidence

## Canonical caller correction

The author invoked `spec-kitty spec-commit --mission queue-prose-contract-pin-01M8VNEF --message ...` without positional files. The CLI exited 2 during argument parsing: `Missing argument 'files'.` No commit or workflow transition occurred. The author stopped and reported the exact omission. The orchestrator authorized the documented correction after surfacing it to the user. Fresh help confirms individual file paths are required; the corrected invocation includes those paths. This is caller error, not a claimed upstream tool defect.

## Hosted validation timing

The user previously approved: “Yes, approve the timing exception. Complete review, publish with automation disabled, run the live canaries, then enable agent-bus only if they pass. Keep wider rollout on hold.” The orchestrator confirms that the same main-only collection guard and gated package apply here. Local review may precede publication; no prior hosted run is evidence for the new source. Positive live canaries remain mandatory before conditional activation, which the orchestrator owns.

## Explicit review routing

The initial plain read-only Codex invocation selected its default `gpt-6.1-sol`, below the `gpt-6.2-sol` author's tier. Its advisory verdict is not counted as the mandatory checkpoint. The orchestrator surfaced this routing mismatch and authorized the charter-required explicit `--model gpt-6.2-astra` correction. Both runs prohibit repository edits and use no elevated review profile. The initial advisory noted a policy filename typo; normal planning prose now correctly names `.github/issue-queue.json`. Only the completed correctly routed review may satisfy the checkpoint.

## Source dependency at outline validation

After the qualified GPT-6.2-astra post-plan review approved the plan, the author ran `spec-kitty agent mission finalize-tasks --validate-only --mission queue-prose-contract-pin-01M8VNEF --json`. It exited 1 with `Bulk edit occurrence-map gate blocked finalize-tasks.` The gate error required `occurrence_map.yaml` with target, categories and actions. The plan intentionally waits for the exact final reviewed shared source before recording the replacement. No placeholder map, bulk-edit metadata clearing, task-finalization retry, claim or production edit was performed. The orchestrator confirmed that this is a genuine source dependency and authorized committing normal authored planning evidence while holding implementation.

## Explicit resumed scope

The user resumed the held work and authorized operating agent-bus, kg-automation and rrule-go, with grouping manual and labels preserved. The orchestrator assigned this caller the two source reference updates plus removal of weekly grouping cron/routing and matching guide changes. Public policy, labels, priority rubric, daily catch-up, intake, permissions and gates remain unchanged. This supersedes the earlier hold for those three repositories only. No new production edits are authorized before final-source handoff. The amended plan receives a narrow independent review; previous plan review remains historical evidence of its earlier scope.

## Native review handoff

Canonical for_review succeeded. Its known pre-review shard hook reported `no_coverage`: “no changed files detected for this WP — skipping the gate cheaply”, `block_enabled: false`, `force_bypassed: false`. This advisory is not counted as validation; actual commands and recorded review range are in local-validation.md and wp-review.md. Qualified independent GPT-6.2-astra review approved FR-001, FR-002 and FR-003 without findings.

## Known Go-layout acceptance adaptation

Strict `spec-kitty accept --mission queue-prose-contract-pin-01M8VNEF` exited 1 with only `path_violations`: `Software Dev Kitty expects workspace path: src/ (not found)` and `Software Dev Kitty expects tests path: tests/ (not found)`. All three criteria passed and independent approval was durable. This exactly matches the documented installed-build Go-layout false positive (see spec-kitty/spec-kitty issue 2330) and the orchestrator's preauthorized one-off documented remedy. The author reported the exact result, preserved it, and uses only `--waive-path-conventions --waive-reason` for this config integration. Strict metadata validation remains enabled; no project/mission layout metadata, paths or events are fabricated.
