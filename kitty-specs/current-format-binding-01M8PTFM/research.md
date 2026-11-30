# Research: current-format binding

## R-1 Where the binary's current format can be read offline
- **Finding:** `controller migrate --plan` (internal/install/migratereport.go:46-72) reads an existing root's format and reports `to_version: storage.CurrentFormat`. It needs an existing root with the store lock file (refuses `root_not_found` otherwise). No other offline surface reports the current format.
- **Decision:** probe once per run against a copy of an existing fixture store root. There's no product change.
- **Alternatives:** a new `version --json` field (product change, cli gate 3,944/4,000; rejected by the brief); reading `storage.CurrentFormat` in-process (it would not test the binary under test).

## R-2 Harness mechanisms already present
- Seeds are set in internal/contracttest/run/target.go:27-35 and :99; presets merge at :71-98.
- Vectors already use `vars` (response path to variable), `subst` (request path from variable) and `template:` strings (match/subst.go:107-133).
- So a seeded `current_format` needs no new vector syntax.

## R-3 Sites (survey of origin/main 2ee22c97, unchanged at 0709ebb8)
- slice-5: status 32, restore 17 `format_version` (snapshot names there are bound from responses), snapshot 8 plus 3 names, retention 10, compact 4, logs 2, migrate-report 4 (`mig-plan-current` already binds `live.format` from status).
- slice-1: cli-local `cl-migrate-current` from/to 2/2.
- Not current-format: `st-older-format` (0), `st-newer-format-3` (3), `rs-manifest-format` (9999), `st-migrate-slice1` (1 to 2, historical).

## R-4 Frozen allowances
- D19 (gates/frozen_fields_test.go:679-688) rewrites `cl-migrate-current` from/to 1 to 2.
- D28 `sliceFiveFormatPaths` (:216-270) is a per-vector, per-step, per-path map rewriting 1 to 2.
- Both exist only because a literal "current format" changed. One rule (a literal replaced by the binding at the same path) supersedes both.

## R-5 Post-plan review (Codex gpt-6.2-astra, 2026-11-30) and the lead's anchor condition (18:13Z)
- **Anchor:** the value comes from the contract, not the binary. `current_format` is seeded from the store-meta schema's `format_version` const (slice-1; slice-5 inherits it through its base package). The probe is only a check.
- **Probe:** run once in the OUTER run (not per vector), with an explicit setup-error path in the runner and in vectorgate. The supplied binary configures a disposable root (its native configure path, so Windows ACLs are real), then the harness reads `storage/meta.format_version` through the existing stopped-store reader. It reuses the CLI launcher's isolation (absolute binary, HOME/XDG, timeout, SystemRoot). It is preserved for no-target and preflight-only runs. Tests: two vectors with one probe; a missing binary or bad result with zero steps executed; a mismatch with the anchor fails the run.
- **Reserved variable:** validate and the runtime refuse any `bind`, `vars` capture or overwrite of `current_format`. Tests cover same-step shadowing and a later overwrite.
- **Expected-instance validation:** before an expected body is schema-validated (validate and the runtime matcher), a field bound to `current_format` is materialized with the anchor value, while actual-instance validation stays intact. Test: the same vector bytes against a format-2 schema and a format-3 schema (`ret-idle` stopped-store reads).
- **Recipes:** request body uses `subst` with a number; argv uses `subst["/cli/argv/N"] = "template:{current_format}"`; an expected number uses `vars`; an expected filename uses `expect.templates` with `store-f{current_format}-...`. Each gets a self-test with a different value and a failing mismatch.
- **Inventory (classified):** 46 effective sites: status 32 (2 in a synthetic relay response), retention 10 (2 are stopped-store reads), logs 2, `cl-migrate-current` 2. Already ignored, captured or substituted sites (compact 4, snapshot names, restore's deliberate nonexistent name, migrate-report's `live.format`) stay unchanged. Strengthening an ignored field is out of scope.
- **Frozen rule:** one site list (vector, step, exact pointer, form), replacing the D19 and D28 numeric rewrites. For each listed site, the baseline literal (1, or 2 as current at freeze) is normalized to the binding form at that pointer, then the full diff applies. A narrow historical allowance stays wherever equivalence can't be shown. Rejection tests: wrong source variable, adjacent index, altered filename suffix, removed capture, a refusal version, an unrelated sibling.
- **Validate:** register `current_format` as a built-in; read the anchor statically from the package; add an advisory channel (honours `--files`, doesn't change the exit status), classified by operation and role. Historical steps, refusal evidence and substituted examples are excluded (with tests).
- **Acceptance:** narrowed (spec SC-001). `st-migrate-slice1` and `st-newer-format-3` are 5b's edits.
- **Size:** 0 gated lines (contracttest, cmd/contract-test and vectorgate aren't counted).
