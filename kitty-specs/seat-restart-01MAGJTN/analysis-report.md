---
schema_version: 1
artifact_type: spec-kitty.analysis-report
command: /spec-kitty.analyze
mission_slug: seat-restart-01MAGJTN
mission_id: 01MAGJTNNSDCY4V9P21JFNXANT
generated_at: '2026-12-23T13:45:09.783616+00:00'
analyzer_agent: unknown
input_artifacts:
  spec.md:
    path: .worktrees/seat-restart-01MAGJTN-coord/kitty-specs/seat-restart-01MAGJTN/spec.md
    sha256: bac0eae3328ca5d513430f860a17d4dba510d6c7039ffc18d6f4e3347bc353ec
  plan.md:
    path: .worktrees/seat-restart-01MAGJTN-coord/kitty-specs/seat-restart-01MAGJTN/plan.md
    sha256: 4f34568ccaf7e27b74dc6807671557578c11ca2fba626575aeed7f5d3c684f5a
  tasks.md:
    path: .worktrees/seat-restart-01MAGJTN-coord/kitty-specs/seat-restart-01MAGJTN/tasks.md
    sha256: 9115c784b8a4436167b7b6992012b0ea6aecc29724d8a9e4055b6fc7e5c5e777
  charter:
    path: .kittify/charter/charter.yaml
    sha256: 3a47b6a5c540ca69c8052e6ace7d07666a3f5042e8eeda78794cb91f8ed75e79
verdict: ready
issue_counts:
  low: 3
  medium: 0
  high: 0
  critical: 0
  info: 0
findings:
- id: I13
  severity: low
  category: inconsistency
  summary: WP03 still asks for retired-resume-slot-taken to come back green in entry-restart, and WP05 DoD and T026 still say seat-entry vectors green, but the analysis-2 fold keeps every entry-restart case red until WP06.
- id: I14
  severity: low
  category: inconsistency
  summary: 'Residual stale summaries: WP01 Reviewer guidance and DoD say pending markers name WP02 to WP05 (now WP06 for entry-restart), and tasks.md index rows T010, T016, T020 and T026 still say remove markers.'
- id: I15
  severity: low
  category: underspecification
  summary: release-to-away now lives in slice-1 session-away.json, whose 31 vectors use only heartbeat, clock and server actions and no seat or launch setup; no slice-1 vector uses session.stop or seat.start, so the case needs seat reservation setup the file does not use today.
---

## Specification Analysis Report (pass 3)

Read-only. Fold d39d90bf, finalize 950a2a06. Accepted context unchanged.

### Findings

| ID | Category | Severity | Location(s) | Summary | Recommendation |
|----|----------|----------|-------------|---------|----------------|
| I13 | Inconsistency | LOW | WP03 T016 second bullet; WP05 T026 and DoD "cli-start and seat-entry vectors green" | The fold keeps all `entry-restart` cases "Expected red until WP06.", with WP02 and WP03 proving theirs by named unit tests. WP03 still says to bring `retired-resume-slot-taken` back green in the vector, and WP05 still says seat-entry vectors green (the DoD exception sentence follows it). | Say `retired-resume-slot-taken` is proved by its Go test and stays red until WP06. |
| I14 | Inconsistency | LOW | WP01 Reviewer guidance and DoD ("markers name WP02 to WP05"); tasks.md T010, T016, T020, T026 and WP01 independent test | Summary text still describes the pre-fold marker flow. The amended task bodies are right. | Optional wording fix. |
| I15 | Underspecification | LOW | WP01 T004; `slice-1-contracts/vectors/session-away.json` | The file exists, and WP01 is its only owner in every WP's owned_files and in lanes.json (lane-a). But `release-to-away` needs a seat with a reservation, a bound live session, a launch proof and a `session.stop` with `release: "restart"`. The file's actions are `schedule`, `set_time`, `wait`, `heartbeat_stop`, `server_*`, `approve_intent`, `write_cli_state`; slice-4 `hosted.json` is the only vector set that posts `/v1/session/stop`. The harness may need a seat setup action. | Say which setup the case uses (for example the `seated_workspace` chain, or a Go-driven check) or fall back to the `entry-restart` case. Builder can resolve it; not blocking. |

### Resolution of the previous findings

| Prev | Status | Evidence |
|------|--------|----------|
| I2 | Resolved (residue I13) | Every `entry-restart` case is marked red until WP06; WP02 and WP03 prove theirs with named unit tests; `release-to-away` turns green in WP02; WP06 scope says the driver asserts the server side and WP05's tests plus vectors pin the CLI side. WP04's markers are on slice-1 attach vectors, not on the driver, so removing them there is sound. |
| I7 | Resolved | `conversation_ref` now named in WP01 T002. Remaining line drift accepted by the fold; it never blocks a build. |
| I8 | Resolved | plan.md AD-3 (line 58) and AD-7 (line 72) carry dated analysis-2 amendments matching `release: "restart"` and the registry decision. |
| I9 | Resolved | Superseded bullets marked "Superseded", the Risks line rewritten to name the two exceptions, T002 catalogue bullet marked, mission C note numbers left alone by instruction. |
| I10 | Partly resolved | `session-away.json` named, owned by WP01 only (checked all six owned_files lists and lane-a write_scope), exists; the case's setup is the new question I15. |
| I11 | Resolved | WP02 and WP03 name the closed Go shapes (`seat_evidence.go` about line 26, `seats.go` about line 48), both owned. |
| I12 | Resolved | WP01 to WP05 DoD list the two allowed reds (cap delta, noted pending cases). |

### Ownership check

No file in more than one WP. WP02 and WP03 edit WP01-owned vector markers out of map (the existing recorded-edit rule covers it). `lanes.json` write scopes were recomputed and lane-a includes `session-away.json`.

### Metrics

- Requirements 15 (3 deferred), tasks 30, coverage 100%.
- Critical 0, high 0, medium 0, low 3. Verdict computed: ready.
- Previous I2, I7 to I12: 6 resolved, 1 partly resolved (I10); 3 new low.
