# Slice 4e.1 live run: driver and operator runbook

Status: SC-002 passed on live run 4, 2026-12-04 (office4, T3 v0.1.11, binaries from 3e127925). After that run, the runbook was rewritten in the one-action-per-step form run 4 used (lead ruling 2026-12-04, following Kent's desk findings). The prompt newline and the echoed answers come from the post-run fold.

**Template rule.** The angle-bracket items below (`<evidence parent>`, `<work dir>`, `<empty private project directory>`) are for the driver only. Before handing over, the driver fills in every block with real paths. Each block is syntax-checked in zsh and test-pasted against dummy directories. Kent never receives a block that still contains a placeholder.

## Who does what

- **Driver:** the agent session running the mission. It builds the binaries, chooses the private directories, and hands Kent the filled blocks.
- **Kent:** the operator. He gives the go in the driver session, pastes each block, and answers each prompt.
- **The harness deletes nothing.** Kent stops T3 and removes the run directories.

## Before the run

1. **Kent's go** comes directly in the driver session (C-001). A relay doesn't count.
2. **T3 pin.** `t3 --version` must print `t3 v0.1.11`.
3. **Usage.** Each provider plan needs room for a few short test threads.
4. **Two private terminals** at the machine. Neither runs inside tmux or screen, and neither is recorded.
   - Terminal 1 runs the test and shows the prompts.
   - Terminal 2 runs T3 in the background and the side commands.
5. **Private directories (driver).** The evidence parent must be:
   - empty;
   - mode 0700;
   - free of group- or world-writable ancestors, all the way up to `$HOME` (or up to `/` when the parent is outside `$HOME`, so a sticky `/tmp` parent is refused).

   If an ancestor is writable, the controller refuses with `unsafe_location`. Run 1 failed on exactly this. Since the fold, the harness refuses at the start with `live_parameters_refused` instead.
6. **Port.** Port 3799 must be free; if it isn't, the driver picks another free port.

## Build (driver)

```bash
umask 077
export GOTOOLCHAIN=local GOPROXY=off GOWORK=off GOVCS='*:off'
go test -mod=readonly -c -tags hostedintegration -o "$WORK/hosted-live.test" ./cmd/agent-bus
go build -mod=readonly -o "$WORK/agent-bus" ./cmd/agent-bus
```

`$WORK` is a private 0700 directory outside the repository. The driver records the commit it built from.

## Parameters

Every label must match `^[a-z][a-z0-9_-]{0,31}$`.

| Variable | Run 4 value | Notes |
|---|---|---|
| `AGENT_BUS_4E1_LIVE` | `1` | Opt-in. The run also needs the exact `-test.run '^TestHostedLive$'` selector, no CI, no tmux or screen, and the typed confirmations. |
| `AGENT_BUS_4E1_MACHINE` | `office4` | Symbolic. |
| `AGENT_BUS_4E1_CONTROLLER` | `$WORK/agent-bus` | Absolute path. |
| `AGENT_BUS_4E1_EVIDENCE_PARENT` | the private evidence parent | See "Private directories". |
| `AGENT_BUS_4E1_PROVIDERS` | `claude_code,codex` | Both are required for SC-002. |
| `AGENT_BUS_4E1_CLAUDE_CODE_ACCOUNT`, `AGENT_BUS_4E1_CODEX_ACCOUNT` | `kent_claude`, `kent_codex` | Symbolic. |
| `AGENT_BUS_4E1_CLAUDE_CODE_MODEL`, `AGENT_BUS_4E1_CODEX_MODEL` | `claude-opus-5-5`, `gpt-6.2-sol` | An exact model slug that T3 advertises. |
| `AGENT_BUS_4E1_CLAUDE_CODE_INSTANCE`, `AGENT_BUS_4E1_CODEX_INSTANCE` | `claudeAgent`, `codex` | On a fresh base, T3 v0.1.11 names each default instance after its driver. |

## Timing

- **Per prompt:** each prompt waits up to 5 minutes.
- **Whole run:** capped at 15 minutes. The last 2 minutes are reserved for the teardown checks.
- **Timeouts:** a prompt that times out ends the run without a pass. Nothing is deleted, and Kent cleans up by hand (see "If the run ends early").

Keep the terminal 2 blocks open, ready to paste.

## Steps

Each step is one action in one window. Paste each block whole. Every value you type stands alone in its own block.

**Step 1. Terminal 2.** Paste:
```bash
umask 077; P=<evidence parent>; L=<work dir>; ls -A $P
```
Expect no output: the parent is empty.

**Step 2. Terminal 1.** Paste the driver's filled export block. It contains, in order:
- `umask 077`;
- `cd` into the module checkout;
- `work=<work dir>`;
- the `export` line with every parameter;
- a check that prints `parent: 0 entries`.

**Step 3. Terminal 1.** Paste:
```bash
"$work/hosted-live.test" -test.run '^TestHostedLive$' -test.v -test.timeout 25m >"$work/run-stdout" 2>"$work/run-stderr"
```

**Prompt: private and unrecorded.**

**Step 4. Terminal 1.** Type:
```
private-unrecorded
```

> **Superseded 2026-12-11 (Kent's ruling; agent-bus#166):** the harness no longer asks for this; skip Step 4. The automatic refusals stay: a terminal multiplexer session (TMUX/STY) and a non-foreground terminal are still refused before any setup, with nothing typed.

**Prompt: the line ends with `Type ready:`.** It names the base and the evidence directory. Don't answer yet.

**Step 5. Terminal 2.** Paste:
```bash
B=( $P/hosted-dedicated-*(/N) ); E=( $P/hosted-evidence-*(/N) ); print -r -- "base: ${#B} evidence: ${#E} (both must be 1)"; B=$B[1]; E=$E[1]
```
Expect `base: 1 evidence: 1`.

**Step 6. Terminal 2.** Paste:
```bash
t3 serve --base-dir "$B" --host 127.0.0.1 --port 3799 >"$E/t3_stdout" 2>"$E/t3_stderr" & T3PID=$!; print -r -- "t3 pid $T3PID"
```
It prints the dedicated T3's PID. The cleanup steps stop exactly that process, and remove the base only after it has exited. Without a valid PID they stop and remove nothing.

**Step 7. Terminal 2.** Paste:
```bash
ln "$L/run-stdout" "$E/stdout" && ln "$L/run-stderr" "$E/stderr" && print -r -- linked
```
Expect `linked`. Hard links are regular 0600 files, which the evidence check accepts. The harness also checks that the linked files are its own stdout and stderr, so a link to an earlier run's output reads as unavailable.

**Step 8. Terminal 1.** Type:
```
ready
```

**Prompt: the line ends with `type its id:`.**

**Step 9. Terminal 2.** Paste:
```bash
t3 project add --base-dir "$B" --title live-4e1 <empty private project directory>
```
Copy the project ID it prints.

**Step 10. Terminal 1.** Paste the project ID, then press Enter. It appears on screen.

**Prompt: the line ends with `then type its code:`.**

**Step 11. Terminal 2.** Paste:
```bash
t3 pair --base-dir "$B" --scope orchestration:read --scope orchestration:operate
```
Copy the code it prints.

**Step 12. Terminal 1.** Paste the code, then press Enter. It appears on screen. The echo goes to the terminal only, never to the captured output (C-001 echo amendment, Kent 2026-12-04).

**Wait.** The provider checks take a few minutes, and terminal 1 stays quiet while they run.

**Prompt: the line ends with `Type revoked:`.**

**Step 13. Terminal 2.** Paste:
```bash
t3 auth pairing list --base-dir "$B"
```
Expect `No active pairing credentials.` If anything else appears, stop and tell the driver.

**Step 14. Terminal 2.** Paste:
```bash
for s in $(t3 auth session list --base-dir "$B" | grep -oE '^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}'); do t3 auth session revoke --base-dir "$B" "$s"; done; t3 auth session list --base-dir "$B"
```
Expect the last line to be `No active sessions.` Leave T3 running.

**Step 15. Terminal 1.** Type:
```
revoked
```
The harness re-checks the instance, then confirms that the same lookup with the same bearer is now refused.

**Prompt: the line ends with `Type removed:`.**

**Step 16. Terminal 2.** Paste:
```bash
if [[ $T3PID == <-> ]] && kill $T3PID; then for i in {1..20}; do kill -0 $T3PID 2>/dev/null || break; sleep 1; done; if kill -0 $T3PID 2>/dev/null; then print -r -- "T3 still running: stop"; else rm -rf "$B"; fi; else print -r -- "no running T3 PID: stop and tell the driver"; fi; ls -A $P
```

**Step 17. Terminal 1.** Type:
```
removed
```
The harness reads the controller logs from `hosted-private-*`, so that directory must stay until the test exits. The harness then scans every capture and the evidence for the code and the bearer, and writes `evidence.json`, which holds symbols only.

**Step 18. Terminal 2.** Wait until terminal 1 returns to the shell prompt, then paste:
```bash
rm -rf $P/hosted-private-*(/N); ls -A $P
```

**Step 19.** Tell the driver the run is done. The driver reads only the symbol lines of `run-stdout`, never the whole file, because after a `*_canary` failure that file may hold the secret:

```bash
grep -E '^(=== RUN   TestHostedLive|--- (PASS|FAIL): TestHostedLive \([0-9.]+s\)|PASS|FAIL)$|^    hosted_[a-z_]+\.go:[0-9]+: [a-z0-9_ ,]+$' "$work/run-stdout"
```

Every pattern is anchored at both ends, so no other text on a matching line can come through. The driver reads `evidence.json` only when it exists, because the harness writes it only after a clean scan. If it is missing, the symbol lines are all the driver reads. Then the driver tells Kent when the evidence directory can be removed.

## Result

- **Pass:** all of these hold in the same run (lead ruling 2026-12-04):
  - every provider row is `ok`, or `retry_key_reused` for the retry;
  - `GrantResolved`, `BearerRejected` and `BaseGone` are all true;
  - the scans are clean.

  Rows from an earlier run count only as supporting evidence.
- **Anything else** means SC-002 has not passed. That includes `teardown_pending_operator_readback`, `teardown_incomplete`, `*_unavailable`, `*_canary`, `live_parameters_refused` and any failed row. The driver reports the symbol.
- **A failed create or lookup shape check** is a conformance finding: real T3 differs from the double.

## If the run ends early

The harness never deletes anything, so after an early end Kent cleans up by hand in terminal 2. Paste these one block at a time.

```bash
t3 auth pairing list --base-dir "$B"
```
```bash
for s in $(t3 auth session list --base-dir "$B" | grep -oE '^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}'); do t3 auth session revoke --base-dir "$B" "$s"; done; t3 auth session list --base-dir "$B"
```
```bash
if [[ $T3PID == <-> ]] && kill $T3PID; then for i in {1..20}; do kill -0 $T3PID 2>/dev/null || break; sleep 1; done; if kill -0 $T3PID 2>/dev/null; then print -r -- "T3 still running: stop"; else rm -rf "$B" $P/hosted-private-*(/N); fi; else print -r -- "no running T3 PID: stop and tell the driver"; fi; ls -A $P
```

If the pairing list is not empty, the driver checks `t3 auth pairing revoke --help` and gives Kent the exact command.

## Run history (2026-12-04)

| Run | Result | Cause |
|---|---|---|
| 1 | `CLI controller outcome or capture, want ok` | Driver setup error. The evidence parent had group-writable ancestors, so the controller refused with `unsafe_location`. The fold adds the ancestor preflight and puts the refusal code in the failure symbol. |
| 2 | `live_parameters_refused` | The answer to the project-ID prompt was typed into the wrong window. The check refused it, as designed. |
| 3 | `teardown_pending_operator_readback` | All 8 provider rows were green. The driver's revoke block held a literal `<id>`, which zsh rejected, so the `revoked` prompt timed out. |
| 4 | PASS (290 s) | All rows green, all teardown checks true, scans clean. |
