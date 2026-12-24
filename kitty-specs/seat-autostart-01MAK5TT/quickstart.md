# Quickstart: Seat autostart

Scratch fixtures only; never a live host (C-005).

| # | Check | Owner test or vector |
|---|---|---|
| 1 | Linux with lingering: `autostart enable` renders a oneshot unit with RemainAfterExit, KillMode=process, `autostart run`, both XDG homes, no `--root` | `TestAutostartUnitRendering/systemd` (`entry-autostart-unit`) |
| 2 | Linux without lingering: refusal names `loginctl enable-linger` | `TestAutostartUnitRendering/linger` |
| 3 | macOS: RunAtLoad and AbandonProcessGroup true, same profile | `TestAutostartUnitRendering/launchd` |
| 4 | Windows: enable and disable refuse `unsupported` (#254), nothing created or removed | `TestAutostartUnitRendering/windows` |
| 5 | Controller unit and record unchanged across enable/disable | `TestAutostartUnitRendering/controller`, `TestAutostartKindControllerRatchet` |
| 6 | One subcase per reconciliation row (held, new, resume, expired, alive ×2, reboot-new, reboot-resume, same-boot, unknown, removed, endpoint) | `TestAutostartReconcileTable` (`entry-autostart-run`) |
| 7 | No credential → `credential_missing` exit 2; bus stopped → `bus_unreachable` exit 3 | `entry-autostart-refusals` |
| 8 | Consent attempted after every terminal dispatch | `entry-consent`, consent call test |
| 9 | Native: seat survives runner exit, unit stop and disable; rerun leaves it; unmarked seat untouched (Linux, macOS) | CI native-survival job evidence |
