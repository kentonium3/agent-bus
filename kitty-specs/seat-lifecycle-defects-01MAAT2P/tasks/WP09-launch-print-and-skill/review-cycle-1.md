---
affected_files: []
cycle_number: 1
mission_slug: seat-lifecycle-defects-01MAAT2P
reproduction_command:
reviewed_at: '2026-12-21T02:49:51Z'
reviewer_agent: codex:gpt-6.2-astra:reviewer-renata
wp_id: WP09
---

Reviewer: Codex gpt-6.2-astra (high), cross-vendor, 2026-12-20. Round 1 of 2: REJECT.

**REJECT** — WP09 round 1, commit `1838a4c4`. The blocking defect is in the credential path used after a refused lookup.

1. **Plausible · blocking — `internal/install/launchprint.go:161`.** `launch print` calls `session.status` with an unbound client context. If the session bearer gets `unauthenticated` and a rotation is pending, `internal/cli/client.go:129` replays `session.join`. That replay can use the **base bearer** at `internal/cli/join.go:389`, promote the replacement credential, and retry the lookup. A command intended only to print a launch line can therefore change credential state and use authority beyond the conversation’s session bearer. The existing TLS test demonstrates this exact sequence and verifies that a bound call stops at the refusal (`internal/cli/recovery_test.go:145`, `:186`). Bind once with `Client.BindSession`, use that context for both status calls, and treat a binding failure or refusal as unavailable. Neither status request selects an operator bearer.

2. **Likely · result-code mismatch — `internal/install/launchprint.go:106`.** Start with an existing wake file created by `install configure`, then run `launch print --resume --workspace P` for the first time. Recording `P` triggers publication and returns `ok` with `mode: "resume"`. The published result table assigns `unchanged` to an existing file and reserves `ok` for a newly minted reference in `new` mode (`docs/design/slice-1-contracts/surfaces.md:1942–1943`). Preserve the existing-file result for a workspace-only update, or have the contract owner amend the table if `ok` should mean any rewrite.

3. **Rare · known limitation — `internal/install/launchprint.go:142`.** A Windows wake file copied to Unix can contain the schema-valid `C:/work`. Unix resolves that value relative to cwd, so a matching directory beneath cwd can pass `os.Stat` and yield a relative `cd` in the printed line.

**Keep the seat-workspace branch.** D100 explicitly selects the bus seat’s workspace when `--workspace` is omitted. The dated amendment removes the mismatch refusal. It retains that source rule (`docs/design/slice-1-contracts/freeze.md:347`, `surfaces.md:1931`). The injected row at `internal/install/launchprint_test.go:372` proves precedence but bypasses transport and credential selection. For round 2, replace that row’s stub with one fixture that observes both status requests and their session bearer.

**Keep the renderer change as scoped.** `launchPrintData` is the sole shipped `TextOutput` implementation (`internal/install/launchprint.go:22`). Only successful local, non-JSON results enter the changed branch (`internal/cli/render.go:50`). Other commands retain their existing output, and WP08 still owns wire-warning acceptance and validation at `internal/cli/client.go:182` and `:251`.

For ordinary native paths, missing directories and regular files return `workspace_missing` with `data.path`. The optional wake key uses the frozen native-path shape and survives `install configure`. The shared skill example and its golden check require `--relates-to <REQ>` and exclude `--to`. The new tests name their risks, both red logs show the claimed failures, and the production deltas match the cap increases exactly: install +105 and CLI +4. This was a read-only review. I did not run `go test`.

Orchestrator disposition: fix 1 (bind once with Client.BindSession; a binding failure or refusal = unavailable; a test observes both status requests and their session bearer, with no join replay) and 2 (an existing file updated only with a workspace keeps the 'unchanged' result). Item 3 (rare): a known limitation, not fixed. Seat-wins branch and renderer: kept, as the reviewer advised.
