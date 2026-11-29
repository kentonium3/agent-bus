---
affected_files: []
cycle_number: 1
mission_slug: slice-1-walking-skeleton-01M8JYFF
reproduction_command:
reviewed_at: '2026-11-29T09:02:33Z'
reviewer_agent: claude
wp_id: WP02
---

# WP02 review round 1: REJECT (reviewer: Claude sonnet 5.5, 2026-11-29; implementer gpt-6.2-sol)

1. BLOCKER. internal/contract/decode.go lines 30, 38, 47, 62, 73: the hygiene scan (blocks in CI) flags every
   `dec.Token()` call as `credential_path`. This is a false positive on encoding/json's Decoder.Token. Fix the
   scanner, not the decoder: narrow the credential_path rule in internal/hygiene/detectors.go (regexp at line 32 and
   the filter at lines 93-100) so a bare identifier method call (`ident.Token(` or `ident.token(` in code) does not
   match. This is an orchestrator-sanctioned out-of-plan edit to internal/hygiene. Lead-approved conditions, all required:
   (a) The change is a commit of its own, named as a hygiene-rule change, e.g.
       "fix(hygiene): credential_path ignores identifier .Token( method calls", separate from the other WP02 fixes.
   (b) Tests in internal/hygiene/scan_test.go:
       - a NEGATIVE test: `dec.Token()` produces no hit;
       - POSITIVE tests that string literals and paths containing token, credentials or key-file names still match,
         including a `.Token(` inside a string literal (for example the Go string "saved.Token(" or a quoted path).
         Only a bare identifier method call in code is exempt.
       - every existing scan_test.go case (token, credentials, SSH key, netrc, config token directory) still matches.
   (c) No per-line allow markers or escape hatches: the rule itself must be precise.
   The round-2 review checks this commit specifically.

Reviewed and found sound (no action): strict decoder order (not_json, duplicate_member, schema_version,
case_folded/unknown_member, missing, type/format, duplicate_item at second occurrence); GET duplicate/unknown rules;
RFC 8785 string escaping, UTF-16 key order, safe-integer numbers; intent defaults, launch_proof digest, set sorting;
atomic replace, owner-only and locks on unix and windows (read-only review of Windows/macOS code; both cross-build
and cross-vet clean).

NOTES (do not block):
- N1. internal/contract/shapetest/vectors.go and internal/platform/owner_windows_test.go are outside the owned list;
  both are reasonable support files, not harmful. Accept.
- N2. TestLinkedModules and TestImportGraph pass; `go list -deps ./cmd/agent-bus` shows no jsonschema, shapetest
  or schemacheck. Accept.
- N3. Hits for private pattern 11 on the public module path are accepted per the brief.
- N4. Canonical rejects any integer above 2^53-1 (default marshal path too); callers must not canonicalise int64
  nanosecond timestamps. Document or confirm WP03 uses smaller units.
- N5. intent.go has a comment about a `remove` default that no slice-1 operation declares; harmless.
