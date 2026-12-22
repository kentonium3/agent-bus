---
affected_files: []
cycle_number: 1
mission_slug: client-durability-01MADP9R
reproduction_command:
reviewed_at: '2026-12-22T03:13:37Z'
reviewer_agent: codex:gpt-6.2-astra:reviewer-renata
wp_id: WP02
---

# WP02 review, round 1: REJECT

Reviewer: Codex gpt-6.2-astra (high), 2026-12-22. Range d66d33e8..d5863d1b. The orchestrator (Claude Opus 5.6) decided what to fix, under the lean rule.

| Finding | Decision |
|---|---|
| 1. A state folder that doesn't exist yet can pass the first check through a relative path or a link | **Fix**, by resolving the client folder the same way as the output folder. Letter case of a folder that doesn't exist yet: not handled. No file can be overwritten there, and the check before the write still catches it |
| 2. Windows can treat an unreadable folder identity as a different folder | **Not fixed.** `loadFileId` opens the folder with access 0, which doesn't take part in sharing checks, so the described sharing failure shouldn't occur |
| 3. A link can change between the last check and the write | **Not fixed.** It takes a program of the same user that changes the link in that moment. C-006 leaves same-user tampering out |
| 4. On Windows a missing attempts folder counts as a confirmed deletion | **Fix**: the folder must exist |
| 5. The issuance test can hang in the synctest bubble, and can pass on an unrelated failure | **Fix** |
| 6. An existing adoption test creates its folders without Windows owner-only access | **Fix** the fixture |
| 7. Test output can print a value that should stay hidden | **Fix** both places |
| Note: a failed flush hides the bus's refusal in `dropCancelledJoin` | **Not fixed.** It takes a disk error at that moment, the record is kept, and the command can be run again |
| Note: an ancestor folder that can't be inspected causes a refusal | **Accepted limit.** The comment on `checkSecretOutput` says so |
| Note: one recovery row is redundant | **Remove** the "reply lost" row |

---

WP02 still has credential-loss and folder-protection blockers. I reviewed `d66d33e8..5b95dcc2` solo from source. `git diff --check` passed. I did not run tests or reproduce Windows behavior.

### Blockers

1. **BLOCKER · plausible — A missing state folder can pass the first-send check.** When the state folder does not exist yet, `os.SameFile` cannot identify it. The fallback compares an absolute output path with `filepath.Clean(client)`, and the resolved walk drops the missing suffix. A relative state root, an alias of its existing parent, or different casing on a case-insensitive volume can therefore pass. `newReference` then creates the folder and the issuance is sent. The promotion check can catch it, but the bus has already issued a secret and the operator gets `outcome_unknown` instead of the required zero-send refusal. Resolve both paths against their deepest existing ancestors, retain the missing suffixes, and compare them using the filesystem’s case semantics. [secrets.go:138](internal/cli/secrets.go:138) · [attempts.go:423](internal/cli/attempts.go:423)

2. **BLOCKER · plausible — Windows can treat an unavailable file identity as a different directory.** Go’s `os.Stat` can defer fetching the Windows file ID until `os.SameFile`. If that fetch encounters a sharing violation, `SameFile` returns `false`. When the configured root and output use different names for the same directory, the string comparison can also be false. Both preflight and promotion can then authorize replacement inside an existing client folder. Compare identities obtained from open, sharing-compatible directory handles and propagate an identity lookup failure as a refusal. This is separate from R-4’s accepted junction-to-subfolder limit. [secrets.go:128](internal/cli/secrets.go:128) · [Go’s Windows identity comparison](go/src/os/types_windows.go:353)

3. **BLOCKER · rare — The final check and the write can use different directories.** Promotion checks the parent and then passes the original pathname to `WriteAtomicStrict`, which opens the parent again. A folder link retargeted during that interval can direct the replacement into the client folder. The new test changes the link before the final check, so it covers an earlier interval. Bind the final identity check, temporary file, replacement and directory flush to the same open destination directory. This also prevents a successful flush of a different directory after rename. [secrets.go:424](internal/cli/secrets.go:424) · [atomic.go:20](internal/platform/atomic.go:20)

4. **BLOCKER · plausible — A missing attempts folder authorizes credential cleanup on Windows.** `readAttempt` returns `ErrNotExist` for both a missing record and a missing folder. Unix then fails to flush the missing folder and keeps the candidate. The Windows flush always returns `nil`, so an operator install can sweep the only pending bearer while its attempt directory is unavailable. Restoring the directory brings back a record without its bearer. Require the attempts directory to exist before treating absence as confirmed on Windows. Unreadable and corrupt records already stay protected in all three callers. [secrets.go:64](internal/cli/secrets.go:64) · [durable_windows.go:47](internal/cli/durable_windows.go:47)

5. **BLOCKER · likely in a focused Windows run — The issuance wait test can hang.** `Main` calls `signal.NotifyContext`. If this is the process’s first signal registration, Go starts its process-lifetime signal watcher inside the `synctest` bubble. The watcher waits for an external event, so `synctest.Wait` cannot establish that every goroutine is durably blocked. Earlier tests can mask this. Call the parsed invocation with an explicit context inside the bubble, keeping the real issuance path and fake transport. Also require the fake bus to have received the request and the matching pending entry to exist *after* a failed save. Currently `hash == ""` lets an unrelated pre-send failure pass the open-destination row. [durable_windows_test.go:123](internal/cli/durable_windows_test.go:123) · [durable_windows_test.go:139](internal/cli/durable_windows_test.go:139) · [render.go:36](internal/cli/render.go:36)

6. **BLOCKER · likely on Windows — An existing adoption test now provisions an invalid fixture.** `TestAdoptJoinCandidateMatchesExactBinding` creates the state and attempts directories with `os.MkdirAll`. That does not install the protected owner-only Windows DACL. The new `readAttempt` checks those directories before checking whether `older11` exists. It therefore keeps `older11`, failing the final assertion. Create the directories through `l.newReference()` as the new candidate test already does. [secrets_test.go:460](internal/cli/secrets_test.go:460)

7. **BLOCKER · plausible — Test diagnostics can print the value they are supposed to protect.** The Windows proof reader returns raw file contents, and `requireContents` prints them on mismatch. A regression that writes a bearer or its hash into the proof puts it in the test log. The schema test also prints validation errors and response-derived fields before checking redaction. Return a comparison result from the proof reader and report only the failing field or check in both tests. [durable_windows_test.go:183](internal/cli/durable_windows_test.go:183) · [secrets_test.go:159](internal/cli/secrets_test.go:159)

### Notes

- **NOTE · plausible — A no-op cleanup can hide a known bus refusal.** If a cancellation reply names a different intent, `dropCancelledJoin` changes nothing. A failed config flush now makes `finish` return a bare storage error before it handles the bus reply. The record remains, but a replay loses its required attempt reference and command. Preserve the bus refusal when this cleanup found nothing to remove, while continuing to surface failures of actual mutations. This is distinct from WP03’s already-deleted settlement record. [secrets.go:382](internal/cli/secrets.go:382) · [attempts.go:503](internal/cli/attempts.go:503)
- **NOTE · plausible — A valid outside destination can be refused.** On a Windows share that permits traversal to a writable child but denies inspection of an ancestor, resolving or statting every ancestor can return access denied. The previous destination check could succeed there. Keep the refusal when identity cannot be established. Document this FR-010 limitation if the handle-based comparison still needs that ancestor access. [secrets.go:116](internal/cli/secrets.go:116)
- **NOTE · likely — One recovery-test row is redundant.** The successful fake reply followed by refusal at promotion already leaves a retained attempt and exercises replay refusal, unchanged record, zero additional requests and discard. Keep that row and remove the lost-reply variant from this test. The outside-path control is worth keeping even though it passes before the fix. [secrets_test.go:267](internal/cli/secrets_test.go:267)

For records produced by this build, the three proof writers and issued-file writer use strict publication. Issuance drops its pending copy only after that writer succeeds. Registration’s retained renewal has no conversation binding, so join selection skips it. Renewal replay checks the predecessor and membership, and promotion checks the current session again before replacing its bearer. I found no additional credential loss from the unchanged-store flush in promotion, acknowledgement retention, operator installation, adoption, stale-join fallback or child-profile initialization.

The ordinary first-run and replay checks are positioned before dispatch, and replay checks after the discard branch. When containment is recognized, the role, reason, choices and replay command match D115. The Unix red-first commits record failures for the intended behaviors. Windows runtime results remain unverified.

**REJECT**