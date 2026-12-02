# Workflow Verification and Approved Timing Exception

## User authorization

The user explicitly approved:

> Yes, approve the timing exception. Complete review, publish with automation disabled, run the live canaries, then enable agent-bus only if they pass. Keep wider rollout on hold.

This exception is limited to the implementation skill's real-runner-before-review
timing. The shared collector requires the actual default branch, and the caller
and federation rule require main. A genuine positive feature-branch run would
therefore require weakening those guards or publishing first. Neither is used as
a workaround. An all-skipped or deliberately failing feature-branch run is not
recorded as successful execution.

## Required order

1. Integrate the final independently reviewed shared source and complete local
   integration checks, native independent review and the full local mission arc.
2. Parent publishes through reviewed PRs with repository automatic enrollment
   still false and CI green.
3. Parent confirms the exact shared-workflow federation pin and performs actual
   hosted classification, guarded-apply success/refusal, duplicate linking,
   symptom grouping, independent readback and unchanged-replay canaries.
4. Only if those live gates pass, enable agent-bus and verify automatic intake
   and schedule configuration. Keep wider rollout on hold.

## Current evidence boundary

No positive hosted run of this new caller is claimed by this artifact. Local
parser/schema/policy checks and advisory reviews are documented separately.
The final reviewed shared source 8d9f00ef865ccd1f6999f29ed603415520450412 is
integrated in the caller and guide. Actual local policy, input/output compatibility,
full workflow schema and hygiene checks pass. This does not attest to remote
publication, current provider pin or successful hosted execution.

Parent owns remote workflow run IDs, actual canary outcomes and enrollment
activation. The local mission never fabricates a hosted pass or sets enrollment.
