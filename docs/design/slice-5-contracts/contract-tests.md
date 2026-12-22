# Slice-5 contract tests

Each row freezes one vector id. Run its fixture and then its steps under the
[harness and matching rules](README.md#harness-and-matching-rules).
`ci: false` marks a rehearsal that needs fault injection. A platform
exclusion uses the vector's supported reason instead.

## Status and status page

File `vectors/status.json`, surface `http`, setup `team`.

Owner WP is WP02.

| Vector | What the test asserts | Codes asserted | Cites |
|---|---|---|---|
| `stat-ok` | Operator sees every section and all 30 registered families once with their reads. The result exposes no path, hash, raw key, value or body. | `ok` | FR-002, FR-003 |
| `stat-cli-ok` | The operator's CLI passes through the status result. | `ok` | US1 |
| `stat-messages-page-two` | A one-item page of message metadata yields an exclusive cursor for the next item. | `ok` | FR-003 |
| `stat-index-refused` | Listing an index family is refused with member `family`. Its count is available in status. | `request_invalid` | FR-003 |
| `stat-retry-family-refused` | Retry receipts are counted and their listing is refused with member `family`. | `request_invalid` | FR-003 |
| `stat-family-unknown` | An unregistered family is refused without exposing the input. | `not_found` | FR-003 |
| `stat-limit-zero` | A family query with limit 0 is refused. | `request_invalid` | FR-003 |
| `stat-limit-over` | A family query with limit 101 is refused. | `request_invalid` | FR-003 |
| `stat-pagination-without-family` | Either pagination field without a family is refused. | `request_invalid` | FR-003 |
| `stat-unauthenticated` | No bearer receives opaque 401 with `WWW-Authenticate`. | `unauthenticated` | FR-002 |
| `stat-forbidden` | A valid session bearer is refused with capability `operator`. | `forbidden` | FR-002 |
| `stat-method` | Unsupported method on the known status route returns 405 with `Allow`. | `method_not_allowed` | CS-HTTP |
| `stat-page-unauthenticated` | An invalid bearer gets opaque 401 and `WWW-Authenticate` before rendering. | `unauthenticated` | FR-004 |
| `stat-page-forbidden` | A valid session bearer gets 403 with capability `operator` before rendering. | `forbidden` | FR-004 |
| `stat-page-html` | Operator receives 200 with HTML content type and status sections. The body exposes no bearer, path or message content. | — | FR-004 |
| `stat-heartbeat-unknown` | A component with no observation reads `unknown`. | `ok` | FR-005 |
| `stat-heartbeat-stale` | A held component stops completing work and reads `stale` after three intervals have passed (`ci: false`). | `ok` | FR-005 |
| `stat-heartbeat-failing` | A failed component reports a failing beat and increments its failure counter (`ci: false`). | `ok` | FR-005, FR-006 |
| `stat-pending-old` | An idle or working recipient appears with count and oldest pending time when a delivery has been pending for over 300 s, regardless of handover. | `ok` | FR-017 |
| `stat-pending-young` | A delivery pending for 299 s is absent. | `ok` | FR-017 |
| `stat-counters` | After a successful request and a refused request, the corresponding status and code counters increase. | `ok`, `forbidden` | FR-006 |
| `stat-counter-carry` | Graceful stop publishes the owner-only carry file. Restart and the next write apply the batch once and consume the file. | `ok` | FR-006 |
| `stat-sessions-away` | Risk: the operator cannot tell a held seat from a lost one. A session whose lease has ended is counted under `away`, not `gone`, while its hold runs. Expected red until WP04 (away state). | `ok` | D109, FR-002 |
| `stat-cli-usage` | Invalid status flags fail in the CLI. | `usage_invalid` | CS-FLAGS |
| `stat-cli-invalid-response` | A malformed status response from the relay is refused by the CLI. | `response_invalid` | CS-HTTP |
| `stat-cli-internal-error` | The CLI renders the server's internal-error envelope and exits with the catalogue's uncertain exit code (`ci: false`). | `internal_error` | CS-HTTP, FR-007 |

## Controller refusals

File `vectors/operator-refusals.json`, surface `cli`, setup `team`.

| Vector | What the test asserts | Codes asserted | Cites |
|---|---|---|---|
| `stat-busy-rehearsal` | Three counter flushes overtake a status read and exhaust its retries. The HTTP response includes `Retry-After` and `retry_after_seconds` (`ci: false`). | `busy` | [WP13 round 3](../../../kitty-specs/slice-5-status-operations-01M8MM1N/tasks/WP13-api-routes-observe-reset/review-cycle-2.md) |
| `controller-cli-unreachable` | Status and snapshot return exit 3 when the controller is stopped. | `bus_unreachable` | [Slice-1 CLI envelope](../slice-1-contracts/schemas/envelope.schema.json) |
| `controller-cli-credential-missing` | Status and snapshot return exit 2 when the operator is unprovisioned. | `credential_missing` | [Slice-1 CLI envelope](../slice-1-contracts/schemas/envelope.schema.json) |
| `settings-check-invalid` | An admin edits the file while the controller runs and learns of a fault only at the next start. `controller settings check` is local, exits 2 and lists every failure by pointer and reason. Expected red until WP08. | `admin_settings_invalid` | D112 in [freeze.md](../slice-1-contracts/freeze.md), FR-004 |

## Structured logs

File `vectors/logs.json`, surface `rehearsal`, setup `team`.

Owner WP is WP02.

| Vector | What the test asserts | Codes asserted | Cites |
|---|---|---|---|
| `log-request-lifecycle` | Capture start, ready, a successful request, a refused request, an early malformed-JSON refusal, then shutdown. Every line validates and is free of the bearer, retry key, request value and root path markers. | `ok`, `forbidden`, `request_invalid` | FR-007, CR-S5-5 |
| `log-rule-applied` | A committed rule application emits `rule_applied` with the registered rule name and no request values. | `ok` | FR-007 |
| `log-transport-error` | A transport error is logged with registered values and without request or path content (`ci: false`). | — | FR-007 |
| `log-request-panic` | A panic emits `request_panic` and a request outcome without panic input or a secret (`ci: false`). | `internal_error` | FR-007 |

## Online snapshot

File `vectors/snapshot.json`, surface `http`, setup `team`.

Owner WP is WP03.

| Vector | What the test asserts | Codes asserted | Cites |
|---|---|---|---|
| `snap-ok` | The operator gets a valid manifest for the published copy, with unchanged store generation. | `ok` | FR-008 |
| `snap-repeat` | Repeating the snapshot on identical bytes returns the same manifest and advances the snapshot counter. | `ok` | FR-008, CR-S5-6 |
| `snap-unsafe-directory` | A non-owner-only snapshots directory is refused with role `snapshot_directory`. POSIX mode assertions use `os:windows`. | `state_conflict` | FR-008 |
| `snap-unauthenticated` | A missing or invalid operator bearer receives opaque 401. | `unauthenticated` | FR-008 |
| `snap-busy-lockout` | Five failed presentations lock out the peer. A valid operator bearer from that peer receives `busy` with a matching Retry-After header. | `unauthenticated`, `busy` | D16 |
| `snap-forbidden` | A valid session bearer is refused with capability `operator`. | `forbidden` | FR-008 |
| `snap-extra-member` | An extra request body member is refused. | `request_invalid` | CS-DEC |
| `snap-request-too-large` | A body over the request limit is refused. | `request_too_large` | CS-DEC |
| `snap-unsupported-version` | An unsupported integer schema version is refused. | `version_unsupported` | CS-VER |

## Offline restore

File `vectors/restore.json`, surface `cli`, setup `team`.

Owner WP is WP03. Every filesystem refusal checks the live database hash
before and after. WP14's unit tests cover decoded format, hat and origin
mismatches that require a self-consistent candidate. WP18 rehearses
interrupted publication and the once-only effect at a counting destination.

| Vector | What the test asserts | Codes asserted | Cites |
|---|---|---|---|
| `rs-busy` | Running server holds the root lock and restore is refused with retry after 1 s. | `busy` | FR-009, CR-S5-1 |
| `rs-path-refused` | A name containing a path separator is refused without echoing it. | `not_found` | FR-009 |
| `rs-snapshot-missing` | An absent basename is refused without echoing it. | `not_found` | FR-009 |
| `rs-unsafe-mode` | A snapshot or snapshot directory with an unsafe mode is refused with role `snapshot` (POSIX, `os:windows`). | `unsafe_location` | FR-009 |
| `rs-manifest-missing` | A missing manifest is refused with role `snapshot_manifest`. | `record_corrupt` | FR-009 |
| `rs-manifest-invalid` | An invalid manifest is refused with role `snapshot_manifest`. | `record_corrupt` | FR-009 |
| `rs-snapshot-hash` | A flipped byte is refused with role `snapshot` and member `sha256`. | `record_corrupt` | FR-009 |
| `rs-manifest-generation` | The decoded generation disagrees with the manifest and the refusal names `generation`. | `record_corrupt` | FR-009 |
| `rs-manifest-last-sequence` | The decoded last sequence disagrees with the manifest and the refusal names `last_sequence`. | `record_corrupt` | FR-009 |
| `rs-manifest-hat` | A manifest hat different from the root endpoint is refused with member `hat`. | `state_conflict` | FR-009 |
| `rs-manifest-origin` | A manifest origin different from the root endpoint is refused with member `origin`. | `state_conflict` | FR-009 |
| `rs-manifest-format` | An unsupported snapshot format is refused with `from_version`. | `migration_required` | FR-009 |
| `rs-confirmation` | No confirmation returns the digest bound to both snapshot and live bytes. A different digest cannot publish. | `confirmation_required` | FR-009 |
| `rs-operator-after-restore` | With confirmation the restore publishes, keeps its backup, and the new owner-only operator bearer can issue a registration key. The old operator bearer is refused. The new secret never reaches stdout or stderr. | `confirmation_required`, `ok`, `unauthenticated` | FR-009, FR-010, FR-014 |
| `rs-old-bearers` | Pre-restore base and session bearers and an unused pre-snapshot registration key confer no authority. | `ok`, `unauthenticated` | FR-010 |
| `rs-epoch-monotonic` | Two restores of the same snapshot advance the epoch twice. Old bearers are refused and the fresh operator authenticates. | `confirmation_required`, `ok`, `unauthenticated` | CR-S5-7, FR-010 |
| `rs-epoch-fallback` | Unreadable live metadata is reported and restore uses the snapshot epoch plus one. | `confirmation_required`, `ok` | CR-S5-7, FR-010 |
| `rs-epoch-overflow` | An epoch at the maximum refuses restore and preserves the live bytes. | `confirmation_required`, `internal_error` | CR-S5-7, FR-010 |
| `rs-away-retired` | Risk: a restored store keeps a held seat no bearer can resume. A snapshot taken while a session is away restores with that session retired by rule `restore`, its away mark cleared, and no session counted as away. Expected red until WP04 (away state). | `confirmation_required`, `ok` | D109, FR-010 |
| `rs-retired-hash-after-restore` | A store with a real renewal restores successfully. Six operator-route presentations of the predecessor receive 401, the new operator can act, and attempting to reissue the predecessor hash fails. | `confirmation_required`, `ok`, `unauthenticated`, `state_conflict` | lockout-key-01M8PPBS#FR-004, FR-005, FR-012, D32 (slice 1) |
| `rs-revocation-kept` | A credential revoked after the snapshot still fails after restoring that snapshot. | `ok`, `unauthenticated` | FR-010 |
| `rs-open-work-stalled` | The same delivery, effect key and single obligation survive. The delivery is stalled by rule `restore`, is absent from a new worker's offers, and generates an alert for the next lead. | `ok` | FR-010, FR-014, CR-S5-4 |
| `rs-old-attempt` | An unsettled attempt replayed after re-registration is refused and creates no new work. | `ok`, `unauthenticated` | FR-010, FR-014 |
| `rs-usage` | Omitting the required snapshot flag is a CLI usage refusal. | `usage_invalid` | CS-FLAGS |

## Offline compaction

File `vectors/compact.json`, surface `cli`, setup `team`.

Owner WP is WP03.

| Vector | What the test asserts | Codes asserted | Cites |
|---|---|---|---|
| `cmp-busy` | A running server prevents compaction with a retry delay of 1 s. | `busy` | FR-011, CR-S5-1 |
| `cmp-ok` | Compacting freed pages yields a strictly smaller file, equal content digest, unchanged generation, a backup and a strict reopen. | `ok` | FR-011 |
| `cmp-retired-hash-row` | A store with a real renewal compacts successfully and preserves the predecessor hash's retired marker. | `ok`, `unauthenticated` | lockout-key-01M8PPBS#FR-004, FR-005, FR-012, D32 (slice 1) |
| `cmp-digest-mismatch` | Unequal content digest prevents replacement (`ci: false`). | `internal_error` | FR-011 |
| `cmp-usage` | Invalid compact flags fail in the CLI. | `usage_invalid` | CS-FLAGS |

## Migration report

File `vectors/migrate-report.json`, surface `cli`, setup `root`.

Owner WP is WP03. WP15 tests pending steps, a seeded non-empty journal and
the step report against the seam. Applying a real step is slice 5b. The
coverage gate takes the local CLI schema's `migration_required`,
`record_corrupt`, `state_conflict` and `internal_error` from the CLI refusal
rows above.

| Vector | What the test asserts | Codes asserted | Cites |
|---|---|---|---|
| `mig-plan-current` | Planning from the current format yields empty pending steps without a write. | `unchanged` | FR-015 |
| `mig-plan-format-1` | List the six pending steps from format 1, ending with format-7, without writing. | `ok` | CR-S5-7, FR-015 |
| `mig-plan-format-2` | List the five pending steps from format 2, ending with format-7, without writing. | `ok` | CR-S5-7, FR-015 |
| `mig-journal-applied` | Require current format for the journal and compare its applied rows, through the 6 to 7 step, with the status projection. | `migration_required`, `ok` | CR-S5-7, FR-015 |
| `mig-journal-empty` | With no applied migration, the journal projection has empty rows. | `ok` | FR-015 |
| `mig-settings-missing` | Risk: a rerun after the cutover reports success, or writes values nobody chose, while the file the store needs is gone. A `controller migrate` on a store at the current format without its settings file refuses with the file's path and the exact init command. | `admin_settings_missing` | D112 |
| `mig-report-busy` | Reporting refuses a root held by the running server. | `busy` | FR-015, CR-S5-1 |
| `mig-root-missing` | Reporting refuses a missing bus root. | `root_not_found` | FR-015 |
| `mig-usage` | The CLI rejects using both reporting modes together. | `usage_invalid` | FR-015, CS-FLAGS |

## Retention

File `vectors/retention.json`, surface `store`, setup `team`.

Owner WP is WP04. Each deletion vector seeds records on both sides of the
age, checks survivors and the deletion counter, and confirms strict reopen.

| Vector | What the test asserts | Codes asserted | Cites |
|---|---|---|---|
| `ret-superseded-observation` | An ended session's old observation and its exact receipt are deleted together; the younger pair survives. | `ok` | FR-012, FR-013 |
| `ret-replay-receipt` | Only the old committed receipt of a non-stored observation of an ended session is removed. | `ok` | FR-012, FR-013 |
| `ret-settled-reservation` | Only the old committed refresh receipt for an ended session is removed. | `ok` | FR-012, FR-013 |
| `ret-protected` | Old live-session and stored-observation receipts, leave receipts and in-progress receipts survive. The gone session is one whose 72 h away hold has ended and whose retirement window is still open; it cannot replay a receipt and is told to join again with its conversation. An ended session cannot replay either. Expected red until WP04 (away hold) and WP09 (command). | `ok`, `session_expired`, `not_member` | FR-012 |
| `ret-away-kept` | Risk: retention treats an away session as ended. The past-age refresh receipt of a session inside its 72 h hold survives the first pass, and the session is still away. Expected red until WP04. | `ok` | FR-012, D109 |
| `ret-idle` | When no record qualifies, the first pass leaves generation unchanged. | `ok` | FR-013 |
| `ret-live-replay` | Beyond 24 h the live session's same-body replay is still marked replayed, and a changed body is refused. Its receipt survives. | `ok`, `retry_key_reused` | FR-012, SC-004 |
