---
affected_files: []
cycle_number: 1
mission_slug: slice-6b-service-01M8SBHG
reproduction_command:
reviewed_at: '2026-12-02T01:18:09Z'
reviewer_agent: codex:gpt-6.2-astra:reviewer-renata
wp_id: WP09
---

WP09 review cycle 1 (Codex gpt-6.2-astra, low effort). REJECT. Driver's lean disposition under Kent's 23:24Z rule:
- Finding 1 (two install roots starting the SAME bus concurrently on first registration): a DOCUMENTED LIMIT under the lead's R1-5 ruling (moving or sharing a unit across install roots goes to 6c). Rare in normal use, and no bus data is lost. Add only a code comment at the registration site. Don't build create-only or serialization machinery.
- Finding 2 (an environment-derived unit.file in the service_unverified refusal): FIX. This is R1-10, strict: report the location as unknown/omitted unless it's verified, and add the marker test.
- Note (Available deadline maps to service_unverified/unknown): FIX. It's cheap, and a stalled probe is ordinary.

## Blocking findings

1. **Plausible · R1-5 ownership violation with actual data loss.** Two install roots can start the same bus concurrently. They take different install locks but derive the same unit name. Both can observe a free store and an absent unit before either registers it. The second registration can then overwrite the first install’s definition, leaving both installs with ownership records. Make first registration atomic and create-only, or serialize the ownership check and publication by unit identity. Add a fake-manager test that pauses both starts after the absence check and verifies that the loser returns `other_install` without changing the winner’s definition. [controller_service.go:252](internal/install/controller_service.go#L252)

2. **Plausible · R1-10 environment disclosure.** On Linux, a first start with no record and an unknown manager state returns `service_unverified` with `unit.file` derived from the CLI process’s `XDG_CONFIG_HOME` or `HOME`. That exposes a caller environment value even when systemd uses a different directory and no file was registered. Report a verified unit location or represent the location as unknown. Cover this refusal with a marker in the caller’s `XDG_CONFIG_HOME` and assert that it is absent from stdout and stderr. [controller_service.go:387](internal/install/controller_service.go#L387)

## Notes

- **Plausible · timeout misclassification.** If `Available` reaches its deadline, the handler reports `service_unavailable` with a reason such as `no_user_manager`. A stalled probe establishes only that the state is unknown. Map deadline expiry to `service_unverified` with `observed: "unknown"` and test a stall during `Available`. The existing stall test exercises `Stop`. [controller_service.go:127](internal/install/controller_service.go#L127)
- The two schema edits, D56 freeze note, and regenerated pin were sanctioned. The added tests use injected manager runners. I found no real OS service operation in those tests or public-hygiene issue in the committed text.
- The recorded checks show zero validation errors for slices 1, 5, and 6, and 5,088 install lines against the 5,800 limit. The commit reports 10 vector passes and three OS/opt-in cases pending. Those three remain unverified by the supplied local run.

