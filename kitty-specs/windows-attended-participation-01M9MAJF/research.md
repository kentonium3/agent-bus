# Research: Windows attended participation and enroll advance

Read-only research against `kitty/mission-windows-attended-participation-01M9MAJF` at 73c44b3 (code identical to main 98388b5). Line references are to that tree. Author: architect-alphonso (Claude Opus 5.5), 2026-12-12.

## R-01 Do Go joins wait on lead presence?

**Decision:** The spec assumption holds for every state `enroll advance` drives automatically. `--wait` polls only the current pinned join intent.

**Evidence:**
- `session.join` decides from the published role, open slots, approval and workspace mapping. Lead presence is not an input. See `newJoin` and `joinRoleOpen` (`internal/membership/join.go:273-335`), `afterWorkspace` (`join.go:583-593`) and `requiredApproval` (`internal/membership/intents.go:198-220`).
- The waiting states are `awaiting_approval` and `choosing_workspace`, both approved by the operator through `project configure --approve-intent` or `--approve-workspace` (`internal/membership/choices.go:22,56-62,105-115`), and `awaiting_acknowledgement`, which the agent acknowledges (`choices.go:64-67`).
- Lead standing is read only after the fact. `arrived` fires the lead-arrival hook once a lead session mints (`internal/membership/acknowledge.go:245-256`). `LiveLeadAt` is used only by manager alerts and publishing (`internal/manager/alerts.go:58`, `publish.go:45,83`).
- **The one exception is outside this mission.** The `offered` state exists only after a lead's `session offer` (`internal/membership/offer.go:87`), and the menu's "Wait to be assigned" choice waits for such an offer (`choices.go:53`). `enroll advance` never chooses "Wait to be assigned", so it never waits on a lead. An agent that wants assignment instead of a role uses the existing `session join` menu, which is unchanged.

**What `--wait` polls:** the same request the next run would send, at most once per second, for at most `--wait` seconds (0–30):
- `awaiting_approval`: the pinned read `AttachPollRequest(C, intent)` (`internal/cli/join.go:35-38`). The server re-evaluates the approval for an eligible pin (`join.go:143-151`, `pendingJoinResult` at `join.go:337-372`).
- `choosing_workspace`: the scoped join with the current `workspace_ref`, the existing "Use the approved clone" command (`choices.go:107`). It moves the intent on only after the operator maps the clone (`chooseWorkspace`, `join.go:595-609`).

The wait stops at the first result whose state, choices or digest differ from the last one, at any refusal, and at `outcome_unknown`. It never sends `--approve-intent`, `--approve-workspace`, `session cancel` or an acknowledgement.

**Alternatives considered:** a Python-style wait-for-lead step (rejected, because no Go join path needs it), and long-polling `governance status` (rejected as a second read surface for the same intent).

## R-02 Which first-join code path, and who writes the pending-join entry (FR-010)

**Finding: there is already exactly one writer.** Every pending-join entry is written by the CLI bearer store under its lock, in `writeRun.prepareSecret` (`internal/cli/secrets.go:106-251`). `session join` (`Client.Join`, `join.go:19-21`) and attach's first join (`Client.AttachJoin`, `join.go:296-298`) both reach it through `Client.join` → `executeWriteMode` (`join.go:23-33`, `attempts.go:340-445`). The two paths differ in only one way: `firstAttachJoin` refuses with `state_conflict` when the conversation already has a session (`attempts.go:362-364`).

Two properties make concurrent or repeated joins converge on one intent:
1. `prepareSecret` reuses the existing entry's prospective bearer for the same conversation and scope, or for the same `from_intent` (`secrets.go:182-212`).
2. The server returns the existing pending intent when the bearer hash matches, and refuses a different hash with `state_conflict` (`join.go:180-205`).

A rerun after a lost reply therefore resumes the same intent, and a second writer can't mint a competing one.

**Decision:** `enroll advance` uses the attach first-join path, not the ordinary `session join` path. One exported helper is extracted, `Client.EnrollJoin(ctx, conversation, scope, fromIntent)`: it builds `joinRequest(C, scope, fromIntent, "", "", true)` and runs `executeWriteMode(..., firstAttachJoin)`. `Client.AttachJoin` becomes `EnrollJoin(ctx, C, scope, "")`. That gives one shared first-join implementation (the lead's stated preference, 05:14Z) and one pending-entry writer. Pinned reads reuse `AttachPollRequest` unchanged. `enroll advance` never sends a join for a conversation that has a session entry. Rejoin and continuity stay with attach (`supervisor.go:128-152`).

**Correction (2026-12-12, post-plan review F-02).** The helper described above would have dropped managed-launch binding. Today `AttachJoin` → `Client.join` → `boundJoinRequest` (`internal/cli/join.go:23-33,59-69`) keeps the `WithLaunch` context and sends the launch ID and proof. A bare `joinRequest(..., "", "", true)` sends neither, and the server refuses an unbound join for a launched conversation (`internal/membership/join.go:115-119`). The corrected helper is `EnrollJoin(ctx, C, scope, fromIntent)` = `boundJoinRequest(ctx, C, scope, fromIntent, true)` run through `executeWriteMode(..., firstAttachJoin)`. It is `Client.join` with a `fromIntent` parameter added. `AttachJoin` stays `EnrollJoin(ctx, C, scope, "")`, byte-identical on the wire. The existing managed-launch attach tests remain the owning regression coverage.

**Correction (2026-12-12, post-plan review F-04).** Bearer reuse needs a matching scope or `from_intent` (`secrets.go:182-212`). The two properties above therefore do not cover an unscoped attach join overlapping a *scoped* first join: the two prepare different secrets, the server's pending match ignores the nil-scope menu intent when `project` is set (`membership/join.go:180-190`), and `newJoin` creates a second intent. The fix is that `enroll advance`'s first join is always the unscoped request attach sends, so the second preparer under the store lock reuses the first's bearer, and scope is chosen only by answering that menu intent with `from_intent`. The lock covers preparation, not dispatch. Convergence therefore rests on the shared bearer hash, which the server matches idempotently, and not on dispatch order. N4(c) proves this with a barrier that spans preparation and dispatch.

**Correction (2026-12-12, post-plan review F-01).** Pending-entry reuse does not recover a lost *acknowledgement* reply. Once `governance.acknowledge` commits, `mint` has bound the prospective bearer hash to the new session (`acknowledge.go:200`), and every later join for that hash fails `checkJoinHash` (`membership/join.go:88-95,121`). The client has no session entry until it sees the reply. Recovery replays the retained acknowledgement attempt with `ReplayAttempt` (`internal/cli/recovery.go`), as `governance acknowledge --attempt` does (owned by `internal/cli/join_test.go:123-145`). Attempt records carry `operation` and `scope.conversation_ref` (`attempts.go:32-37`), so `enroll advance` finds the unsettled acknowledgement for `C` and replays it before any other write.

**Alternatives considered:** the ordinary `session join` path. Rejected because its stale-session handling (`staleJoin`, `join.go:422-448`) can clear a stored session and rejoin, which would make `enroll advance` a second rejoin writer, against the lead's ruling.

### Resolved: who performs the first join under the print-launch topology (D-01 = D1, lead 2026-12-12 05:27Z)

The printed line starts Claude with `--mcp-config <wake file>`, so Claude starts `agent-bus attach` at launch. Attach answers the MCP handshake and, with neither entry, sends its first join at once (`supervisor.go:79-92,360-407`). This happens before the agent can type anything. So the ruling's literal order ("`enroll advance` runs before the first `attach`") does not hold in the normal flow unless attach changes. This was decision **D-01** in [plan.md](plan.md#d-01-first-join-order-resolved-d1), deferred to the lead as `01M9MB4F585ZX9CBKNS94FQ5PH`. The lead resolved it as D1 on 2026-12-12 (05:27Z): either order, one join, one shared first-join implementation, and the attach contract is unchanged.

- **D1 (recommended): either order, one join.** Attach keeps its first (menu) join. `enroll advance` reads `ReadConversation(C)` (`bearers.go:193-217`), pins the pending intent and answers the menu with `from_intent` and a scope. Attach already follows a candidate created by a CLI choice command through its pinned resume path (`supervisor.go:380-399`, AdoptJoinCandidate in `secrets.go:35-58`, contract `surfaces.md` "First join"). If `enroll advance` runs first (attach not yet started, or operator-only use), attach resumes its entry (`surfaces.md` "Resume a join"). FR-010's test already reads this way, but the spec rule sentence would change to "one join per conversation; `attach` owns every rejoin". No attach code change.
- **D2: attach defers.** Unseated attach with neither entry waits, polling local state with no bus write, until `enroll advance` writes the pending entry, then follows it. The rule holds literally. Cost: a frozen attach contract change (`surfaces.md` "First join"), an estimated +20–40 lines in `internal/wake` (headroom 58), changes to the existing first-join acceptance cases in `internal/api/attach_acceptance_test.go`, and operator-only attach then needs a separate `session join`.

## R-03 Print-launch: where it lives and how it renders

**Decision:** `agent-bus launch print` is a local operator command with no bus call. Its handler goes in `internal/install`, registered in `install.Handlers()` (`internal/install/handlers.go:16-39`). Only its grammar row goes in `internal/cli/commands.go`. Install already owns:
- the wake-file writer (`prepareWake` and `publish`, `internal/install/wakeconfig.go:45-133`);
- the PowerShell renderer (`shellCommand`, `internal/install/render.go:48-70`), owned by `TestPowerShellCallOperatorAndSingleQuotes` and `TestControllerStartCommandViaHostShell`;
- the provider version floor (`launcher.ClaudeCode{}.CheckVersion`, used at `configure.go:105-109`).

It has 201 lines of headroom; `internal/cli` has none.

**Argv:** reuse the managed launcher's provider argv shape (`internal/launcher/child.go:276-286`): `--session-id C` or `--resume C`, `--strict-mcp-config`, `--mcp-config F`, `--dangerously-load-development-channels server:agent-bus`. Extract `launcher.ProviderArgs(mode, conversation, config)` so both callers share one definition. Launcher has an exact size budget, so update it by the measured delta in the same commit.

**Rendering (FR-004):** `Set-Location -LiteralPath '<workspace>'; & '<absolute provider path>' '<arg>' ...` on Windows, and `cd -- '<workspace>' && '<provider>' '<arg>' ...` elsewhere. Both use `shellCommand`'s existing quoting:
- single quotes everywhere;
- `'` doubled, and the smart quotes `‘ ’ ‚ ‛` doubled, because PowerShell treats them as delimiters (`render.go:61-62`);
- `$`, `` ` ``, `;`, `&` and spaces stay literal inside PowerShell single quotes.

Refuse a workspace or wake path containing CR, LF, U+2028 or U+2029 with `usage_invalid`; `pathShape` already excludes these for the wake path (`internal/install/controller.go:27`). The provider path comes from `exec.LookPath` on the configured `provider_program`, so the line does not depend on PowerShell's own command resolution.

**Correction (2026-12-12, post-plan review F-09).** `exec.LookPath` does not make a path absolute. A configured relative path with a separator is returned as given, and `provider_program` is an unconstrained string (`internal/cli/config.go:23`). After `Set-Location`, that path could fail, or run a different workspace-local program. `launch print` therefore applies `filepath.Abs` to the `LookPath` result, version-checks that exact path and prints it. The line also stops if `Set-Location` fails: PowerShell's `;` would otherwise run the provider in the operator's current directory. N1 owns both.

**Native argument passing:** PowerShell 5.1 (legacy) and 7.x (`Windows` mode) both quote space-containing arguments when calling an `.exe`. The arguments here contain no `"` (Windows paths can't), and none end in a backslash (the wake path names a file). The legacy embedded-quote and trailing-backslash defects therefore can't trigger. The owning test runs the printed line through the host's PowerShell against a real `.exe` stand-in (the Go test binary in helper-process mode), so native passing is exercised. A `.ps1` stand-in would bypass it.

**Known limitation (rare, no test):** if `provider_program` resolves to a batch shim (`claude.cmd` from an npm install), PowerShell hands the arguments to `cmd.exe`, which re-parses `% ^ & | < > !`. Only operator-chosen paths reach the line, so this is self-inflicted, not a trust-boundary crossing. Documented; the native installer's `claude.exe` is unaffected.

**New vs resume:**
- `--wake-config F`, with F absent, mints a conversation reference and publishes F owner-only through the existing fresh-publication path (`wakeconfig.go:110-133`, first reference kept under concurrency). The result is `ok` with the `--session-id` line.
- F present: read through `platform.ReadOwnerFile` and validated against `wakeShape`. It prints `--resume C` with `--resume`, and otherwise the `--session-id` line for F's reference, with result `unchanged`.

One wake file is one conversation. A new conversation for the same participant uses a new file name.

**Alternatives considered:**
- a conversation-keyed default directory (rejected: a new path convention, and `install configure --wake-config` already names files);
- putting print-launch in `internal/cli` (rejected: no headroom, and the wake writer would cross packages);
- rendering a `.cmd` refusal (rejected as rare, see above).

## R-04 Are wake and MCP configuration files already owner-only on Windows (FR-006)?

**Finding: creation is already owner-only. The read refusal exists but isn't actionable.**
- Writes use `platform.WriteAtomic`. On Windows the temporary file is created by `CreateOwnerOnly` with a protected owner-only DACL (`internal/platform/atomic_windows.go:16-24`, `owner_windows.go:49-80`). `MoveFileEx` or the fresh hard link (`wakeconfig.go:110-133`) keeps that DACL. Missing parents are created with `CreateOwnerOnlyDir` (`wakeconfig.go:92-106`).
- Windows CI already audits the wake file and its private parent in `TestInstallACLWindows` (`internal/e2e/install_acl_windows_test.go:47-68`, `.github/workflows/ci.yml:636-650`).
- Reads use `platform.ReadOwnerFile`, which opens without following a final reparse point and checks owner and DACL on the handle (`owner_read.go:8-15`, `owner_windows.go:99-150,199-221`). A permissive or reparse-point file is refused, but `prepareWake` maps every read error other than not-exist to a bare `state_conflict` (`wakeconfig.go:51-66`), and the operator can't tell why.
- The wake file **is** the per-conversation MCP configuration. There is no second MCP file.

**Changes:**
- In `prepareWake`, and in print-launch, which shares it, map a permission or reparse refusal to `unsafe_location` with `data.role` `"wake_config"` and `data.path`. That code's catalogued next step is "Repair or move data.path". Add `wake_config` to the role enum in the `install.configure` and `launch.print` response schemas.
- Map a final sharing or access violation from publication (Defender holding the file) to `busy` with `retry_after_seconds` 1. The replace is atomic, so existing state is unchanged.
- Never loosen protection.

**Corrections (2026-12-12, post-plan review):**
- **F-03 (parent):** `makeParents` accepts an existing parent after `os.Stat`, following junctions with no DACL check (`wakeconfig.go:95-106`). `ReadOwnerFile` protects only the final object, and `FILE_FLAG_OPEN_REPARSE_POINT` applies only to it (`owner_windows.go:144-146`). Mapping read errors therefore cannot enforce a parent property. On Windows, before reading or publishing, `prepareWake` calls the existing `platform.CheckOwnerOnly(filepath.Dir(F))` when the parent exists. That helper accepts directories, refuses a reparse point and checks owner and DACL on the handle (`owner_windows.go:108-116,207-221`); a refusal maps to `unsafe_location` with `path` set to the parent. This is Windows-only, following the `runtime.GOOS == "windows"` pattern of `internal/service/record.go:275`. On POSIX, `CheckOwnerOnly` would require an owner-only mode on the directory and could refuse existing wake parents such as a 0755 directory, a regression on the running Linux fleet during cutover. Ancestors above the immediate parent are a known limitation.
- **F-08 (`busy`):** the ordinary `WriteAtomic` can fall back to `replaceOpenFile`, which renames over the destination and *then* opens and flushes it (`atomic_windows.go:57-62,72-91`). A later access or sharing error therefore does not mean state is unchanged. A replacing wake publication uses `platform.WriteAtomicStrict`, which retries `MoveFileEx` for up to 2 s and never takes the fallback (`atomic_windows.go:49-56`). Only its refusal maps to `busy`. The strict writer's unchanged-on-refusal property is already owned by `TestWriteAtomicStrictRefusesOpenDestination` (`internal/platform/atomic_windows_test.go:104`). E1 adds only the install mapping row.

## R-05 Windows CI coverage

`go test ./...` runs on `windows-latest` (`ci.yml:20-38`), so the attach suite in `internal/wake` and the real-controller acceptance in `internal/api` already run on Windows. No `//go:build` tag excludes them, and the only skip is a sandbox loopback guard (`internal/wake/fakes_test.go:615`). That run is FR-001's positive control. The new owning tests are untagged, so they join it automatically. `TestControllerStartCommandViaHostShell` shows Windows runners have `powershell`. Windows timing flakes in the attach suite (see #132) are known and tracked there. A recurrence is reported, not hidden by retries.

## R-06 Result codes

Every result `launch print` and `enroll advance` returns reuses a catalogued code: `ok`, `unchanged`, `usage_invalid`, `credential_missing`, `unsafe_location`, `busy`, `state_conflict`, `acknowledgement_required`, `outcome_unknown`, `bus_unreachable`, plus pass-through of bus refusals. **No new codes**, so the exact `internal/contract` budget is untouched and NFR-001's catalogue condition holds.

The boundaries follow `session.join`, which returns `ok` with `intent.state` and `choices` for menu, approval and acknowledgement states (`membership/join.go:396-399`). `enroll advance` returns `ok` with `data.boundary`. It refuses only for an invalid command line, a changed digest (`acknowledgement_required`, with the new instructions shown) and bus or local failures.

## R-07 Adversarial evidence and supply chain

No dependency is added, upgraded or removed. The supply-chain checks (DIRECTIVE_051) and the adversarial-squad pass for dependency decisions don't apply. The post-plan review (paula-patterns and debugger-debbie, then the Codex post-plan checkpoint one effort lower) carries the security properties FR-004, FR-005, FR-006, FR-011 and FR-012 in its brief.
