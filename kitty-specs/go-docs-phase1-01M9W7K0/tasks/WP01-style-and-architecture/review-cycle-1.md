---
affected_files: []
cycle_number: 1
mission_slug: go-docs-phase1-01M9W7K0
reproduction_command:
reviewed_at: '2026-12-15T07:40:46Z'
reviewer_agent: codex:gpt-6.1-sol:reviewer-renata
wp_id: WP01
---

# WP01 review, round 1

Reviewer: Codex CLI 0.177.4, model gpt-6.1-sol, read-only sandbox, 2026-12-15. Verdict: changes requested. All findings verified against the code by the orchestrator.

1. **WP01-R1 | WRONG | likely | docs/architecture.md:101**  
   **Finding:** “Every call carries a bearer credential” excludes unauthenticated health calls and contradicts T6.  
   **Evidence:** `internal/api/health.go:13` defines health operations without bearers; `internal/api/pipeline.go:93` authorizes only operations requiring them.  
   **Suggested fix:** Say “Authenticated API calls carry a bearer credential; health checks require none.”

2. **WP01-R2 | WRONG | likely | docs/architecture.md:101**  
   **Finding:** “Every write also carries an Idempotency-Key” is false. Observation writes forbid that header and derive their retry key from `observation_id`.  
   **Evidence:** `internal/status/observations.go:141`; `internal/api/retry.go:18` and `:40`.  
   **Suggested fix:** Qualify the statement and name the observation-write exception.

3. **WP01-R3 | STYLE | plausible | docs/diagrams/component-map.svg:41**  
   **Finding:** Dashed purple arrows depict synchronous calls to owner rule code, contrary to STYLE.md’s “signal or feedback … never a call” rule. The WP brief itself requests this inconsistent styling.  
   **Evidence:** `internal/manager/sweeper.go:134` and `:142` directly call `source.Due` and `source.Apply`; `docs/diagrams/STYLE.md:33`.  
   **Suggested fix:** Draw these calls with solid light arrows.

4. **WP01-R4 | WRONG | plausible | docs/architecture.md:136**  
   **Finding:** T7 presents program `progress` becoming `note` as a design difference, although the target explicitly specifies that conversion.  
   **Evidence:** `docs/design/target-design.md:760`; implementation at `internal/messaging/messages.go:337`.  
   **Suggested fix:** Retain the `response` difference and state that program `progress` conversion matches the design.

5. **WP01-R5 | STYLE | plausible | docs/diagrams/STYLE.md:7**  
   **Finding:** STYLE.md omits the Diagram table’s requirement for rounded panel corners where the frame allows. Its “about five to nine boxes” also softens the required 5–9 limit.  
   **Evidence:** `kitty-specs/go-docs-phase1-01M9W7K0/data-model.md:28` and `:31` (documentation requirements; code not applicable).  
   **Suggested fix:** Include the panel-corner qualification and make 5–9 boxes an explicit limit.

6. **WP01-R6 | STYLE | plausible | docs/diagrams/one-binary-three-roles.svg:19**  
   **Finding:** The machine-files box lacks a bold name and separate plain explanatory line; the status-page box at line 38 lacks its explanatory line.  
   **Evidence:** `docs/diagrams/STYLE.md:26`; `kitty-specs/go-docs-phase1-01M9W7K0/data-model.md:31` (code not applicable).  
   **Suggested fix:** Give both boxes the prescribed name-and-description structure.

The store-writer wording matches D2. Release mismatch refusal appears only as attributed target-design intent. All T1–T8 design anchors resolve to real headings. No privacy findings.

VERDICT: changes requested
