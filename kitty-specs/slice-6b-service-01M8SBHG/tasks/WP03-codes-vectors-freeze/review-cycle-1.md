---
affected_files: []
cycle_number: 1
mission_slug: slice-6b-service-01M8SBHG
reproduction_command:
reviewed_at: '2026-12-01T19:50:12Z'
reviewer_agent: codex:gpt-6.2-astra:reviewer-renata
wp_id: WP03
---

WP03 review cycle 1 (Codex gpt-6.2-astra as reviewer-renata, 2026-12-01). REJECT, with 7 blocking findings. Fix all of them; the notes are non-blocking.

## Blocking findings

1. **A successful managed update cannot satisfy the frozen journal schema.** `schemas/local/update-journal.schema.json:77` requires every step’s `outcome` to be nonempty. WP10 T041 records an empty outcome on `finalizing` when the terminal decision has no failure reason. Allow an empty outcome specifically for `finalizing`, and validate a successful managed-update journal. [Journal schema](docs/design/slice-6-contracts/schemas/local/update-journal.schema.json:77)

2. **`svc-start-prefix-invalid` never delivers the invalid prefix to the product.** The vector sets `AGENT_BUS_TEST_UNIT_PREFIX=agent-bus-`, but the runner strips every vector-supplied `AGENT_BUS_*` variable. The child sees an ordinary start against an empty install and can return `release_invalid` before the expected prefix refusal. Provide a narrowly scoped way to exercise this invalid value while preserving the runner’s control of real-manager prefixes. Verify that the refusal occurs before any manager mutation. [Vector, line 2715](docs/design/slice-6-contracts/vectors/service.json:2715) · [Runner, line 66](internal/contracttest/run/cli.go:66)

3. **Two vectors fail during setup, before testing their named behavior.** `svc-start-listener-in-use` configures `other.listen` and compares the result with `server.listen`. The runner allocates distinct ports. Use `other.listen` in that expectation. `in-verify-live` configures `https://bus.example.test:8443` but expects the stored origin without `:8443`. Bind the configured origin or retain the port in the expectation. [Listener vector, line 2839](docs/design/slice-6-contracts/vectors/service.json:2839) · [Verify vector, line 3389](docs/design/slice-6-contracts/vectors/install-service.json:3389)

4. **`in-apply-service-stale-store` changes the generation too early to exercise the finalizer it asserts.** The vector lowers the generation and restarts the controller before invoking `install apply`. WP10 T039 recomputes the live plan digest at apply preflight, so the old approval is already stale before apply stops the controller. The vector then requires journal steps and restart evidence from a post-stop refusal. Inject the change after approval passes and before the locked comparison, or assert the preflight refusal here and cover post-stop recovery with a deterministic interleaving test. [Replacement, line 2256](docs/design/slice-6-contracts/vectors/install-service.json:2256) · [Journal assertion, line 2454](docs/design/slice-6-contracts/vectors/install-service.json:2454)

5. **Two successful scoped applies require exactly `data: null` after a managed restart.** WP10 T041 returns `data.controller` with the restart code and command when `controller_stopping` was recorded. A conforming implementation fails `in-apply-service-restart` and fails the setup for `in-rollback-service-restart`. Assert `data.controller.code == "ok"` and bind the rendered command in both places. [Apply vector, line 974](docs/design/slice-6-contracts/vectors/install-service.json:974) · [Rollback setup, line 3026](docs/design/slice-6-contracts/vectors/install-service.json:3026)

6. **The apply response cannot report a reachable automatic-rollback failure.** If the previous release fails verification during automatic rollback, `install apply` can return `previous_release_incomplete`. R1-4 requires that terminal code to survive finalization, but the apply response enum omits it. Add the code to the apply schema and allow its post-stop `data.controller` evidence. [Apply schema, line 15](docs/design/slice-6-contracts/schemas/cli/install.apply.response.schema.json:15) · [Rollback return site, line 149](internal/install/rollback.go:149)

7. **Recovery commands have two unrepresentable cases.** For a binary-only update with two active units, the plan requires `next_step.command: null` and a command per unit. The inherited envelope permits null only when a single `data.restart.command` exceeds 300 characters. Add a multi-unit branch directing the operator to `data.restart.units`. Separately, apply and rollback require a non-null `next_step.command` for `service_unverified`, even when the retained-installer command exceeds the envelope’s 300-character ceiling. Define a full-command fallback in `data` for that case and validate both branches. [Restart envelope, line 1493](docs/design/slice-1-contracts/schemas/envelope.schema.json:1493) · [Apply schema, line 358](docs/design/slice-6-contracts/schemas/cli/install.apply.response.schema.json:358) · [Rollback schema, line 270](docs/design/slice-6-contracts/schemas/cli/install.rollback.response.schema.json:270)

## Notes

- CR-2 checks out. The three codes have the planned catalogue text, status and exit, slice-6 delegation, and the designated literal CI expectations. The start and stop response schemas carry the planned code sets and stop outcomes, including `unclean`.
- The journal result enum covers the reachable close codes. CR-1 keeps the new plan and response members optional and the generation floor required. The journal adds no top-level or step members. The 6a reader retains the plan as raw JSON, which preserves its ability to read closed 6b journals.
- All 22 requested IDs are present. All eight real-manager IDs listed for WP12 carry `service:ci-only`. A ninth, `svc-start-listener-in-use`, also carries the marker. Keep that protection because WP09 registers before the listener check, and align the acceptance list so its CI execution is explicit. In `svc-start-stop`, ignoring all of `/data` also lets `forced` or `unclean` satisfy the ordinary graceful-stop example. [Stop expectation, line 408](docs/design/slice-6-contracts/vectors/service.json:408)
- D51–D56 record E1, CR-1 through CR-4, Q1 and the package freeze. I independently matched all six row hashes to the committed pin. All 21 changed files are within the WP prompt’s ownership list, including the schema-count test.
- The added file content showed no secrets or personal paths. The commit body includes a personal name and an internal reviewer-suspension detail. Omit that sentence from the public integration message. This was a read-only review. The build, test and gate results are the orchestrator’s reported runs.

