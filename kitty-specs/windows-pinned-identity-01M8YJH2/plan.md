# Implementation Plan: Windows pinned file identity for swap detection

**Branch**: `kitty/mission-windows-pinned-identity-01M8YJH2` | **Date**: 2026-12-03 | **Spec**: [Windows pinned file identity](spec.md)  
**Input**: [Mission specification and amendments](spec.md), the #125 21-site audit, and the lead rulings.

## Summary

Refuse a Windows file or directory when the caller’s later open or re-check sees a different identity from its initial observation. Use one no-follow metadata handle to capture the initial identity and metadata, close it before returning, and feed the captured identity to the existing verifiers. Carry the install-root identity accepted by the evidence check into `fix(root)` and the existing final release identity from staging’s first observation into verification. The guarantee covers the two observed endpoints. [Research decisions](research.md)

The 18:45Z ruling defers FR-012, FR-013, and post-plan round 2 items a–f to #126. The directories are owner-only and D73 places hostile same-UID code outside the bus’s boundary. [Scope ruling](spec.md#amendments)

## Technical Context

**Language/Version**: Go 1.27.4  
**Primary Dependencies**: `golang.org/x/sys/windows` from the existing `golang.org/x/sys v0.29.0` module, plus the Go standard library `os` and `io/fs` packages.  
**Storage**: Local files and directories for install evidence, releases, registration, and hosted-feature records and locks. Existing formats apply.  
**Testing**: `go test` and `go vet` on Windows, Linux and macOS, Windows CI for behavioral red-then-green proof, and existing slice vector and build gates.  
**Target Platform**: Windows/Linux/macOS. The lazy filesystem identity defect is Windows-specific.  
**Project Type**: Single Go module and `agent-bus` binary with CLI and controller entry points backed by internal packages.  
**Performance Goals**: One short-lived metadata open and one handle stat per Windows capture. Unix uses one `os.Lstat` per capture, with existing rooted paths retaining their current I/O.  
**Constraints**: Existing refusal codes, frozen contracts and formats, supported Unix paths, package line ceilings, and the lead-approved nil hook with no build tag.  
**Scale/Scope**: Three affected production packages, one build-gate edit, and 8 caller/branch swap/control pairs in SC-001.

## Charter Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

| Charter requirement | Planning and design check |
|---|---|
| P1, mechanical checks, and the Spec Kitty boundary | Identity comparison stays deterministic in the bus. Commands run the mechanical steps. See [P1 token estimates](#p1-token-estimates) for implementation, evidence interpretation and review. Spec Kitty owns mission state. |
| P2, P6, P9 and the contract standard | Existing envelopes, health values, refusals and registration exclusions describe the outcome. Regression tests exercise the existing entry points. Frozen interfaces, schemas and slice vectors continue to gate the final head. |
| P3–P5, P7, P14 and P15 | The present state owners, transitions, retry behavior, observability and on-disk formats continue to apply. Each DACL write stays on the existing verified handle. There is no data migration or cutover. |
| P8 and P10–P13 | One platform capture uses the existing Windows dependency and metadata access. Existing rooted and handle callers keep their anchors. Use the package-private test seam approved by the lead. |
| P16 | Zero predecessor Python lines touched. WP04 deletes the 4c helper and its identity-reloading idiom. See [P16 deletion budget](#p16-deletion-budget). |
| Review and lean rules | Follow C-004. Codex implements, Claude Sonnet judges each WP, and each brief names **swap/TOCTOU detection on Windows**. The independent design checkpoint is before task decomposition. Stop at two rounds per checkpoint and route unresolved blockers to the lead. |
| Public-repo hygiene | Keep new fixture names and review evidence generic. Run the existing hygiene check before publishing implementation evidence. |

The design fits the charter at planning and design re-check. Implementation acceptance depends on the measured ceilings and CI evidence below.

### P1 token estimates

Estimates are agent tokens per action and include interpreting the evidence used in each judgment.

| Agent-facing step | Class | Tokens |
|---|---|---:|
| Implement WP01 / WP02 / WP03 / WP04 / WP05 | Judgment | 6,000 / 7,000 / 6,000 / 8,000 / 6,000 |
| First-round review of WP01 / WP02 / WP03 / WP04 / WP05 | Judgment | 3,500 / 4,000 / 3,500 / 4,500 / 3,500 |
| Independent design review (post-plan, Codex astra high), per round, 2-round cap | Judgment | 6,000 |
| Final Sonnet judgment on the integrated diff, CI evidence and retained-site audit | Judgment | 4,000 |
| A second review round, where one is needed, uses the same per-round estimate as the first | Judgment | as listed |
| Run tests, collect CI results, enumerate audit sites, count lines and advance approved workflow steps | Mechanical | 0 for command execution |

### P16 deletion budget

This mission touches 0 predecessor Python lines out of the 61,572-line production baseline and claims 0 lines of predecessor deletion. [Predecessor inventory](../slice-4b-seats-01M8TFHR/research.md#predecessor-deletion-inventory-p16)

WP04 owns the net production deletion of the 4c `lstatPinned` helper and its lazy identity-reloading idiom. Retiring the helper removes 10 lines from `internal/install/hosted_feature.go`, including its comment and the ignored `os.SameFile(info, info)` call. The hosted callers reuse the shared platform capture and retire the idiom in this mission. Measure the overall Go package deltas under the gates below.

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

| Package | Current lines | Delivery gate | Headroom before additions | Estimated net addition | Estimated total | Projected headroom | Lead size ruling |
|---|---:|---:|---:|---:|---:|---:|---|
| `internal/platform` | 1,868 | 1,910 | 42 | +12–15 | 1,880–1,883 | 27–30 | Approved at 18:45Z, `#125 Windows eager identity primitive` |
| `internal/install` | 8,007 | 8,240 | 233 | +40–70 | 8,047–8,077 | 163–193 | None projected |
| `internal/service` | 2,082 | 2,140 | 58 | +12–24 | 2,094–2,106 | 34–46 | None projected |

The platform estimate covers the eager capture. Install budgets 25–40 lines for the original caller changes net of retiring `lstatPinned`, plus a planning estimate of 15–30 lines for the existing-final staging carry and refusal. Service covers reporting and error propagation at both opens and the second hook site. Measure after implementation and obtain a lead ruling before any further gate increase. The platform gate in the current checkout is 1,870. IC-01 applies the approved 1,910 delivery gate.

## Implementation Concern Map

### IC-01 — Platform capture

- **Purpose**: Return an eager `os.FileInfo` from a coherent no-follow observation.
- **Relevant requirements**: FR-001, C-001, C-003, NFR-003.
- **Affected surfaces**: `internal/platform/owner_windows.go`, `owner_unix.go`, package tests, and `internal/buildgate/gates_test.go`. IC-01 belongs to the platform WP, which raises the platform gate from 1,870 to 1,910 with the reason `#125 Windows eager identity primitive`.
- **Sequencing/depends-on**: None. Every caller WP starts after WP01 (WP05 also after WP03). Within each caller WP, the swap tests are committed first against the legacy capture, so its Windows CI run shows the red before the fix commit (analysis I6).
- **Design**: On Windows, reuse `openWindowsObject` with metadata access (`FILE_READ_ATTRIBUTES`), `OPEN_EXISTING`, `FILE_FLAG_OPEN_REPARSE_POINT`, and `FILE_FLAG_BACKUP_SEMANTICS`. Use `shareReplace` (`FILE_SHARE_READ | FILE_SHARE_WRITE | FILE_SHARE_DELETE`). Take type, attributes and identity from `f.Stat()` on that handle and close it on every path before returning. Unix delegates to `os.Lstat`.
- **Risks and verification**: Require a disk-file handle and one handle-derived stat. Windows tests cover a regular file, directory, junction refusal by the regular-file/directory verifier, a compatible live handle, subsequent opens and rename. A junction observation identifies the junction itself so the existing install-pointer repair can still verify its supported junction explicitly. Independently assert that the target has a different identity. Include a plain `os.Lstat` control for lazy ID resolution and verify the line gate.

### IC-02 — Install repair, evidence and root identity

- **Requirements and dependencies** — FR-002, FR-003, FR-008 and SC-002. Depends on IC-01.
- At `repair.go:80`, pass the eager entry observation into `RepairOwnerOnly` or `RepairPointerOwnerOnly`. At `repair.go:263`, pass the eager evidence-file observation into `OpenVerifiedOwner` before accepting any bytes. Capture the root before `hasInstallEvidence` and carry the accepted identity into `fix(root)`. Preserve the existing fallback order and optional-entry handling.
- Test the DACL write, evidence file and root handoff separately. For the handoff, swap after evidence is accepted and before `fix(root)`. Check unsafe refusal and byte-identical replacement DACL for the write, rejection of the replacement’s evidence bytes, and refusal to repair the replacement root. Correct the existing test oracle if its raw `Lstat` baseline could mask a regression.

### IC-03 — Registration-directory refusal

- **Requirements and dependencies** — FR-004, FR-008, FR-011 and C-001. Depends on IC-01. The existing repair walk uses the resulting exclusion inventory only on success.
- In `RegisteredBusRoots`, pass the eager `units` baseline to the first verified open and compare the subsequent rooted directory’s identity to the verified handle’s identity before enumerating. At either mismatch, call the untrusted reporter for `units` and return the existing registration read error. The first-open verifier can conflate mismatch with other failures. Report and fail closed when it cannot establish the captured Windows directory’s identity. Ensure the Windows owner-only fast path cannot return an empty successful inventory for a replacement. Preserve individual-record reporting and exclusion and the rooted per-record capture.
- Exercise repair with an equivalent twin at each open boundary. Both tests require the `units` report, the unsafe repair error and evidence that the walk was never entered (observe the walk boundary and verify a repairable entry under a registered bus root keeps its DACL). The old second-open path can already abort, so the missing report is the intended red assertion there. Each unchanged control must return the registration and let repair reach the walk with the bus root excluded.

### IC-04 — Hosted record and lock

- **Purpose**: Eliminate the split capture and distinguish absence from an unsafe observation before acquiring the lock.
- **Relevant requirements**: FR-006, FR-007, FR-008, NFR-001.
- **Affected surfaces**: `internal/install/hosted_feature.go` at 131, 209–215 and 229–238, plus hosted tests.
- **Sequencing/depends-on**: IC-01.
- **Design**: Use the platform capture for the record and the pre- and post-acquire lock observations. A record identity mismatch reports existing `unsafe` health. Classify a failed Windows record capture as unsafe unless it confirms absence. Only a capture matching `os.ErrNotExist` takes the lock's existing absent-entry path. Any other initial capture error returns the existing unsafe config response before lock acquisition. With a successful baseline, compare against the post-acquire observation and release on refusal. Remove `lstatPinned`.
- **Risks and verification**: Swap the record after capture and the lock after capture but before acquisition. The no-swap controls read the record and acquire the existing lock. For the record, verify that a non-absence capture error reports unsafe and genuine absence retains the existing absent projection. For the lock, verify that a non-absence capture error prevents acquisition and confirmed absence still permits it. The legacy helper usually caches a valid ID, so an ordinary post-capture swap can pass on the pre-fix head. Use the existing hosted-read callback for the read seam. Use the old-head split-observation fixture in [research.md](research.md) for both hosted pairs. Save Windows CI evidence of the old-head red assertion and passing no-swap control for each. Instrument the lock capture-error case at the acquisition call boundary and assert zero acquisition attempts. A refusal from acquisition itself also reports unsafe.

### IC-07 — Staging refusal at the caller

- **Requirements and dependencies** — FR-005, FR-008 and FR-010. Depends on IC-01. The existing cleanup safety check consumes IC-03’s registration result.
- Carry the initial existing-final-directory observation from `stageRelease` into verification. Compare it to the opened root before accepting content. Preserve separate results for a verified valid release, verified corrupt content, and unsafe identity or inability to verify it. On unsafe, return the existing unsafe-location refusal before cleanup or publication. Before discarding a known corrupt final directory, compare its identity to the initial observation at the cleanup re-check and refuse any mismatch. Use eager capture at `stage.go:192` when the verifier needs its own baseline. Other verifier callers retain their existing boolean behavior through the shared checks.
- Drive the pair through `stageRelease`. Use equivalent corrupt contents so the old swap arm can enter the discard and publish path and the no-swap control exercises valid recovery of the original. On the fixed swap arm, assert the unsafe refusal, the twin’s identity and contents at the final name, and zero final-directory discard or publication attempts. Also verify reuse of an unchanged valid release.

### Deferred to #126

IC-05 (FR-012, journal fallback and repair traversal binding) and IC-06 (FR-013, managed-file metadata verification) are deferred along with their journal-directory, walk-entry and managed-file pairs. [Deferred review findings](research.md#deferred-to-126)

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
| 8 | `stageRelease` from the first observation of the final directory through verification (`stage.go:192`) | IC-07 |

**Shared FR-008 seam and fixtures.** Use one unexported, nil package-level hook variable per caller. In `internal/install`, use `repairSwapHook` for repair, `hostedFeatureSwapHook` for hosted record and lock, and `stageReleaseSwapHook` for staging. In `internal/service`, use `registrationSwapHook` for registration. Each invocation has one nil guard and dispatches synchronously by boundary and path. Reuse the hosted-read callback. Assign hooks only from the owning package’s tests. Keep hook tests and their ancestors serial, and wait for all hook users to finish before restoring globals in cleanup. Use the same fixture and call sequence in both arms. Independently verify separate handle-derived IDs and equivalent bytes, type, owner and DACL before each swap assertion.

**Windows red-then-green.** Run each caller WP’s test-only commit on the draft PR’s Windows CI. Record the failing behavioral assertion and successful unchanged control for each pair at that WP’s test-only SHA, including both hosted cases with the old-head seam at the first path observation. Move the hosted seam to the equivalent boundary after the coherent capture when applying the fix. Record all 16 arms passing on the final integrated head, then require a green three-OS matrix and slice vector gates. Check the lock capture-error case separately for zero acquisition attempts. Re-run the 21-site production `SameFile` audit and confirm eager baselines at the sites retained by the 18:45Z ruling. See [quickstart.md](quickstart.md).
