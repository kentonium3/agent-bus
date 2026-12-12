# Quickstart · Program messaging verification

Toolchain: Go 1.27.4 (`GOTOOLCHAIN=local GOPROXY=off GOWORK=off`). Never touch the Python bus, a live Go root, `~/.codex`, or any bearer or state file outside the isolated root below. Never print the environment.

## Offline, every WP

1. `gofmt -l .` prints nothing (CI runs exactly this, `ci.yml:35`).
2. Run the targeted tests for the WP:
   - `go test ./internal/messaging ./internal/governance ./internal/membership ./internal/wake ./internal/storage ./internal/cli`
   - `go test ./internal/contracttest/...` (vector schema validation, frozen IDs, freeze-row pins)
   - if a `freeze.md` row changed: `go test ./internal/contracttest/gates -run TestFreezeRows$ -update-freeze-rows`, then commit the pin
   - if a slice-4b-pinned file changed (WP04: slice-5 enums): `go test ./internal/contracttest/gates -run TestSlice4bContractPins$ -update-slice4b-pins`, then commit the pin
   - `go test ./internal/buildgate` (caps rise only by measured delta, with the reason, in the same commit)
3. Once before calling the WP verified: the untagged `go test ./...`.

## Real-binary vectors

Build both binaries from their own trees, as in `internal/buildgate/vectorgate/README.md` and CI (`.github/workflows/ci.yml`); the format-2 pin is `FORMAT2_PIN` at `ci.yml:12`, built from `git archive`, never a worktree:

```sh
go build -tags contractclock -o $PMBIN/agent-bus ./cmd/agent-bus          # candidate (the clock wire needs the tag)
mkdir -m 0700 $PMBIN/format2-src && git archive 7e40c52ca0e811e298ecc13864478b6ed42851e0 | tar -x -C $PMBIN/format2-src
(cd $PMBIN/format2-src && go build -o $PMBIN/agent-bus-format2 ./cmd/agent-bus)
go run ./internal/buildgate/vectorgate --logical-time --bin $PMBIN/agent-bus --secondary-bin $PMBIN/agent-bus-format2 \
  --select all-ci --require-zero-gaps docs/design/slice-1-contracts      # msg-program-*
go run ./internal/buildgate/vectorgate --logical-time --bin $PMBIN/agent-bus --secondary-bin $PMBIN/agent-bus-format2 \
  --select all-ci --require-zero-gaps --require-zero-exclusions docs/design/slice-4-contracts   # ho-program-excluded
go run ./internal/buildgate/vectorgate --logical-time --bin $PMBIN/agent-bus --secondary-bin $PMBIN/agent-bus-format2 \
  --select all-ci --require-zero-gaps docs/design/slice-4a-contracts     # wake-program-event
go run ./internal/buildgate/vectorgate --logical-time --bin $PMBIN/agent-bus --secondary-bin $PMBIN/agent-bus-format2 \
  --select all-ci --require-zero-gaps docs/design/slice-5-contracts      # D86 enums
```

`--logical-time` is mandatory, as in CI (`ci.yml:144,308,404,521`): the harness hold for `msg-program-listen` and `msg-program-held-revoked` needs the contract-clock wire. `--require-zero-exclusions` applies to slice-4 only, as in CI.

`$PMBIN` is a 0700 directory under `~/agent-notes/agent-bus-go-p5/` (durable files stay out of /tmp). Each vector runs on its own temporary root and port. `msg-program-three-projects` is the SC-001 owning check.

**When:** WP03 runs the slice-1 gate early and requires green only for its own vectors (`msg-program-send-addressed`, `-room-wide`, `-kinds`, `-reply`, `-replay`, `-delivery-view`, `-inbox`) and slice-4 `ho-program-excluded`; none of them calls `program.read`. Every other new-vector failure at that point is expected. The full slice-1, slice-4 and slice-5 gates must be green after WP04. WP05 attaches a `wake-program-event` pass log from a WP02+WP03+WP05 candidate before review. WP06 runs the joined candidate below.

## Joined candidate (WP06, all six WPs merged in the WP06 lane worktree)

Every slice gate CI runs, with CI's flags and expected counts, plus the untagged and tagged suites. Any red blocks WP06; report the failing id and step to the lead.

```sh
J=$HOME/agent-notes/agent-bus-go-p5/pm-bin/WP06-joined; mkdir -p -m 0700 "$J"
go build -tags contractclock -o "$J/agent-bus" ./cmd/agent-bus                      # slices 1, 4, 4a, 5
go build -o "$J/agent-bus-release" ./cmd/agent-bus                                   # slice-4 release control; slice-6 candidate (CI builds slice 6 untagged)
go build -tags hostedintegration,contractclock -o "$J/agent-bus-tagged" ./cmd/agent-bus
go test -c -tags hostedintegration,contractclock -o "$J/hosted-integration.test" ./cmd/agent-bus
mkdir -m 0700 "$J/format2-src" "$J/format3-src"
git archive 7e40c52ca0e811e298ecc13864478b6ed42851e0 | tar -x -C "$J/format2-src"   # FORMAT2_PIN
git archive 8a5cd96cbad2478d309cbda7bc40f8cc616a75a1 | tar -x -C "$J/format3-src"   # slice-4 base pin (ci.yml:343)
(cd "$J/format2-src" && go build -o "$J/agent-bus-format2" ./cmd/agent-bus)
(cd "$J/format3-src" && go build -o "$J/agent-bus-format3" ./cmd/agent-bus)
go run ./internal/buildgate/vectorgate --logical-time --bin "$J/agent-bus" --secondary-bin "$J/agent-bus-format2" \
  --select all-ci --require-zero-gaps docs/design/slice-1-contracts 2>&1 | tee "$J/slice1.txt"
AGENT_BUS_4C_BASE_BIN="$J/agent-bus-format3" go run ./internal/buildgate/vectorgate --bin "$J/agent-bus-format3" \
  --secondary-bin "$J/agent-bus-format2" --select all-ci --require-zero-gaps --require-zero-exclusions --trace-steps \
  "$J/format3-src/docs/design/slice-4-contracts" 2>&1 | tee "$J/slice4-base.txt"
grep -Fx 'passed (60)' "$J/slice4-base.txt"
AGENT_BUS_4C_BASE_BIN="$J/agent-bus-format3" AGENT_BUS_4D_PRODUCT_BIN="$J/agent-bus-release" \
AGENT_BUS_4D_TEST_BIN="$J/hosted-integration.test" AGENT_BUS_4E2A_TAGGED_CANDIDATE_BIN="$J/agent-bus-tagged" \
  go run -mod=readonly ./internal/buildgate/vectorgate --logical-time --bin "$J/agent-bus" --secondary-bin "$J/agent-bus-format2" \
  --select all-ci --require-zero-gaps --require-zero-exclusions --trace-steps docs/design/slice-4-contracts 2>&1 | tee "$J/slice4.txt"
for line in 'passed (82)' 'product failures (0)' 'harness gaps (0)' 'declared OS exclusions (0)'; do grep -Fx "$line" "$J/slice4.txt"; done
# then the hosted.json id and step greps exactly as ci.yml:409-424 lists them, against "$J/slice4.txt"
go run ./internal/buildgate/vectorgate --logical-time --bin "$J/agent-bus" --secondary-bin "$J/agent-bus-format2" \
  --select all-ci --require-zero-gaps docs/design/slice-4a-contracts 2>&1 | tee "$J/slice4a.txt"
go run ./internal/buildgate/vectorgate --logical-time --bin "$J/agent-bus" --secondary-bin "$J/agent-bus-format2" \
  --select all-ci --require-zero-gaps docs/design/slice-5-contracts 2>&1 | tee "$J/slice5.txt"
go run ./internal/buildgate/vectorgate --bin "$J/agent-bus-release" --secondary-bin "$J/agent-bus-format2" \
  --select all-ci-local --require-zero-gaps docs/design/slice-6-contracts 2>&1 | tee "$J/slice6.txt"
go build ./... && go vet ./...
for s in 1 4 4a 5 6; do go run ./cmd/contract-test validate docs/design/slice-$s-contracts; done
AGENT_BUS_FORMAT2_BIN="$J/agent-bus-format2" AGENT_BUS_FORMAT3_BIN="$J/agent-bus" \
  go test -count=1 -v -run '^(TestRestoreRehearsals|TestMigrationRollbackRehearsal|TestCompactRehearsal|TestOI56StrictReopen|TestOI56MigrationRehearsal)$' ./internal/e2e 2>&1 | tee "$J/rehearsals.txt"
! grep -q -- '--- SKIP: TestMigrationRollbackRehearsal' "$J/rehearsals.txt"   # as ci.yml:525-530
go test ./...                                                                        # untagged
go test -tags contractclock ./...                                                    # tagged (CI: ./internal/api ./internal/contracttest/clockwire)
go test -count=1 -tags hostedintegration ./internal/contract
go test -mod=readonly -count=1 -tags hostedintegration ./internal/api ./internal/cli ./internal/install ./internal/hostedtransport/... ./internal/membership
```

Slice 6 is the one local difference from CI: CI runs `--select all-ci --require-opt-in` (`ci.yml:608`), and the runner probes the user service manager only when `GITHUB_ACTIONS=true` and `AGENT_BUS_SERVICE_SMOKE=1`. Locally that would either fail on the missing opt-in or touch the host's user service manager (C-003), so the joined run uses the README's local selector `all-ci-local`; the `service:ci-only` vectors run in the PR's CI. The CI slice-4 job also runs the hosted-integration test binaries listed at `ci.yml:349-378`; the last tagged command covers the `internal/...` packages, and the `./cmd/agent-bus` hosted-integration tests run only in the PR's CI.

## Baseline upgrade run (NFR-005 owner, WP06, once)

The `98388b5` binary never changes, so one recorded run on the final candidate is the owning check (plan PD-14, ruled by the mission owner 2026-12-12). Isolated root, fresh hat and port; never a live root.

1. Build the baseline from an exported tree, not a worktree: `git archive 98388b5 | tar -x -C <base-src>`, then `go build -o $PMBIN/agent-bus-98388b5 ./cmd/agent-bus` there.
2. With the **baseline** binary, follow `scripts/live-check.sh --dry-run` steps for a root with projects `pa` (`lead`, `worker`) and `pb` (`lead`). Then: `pa` lead assigns work to `pa` worker and the worker does not begin it (open obligation and pending request delivery); `pa` lead sends a `question` to the worker (pending delivery); the operator configures program `pm` over `pa`, `pb` with no filter and both leads acknowledge it. Record `program status --program pm`, the worker's `message read` and `work read --view assigned`.
3. Still on the baseline, with the server running: `agent-bus controller snapshot --root <root> --json`. Keep the returned database and its `.manifest.json` under `<root>/snapshots/`; this pair is the **recovery input** the upgrade note names. Then stop the controller.
4. Start the **candidate** on the root. Without re-joining, the same reads as step 2 return the same deliveries, obligation and binding, and both leads are still `current` in `program status`.
5. With the candidate: configure `pm` with a leads-only `role_filter`, re-acknowledge, and send one program message. Stop the controller and copy the stopped root to `<root>.widened`. This copy is the **refusal-test clone** only; it is never a recovery input.
6. The baseline binary's server start on `<root>.widened` is refused with `record_corrupt` and writes nothing; the candidate starts on `<root>.widened` and serves `program read`.
7. Recovery check: on `<root>.widened` with the server stopped, the baseline's `agent-bus controller restore --root <root>.widened --snapshot <name>` (with the `--confirm` digest it asks for) accepts the snapshot pair from step 3 (copy it into the clone's `snapshots/` first), after which the baseline starts and step 2's records are back and the candidate's program write is gone.
8. Archive the step envelopes after the key-name scan below. Remove the roots.

## Reviewer walk-through on an isolated root (optional evidence, outside the acceptance budget)

This uses Kent's standing go for the Go bus on isolated roots, hats and ports on this machine. Pick an unused port and a fresh hat. The root must not exist.

1. Run steps 01-07 of `scripts/live-check.sh --dry-run --bin <candidate> --root <newroot> --hat pm-check --port <port>`, using the exact commands that dry run prints. Then repeat steps 04-09 for three projects `pa`, `pb` and `pc`, each with a `lead`, and with a `worker` in `pa`. Each actor uses its own `XDG_CONFIG_HOME` and `XDG_STATE_HOME` under `<root>/work/<actor>`, as the dry run says.
2. Operator: `agent-bus program configure --export-file <work>/program.json --json`. The file holds:
   ```json
   {"schema_version": 1, "program": "pm", "projects": ["pa","pb","pc"],
    "directives": ["Discuss cross-project changes."],
    "role_filter": [{"project":"pa","roles":["lead"]},{"project":"pb","roles":["lead"]},{"project":"pc","roles":["lead"]}]}
   ```
3. Each lead runs `agent-bus governance inspect --conversation <c> --scope program:pm --json`, then `agent-bus governance acknowledge --conversation <c> --scope program:pm --digest <digest> --json`.
4. `pa` lead runs `agent-bus message send --conversation <pa-lead> --program pm --kind question --to pb:lead --to pc:lead --body-file <work>/q.txt --json`. Expect one message with `conversation: program:pm` and two deliveries.
5. `pb` and `pc` leads each run `agent-bus program read --conversation <c> --program pm --json`. Each sees the question.
6. `pb` lead runs `agent-bus message reply --conversation <pb-lead> --reply-to <m> --body-file <work>/a.txt --json`. `pa` lead's `agent-bus message read --conversation <pa-lead> --json` shows the reply, and `agent-bus message delivery --conversation <pa-lead> --message <m> --json` shows both recipients.
7. The leads-only filter: the `pa` worker's `program read`, `program status --program pm` and `message send --program pm` return `not_member`. The `pa` lead's program-wide send (no `--to`) reaches `pb` and `pc` leads only.
8. Wake demo: start a Claude Code session for the `pb` lead with the attach channel (`agent-bus attach --conversation <pb-lead>` as its MCP server, per the slice-4a install), with `wake=on`. Repeat step 4. The session gets one channel event with `meta.decision_id = program:pm:<m>`. Answer with `reply_to_bus {decision_id, body}`. Calling it again identically returns the same reply.
9. Stop the controller. Archive `<root>/work/steps/*.json` as evidence after a key-name scan of the envelopes (`grep -l '"bearer\|secret\|retry_key\|nonce' …` must match nothing). Never open bearer files. Remove the root.

## What a reviewer checks first

- The `deliveries.go` scope fix, and that no `program:` conversation reaches a project equality check (`git grep -n "Conversation" internal/messaging`).
- One `eligible()` used by explicit entries, role expansion, snapshot, reply author and reads; lease deadline included.
- Program gates on `message.delivery` and `message.ack`; `not_found` on handover claim, its replay, confirm and reconcile.
- `Scope` and `Replay` hooks on both `message.send` and `message.reply`; the reply scope comes from the stored parent. `Replay` hooks on `message.ack` and on `governance.acknowledge` for program scopes.
- Program writes keep grant-first order; qualified role addresses are `lead`/`worker` only.
- The program notice names `--conversation` and `--scope program:<P>`; the project notice text is unchanged.
- The inbox gate is evaluated per read snapshot (held reads included).
- `reply_to_bus` ids are armed only by a written notification line.
- `role_filter` is absent from the digest when it is unset (`program-configure-unchanged` stays green).
