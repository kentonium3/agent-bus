# Mission Specification: CI throughput

**Mission Branch**: `kitty/mission-ci-throughput-01MAJ615`  
**Created**: 2026-12-23  
**Status**: Draft  
**Input**: Confirmed repository-owner intent for mission `ci-throughput-01MAJ615`.

**Intent Summary.** Contributors need earlier feedback on pull requests. Divide the longest contract check into parallel groups (“shards”) and omit work only when the changed inputs justify it. Maintainers must retain complete checks for every push to main, every night and before rollout. A green required check must distinguish verified work from a deliberate skip.

**Assumptions.** The existing main ruleset and its 20 required names are fixed. The six measured green runs supply the timing baseline. Hosted shard times and the names reported for a skipped matrix are acceptance measurements still to be made.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Keep full verification for every main push (Priority: P1)

A maintainer merges several changes close together and can find a complete verification result for each push. Before rollout, the maintainer can request the same coverage for the exact candidate revision.

**Why this priority**: Every reduced PR run relies on this safety net.

**Independent Test**: After the separately delivered main concurrency fix (see #357), observe three overlapping real main pushes. Use a change that demonstrably reduces on a PR as the positive control: pushing its revision to main must execute the full suite. Also observe a nightly run and request one for a known rollout candidate.

**Acceptance Scenarios**:

1. **Given** the first push is still running, **when** two more pushes arrive, **then** each tip receives the full suite and a conclusion. Neither a running nor a waiting run is displaced.
2. **Given** a revision with only prose changes, **when** its nightly or pre-rollout check runs, **then** all operating systems, contract checks, rehearsals and hygiene run for the recorded revision.

### User Story 2 - Finish the longest gate sooner with the same coverage (Priority: P1)

A contributor waiting on slice 1 gets one result per operating system. A worker investigating a failure can rerun just its shard locally.

**Why this priority**: Windows slice 1 took a median 87.0 minutes and usually finished last.

**Independent Test**: Run the sharded gate on a full-coverage revision. Compare its results with the active inventory and reproduce one shard locally on the matching OS.

**Acceptance Scenarios**:

1. **Given** a frozen vector set, **when** Windows, Ubuntu and macOS run it in four, three and two shards respectively, **then** each active vector has exactly one permitted outcome on each OS. The local shard covers the same IDs for the same inputs.
2. **Given** the same successful run, **when** one vector outcome is removed or replaced by a duplicate, **then** the affected OS check fails even if every worker reported success.

### User Story 3 - Run the checks a pull request can affect (Priority: P2)

A contributor changing prose or a narrow package can see which checks ran, which were omitted and why. A document checked by a test still gets that test.

**Why this priority**: Narrow runs save work once three overlapping main pushes have demonstrated the full-run guarantee.

**Independent Test**: Target the same feature branch with a prose edit, a test-only Go edit and a contract edit. Inspect the actual family and OS results for each revision.

**Acceptance Scenarios**:

1. **Given** an ordinary prose-only PR, **when** it changes documentation, **then** the entire Ubuntu test job runs, including document readers and hygiene, alongside the frozen pending-index check. The other native test rows and vector families omit their work. A blocking hygiene finding prevents merge.
2. **Given** an ordinary Go edit, **when** its effects are known, **then** the complete test family runs on all three OSes. Each affected vector or tmux family runs in full on its original OSes, and unrelated families omit their work. A failing selected test blocks merge.
3. **Given** the same target branch, **when** a PR changes a contract, shared production package, release-build input, module definition, selector or workflow, or selection fails, **then** the full suite executes. The maintainer can identify the reason.

### Edge Cases

- A feature-target PR uses the target and merge candidate for that event. A rename out of a sensitive directory or deletion of a test input still counts as a change to the old path.
- An empty diff, missing history, unknown file or unusable selection result triggers full execution. If that execution cannot finish, the revision cannot earn a passing verification result.
- A missing shard, unexpected skip, cancellation, unapproved OS exclusion or stale result blocks the affected required check. A declared OS exclusion and a parked vector retain their current meanings.
- Retrying a failed shard may combine its new result with successful siblings from earlier attempts of the same run and SHA. Each slot must supply its latest native outcome. A newer revision may supersede an older PR run. Scheduled, manual and main runs remain independent.

## Requirements *(mandatory)*

### Functional Requirements

| ID | Title | User Story | Priority | Status | Delivery | No-op passable? |
|---|---|---|---|---|---|---|
| FR-001 | Every main push finishes | As a maintainer I need this mission to preserve the existing per-push guarantee delivered separately (see #357): every main tip reaches its own full result, including overlapping pushes. | High | Open | [ratchet] | yes — the same change that omits families on a PR must execute them on main (SC-001). |
| FR-002 | Nightly and pre-rollout checks | As a maintainer I need one daily full run on main and an on-demand full run for the rollout candidate, each identifying its tested revision. | High | Open | [build] | no |
| FR-003 | Parallel slice 1 | As a contributor I need four Windows, three Ubuntu and two macOS shards, with one authoritative result per OS. | High | Open | [build] | no |
| FR-004 | Prove complete results | As a reviewer I need each OS result to reject missing, duplicate, unexpected or disallowed vector outcomes and missing workers. | High | Open | [build] | no |
| FR-005 | Reproduce a shard | As a worker I need to select a shard locally with the same option as CI and obtain the same IDs on the same OS and revision. Omitting the option runs the existing whole gate. | Medium | Open | [build] | no |
| FR-006 | Prose changes | As a contributor I need an ordinary prose-only PR to run the whole Ubuntu test job, including hygiene and document readers, and the frozen pending-index check. | High | Open | [build] | no |
| FR-007 | Package changes | As a contributor I need every Go change to run the whole test family on every supported OS, and eligible changes to run only the affected additional families, each in full. | High | Open | [build] | no |
| FR-008 | Full-run overrides | As a reviewer I need contracts, shared production inputs, module definitions, release-build inputs and CI controls (including selection itself) to trigger full execution. An unknown change or any selection failure has the same effect. | High | Open | [ratchet] | yes — compare the narrow control with a full trigger and a failed decision on that control (SC-005). |
| FR-009 | Merge-safe check results | As a maintainer I need all 20 existing required names to resolve on reduced and full PRs, with an inspectable reason for each skip. Missing selected work must block merge. | High | Open | [build] | no |
| FR-010 | Hygiene on every PR | As a maintainer I need whole-tree and commit-range hygiene on every PR, including docs-only PRs, with blocking findings preventing merge. | High | Open | [ratchet] | yes — compare clean and seeded blocking results on the same reduced prose PR (SC-004). |
| FR-011 | Correct change boundary | As a contributor I need selection to cover my PR's actual base, head and tested merge revision, including both sides of renames and the former owners of deleted inputs. | High | Open | [build] | no |

### Non-Functional Requirements

| ID | Title | Requirement | Category | Priority | Status | Delivery | No-op passable? |
|---|---|---|---|---|---|---|---|
| NFR-001 | Shorter Windows wait | On the final full PR run, the longest of the four Windows slice-1 jobs, including setup, finishes in 40 minutes or less. Report queue delay separately. | Performance | High | Open | [build] | no |
| NFR-002 | Coverage integrity | Account for 100% of active slice-1 IDs on each OS, with zero duplicate outcomes, unauthorized exclusions or missing workers in a passing result. | Reliability | High | Open | [folded] | no — FR-004 |
| NFR-003 | Visible decisions | For 100% of required PR checks a reviewer can identify the tested revision and the work executed or the authorized reason it was skipped. | Auditability | High | Open | [folded] | no — FR-009 |

### Constraints

| ID | Title | Constraint | Category | Priority | Status | Delivery | No-op passable? |
|---|---|---|---|---|---|---|---|
| C-001 | Prerequisite delivery | WP01 adds only nightly and manual full runs and lands with the mission. No reduction ships until the external concurrency fix (see #357) is on main and three overlapping real pushes to main have each finished full verification. | Delivery | High | Open | [build] | no |
| C-002 | Existing protection | Preserve all 20 exact main ruleset check names and their OS coverage. The ruleset stays as configured. | Compatibility | High | Open | [ratchet] | yes — verify all names on the reduced run in SC-006 |
| C-003 | Test and product scope | Preserve all tests, vectors, rehearsals and existing exclusion policies. Product behavior, harness sleeps, batched heartbeat replay (see #320) and contract-test area labels are outside scope. | Scope | High | Open | [ratchet] | yes — compare the active inventory and original gates on the successful sharded run in SC-003 |
| C-004 | Final PR evidence | The final PR must show hosted runs for docs-only, narrow-package and contract edits, observed required-check names on skips, and actual slice-1 timings including every Windows shard. | Acceptance | High | Open | [folded] | no — SC-002 and SC-004 through SC-006 |

### Key Entities *(include if the mission involves data)*

- **Tested revision** — the merge candidate for a PR, the tip for a main push, or the revision recorded for a scheduled or requested run.
- **Full suite** — all existing test and contract families on their current OSes, including the separate frozen pending-index check and hygiene.
- **Active vector** — a contract case enabled for CI. Each OS must show a pass or that case's approved OS exclusion.
- **Required check** — a named merge condition. Its result identifies the work performed or the selection decision authorizing an omission.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: Before reductions ship, record three overlapping real main pushes after the concurrency fix, each with a completed full run for its own tip. A change shown to reduce on a PR runs every family on main. One scheduled and one manual run also execute the entire suite at their recorded revisions. — [build] · no-op passable: no
- **SC-002**: A full hosted run records all nine shard durations, all four individual Windows timings, the longest Windows job and queue delay. The longest Windows shard takes 40 minutes or less including setup, excluding queue delay. — [build] · no-op passable: no
- **SC-003**: On the same revision, all shards together pass the completeness check for each OS, including after retrying just a failed slot, and a local shard reproduces its hosted ID set. Removing one outcome, substituting a duplicate, or losing one shard each changes the corresponding passing result to failure. — [build] · no-op passable: no
- **SC-004**: A real prose-only PR runs the whole Ubuntu test job, hygiene and the frozen pending-index check, omits unrelated work and resolves all 20 names. A harmless synthetic blocking finding on the same prose fixture turns the required check red. A change to a test-read document runs its reader; breaking the reader's expectation turns that check red. — [build] · no-op passable: no
- **SC-005**: The final PR links a test-only Go PR that executes the whole test family and a strict subset of the other families and a contract PR that executes the full suite. Starting from the narrow fixture, separately adding a full-run trigger and disabling selection each runs the full suite. The final workflow-changing PR also runs full. — [build] · no-op passable: no
- **SC-006**: A hosted comparison records the actual names produced by an executing and a skipped OS matrix. On both full and reduced PRs all 20 required names appear once and resolve. An unexpectedly skipped selected worker blocks its required check. — [build] · no-op passable: no
- **SC-007**: A PR against a feature branch runs only affected checks for a narrow edit. Moving a contract into a prose directory triggers full verification. Deleting a test-read document runs full and exposes the missing file. — [build] · no-op passable: no
