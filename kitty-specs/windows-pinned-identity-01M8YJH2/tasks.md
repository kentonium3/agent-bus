# Work Packages: windows-pinned-identity-01M8YJH2

**Inputs** [spec.md](spec.md), [plan.md](plan.md), [research.md](research.md), [data-model.md](data-model.md), [quickstart.md](quickstart.md)

## Work Package WP01: Platform capture

**Prompt**: [tasks/WP01-platform-capture.md](tasks/WP01-platform-capture.md) · **Depends on**: —

Implement and verify the shared eager no-follow identity capture and apply the approved platform size gate.

**Subtasks**:

T001 Define the shared eager capture contract (WP01)
T002 Implement the Windows one-handle capture and Unix equivalent (WP01)
T003 Prove eager identity on files, directories and reparse points (WP01)
T004 Prove compatibility with existing and subsequent opens and renames (WP01)
T005 Apply the approved gate and hand off initial audit evidence (WP01)

## Work Package WP02: Repair

**Prompt**: [tasks/WP02-repair.md](tasks/WP02-repair.md) · **Depends on**: WP01

Pin repair's DACL entry, evidence file, and accepted install root and prove all three Windows refusal paths.

**Subtasks**:

T006 Add the repair hook and three Windows pairs on legacy behavior (WP02)
T007 Pass the eager entry baseline through the DACL write (WP02)
T008 Verify evidence bytes against their eager baseline (WP02)
T009 Carry the accepted install root into its initial fix (WP02)
T010 Verify repair locally and collect the Windows evidence handoff (WP02)

## Work Package WP03: Service registration

**Prompt**: [tasks/WP03-service-registration.md](tasks/WP03-service-registration.md) · **Depends on**: WP01

Report an unsafe units directory at either verified open and stop repair before the install-tree walk.

**Subtasks**:

T011 Build the two through-repair Windows pairs on legacy behavior (WP03)
T012 Assert the report, error and walk behavior for both boundaries (WP03)
T013 Bind the first directory open and its owner-only decision (WP03)
T014 Verify the rooted second open before reading the inventory (WP03)
T015 Verify service and repair and hand off the registration result (WP03)

## Work Package WP04: Hosted record and lock

**Prompt**: [tasks/WP04-hosted-record-and-lock.md](tasks/WP04-hosted-record-and-lock.md) · **Depends on**: WP01

Retire lstatPinned and make hosted record reads and lock acquisition fail closed on unsafe Windows observations.

**Subtasks**:

T016 Stage both hosted pairs at the legacy split-observation boundary (WP04)
T017 Assert real record and lock outcomes with unchanged controls (WP04)
T018 Replace the hosted record capture and test unsafe and absent projections (WP04)
T019 Fence lock acquisition on trusted capture and test absence (WP04)
T020 Verify hosted behavior and capture both Windows heads (WP04)

## Work Package WP05: Staging

**Prompt**: [tasks/WP05-staging.md](tasks/WP05-staging.md) · **Depends on**: WP01, WP03

Carry the first final-release identity through staging verification and refuse a swap before discard or publication.

**Subtasks**:

T021 Add the through-stageRelease Windows swap and recovery control (WP05)
T022 Carry the existing final directory's identity into rooted verification (WP05)
T023 Stop cleanup and publication on an unsafe final identity (WP05)
T024 Verify valid reuse, corrupt recovery and shared staging behavior (WP05)
T025 Collect native staging evidence and final audit inputs (WP05)

WP02, WP03 and WP04 can run in parallel after WP01. WP05 also consumes WP03's registration result. The prompts carry exact file ownership and the eight Windows swap/control pairs. Claude Sonnet reviews each WP and gives the final judgment on **swap/TOCTOU detection on Windows**. The orchestrator collects red and green evidence through the existing Windows CI job and checks the full matrix and retained-site audit on the final PR head. See [quickstart.md](quickstart.md).

The 18:45Z amendment defers IC-05, IC-06, FR-012, FR-013 and the six round-2 items to #126. The 18:29Z amendment withdraws FR-009 and NFR-004.

## Subtask index

| ID | Description | WP | Parallel |
|---|---|---|---|
| T001 | Define the shared eager capture contract | WP01 | |
| T002 | Implement the Windows one-handle capture and Unix equivalent | WP01 | |
| T003 | Prove eager identity on files, directories and reparse points | WP01 | |
| T004 | Prove compatibility with existing and subsequent opens and renames | WP01 | |
| T005 | Apply the approved gate and hand off initial audit evidence | WP01 | |
| T006 | Add the repair hook and three Windows pairs on legacy behavior | WP02 | |
| T007 | Pass the eager entry baseline through the DACL write | WP02 | |
| T008 | Verify evidence bytes against their eager baseline | WP02 | |
| T009 | Carry the accepted install root into its initial fix | WP02 | |
| T010 | Verify repair locally and collect the Windows evidence handoff | WP02 | |
| T011 | Build the two through-repair Windows pairs on legacy behavior | WP03 | |
| T012 | Assert the report, error and walk behavior for both boundaries | WP03 | |
| T013 | Bind the first directory open and its owner-only decision | WP03 | |
| T014 | Verify the rooted second open before reading the inventory | WP03 | |
| T015 | Verify service and repair and hand off the registration result | WP03 | |
| T016 | Stage both hosted pairs at the legacy split-observation boundary | WP04 | |
| T017 | Assert real record and lock outcomes with unchanged controls | WP04 | |
| T018 | Replace the hosted record capture and test unsafe and absent projections | WP04 | |
| T019 | Fence lock acquisition on trusted capture and test absence | WP04 | |
| T020 | Verify hosted behavior and capture both Windows heads | WP04 | |
| T021 | Add the through-stageRelease Windows swap and recovery control | WP05 | |
| T022 | Carry the existing final directory's identity into rooted verification | WP05 | |
| T023 | Stop cleanup and publication on an unsafe final identity | WP05 | |
| T024 | Verify valid reuse, corrupt recovery and shared staging behavior | WP05 | |
| T025 | Collect native staging evidence and final audit inputs | WP05 | |

## Requirement coverage

| Requirement | Code or local checks | Mission evidence |
|---|---|---|
| FR-001 | WP01 · T001–T005 | Regular file, directory, reparse refusal, Windows sharing and rename, and Unix parity. |
| FR-002 | WP02 · T006–T007, T010 | Repair refuses the replacement entry and its DACL remains byte-identical. |
| FR-003 | WP02 · T006, T008–T010 | Verified evidence read refuses swapped bytes and initial root fix checks the accepted root. |
| FR-004 / FR-011 | WP03 · T011–T015 | Both directory opens report unsafe and abort repair before the walk. Individual record exclusion is preserved. |
| FR-005 / FR-010 | WP05 · T021–T025 | Staging checks the original final identity and refuses before discard or publication. |
| FR-006 / FR-007 | WP04 · T016–T020 | Hosted read and lock use one capture primitive. T018 verifies unsafe on a non-absence record capture error and the existing absent projection on confirmed absence. Confirmed absence permits lock creation and other lock capture failures skip acquisition. |
| FR-008 / SC-001 | WP02–WP05 · T006, T011–T012, T016–T017, T021 | Pairs 1–3 in WP02, 4–5 in WP03, 6–7 in WP04 and 8 in WP05. The final integrated Windows head passes all 16 arms. |
| NFR-001 | WP02–WP05 · T010, T015, T020, T025 | Record each WP’s intended Windows red and passing controls on its test-only SHA. Record all 16 passing arms on the final integrated SHA. |
| NFR-002 / SC-004 | All WPs · final integrated head | Existing Linux, macOS and Windows test and vet matrix and all slice vector gates pass on the final PR head. |
| NFR-003 | WP01–WP05 · T005, T010, T015, T020, T025 | Executable size gate passes, including the approved 1,910-line platform limit. |
| C-001 / C-002 / C-003 | WP01–WP05 · implementation and regression checks | Preserve rooted captures, frozen contracts and ordinary Unix behavior. |
| C-004 | All WPs · reviewer guidance | Codex implementation, Claude Sonnet WP and final review, named security property and two-round cap. |
| SC-002 | WP02 · T006–T007, T010 | Direct before/after byte comparison of the replacement DACL. |
| SC-003 | All WPs · final integrated head | Re-run the #125 production audit and require eager baselines at the retained sites. |
