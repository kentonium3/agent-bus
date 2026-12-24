---
schema_version: 1
artifact_type: spec-kitty.analysis-report
command: /spec-kitty.analyze
mission_slug: seat-adoption-01MAHM91
mission_id: 01MAHM91Z4N0FBPT1SARV36PMZ
generated_at: '2026-12-24T05:23:22.192540+00:00'
analyzer_agent: unknown
input_artifacts:
  spec.md:
    path: .worktrees/seat-adoption-01MAHM91-coord/kitty-specs/seat-adoption-01MAHM91/spec.md
    sha256: 49ab153180cb6aec692c1e51db88ac506f03d5b526399a8243ee633b13619c24
  plan.md:
    path: .worktrees/seat-adoption-01MAHM91-coord/kitty-specs/seat-adoption-01MAHM91/plan.md
    sha256: d5532d925e9080352419a29b8d27f86efdaaf333dadc24550868479c18a85974
  tasks.md:
    path: .worktrees/seat-adoption-01MAHM91-coord/kitty-specs/seat-adoption-01MAHM91/tasks.md
    sha256: 51676655c6f7f3e3041c464c1f6552ff3993cc60e227c98fa666cf28cda583ca
  charter:
    path: .kittify/charter/charter.yaml
    sha256: 3a47b6a5c540ca69c8052e6ace7d07666a3f5042e8eeda78794cb91f8ed75e79
verdict: ready
issue_counts:
  high: 0
  medium: 0
  critical: 0
  low: 4
  info: 0
findings:
- id: C2
  severity: low
  category: underspecification
  summary: WP10 step 6's live 64-hex scan catches a leaked bearer digest but not a raw bearer, because bearers are base64url; the raw-bearer evidence is WP09's TestAdoptionSecretScan, as the step now says.
- id: F4
  severity: low
  category: inconsistency
  summary: Plan IC-06 names docs/collaboration.md as the guide, but WP09 owns docs/deployment.md and docs/concepts.md.
- id: F6
  severity: low
  category: inconsistency
  summary: "Two code paths write provision.json: install's seatProvision (WP07) and cli adopt_start.go's raw read-modify-write of outcome (WP08)."
- id: B1
  severity: low
  category: ambiguity
  summary: "acceptance-matrix.json holds template placeholders ('TODO: replace with a real acceptance criterion') and lists FR rows only, with no NFR or SC rows."
---

## Specification Analysis Report

Mission `seat-adoption-01MAHM91` (kentonium3/agent-bus#338), second pass. It runs against the artifacts as edited by the analyze fold of 2026-12-24 (each edit is marked "(analyze fold, 2026-12-24)"). Inputs: spec.md (unchanged, with the FR-006 amendment and the C-003 scope decision), plan.md, research.md, data-model.md, contracts/contract-deltas.md, quickstart.md, tasks.md, WP01 to WP10, and the charter. The code base is main b00198d5, used only to check that cited files and components exist.

Settled decisions are not raised as findings: credential design R with the narrow C-003 scope (#352 parked), always `--provider-exited`, store format 8 provisional (8 or 9) kept in one place, freeze row D122, departure first for adopt-marked seats only as a D122 amendment of D121 (two tests), the refusal of a `seat add --provider-exited` rerun on a pending adoption, and WP10 normalised to code_change. No artifact contradicts any of them.

Review bar applied: fix a finding only if normal operation can reach it, or if it loses data, kills a live provider, or overwrites a conversation or credential. Everything else is a one-line known limit.

**Resolved since the first pass** (the first draft's IDs):
- **E1:** WP04 now has `source-continuity-rejoin`, also listed in WP01's `adopt-server` cases.
- **E2:** each refusal now has one owning case, also listed in WP01's vector table: (a) WP06 `no-source-entry`; (b) WP04 `not-operator`; (c) WP07 `workspace-path-missing`; (d) WP08 `flag-refused-launch-record`.
- **C1:** WP10 step 6 now opens no credential file and checks every 64-hex hit against the digests the CLI prints. The quickstart drops the publication hook from the live steps, noting that Go tests cover it, and both name WP09's `TestAdoptionSecretScan` as the full bearer scan.
- **F1:** data-model.md has a "Credential-state names across surfaces" table, and CD-5 cites it.
- **F2:** the plan's "Needs a lead ruling", data-model:39, R-4 and the CD-4 revision now cite ruling m-ca2lecsvexxvf86hi0odusjpbg. A new plan line says the spec's "unchanged" assumption is superseded by that ruling and by WP05's widening.
- **F3:** plan:20 is marked decided, and the quickstart's literal-C-003 branch now points at #352.
- **F5:** WP01 T001.3 now names WP04 (`seatView`).
- **F7:** the data-model invariant is qualified with "except KL-11".

| ID | Category | Severity | Location(s) | Summary | Recommendation |
|----|----------|----------|-------------|---------|----------------|
| C2 | Underspecification | LOW | WP10 T051 step 6; quickstart step 6 (fold line); `internal/identity/reset.go:89` | The live check flags any 64-hex string that isn't a digest the CLI printed. That catches a leaked `bearer_sha256` (the server's lookup key) or another unexplained digest, but bearers are base64url strings, so a leaked raw bearer would not match. The step states that the full bearer scan is WP09's `TestAdoptionSecretScan`, so the requirement stays tested. This affects the live evidence only. | One-line known limit: the live scan covers digests, and raw bearers are WP09's test. Optionally widen the pattern to the bearer alphabet and length in the counting script. |
| F4 | Inconsistency | LOW | plan.md IC-06; WP09 owned_files, T047 | The plan names `docs/collaboration.md` as the guide, but WP09 edits `docs/deployment.md` and `docs/concepts.md` instead. All three exist at b00198d5. | Left as is by coordinator decision; align IC-06 with WP09 at the next plan touch. |
| F6 | Inconsistency | LOW | WP07 T034; WP08 T040 | Two writers of `provision.json` in two packages, both under the same provision lock inside the client binary. This is not counted as a P3 conflict, because the client component owns its local checkpoint (plan Charter Check P3). Member-name drift between the struct and the raw map would go unnoticed. | Left as is by coordinator decision; known limit. |
| B1 | Ambiguity (placeholder) | LOW | acceptance-matrix.json | All 10 criteria read "Verify FR-00n is satisfied" with a TODO note. There are no NFR or SC rows. issue-matrix.json's `#338` row carries placeholders that are filled at implementation by design. | Left as is by coordinator decision; fill both matrices at accept time. Not gating for implement. |

No duplication findings (pass A). No charter conflicts (pass D). No coverage gaps (pass E).

**Coverage Summary Table:**

| Requirement Key | Has Task? | Task IDs | Notes |
|-----------------|-----------|----------|-------|
| FR-001 adopt-a-conversation-as-a-seat | Yes | WP01, WP04, WP07 | `adopt-server`, `adopt-seat-add/adopt-moved`; live WP10 step 4 |
| FR-002 authority-and-ownership | Yes | WP01, WP02, WP04, WP06 | `adopt-session-credential`, `adopt-server` refusals incl. `not-operator`, `adopt-client/no-source-entry` |
| FR-003 workspace-check | Yes | WP01, WP04, WP07 | `workspace-mismatch`, `missing-workspace`, `workspace-path-missing`, `deferred-workspace-recheck` |
| FR-004 pending-adoption-is-not-seating | Yes | WP03, WP04, WP05 | `source-continuity-rejoin`, `live-recorded`, `first-join-consumes-mark`; live WP10 step 2 |
| FR-005 client-generated-credential-handover | Yes | WP01, WP02, WP04, WP06 | `adopt-client` (staging, screen, promote, lost reply), `replay-secret-free` |
| FR-006 exit-proof-before-credential-step (amended) | Yes | WP04, WP05, WP08 | exit-proof table, `source-guard`, `start-guard-names-flag`, `flag-refused-launch-record` |
| FR-007 first-start-keeps-identity | Yes | WP05, WP08 | `seat-resumes-same-session`, `start-deferred-move`, `start-after-moved`; live WP10 step 3 |
| FR-008 reruns-complete-same-seat | Yes | WP06, WP07, WP08 | `rerun-same-seat`, `other-conversation-refused`, `lost-reply-staged-first`, `start-deferred-lost-reply` |
| FR-009 re-read-seat-on-resume | Yes | WP04, WP07 | `if-conversation`, `interleaved-profile-refused` |
| FR-010 documentation | Yes | WP01, WP09 | surfaces.md (WP01 T004), help and guide (WP09); see F4 |
| NFR-001 no-secret-in-any-output | Yes | WP02, WP06, WP09 | `TestAdoptionSecretScan`; live digest check in WP10 step 6 (C2) |
| NFR-002 one-usable-credential | Yes | WP06, WP09 | `old-bearer-refused`, `one-usable-credential`; live WP10 step 6 |
| NFR-003 steps | Yes | WP07, WP08, WP10 | WP08 T045 step walk |
| NFR-004 lean-budget | Yes | WP10 | T052 audit against R-7 |
| C-001 terminal-backend-linux | Yes | WP10 | Office4 scratch bus |
| C-002 built-after-slice-2 | Yes | WP10 (gate in tasks.md) | slice 2 on main b00198d5; the join-code slot waits on the lead |
| C-003 security-property | Yes | WP02, WP04, WP06, WP09, WP10 | named security lens in every reviewer brief; narrow scope as decided, #352 parked |
| C-004 contracts-first | Yes | WP01, WP03 | shape-bound contract files land red-first in WP03, WP04, WP06 and WP07 |
| C-005 attended-adoption-unchanged | Yes | WP01, WP04 | `attended-taken`; existing attended tests unchanged |
| C-006 everything-in-go-binary | Yes | WP07, WP10 | T050 confirmation |
| SC-001 live-restart-same-identity | Yes | WP10 | quickstart steps 3-4 |
| SC-002 live-secret-scan | Yes | WP10, WP09 | live digest check plus `TestAdoptionSecretScan` as the bearer evidence |
| SC-003 live-adopted-provider-keeps-working | Yes | WP10 | quickstart steps 2-3; backed by `source-continuity-rejoin` |

**Charter Alignment Issues:** none. Checked: P1 (the server decides, the CLI follows); P2 and C-004 (WP01 first, shape-bound files red-first in the owning WP); P3 (membership and identity own server state; see F6 for the client checkpoint); P4 (monotonic mark); P5 (keyed `seat.adopt`, secret-free replay); P6 (every refusal catalogued with a next step, including the four new cases); P7; P11; P12; P15; P17 and C-006; the review rule (Fable 5.2 builds, Opus reviews); the lean rule. Public-repo hygiene: WP10's run record excludes IPs, tailnet names and tokens, and session ids are permitted.

**Unmapped Tasks:** none. All 53 subtasks (T001 to T053) sit in a WP with requirement refs. WP frontmatter is unchanged by the fold. Cited files and functions exist at b00198d5.

**Metrics:**

- Total Requirements: 23 (FR 10, NFR 4, C 6, SC 3)
- Total Tasks: 10 work packages, 53 subtasks
- Coverage % (requirements with >=1 task): 100% (23/23)
- Ambiguity Count: 1 (B1)
- Duplication Count: 0
- Critical Issues Count: 0 (high: 0, medium: 0, low: 4)

**Next Actions:** no critical, high or medium findings, so implementation may proceed once the lead releases a join-code slot (C-002). The four lows are one-line known limits. Because the fold edited the plan, research, data model, contracts, quickstart and WP prompts, record this report, not the first draft (step 7a).
