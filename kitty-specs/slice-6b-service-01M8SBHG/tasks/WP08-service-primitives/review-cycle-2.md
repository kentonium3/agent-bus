---
affected_files: []
cycle_number: 2
mission_slug: slice-6b-service-01M8SBHG
reproduction_command:
reviewed_at: '2026-12-01T21:48:00Z'
reviewer_agent: codex:gpt-6.2-astra:reviewer-renata
wp_id: WP08
---

WP08 review cycle 2 (Codex gpt-6.2-astra). REJECT, with 1 blocking finding. Driver's lean fix direction: when the UID isn't found in /etc/passwd, report linger state 'unknown' with no command and NO error; never echo $USER. Test a directory-backed (unmapped) account, which must not error, plus the existing sentinel-$USER case, which must not leak.

## Blocking findings

1. [internal/service/linger.go:42](internal/service/linger.go#L42) — `lingerAccount` reads only `/etc/passwd`. On a Linux host where SSSD supplies the signed-in account through NSS, the OS can resolve the UID even though that file has no matching row. `Linger()` now returns an error for every `install status` or `controller start` caller requesting linger information for that account. The previous cgo-backed `os/user.Current()` supported this case. Use a UID lookup that consults the configured account database and cannot fall back to `$USER`. Keep the fixed error for genuinely unmapped UIDs. Cover both a directory-backed account and the existing sentinel-`$USER` case.

## Notes

- All four cycle-one defects are addressed. Windows force-stop requires a fresh `Running` or `Queued` observation, and the stalled-query test asserts zero stop calls. Record I/O errors use fixed messages and preserve missing-record behavior. Linger no longer exposes `$USER`. Both Unix and Windows reject a hard-linked allocation marker using the opened handle, with a two-root test asserting zero manager calls.
- All ten files in `b2dda024` are within WP08’s service scope, including the two sanctioned platform guard helpers. The changed tests use fake managers and temporary fixtures. I found no real OS service mutation, raw manager output, environment-value disclosure, or public-hygiene issue in the reviewed changes.
- I relied on the orchestrator’s recorded checks. Contract validation reported zero errors for slices 1, 5 and 6. Service measured **1,638 of 1,700** lines, with **29,590** total. WP08 owns no JSON vector IDs. The Windows and Darwin checks establish build coverage only.

