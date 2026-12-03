# Implementation Plan: Windows pinned file identity for swap detection

**Branch**: `kitty/mission-windows-pinned-identity-01M8YJH2` | **Date**: 2026-12-03 | **Spec**: [Windows pinned file identity](spec.md)  
**Input**: [Mission specification and amendments](spec.md), the #125 21-site audit, and the lead rulings.

## Summary

Refuse a Windows file or directory when the later open or re-check sees a different identity from the initial observation. Use one no-follow metadata handle to capture the initial identity and metadata, close it before returning, and feed the captured identity to the existing verifiers. Carry the install-root identity through the repair evidence decision and tree walk, and the existing final release identity from staging’s first observation into verification. The guarantee covers the two observed endpoints. [Research decisions](research.md)

## Technical Context

**Language/Version**: Go 1.27.4  
**Primary Dependencies**: `golang.org/x/sys/windows` from the existing `golang.org/x/sys v0.29.0` module, plus the Go standard library `os` and `io/fs` packages.  
**Storage**: Local files and directories for install evidence, releases, registration, and hosted-feature records and locks. Existing formats apply.  
**Testing**: `go test` and `go vet` on Windows, Linux and macOS, Windows CI for behavioral red-then-green proof, and existing slice vector and build gates.  
**Target Platform**: Windows/Linux/macOS. The lazy filesystem identity defect is Windows-specific.  
**Project Type**: Single Go module and `agent-bus` binary with CLI and controller entry points backed by internal packages.  
**Performance Goals**: One short-lived metadata open and one handle stat per Windows capture. Unix uses one `os.Lstat` per capture, with existing rooted paths retaining their current I/O.  
**Constraints**: Existing refusal codes, frozen contracts and formats, supported Unix paths, package line ceilings, and the lead-approved nil hook with no build tag.  
**Scale/Scope**: Three affected packages and 11 caller/branch swap/control pairs in SC-001.

## Charter Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

| Charter requirement | Planning and design check |
|---|---|
| P1, mechanical checks, and the Spec Kitty boundary | Identity comparison stays deterministic in the bus. Test execution, source audit and line counting are mechanical (0 model tokens for the command itself). Engineers and reviewers interpret the CI evidence and judge security coverage. Spec Kitty owns mission state. |
| P2, P6, P9 and the contract standard | Existing envelopes, health values, refusals and registration exclusions describe the outcome. Regression tests exercise the existing entry points. Frozen interfaces, schemas and slice vectors continue to gate the final head. |
| P3–P5, P7, P14 and P15 | The present state owners, transitions, retry behavior, observability and on-disk formats continue to apply. Each DACL write stays on the existing verified handle. There is no data migration or cutover. |
| P8, P10–P13 and P16 | One platform capture uses the existing Windows dependency and metadata access. Existing rooted and handle callers keep their anchors. Retire the 4c helper and use the package-private test seam approved by the lead. |
| Review and lean rules | Follow C-004. Codex implements, Claude Sonnet judges each WP, and each brief names **swap/TOCTOU detection on Windows**. The independent design checkpoint is before task decomposition. Stop at two rounds per checkpoint and route unresolved blockers to the lead. |
| Public-repo hygiene | Keep new fixture names and review evidence generic. Run the existing hygiene check before publishing implementation evidence. |

The design fits the charter at planning and design re-check. Implementation acceptance depends on the measured ceilings and CI evidence below.

## Project Structure

### Documentation (this mission)

```text
kitty-specs/windows-pinned-identity-01M8YJH2/
├── spec.md
├── plan.md
├── research.md
├── data-model.md
└── quickstart.md
```

### Source Code (repository root)

```text
internal/
├── platform/     # owner_windows.go, owner_unix.go and capture tests
├── install/      # repair.go, stage.go, hosted_feature.go and caller tests
├── service/      # record.go and registration tests
└── buildgate/    # existing gates_test.go
.github/workflows/ci.yml  # existing three-OS CI
```

**Structure Decision**: Put the shared observation in `internal/platform` and keep caller policy and test hooks in `internal/install` and `internal/service`. Use the existing CI and package gates.

## Complexity Tracking

Counts follow `countLines` in [the executable size gate](../../internal/buildgate/gates_test.go). Count production Go across all OSes, exclude `_test.go` and the gate’s skipped directories, and count a nonempty final line without a newline. Estimates are net production lines, before any additional savings.

| Package | Current lines | Gate | Current headroom | Estimated net addition | Estimated total | Projected headroom | Lead size ruling |
|---|---:|---:|---:|---:|---:|---:|---|
| `internal/platform` | 1,868 | 1,870 | 2 | +26–38 | 1,894–1,906 | −36 to −24 | Required unless measured savings bring it within the gate |
| `internal/install` | 8,007 | 8,240 | 233 | +100–165 | 8,107–8,172 | 68–133 | None projected |
| `internal/service` | 2,082 | 2,140 | 58 | +12–24 | 2,094–2,106 | 34–46 | None projected |

The platform capture alone adds an estimated 12–15 lines and needs 10–13 lines of savings. Allow another 14–23 lines for the metadata verifier and platform wiring. Install includes 25–40 lines for the original caller changes net of retiring `lstatPinned`, plus 75–125 lines for the rooted walk and journal checks, staging result propagation and the managed-file branch. Service covers reporting and error propagation at both opens and the second hook site. Measure after implementation and obtain a lead ruling for every package still projected or measured over its checked-in gate before increasing a limit. NFR-003 and the executable gate both use 8,240 for install.

## Implementation Concern Map

### IC-01 — Platform capture

- **Purpose**: Return an eager `os.FileInfo` from a coherent no-follow observation.
- **Relevant requirements**: FR-001, C-001, C-003, NFR-003.
- **Affected surfaces**: `internal/platform/owner_windows.go`, `owner_unix.go`, package tests.
- **Sequencing/depends-on**: None. The caller tests can land with hooks and legacy captures while this concern is in progress.
- **Design**: On Windows, reuse `openWindowsObject` with metadata access (`FILE_READ_ATTRIBUTES`), `OPEN_EXISTING`, `FILE_FLAG_OPEN_REPARSE_POINT`, and `FILE_FLAG_BACKUP_SEMANTICS`. Use `shareReplace` (`FILE_SHARE_READ | FILE_SHARE_WRITE | FILE_SHARE_DELETE`). Take type, attributes and identity from `f.Stat()` on that handle and close it on every path before returning. Unix delegates to `os.Lstat`.
- **Risks and verification**: Require a disk-file handle and one handle-derived stat. Windows tests cover a regular file, directory, junction refusal by the regular-file/directory verifier, a compatible live handle, subsequent opens and rename. A junction observation identifies the junction itself so the existing install-pointer repair can still verify its supported junction explicitly. Independently assert that the target has a different identity. Include a plain `os.Lstat` control for lazy ID resolution and verify the line gate.

### IC-02 — Install repair, evidence and root identity

- **Requirements and dependencies** — FR-002, FR-003, FR-008 and SC-002. Depends on IC-01.
- Pass the eager entry observation into `RepairOwnerOnly` or `RepairPointerOwnerOnly`. Pass the eager evidence-file observation into `OpenVerifiedOwner` before accepting any bytes. Carry the root observation from before `hasInstallEvidence` through `fix(root)` and forward to the verified traversal in IC-05. Preserve the existing fallback order and optional-entry handling.
- Test the DACL write, evidence file and root handoff separately. For the handoff, swap after evidence is accepted and before `fix(root)`. Check unsafe refusal and byte-identical replacement DACL for the write, rejection of the replacement’s evidence bytes, and refusal to repair the replacement root. Correct the existing test oracle if its raw `Lstat` baseline could mask a regression.

### IC-03 — Registration-directory refusal

- **Requirements and dependencies** — FR-004, FR-008, FR-011 and C-001. Depends on IC-01. Repair traversal in IC-05 consumes the resulting exclusion inventory only on success.
- In `RegisteredBusRoots`, pass the eager `units` baseline to the first verified open and compare the subsequent rooted directory’s identity to the verified handle’s identity before enumerating. At either mismatch, call the untrusted reporter for `units` and return the existing registration read error. The first-open verifier can conflate mismatch with other failures. Report and fail closed when it cannot establish the captured Windows directory’s identity. Ensure the Windows owner-only fast path cannot return an empty successful inventory for a replacement. Preserve individual-record reporting and exclusion and the rooted per-record capture.
- Exercise repair with an equivalent twin at each open boundary. Both tests require the `units` report, the unsafe repair error and evidence that the walk was never entered (observe the walk boundary and verify a repairable entry under a registered bus root keeps its DACL). The old second-open path can already abort, so the missing report is the intended red assertion there. Each unchanged control must return the registration and let repair reach the walk with the bus root excluded.

### IC-04 — Hosted record and lock

- **Purpose**: Eliminate the split capture and distinguish absence from an unsafe observation before acquiring the lock.
- **Relevant requirements**: FR-006, FR-007, FR-008, NFR-001.
- **Affected surfaces**: `internal/install/hosted_feature.go` at 131, 209–215 and 229–238, plus hosted tests.
- **Sequencing/depends-on**: IC-01.
- **Design**: Use the platform capture for the record and the pre- and post-acquire lock observations. A record identity mismatch reports existing `unsafe` health. Classify a failed Windows record capture as unsafe unless it confirms absence. Only a capture matching `os.ErrNotExist` takes the lock's existing absent-entry path. Any other initial capture error returns the existing unsafe config response before lock acquisition. With a successful baseline, compare against the post-acquire observation and release on refusal. Remove `lstatPinned`.
- **Risks and verification**: Swap the record after capture and the lock after capture but before acquisition. The no-swap controls read the record and acquire the existing lock. Exercise failed capture and confirmed absence separately. The legacy helper usually caches a valid ID, so an ordinary post-capture swap can pass on the pre-fix head. Use the existing hosted-read callback for the read seam. Use the old-head split-observation fixture in [research.md](research.md) for both hosted pairs. Save Windows CI evidence of the old-head red assertion and passing no-swap control for each. Instrument the capture-error case at the acquisition call boundary and assert zero acquisition attempts. A refusal from acquisition itself also reports unsafe.

### IC-05 — Journal fallback and repair traversal

- **Requirements and dependencies** — FR-002, FR-003, FR-008, FR-012 and SC-002. Depends on IC-01, IC-02 and IC-03. The traversal supplies the captured baseline to the managed-file branch in IC-06.
- For the journal fallback, capture the directory before reopening it and compare the opened root’s handle identity to that baseline. Enumerate through that verified root. Use listed names as candidates, capture eligible children with the root’s `Lstat`, and compare to the owner-verified read handle before using journal bytes. The existing owner requirement still applies and the evidence path still accepts an otherwise valid journal whose DACL needs repair. A directory swap supplies no evidence. Exercise fallback in isolation with the earlier evidence sources absent.
- On Windows, replace the name-based `WalkDir` classification and descent seam with traversal under a root verified against IC-02’s baseline. List each directory through its verified root. Use names for candidate selection and capture each relevant entry with rooted `Lstat` before consulting type for inventory, repair or descent. Pass that baseline to `fix`; for descent, open the child root and compare its handle identity to the captured directory before listing it. Preserve exclusions, lexical order, no-follow rules and existing error behavior. Keep the Unix walk path.
- Test a journal-directory swap between its initial check and enumeration. Test a walk entry swap at the classification-to-fix boundary, using a directory with a repairable DACL and checking the replacement DACL and that traversal never reaches its children. **Lead review** — the per-child guarantee starts at rooted capture. A name returned by enumeration is only a candidate, so replacement before that capture remains outside the guarantee. See [Spec assumptions](spec.md#assumptions).

### IC-06 — Managed-file metadata verification

- **Requirements and dependencies** — FR-008 and FR-013. Depends on IC-01, IC-02 and IC-05.
- In the early-return Windows managed-file branch, open with `READ_CONTROL | FILE_READ_ATTRIBUTES` and existing no-follow/sharing flags. Compare the expected identity to the handle stat and use the existing owner-only DACL policy on that same handle. Reuse the platform handle checks. Preserve the DACL policy and use a verifier that requests neither file data access nor DACL write access. Propagate an identity mismatch as unsafe and leave the replacement untouched.
- Test acceptance through the managed-file branch on an owner-only file whose access permits the existing metadata check but for which a `GENERIC_READ` check would fail. In the paired swap, give the twin equivalent metadata permissions and assert unsafe refusal and unchanged DACL.

### IC-07 — Staging refusal at the caller

- **Requirements and dependencies** — FR-005, FR-008 and FR-010. Depends on IC-01. The existing cleanup safety check consumes IC-03’s registration result.
- Carry the initial existing-final-directory observation from `stageRelease` into verification. Compare it to the opened root before accepting content. Preserve separate results for a verified valid release, verified corrupt content, and unsafe identity or inability to verify it. On unsafe, return the existing unsafe-location refusal before cleanup or publication. Before discarding a known corrupt final directory, compare its identity to the initial observation at the cleanup re-check and refuse any mismatch. Other verifier callers retain their existing boolean behavior through the shared checks and capture their own baseline where needed.
- Drive the pair through `stageRelease`. Use equivalent corrupt contents so the old swap arm can enter the discard and publish path and the no-swap control exercises valid recovery of the original. On the fixed swap arm, assert the unsafe refusal, the twin’s identity and contents at the final name, and zero final-directory discard or publication attempts. Also verify reuse of an unchanged valid release.

### SC-001 Windows swap/control pairs

| # | Caller or branch | Concern |
|---:|---|---|
| 1 | Repair entry through the DACL write | IC-02 |
| 2 | Repair evidence file through the verified read | IC-02 |
| 3 | Repair install root from accepted evidence into fix | IC-02 |
| 4 | Repair registration directory at the first verified open | IC-03 |
| 5 | Repair registration directory at the second verified open | IC-03 |
| 6 | Hosted record through the verified read | IC-04 |
| 7 | Hosted lock before acquisition | IC-04 |
| 8 | Repair journal fallback at the directory open for enumeration | IC-05 |
| 9 | Repair walk entry between classification and fix | IC-05 |
| 10 | Repair managed file through the metadata-only check | IC-06 |
| 11 | `stageRelease` from the first observation of the final directory | IC-07 |

**Shared FR-008 seam and fixtures.** Keep the unexported nil hook in each caller package, with one nil guard per invocation and synchronous dispatch by boundary and path. Reuse the hosted-read callback. Assign hooks only from the owning package’s tests. Keep hook tests and their ancestors serial, and wait for all hook users to finish before restoring globals in cleanup. Use the same fixture and call sequence in both arms. Independently verify separate handle-derived IDs and equivalent bytes, type, owner and DACL before each swap assertion.

**Windows red-then-green.** Run compilable tests with hooks against the pre-fix production behavior on the draft PR’s Windows CI. Keep the failing behavioral assertion and successful unchanged control for all 11 pairs, including both hosted cases with the old-head seam at the first path observation. Move the hosted seam to the equivalent boundary after the coherent capture when applying the fix. Record both arms passing on the fixed head, then require a green three-OS matrix and slice vector gates. Check the capture-error case separately for zero acquisition attempts. Re-audit the production `SameFile` sites and their input provenance against the 21-site baseline. See [quickstart.md](quickstart.md).
