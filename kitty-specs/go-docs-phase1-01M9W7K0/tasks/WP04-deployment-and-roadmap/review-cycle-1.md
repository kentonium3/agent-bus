---
affected_files: []
cycle_number: 1
mission_slug: go-docs-phase1-01M9W7K0
reproduction_command:
reviewed_at: '2026-12-15T08:00:39Z'
reviewer_agent: codex:gpt-6.1-sol:reviewer-renata
wp_id: WP04
---

# WP04 review, round 1

Reviewer: Codex CLI 0.177.4, model gpt-6.1-sol, read-only, 2026-12-15. Verdict: changes requested. Findings verified by the orchestrator. R8 is handled in the caption, since the WP04 brief keeps release compare out of the diagram (5-9 box limit).

1. **WP04-R1 — WRONG — likely**  
   **Location:** `docs/deployment.md:19`  
   **Finding:** “Only the running server writes it” excludes implemented offline writers.  
   **Evidence:** `internal/api/migrate.go:14-19`; `internal/install/rollback.go:184-197`. Research decision D2 explicitly requires this qualification.  
   **Suggested fix:** Add: “Offline maintenance also writes it while the server is stopped, under the same lock.”

2. **WP04-R2 — WRONG — likely**  
   **Location:** `docs/deployment.md:73`  
   **Finding:** The table implies `install configure` creates the credential store and attempt records. The illustrated invocation writes configuration; credentials and attempts are populated by later operations.  
   **Evidence:** `internal/install/configure.go:129-149` only installs credentials when an operator bearer is supplied; `internal/cli/config.go:183-189` writes `client.json`.  
   **Suggested fix:** Introduce the table as “The client uses these files,” and identify when each is created.

3. **WP04-R3 — WRONG — plausible**  
   **Location:** `docs/deployment.md:85`  
   **Finding:** “A server presenting any other certificate is refused” describes leaf-certificate pinning. The client trusts certificates validated against the configured CA and hostname.  
   **Evidence:** `internal/cli/connect.go:86-110`.  
   **Suggested fix:** Say “A certificate that fails validation against the pinned trust root and origin hostname is refused.”

4. **WP04-R4 — WRONG — likely**  
   **Location:** `docs/deployment.md:85`  
   **Finding:** The unconditional statement that writes carry `Idempotency-Key` misses observation reports, which forbid that header.  
   **Evidence:** `internal/status/observations.go:131-142`; `internal/api/retry.go:38-47`.  
   **Suggested fix:** State the exception: observation reports use their observation ID as the retry key.

5. **WP04-R5 — WRONG — likely**  
   **Location:** `docs/deployment.md:97`  
   **Finding:** The documented hosted-enable command cannot enable a fresh suite: it omits required `--root`, and initial configuration also needs the hosted program and home.  
   **Evidence:** `internal/install/hosted_feature.go:284-316`.  
   **Suggested fix:** Show `controller configure --root <bus root> --hosted-backend on --hosted-program <path> --hosted-home <path>`; explain that subsequent enables can reuse the saved paths.

6. **WP04-R6 — WRONG — plausible**  
   **Location:** `docs/diagrams/f-environments-and-controller.svg:14`  
   **Finding:** The “Seat start” box describes only detached terminals, although the text also documents hosted seat starts.  
   **Evidence:** `internal/membership/shapes.go:120-122`; `internal/hostedtransport/discovery.go:155-165`.  
   **Suggested fix:** Change the subtitle to “operator; terminal or hosted, Linux or macOS.”

7. **WP04-R7 — STYLE — plausible**  
   **Location:** `docs/diagrams/f-environments-and-controller.svg:38`  
   **Finding:** The three “HTTPS” arrow labels name a protocol rather than an action; the resource-pool arrow’s “planned” label likewise states no relationship.  
   **Evidence:** `docs/diagrams/STYLE.md`, “Arrows,” requires verb labels. HTTPS transport is implemented in `internal/cli/transport.go:51-61`.  
   **Suggested fix:** Use “calls over HTTPS.” Remove the pool arrow until its planned relationship can be stated.

8. **WP04-R8 — STYLE — plausible**  
   **Location:** `docs/diagrams/roadmap-lanes.svg:18`  
   **Finding:** The diagram omits “Release compare,” which the Markdown places in Next.  
   **Evidence:** `docs/roadmap.md:26`; research D2 identifies the release-comparison gap.  
   **Suggested fix:** Include release comparison in the Next lane and update the diagram’s accessible description.

No privacy findings. Relative file links and anchors resolve except the explicitly accepted cross-WP link; issue links use the required depth and inventory numbers. The Go code has no differences from `267fc8d9`.

VERDICT: changes requested
