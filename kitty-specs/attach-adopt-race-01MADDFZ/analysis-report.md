---
schema_version: 1
artifact_type: spec-kitty.analysis-report
command: /spec-kitty.analyze
mission_slug: attach-adopt-race-01MADDFZ
mission_id: 01MADDFZ9YS005PYKBECJJV55K
generated_at: '2026-12-22T03:19:38.990347+00:00'
analyzer_agent: unknown
input_artifacts:
  spec.md:
    path: .worktrees/attach-adopt-race-01MADDFZ-coord/kitty-specs/attach-adopt-race-01MADDFZ/spec.md
    sha256: 4c4275a5b0a202f5fd9291bf1a28d03b5ad3a8b0b47fe4e3701c2633e5c31287
  plan.md:
    path: .worktrees/attach-adopt-race-01MADDFZ-coord/kitty-specs/attach-adopt-race-01MADDFZ/plan.md
    sha256: f9451573001c3d162d59b0919c6fcb6bb659702413c9bfc25b5122089105ffa8
  tasks.md:
    path: .worktrees/attach-adopt-race-01MADDFZ-coord/kitty-specs/attach-adopt-race-01MADDFZ/tasks.md
    sha256: afdadf2e0705fd5fc28e22b79a8f2e8c1d2d9f6c77ac4b4082f3b925200c1cc9
  charter:
    path: .kittify/charter/charter.yaml
    sha256: 3a47b6a5c540ca69c8052e6ace7d07666a3f5042e8eeda78794cb91f8ed75e79
verdict: blocked
issue_counts:
  high: 3
  low: 0
  critical: 0
  medium: 8
  info: 0
findings:
- id: C1
  severity: high
  category: coverage
  summary: WP01 requires all three vectors, but its saving recipe has no event that makes the status read deterministic.
- id: I3
  severity: medium
  category: inconsistency
  summary: The shared sampling rule is corrected, but the data-model table still classifies a replacement record observed free once as needs_action.
- id: I5
  severity: medium
  category: inconsistency
  summary: The restart nonce rule is corrected, but WP04 and WP05 still give different directions when the same process presented A and adopts B.
- id: C9
  severity: medium
  category: coverage
  summary: The repeat commands omit the new contract gate and do not execute the three managed vectors twenty times.
- id: C10
  severity: medium
  category: coverage
  summary: The notification tests distinguish both writer outcomes but do not require the complete channel metadata and matching stderr content.
- id: C15
  severity: medium
  category: inconsistency
  summary: WP05 times session pickup from publication, while the plan still requires readiness within the same second.
- id: C16
  severity: medium
  category: coverage
  summary: The timer origin is corrected, but the startup test does not force wait-file work to overlap the handshake deadline.
- id: I9
  severity: high
  category: inconsistency
  summary: First-available deadline precedence can extend an earlier saved deadline for the same unfinished attempt.
- id: I10
  severity: high
  category: inconsistency
  summary: Replacing the conversation's single wait file can erase the deadline of another still-unfinished attempt.
- id: I11
  severity: medium
  category: inconsistency
  summary: The existing attempt-lock path helper can return an unsafe_location role that the wake status schema rejects.
- id: C17
  severity: medium
  category: coverage
  summary: No assigned assertion validates the wait file actually written by attach against the published five-field schema.
---

## Specification Analysis Report

**Blocked.** Of the 26 original findings, 19 are resolved and seven retain a specific gap. Four findings are new. The three high findings concern the `saving` vector and two ways a restart can extend a wait past a deadline already recorded on this machine.

This was a static review of mission `attach-adopt-race-01MADDFZ` at `572687d7`, including the corrections since `c0ad3ed1`, against source `7796d25c`. No files were edited, commands under test executed, live bus contacted, or real credential files opened.

### WP01 vector feasibility

| Required answer | Can the existing actions express it? | Source trace |
|---|---|---|
| `needs_action` | **Yes.** Start the configured, consented fake provider. Drop the acknowledgement reply after the upstream response. The command exits with an unfinished attempt and releases its lock. Wait for the exact recovery notification before reading status. Command exit alone does not establish that `attach` has published its wait. | `internal/contracttest/run/provider.go:221–251,687–715`; `internal/contracttest/run/relay.go:464–494`; `internal/cli/attempts.go:430–435,500–507` |
| `saving` | **The state is reachable, but the prescribed vector is not deterministic.** `background` returns as soon as it schedules the command. Status can run before the acknowledgement starts or before `attach` publishes the wait file. `hold_reply` drains the upstream reply and withholds it until the client closes. `join_background` only waits for command completion, by which time the lock has been released. Neither action witnesses the interval the vector must inspect. | `WP01:113–123`; `internal/contracttest/run/harness.go:229–264`; `internal/contracttest/run/relay.go:467–494`; `internal/cli/transport.go:149–157` |
| `record_corrupt` | **Yes, using the actual wait-file path.** After the provider handshake, the listener holds the conversation lock and the `attach` directory exists. While the join still awaits acknowledgement, `write_file` can put malformed content with mode `0600` at `actors/<actor>/state/agent-bus/attach/<C>.wait`. Status can then exercise the wait-file read error without racing a legitimate rewrite. | `internal/contracttest/run/cli.go:35–45,60–62`; `internal/contracttest/run/files.go:36–55,120–129`; `internal/contracttest/run/provider.go:629–647`; `internal/wake/attach.go:64–76`; `WP03:82–85,93–98` |

For **C1**, the runner already has a usable *request* barrier. One deterministic sequence would first witness `needs_action`, then replay that same attempt behind `hold_request`. Once `relay_wait_request` returns, the replay owns the attempt lock and the wait file is already live. Status can assert `saving` before `relay_release_request`. The runner implements these operations, but slice 4a inherits a vector schema that admits neither the `hold_request` mode nor its wait/release actions. This is the concrete decision for WP01’s stop clause. Merely adding a sleep leaves the race in place. `internal/contracttest/run/relay.go:87–92,117–123,176–203,425–435`; `docs/design/slice-4a-contracts/package.json:2`; `docs/design/slice-1-contracts/schemas/vector.schema.json:515–535,974–983`; `WP01:123`.

### Disposition of all 26 original findings

`WP01` through `WP05` below refer to the corresponding prompts under the mission’s `tasks/` directory.

| ID | Result | Evidence and remaining correction |
|---|---|---|
| C1 | **Partial · high** | Both states, `record_corrupt`, catalogue delegation, both validators and the stop clause are now mandatory. Only `saving` lacks the event ordering established above. `WP01:113–132` |
| I1 | Resolved | WP02 owns both OS lock files and requires probing the already-open existing handle. A concurrent removal can no longer justify reopening with creation enabled. `WP02:24–32,80–86` |
| I2 | Resolved | T008 delivers both newest-match and exact-reference reads. Status checks the named record against all pending entries in the profile. A two-record test distinguishes the lookups. `WP02:99–112`; `WP03:93–96,114–115` |
| I3 | **Partial · medium** | The shared function now resets on a different reference or a held lock. The remaining conflict is the state table. It says free means `needs_action`, while T010 explicitly returns `saving` when replacement B has been seen free only once. Define the table in terms of qualifying observations so it agrees with the function and the command stays null in that case. `data-model.md:33–37`; `WP03:84,100,114`; `WP04:138` |
| I4 | Resolved | The expiry branch explicitly persists the effective deadline with `waiting=false`, including on the first observation. The new restart test gives the fallback a future value so skipping the write is observable. I9 and I10 below concern distinct cases with competing sources or records. `plan.md:76–81`; `WP04:109–112,155–157` |
| I5 | **Partial · medium** | WP05 correctly handles a replacement process that never displayed a nonce. One case still satisfies both instructions in `WP05:106`: the running process displayed A’s nonce but never displayed B’s. WP04 says to keep the displayed nonce. In source, clearing the presentation does not clear `nonce`, and `live` installs any nonempty nonce as the confirmation handle. Specify the expected handle for that case and test A-presented/B-adopted explicitly. `WP04:101–109`; `WP05:98–106`; `internal/wake/supervisor.go:447–450,465–472,688–690` |
| I6 | Resolved | The disabled-wait control now expects the original reply’s code, explicitly including `choice_required` for joined B. `WP05:94,108`; `internal/wake/supervisor.go:465–475,590–599` |
| C3 | Resolved | WP01 names both embedded schemas, the bundle golden, the refusal-role enum, the exact slice 4a active-ID list and the documented total. `WP01:83–87,105–107,125` |
| C4 | Resolved | T019 now requires a barrier before the handler computes A’s reply, client-side evidence of receipt, and assertions on the returned code, intent and state. Those requirements correct both flaws in the old fixture. `WP05:87–94`; `internal/api/attach_acceptance_test.go:250–252,266–287` |
| C2 | Resolved | The plan classifies reading the notice, querying status and running the replay, estimates their token costs, and records a zero predecessor deletion budget with its rationale. `plan.md:40–50` |
| I7 | Resolved | The spec now distinguishes persisted `waiting` from computed `saving` and `needs_action`. Its entity matches the five-field record. `spec.md:145–148`; `data-model.md:17–27` |
| I8 | Resolved | The concern map and package graph now agree. WP03 supplies the file API and shared decision before WP04 integrates the writer. `plan.md:224–235`; `tasks.md:95–97,119–121` |
| U1 | Resolved | A change to `waiting` triggers a write even when reference and deadline are unchanged. Startup handles offline settlement, including the path that already has a session. Both reactivation and cleanup have tests. `WP04:109–112,128–132,157–158` |
| C5 | Resolved | T019 enumerates the three delayed-reply cases and four delayed-save cases that make up SC-001, including `slot_loss_and_same_scope_offer` only for delayed save. `research.md:40–43`; `WP05:96–104` |
| C6 | Resolved | T021 requires end-to-end restarts after provider exit and expiry while the attempt remains unfinished. It distinguishes the saved deadline from the fallback. `WP05:114–118` |
| C7 | Resolved | T020 requires an acknowledging child killed after commit and replay through the real CLI parser. T021 separately requires killing the `attach` child, which exercises OS lock release. `WP05:110–116` |
| C8 | Resolved | All three no-record guards compare channel text, metadata and stderr. The expiry cases require the exact replay command on both terminal outputs. `WP04:134,150–156`; `WP05:122` |
| C9 | **Partial · medium** | T022 assigns the three-platform PR results and repeats the API, platform, CLI and wake selectors. Its commands still run the new D113/vector gate only once and only *validate* the vector packages. Include twenty Linux executions of the new contract checks and of the three managed vectors against the test binary. CI already shows the distinction between validation and execution. `WP01:125–132`; `WP05:125–136`; `.github/workflows/ci.yml:293–308` |
| C10 | **Partial · medium** | T018 now drives rejection and accepted-but-written-late separately and checks one delivery and one stderr line. Its assertions can still pass if the delivered notice omits `deadline` or `conversation`, or if stderr says something different. Assert the contracted content, all four metadata values, and matching stderr text on the delivered notice. `WP04:138–140,160–161`; `WP05:112,124`; `contracts/wake-wait.md:34–41` |
| C11 | Resolved | T018 forces the first conversation read to miss, then saves the session and removes the attempt before lookup. Immediate adoption and the explicit removal check make the final reread observable. `WP04:150–152,175–177` |
| C12 | Resolved | T008 adds a different-operation control, two eligible records of unequal age, a timestamp tie decided by reference, and forced disappearance between listing and reading. `WP02:88–97,108–112` |
| C13 | Resolved | T012 changes each eligibility condition between samples, cancels during the interval, checks configuration precedence on a live fixture, and requires the ordinary request when a session appears. `WP03:108–120` |
| C14 | Resolved | T022 scopes its scan to the new outputs, uses the fixture’s values, excludes the existing enrolment prompt and prohibits echoing a matched value on failure. `WP05:122–124`; `internal/wake/confirm.go:26–32` |
| C15 | **Partial · medium** | T019 now gives local save its own post-reply barrier and times pickup from publication. The plan still says **ready** within one second. After adoption, the client binds and refreshes the session, and readiness can require confirmation and further requests. Apply the one-second bound to pickup and assert readiness separately. `WP05:96–106`; `plan.md:142`; `spec.md:58–60,128`; `internal/wake/supervisor.go:178–195,701–719` |
| C16 | **Partial · medium** | T015 explicitly starts the timer at lock acquisition. A fast retained-file read can still make T018 pass if synchronous startup work prevents the timeout from being observed. In source, timer construction and the goroutine that handles expiry are separate. Hold the reset across the scaled deadline and require timeout from acquisition. `WP04:128–129,158`; `internal/wake/attach.go:75–79,110–119` |
| A1 | Resolved | T011 schema-validates JSON for each state and separately checks human text, command presence and exit code. `WP03:102–104` |

### New findings

| ID | Category | Severity | Location(s) | Failure and correction |
|---|---|---|---|---|
| I9 | Inconsistency | **High** | `plan.md:87–96`; `data-model.md:50–52`; `WP04:119–126,155–157`; `spec.md:162` | The ordered list chooses a reply or tracked deadline before the deadline saved for the same reference. The invariant forbids moving the saved deadline later. Both rules apply if the first process saved a fallback and its replacement learns a later actual deadline, a policy case the spec expressly allows. Make the saved deadline an upper bound on the selected value. Test both values present, including an already-expired saved value. Testing each source in isolation misses this. |
| I10 | Inconsistency | **High** | `data-model.md:17–25,50–52`; `WP02:101–112`; `WP03:114–115`; `WP04:109–112,119–131`; `plan.md:96,166–167` | Two unfinished attempts can match the same conversation and intent. When newer B replaces A, the sole `attach/<C>.wait` file loses A’s deadline while A remains unfinished. If B settles without a session and a replacement `attach` gets a plain conflict, A becomes eligible again with only its fallback. It can wait past its previously saved expiry. Define which reference stays bound, or how its deadline survives replacement. Exercise A→B→A across restart with A’s saved deadline earlier than its fallback. |
| I11 | Inconsistency | Medium | `WP01:99–107`; `WP02:80–86,101–108`; `WP03:95–98`; `internal/cli/attempts.go:152–159`; `internal/platform/client_paths.go:9`; `internal/cli/policycache.go:17–28`; `docs/design/slice-1-contracts/schemas/common.schema.json:1665–1676` | The existing lock-path pattern passes the directory name `attempt-locks` to `stateFile`. An unsafe parent or file can therefore produce `unsafe_location` with `data.role="attempt-locks"` before the probe runs. Status propagates that refusal, but the schema accepts `attempts` and WP01 adds only `attach`. Specify the public role for this error and schema-validate a status response produced from an unsafe **attempt-lock** path. |
| C17 | Coverage | Medium | `.kittify/charter/charter.md:17–18`; `WP01:91–93,113–119,136–141`; `WP03:80–85`; `WP05:116–124` | The malformed-file vector exercises the reader. The valid status vectors exercise the envelope. None compares the five-field file emitted by `attach` with T002’s published schema. A reader and writer that both use the same wrong field name can pass those checks and the secret scan. Assign WP01 a black-box assertion that validates the actual file bytes from a live wait against that schema. |

### Coverage summary

| Requirement key | Assigned | Task IDs or evidence |
|---|---|---|
| FR-001–FR-004, wait, adoption and genuine conflicts | Yes | T007–T008, T013–T014, T018–T019, T022 |
| FR-005–FR-007, deadline, computed state and notification | Yes | T006, T008–T010, T014–T016, T018, T020–T021 |
| FR-008–FR-010, local status, stale waits and contract | Yes | T001–T005, T009–T012, T015, T018, T021 |
| NFR-001–NFR-005, performance, load, secrecy and repeatability | Yes | T002, T012, T014, T017–T019, T022 |
| C-001–C-005, implementation constraints | Yes | T001–T004, T008–T018, T020, T022 |
| C-006, post-D106 base | Verified prerequisite | `plan.md:6`; `tasks.md:149`; source `7796d25c` |
| SC-001–SC-004, measurable outcomes | Yes | T012, T018–T022 |

**Metrics.** All 22 subtasks map to the mission. Of 25 requirements, constraints and success criteria, 24 have direct subtask coverage (96%) and one is satisfied by the verified base. All 17 test-plan rows have a subtask destination. No standalone ambiguity, duplication or critical finding remains. P1 and P16 accounting is complete. C1 and C17 identify the remaining work on P2 contract evidence.

Model: gpt-6.2-astra
