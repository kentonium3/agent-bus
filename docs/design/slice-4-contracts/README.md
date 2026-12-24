# Slice 4 contract package

The package inherits the live Slice 4a → Slice 1 chain. The local vector schema
extends the inherited vector ID for launch-only actions. Shared schemas,
fixtures and the catalogue resolve from their owning package. The local fixtures and
schema IDs support the handover cases.

Run strict static validation from the repository root.

```sh
go run ./cmd/contract-test validate docs/design/slice-4-contracts
```

[Surface contracts](surfaces.md) define the wire and lifecycle behavior.
The [test index](contract-tests.md) identifies 107 active cases (D121 turned on `entry-restart` and `entry-mode`; D112 added `entry-admission`; D122 added the eight adoption vectors in `vectors/seat-adoption.json`). The pin generator
covers the D74 journal, suite-local pairing schema, managed action and hosted
create vectors, together with the seven D75 handover cases.

The contract-first checkpoint runs strict validation, then expects exactly five
`harness:hosted_create_check` gaps and 66 passes from the logical-time candidate.
The combined candidate requires a pass for every active case, 107 since D122, with zero gaps, failures and OS exclusions
on Linux and macOS. CI counts the active cases from the vector files. The managed gate takes the untagged release helper from
`AGENT_BUS_4D_PRODUCT_BIN` and the tagged command-test executable from
`AGENT_BUS_4D_TEST_BIN`. The open control uses the tagged controller supplied by
`AGENT_BUS_4E2A_TAGGED_CANDIDATE_BIN`. The re-pair vector uses the `--bin` candidate
to reach T3 first contact through shipped Claude Code admission.
The live test requires a separate operator run.

| Launch harness action | Arguments | Effect |
|---|---|---|
| `fake_terminal` | `mode`, `as_actor` | Set synthetic terminal handling to run, hold, stop-hold or probe_denied. An explicitly configured actor checks the synthetic account boundary. |
| `fake_terminal_wait`, `fake_terminal_release` | `kind` dispatch or stop | Wait for or release a held command. While dispatch is held the launch is absent and can still appear later. |
| `fake_terminal_assert` | `sessions`, `dispatches`, `account`, `argv`, `conversations`, `resume`, `title` | Count recorded launches and dispatch attempts, including held and failed attempts. Check the account and conversation IDs. Require one launch to satisfy all supplied filters for argv, the saved conversation passed to `--resume`, and the exact terminal title. Argv supports single-item `?` and trailing `*`. |
| `launch_attach_assert` | `command`, `operator`, `account`, `seat`, `launch` | Check that the consent choice invokes the fixture's account switch and binary with `launch-child --attach`, the expected seat and launch, and a hex endpoint fingerprint. |
| `on_launch` | `actor`, `into`, `steps`, optional `nonce` | Wait for dispatch, start the fake provider with the observed wake config, and run the child steps after consent. After a successful enrollment acknowledgement, the consented provider echoes a single-use handle when fresh confirmation is requested. The raw challenge never leaves the bound attach. Bind the launch ID as `<into>` and the conversation ID as `<into>.conv`. The consent vector uses `<into>.socket` and `<into>.terminal` for the private socket and synthetic terminal executable in the exact attach command. |
| `fake_provider` | `channel` | Select consented, declined or consent_pending behavior. |
| `write_cli_state` | `programs`, optional `launch_account` | Select synthetic terminal and provider binaries. With a distinct launch actor, install the non-prompting fixture switch. |
| `hosted_create_check` | `{}` | Run the fixed test and mandatory subcases selected by the vector ID. The vector supplies no executable, RPC, credential or path, and captures only symbolic outcomes. |

## 4e.2b obligations (2026-12-06)

- WP01 meets J1 and the predecessor-writer obligation. D78 widens the public `reservation_view` with the optional `predecessor_launch_id`, written from the joined intent when a hosted resume reserves the seat. New starts and existing reservations without a predecessor keep their original shape.
- WP01–WP03 meet J2. The evidence gate and attach-handle requirement are keyed on hosted seats. WP02 fences real admission and WP03 claims every create, including create-only calls. D79 freezes mint, claim, arm, abandon and redeem, the private first replies and the `re_pair_required` catalogue and first-contact guidance. Replay output omits the handle and proof.
- D80 adds optional `reservation.redeemed` to individual hosted seat status in the CLI and HTTP `seat.status` response so the CLI can skip evidence reporting for an unredeemed starting seat. **2026-12-07 addition (lead ruling 05:18:35Z, live runs r5/r6).** The CLI skips evidence for `starting` or `uncertain` when the hosted reservation explicitly reports `redeemed: false`.
- D81 adds `agent-bus hosted maintain` and keyed operator `seat.renew`. The launcher renews a live binding on its current redeemed, ready or paused hosted launch after a fresh projection confirms the thread exists and is unarchived. A lease that is not renewed lapses to `away` and leaves the seat bound and unchanged until `held_until`, the lease deadline plus the away hold (slice-1 D109). From then, CLI reconciliation treats definitive missing or decoded archived threads as absence on redeemed seats. Inconclusive probes skip renewal and leave release evidence unknown. Exact replay rechecks eligibility without extending the lease. The server does not check the request’s `thread_id` attestation. The reply includes the bound session’s `session.id`. The slice-5 `controller.status` response operation enum and log-line operation enum gain `seat.renew`. `settled_reservation` also covers `seat.renew` receipts.
- D82 exposes the stored `reservation.hosted_create_claim` to the launcher on individual hosted seat status. Session callers, other operators, menu reads and unclaimed reservations omit it. Resume removes it from both copies of the reservation in the `seat.start` reply. O4 measures own-run detection against a 4 s bound and records whole milliseconds locally on stderr.
- WP04 delivers role instructions ahead of acknowledgement (kentonium3/agent-bus#154) and ships `hosted pair`. The live harness uses tagged admission.
- WP06 opens shipped Claude Code admission on Linux and macOS, with Codex still closed. See the [known-limit reconciliation](contract-tests.md#slice-4e2b-known-limit-reconciliation-2026-12-06) for the T3 v0.1.14 live evidence and accepted limits.
  Use a private `CLAUDE_CONFIG_DIR` per seat (live runs r8 + r9). Under the operator's default configuration (live run 2026-12-11, item 5 B), the operator's global Claude memory named another agent-bus install, and the seat used that path for the attach. The exact-path pre-allow did not match it, so the attach prompted and nothing ran unapproved.
  Keep the seat workspace free of project permission rules in `.claude/settings*.json`. Claude Code merges these rules even with a private `CLAUDE_CONFIG_DIR`.
  Before starting T3 for hosted seats, check that `command -v agent-bus` in the agent's login shell (the environment T3 will run with) names the intended install, as in r8 and r9.
  Known limit 7. The Claude pre-allow trusts the seat's PATH: a bare agent-bus runs whatever T3's environment finds first; start T3 with the intended agent-bus first on PATH. The operator's own Claude instructions or memory can also steer the seat to another agent-bus path; that command prompts (2026-12-11, item 5 B). Follow-up: kentonium3/agent-bus#164 (absolute-path pre-allow).
- A4 still needs a live observation that work released in T3 runs cleanly in a thread the bus stopped. FR-008's offline held-queue test is indexed in [the test index](contract-tests.md).

## Seat entry checkpoint

D110 freezes the entry contracts before the product work. The test indexes
name the owning work package. Parked slice-4 cases carry `ci: false`. The
delegated codes retain literal CI assertions. Five vectors stay active and are expected red until their owners land:

- WP04 owns `entry-live-adoption`.
- WP06 owns `cl-launch-seat-workspace`, `entry-repo-unknown`,
  `entry-foreign-directory` and `entry-seated-mismatch`.

The other 26 D110 vectors are held back. A missing case never counts as a pass.

The native fixture action follows the fixed-test driver used for hosted
create. It selects the owning test by vector id, passes the candidate path
in `AGENT_BUS_SEAT_CANDIDATE` and the case table in `AGENT_BUS_SEAT_CASES`.
Each named subtest observes CLI, HTTP, notifications, process evidence or a
persisted file in a scratch fixture. The driver requires a run and pass for
the test, each named case and its package. The slice-1 launch-print vector
reuses the public seated fixture before running the real CLI.

| Package | Allocated non-test Go lines | With allowance |
|---|---:|---:|
| WP01 contracts | 180 | 216 |
| WP02 store | 120 | 144 |
| WP03 repo policy | 150 | 180 |
| WP04 attended start | 620 | 744 |
| WP05 membership and grant | 380 | 456 |
| WP06 provisioning | 640 | 768 |
| WP07 consent | 140 | 168 |
| WP08 autostart | 420 | 504 |
| WP09 alerts and status | 170 | 204 |
| WP10 questions, list and wake | 400 | 480 |
| WP11 restart | 120 | 144 |
| WP12 provider boundary and help | 120 | 144 |

Shared lines count once. WP12 reconciles measured buildgate caps.

## Seat restart checkpoint (D121)

D121 freezes the restart contracts before the product work of mission
seat-restart-01MAGJTN. Its vectors are active and expected red until their
owners land:

- WP06 owns `entry-restart`, through the fixed test `TestSeatRestartUsesMissionB`.
- WP05 owns the case subtests of `entry-mode`.
- WP04 owns slice-1 `attach-resume-launch-first` and
  `attach-reconnect-current-binding`, through the fixed test `TestAttachLaunchFirst`.

`entry-adopt-attended` is parked with `entry-live-adoption`: D122 (agent-bus#338) adds terminal adoption and leaves attended adoption as it is.
The [test index](contract-tests.md#seat-adoption-d122) lists the adoption vectors and the work package that owns each.
The [test index](contract-tests.md#seat-restart-d121) lists the restart cases.
