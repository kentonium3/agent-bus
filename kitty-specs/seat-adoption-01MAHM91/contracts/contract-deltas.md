# Contract deltas: seat-adoption-01MAHM91 (freeze row D122)

Each delta lands before its implementation (C-004). Paths are under `docs/design/` unless noted.

| ID | Surface | Change |
|---|---|---|
| CD-1 | HTTP `seat.adopt` (new; `slice-4-contracts/schemas/http/seat.adopt.{request,response}.schema.json`) | Operator op. Request `{schema_version, seat, conversation_ref, session, agent, bearer_sha256, provider_exited, workspace?, workspace_ref?, operator_profile?, role_approval?}`. Response `{seat, adoption: {session, credential: moved\|unchanged, reason: null\|session_live\|provider_exit_unconfirmed}}`. Codes: R-5's table plus `request_invalid`, `retry_key_reused`, `busy`; warning `workspace_unverified`. |
| CD-2 | Contract standard, authentication | New header `Agent-Bus-Session-Authorization: Bearer <session bearer>`, accepted only by ops that declare a session subject. Never journaled; not part of the receipt digest. A digest is never proof. |
| CD-3 | Seat view (HTTP and CLI `seat.status`, `seat.configure`) | Gains `adoption: null \| {session, credential: source\|seat}`. |
| CD-4 | `seat.start` (HTTP and CLI) | Refuses resume while `adoption.credential == "source"` (`session_live`, or `could_not_check` naming `--provider-exited`). CLI option `--provider-exited`. |
| CD-5 | CLI `seat.add` (`slice-4-contracts/schemas/cli/seat.add.response.schema.json`) | Grammar gains `[conversation:C] [provider-exited]`. Codes add `workspace_mismatch`, `workspace_missing`, `session_live`, `forbidden`, `not_member`, `outcome_unknown`, `could_not_check`. Data adds `adoption {session, credential: moved\|pending, reason, source_entry}`. |
| CD-6 | Catalogue | Next steps for research R-5's contexts. No new codes. |
| CD-7 | Store format 8 | `membership/seats` shape gains `pending_adoption` (data-model.md); frozen shapes in `internal/storage/migrate/frozen.go`. |
| CD-8 | Vectors (new `slice-4-contracts/vectors/seat-adoption.json`) | Pending without the flag (away, gone); flag moves (away, gone); live recorded and left running; live plus flag refused; a digest presented as the session credential gets `unauthenticated`; no subject; wrong role; already seated; unknown conversation; workspace mismatch; replay is secret-free and session-checked; old bearer refused after the step; first start consumes the mark (needs slice 2's runner). The attended `entry-live-adoption` stays parked (C-005, lead m-1sey3ugtvul93g8jz8fxf5ydg3). |
| CD-9 | `slice-4-contracts/surfaces.md` | `:446-449`: adoption is terminal, needs `--workspace`, moves the credential, and drops "Adoption uses attended". `:414-416`: the live adopted session wording. |
| CD-10 | `slice-1-contracts/freeze.md` | Freeze row D122 covering CD-1 to CD-9. |
