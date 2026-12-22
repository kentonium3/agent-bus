---
schema_version: 1
artifact_type: spec-kitty.analysis-report
command: /spec-kitty.analyze
mission_slug: attach-adopt-race-01MADDFZ
mission_id: 01MADDFZ9YS005PYKBECJJV55K
generated_at: '2026-12-22T03:10:01.880287+00:00'
analyzer_agent: unknown
input_artifacts:
  spec.md:
    path: .worktrees/attach-adopt-race-01MADDFZ-coord/kitty-specs/attach-adopt-race-01MADDFZ/spec.md
    sha256: ae133b3f25317c79fe3dd288502861cd52089a7b64979c596ac597e209134936
  plan.md:
    path: .worktrees/attach-adopt-race-01MADDFZ-coord/kitty-specs/attach-adopt-race-01MADDFZ/plan.md
    sha256: 753e608ee0eda039cbb4d64f3a1e210e14d689fbefd5e46732ba64a04aa6a8eb
  tasks.md:
    path: .worktrees/attach-adopt-race-01MADDFZ-coord/kitty-specs/attach-adopt-race-01MADDFZ/tasks.md
    sha256: 87ffa3d87384b9fe19576bfe1210c5dc68d9651fdb660bb3a505e26ba1ee4f19
  charter:
    path: .kittify/charter/charter.yaml
    sha256: 3a47b6a5c540ca69c8052e6ace7d07666a3f5042e8eeda78794cb91f8ed75e79
verdict: blocked
issue_counts:
  high: 8
  low: 1
  critical: 2
  medium: 15
  info: 0
findings:
- id: C1
  severity: critical
  category: charter
  summary: WP01 permits deferring contract coverage until WP05, contrary to P2, FR-010 and the literal-vector gates.
- id: I1
  severity: high
  category: inconsistency
  summary: WP02 cannot implement the noncreating lock probe through the platform files it owns.
- id: I2
  severity: high
  category: inconsistency
  summary: WP02 supplies the newest matching attempt, while WP03 must inspect the exact attempt named by the wait file.
- id: I3
  severity: high
  category: inconsistency
  summary: WP03 can combine free-lock observations from two different attempts and prematurely advise replay.
- id: I4
  severity: high
  category: inconsistency
  summary: WP04 can exit on first observing an expired deadline before preserving it for restart.
- id: I5
  severity: high
  category: inconsistency
  summary: WP05 requires a replacement attach to reuse a nonce it never displayed.
- id: I6
  severity: high
  category: inconsistency
  summary: WP05 requires state_conflict from every disabled-wait control, although the joined-B case can return choice_required.
- id: C3
  severity: high
  category: coverage
  summary: WP01's checklist omits the separately embedded wake.status schema and the exact slice 4a active-vector list.
- id: C4
  severity: high
  category: coverage
  summary: The named HTTP interceptor runs too late to establish the joined-B race, and its completion marker precedes client receipt.
- id: C2
  severity: critical
  category: charter
  summary: The plan declares charter alignment without the design accounting required by P1 and P16.
- id: I7
  severity: medium
  category: inconsistency
  summary: The spec says the wait file stores the computed state, while the ruled data model forbids storing it.
- id: I8
  severity: medium
  category: inconsistency
  summary: The plan and task graph give opposite dependency orders for attach and wait-status integration.
- id: U1
  severity: medium
  category: underspecification
  summary: Wait-file reactivation and cleanup after settlement outside the wait loop lack explicit owners and tests.
- id: C5
  severity: medium
  category: coverage
  summary: T019 does not cover the full set of previously failing scenarios counted by SC-001.
- id: C6
  severity: medium
  category: coverage
  summary: WP05's review requires an end-to-end restart-after-expiry test that its subtasks omit.
- id: C7
  severity: medium
  category: coverage
  summary: The named acceptance helpers exercise neither abrupt process death nor CLI argument dispatch.
- id: C8
  severity: medium
  category: coverage
  summary: The conflict guards omit the unchanged terminal report and the expiry-specific replay text on both outputs.
- id: C9
  severity: medium
  category: coverage
  summary: The listed commands do not repeat all new tests twenty times or record the three-platform PR result.
- id: C10
  severity: medium
  category: coverage
  summary: The notification tests do not distinguish a rejected write from an accepted write that completes late.
- id: C11
  severity: medium
  category: coverage
  summary: T018 does not force the save-and-settle interleaving needed to test the final conversation reread.
- id: C12
  severity: medium
  category: coverage
  summary: T008's test list does not establish every filter condition or the newest-record tie-break.
- id: C13
  severity: medium
  category: coverage
  summary: T012 tests most status conditions only on entry, leaving second-pass validation and configuration precedence unproved.
- id: C14
  severity: medium
  category: coverage
  summary: T022's unqualified notification scan includes the pre-existing enrollment prompt that intentionally carries a nonce.
- id: C15
  severity: medium
  category: coverage
  summary: The named readiness helper does not measure one second from publication of the saved session.
- id: C16
  severity: medium
  category: coverage
  summary: WP04 does not protect the D106 timer origin when it inserts wait-file I/O after acquiring the conversation lock.
- id: A1
  severity: low
  category: ambiguity
  summary: T011 can be read as requiring human-readable prose to validate against a JSON Schema.
---

## Specification Analysis Report

**Blocked before implementation.** The first package can satisfy its written fallback and still fail contract validation. The second lacks ownership of the platform code needed for its lock probe. Two WP05 acceptance criteria would reject behavior that is correct on the pinned source.

Mission `attach-adopt-race-01MADDFZ` was checked by static inspection against `7796d25c63a057a97ab99ccfd934876a54ea8f4c`. No file was edited, test or Spec Kitty command run, installed agent-bus binary invoked, live bus contacted, or real credential file opened. Statements about test failures below describe source-level expectations.

In the locations column, `WP01` through `WP05` denote the corresponding mission `tasks/WP*.md` files. `charter.md` denotes `.kittify/charter/charter.md`. Source paths are relative to the repository root.

| ID | Category | Severity | Location(s) | Summary | Recommendation |
|---|---|---|---|---|---|
| C1 | Charter | CRITICAL | `WP01:99`, `WP01:113–117`, `spec.md:122`, `plan.md:103–105`, `charter.md:17–18`, `internal/contracttest/validate/coverage.go:64–67,87–103`, `internal/contracttest/gates/delegation_test.go:83–91` | T005 permits omitting either or both state vectors and pointing to a future Go test. FR-010 and the plan require vectors for both states. Slice 1 also requires coverage or delegation for the new catalogue code. Slice 4a needs literal CLI coverage for `acknowledgement_unsettled` and the newly admitted `record_corrupt`. A prose reference satisfies neither validator. | Keep both state vectors and cover the corrupt-record response. For vectors owned by slice 4a, add the slice 1 catalogue delegation and validate both packages. If the harness cannot express a required state, resolve that conflict in WP01 before behavior implementation. |
| I1 | Inconsistency | HIGH | `WP02:24–30,72,78–84`, `internal/platform/lock.go:8–14`, `internal/platform/lock_unix.go:14–34`, `internal/platform/lock_windows.go:14–29`, `internal/platform/lock_timeout.go:33–40` | The common lock API accepts a path. Both OS implementations reopen it through `openLockFile`, which creates a missing file. Checking existence before calling `LockWithin` still allows creation if settlement removes the lock between the check and the open. | Give WP02 ownership of both OS lock files. Probe the existing opened handle and distinguish missing, contention and other errors on both platforms. |
| I2 | Inconsistency | HIGH | `WP02:97–106`, `WP03:92–99`, `data-model.md:22–25`, `plan.md:94–95`, `internal/cli/attempts.go:85–113`, `internal/cli/bearers.go:205–223` | The wait file supplies an attempt reference. WP02's advertised lookup takes an intent and selects the newest match. A newer attempt for the same intent can hide the referenced attempt or supply a different lock and replay command. `ReadConversation` also exposes only one pending intent. | Have T010 read the exact reference, validate its operation, state, origin, conversation and body intent, and match that intent to the profile's pending entry. The private `readAttempt(ref)` is already available inside WP03's package. Test two matching references with different lock states. |
| I3 | Inconsistency | HIGH | `WP03:94–99,111`, `WP04:136`, `plan.md:31,69,97`, `data-model.md:33–37` | Status can see A free, then B free one second later. Every listed condition can hold for B even though B has had only one free observation. WP04 explicitly resets on a different record. The plan assigns this decision to one function, but no subtask delivers it to both callers. | Assign the shared state decision to WP03 for consumption by WP04. Bind free observations to the same reference and restart sampling when it changes. Test replacement between probes and check that no replay command is issued for B after its first sample. |
| I4 | Inconsistency | HIGH | `WP04:109–112,119–130`, `plan.md:64–68,75–84,155`, `data-model.md:50–52` | The ordered loop exits on expiry before its file-write step. If the first matching read already has an expired intent deadline, no file need exist. A restart receiving a plain conflict can then use `created_at + 1800s` and begin a second wait. The same ordering can lose a newly learned earlier deadline. | Preserve the effective deadline for the unfinished reference on the expiry path with `waiting=false`. Test an already-expired first observation followed by a restart whose fallback is still in the future. |
| I5 | Inconsistency | HIGH | `WP05:89–95`, `spec.md:60,114`, `plan.md:130–134`, `internal/wake/supervisor.go:384,688–719`, `internal/wake/confirm.go:39–63` | T019 requires every case to end with the same nonce and readiness. A replacement process that starts after commit has never displayed the predecessor's nonce. The same distinction matters when B commits before the running attach presents B's instructions. Confirmation belongs to the process that presented the challenge. | Require nonce preservation when that attach displayed it. For restart, prove the replacement survives the grace period and adopts the session. Exercise its normal confirmation path when needed. |
| I6 | Inconsistency | HIGH | `WP05:93–97,126`, `internal/membership/join.go:244–253`, `internal/wake/supervisor.go:465–475,590–599` | T019 requires every disabled-wait control to fail with `state_conflict`. A stale pin for A can receive `choice_required` naming joined B. The old branch returns that original reply. `forbidden` with capability `base` is another accepted conflict form. | Assert the original reply for each fixture and the common failure that matters: attach exits before the withheld save. |
| C3 | Coverage | HIGH | `WP01:83–87,97–107,117`, `internal/wake/tools.go:561,568`, `internal/wake/tools_test.go:152–177`, `internal/contracttest/gates/active_ids_test.go:15–16,100–105`, `docs/design/slice-4a-contracts/contract-tests.md:4` | The checklist names the embedded envelope. Wake also embeds the entire CLI `wake.status` response separately and checks it against the contract. Slice 4a checks its exact active ID list and documents a fixed total of 34. The registry histogram named in T005 reads slice 1 only. | Update both embedded documents, the bundle golden, the slice 4a active-ID list and its documented total. Include `attach` in the actual refusal-role enum at `docs/design/slice-1-contracts/schemas/common.schema.json:1665–1676`. These files are within WP01's map. |
| C4 | Coverage | HIGH | `WP05:66,85–97`, `plan.md:119–126,133–134`, `internal/api/attach_acceptance_test.go:250–252,266–287,509–520`, `internal/wake/supervisor.go:633–645` | The fixture's `intercept` runs after the real handler has computed A's response. Holding that response while B commits cannot make it name joined B. The fixture also marks a join complete before writing the response to the client. Timing the old grace from that marker can release the save before attach has processed the conflict. | Add a pre-handler barrier for A in the owned fixture. Let B commit, release A, and assert the returned intent and state. Establish client-side receipt and survival past the old grace with no saved session before releasing B's reply or save. |
| C2 | Charter | CRITICAL | `charter.md:10–18,52–53`, `plan.md:24–38,188–190`, `quickstart.md:11–15` | The charter requires designs to classify agent-facing steps, estimate their token cost and track a deletion budget against the predecessor. The plan's charter check describes who computes the command but supplies neither accounting item. | Record the classification and estimate for reading status and acting on the replay command. State the deletion budget, including zero if applicable. This is a documentation correction to the accepted design. |
| I7 | Inconsistency | MEDIUM | `spec.md:148`, `data-model.md:19–27`, `WP01:93` | The spec says the file holds `saving` or `needs_action`. The five-field schema holds `waiting` and computes those states from current observations. An implementer following the spec literally adds an invalid sixth field. | Correct the spec's entity description to match the ruled data model. |
| I8 | Inconsistency | MEDIUM | `plan.md:210–224`, `tasks.md:95–97,119–121`, `WP03:57` | The concern map makes status depend on the attach loop. The task graph delivers file/status functions in WP03 and makes the attach writer depend on them in WP04. WP03's hand-built fixture makes the task order feasible. | Update the concern map to distinguish the WP03 file/status API, the WP04 writer, and WP05 integration. Keep the executable dependency graph acyclic. |
| U1 | Underspecification | MEDIUM | `WP04:109–112,128–130`, `plan.md:84`, `internal/cli/attempts.go:492–513`, `internal/wake/supervisor.go:92–103` | Startup clears `waiting`. On resuming the same reference and deadline, a change check limited to those two fields can leave it false. Conversely, a session can be adopted before settlement removes the attempt, or replay can settle it while attach is absent. A later attach with a saved session bypasses the join loop. | Treat a `waiting` transition as a write. Assign attach a cleanup check for the finished reference, including on startup. Test reactivation with an unchanged deadline and cleanup after offline settlement. |
| C5 | Coverage | MEDIUM | `spec.md:58–59,154`, `research.md:40–43`, `WP05:85–95`, `internal/api/attach_acceptance_test.go:917,936,975,1076` | SC-001 measures all scenarios previously observed failing. R7 identifies three under delayed reply and four under delayed save, including `slot_loss_and_same_scope_offer` for save. Generic CLI/tool delay cases do not establish that denominator. | Parameterize or map the seven recorded scenario/delay combinations. Use the 2.5-second logical delay, with event barriers and a disabled-wait control. |
| C6 | Coverage | MEDIUM | `plan.md:135,152–155`, `WP04:152`, `WP05:91,105,137–142` | WP04 assigns restart tests at the wake level. WP05's reviewer requires end-to-end evidence, but T021 only checks that status disappears. Deleting the file at expiry would pass that assertion while violating the lead's restart ruling. | In T021, restart after provider exit and immediately after expiry with the attempt still unfinished. Make the saved deadline differ from the fallback and inspect the replacement process's result. |
| C7 | Coverage | MEDIUM | `WP05:66,89,99–105`, `internal/api/attach_acceptance_test.go:381–394,410–420,589–595` | The named `acknowledge` helper calls the client directly. `startAttach` runs a goroutine, and `stop` closes stdin gracefully. Those helpers cannot establish CLI argument handling, abrupt process death, or OS release of the dead process's lock. | Add child modes to the owned test fixture for the death cases. Kill the relevant child after witnessing commit or a live wait. Run the returned replay command through the real CLI argument parser in the temporary profile. |
| C8 | Coverage | MEDIUM | `spec.md:74,115,117`, `contracts/wake-wait.md:43–45`, `WP04:132,149,152`, `WP05:109`, `internal/wake/attach.go:188–201` | The no-record guards assert code and timing. They would pass if every `state_conflict` acquired the expiry-specific replay text. The deadline-source tests also do not explicitly require the command on both terminal outputs. | Compare original channel content, metadata and stderr for all three no-record forms. On wait expiry, require the exact replay command in the terminal notification and diagnostic. |
| C9 | Coverage | MEDIUM | `spec.md:132`, `plan.md:148`, `quickstart.md:5–10`, `WP01:119–124`, `WP02:110–115`, `WP05:109–121`, `.github/workflows/ci.yml:23–39` | T022 states the whole-mission repeat requirement, but its command repeats only API tests. The listed WP02 commands run platform once and selected CLI tests three times. Windows cross-vet also cannot establish the required PR test result. | Give T022 selectors covering every new test across platform, CLI, wake, contract and API. Record 20 consecutive Linux passes and the Linux, macOS and Windows PR results separately. |
| C10 | Coverage | MEDIUM | `plan.md:69–73,141`, `WP04:136–138,154`, `internal/wake/mcp.go:57–73` | A provider that stops reading tests pickup latency. It does not distinguish a line the writer rejected from one it accepted but could not finish before timeout. Retrying both can duplicate the notice when reading resumes. | Drive both `post` outcomes. Assert retry after rejection, exactly one delivered line after late completion, one stderr notice, and the contract's content and metadata. |
| C11 | Coverage | MEDIUM | `spec.md:101`, `plan.md:64–71`, `WP04:109–110,146–153,170`, `internal/cli/attempts.go:492–513` | The stated late-save test can see the session on the next ordinary poll. It does not guarantee that removing the final reread fails, as WP04's definition of done requires. | Force the first conversation read to return empty, publish the session and settle the attempt before lookup returns empty, then require immediate adoption. |
| C12 | Coverage | MEDIUM | `WP02:88–95,99–108,122`, `internal/cli/enroll_recover.go:39–52` | The definition of done requires a test for every filter. The list lacks an otherwise matching record for a different operation. Its old/new-intent case also cannot prove the ordering of two eligible records, especially the reference tie-break. | Add a valid non-acknowledgement control, two eligible records of different ages, and two with identical `created_at`. Force the listed disappearance between directory listing and read. |
| C13 | Coverage | MEDIUM | `plan.md:88–97`, `WP03:88–99,105–115`, `internal/cli/config.go:148–161`, `internal/cli/attempts.go:305–314` | Most negative status fixtures remove a condition before the first check. They pass if the second check repeats only lock and session. Missing configuration and missing session also produce the same code through different paths. | Change each eligibility condition between free samples, cancel during the interval, and test missing or unreadable configuration against an otherwise live fixture. Assert the saved-session case takes the normal request path. |
| C14 | Coverage | MEDIUM | `spec.md:131`, `plan.md:145`, `WP05:111`, `internal/wake/confirm.go:26–32`, `internal/api/attach_acceptance_test.go:579–585` | Scanning *every* channel notification for the fixture's actual nonce fails on the enrollment prompt, which intentionally displays it. Planting unrelated values instead can make the check pass without exercising a leak. | Use the fixture's actual synthetic values and scan the new wait notification, status outputs, wait file and expiry diagnostics. Keep assertions from printing the matched value. |
| C15 | Coverage | MEDIUM | `spec.md:128`, `plan.md:130–131`, `WP05:66,87–95`, `internal/api/attach_acceptance_test.go:598–606,630–646` | `mintReady` starts its readiness budget before acknowledgement and includes two transport budgets plus the observation interval. It cannot prove pickup within one second of the local save. Holding the HTTP response also does not independently exercise a stalled local save. | Witness local publication, use that instant for the one-second check, and give the save-delay case its own barrier after the reply. Keep a separate generous timeout for fixture failure. |
| C16 | Coverage | MEDIUM | `spec.md:142`, `WP04:77,128`, `internal/wake/attach.go:64–77` | The existing handshake timer starts immediately after lock acquisition. Inserting wait-file reset I/O before starting the timer would extend D106 by the duration of that I/O. The test list does not protect this ordering. | Start or anchor the handshake deadline at acquisition, then reset the file. Exercise startup with a retained wait file and verify the original bound. |
| A1 | Ambiguity | LOW | `WP03:101–103`, `internal/cli/render.go:141–161,172–186` | “Validate both against the WP01 schema” follows a reference to human output and JSON. The human renderer emits prose, structured data and a command. It already supports this refusal shape. | Schema-validate JSON for both **states**. Assert human text, command presence or absence, and exit code separately. T011 can use the existing renderer within the current ownership map. |

### Coverage Summary Table

“Has task” records assignment. The findings identify where an assigned test can pass for the wrong reason or reject the correct result.

| Requirement Key | Has Task? | Task IDs | Notes |
|---|---|---|---|
| FR-001 — wait on own unfinished acknowledgement | Yes | T008, T013–T014, T018–T019 | The in-flight B case needs the event ordering in C4. |
| FR-002 — adopt in the same process | Yes | T014, T018–T019 | Preserve the nonce displayed by that process. See I5. |
| FR-003 — real conflicts unchanged | Yes | T013–T014, T018, T022 | Original reply and terminal output need separate assertions. |
| FR-004 — match conversation and intent | Yes | T007–T008, T013, T018–T019, T022 | Newest-match and exact-reference reads serve different consumers. |
| FR-005 — bound by intent expiry | Yes | T015, T018–T019 | First-observed expiry and restart are exposed by I4 and C6. |
| FR-006 — distinguish saving from needs action | Yes | T006, T008, T010, T016, T018 | I1 and I3 affect implementation. |
| FR-007 — notify once with exact command | Yes | T016, T018, T020 | C10 covers accepted-but-unwritten delivery. |
| FR-008 — show the local wait | Yes | T001, T003, T005, T009–T012, T021 | Exact record and profile must survive both checks. |
| FR-009 — suppress stale waits | Yes | T009–T010, T012, T015, T018, T021 | U1, C6 and C13 distinguish retention, visibility and cleanup. |
| FR-010 — freeze the contract under D113 | Yes | T001–T005 | C1 and C3 block the contract package as written. |
| NFR-001 — pickup within one second | Yes | T014, T017–T019 | C15 identifies the required measurement origin. |
| NFR-002 — prompt genuine conflicts | Yes | T014, T018, T022 | Measure from receipt of each conflict form. |
| NFR-003 — zero bus requests while waiting | Yes | T014, T018, T022 | Count attach requests between confirmed wait entry and release. |
| NFR-004 — no secrets in new outputs | Yes | T002, T012, T022 | C14 defines the output boundary. |
| NFR-005 — deterministic tests and platform checks | Yes | T017, T022 | C9 identifies missing verification commands and evidence. |
| C-001 — no server change | Yes | T001, T003–T004, T014 | Keep the new local code outside the inbound server-response allowlist. |
| C-002 — no autonomous acknowledgement | Yes | T008, T014, T016, T020, T022 | Recovery is initiated by the caller running the returned command. |
| C-003 — mechanical state and next step | Yes | T001, T003–T004, T010–T011, T015–T016 | Check null command for `saving` and the exact command for `needs_action`. |
| C-004 — private local record | Yes | T002, T009, T012 | Schema, strict read, owner-only write and secret checks are assigned. |
| C-005 — preserve the D106 handshake bound | Yes | T004, T015, T017 | C16 covers startup ordering. |
| C-006 — use the post-D106 base | No subtask | — | Satisfied as a prerequisite at `7796d25c`, explicitly recorded in `plan.md:6` and `tasks.md:149`. |
| SC-001 — all previously failing scenarios reach ready | Yes | T019 | C5 identifies the missing scenario-by-delay matrix. |
| SC-002 — recover with one command and zero restarts | Yes | T020 | C7 distinguishes the real recovery command and process-death path. |
| SC-003 — visible during the wait and absent afterward | Yes | T012, T021 | Require a positive observation on the same fixture before each absence check. |
| SC-004 — no real conflict takes longer | Yes | T018, T022 | Pair each guard with its positive fixture and original reply form. |

All 17 test-plan rows have a subtask destination. In `plan.md:130–146` order, rows 130–134 map to T018/T019, row 135 to T015/T018, rows 136–139 to T008/T018/T022 as applicable, row 140 to T015/T018, row 141 to T016/T018/T020, row 142 to T020, row 143 to T012/T021, row 144 to T009/T012/T018/T021, row 145 to T012/T018/T022, and row 146 to T006. C6 identifies the additional end-to-end evidence required by the review brief.

### Charter Alignment Issues

C1 concerns P2's contract-before-implementation gate. C2 concerns mandatory design accounting under P1 and P16. I3 identifies the missing delivery point for the single state decision promised in the plan's P4 check. All five WP reviewer briefs retain the lead's two priority checks.

### Unmapped Tasks

None. All 22 subtasks support a requirement, constraint or success criterion.

### Metrics

| Metric | Result |
|---|---:|
| Total requirements, constraints and success criteria | 25 |
| Total subtasks | 22 |
| Direct subtask coverage | 24/25 (96%) |
| Coverage including the verified base prerequisite | 25/25 (100%) |
| Ambiguity count | 1 |
| Duplication count | 0 |
| Critical issues | 2 |

Model: gpt-6.2-astra
