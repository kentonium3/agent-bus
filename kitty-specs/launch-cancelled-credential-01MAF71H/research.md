# Research: Refuse a cancelled join's credential at seat launch

Measured on `main` at `c6042ea5` on 2026-12-22, on Linux, with the real client and the real server code in a test process, unless a line says "from the code".

## R1. What happens after a lost reply and a cancel

The first join's reply is lost, the join is cancelled, and the client joins again.

| Client and server | Ordinary join | Launch join |
|---|---|---|
| `main` | refused every time (4 of 4) | accepted with the cancelled credential |
| `main` plus the server check | refused every time (4 of 4) | refused every time (4 of 4) |
| agent-bus#273's client (`2b41c3d8`, merged with `main` for the trial), server unchanged | refused once, then a new credential | accepted with the cancelled credential |
| agent-bus#273's client plus the server check | refused once, then a new credential | refused once, then a new credential |

- **Decision**: build on agent-bus#273, and don't ship the server check before it.
- **Rationale**: without #273 the client never drops the credential, and the check would turn a working relaunch into a permanent refusal.
- **Alternatives considered**: a client change here. #273 already covers it.

## R2. What the client does with the refusal

From lab-worker-e's answer (`m-3hg9b8z7yhykbcmqwomjmljwqc`) and the code at `2b41c3d8`: a refused `session.join` whose `data.intent` is `cancelled` and whose data has no `choices` makes the client drop every pending entry of the conversation with that credential, and every unfinished first-join acknowledgement whose copy holds it. A record that another process has locked stays, together with its copy, so a pending entry can be left after the refusal. A refused replay of a saved attempt names its own `--attempt` command in place of the refusal's.

- **Decision**: the server sends this refusal only when no open join holds the credential, and never for a session's credential.
- **Rationale**: otherwise the client deletes the only way to finish an open join.
- **Alternatives considered**: leave out `data.intent` when an open join exists. The seat would still be refused and couldn't continue its own join.

## R3. How a cancelled join and an open join can share a credential

Before this fix, a launch opens a join with the cancelled credential. After an upgrade, that join can still be open until it expires. From the code, a joined join can't cause this: `checkJoinHash` refuses its hash first, without data.

- **Decision**: one shared helper, so that an ordinary join also spares the open join.
- **Rationale**: once the launch is released, an ordinary join of the same conversation could meet the same state. From the code, it could then also supersede the open join and open a third one with the dead credential, so the creation of an intent has its own guard.
- **Alternatives considered**: an exception in the launch path only.

## R4. Where the check goes

With the check before the `from_intent` check, attach's poll of a cancelled join named the join, the client dropped the credential, and the next join and its polls succeeded. On `main` that poll gets a bare `state_conflict` (from the code).

## R5. An unpinned launch join that is repeated is refused

This isn't a fault. For a first launch join: after the first good reply the client saves the scope with the credential. A repeated launch join sends no scope and no join ID, so the entry doesn't match and the client makes a new credential. The bus refuses it, because the launch already has a pending join. Attach polls with the saved ID, so it doesn't meet this.

## R6. The next command

- `session join --conversation <C>` is refused while the seat's launch is unbound (from the code, `join.go`).
- `session join --launch-id <L>` is `unsupported` by contract.
- `attach --launch-id <L> --conversation <C>` is what the seat's own configuration runs, and attach's argument check accepts exactly this order.
- **Decision**: the third, for terminal seats.
- **Limit**: it needs the seat's own environment, because the launch proof is saved there, and it joins only after the provider's handshake. Typed in a shell, it sends nothing. The contract text says to restart the connection.
- **Hosted seats**: the refusal comes before the handle is used, so the thread can run the same `hosted attach` again. From the code, a launch that has used its handle can't get another; then the operator starts a new launch.

## R7. How a hosted seat can meet the refusal

From the code, a new hosted launch has a new conversation, so it can't send an old credential. A resumed launch keeps the conversation: if the join of an earlier resumed launch was cancelled, the client can send its credential with a new, valid handle. The hosted test uses this case.

## R8. Attach's restart

From the code, `cancellationRestart` needs a saved join ID, although the contract says without condition that attach "starts a fresh join once".

- **Decision**: allow it with any pending entry at the start. Keep the condition that no pending entry is left before the restart.
- **Rationale**: it matches the contract, and it can't loop.
- **Alternatives considered**: leave it out. The lead decided to include it (`m-16zes7dp05xfza8jyisw312mq3`).

## R9. Post-plan review, round 1 (Codex, GPT-6, xhigh, 2026-12-22)

| # | Finding | Disposition |
|---|---|---|
| 1 | The open-join exception lets another join open with the dead credential | Accepted: the guard where an intent is created |
| 2 | Another conversation or a new registration escapes the check | Declined. It is the same for an ordinary join, and the client makes a credential for one conversation only. The invariant's wording is now limited to one conversation and agent |
| 3 | The named refusal comes before the handle and the resumed session are checked | The order stays; the plan's wording was wrong and is fixed. The bus names the join only to the identity that opened it, as for an ordinary join, and the credential is dead in any case |
| 4 | Attach with a saved session doesn't restart by itself | Out of scope: the contract's promise is for the first join. Stated as a limit in the spec and in D118 |
| 5 | The command can't be used from a shell, and a refused acknowledgement still gives the ordinary command | Accepted: text, test through the real attach, and one function for both refusals |
| 6 | A hosted seat keeps a valid handle, so a new launch isn't the only way on | Accepted in the contract text. No client change: the thread can run the same command again |
| 7 | A poll can get another cancelled join back | Accepted |
| 8 | D117 can keep a pending entry, and a replay replaces the command | Accepted: R2, the plan and a test |
| 9 | Split the open-join test at the release of the launch | Accepted |
| 10 | The hosted test's setup and the secrecy check | Accepted |

## R10. Post-plan review, round 2 (Codex, GPT-6, xhigh, 2026-12-22)

| # | Finding | Disposition |
|---|---|---|
| 1 | By the data model, a poll of the cancelled join could name it while an open join has the credential | Accepted: the table, the text and a test |
| 2 | The guard at the start of `rejoin` would refuse a resumed launch that waits for approval | Accepted: the guard comes after the loop |
| 3 | An acknowledgement after its launch was released or replaced never gets the command | Accepted: the cancelled check comes first |
| 4 | Attach with a saved session sends no `from_intent`, so with two cancelled joins on one credential the older one can be named, and attach ends with `not_member` | Not changed. It needs a saved session and two cancelled joins from before this fix; attach ends either way, and the credential is dropped |
| 5 | Attach with a saved session drops the reply's command | Accepted, and the wording of NFR-002 and SC-001 |
| 6 | Declines 2 and 3 of round 1 hold; the reason given for 2 was wrong | The wrong sentence in R9 is removed: agent-bus#273's client clears its pending joins when it registers again |
| 7 | The promises for ordinary joins and after a release are too wide | Accepted |
| 8 | Name the build tag, and check the refusal and the receipt for secrets | Accepted |

## R11. Post-plan review of the addition for agent-bus#305, round 1 (Codex, GPT-6, xhigh, 2026-12-22)

| # | Finding | Disposition |
|---|---|---|
| 1 | The client can retry the read with another credential, so the refusal may not be about the saved entry | Accepted: the read is bound with `BindSession` |
| 2 | Another process can discard the record after it was chosen, so the session is removed for nothing | Accepted by a new order: replay first, then replace in one store change. Nothing is removed before the new session is there |
| 3 | Another credential doesn't mean another session, and an older record can allow the removal | Accepted: the session ID in the reply decides, and the record order is `enrollRecover`'s |
| 4 | `--project` or `--role` can fit the ended session but not the recovered one | Accepted: checked before the replay |
| 5 | After a refused replay, the run can open or replace a join | Accepted: the run ends |
| 6 | `session leave` on a replay, and a local refusal | Accepted: first send only |
| 7 | State the once-per-run limit; FR-014 has no check that fails first | Accepted: the text, and the row goes into the gate's list first |
| 8 | The tasks don't have WP02 yet; both packages edit `gates_test.go` | The tasks follow this review. The packages are built one after the other, so each measures what is there |

The first design removed the ended session and then recovered the newer one. It left a time without any saved session, and most of the findings came from that.

## R12. Post-plan review of the addition for agent-bus#305, round 2 (Codex, GPT-6, high, 2026-12-22)

| # | Finding | Disposition |
|---|---|---|
| 1 | After a replay, the clean-up can delete another join's record | Declined after a check of the code. `dropFirstJoins` gets the join's ID there and removes only that join's records, which can return only the same session (`internal/cli/join_over.go`, at `2b41c3d8`). The proposed test is added |
| 2 | If the saved entry goes while the replay is on its way, `promote` adds the session as if none was saved | Accepted: the comparison comes first |
| 3 | The read after the replacement is still bound to the ended session | Accepted |
| 4 | A bound first read loses the recovery of a lost rotation | Accepted: the first read stays, and a second, bound read decides |
| 5 | `--project` or `--role` that fits only the newer join is refused before the read | Not changed. That refusal sends nothing and gives the command without the scope, which recovers the join |
| 6 | Tests for a local refusal of `session leave`, and for a recovered session that has ended too | Accepted |
