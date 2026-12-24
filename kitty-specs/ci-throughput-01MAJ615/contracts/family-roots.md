# Family roots

> **2026-12-24: the job skipping described here was dropped.** Only the shards and the nightly and manual runs are on `main`. See [what was delivered](../delivery.md).

D1 owns the reviewed `internal/buildgate/ciroots.json` and the ordinary workflow consistency test. C reads the table in the tested checkout using the standard library. It uses test directories and explicit reader edges only. Develop C against fixtures; a missing/unreadable production table means full. The same declarations supply program, package, checkout and tag evidence for the workflow test.

**Root table wire format.** The JSON object has two arrays, `roots` and `readers`. A root is e.g. `{"family":"slice4","kind":"test","path":"internal/api","tags":["hostedintegration"],"os":["darwin","linux"],"tree":"current"}`. Use `kind` = `program` or `test`, empty tags for default, GOOS names and `tree` = `current`, `format2`, `format3`, `format4` or `pre6b`. A reader is a family, directory prefix, filename suffix and excluded directory prefixes, e.g. `{"family":"slice4","under":"internal","suffix":".go","exceptSuffix":"_test.go","exceptDirs":["internal/storage/storagetest"]}`. Match prefixes at directory boundaries; global full triggers such as testdata take precedence. If the reader has no suffix or directory exclusions, encode `exceptSuffix` as an empty string and `exceptDirs` as an empty array. Mode C needs only current tested roots and reader edges; derive seat-entry targets separately. The table for the static workflow check includes both kinds and all trees.

Paths below are module-relative. Default means no build tags; each tag set is exact. Braces expand literal alternatives. A trailing `/...` includes the directory and its Go package descendants. Union native contexts before deciding whether to run the whole family. Reserve a separate table context for immutable pinned checkouts so that their build commands are checked without treating their independent source as changed PR code. The workflow test matches declared roots back to actual direct or subprocess command sites. A pinned contract data argument leaves the program’s checkout unchanged. See the [workflow drift test](jobs.md#workflow-drift-test).

| Family and OS | Program roots and tags | Direct tested roots and tags |
|---|---|---|
| `test` · all three | Default `./...` build, `cmd/{contract-test,hygiene}` | Default `./...`, plus explicit untagged `internal/{buildgate,cli,install,membership,platform,storage/stoppedstore}`. Hostedintegration: `internal/contract`. Contractclock: `internal/{api,contracttest/clockwire}`. Every Go edit runs the existing jobs wholesale. |
| `slice1` · all three | Default `internal/buildgate/vectorgate`, `cmd/contract-test`; `cmd/agent-bus` with contractclock. The Linux reducer runs `internal/buildgate/civerify` untagged. | None. The shard gate executes contract vectors. |
| `slice4` · Linux, Darwin | Default `internal/buildgate/vectorgate`; `cmd/agent-bus` separately default, contractclock, and hostedintegration+contractclock. | Default `cmd/agent-bus`, `internal/{install,contracttest/gates}`. Hostedintegration: `cmd/agent-bus`, `internal/{api,cli,install,membership}`, `internal/hostedtransport/...`. Hostedintegration+contractclock: `cmd/agent-bus` (test binary), `internal/{cli,api}`. Add active seat-entry targets derived below. |
| `slice4a` · all three | Default `internal/buildgate/vectorgate`; `cmd/agent-bus` with contractclock. | Active seat-entry targets derived below. |
| `tmux` · Linux, Darwin | Native executable and shell wrapper. | Default `internal/cli`. |
| `slice5` · all three | Default `internal/buildgate/vectorgate`; `cmd/agent-bus` with contractclock. | Default `internal/e2e`. |
| `slice6` · all three | Default `internal/buildgate/vectorgate`, `cmd/agent-bus`, `internal/contracttest/releasefixture/{wrapper,stall}`. Windows also builds `cmd/contract-test` default and `cmd/agent-bus` with install_acl_rehearsal. | Default `internal/e2e`, plus `internal/platform` on Windows. Include active seat-entry targets derived below. |

**Corrections from the tree, 2026-12-24** (found by the WP04 builder, confirmed by its reviewer; `ciroots.json` follows these, not the rows above):

- `test`: `cmd/hygiene` runs on Linux only. The explicit untagged tests of `internal/{cli,install,membership,platform}` run on Windows only; `internal/{buildgate,storage/stoppedstore}` run on all three.
- `slice5` also builds untagged `cmd/agent-bus`, inside `internal/e2e/restore_test.go`.
- `slice6` has no active seat-entry vectors today.
- `slice4`: the untagged tests of `cmd/agent-bus` and `internal/install` run only through vectorgate, not through a workflow step of their own.

**Pin contexts.** Each vector family's format-2 build, slice 4's format-3 build, slice 1's format-4 build and slice 6's pre-6b build target untagged `cmd/agent-bus` in the corresponding pinned checkout. Keep the format-4 pin solely in slice1-shard.yml. The format-2 pin agrees across ci.yml, slice1-shard.yml and the vectorgate README.

**Subprocess roots.** On the tested tree derive the seat-entry join: parse the Go literal `seatEntryDrivers` in `internal/contracttest/run/seat_entry.go` using Go's standard parser, inspect every family's active frozen vectors for `seat_entry_check`, and join on the vector ID. Add the resulting package to that family's untagged direct tested roots. Do not copy the ID→package map or a family assignment snapshot into the table. An unknown driver, unsupported declaration or unreadable suite runs full. Slice 4's hosted subprocess tests target `cmd/agent-bus` and `internal/install`. Slice 6 builds the two release-fixture programs by path; these cannot be found through imports.

**Source-reader edges.** Slice 4's hosted API sweep parses production Go files under `internal/`, excluding testdata and `internal/storage/storagetest`; production edits run full, so this edge selects nothing by itself. Its hosted guard parses the tests in its own package. Other known readers in this family use production source already covered by that edge or fixtures that trigger full. Storage's `TestSyncHookCallers` reads `../api/main_test.go` directly and is covered by the always-selected Go test family. Add an explicit edge for any new cross-package read or make the input full.

Treat `package x_test` and same-directory exports in `*_test.go` as part of the owning package's test binary. A changed test file selects any direct test root matching its **directory**, plus its explicit reader edges. A production package importing x does not import x's tests. The [historical replay](../research.md) exercises both ordinary roots and named subprocesses.
