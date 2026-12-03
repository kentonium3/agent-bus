# Local integration validation

All listed commands exited zero against final source `6dedce93940dfab275e25003e087303b335173c5`.

- `PYTHONDONTWRITEBYTECODE=1 /tmp/queue-workflow-schema-venv/bin/python -B /tmp/public-prose-integration-validate.py`: exact caller transformation, unchanged baseline negative control, manual group choice, issue intake, sole daily catch-up schedule, unchanged permissions/main gate/inputs/takeover/policy, exact frozen source identity and reusable input/output compatibility all passed. The real unchanged `.github/issue-queue.json` passed the final shared `validate_policy`; actual effective caps remain catch-up 2, intake 2, manual group 3.
- `/tmp/queue-actionlint/actionlint .github/workflows/issue-queue.yml`: unfiltered pass; no ignored diagnostics.
- `/tmp/queue-workflow-schema-venv/bin/python /tmp/queue-validate-workflow.py .github/workflows/issue-queue.yml`: complete official workflow JSON schema pass.
- `go run ./cmd/hygiene`: pass.
- `git diff --check`: pass.

The external scratch validator performs configuration acceptance checks; it is not a new repository dependency or substitute for hosted runtime execution. The old-reference baseline is rejected by the exact final-reference assertion. It parses actual production YAML, checks the actual reusable interface and calls the actual shared policy validator. It does not claim to execute GitHub expressions or prove hosted behavior.

## Occurrence classification and scope

| Production occurrence | Category/action | Decision |
|---|---|---|
| Caller `uses` source revision | Exact-path manual review | Replace old source with root's final reviewed SHA; preserve repository/path. |
| Current operations-guide URL revision | Exact-path manual review | Replace with identical final reviewed SHA; preserve repository/path. |
| Historical mission citations | All other categories do not change | Retain the source that actually produced historical evidence. |

After editing, `rg` found zero old-source occurrences in `.github/` and `docs/`; the two production references both identify the final source. Existing historical mission evidence intentionally retains old revisions. There is no source-template or agent command change in this repository; those historical surfaces remain unchanged. The sole additional workflow edits delete weekly `43 5 * * 0` and its schedule-to-group branch; the guide describes manual-only grouping and the three authorized repositories. Labels, taxonomy, priority rubric, policy and other production files are unchanged.

## Supply-chain decision

This updates an existing first-party immutable shared workflow to the exact orchestrator-reviewed consolidated source. The frozen checkout's HEAD matches the supplied SHA; referenced workflow and guide files exist. Its interface is compatible and no public caller permissions are expanded. Shared semantic regression/security reviews and 452 tests are reported in source-handoff.md, distinct from this integration's static proof. No package registry resolution, new package, package install, dependency install script or external executable download occurs; their installation controls are inapplicable. Source review checks provenance and interface/permission preservation before native approval. No contested supply-chain finding was dropped.

## Hosted limitation

The existing explicit timing exception is recorded in workflow-evidence.md. No new-source hosted run is claimed. Root owns disabled publication, provider claim update and actual default-branch canaries before conditional activation. Grouping remains manual, and approval covers only the three user-named repositories.

Additional checks passed: `go run ./cmd/hygiene --range e7355a3..HEAD`; independently restoring each caller old pin, guide old pin, weekly cron or schedule-to-group branch in memory caused the actual final-config validator to reject. No repository edits were required by the negative controls.
