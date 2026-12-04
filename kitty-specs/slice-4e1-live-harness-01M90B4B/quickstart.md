# Quickstart · Slice 4e.1 verification

*Updated by lead re-scope ruling 2026-12-04. The offline provider-sequence check replaces the barrier rehearsal. Live checkpoint kill/reopen and the barrier move to Slice 4e.2.*

## Offline (CI and driver)

Run from the repository root with the module's local toolchain and network access off. The focused WP03 offline test (`TestHostedProviderSequence`) uses the existing 4d managed fixture. Its setup needs absolute paths for both 4d binaries, supplied here by the same untagged real-time controller. The existing logical-time managed vectors keep their own handoff.

```bash
export GOTOOLCHAIN=local GOPROXY=off GOWORK=off GOVCS='*:off'
go test -mod=readonly -count=1 ./...
work4e="$(mktemp -d)"
go build -mod=readonly -o "$work4e/agent-bus" ./cmd/agent-bus
AGENT_BUS_4D_PRODUCT_BIN="$work4e/agent-bus" AGENT_BUS_4D_CANDIDATE_BIN="$work4e/agent-bus" \
  go test -mod=readonly -count=1 -tags hostedintegration ./cmd/agent-bus \
  -run '^TestHosted(TTY.*|LiveGuard.*|ProviderSequence)$'
AGENT_BUS_4E1_LIVE=1 go test -mod=readonly -count=1 -v -tags hostedintegration \
  ./cmd/agent-bus -run 'TestHostedLive'
go test -mod=readonly -count=1 ./internal/contracttest/gates
go run -mod=readonly ./cmd/contract-test validate docs/design/slice-4-contracts
```

The broad tagged invocation must succeed and report the exact `TestHostedLive` skip with the selector-specific reason, before setup or discovery. The untagged suite leaves the live test absent. The Slice 4d managed vectors must still pass for both providers, with zero skips.

## Live run (driver, only on Kent's go in the driver session)

*Live driver steps amended by lead re-scope ruling 2026-12-04, with the existing D1/D2 setup and teardown.*

1. Wait for Kent's explicit go in the driver session. Check the T3 build against the 4d pin. Brief Kent that the provider CLIs use his real `~/.claude` and `~/.codex` accounts.
2. Build the tagged test executable without `contractclock` and start it in Kent's private foreground controlling terminal. Supply the disposable project, provider set (default both), expected instance and actual model per provider, the machine context (a symbolic label for the host running the harness) and the account per provider (a symbolic label naming which of Kent's provider CLI logins is used; never a credential), and the private evidence path as run parameters. *(FR-003; analysis run 4 C5, 2026-12-04)* The live entry point uses its own harness inputs. The 4d fixture binary variables above are for offline verification.

   ```bash
   work4e="$(mktemp -d)"
   go test -mod=readonly -c -tags hostedintegration -o "$work4e/hosted-live.test" ./cmd/agent-bus
   AGENT_BUS_4E1_LIVE=1 "$work4e/hosted-live.test" -test.run '^TestHostedLive$' -test.v -test.timeout 25m
   ```

   The internal 15-minute finish-or-fail budget includes teardown verification and reaping all children.
3. After the guard passes, the harness exclusively creates its private marker-bearing base and displays the path to Kent. Kent starts T3 with `--base-dir` set to that base and signs in. Before credentials, the harness applies 4d's runtime-record owner, mode and loopback origin checks and compares the `environmentId` recorded at setup.
4. Kent runs `t3 pair --base-dir <base>` with both scopes in his own private terminal, then types the code once into the harness's prompt (echoed to the tty only since the C-001 echo amendment, Kent 2026-12-04). The step-by-step desk procedure is [live-run.md](live-run.md), which supersedes the operator steps here.
5. For each selected provider, select the expected provider instance and model, create one thread, and verify its exact Lookup projection, including zero messages and runs. Check each real reply against the shape established by the double. Retry the same row's attempt with only the payload changed. Require `retry_key_reused` with zero pre-write trips. SC-002 requires both providers.
6. Teardown covers interruption from grant issuance onward. Kent revokes any unused grant and, for any issued bearer, revokes the session while T3 is reachable. The harness verifies rejection from the witnessed server. Once grant disposition and credential rejection are verified as applicable, Kent stops T3 and removes the base. The harness verifies base absence and deletes nothing. Unknown disposition or unverified rejection or base absence leaves teardown incomplete.
7. Canary-scan every required capture and the serialized evidence before creating the evidence file. A hit or unavailable required capture prevents acceptance. Carry only the symbolic summary into the mission record.

**Operator cleanup addendum (lead pre-ruling 2026-12-04).** The harness keeps controller state, including each suite's `t3-pairing.json` with the now-revoked bearer, in a private 0700 `hosted-private-*` directory beside the evidence directory. Kent removes `hosted-private-*` only after the test exits, because the harness reads the controller logs from it after the `removed` prompt (corrected 2026-12-04, post-merge Codex review; see live-run.md). The harness deletes nothing.
