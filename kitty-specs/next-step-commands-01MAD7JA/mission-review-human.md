# Mission review (2026-12-21)

Branch `feat/next-step-commands`, consolidated at `607f4f8f`, with `main` (`525ddbf5`) merged in and one follow-up commit, `698e814f`.

| Role | Model |
| --- | --- |
| Implementation, WP01 to WP06 and the follow-up commit | Claude Fable 5.2 |
| Orchestration, spec, plan and the WP03/WP05 merge resolution | Claude Opus 5.6 |
| Post-plan review | Codex gpt-6.2-astra, xhigh, read-only |
| Work package, merge, complete-diff and follow-up reviews | Codex gpt-6.2-astra, high, read-only |

**Verdict: approve.** FR-001 to FR-014 are met. NFR-001 to NFR-003 and SC-001 to SC-004 have no matrix rows, because the tool scaffolds only FR rows (open-kitty/spec-kitty#7958). The complete-diff review traced the NFRs in the source; the grammar and builder tests cover the SCs.

## Complete-diff review: findings and disposition

1. **Not fixed here.** Enrolment deletes an attempt whose replay is busy or interrupted. This is agent-bus#270. It predates this mission and is fixed separately after agent-bus#258 merges (lead ruling, 2026-12-21).
2. **Fixed.** An acknowledgement left by an older client could still be taken for a first join's and deleted. The candidate's own join journal now marks it as an earlier session's.
3. **Fixed.** The `hosted pair` usage hint combined two independent options, so following it to set a model would also re-pair and replace the stored credential. It now points to `agent-bus hosted pair --help`.
4. **Fixed.** A `gone` session is no longer filled in as the assignee.
5. **Fixed.** The grammar check exempts a bare `session join` only under `session_expired`, which seat-lifecycle-resume changes.
6. **Fixed.** Two CLI stderr hints now give the full command.
7. **Fixed.** The wake contract and the target design describe the hint and the finish command correctly.

One suggestion was declined: removing the unused `discard` branch of `withAttempt`. C-002 keeps that helper as it is for seat-lifecycle-resume.

The follow-up review closed findings 2 to 7 and found no new blocker.

## Checks on `698e814f`

`gofmt`, `go vet`, `go test ./...` (39 packages) and both contract validators pass. The vector gates pass: slice 1, 371 passed; slice 4a, 34 passed; no failures or gaps. Not run locally: Windows and macOS, and the four slice-1 vectors marked `ci: false`.

## Corrections to the acceptance matrix

These stand beside the matrix and don't rewrite it. The matrix was recorded before the complete-diff review.

- **FR-004** passed while a `gone` session could still be filled in as the assignee. It holds from `698e814f`.
- **FR-010** passed while its `session join` exemption was too wide. It holds from `698e814f`.
- **FR-013** passed with the older-client gap in finding 2. It holds from `698e814f`, apart from the limits below.

## Known limits

- If an older client's stale-join fallback was definitely refused, no local mark of the earlier session remains. A later lost acknowledgement then still looks like a first join's, and a refused replay deletes it. This needs several rare failures around an upgrade.
- A crash between saving a new session and removing its join journal leaves a later lost acknowledgement for the operator. Nothing is lost.
- A conversation reference that starts with `--` is read as an option in `--conversation <C>`. `--conversation=<C>` works.
- The program-scope instruction notice still carries a finished acknowledge command. It was left as it is by lead ruling.
