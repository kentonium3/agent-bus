# Upgrading a bus

This page is for the bus administrator. It covers updates that change the **store format**, the layout of the bus's database. The current format is 9. [Install, update and rollback](../deployment.md#install-update-and-rollback) describes an ordinary update.

A server refuses a store of another format with `migration_required`. So a release with a new format needs a migration, and an older release cannot open the store afterwards.

## Before you start

- Take a snapshot: `agent-bus controller snapshot`, with the controller running. The migration takes one too, but a rollback does not check the older program against the store first ([issue 82](../../../../issues/82)). A migration can also take its snapshot of a damaged store and only then refuse it, so that snapshot does not prove that the store is sound.
- Choose how to migrate, because it decides how you can [go back](#going-back): `agent-bus install apply` with `--root <bus root>` migrates the store itself and can be rolled back for a short time. Migrating by hand, as in the steps below, cannot.
- A store older than format 7 also gets its settings moved into the settings file: see [upgrade an older store](admin-settings.md#upgrade-an-older-store).

## To store format 9

This applies when your store has format 8 or older. Format 9 added agent names and the limit on a project's number of agents. It also changed what `agent-bus attach` and the join form accept. Update in this order:

1. **Every agent machine first.** Install the new release on each one and restart every `agent-bus attach`, which means restarting each provider session that runs one.
2. **Stop the controller**: `agent-bus controller stop --root <bus root>`.
3. **Install the new binary** on the controller host.
4. **Migrate the store offline**, with the new binary: `agent-bus controller migrate --root <bus root> --plan` lists the steps and changes nothing, and the same command without `--plan` migrates. Both are refused while the server runs. The migration takes a snapshot first. It adds two families, the seat numbers and the index of join seats, and rewrites no existing record. It seeds each project and role's number from the seat ids that already end in that pair and a number, so a number an operator already used is not given again. Running it again answers `unchanged`.
5. **Start the controller**: `agent-bus controller start --root <bus root>`. Names, the seat maximum and `agent-bus project limits` work from this start.

`agent-bus install apply` with `--root <bus root>` runs the same migration as part of its own steps, in place of steps 2 to 4, and it stops and starts a controller that runs as the bus service. Agent machines still go first.

What happens out of order:

| Mistake | What the operator sees |
|---|---|
| An old `attach` against the new controller | It ends the binding of a session that joined under a name with `state_conflict`, because it does not know a seat with no launch. Update that client and restart the session. |
| An old join form against the new controller | A pair that is not accepting for "project full" or "name too long" is listed with an empty reason. The old CLI still accepts both reasons. |
| The new binary against a format-8 store | The server refuses to start with `migration_required`. Run the migrate command of step 4. |
| A new client against the old controller | Nothing: it works as before. |

**Settings need a restart.** A `seat_maximum` edit takes effect only after `agent-bus controller settings check --root <bus root>` and `agent-bus controller start --root <bus root> --restart`, like every bus setting. Nothing reloads live ([the seat maximum](../design/admin-settings.md#activation-when-a-change-takes-effect)).

**Known limits.**

- After `agent-bus controller restore`, numbers given after the snapshot was taken can be given again.
- A session that joined before the upgrade has no name, and a rejoin does not give it one. Only a join that creates a new session names its agent.
- In a store from before the bus recorded stalls on the work itself, work that was already stalled shows no `stall` in `agent-bus work read` until its next begin, progress or return. An alert about work not begun that had not been sent yet stays unsent until the worker begins or defers the work, leaves and comes back, or the work closes.

## Going back

**After `agent-bus install apply --root <bus root>` migrated the store**, `agent-bus install rollback` returns to the previous release and the store as it was. It needs a previous release recorded by the installer, and it works only while nothing has been written since the migration. After any write, such as one message, it is refused with `rollback_unverified`.

**After you ran `agent-bus controller migrate` yourself**, also as the separate step of a machine update, `install rollback` cannot put the store back. The installer has no record of that migration.

In that case, or once something has been written, the only way back is to restore the migration's snapshot with the older program. That is a reset: everything that happened since is lost, every session is retired, every credential is revoked, and every agent must join again. So check the new release before agents use it, and after that prefer to fix forward.
