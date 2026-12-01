---
affected_files: []
cycle_number: 1
mission_slug: slice1-gate-3os-01M8SJ76
reproduction_command:
reviewed_at: '2026-12-01T21:31:33Z'
reviewer_agent: codex:gpt-6.2-astra:reviewer
wp_id: WP02
---

REJECT

**BLOCKERS**

- `internal/contracttest/run/provider.go:501` gives every delivery-inclusion assertion ten extra seconds. That can falsely pass `wake-notify-cached-on`. The vector injects four failed `wake.status` reads, waits four seconds, then checks that cached preferences allowed the direct hint during the fault. A product that discards its cache can now wait for a successful read, emit the exact same delivery ID, and pass. Scope the wait to the two restart assertions and add a regression that rejects a direct hint arriving only after recovery. `docs/design/slice-4a-contracts/vectors/wake-notify.json:1097`, `:1298`, `:1311`

**NOTES**

- For `attach-restart` and `attach-restart-expired`, ten seconds is a reasonable bound. Step 11 requires the exact delivery ID after restart. A missing delivery still fails on timeout or provider exit, and the next step still checks session continuity. The local timing test reproduces the sampling race. The Windows logs do not establish which part of delivery was slow. `internal/contracttest/run/provider.go:510`, `:538`, `internal/contracttest/run/provider_test.go:662`
- `msg-role` still tests role addressing. The team fixture explicitly keeps the lead live through its own reads. Starting that declared heartbeat after acknowledgement preserves the six-second lease and adds no refresh. `docs/design/slice-1-contracts/vectors/fixtures/team.json:771`, `internal/contracttest/run/heartbeat.go:41`
- Windows `0775` grants Everyone read access, which the product rejects on the foreign SID. Explicit `0600` files and new `0700` directories use platform ACL creation. The nonce assertion checks ownership and contents on the same opened file. The Unix and Windows platform edits expose their existing checks. Neither commit changes vector JSON. `internal/contracttest/run/files_windows.go:36`, `internal/contracttest/run/files.go:163`, `:377`, `internal/contracttest/run/provider.go:649`, `internal/platform/owner_unix.go:78`, `internal/platform/owner_windows.go:187`
- The pin matches the rulings at Linux 0, macOS 1, Windows 3. The guard records the reasons, rejects an extra pair, and separately checks all four `ci:false` IDs and their three OS exclusions. `internal/buildgate/vectorgate/slice1_exclusions_test.go:14`, `:35`, `:53`
- Local evidence shows passing Linux tests, three-OS vet, and size and freeze guards. The orchestrated Linux managed `all-ci` rerun was still pending at review time. Hosted proof belongs at Check-in B. `kitty-specs/slice1-gate-3os-01M8SJ76/plan.md:70`