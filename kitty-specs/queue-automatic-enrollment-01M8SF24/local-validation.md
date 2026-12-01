# Local Implementation Evidence

Production implementation commit: 49a4cbc1fd1d011d888a4db00aa44ac3cee4ae2c.
Changed only policy JSON, queue caller YAML and triage guide. Final reviewed
shared source `8d9f00ef865ccd1f6999f29ed603415520450412` is now integrated in
both the caller and shared-guide URL. The earlier old-source integration hold is
resolved locally; remote publication and hosted verification remain parent-owned.

## Checks completed

- Actual Actionlint 1.7.12 against the public caller: exit 0, no exclusions.
- Independent current SchemaStore workflow schema validation: public caller
  passes. The same caller with an invalid permission key is rejected.
- Manual-input schema: empty defaults, single catch-up issue and three-member
  explicit grouping selection pass. Singular-plus-plural selection, malformed
  digest and string false in the boolean field are rejected.
- Canonical shared WP01 validate_policy accepts the actual public policy.
  Effective event/catch-up/group target caps are 2/2/3. Missing Research and
  unconfigured Task definition keys are rejected. Import was read-only and did
  not alter the shared checkout. This is compatibility with frozen WP01, not
  attestation of a final published whole-runtime source revision.
- Actual policy has exactly six definition keys matching configured types;
  max_targets 3, max_calls 4 and max_input_chars 150000.
- Workflow-native trigger/default/privilege fields conform to the declared
  contract. Exact routing expressions still require independent judgment review
  and real hosted canaries; no bespoke second interpreter was added.
- Worktree hygiene, commit-range hygiene and diff whitespace: exit 0.
- Existing CI files and product code are unchanged.

No model inference, issue mutation, remote push/PR or enrollment activation was
performed by this local mission. Parent verified the enrollment variable false.

## Advisory review correction

Round-one advisory Astra review found that the guide/data model incorrectly said
the enrollment value must have exact lowercase spelling. The actual GitHub
comparison is case-insensitive. Root selected documentation/contract correction,
preserving the standard direct gate and avoiding a custom parser or new job.
The guide, plan, data model, route contract and WP guidance now state that
true/TRUE/True enable and false/FALSE/absent/empty/yes/1 do not. The expected routing
matrix is grounded in the official expression documentation; no custom local
interpreter or hosted execution of every value is claimed. Workflow and policy
code are unchanged. Root's lowercase false value remains off until deliberate
activation after the hosted gates.

Only enrollment-case wording changed. Exact configured-type keys, immutable
source pins, repository identity and native digest format retain their separate
contracts. This is a scoped semantic correction, not a broad string replacement.

The parent supplied the round-two advisory Astra result: approved at f89e2e4
with the wording finding resolved and no further local caller/policy/guide
findings. This was advisory review, not a native workflow approval.

## Tool and workflow evidence

The minimal concurrency probe fails unfiltered Actionlint on supported queue:max,
as documented upstream. Parent provisions full schema plus strict queue/cancel
validation and permits only the exact known diagnostic exclusion for shared
source. The public caller has no concurrency key and needs no such exclusion.

The initial normal-sandbox implement command claimed the package then failed
writing the normal profile cache. Parent captured the exact failure and verified
the installed source's documented resume path. The same canonical command under
normal required permissions succeeded; its only new status change was a PID
annotation, not a duplicate lane transition. Full authoritative prompt was read.
No lifecycle metadata was fabricated or repaired manually.

## Explicit holds

The fresh implementation skill requires a successful real-runner exercise before
native for_review. Main-only collection and the exact federation rule prevent a
genuine positive feature-branch execution. After concrete code and offline
evidence were presented, the user explicitly approved the narrow timing exception:
complete review, publish with automatic execution disabled, run live canaries,
and enable agent-bus only if those canaries pass. Wider rollout remains on hold.
See workflow-evidence.md. This changes only the order of hosted execution and
formal review; it records no successful hosted run and waives no live gate.

The final source integration is complete: actual public and shared workflows pass
the full current workflow schema; unfiltered public Actionlint passes; the final
shared validate_policy accepts the public JSON and yields event/catch-up/group
caps 2/2/3. All forwarded keys exist in that source's workflow_call contract;
issues and expected_actions_digest are strings and actions_digest is exposed.
The shared workflow retains the sole repository-ID concurrency group with
queue max and cancel-in-progress false. Both full source references match.
Worktree hygiene and whitespace checks pass.

Native independent integration review, four criterion verdicts, acceptance,
normal consolidation as mission 11 and the mandatory complete-diff Codex review
are complete. The detailed closeout is mission-review-notes.md. Acceptance used
only the documented one-run Go-layout workaround for known issue 2330; strict
metadata checks stayed enabled and generic src/tests presence was not claimed.
Remote CI and hosted classification/digest/duplicate/group checks remain
parent-owned. Automatic activation and broader rollout are not claimed.
