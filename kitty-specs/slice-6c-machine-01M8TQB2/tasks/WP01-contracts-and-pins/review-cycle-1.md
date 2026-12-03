---
affected_files: []
cycle_number: 1
mission_slug: slice-6c-machine-01M8TQB2
reproduction_command:
reviewed_at: '2026-12-02T09:03:53Z'
reviewer_agent: codex:gpt-6.2-astra:reviewer-renata
wp_id: WP01
---

## Blocking findings

1. **Likely — the machine-update CI vector fails during setup.** Suite D receives the dynamically allocated `closed.addr` through `--listen`, but its expected response compares `/data/listen` with the literal `localhost:1`. An opted-in run stops before testing the switch or either restart. Set `expect.vars["/data/listen"]` to `closed.addr`, following the pattern used for suites A–C. [install-machine.json:261](docs/design/slice-6-contracts/vectors/install-machine.json#L261)

2. **Likely — the repair vector fails before exercising pruning or rollback.** The scoped removal preview receives the harness’s temporary `root`, but its expected plan and choice both require the literal `/example/path`. Add `/data/plan/scope/bus_root` and `/data/choices/0/scope/bus_root` to `expect.vars`, mapping both to `root`. This preserves the assertion that the choice targets the same suite as the plan. [install-repair.json:473](docs/design/slice-6-contracts/vectors/install-repair.json#L473) · [install-repair.json:501](docs/design/slice-6-contracts/vectors/install-repair.json#L501)

## Notes

- **Plausible — the outside-source check misses permission changes.** `same_files_as` compares directory entries and content digests. A repair that changes only the outside release source’s permissions can pass. Give that fixture distinguishable protection and compare it before and after repair. [install-repair.json:654](docs/design/slice-6-contracts/vectors/install-repair.json#L654) · [install.go:437](internal/contracttest/run/install.go#L437)
- The only changed file outside WP01’s ownership list was `internal/wake/tools.go`. The orchestrator explicitly sanctioned regenerating its embedded envelope. The commit-range hygiene scan passed. I found no added path that emits raw manager output or environment values, and no unguarded real-service operation in the changed tests or vectors.
- The recorded static validators reported zero errors for slices 1, 5 and 6. They do not execute the runtime comparisons behind the two blockers. I did not run native services. The orchestrator’s Darwin check ran `go vet ./internal/...`; a Darwin build is unverified by that record.

REJECT
