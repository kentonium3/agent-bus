# Quickstart · Estate cutover verification

> Note 2026-12-12 (after /spec-kitty.analyze findings I1 and I3): this file uses the plan's old WP numbers. Use the old-to-new mapping table at the top of tasks.md (old WP01 = WP01, old WP03..WP09 = WP02..WP08). Old WP02, WP10 and WP11 and every tranche-2 section belong to the follow-on mission. The tranche-1 isolated rehearsal runs on WP08's joined candidate binary (WP08 T037), before the mission PR, so WP08 T038 can record its receipt.

> **Correction 2026-12-12 (evening), per the lead's ruling 19:04Z (WP06 deferred).** WP06 (`install skill`, FR-002) is canceled and moves to the follow-on mission, under Kent's decision D5 (cutover on 2026-12-13). This note overrides the body below where they conflict:
> - **Rehearsal step 2** ("Install the skill into scratch discovery roots", with its preview, apply, unchanged rerun and shadow refusal) is **replaced** by the plain-copy assembly below. Steps 1 and 3 to 5 stand; step 3 enrols by following only the assembled skill.
> - The offline-table row whose targeted test is `TestInstallSkill` (old "WP07", new WP06) moves to the follow-on mission with FR-002.
> - Codex is out of scope tomorrow: assemble the Claude variant only.
>
> **PLAIN-COPY ASSEMBLY (Claude, one hat).** Derived from `contracts/install-skill.md` "Rendered skill" and the approved WP05 files `internal/install/skills/agent-bus/{shared,claude}.md`. The target is `<provider skills root>/agent-bus/SKILL.md`, assembled in this order:
> 1. the Claude provider frontmatter (`name`, `description`): the lines of `claude.md` up to and including its second `---` line, byte for byte (the contract names the frontmatter; its fields are `claude.md` lines 1-4);
> 2. the header naming the hat and the absolute agent-bus executable, with placeholders `<HAT>` and `<ABS_AGENT_BUS>`. The contract fixes only its content (hat and absolute executable); the wording is the one WP06 T025 specified: "This skill is installed for hat `<HAT>`. Run the agent-bus executable at `<ABS_AGENT_BUS>` for every command below; never change the hat configuration.";
> 3. `shared.md`, whole;
> 4. the provider section: the lines of `claude.md` after its second `---` line.
>
> `SRC` is `internal/install/skills/agent-bus` in a checkout of the same commit as the rehearsal's candidate binary (WP08 T037). `SKILLS_ROOT` is the scratch Claude skills root of the isolated hat; never a live provider home (C-011). Before the copy, confirm no other `agent-bus` skill is visible to that hat (global, hat or project roots); a shadow is resolved by hand, not overwritten.
>
> ```sh
> umask 077
> SRC='<checkout>/internal/install/skills/agent-bus'
> SKILLS_ROOT='<provider skills root>'
> HAT='<HAT>'
> ABS_AGENT_BUS='<ABS_AGENT_BUS>'
> mkdir -p "$SKILLS_ROOT/agent-bus" && chmod 0700 "$SKILLS_ROOT/agent-bus"
> {
>   awk 'n < 2 { print } /^---$/ { n++; if (n == 2) exit }' "$SRC/claude.md"
>   printf '\nThis skill is installed for hat `%s`. Run the agent-bus executable at `%s` for every command below; never change the hat configuration.\n\n' "$HAT" "$ABS_AGENT_BUS"
>   cat "$SRC/shared.md"
>   printf '\n'
>   awk 'n >= 2 { print; next } /^---$/ { n++ }' "$SRC/claude.md"
> } > "$SKILLS_ROOT/agent-bus/SKILL.md"
> chmod 0600 "$SKILLS_ROOT/agent-bus/SKILL.md"
> sha256sum "$SKILLS_ROOT/agent-bus/SKILL.md"
> ```
>
> Record the `SKILL.md` SHA-256 in the rehearsal receipt next to the binary's SHA-256. The `install skill` command (preview, refusals, backup, byte-identical rerun) is the follow-on mission's work.

Toolchain: Go 1.27.4 from `go.mod` (`GOTOOLCHAIN=local GOPROXY=off GOWORK=off`).

Rules:
- Never touch the Python bus, a live Go root, an installed client, a provider home, or any bearer
  or state file outside the isolated roots below (C-011).
- Never print the environment.
- `$BIN` is an owner-only (0700) directory outside the repository, and outside any temporary
  directory that a reboot clears.

Revised 2026-12-12 for the tranche split. Tranche 1 is WP01 and WP03 to WP09 (2026-12-17).
Tranche 2 is WP10, WP02 and WP11 (before 2027-01-05).

## Offline, every work package

1. `gofmt -l .` prints nothing.
2. Run the targeted tests for the WP (the WP prompt names them). For example:

   | WP | Tranche | Targeted tests |
   |---|---|---|
   | WP01 | 1 | `go test ./internal/contracttest/...` and the slice-1 vectorgate (the two amended `msg-program-*` vectors pass on the `main` binary) |
   | WP03 | 1 | `go test ./internal/governance/... ./internal/membership ./internal/messaging ./internal/buildgate -run 'TestRoleAdmission\|TestImportGraph'`, plus the package tests |
   | WP04 | 1 | `go test ./internal/wake` |
   | WP05 | 1 | `go test ./internal/messaging ./internal/api ./internal/api/op` |
   | WP06 | 1 | `go test ./internal/cli -run TestAgentInstructionCommandsParse` |
   | WP07 | 1 | `go test ./internal/install -run TestInstallSkill`, then `go test ./internal/cli ./cmd/agent-bus` |
   | WP08 | 1 | `go test ./internal/contracttest/gates -run TestFR016` |
   | WP10 | 2 | `go test ./internal/contracttest/...` (the new vectors stay red on the binary) |
   | WP02 | 2 | `go test ./internal/governance/... ./internal/messaging ./internal/api/... ./internal/cli ./internal/storage/...` |
3. Run the contract checks whenever a contract file changed:
   - `go test ./internal/contracttest/...` (schemas, vector validation, frozen and active ids,
     freeze-row pins);
   - after a `freeze.md` row change:
     `go test ./internal/contracttest/gates -run 'TestFreezeRows$' -update-freeze-rows`, then
     commit the pin;
   - after a slice-5 enum change (WP02):
     `go test ./internal/contracttest/gates -run '^TestSlice4bContractPins$' -update-slice4b-pins`,
     then commit the pin;
   - `go run ./cmd/contract-test validate docs/design/slice-1-contracts`, and `slice-5-contracts`
     and `slice-6-contracts` when touched.
4. Before calling the WP verified, run the untagged `go test ./...` once.

   **Lane rule (lead ruling):** before the tranche's integration WP (WP09 or WP11),
   `TestSizeGate` may fail only on the components this WP grew. Record the measured delta per
   component in the review handoff. Do not edit the budget lines (C-006). Any other failure blocks
   the WP. Nothing reaches `main` red.

## Real-binary vectors

Build as CI does (`.github/workflows/ci.yml`). The format-2 pin is `FORMAT2_PIN` in `ci.yml`. Build
it from `git archive`, never from a worktree:

```sh
go build -tags contractclock -o "$BIN/agent-bus" ./cmd/agent-bus
mkdir -m 0700 "$BIN/format2-src" && git archive "$FORMAT2_PIN" | tar -x -C "$BIN/format2-src"
(cd "$BIN/format2-src" && go build -o "$BIN/agent-bus-format2" ./cmd/agent-bus)
go run ./internal/buildgate/vectorgate --logical-time --bin "$BIN/agent-bus" --secondary-bin "$BIN/agent-bus-format2" \
  --select all-ci --require-zero-gaps docs/design/slice-1-contracts
go run ./internal/buildgate/vectorgate --logical-time --bin "$BIN/agent-bus" --secondary-bin "$BIN/agent-bus-format2" \
  --select all-ci --require-zero-gaps docs/design/slice-5-contracts
```

When to run them:
- **WP01:** the amended `msg-program-replay` and `msg-program-isolation` pass on the `main` binary.
- **WP03 and WP05:** rerun the slice-1 gate for the `msg-program-*` regression vectors.
- **WP10:** leaves the `msg-activity-*` vectors red on the binary, with valid schemas.
- **WP02:** turns the slice-1 and slice-5 gates green, including the store reopen vectors on the
  format-2 secondary binary.
- **WP09 and WP11:** run the joined candidate of their tranche.

## Joined candidate (WP09 for tranche 1, WP11 for tranche 2)

Do this in the integration lane worktree, with every WP of the tranche merged.
1. Run every slice gate that CI runs, with CI's flags, binaries and expected counts (slices 1, 4,
   4a, 5 and 6).
2. Run the `hostedintegration` and `contractclock` tagged suites, exactly as the CI jobs do.
3. After the measured cap raises, run
   `go test ./internal/buildgate -run 'TestSizeGate|TestLinkedModules|TestImportGraph|TestRoleAdmissionGuard' -v`.
4. Run the hygiene check before pushing.

Any red blocks the integration WP. Report the failing id and step to the lead.

## Isolated rehearsal, tranche 1 (operations; not a WP; 12-16 to 12-17)

Run this on the bus host, on an isolated root, hat and port, with a candidate binary from the
merged tranche-1 PR. A standing go covers isolated Go checks. No live root, service or installed
client changes.

1. Run `controller configure` and `controller start` on a fresh isolated root. Publish a governance
   export with a project P (`lead`, `worker`) and a program R listing P.
2. Install the skill into scratch discovery roots:
   - preview with `agent-bus install skill --provider claude --hat <H> --target <scratch-root> --check-roots <other-roots> --json`;
   - apply with the same command and `--yes`;
   - run it again and confirm `unchanged`;
   - plant a skill in one of the other roots and confirm the `state_conflict` refusal.
3. Enrol a lead and a worker by following only the installed skill. Do one assign, begin and
   finish; one correlated reply; and one program send and read.
4. Run private PR A's autostart fixtures and its launcher scenario against this isolated bus.
5. Write a rehearsal receipt in the private operations repository: the commands, the results and
   the binary's SHA-256. Link it from the mission record without copying content.

## Isolated rehearsal, tranche 2 (operations; before 2027-01-05)

Use the same isolation, with a candidate binary from the merged tranche-2 PR.
1. Publish an export that adds `observer`, bound to the watchdog agent with owners `[lead]`. Then
   enrol the observer.
2. Run `agent-bus message activity --conversation <C> --owner <lead S-ID> --json`. Run it again
   with `--since <T> --subject-prefix <X>`.
3. Confirm these refusals: an unnamed owner, `governance.status`, and an inspect with a program
   scope.
4. Republish with owners `[worker]` and confirm that the lead is now refused.
5. Run private PR B's watchdog adapter fixture against this bus.
6. Write a second rehearsal receipt.

Native bus-host acceptance (reboot, unit lifetime, independent alert) is a later operations step,
at activation. It is not part of either rehearsal.
