---
affected_files: []
cycle_number: 2
mission_slug: seat-entry-point-01MACZKV
reproduction_command:
reviewed_at: '2026-12-22T08:46:01Z'
reviewer_agent: codex:gpt-6.2-astra:reviewer-renata
wp_id: WP03
---

# WP03 review round 2 — Codex gpt-6.2-astra (high), 2026-12-22, read-only, range 94ad2227..e51db637 (built by Claude Fable 5.2)

VERDICT: CHANGES REQUIRED

### Round‑1 findings

1. **Partially resolved — High.** Both vectors now use `AGENT_BUS_SEAT_CANDIDATE` as the CLI and controller. Plan and publish read a hand-written export file. Inspect and join verify sorted populated lists and omission for an empty list. Attach reads the candidate process’s actual notification. Both candidate branches return before the in-process fixtures. The remaining gap is the republish case: it checks digests and session standing, but never reads the worker’s inbox. A candidate can send a spurious `instruction_changed` while the session stays `current` and still pass. **Fix:** use `message read --conversation example-conversation-3 --kind instruction_changed` and assert zero new notices after the pointer edit and exactly one after the existing instruction-edit control. [Candidate assertion](/home/kgale/src/agent-bus-missionC/.worktrees/seat-entry-point-01MACZKV-lane-c/internal/governance/publish_test.go:781) · [Frozen expectation](/home/kgale/src/agent-bus-missionC/.worktrees/seat-entry-point-01MACZKV-lane-c/docs/design/slice-4-contracts/vectors/seat-entry.json:431) · [Attach assertion](/home/kgale/src/agent-bus-missionC/.worktrees/seat-entry-point-01MACZKV-lane-c/internal/wake/confirm_test.go:263)
2. **Resolved.** The compiler test asserts `request_invalid` for both refusals. An identical second entry yields `duplicate_item` at `/export/repos/1`. The same repo with different paths yields `format` at `/export/repos/1/repo`. D110 describes both accurately, and its row hash matches the freeze pin. [Test cases](/home/kgale/src/agent-bus-missionC/.worktrees/seat-entry-point-01MACZKV-lane-c/internal/governance/source_test.go:184)
3. **Resolved under the lead ruling.** D110 names `internal/membership/acknowledge_test.go`, records the out-of-list grant, states that the assertion followed implementation, and cites the correct ruling. [D110](/home/kgale/src/agent-bus-missionC/.worktrees/seat-entry-point-01MACZKV-lane-c/docs/design/slice-1-contracts/freeze.md:353)
4. **Resolved.** The slice‑4a `entry-attach-pointers` owner row is byte-for-byte identical to `94ad2227`. The only remaining change in that document is the authorized parked-list update. [Owner row](/home/kgale/src/agent-bus-missionC/.worktrees/seat-entry-point-01MACZKV-lane-c/docs/design/slice-4a-contracts/contract-tests.md:88)

### New findings

- **Medium — The `invalid` case depends on an earlier subtest.** All three cases share one bus. `invalid` begins by inspecting a policy that a sibling published. Selecting `invalid` alone leaves it without a policy and it fails before exercising any refusal. Give each named case its own fixture and publish a known baseline inside `invalid`. [Shared setup](/home/kgale/src/agent-bus-missionC/.worktrees/seat-entry-point-01MACZKV-lane-c/internal/governance/publish_test.go:713) · [Dependent read](/home/kgale/src/agent-bus-missionC/.worktrees/seat-entry-point-01MACZKV-lane-c/internal/governance/publish_test.go:795)
- **Low — The role-digest comparison can pass with two missing values.** `DeepEqual` accepts two absent `roles` lists, or matching rows with empty digests. Require a `worker` row with a nonempty digest in the first plan before comparing plans. [Role-digest assertion](/home/kgale/src/agent-bus-missionC/.worktrees/seat-entry-point-01MACZKV-lane-c/internal/governance/publish_test.go:778)
- **Low — The two bus fixtures duplicate 127 lines verbatim.** Both close an ephemeral listener before the controller binds, leaving a small startup race. Both also use unbounded `cmd.Output()`, so a stalled CLI call can outlast the readiness deadline. No such failure appears in the supplied evidence. When ownership permits, share the fixture and bound its client calls with a context. [Governance fixture](/home/kgale/src/agent-bus-missionC/.worktrees/seat-entry-point-01MACZKV-lane-c/internal/governance/publish_test.go:815) · [Wake fixture](/home/kgale/src/agent-bus-missionC/.worktrees/seat-entry-point-01MACZKV-lane-c/internal/wake/confirm_test.go:268)

### Verification

The four saved Linux logs show both named vectors failing in the old runs and passing in the corrected runs. The old logs report only the hosted driver failure, so they do not establish which assertion fired. The corrected logs still list 16 other slice‑4 failures and four other slice‑4a failures. The client honors the supplied XDG paths across platforms. Native macOS and Windows execution remains unverified here.

I checked `94ad2227..e51db637` read-only. Round 2 changed three Go test files, two contract documents, and one pin. `ci.yml` has no base-to-tip diff. I independently verified `git diff --check`. Formatting, build, vet, cross-builds, `go test ./...`, and hygiene are the orchestrator’s reported results.

**Anti-pattern checklist:** Dead code **PASS** · Synthetic fixture **PASS** · Silent empty return **PASS** · FR coverage **FAIL** for the missing candidate inbox assertion · Frozen surface **PASS** · Locked decision **PASS** · Shared-file ownership **PASS** under the recorded grants · Production fragility **N/A** for round 2.