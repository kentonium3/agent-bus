# Quickstart: Slice 5 status and operations

Operator-facing steps for the slice-5 surfaces. Commands use placeholders only (`R` = bus root,
`<name>` = snapshot basename). No secret is ever printed; the restore writes the new operator secret only to
`R/operator.bearer` (owner-only).

## Read the bus's health

```sh
agent-bus controller status --root R --json          # operator bearer; validates against cli.controller.status.response
agent-bus controller status --root R --family messaging/messages --limit 100 --after <id>   # metadata page
```

The status page is `GET /` on the server's listen address with the operator bearer; it renders the same
result as plain HTML (401 opaque for an invalid bearer, 403 `forbidden` for another kind).

## Snapshot, compact

```sh
agent-bus controller snapshot --root R               # server running; generation unchanged; prints the manifest
# with the server stopped:
agent-bus controller compact --root R                # strictly smaller file, equal content digest, a backup kept
```

## Plan and audit a migration

```sh
agent-bus controller migrate --root R --plan         # pending steps, changes nothing (`unchanged` when none)
agent-bus controller migrate --root R                # applies pending steps; reports generations per step
agent-bus controller migrate --root R --journal      # the storage/migrations rows, without the snapshot path
```

## Post-restore runbook (FR-014)

A restore is an identity epoch reset: every bearer and registration key is invalidated, every session is
retired, all open work is stalled (alerts kept for the next lead), and a fresh operator credential is minted.

1. Stop the server.
2. `agent-bus controller restore --root R --snapshot <name>`: the refusal `confirmation_required` returns the
   `expected_digest`; re-run with `--confirm <digest>`. Any refusal leaves `store.db` unchanged. If the command
   is interrupted, re-run the same restore; it completes (if `store.db` was already replaced, it asks for
   a new `--confirm` digest).
3. Start the server (`agent-bus controller run --root R`).
4. Re-provision the operator: `agent-bus install configure` with the new `R/operator.bearer`.
5. Issue registration keys; each agent registers and joins again (pre-restore bearers answer
   `unauthenticated`).
6. The lead reads its alerts and, per stalled delivery, reconciles, cancels or re-assigns it. Nothing is
   offered again by itself.
7. Each agent discards its pre-restore attempts (`--discard`); a replayed one creates no work.

Accepted loss (charter item 15): everything written after the snapshot, all live membership and mail
addressed to pre-restore sessions. Never lost: a revocation (every credential is revoked anyway) and open work
(it survives as stalled).

## Live check (WP19)

`sh scripts/live-check.sh --bin <fresh build> --root <new, previously nonexistent root> --hat <program hat>
--port <port> --guard <live root> --guard-port <live port>`; the dry run adds `--dry-run`. Steps: migrate
`--plan` (server stopped) is `unchanged`; start; status validates with no path and fresh heartbeats; snapshot
with the generation unchanged; stop; compact; restore and follow the runbook through issuing one key with the
new operator bearer; every stderr log line validates with no secret marker.
