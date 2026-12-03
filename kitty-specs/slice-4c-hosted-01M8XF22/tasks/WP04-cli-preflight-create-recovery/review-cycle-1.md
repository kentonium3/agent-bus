---
affected_files: []
cycle_number: 1
mission_slug: slice-4c-hosted-01M8XF22
reproduction_command:
reviewed_at: '2026-12-03T13:08:33Z'
reviewer_agent: codex:gpt-6.2-astra:reviewer-renata
wp_id: WP04
---

## Blocking findings

1. **Likely — a healthy T3 installation cannot pass preflight.** `internal/launcher/hosted_preflight.go:63` requires `<home>/endpoint.json`, and line 269 invokes `t3 preflight --provider …`. The offline fixture implements both conventions. The pinned T3 CLI does not register that command and uses persisted runtime state for endpoint discovery. Both providers therefore return `could_not_check` before the controller can verify the target and reach the closed launch policy. Use the pinned T3 read-only discovery and provider interfaces, and make the offline fixture reproduce their command and response shapes.

2. **Likely — `hc-switch-unsafe` can pass with broken ownership enforcement.** `internal/cli/launch_child_test.go:246` gives all three cases a requested UID different from the child’s effective UID. The child exits before inspecting file ownership. At line 260 the test constructs the expected refusal itself, so a passing vector establishes neither configure nor raw HTTP behavior. Control the effective UID and file owner independently, exercise the production configure and admission paths, and assert their actual responses and zero target invocations.

3. **Rare in normal use — the shipped child entry point discloses manager-derived values.** `internal/launcher/hosted_preflight.go:132` returns the literal environment ID, endpoint, provider instance and model. `internal/launcher/child.go:311` serializes them to stdout on a successful `launch-child --hosted-check`. The controller normally captures that pipe, but direct invocation exposes the values. Keep the comparison inside the child and return a success marker and opaque fingerprint. Verify with sentinels on stdout and stderr through the binary entry point.

## Notes

- **Plausible — misleading request logs.** `internal/cli/launch_child.go:182` records a successful `seat.start` API request when preflight succeeds, even though admission subsequently refuses the start. Give verified preflight a distinct symbolic event so operators and the acceptance harness can distinguish it from a successful start.
- **Plausible — ownership exception needs reconciliation.** The carry notes name two vector amendments. They do not list the `hc-seat-configure-reopen` binding change at `docs/design/slice-4-contracts/vectors/hosted.json:303` or the three hash updates beginning at `internal/contracttest/gates/testdata/slice4b-contract-pins.txt:71`. The commit credits the orchestrator with the pins. Record the exception or route those edits through WP01.
- The supplied checks report 68 passing Slice 4 vectors and a Darwin build. They do not include the macOS vector execution log required by the definition of done. The CI matrix is configured for both operating systems.
- I found no added test that registers or operates a real OS service, and no separate public-repository hygiene violation in the reviewed commit. This review was read-only.

REJECT
