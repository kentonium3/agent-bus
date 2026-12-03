# Implementation Plan: Windows pinned file identity for swap detection

**Branch**: `kitty/mission-windows-pinned-identity-01M8YJH2` | **Date**: 2026-12-03 | **Spec**: [Windows pinned file identity](spec.md)  
**Input**: [Mission specification and amendments](spec.md), the #125 21-site audit, and the lead rulings.

## Summary

Refuse a Windows file or directory when the later open or re-check sees a different identity from the initial observation. Use one no-follow metadata handle to capture the initial identity and metadata, close it before returning, and feed the captured identity to the existing verifiers. Carry the install-root identity through the repair evidence decision to the DACL repair. The guarantee covers the two observed endpoints. [Research decisions](research.md)

## Technical Context

**Language/Version**: Go 1.27.4  
**Primary Dependencies**: `golang.org/x/sys/windows` from the existing `golang.org/x/sys v0.29.0` module, plus the Go standard library `os` and `io/fs` packages.  
**Storage**: Local files and directories for install evidence, releases, registration, and hosted-feature records and locks. Existing formats apply.  
**Testing**: `go test` and `go vet` on Windows, Linux and macOS, Windows CI for behavioral red-then-green proof, and existing slice vector and build gates.  
**Target Platform**: Windows/Linux/macOS. The lazy filesystem identity defect is Windows-specific.  
**Project Type**: Single Go module and `agent-bus` binary with CLI and controller entry points backed by internal packages.  
**Performance Goals**: One short-lived metadata open and one handle stat per Windows capture. Unix uses one `os.Lstat` per capture, with existing rooted paths retaining their current I/O.  
**Constraints**: Existing refusal codes, frozen contracts and formats, supported Unix paths, package line ceilings, and the lead-approved nil hook with no build tag.  
**Scale/Scope**: Three affected packages. Five caller concerns in SC-001, with separate cases for hosted record and lock and the repair-root handoff.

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

The design requires no charter exception. Counts below use the checkout and the `countLines` rule from `internal/buildgate/gates_test.go`, which includes production Go for all OSes and excludes `_test.go`.

| Package | Current | Estimated production delta | Projected before any offsets | Checked-in limit |
|---|---:|---:|---:|---:|
| `internal/platform` | 1,868 | +12–15 | 1,880–1,883 | 1,870 |
| `internal/install` | 8,007 | +25–40 net of retiring `lstatPinned` | 8,032–8,047 | 8,240 |
| `internal/service` | 2,082 | +5–10 | 2,087–2,092 | 2,140 |

The platform estimate needs 10–13 lines of behavior-preserving savings in touched code to fit the gate. Measure at IC-01 and review any savings with the capture. If it still exceeds the gate, obtain a lead ruling before increasing it. The literal 7,700 in NFR-003 differs from the executable install gate of 8,240, whose comment cites the 4c ruling. The checkout is already 307 lines above 7,700. Use 8,240 for CI projection and surface the discrepancy at the plan checkpoint before treating NFR-003 as satisfied.

## Implementation Concern Map

### IC-01 — Platform capture

- **Purpose**: Return an eager `os.FileInfo` from a coherent no-follow observation.
- **Relevant requirements**: FR-001, C-001, C-003, NFR-003.
- **Affected surfaces**: `internal/platform/owner_windows.go`, `owner_unix.go`, package tests.
- **Sequencing/depends-on**: None. The caller tests can land with hooks and legacy captures while this concern is in progress.
- **Design**: On Windows, reuse `openWindowsObject` with metadata access (`FILE_READ_ATTRIBUTES`), `OPEN_EXISTING`, `FILE_FLAG_OPEN_REPARSE_POINT`, and `FILE_FLAG_BACKUP_SEMANTICS`. Use `shareReplace` (`FILE_SHARE_READ | FILE_SHARE_WRITE | FILE_SHARE_DELETE`). Take type, attributes and identity from `f.Stat()` on that handle and close it on every path before returning. Unix delegates to `os.Lstat`.
- **Risks and verification**: Windows tests cover a regular file, directory, junction refusal by the regular-file/directory verifier, and a compatible live handle, subsequent opens and rename. A junction observation identifies the junction itself so the existing install-pointer repair can still verify its supported junction explicitly. Independently assert that the target has a different identity. Include a plain `os.Lstat` control for lazy ID resolution and verify the line gate.

### IC-02 — Install repair, evidence and root identity

- **Purpose**: Bind permission repair and evidence reads to their initial identities, including the root carried across the evidence decision.
- **Relevant requirements**: FR-002, FR-003, FR-008, SC-002.
- **Affected surfaces**: `internal/install/repair.go` at 66–80, 92, 108, 118, 129 and 263–267, plus repair tests.
- **Sequencing/depends-on**: IC-01.
- **Design**: Pass the eager observation from `fix` into `RepairOwnerOnly` and `RepairPointerOwnerOnly`. For the Windows managed-file check at 108, bind the existing owner-only check to the already captured entry by using the verified file and checking its DACL on that handle. Feed the eager evidence observation to `OpenVerifiedOwner` before any bytes are read. Carry the root observation taken before `hasInstallEvidence` into `fix(root)` on Windows so the repair handle must match that original root. Preserve existing evidence fallback and optional-entry handling.
- **Risks and verification**: Swap immediately after the caller captures the entry or evidence. For the root handoff, exercise the boundary after evidence is accepted and before `fix(root)`, using the same package hook at that boundary as well. Assert `CodeProtectedPathUnsafe` and byte-identical replacement DACL for the repair refusal, no bytes accepted for the evidence refusal, and no repair on the substituted root. The no-swap controls show DACL repair, evidence acceptance, and repair of the original root. Correct the existing repair identity oracle if its raw `Lstat` baselines could mask the regression.

### IC-03 — Service registration and staged release

- **Purpose**: Bind trust in the registration and staged-release directories to their initial identities.
- **Relevant requirements**: FR-004, FR-005, FR-008, C-001.
- **Affected surfaces**: `internal/service/record.go` at 242–255 and `internal/install/stage.go` at 192–202, plus both packages' tests.
- **Sequencing/depends-on**: IC-01.
- **Design**: Give the registration verifier the eager `units` baseline. Report the replaced directory through the existing untrusted reporter and exclude its records. Retain existing read errors for unrelated I/O failures and the rooted per-record capture at line 286. Compare the staged-release capture to `root.Stat(".")` before trusting the opened release, then keep the existing mode and digest checks.
- **Risks and verification**: Use a directory swap after each caller capture. Assert the registration exclusion and the unsafe report even when the overall read succeeds. Assert staged verification returns false. In the no-swap controls, the same registration is returned and the same release verifies.

### IC-04 — Hosted record and lock

- **Purpose**: Eliminate the split capture and distinguish absence from an unsafe observation before acquiring the lock.
- **Relevant requirements**: FR-006, FR-007, FR-008, NFR-001.
- **Affected surfaces**: `internal/install/hosted_feature.go` at 131, 209–215 and 229–238, plus hosted tests.
- **Sequencing/depends-on**: IC-01.
- **Design**: Use the platform capture for the record and the pre- and post-acquire lock observations. A record identity mismatch reports existing `unsafe` health. Classify a failed Windows record capture as unsafe unless it confirms absence. Only a capture matching `os.ErrNotExist` takes the lock's existing absent-entry path. Any other initial capture error returns the existing unsafe config response before lock acquisition. With a successful baseline, compare against the post-acquire observation and release on refusal. Remove `lstatPinned`.
- **Risks and verification**: Swap the record after capture and the lock after capture but before acquisition. The no-swap controls read the record and acquire the existing lock. Exercise failed capture and confirmed absence separately. The legacy helper usually caches a valid ID, so an ordinary post-capture swap can pass on the pre-fix head. Exercise its failed ID load with the compatible-reader fixture in [research.md](research.md). Require Windows evidence that the pre-fix fixture reaches the intended behavioral assertion.

**Shared FR-008 seam and fixtures**. Each caller package declares one unexported package-level hook variable, nil in production. Invoke it synchronously immediately after each relevant caller capture with one nil guard per invocation. Use the phase and path to select the case. Assign the hook only in that package's `_test.go`, restore it with cleanup, and run these tests serially. Use rename-replace (`MoveFileEx` with replace-existing via `WriteAtomicStrict` where suitable), or the paired directory rename described in the research. Require independent handle-derived evidence of different IDs and equivalent bytes, type, owner and DACL before each swap assertion. Use the same fixture and call sequence for the no-swap control.

**Windows red-then-green**. Land the compilable hook and test changes first, with production captures still on the pre-fix path, and run the draft PR on Windows CI. Record the intended assertion failure for every swap case and a successful paired control. Apply the capture and caller fixes after saving red evidence. Rerun the unchanged tests on Windows and require green on the complete three-OS matrix and every slice vector gate. Re-audit the production `SameFile` sites and their input provenance against the 21-site baseline. See [quickstart.md](quickstart.md).
