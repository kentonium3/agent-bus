---
affected_files: []
cycle_number: 1
mission_slug: slice-4c-hosted-01M8XF22
reproduction_command:
reviewed_at: '2026-12-03T10:17:09Z'
reviewer_agent: codex:gpt-6.2-astra:reviewer-renata
wp_id: WP01
---

**Blocking findings**

1. **Likely — the ownership vector passes with the wrong authority.** `internal/contracttest/run/hosted.go:264` creates the target under the harness user. `hc-switch-unsafe` changes modes and substitutes links, but never separates the suite owner from the launch UID. An implementation that checks both against the suite owner can pass. Add a safe control with distinct identities, then change only ownership and verify the required configure, CLI-start, and raw-HTTP refusals.

2. **Likely — the zero-use check misses execution of a rejected program.** `internal/contracttest/run/hosted.go:276` handles `--version` without recording the invocation. A candidate can execute an unsafe program, return `unsafe_location`, and pass the assertion at line 191. Record every invocation before argument dispatch and compare the count immediately before and after each rejected request.

3. **Likely — the safe preflight fixture cannot establish that admission reached the closed policy.** `internal/contracttest/run/hosted.go:290` supplies an environment ID, endpoint, and sign-in booleans. It supplies no selected provider instance or model. A fail-closed implementation can reject those missing prerequisites with the same `could_not_check` response expected after successful preflight. Supply complete facts for both providers and add an assertion that distinguishes successful verification followed by policy refusal from a prerequisite failure.

4. **Likely — `hc-switch-refused` omits required executable checks.** `docs/design/slice-4-contracts/vectors/hosted.json:2942` ends with the second-suite comparison. Neither publication interruption boundary is exercised, and the vector never compares seeded threads, rosters, and deliveries in the suite being switched. Add deterministic controls immediately before and after publication, retry against each resulting record, and verify the seeded data survives both paths. The acceptance gap occurs on every run.

5. **Likely — the required baseline and first-candidate results are missing from the handoff.** `docs/design/slice-4-contracts/contract-tests.md:193` labels the listed failures as predictions. The supplied `checks.txt` contains no vector-gate results. Capture the pinned 60-case baseline and the 68-case candidate run, including the observed failure IDs and reasons, passing controls, gap count, and exclusion count. Those results are needed to distinguish missing WP02–WP04 behavior from fixture faults.

**Notes**

- **Plausible — CLI refusal schema permits a path that HTTP excludes.** `docs/design/slice-4-contracts/schemas/cli/seat.start.response.schema.json:102` accepts shared refusal data containing `path` for `unsafe_location`. Add a negative check for a hosted CLI refusal carrying a path while preserving existing terminal refusal shapes.
- All 35 changed files fall within WP01 ownership or the carry-note sanctions. Read-only inspection found no new test registering or manipulating a real OS service, no direct emission of manager output or environment values, and no private host, credential, or personal path in the added public material. I did not rerun the orchestrator’s checks.

REJECT
