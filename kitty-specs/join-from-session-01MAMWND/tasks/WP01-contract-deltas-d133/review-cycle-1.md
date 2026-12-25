---
affected_files: []
cycle_number: 1
mission_slug: join-from-session-01MAMWND
reproduction_command:
reviewed_at: '2026-12-24T22:38:07Z'
reviewer_agent: claude::reviewer-renata
wp_id: WP01
---

# WP01 review, round 1: changes requested

Reviewer: reviewer-renata, Claude Opus 5.5, 2026-12-24. Implementer: Fable 5.2.

Everything else in the WP passes: the D133 row and the two amended rows with a freeze pin of exactly three rows; the enroll.advance description edit (the shape is unchanged, and the slice-4b pin moves by one line); the install.configure schema (the oneOf branches are exclusive, because common refusal_data has additionalProperties false and its own role enum); the three new vectors, which fail on the base binary only at the D133 assertions; cl-enroll-boundary step 5; the frozen ids; and contract-tests.md. No file outside the owned list changed, no Go changed, and gofmt is clean.

**Issue 1 (likely; normal operation reaches it): the `agent-bus claude` section contradicts the lead's fallback ruling and the approved WP04 code.**

In `docs/design/slice-1-contracts/surfaces.md`, section "Plain session launch (`agent-bus claude`)", "Attached start", step 1 reads: "If the client was never configured, report the existing refusal and exit non-zero. There is no fall-back to the plain provider."

The lead ruled otherwise (bus messages m-q878h6ryrg2fopgu7xhxejql6t and m-8bp62706r16vosoj5aoycgy8w7). Any attach failure, including a client that was never configured, starts plain claude, writes nothing and prints one line on stderr. The approved WP04 code does this (`internal/cli/claude.go` on lane-d):

    agent-bus: bus not connected (<code>); starting claude without it.

A machine that has the binary but has never run `install configure` reaches this case in normal use.

Fix, as wording only:
- Step 1: replace the refusal with the fallback. When the client config cannot be read (never configured included), or the per-run MCP config cannot be written (step 2), the launcher writes nothing, prints the line above on stderr and starts the provider with exactly `args`, as a start without the channel does.
- "Environment": state that the fallback start runs with `AGENT_BUS_CONVERSATION` removed, as the pass-through row says.
- The grammar intro says "the two fixed messages". Add the fallback line as a third fixed message beside the other two.
- Optional, if cheap: one clause in the D133 freeze row's **Launcher** part ("an attach that fails starts plain claude with one line on stderr"). If you add it, rerun `-update-freeze-rows`. The pin diff must still show only D133, D107 and D91.

The mission's own `contracts/launcher-argv.md` (step 1) and `spec.md` (edge-case line "it does not fall back to plain `claude`") still say no fallback. Those files are not WP01's, so the lead is told separately. Don't edit them in this WP.

**Known limits, recorded with no change requested:**
- (rare) `registration_command` always names `--provider claude_code`, also for `--agents codex` alone. This matches the contract text.
- (rare) The two enrol limits ("Two sessions that take a vacant lead at the same moment", "The bus cannot tell whether the operator or the agent picked lead") sit in the claude section's known-limits list, not the Enrollment section. Moving them is optional.
- (plausible, covered later) No vector covers the attach-opened, never-scoped `next_command` case. `cl-enroll-lead-held` is a fresh first call. WP05 `TestEnrollMenuLeadVacancy` owns that case.
