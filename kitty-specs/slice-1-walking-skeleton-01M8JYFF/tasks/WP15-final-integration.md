---
work_package_id: WP15
title: 'Final integration: full vector gate and triage, CI steps, live-check runbook, PR text'
dependencies:
- WP01
- WP02
- WP03
- WP04
- WP05
- WP06
- WP07
- WP08
- WP09
- WP10
- WP11
- WP12
- WP13
- WP14
requirement_refs:
- FR-021
- NFR-003
- NFR-004
- NFR-006
- SC-002
- SC-004
- SC-005
- SC-007
planning_base_branch: feat/slice-1-walking-skeleton
merge_target_branch: feat/slice-1-walking-skeleton
branch_strategy: Planning artifacts for this mission were generated on feat/slice-1-walking-skeleton. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/slice-1-walking-skeleton unless the human explicitly redirects the landing branch.
subtasks:
- T088
- T089
- T090
- T091
- T092
history:
- at: '2026-11-29T06:55:40Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: scripts/
create_intent:
- scripts/live-check.sh
- docs/reports/slice-1-walking-skeleton/vector-report.md
execution_mode: code_change
model: gpt-6.2-sol
owned_files:
- .github/workflows/ci.yml
- scripts/live-check.sh
- docs/reports/slice-1-walking-skeleton/vector-report.md
role: implementer
tags: []
tracker_refs: []
---

# Work Package Prompt: WP15 - Final integration: full vector gate and triage, CI steps, live-check runbook, PR text

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile specified in the frontmatter, and behave according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `codex`

If no profile is specified, run `spec-kitty agent profile list` and select the best match for this work package's `task_type` and `authoritative_surface`.

---

## Objective

Close the mission: run the full CI vector set through `vectorgate --select all-ci` and triage it
into a report with zero product failures, put the build, gates and vector gate into CI, deliver
the generic `scripts/live-check.sh` runbook (dry run only here), move the registration gate test
into the default build, and write the PR text sections into the report.

## Context

WP15 is the last WP (plan "Proposed work-package split", row WP15; concern IC-06 "Integration and
acceptance"). Every component WP (WP02-WP14) is merged into the lane before it starts; WP13
already joined the components into the first integrated path and passed
`vectorgate --select http-only`. WP01 passed its per-WP review and its Codex interface-gate review
(I-1 to I-15); treat every `api.go` as frozen. The orchestrator uses this WP's outputs for the final sign-off and for
the mission PR from `feat/slice-1-walking-skeleton` to `main`.

**Integration WP rule** (plan "Proposed work-package split"): a product failure found here is
returned to the owning WP **by the orchestrator** (a rejection while that WP is in review, else a
fix WP). You never patch another WP's files. Your only code edits are the two sanctioned
out-of-plan edits to WP01 files: final integration wiring in `internal/api/wire.go` and dropping
the `wpgate` build tag from `internal/api/gate_registration_test.go` (see "Owned files").
A fault whose fix is in a component package: stop, record it, report it.

**Vector counts with CR-5.** CR-5 was approved by the lead after the plan's last commit: WP01
added vector `id-register-other-bearer` to `vectors/identity.json` (a valid operator bearer and a
valid base bearer on `identity.register` each get the opaque 401 `unauthenticated` with
`WWW-Authenticate: Bearer`, then a `store` check that the registration key's uses are unchanged).
The package now holds 214 vectors, 4 of them `ci: false` (`lx-expired-before-sweep`,
`st-request-expiry`, `rh-power-loss`, `rh-durable-publication`), so **every CI vector is 210 with
CR-5**. Where the plan or spec says 209, read 210. `vectorgate` reads the vector files and has no
hard-coded count; do not add one. Because of its `store` step, `id-register-other-bearer` is
expected to be a **harness gap** (`pending`, reason `store`, freeze.md "Harness limits": "No
stopped-store access") until the harness mission lands stopped-store access. That is correct,
not a failure.

**vectorgate** (plan "Vector acceptance: product failures apart from harness gaps", research
D-19; written by WP01 in `internal/buildgate/vectorgate/`, read-only for you):

```sh
go run ./internal/buildgate/vectorgate --bin bin/agent-bus --select all-ci docs/design/slice-1-contracts
```

1. It selects the CI vectors (`ci` not false) from the frozen files; `all-ci` keeps all of them.
2. It runs `go run ./cmd/contract-test run --cli <bin> --json --only <ids> <pkg dir>` (package
   directory last), parses the full JSON report (`run.Report`: `passed`, `failed`, `pending`,
   `total`, `results[]` with `id`, `file`, `outcome`, `reason`) before the exit status, and
   requires every selected id exactly once.
3. It classifies: `passed`; **harness gap** = `pending` whose (id, reason) pair equals
   `run.Preflight(fixture chain, vector, Managed, GOOS)` for that vector; **product failure** =
   `failed`, or `pending` with any other reason.
4. It prints three lists with counts and exits 1 on any product failure (and, with
   `--require-zero-gaps`, on any gap). Gaps are never counted as passes.

**Sign-off table** (plan "Vector acceptance", "Sign-off"; your row is the second):

| Check | Owner | Passes when |
|---|---|---|
| First integrated path | WP13 | `vectorgate --select http-only`: 0 product failures; the Go end-to-end test passes |
| Full CI set | **WP15** | `vectorgate --select all-ci`: 0 product failures; harness gaps listed with reasons in the vector report |
| Final sign-off (mission acceptance) | orchestrator | `vectorgate --select all-ci --require-zero-gaps`: 210 passed, 0 gaps |
| Done criterion 2 | orchestrator, after the harness mission merges | `vectorgate --select all-ci`: 210 passed, 0 gaps |
| Rehearsals (4 `ci: false`) | orchestrator | all 4 pass in the harness mission's rehearsal run |
| Done criterion 5 | orchestrator | a real `scripts/live-check.sh` run with `--guard` evidence; a dry run proves only that the script lists its steps |

So you never run `--require-zero-gaps` as acceptance, and you never run the live check for real.

**Requirements this WP closes** (spec.md):

- FR-021: a generic runbook script that, on a given bus root, hat and free port, configures a bus,
  joins a lead and a worker, sends and reads, and touches no other root, port or file. "No-op
  passable: no - the script exists and its dry run lists the steps."
- NFR-003 / SC-007: gofmt, `go vet ./...` and `go test ./...` pass on Linux, macOS and Windows CI.
- NFR-004: the hygiene check reports 0 blocking hits on the whole tree, `kitty-specs/` included.
- NFR-006 / SC-002: with a managed target on Linux, every CI vector whose harness actions the
  runner implements passes; every other CI vector is `pending` with a named harness reason; the
  report gives pass, fail and pending counts.
- SC-004: 15 of 15 gated components at or below their high estimates, measured lines in the PR.
- SC-005: the live check joins one lead and one worker, sends and reads one message, and leaves
  every other bus's root, port and files unchanged (proved by the orchestrator's real run; you
  deliver the script).

**Authorised plan changes you apply** (lead, 2026-11-29):

- The plan's report path `kitty-specs/slice-1-walking-skeleton-01M8JYFF/vector-report.md` is
  replaced by `docs/reports/slice-1-walking-skeleton/vector-report.md` (a code WP may not own
  `kitty-specs/` paths; `docs/reports/` is not frozen). The orchestrator may copy it into the
  mission directory.
- The plan says the registration gate test "joins the default build in WP15" (plan "Registration
  gate test"); that is the sanctioned gate-test edit below.

## Owned files

You own exactly these three files (the frontmatter `owned_files`):

- `.github/workflows/ci.yml` - existing; you add steps and one job (T089).
- `scripts/live-check.sh` - new (T090).
- `docs/reports/slice-1-walking-skeleton/vector-report.md` - new (T088, T092).

**Sanctioned out-of-plan edits** (WP01's files, not owned by WP15; spec-kitty may print
ACTIVE_WP_SCOPE_VIOLATION warnings for them, which is expected; record each in the hand-off):

- `internal/api/wire.go` - created by WP01, edited by WP13. Final integration wiring only:
  constructor arguments, `Store.Owner` handles (once per owner name), the two-way setter calls
  between membership, messaging and manager, the `Ops()`/`Families()` collection and compile-time
  assertions. No behaviour.
- `internal/api/gate_registration_test.go` - created by WP01 (frozen content); your only change is
  dropping the `wpgate` build tag (T091).

No other edit to a WP01 file is sanctioned; `helpers_test.go` and `api.go` of every package stay
frozen, and a needed `api.go` change is an interface amendment (STOP and report). WP15 has no
`stub_wp15.go` (WP01 wrote none for it); if you find one, report it.

**Read but do not edit:** every other file in the repository, in particular every package's
`api.go`, `helpers_test.go` and component sources; `internal/buildgate/**` (including
`vectorgate`); `internal/e2e/**`; `cmd/contract-test/**`, `internal/contracttest/**`;
`.github/workflows/contract-test-run.yml`; everything under `docs/design/`; the mission's
`kitty-specs/` files.

## Boundaries

- Public repo: no host, machine or tailnet names, IPs (documentation ranges only), personal paths, account names, emails, session ids, secrets or tokens. Use placeholders.
- Never print the process environment (no env, printenv, set, export -p, full `go env`, os.Environ dumps). Check one named variable at a time, and only whether it is set.
- Wait on background jobs by PID (`wait $pid`), never with `pgrep -f`.
- Edit only the WP's owned files. Run no git write commands, no spec-kitty commands and no network calls; the modules are cached. Go is `GOTOOLCHAIN=go1.27.4`.
- No product code in cmd/contract-test or internal/contracttest (mission B owns those).
- Frozen contracts: change docs/design only where the WP says (CR-1, CR-2, freeze notes).

WP15 additions:

- WP15 changes nothing under `docs/design/`.
- **Never run `scripts/live-check.sh` for real.** Run it only with `--dry-run`, or on a refusal
  path that exits before its first step (T090 Validation). The orchestrator runs it for real.
- The vector report, the PR text and the script hold no host names, user names, personal paths,
  bearers, session ids or environment values. Use `<root>`, `<hat>`, `<port>`, `203.0.113.10`.
- A product failure is never fixed here (Context, "Integration WP rule").

## Branch Strategy

- Planning base and merge target: `feat/slice-1-walking-skeleton`. Mission branch:
  `kitty/mission-slice-1-walking-skeleton-01M8JYFF`.
- Execution worktrees are allocated per computed lane from `lanes.json`; never pick a base branch
  by hand.
- The orchestrator starts this WP with
  `spec-kitty agent action implement WP15 --agent codex --mission slice-1-walking-skeleton-01M8JYFF`.
  You, the implementer, run no spec-kitty commands and no git write commands.

### Subtask T088: full vector gate and triage report

**Purpose**: NFR-006 / SC-002 for the whole CI set (sign-off row "Full CI set"): 0 product
failures, harness gaps listed with reasons.

**Steps**:
1. Build and run the gate on Linux:
   ```sh
   export GOTOOLCHAIN=go1.27.4
   go build -o bin/agent-bus ./cmd/agent-bus
   go run ./internal/buildgate/vectorgate --bin bin/agent-bus --select all-ci docs/design/slice-1-contracts
   ```
   Keep its full output in a scratch file outside the repository (or under `bin/`, which is not
   committed) for the report.
2. Check the totals: the selected set is every CI vector (210 with CR-5) and every id appears once.
   If vectorgate reports a different selection size, check whether the frozen files changed; do
   not hard-code a count anywhere.
3. Triage each non-passed vector:
   - **Harness gap**: the (id, reason) pair matches the runner's preflight. Record id, file,
     reason and the freeze.md "Harness limits" class it belongs to (fake provider / attach
     lifecycle; relay or proxy; stopped-store access; sweep, crash or destination controls;
     retained nonce; confirmation file; bearer-store concurrency). `id-register-other-bearer` is
     expected here with reason `store`.
   - **Product failure**: `failed`, or `pending` with a reason the preflight does not give.
     Reproduce once with
     `go run ./cmd/contract-test run --cli bin/agent-bus --json --only <id> docs/design/slice-1-contracts`
     and read the step that diverges. Decide the owning WP from the behaviour, not only the file:
     `identity.json`, `governance.json`, `project.json` -> WP04; `join.json` -> WP05;
     `session.json`, `departures.json`, `lease-expiry.json` -> WP06; `messaging.json` -> WP07;
     `work.json`, `roster.json` -> WP08; `observation.json` and alert behaviour -> WP09;
     `http-common.json` -> WP10; `cli.json`, `cli-join.json`, `cli-recovery.json` -> WP11/WP12;
     `cli-local.json`, provisioning -> WP13; `cli-attach.json` -> WP14; `store.json`,
     `store-reopen.json` -> WP03 (or WP13 for `controller configure`).
   - A failure caused by wiring (a neighbour not connected, a wrong owner handle, an op missing
     from the route table because `Ops()` was not collected) is yours: fix it in `wire.go` (T091)
     and rerun.
   - Any other product failure: **stop and report** it to the orchestrator (id, step, expected vs
     actual code, suspected owner WP). Do not edit the owner's files. The WP resumes after the
     orchestrator's fix lands; rerun the full gate then.
4. Write `docs/reports/slice-1-walking-skeleton/vector-report.md` with these sections:
   - `# Slice 1 vector report`
   - `## How it was run`: the two commands above, `GOTOOLCHAIN=go1.27.4`, OS `linux`, the
     commit as a short SHA from a read-only `git rev-parse --short HEAD`, and the date (UTC).
   - `## Counts`: a table `| selected | passed | product failures | harness gaps |` plus the
     runner's own `passed / failed / pending / total`.
   - `## Harness gaps`: a table `| id | file | reason | harness limit class |`, one row per gap,
     sorted by id.
   - `## Product failures`: must say `None.` at done; while triage is open, one row per failure
     with the owning WP and its disposition.
   - `## Not in CI`: the 4 `ci: false` vectors, signed off by the orchestrator's rehearsal run.
   - `## Sign-off still open`: the orchestrator rows (`--require-zero-gaps`, done criterion 2,
     rehearsals, the real live check).
   - `## PR text` (T092).

**Files**: `docs/reports/slice-1-walking-skeleton/vector-report.md` only (plus the sanctioned
`wire.go` edit for a wiring fix).

**Validation**: vectorgate exits 0; the report's counts equal vectorgate's printed counts; the
gap rows equal its gap list; `go run ./cmd/hygiene` reports no blocking hit in the report.

**Edge cases**: a pending vector whose reason is a harness class but whose id/reason pair the
preflight does not give (for example `pending: store` on `hc-method`) is a product failure, not a
gap (plan round 2, new blocker 5). A vector that passes on one run and fails on the next is a
product failure until proven otherwise; record both runs.

### Subtask T089: CI steps in .github/workflows/ci.yml

**Purpose**: NFR-003 / SC-007 (three OSes green), SC-003 and SC-004 in CI (the gates run inside
`go test ./...`), and the vector gate as a report job on Linux.

**Steps**:
1. Keep every existing step of the `test` job and its order: `go vet ./...`, `go test ./...`, the
   uncached stopped-store guard
   (`go test -count=1 -run '^TestCommandDoesNotImportStoppedStore$' ./internal/storage/stoppedstore`,
   which must stay), slice-1 and slice-4 validation, and the hygiene step exactly as it is.
2. Add to the `test` job (all three OSes):
   - a gofmt check, before `go vet`: `test -z "$(gofmt -l .)"` with `shell: bash`. On Windows the
     checkout would otherwise convert line endings and gofmt would list every file: add a first
     step `git config --global core.autocrlf false` (with `shell: bash`) **before**
     `actions/checkout`. Do not add a `.gitattributes` (not owned).
   - a build step `go build ./...` before `go vet`.
   - an explicit gate step after `go test ./...`, so the measured table shows in the log:
     `go test -count=1 -v -run 'TestSizeGate|TestLinkedModules|TestImportGraph' ./internal/buildgate`.
3. Add a new job `vectors` (name `Slice-1 vector gate`), `runs-on: ubuntu-latest`, same checkout
   and `actions/setup-go@v6` with `go-version-file: go.mod`:
   ```yaml
   - run: go build -o bin/agent-bus ./cmd/agent-bus
   - name: Vector gate (product failures fail; harness gaps are reported)
     shell: bash
     run: |
       set -o pipefail
       go run ./internal/buildgate/vectorgate --bin bin/agent-bus --select all-ci \
         docs/design/slice-1-contracts | tee "$RUNNER_TEMP/vectorgate.txt"
   - name: Vector gate summary
     if: always()
     shell: bash
     run: |
       { echo '## Slice-1 vector gate'; echo '```'; cat "$RUNNER_TEMP/vectorgate.txt"; echo '```'; } >> "$GITHUB_STEP_SUMMARY"
   ```
   "Report job" means: the job fails only on a product failure (vectorgate's own exit 1); harness
   gaps are printed and summarised, never counted as passes, and the job never passes
   `--require-zero-gaps` (that is the orchestrator's final sign-off).
4. Keep `permissions: contents: read`, `concurrency` and the triggers. Pin no new action;
   reuse `actions/checkout@v5` and `actions/setup-go@v6`. No secret reaches the new job.
5. Do not edit `.github/workflows/contract-test-run.yml` (read-only; its `TestFrozenRunMatchesIndex`
   belongs to mission B and WP01's CR-5 change).

**Files**: `.github/workflows/ci.yml`.

**Validation**: the YAML parses (`python3 -c 'import sys,yaml; yaml.safe_load(open(sys.argv[1]))' .github/workflows/ci.yml`
if PyYAML is installed, else a careful read); every command in it runs locally on Linux and
passes; no step prints the environment. Three-OS green is confirmed on the mission PR by the
orchestrator.

**Edge cases**: `gofmt -l` must also be empty for files under `internal/contracttest` etc.; it is
today. The vector job's `go run ./cmd/contract-test` child builds the runner; no network beyond
the module cache the setup step restores.

### Subtask T090: scripts/live-check.sh

**Purpose**: FR-021 / SC-005, the generic runbook (plan "Live-check runbook"). You deliver it and
prove its dry run; the orchestrator runs it for real.

**Interface** (POSIX `sh`, Linux; `set -eu`):

```
sh scripts/live-check.sh --bin PATH --root DIR --hat NAME --port N
                         [--guard PATH]... [--guard-port P]... [--dry-run]
```

`--guard-port` is repeatable, like `--guard`. Exit codes: 0 every step `ok` and every guard check
held; 1 a step answered other than `ok`, a guard manifest changed, or a guard port was not
listening before or after; 2 usage error or refusal before any step ran.

**Steps**:
1. Argument parsing: unknown option or missing value -> usage on stderr, exit 2. `--bin` must be
   an executable file; `--port` an integer 1-65535.
2. Refusals (all of them also in `--dry-run`, all read-only, all exit 2 before anything is
   created):
   - `--root` exists and is not empty;
   - `--hat` is `personal`;
   - `--port` is already listening (`ss -ltnH`, matched on `:<port>` at the end of the local
     address), or equals a `--guard-port`;
   - the work directory beside the root (`<root>.live-check`, i.e. `$(dirname root)/$(basename root).live-check`)
     exists and is not empty;
   - **real run only** (no `--dry-run`): fewer than one `--guard` or fewer than one
     `--guard-port` -> refuse with "a real run needs at least one --guard and one --guard-port"
     (plan round 2 note); any `--guard` path that does not exist; any `--guard-port` not listening
     now.
3. `--dry-run`: print a numbered list of every step below, each with the command form
   (`agent-bus controller configure --root <root> --hat <hat> ...`, never a secret value), the
   evidence files it would write and the guard checks it would make; print the note line
   (step 6); create nothing; start nothing; exit 0.
4. Real run, preparation: create the work directory 0700 with `umask 077`; per actor (operator,
   lead, worker) `XDG_CONFIG_HOME=<work>/<actor>/config` and `XDG_STATE_HOME=<work>/<actor>/state`
   (0700), passed only as a command prefix (`XDG_CONFIG_HOME=... XDG_STATE_HOME=... "$bin" ...`),
   never exported or printed. Record before-evidence in `<work>/evidence/`:
   `guards.before` (for each `--guard` path, recursively, `LC_ALL=C` sorted: mode, type and, for
   regular files, SHA-256; `find` + `stat -c` + `sha256sum`) and `sockets.before`
   (`ss -ltnH`, sorted).
5. Real run, the steps (each runs with `--json`; its stdout goes to
   `<work>/steps/NN-<name>.json`, mode 0600; the script prints only `NN <name>: <code>` from the
   envelope's top-level `code`). Command names and options are surfaces.md "CLI" (the command
   table) and "Local operations"; the CLI sequence follows the `team_cli` fixture
   (`docs/design/slice-1-contracts/vectors/fixtures/team_cli.json`) and `cli-join-menu-verbatim`:
   1. operator: `controller configure --root <root> --hat <hat> --origin https://127.0.0.1:<port> --listen 127.0.0.1:<port>`;
   2. `controller run --root <root>` in the background; keep `pid=$!`; wait until `<port>` is
      listening (poll `ss`, at most 15 s, else fail the step);
   3. `install configure` per actor (`--origin`, `--hat`, `--machine live-check`,
      `--trust-root-file <root>/trust-root.crt`; the operator also `--operator-bearer-file
      <root>/operator.bearer`), each with its own XDG prefix;
   4. operator: `identity issue` twice (`--max-registrations 1 --expires-in-seconds 600
      --secret-out <work>/<lead|worker>/registration.secret`, files 0600);
   5. lead and worker: `identity register --registration-secret-file <their file> --provider
      claude-code --model generic-model`;
   6. operator: `project configure --project live-check --create`;
   7. operator: `governance plan --export-file <work>/export.json`, then `governance publish
      --export-file <work>/export.json --digest <from plan> --expected-revision <from plan>`. The
      export is written by the script: a generic two-role export (role `lead` with
      `needs_approval: true`, role `worker`), valid against
      `schemas/inputs/governance-export.schema.json`; take its shape from
      `vectors/fixtures/project.json`;
   8. lead: `session join --conversation live-check-lead --project live-check --role lead` (the
      intent awaits approval); operator: `project configure --project live-check
      --approve-intent <J>`; lead: the join and `governance acknowledge --conversation
      live-check-lead --intent <J> --digest <D>` as surfaces.md "Join flow" orders them;
   9. worker: join and acknowledge in role `worker` (no approval), conversation
      `live-check-worker`;
   10. lead: `message send --conversation live-check-lead --kind <a slice-1 message kind> --to
       <worker agent id> --body-file <work>/body.txt`;
   11. worker: `message read --conversation live-check-worker`, then `message ack` for the read
       delivery;
   12. both: `session leave`;
   13. `kill -TERM "$pid"; wait "$pid"` (never `pgrep`).
   Values a later step needs (intent id, digest, expected revision, agent id, delivery id) are
   read from the saved step files with `sed` on the exact JSON member path surfaces.md documents;
   no `jq` dependency. If a value cannot be found, the step fails (exit 1), never guesses.
6. Note line, printed in both modes: `note: start-launch-boundary moved to slice 4; this check
   needs no launch account.`
7. Real run, after: `guards.after`, `sockets.after`; compare with `cmp`; check every
   `--guard-port` is listening; print `guard <n>: unchanged|changed`, `guard-port <P>:
   listening|missing` and the evidence directory. A trap on EXIT stops the server by PID if it is
   still running.
8. Secrets and environment: the script never prints a bearer, a secret file's contents, a step
   file, or the environment; never runs with `set -x`; never `cat`s `operator.bearer` or
   `registration.secret`. The step files hold envelopes only (the CLI keeps bearers in its bearer
   store, never in an envelope); they stay 0600 inside the work directory.

**Files**: `scripts/live-check.sh` (mode 0755 if your tooling preserves it; the documented
invocation is `sh scripts/live-check.sh`, so it does not depend on the mode).

**Validation** (run only these; none starts a server or touches a live suite; use a fresh
`mktemp -d` scratch parent and remove it afterwards):
```sh
sh -n scripts/live-check.sh
command -v shellcheck >/dev/null && shellcheck -s sh scripts/live-check.sh
s=$(mktemp -d)
sh scripts/live-check.sh --dry-run --bin bin/agent-bus --root "$s/bus" --hat example --port <free-port>   # exit 0, lists steps
sh scripts/live-check.sh --dry-run --bin bin/agent-bus --root "$s/bus" --hat personal --port <free-port>  # exit 2
mkdir "$s/full" && : > "$s/full/x"
sh scripts/live-check.sh --dry-run --bin bin/agent-bus --root "$s/full" --hat example --port <free-port>  # exit 2
sh scripts/live-check.sh --bin bin/agent-bus --root "$s/bus" --hat example --port <free-port>            # exit 2: no --guard/--guard-port
test ! -e "$s/bus" && test ! -e "$s/bus.live-check"   # nothing was created
rm -rf "$s"
```
Pick `<free-port>` as a high loopback port that `ss -ltnH` does not list. Never invoke a real run
with both `--guard` and `--guard-port` set.

**Edge cases**: a `--root` with a trailing slash; a guard path containing spaces (quote every
expansion; read `find -print0` output safely or use `find -exec`); the server dies early (the
wait on the port fails, exit 1, evidence still written); a guard that is a single file.

### Subtask T091: registration gate test joins the default build; final wire.go fixes

**Purpose**: plan "Registration gate test": the opaque-401 security property becomes part of every
`go test ./...` on three OSes; and wiring is left correct after integration.

**Steps**:
1. In `internal/api/gate_registration_test.go`, remove the first line `//go:build wpgate` and the
   blank line after it. Change nothing else: the test `TestRegistrationOpaque401` is WP01's frozen
   content. It drives `POST /v1/identity/register` with a valid body through the real pipeline and
   real identity (the server built with `wire.go` on a temp store) authenticated by (a) a valid
   operator bearer, (b) a valid base bearer, (c) a valid session bearer, (d) an unknown secret,
   (e) a revoked registration key; each must answer HTTP 401, `WWW-Authenticate: Bearer`, the body
   byte-equal to the catalogue `unauthenticated` envelope for `identity.register` (`data` null,
   `next_step.command` null), identical across (a) to (e), generation unchanged.
2. Run `go test -count=1 -run TestRegistrationOpaque401 ./internal/api` (no tag). If it fails
   because of the test itself (for example an OS-specific temp path), report it as an interface
   amendment to WP01's test; if it fails because of the product, it is WP04's (Lookup) or WP10's
   (pipeline): stop and report. WP10's command with `-tags wpgate` keeps working without the tag.
3. `wire.go`: only fixes T088 or the e2e test proved necessary. Keep `Store.Owner` called once per
   owner, keep every `var _ Interface = (*Impl)(nil)` assertion, collect `Ops()` and `Families()`
   from all seven server components. Each fix gets a one-line comment naming the vector or test
   that proved it.

**Files**: `internal/api/gate_registration_test.go`, `internal/api/wire.go` (both sanctioned
out-of-plan edits, not owned; record each in the hand-off).

**Validation**: `go vet ./internal/api/`; `go test ./internal/api/...`; `TestImportGraph` still
passes (a wiring fix must not add an import edge outside the plan's table; if one seems needed,
stop and report).

### Subtask T092: PR text in the report

**Purpose**: the PR records the decisions, contract changes and measured sizes (SC-004; plan WP15
row: "PR text sections for N1, N4, N6, CR-1 to CR-4 and the measured sizes", plus CR-5).

**Steps**: under `## PR text` in the report, write paste-ready Markdown, generic and short:

1. **Summary**: one binary, 28 server operations from one bbolt store, local operations, attach,
   CLI; two linked third-party modules (`go.etcd.io/bbolt`, `golang.org/x/sys`).
2. **N1**: a request-time `session_lease` expiry raises its `delivery_stalled` alerts in the
   refused request's transaction, through the same transition function as the sweep (confirmed
   by the lead; CR-2 records it in surfaces.md).
3. **N4**: `bearers.json.lock` is created owner-only (0600 on POSIX; owner-only DACL on Windows)
   and checked like the store; a wrong mode is `unsafe_location`, role `bearer_store`.
4. **N6**: the step-3 `state_conflict` on `session.join` carries `agent-bus session leave
   --conversation <C>` (CR-1); the CLI's stderr line remains only for a session-bearer `forbidden`
   join when status confirms the exact stored session is live.
5. **CR-1**: surfaces.md "Join flow" step 3 next step; vectors `join-one-live-session`,
   `join-live-conflict`, `join-conversation-per-agent`.
6. **CR-2**: surfaces.md "What a refusal writes" includes the stall alerts of the claim stalls.
7. **CR-3**: per-conversation policy cache `$XDG_STATE_HOME/agent-bus/policy/<C>.json`, attach's
   logged fallback to the documented timers when it is missing; follow-up issue #10 (slice 2).
8. **CR-4**: `idle_since` is kept in memory by membership and seeded at restart from each idle
   session's `updated_at`, so a status or roster read just after a restart shows `idle_since`
   reset to that value. Every vector ignores `idle_since`.
9. **CR-5**: vector `id-register-other-bearer` (operator and base bearers on `identity.register`
   are the opaque 401); 214 vectors, 210 in CI; harness gap `store` until stopped-store access
   lands; mission B's C15 frozen-id list is reconciled by whichever mission merges second.
10. **Measured sizes**: paste the table printed by
    `GOTOOLCHAIN=go1.27.4 go test -v -run TestSizeGate ./internal/buildgate` as
    `| component | measured | gate |`, all 15 components plus the total, and the excluded tooling
    reported apart.
11. **Vectors**: the counts from T088 and a link to the report's gap table; the open sign-off rows.
12. **Live check**: the script exists, its dry run lists the steps; the real run is the
    orchestrator's, with `--guard` and `--guard-port` evidence.

**Validation**: every number in the PR text equals the measured output; `go run ./cmd/hygiene`
has no blocking hit; no host, user, path or id appears.

## Acceptance commands

```sh
export GOTOOLCHAIN=go1.27.4
test -z "$(gofmt -l .)"
go vet ./...
go test ./...      # runs the size, module and import-graph gates in internal/buildgate,
                   # and now TestRegistrationOpaque401 without a build tag

# WP15's own (plan WP15 row)
go build -o bin/agent-bus ./cmd/agent-bus
go run ./internal/buildgate/vectorgate --bin bin/agent-bus --select all-ci docs/design/slice-1-contracts   # 0 product failures
go test -v -run 'TestSizeGate|TestLinkedModules|TestImportGraph' ./internal/buildgate
sh scripts/live-check.sh --dry-run --bin bin/agent-bus --root <empty-dir> --hat <hat> --port <free-port>

# Supporting checks
go test -count=1 -run '^TestCommandDoesNotImportStoppedStore$' ./internal/storage/stoppedstore
go run ./cmd/contract-test validate docs/design/slice-1-contracts
go run ./cmd/hygiene
sh -n scripts/live-check.sh
```

## Size budget

Plan WP15 row: "fixes stay within each gate". WP15 adds no production Go beyond wiring fixes in
`wire.go` (counted under `api`, gate 1,500). Measure with:

```sh
GOTOOLCHAIN=go1.27.4 go test -v -run TestSizeGate ./internal/buildgate
```

Rule (plan "Size gate"): a WP whose package passes 90% of its gate stops and reports before
adding more. For WP15 that means: if `api` is above 1,350 lines, report before any `wire.go`
change that adds lines. The script and the report are not Go and are not counted.

## Definition of Done

- T088: `vectorgate --select all-ci` exits 0 on Linux with every CI vector (210 with CR-5)
  selected once; 0 product failures; the report holds counts, a gap row per harness gap with its
  reason and class, `Product failures: None.`, and the open sign-off rows.
- T089: `ci.yml` keeps every existing step (stopped-store guard and hygiene unchanged), adds the
  autocrlf and gofmt steps, `go build ./...`, the explicit gate step on three OSes, and the Linux
  `vectors` job that fails only on product failures and writes a step summary.
- T090: `scripts/live-check.sh` exists; `sh -n` passes; the dry run lists every step and the note
  line and exits 0; `personal`, a non-empty root and a listening port are refused with exit 2;
  a real run without `--guard` and `--guard-port` refuses with exit 2 and creates nothing; the
  script prints no bearer and no environment. It was never run for real.
- T091: `gate_registration_test.go` has no build constraint and passes in `go test ./...`;
  `wire.go` changes, if any, are wiring only and each names its proving vector or test.
- T092: the report's `## PR text` covers N1, N4, N6, CR-1 to CR-5, the CR-4 `idle_since` note and
  the measured sizes, matching the measured output.
- Common acceptance passes; hygiene reports no blocking hit; only the three owned files changed,
  plus the two sanctioned edits (`wire.go`, the gate test's build tag), each recorded in the
  hand-off.
- Per-subtask completion is recorded by the orchestrator with
  `spec-kitty agent tasks mark-status <Txxx> --status done` (event-sourced), not by ticking a box.

## Risks

- **Product failures surface only now** (IC-03 risk: fakes hide integration faults). Mitigation:
  triage by owner; wiring faults fixed here; everything else returned through the orchestrator;
  rerun the full gate after each fix lands.
- **A harness gap misread as a pass, or a product failure misread as a gap.** Mitigation:
  vectorgate's exact (id, reason) pairs; the report copies its lists, it does not reclassify.
- **Windows gofmt noise from CRLF checkout.** Mitigation: `core.autocrlf false` before checkout.
- **The gate test fails on one OS once it joins the default build.** Mitigation: run it locally;
  an OS-specific failure in the test is reported to WP01, a product failure to WP04/WP10.
- **The live check touching a neighbouring bus.** Mitigation: refusals before any step, guard
  manifests and guard ports required for a real run, and no real run in this WP.
- **Secret or environment leak from the script or the report.** Mitigation: print only codes;
  step files 0600 in the work directory; no `set -x`; hygiene check on the tree.
- **The count drifting from 210** if the frozen files change. Mitigation: no hard-coded count;
  the report quotes vectorgate's numbers.

## Reviewer Guidance

Reviewer: Claude (Sonnet), at most 2 review rounds (lean rule C-005: a finding blocks only if
likely in normal use, or if it could lose or corrupt data, leak a secret or break security).
Check:

1. The changed-file list is `owned_files` plus at most the two sanctioned edits
   (`internal/api/wire.go`, `internal/api/gate_registration_test.go`; ACTIVE_WP_SCOPE_VIOLATION
   warnings for them are expected); nothing under `docs/design/`,
   `internal/buildgate/`, component packages or `contract-test-run.yml` changed.
2. The vector report's counts and gap list match a fresh `vectorgate --select all-ci` run; every
   gap's reason is the runner's preflight reason; `Product failures: None.`; no product failure
   was "fixed" outside `wire.go`.
3. `ci.yml`: the stopped-store guard and the hygiene step are unchanged; gofmt, build and gates run
   on all three OSes; the `vectors` job never uses `--require-zero-gaps` and fails on a product
   failure; no step prints the environment or exposes a secret to the new job.
4. `live-check.sh`: POSIX sh; every refusal of the plan's runbook is present; a real run refuses
   without `--guard` and `--guard-port`; background server waited by PID; no bearer, secret file
   contents or environment printed; no `set -x`; the dry run creates nothing; the note line on
   `start-launch-boundary` is printed. Confirm the WP did not run it for real.
5. `gate_registration_test.go`: only the build-constraint line removed; the test passes untagged.
6. `wire.go`: wiring only, no behaviour, `Store.Owner` once per owner, assertions kept, import
   graph unchanged.
7. PR text: N1, N4, N6, CR-1 to CR-5, the CR-4 `idle_since` note and measured sizes are present
   and accurate; no host, user, personal path, session id or token anywhere.
