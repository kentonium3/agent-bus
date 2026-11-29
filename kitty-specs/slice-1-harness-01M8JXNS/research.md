# Research: Slice 1 contract-test harness

Decisions taken during planning, from the frozen package, the runner code on `main`
(d78849d), agent-bus#4 and agent-bus#6.

## R-01 Pending inventory

- **Decision:** target the 50 CI vectors pending today; leave the 4 `ci: false` pending.
- **Rationale:** measured with the runner's own `Preflight` over the frozen package in
  managed mode (Linux): 54 pending; per-vector needs listed in plan.md Summary. The two
  `ci: false` vectors beyond the rehearsal file need `rule_sweep_hold`, a server-side
  fault injector.
- **Alternatives considered:** building `rule_sweep_hold` in the harness. Rejected: it
  pauses the server's own rule sweep, so it needs a product hook, out of scope.

## R-02 Action registry before the parts

- **Decision:** WP01 replaces the hard-coded harness `switch` and preflight prefix list
  with one registry.
- **Rationale:** six parts would otherwise all edit `harness.go` and `preflight.go`,
  serialising the Codex runs and inviting merge conflicts.
- **Alternatives considered:** one WP per part editing the switch. Rejected for the
  conflicts.

## R-03 Fake provider delivery

- **Decision:** the fake provider is code in `internal/contracttest/fakeprovider`,
  reached through a hidden entry of the contract-test executable; `provider.program`
  points at a small launcher for it in the vector workspace.
- **Rationale:** the runner is used against the real binary, not only in tests, so the
  program cannot live in `testdata`. One executable keeps the runner a single build.
- **Alternatives considered:** a separate `cmd/fake-provider`. Rejected: a second binary
  to build and locate.

## R-04 C17 success status source

- **Decision:** parse the Transport table in `surfaces.md`.
- **Rationale:** it is the normative source and already lists one `ok` status per
  operation; the vectors match it today.
- **Alternatives considered:** a new per-operation field in `catalogue.json` or the
  response schemas. Rejected: a contract change with no gain.

## R-05 C17 pre-scan

- **Decision:** expect no vector fixes.
- **Rationale:** a scan of every expected body (fixtures included) found no
  `replayed` other than `true`, `retry_after_seconds` only on `busy`, and every `ok`
  HTTP step at its Transport-table status. Both members are defined only in
  `envelope.schema.json`.

## R-06 N3 handling

- **Decision:** document that `fake_provider_assert` checks the most recently started
  provider.
- **Rationale:** `cl-install-conversation` asserts each provider immediately after
  starting it, so the rule fits the frozen vector with no change.

## R-07 Store-reader seam

- **Decision:** use the agreed `stoppedstore` interface (contracts/store-reader-seam.md)
  behind a local interface with a fake.
- **Rationale:** worker B owns the package; the local interface lets WP06 and the stub
  tests proceed before it is on `main`.

## Supply chain

No dependency is added, upgraded or removed by this mission. bbolt reaches the runner
only through mission A's package, which carries its own dependency review.
