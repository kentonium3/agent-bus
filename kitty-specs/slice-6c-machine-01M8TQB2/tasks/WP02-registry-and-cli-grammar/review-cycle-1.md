---
affected_files: []
cycle_number: 1
mission_slug: slice-6c-machine-01M8TQB2
reproduction_command:
reviewed_at: '2026-12-02T10:01:02Z'
reviewer_agent: codex:gpt-6.2-astra:reviewer-renata
wp_id: WP02
---

## Blocking findings

1. **Plausible · data loss.** `internal/install/controller_service.go:136` checks the destination file only when a `none` registration already exists. On first start with no record, Task Scheduler can report the task absent while `units/<unit>.xml` contains an existing file. Provisioning then overwrites that file. Apply the slot check to both first start and promotion. Add a fake-manager test that places sentinel bytes at the XML path and verifies that start refuses before changing them.

2. **Likely · test isolation.** `docs/design/slice-6-contracts/vectors/install-register.json:253` invokes production `install register` in the local `in6c-register-none` vector. That reaches `internal/install/register.go:104` and queries the host manager at `internal/service/record.go:263`. On Linux it also invokes `systemctl --user show-environment`. These are read-only calls, but they occur outside the required CI opt-in. Give the local vector an isolated manager observation and retain the native slot check in guarded CI. Verify that the local vector launches zero native manager commands.

## Notes

- **Plausible · managed replay.** `internal/install/register.go:92` discards whether `ourUnit` found a registered command and never verifies the recorded file digest. A missing Windows task and XML, or an edited systemd fragment with the same loaded command, can yield `unchanged`. Verify the adapter-specific command and file evidence before reporting an exact replay, including the valid stopped launchd case.
- **Plausible · Windows ownership.** `internal/install/register.go:99` accepts any readable run record when a Running task reports PID zero. A stale run record can therefore satisfy the held-lock check. Use WP04’s planned `LastRunTime` correlation for this replay path and cover stale evidence with a fake scheduler.
- **Plausible · systemd cleanup.** `internal/service/record.go:325` can unlink an inactive but enabled unit and reload systemd while leaving its `default.target.wants` symlink behind. Disable the verified unit before unlinking its fragment and cover the enabled-but-inactive case.

The four contract and vector-pin edits were explicitly sanctioned. The other out-of-scope paths in the range were workflow metadata. I found no raw manager output, environment dump, or public-hygiene violation in the reviewed changes.

The supplied checks report zero validation errors for slices 1, 5, and 6. `go test ./...` remains red on the size gate: install is 5,913/5,800 lines and service is 1,947/1,700. WP08 owns final gate measurement. The register vectors await WP04/WP07 integration. This review was read-only and used the orchestrator’s test results.

REJECT
