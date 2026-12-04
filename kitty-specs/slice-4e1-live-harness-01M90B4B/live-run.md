# Slice 4e.1 live run: driver and operator runbook

Status: ready for Kent's desk time, 2026-12-04. The procedure was rehearsed offline end to end against the T3 double (prompt order, parameters, capture routing, evidence and canary scan). The only steps the rehearsal could not prove are the bearer-rejection contrast, the `removed` prompt and the base-gone check; those are proven live.

## Who does what

- **Driver:** the agent session running the mission. It builds the binaries and prepares this runbook. It never sees the pairing code or the bearer.
- **Kent:** the operator. He gives the go in the driver session, starts and stops the dedicated T3, pairs, types every prompt answer, revokes, and removes the run directories.
- **The harness deletes nothing.** Kent stops T3 and removes the dedicated base and the private directory himself.

## Before the run

1. **Kent's go.** Kent gives the go directly in the driver session (C-001). A relay doesn't count.
2. **T3 pin.** In a terminal, `t3 --version` must report `t3 v0.1.11`, the version Slice 4d targets. The harness doesn't check this itself.
3. **Accounts and usage.**
   - The provider CLIs use Kent's real `~/.claude` and `~/.codex` logins, so the run's test threads belong to his accounts. They exist only in the dedicated, disposable T3 base.
   - Each plan needs enough usage left for a few short test threads. If a provider is rate-limited, its CLI or T3 shows a usage-limit message instead of a reply.
   - If that happens mid-run, the provider's row fails, the harness still runs its teardown checks, and the run ends without a pass. Nothing is left in an unknown state. Kent then finishes cleanup as described under "Afterwards".
4. **Desk time.** About 25 minutes at a private terminal: a foreground controlling terminal, not inside tmux or screen, and not recorded. A second private terminal is needed for T3.
5. **Prepare the second terminal before launching.** Set `umask 077` there, and have the T3 start command and the two `ln` commands typed out ready, with placeholders for the base and the evidence directory.

## Build (driver)

From the approved lane checkout, into a private directory outside the repository:

```bash
umask 077
work="<private 0700 directory outside the repo>"
export GOTOOLCHAIN=local GOPROXY=off GOWORK=off GOVCS='*:off'
go test -mod=readonly -c -tags hostedintegration -o "$work/hosted-live.test" ./cmd/agent-bus
go build -mod=readonly -o "$work/agent-bus" ./cmd/agent-bus
```

## Parameters

The harness reads its parameters from the environment. Every label must match `^[a-z][a-z0-9_-]{0,31}$`.

| Variable | Value | Notes |
|---|---|---|
| `AGENT_BUS_4E1_LIVE` | `1` | Opt-in. The run also requires the exact `-test.run '^TestHostedLive$'` selector, not CI, no tmux or screen, and the typed confirmations. |
| `AGENT_BUS_4E1_MACHINE` | `office4` | Symbolic machine label. |
| `AGENT_BUS_4E1_CONTROLLER` | `$work/agent-bus` | Absolute path to the controller binary. |
| `AGENT_BUS_4E1_EVIDENCE_PARENT` | `<private 0700 directory outside the repo>` | Absolute, and outside the module. The harness creates the base, evidence and private directories under it. |
| `AGENT_BUS_4E1_PROVIDERS` | `claude_code,codex` | Both are required for SC-002. |
| `AGENT_BUS_4E1_CLAUDE_CODE_ACCOUNT` | `kent_claude` | Symbolic account label. |
| `AGENT_BUS_4E1_CODEX_ACCOUNT` | `kent_codex` | Symbolic account label. |
| `AGENT_BUS_4E1_CLAUDE_CODE_MODEL`, `AGENT_BUS_4E1_CODEX_MODEL` | Kent confirms at the desk | Use the model T3 shows for each provider. The harness refuses an empty value. |
| `AGENT_BUS_4E1_CLAUDE_CODE_INSTANCE`, `AGENT_BUS_4E1_CODEX_INSTANCE` | Kent confirms at the desk | The provider instance ID that T3's provider selection reports. The select step refuses a mismatch. |

The T3 project ID is not a parameter. The harness asks for it after `ready`, because the project can only exist once the dedicated T3 is running.

## Run

1. **Start the run.** In Kent's private terminal, change into the lane checkout (its root or `cmd/agent-bus`). The run must start inside the module: from anywhere else it refuses with `live_parameters_refused`. Export the parameters, then start the run. Stdin must be that terminal. Prompts go to the terminal directly, so stdout and stderr can be redirected:

   ```bash
   umask 077
   "$work/hosted-live.test" -test.run '^TestHostedLive$' -test.v -test.timeout 25m \
     >"$work/run-stdout" 2>"$work/run-stderr"
   ```

   The 25-minute timeout is only an outer bound. The harness caps the whole run at 15 minutes, of which the main phase is 13.

   Each private prompt waits up to 5 minutes for an answer; the whole run still ends within the 15-minute cap. A timed-out prompt ends the run without a pass.

2. **Confirm the terminal.** At the first prompt, type `private-unrecorded` if the terminal is private and unrecorded.
3. **Start T3.** The next prompt shows the dedicated base and the evidence directory. In the second terminal:
   - Start the pinned T3 with `--base-dir <base>`, redirecting its output to `<evidence>/t3_stdout` and `<evidence>/t3_stderr`, and sign in.
   - Link the run's own output into the evidence directory: `ln "$work/run-stdout" "<evidence>/stdout"` and `ln "$work/run-stderr" "<evidence>/stderr"`. Hard links are regular 0600 files, which the evidence check accepts.
   - Type `ready` in the first terminal.
4. **Project.** Create a disposable project in the dedicated T3 and type its ID at the prompt.
5. **Pair.** In the second terminal, run `t3 pair` for the dedicated base with read and operate scopes. Type the code ONLY into the harness's no-echo prompt in the first terminal. Never paste it anywhere else.
6. **Provider rows.** For each provider, the harness runs select, create, an exact Lookup, a shape check against the double's projection, and a changed-payload retry, which must give `retry_key_reused` with zero launch writes.
7. **Teardown.**
   - When prompted, revoke any unused grant and the session in the dedicated T3, leave T3 running, and type `revoked`.
   - The harness re-checks the instance and confirms that the same Lookup with the same bearer is now refused.
   - Only then does it ask Kent to stop T3 and remove the base; he types `removed`.
   - **Do not remove `hosted-private-*` yet.** The harness reads the controller logs from it after this prompt.
8. **Evidence.** The harness scans every capture and the evidence for the code and the bearer, then writes `evidence.json` (symbols only) into the evidence directory.

## Afterwards

- **After the test exits,** Kent removes the `hosted-private-*` directory, which still holds the now-revoked bearer.
- **Pass:** every provider row is `ok`, or `retry_key_reused` for the retry; `GrantResolved`, `BearerRejected` and `BaseGone` are all true; and the scans are clean.
- **Anything else** (`teardown_pending_operator_readback`, `teardown_incomplete`, `*_unavailable`, `*_canary`, a failed row) means SC-002 hasn't passed. Kent finishes cleanup by hand (revoke, stop T3, remove the base and `hosted-private-*`), and the driver reports the symbol.
- A failed create or lookup shape check is a real conformance finding: real T3's reply differs from the double. It is reported as such, not as a harness fault.
- Kent removes the evidence parent's remaining directories once the driver has recorded the symbolic result.
