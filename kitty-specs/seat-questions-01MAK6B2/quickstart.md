# Quickstart: Seat list and seat questions acceptance (Office4, scratch bus)

This is a live Stage A-style run on a scratch bus. It follows the slice-1 Stage A sheet for steps 0–8: baseline, build, scratch root, controller, profiles, project and lead enrolment.

Ground rules:
- Use one HOME for every command (agent-bus#331).
- Pin `--terminal-program` to the absolute tmux (agent-bus#329).
- Never open, print or copy a credential file by hand.
- Run every command in "Pass when" exactly as printed (SC-004).

Revised 2026-12-24 after the post-plan review (F8). Each row names the fixture that proves it.

## Rows

| Row | Fixture and steps | Pass when |
|---|---|---|
| Q1a Approval, operator and pre-enrolment wake | **Pending continuity approval.** Enrol a terminal seat once, so it has a bound session. Stop its provider (`session stop`), withdraw the seat's standing role approval (`seat configure … ` without `--role-approval`), then `start --seat S`. The launch-bound continuity join now waits for operator approval. Read `seat questions --seat S` twice as the operator, and read the agent's notification stream. | The two operator reads give one `approval` question with the same id and `since`. The stream shows the same numbered choices, with "The operator runs this with `!`.". Running the printed operator command approves the join, and the next read is `[]`. |
| Q1b Session read and access | **The already-bound fixture**: an enrolled seat, plus a second unbound worker in the same project. Read the seat's questions as the bound session (`--conversation C`) and as the worker. | The bound session gets 200 with the same list as the operator. The worker gets `forbidden`, capability `session`. |
| Q2 Late launch | Start a seat, then kill its tmux session before it joins. Wait past the join deadline. Read the questions on Office4, then from a second profile with another `machine`. | One `late_launch`, id `S:L`. The server says the cause is unknown. Only the Office4 read adds the journal sentence. Attach is navigation. Restart and stop carry `--launch L --epoch E` and have no `local` form. |
| Q3 List | Seats in requested, launched, enrolled, paused, uncertain and retired. Run `seat list` and `seat list --all`, 3 times. | Retired appears only with `--all`. Each row's `questions` equals its `seat questions` length, in 3 out of 3 runs (SC-003). |
| Q4 Attach | On an enrolled terminal seat, run the reach command `agent-bus seat attach --seat S`, then detach with the tmux prefix. Then run it from the second profile. | It attaches to the running pane, and the launch id and epoch are unchanged. From the second profile, it refuses and names Office4. |
| Q5 Unknown history | **Not run live** (analysis U1, 2026-12-24): only an older store format produces a vacant seat retired with no cause, and the mission builds no such store. CI carries this case through `entry-mode` `unknown-history-new` (including the menu-selected and internal `new: true` negatives and the plain-start refusal) and `entry-restart` `unknown-history-fence`. The run record names both cases and their results. | Both CI cases green in the CI-faithful gate. The run record says the live Q5 run is not done. |
| Q6 Wake after enrolment | An enrolled seat with a pending question (Q2's seat, once it is bound again by the Q1a route). Read the notifications, answer through the operator CLI, then read them again. | The agent sees the same id, numbers and commands, with the `!` line. After the answer, nothing more is relayed for that question. |
| Q7 Latency | 20 seats and 10 pending intents. Run 100 questions reads and 100 status reads, then `seat list --all` with 50 seats. | questions p95 under 200 ms and at most 1.5 times the status p95. The list finishes in under 1 s (NFR-001). |

## Automated coverage (CI)

- `entry-questions`, `entry-list`, `entry-question-access`, `entry-question-busy` and `entry-wake-questions`;
- the new `entry-mode` and `entry-restart` cases;
- each WP's Go tests.

Q1a's recipe (withdrawing the role approval before a continuity restart) is checked against `entry-role-grant` by WP06 before the run. If it does not produce `awaiting_approval`, WP06 asks the lead for a fixture instead of improvising one.

Teardown follows Stage A 13c–13f. The live controller, pointer and `client.json` are unchanged.
