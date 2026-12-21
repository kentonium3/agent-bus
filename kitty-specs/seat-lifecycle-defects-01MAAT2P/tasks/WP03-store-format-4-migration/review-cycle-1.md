---
affected_files: []
cycle_number: 1
mission_slug: seat-lifecycle-defects-01MAAT2P
reproduction_command:
reviewed_at: '2026-12-21T03:57:32Z'
reviewer_agent: codex:gpt-6.2-astra:reviewer-renata
wp_id: WP03
---

Reviewer: Codex gpt-6.2-astra (high), cross-vendor, 2026-12-20. Round 1 of 2: REJECT. B1 passes.

**REJECT** — WP03 round 1, commit `90bd31d7`.

**B1 passes for well-formed acknowledgement records.** The adjacent, offline 3→4 step preserves the existing 64-character digest, sets project state to `stale`, and removes `notified_digest`. It introduces no marker, new digest form, or dual reader. An unknown state or missing digest yields `record_corrupt` before mutation. A valid `program:project` acknowledgement is skipped byte-for-byte. An already-stale project record ends with the same digest and no notification field, and rerunning migration at format 4 performs no writes. [step4.go:42] · [frozen.go:81] · [step4_test.go:134]

| Rank | Finding | Concrete failure |
|---|---|---|
| **Plausible** | Format-4 validation omits `messaging/capacity`. [frozen.go:23] · [families_test.go:36] · [api.go:82] | A format-3 store can already contain this additive family. With one malformed capacity row, migration commits format 4 and its journal row and reports success. The next live server open returns `record_corrupt`. Validate the frozen capacity shape when the family is present, while continuing to accept its absence. |
| **Likely** | The service smoke fixture packages HEAD as a format-3 release. [service_helpers_test.go:116] · [service_helpers_test.go:228] | HEAD creates a format-4 store. The scoped apply in `TestInstallCompat` then requests target 3 and reaches `downgrade_refused` where CI expects `ok`. Use `storage.CurrentFormat` for HEAD manifests. The unscoped Windows ACL fixtures also mislabel HEAD at [line 142] and [line 356]. [install_compat_test.go:30] · [apply.go:119] |
| **Plausible** | The historical format-2 refusal vector now exercises a format-4 store. [store-reopen.json:465] · [store-reopen.json:551] | Both the source assertion and expected refusal bind to `current_format`. A green run with `FORMAT2_PIN` therefore leaves the expressly frozen “format 2 refuses format 3 without writing” case unproved. [contract-tests.md:612] |
| **Plausible** | The install fake derives the simulated binary’s capability from the store it encounters. [apply_test.go:59] | A fake representing a format-3 release reports `unchanged` on a format-4 store and can validate it using `max(3, format)`. A real format-3 binary refuses that store. Bind the fake to the fixture release’s declared format. |
| **Rare** | The step trusts the value’s `scope` even when it disagrees with the persisted key. [step4.go:47] · [standing.go:32] | A shape-valid value with `scope: "project"` under `(session, "program:project")` gets rewritten at the program key. The normal writer keeps these equal. For a corrupt source, the step should refuse the mismatch before writing. |

**The 2→4 invocation is not atomic.** The frozen contract commits each adjacent step separately. If 2→3 commits and 3→4 refuses, the store remains at format 3 with the 2→3 journal row. The initial snapshot is the rollback path. Validating the intermediate target is correct and preserves the successful outcome for valid format-2 stores. It catches the half-scoped approval before the first commit. One **plausible** limit is that `ValidateMigrationTarget(format3)` checks product families only. A malformed `storage/retry_keys` row can still pass that check and cause the final step to refuse at format 3. That outcome follows the per-step contract and matters for any claim that *all* corrupt format-2 inputs retain their original bytes. [step3.go:37] · [families.go:98] · [migrate.go:121] · [surfaces.md:2262]

The `identity_epoch` change correctly carries the format-3 requirement forward. The hosted harness also models the supported operator path: it stops the genuine format-3 base, runs the candidate’s offline migration once, and directly reopens on subsequent starts. Direct startup against an unmigrated format-3 store still returns `migration_required`. The sampled slice-5 chain retains its historical 2→3 step, and the sampled future-format cases correctly moved to 5. [families.go:52] · [hosted.go:126] · [store.go:130]

The cutover test compares outstanding delivery, obligation, and program acknowledgement bytes, restores and strictly reopens a format-4 snapshot, then restores the pre-cutover snapshot with the frozen format-3 reader. The supplied positive vector stops at roster step 13, so that run provides no passing evidence for the later inspect and acknowledge steps. This was a read-only review. I did not run `go test`. [step4_test.go:106] · [step4_test.go:142] · [recorded vector results]

Orchestrator disposition: fix the e2e HEAD format labels (service helpers and the Windows ACL fixtures), messaging/capacity validation at format 4 when present, the store-reopen historical format-2 refusal vector (bind to format 3, not current_format), and the install fake bound to the release's declared format. Not fixed: the rare scope/key mismatch, and retry_keys not validated at the intermediate step (per-step contract; snapshot is the rollback path).
