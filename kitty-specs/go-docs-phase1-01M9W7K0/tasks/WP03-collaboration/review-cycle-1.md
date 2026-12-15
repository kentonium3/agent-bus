---
affected_files: []
cycle_number: 1
mission_slug: go-docs-phase1-01M9W7K0
reproduction_command:
reviewed_at: '2026-12-15T08:06:07Z'
reviewer_agent: codex:gpt-6.1-sol:reviewer-renata
wp_id: WP03
---

# WP03 review, round 1

Reviewer: Codex CLI 0.177.4, model gpt-6.1-sol, read-only, 2026-12-15. Verdict: changes requested. Findings verified by the orchestrator.

- **WP03-R1 — WRONG — likely**  
  **Location:** `docs/collaboration.md:60`  
  **Finding:** “Every write carries an `Idempotency-Key`” overlooks observation reports, which explicitly forbid that header.  
  **Evidence:** `internal/status/observations.go:131–142`; `internal/api/retry.go:39–46` takes the retry key from `observation_id`.  
  **Suggested fix:** State the observation-report exception, matching `architecture.md`.

- **WP03-R2 — WRONG — likely**  
  **Location:** `docs/collaboration.md:118`  
  **Finding:** Committed writes wake the server’s waiting poll loop to re-read; they do not necessarily return the HTTP long poll. An unrelated write can leave it waiting.  
  **Evidence:** `internal/api/longpoll.go:52–65` re-scans and continues waiting unless expired, failed, or ready to return.  
  **Suggested fix:** “Held long polls wake and re-read; they return when matching data becomes available, the wait expires, or an error occurs.” Keep diagram B’s return tied to the request delivery.

- **WP03-R3 — WRONG — likely**  
  **Location:** `docs/collaboration.md:40`  
  **Finding:** “Every reply, on every surface, is one JSON envelope” misdescribes default CLI output and MCP transport.  
  **Evidence:** `internal/cli/render.go:157–185` emits JSON only with JSON output selected; otherwise it renders human-readable text. `internal/wake/tools.go:503–517` wraps the envelope in MCP `content`, `structuredContent`, and `isError`. `internal/api/page.go:15` serves HTML.  
  **Suggested fix:** Describe the shared operation-result envelope, then distinguish API JSON, CLI JSON mode, and MCP wrapping.

- **WP03-R4 — WRONG — plausible**  
  **Location:** `docs/collaboration.md:99`  
  **Finding:** The program address forms omit direct session addresses.  
  **Evidence:** `internal/messaging/messages.go:38` permits session IDs; `internal/messaging/messages.go:391–408` resolves an unqualified session address after checking program eligibility.  
  **Suggested fix:** Add `s-<id>` for an eligible session. Clarify that omitted `--to` broadcasts to eligible sessions other than the sender.

- **WP03-R5 — WRONG — likely**  
  **Location:** `docs/collaboration.md:69`  
  **Finding:** `message reply` cannot reply to “any other message.” Alerts and messages without a session author are rejected; program replies have additional eligibility restrictions.  
  **Evidence:** `internal/messaging/messages.go:521–531` rejects project alerts and absent session authors; `internal/messaging/messages.go:559–567` rejects program alerts, instruction changes, self-authored targets, and ineligible authors.  
  **Suggested fix:** Replace “any other message” with “an eligible non-request message.”

Both SVGs pass the mission linter. No privacy findings. Local links and anchors pass inspection apart from the accepted cross-WP gaps. Issue links have the required relative form; remote issue existence could not be verified by the checker.

VERDICT: changes requested.
