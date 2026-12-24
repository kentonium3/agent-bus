# Migration vector gates

Build the current agent-bus and the S2 merge commit
`7e40c52ca0e811e298ecc13864478b6ed42851e0` (`FORMAT2_PIN` in
`.github/workflows/ci.yml` and `.github/workflows/slice1-shard.yml`), each
from its own checkout and module root. When you move the pin, change it in
both workflows and here. `TestCIWorkflowContract` compares the three.
Pass the executables as `--bin` and `--secondary-bin`. On Windows, use
`.exe` for both files.

Slice 1 also needs the last format-4 commit (`FORMAT4_PIN`, only in
`.github/workflows/slice1-shard.yml`), built the same way. Pass it as
`--secondary-format4-bin`.

```sh
go run ./internal/buildgate/vectorgate \
  --bin /example/bin/agent-bus --secondary-bin /example/bin/agent-bus-format2 \
  --secondary-format4-bin /example/bin/agent-bus-format4 \
  --select all-ci --require-zero-gaps docs/design/slice-1-contracts
go run ./internal/buildgate/vectorgate \
  --bin /example/bin/agent-bus --secondary-bin /example/bin/agent-bus-format2 \
  --select all-ci --require-zero-gaps docs/design/slice-5-contracts
```

CI runs slice 1 in native shards: four on Windows, three on Ubuntu and two
on macOS. To repeat one of them, build the candidate with
`-tags contractclock` and use the same revision, OS, shard and binaries:

```sh
go run ./internal/buildgate/vectorgate --shard 1/4 --logical-time \
  --bin /example/bin/agent-bus --secondary-bin /example/bin/agent-bus-format2 \
  --secondary-format4-bin /example/bin/agent-bus-format4 \
  --select all-ci --require-zero-gaps --vector-timeout 15m docs/design/slice-1-contracts
```

`--shard i/N` works only with `--select all-ci` on the slice-1 package. The
costs in `weights.json` place the vectors and do not change what runs. The
shard that owns `st-migrate-format-2` prints
`shard owns st-migrate-format-2` before it runs any vector.

`--result-file PATH` also records the passed and excluded IDs of a successful
shard in a new file. It needs both secondary binaries, `--logical-time`,
`--require-zero-gaps`, and `GITHUB_SHA`, `GITHUB_RUN_ID` and
`GITHUB_RUN_ATTEMPT` in the environment. The directory must exist. In CI,
`internal/buildgate/civerify` combines these results into the three required
slice-1 checks.

The runner probes the primary against the contract's current-format anchor.
Steps that select `format_2` use the secondary, which must configure a fresh
store at format 2. Each probe runs in its own workspace.

The format-1 fixture is the checksummed `store-slice1.db` from the slice-1
package. Slice 5 reads that same fixture from its declared base package.
For format 2, `configure_historical_store` configures a fresh store with the
pinned executable, verifies the source format and generation, and installs the
database and matching operator credential into the stopped fixture root. The
legacy-approval, scoped-approval and rollback vectors use the stopped-store
writer to add historical approval and credential rows. The rollback vector includes a
deliberately corrupt credential and checks the original row digests in both the
live database and the published source snapshot.

Each managed vector has a six-minute deadline, including fixture steps and
background work. If it expires, the gate records that vector as failed with
`timed out` and continues to the next vector. Override with
`--vector-timeout DURATION`. Failed steps include their source location and
redacted failure reason. Slice 4 uses `--require-zero-exclusions` and
`--trace-steps` to record successful steps too, without request or response
payloads.

For local Slice 6 runs, use the local selector to run the vectors that work
without a user service manager:

```sh
go run ./internal/buildgate/vectorgate \
  --bin /example/bin/agent-bus --secondary-bin /example/bin/agent-bus-format2 \
  --select all-ci-local --require-zero-gaps docs/design/slice-6-contracts
```

This lists `service:ci-only` vectors as service exclusions. Selecting `all-ci`
requests those vectors and reports `capability_absent: opt-in` when run without
the CI opt-in.

CI runs `all-ci --require-zero-gaps --require-opt-in`. The runner requires
both `AGENT_BUS_SERVICE_SMOKE=1` and `GITHUB_ACTIONS=true` before probing the
service manager. On macOS, add `--allow-capability service-manager` to accept
`capability_absent: gui_domain` when the runner lacks a GUI domain. The gate
reports accepted capability absences separately. Other capability absences
fail with this allowance enabled. Without the allowance they are gaps,
except that `--require-opt-in` always fails a missing opt-in.
