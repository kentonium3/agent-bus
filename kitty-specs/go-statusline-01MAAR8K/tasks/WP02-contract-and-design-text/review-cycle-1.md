---
affected_files: []
cycle_number: 1
mission_slug: go-statusline-01MAAR8K
reproduction_command:
reviewed_at: '2026-12-20T22:56:36Z'
reviewer_agent: codex:gpt-6.2-astra:reviewer-renata
wp_id: WP02
---

Reviewer: Codex gpt-6.2-astra (high), cross-vendor, 2026-12-20. Verdict: REJECT, round 1.

**REJECT** `c869ffc3`. WP01’s handler uses the caller’s session ID, and the P1 wording accurately preserves the no-renewal guarantee while allowing shared authentication bookkeeping and telemetry. Two required WP02 checks are incomplete.

1. **Likely — `wake-self-selector` never sends a live foreign session ID.** Both requests send literal example IDs. With randomly assigned session IDs, the passing vector compares two misses, so it cannot establish that a live peer and a missing session receive identical refusals. Bind the first request’s `/http/query/session` to `lead.session`, as the existing peer-selector vector does, and keep the second ID literal. [Selector vector, line 1678](docs/design/slice-4a-contracts/vectors/wake-status.json#L1678) · [Existing substitution, line 251](docs/design/slice-4a-contracts/vectors/wake-status.json#L251)
2. **Likely — the success schema accepts `"scope": {}`.** It requires the `scope` object, but the inherited envelope requires no members inside it. Require both `origin` and `project` on a `wake.self` success, as T006 specifies and WP01 emits. [Response schema, line 73](docs/design/slice-4a-contracts/schemas/http/wake.self.response.schema.json#L73) · [Envelope schema, line 297](docs/design/slice-1-contracts/schemas/envelope.schema.json#L297)
3. **Plausible — the lockout and back-off wording overstates their reach.** `wake.self` uses the `agent` class. Routes that also accept an operator bearer, including `wake.status`, use `shared`. The five-minute marker suppresses requests for one session, so several sessions on the same peer can each contribute a failure. Qualify both claims and specify the data model’s atomic marker write and clearing on expiry or session replacement. [Route wording, line 105](docs/design/slice-4a-contracts/surfaces.md#L105) · [Back-off wording, line 128](docs/design/slice-4a-contracts/surfaces.md#L128) · [Class selection, line 23](internal/identity/lockout.go#L23)
4. **Plausible — “trailing input” can mislead WP03 into rejecting a valid newline.** The frozen text should distinguish trailing JSON data from permitted surrounding whitespace and CRLF, and specify that the cancellable read accepts a leading UTF-8 BOM. Otherwise a valid hook invocation can display `not joined`. [Statusline input, line 109](docs/design/slice-4a-contracts/surfaces.md#L109) · [NFR-004, line 91](kitty-specs/go-statusline-01MAAR8K/spec.md#L91)

The line-state table, 80-character and 64 KiB limits, exit behavior, single request, and no-rotation rule otherwise match. D94, the vector IDs, and the changed schema digests match their pinned values. The supplied log records passing gates and 19 passing HTTP vectors, but does not record the pin-generator invocations. I did not run Go tests or edit files.
