# Surfaces: Declared waits

All are manager ops. Routes are derived from the op name (`/v1/<noun>/<verb>`). Every write takes an `Idempotency-Key`, and a replay re-runs authority. Refusals use catalogue codes; any new reason is noted below. The frozen contract is recorded on the mission's freeze row **D-W** (the next free D-number at merge).

| Op | Method | Bearer | Authority | Request | Response `data` |
|---|---|---|---|---|---|
| `wait.declare` | POST | session or operator | subject commitment: its owner, the current lead or the operator. Subject request: the delivery's holder or the operator | `{project, subject, awaited{kind, ref}, reason, deadline}` | the wait record |
| `wait.renew` | POST | session or operator | the declarer, the owner or holder, the lead (commitment subject), or the operator. A session needs `renewals < wait_renewals` and a deadline within the cap | `{project, id, deadline}` | the wait record |
| `wait.clear` | POST | session or operator | as for renew. `decision_ref` is operator-only and allowed only on kind `operator` (it marks the wait `met`) | `{project, id, reason?, decision_ref?}` | the wait record |
| `wait.list` | GET | session or operator | any member; the operator for any project | query `project`, `state` (default `open`), `kind` | `{items: [wait…]}` |
| `event.report` | POST | session | any member of the project | `{project, ref}` | `{ref, met: [wait id…]}` |

**Refusals**:
- `not_found`: an unknown or cross-project wait, subject or awaited record.
- `forbidden`: not permitted for this subject.
- `state_conflict`: a wait that is not open, a subject that is not active, or a request that is not held by the declarer.
- `request_invalid`, reason `deadline_too_far`: past the cap, or not after now.
- `limit_reached`, reason `renewal_limit`: a new catalogue reason. Its next step names `wait renew` by the operator.
  *(Superseded 2026-12-21 at tasks: `limit_reached` is not a catalogued code, so the refusal is the existing `forbidden` with `data.reason: renewal_limit`; lean rule, no new code.)*
- ~~`acknowledgement_required`: standing, as for every manager write.~~ Superseded 2026-12-21 (lead ruling 2026-12-21: waits and commitments follow D97/D99): no wait op refuses on a stale project acknowledgement; a successful call by a stale session carries the `acknowledgement_stale` warning. Part 1's commitment ops change the same way in WP06.

**CLI**:
- `agent-bus wait declare --conversation C (--commitment cm-… | --request m-…) --on operator|commitment|obligation|external --ref R --reason T --deadline RFC3339|+DURATION`
- `agent-bus wait renew --conversation C --wait wt-… --deadline …`
- `agent-bus wait clear --conversation C --wait wt-… [--reason T]`. The operator form adds `--decision-ref D`.
- `agent-bus wait list --conversation C [--state open|all] [--kind operator]`
- `agent-bus event report --conversation C --ref R`

Each command has `cli.wait.*.response` and `cli.event.report.response` schemas.

**Read widenings**: `commitment.*` views gain `waits` (`omitempty`). `work.read` items gain `waits` (an array, `omitempty`). The roster candidate gains `waits` (`omitempty`). See data-model.

**Capacity (FR-012)**: `capacity.request` (including replay) and `capacity.read` return `ok` with the `acknowledgement_stale` warning for a stale member. The D97 row is amended to name them. `capacity-proposal` steps 21–22 change accordingly.

**Not exposed**: no MCP tools (R-08). No new alert rule (R-05).
