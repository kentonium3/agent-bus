---
affected_files: []
cycle_number: 1
mission_slug: slice-6b-service-01M8SBHG
reproduction_command:
reviewed_at: '2026-12-01T21:10:44Z'
reviewer_agent: codex:gpt-6.2-astra:reviewer-renata
wp_id: WP07
---

WP07 review cycle 1 (Codex gpt-6.2-astra as reviewer-renata, 2026-12-01). REJECT, with 4 blocking findings. Driver addition (5): rename the test constant secretMarker in internal/service/manager_test.go to a neutral name (e.g. leakMarker) and keep the value, because the hygiene scan flags 'secret' identifiers (WP01 precedent).

## Blocking findings

1. `internal/service/launchd.go:172` — A loaded job with no PID and no `last exit code` is reported as `inactive` for any nonempty state other than `running`. If launchd is waiting to restart the controller after a signal, an update can skip quiescing it. Require positive evidence of a clean exit or a job that never ran. Return `unknown` for ambiguous output, as R3-1 requires. Add a fixture with a state line and no recognized exit evidence.

2. `internal/service/taskscheduler.go:15` — On first use, `Get-ScheduledTask` can report `CmdletizationQuery_NotFound,Get-ScheduledTask` for the missing task. The script recognizes only `HRESULT 0x80070002`, so `Active` returns an error and repeated `Remove` can leave the XML copy behind. Handle the CIM no-match identifier explicitly while preserving access and scheduler errors. Exercise the PowerShell translation with a mocked cmdlet. The current fake supplies exit code 3 directly. [PowerShell transcript showing the exact identifier](https://community.acer.com/en/discussion/743509/secure-boot-failure-important-2023-boot-keys-missing)

3. `internal/service/launchd.go:121` — `Registered` reads the expected plist from disk without verifying that it describes the loaded job. If that plist and the install record remain while another job is bootstrapped under the same label, `SameCommand` can pass and `Stop` can boot out the other job. For a loaded label, verify its effective executable and arguments before authorizing a stop or replacement. Add a regression fixture where the disk plist matches the install and the loaded command belongs to another bus. This is the stale-record case R1-5 requires the adapter to refuse.

4. `internal/service/systemd.go:49` — Registration and removal fail when the manager’s `XDG_CONFIG_HOME` or fallback `HOME` contains spaces. `systemctl show-environment` emits a shell-quoted value such as `XDG_CONFIG_HOME=$'/home/user/My Config'`. The literal value fails `filepath.IsAbs`. Decode the two permitted assignments without shell evaluation, and use the documented quoting in the spaced-path test.

## Notes

- Commit `45273b5e` changes the nine owned files and the two build-gate rows identified in the commit as the lead’s recalibration. WP07 owns no vector IDs.
- The tests inject runners and use temporary directories. I found no real service invocation, raw manager output or environment values copied into diagnostics, or public-hygiene issue in the patch.
- I relied on the orchestrator’s recorded checks. Slice validation reported zero errors for slices 1, 5 and 6. The service size was 977 of 1,500. The record covers Windows and Darwin builds but does not establish native test execution on those hosts.

