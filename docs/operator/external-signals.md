# External signals: a power warning from the bus host

This guide is for the admin of a bus. It sets up one thing: a service on the
bus host tells the bus that the power is failing, and the bus tells the
agents in time to stop safely.

The service is called the **hook** here. It is usually a script that your UPS
software runs when the power state changes. The only signal type is `power`.

## 1. What it does

The hook reports a **level**. The bus sends a fixed message to the agents
that should hear it, and their wake event names the signal before they read
their inbox.

| Level | Who sets it | What it means |
|---|---|---|
| `notice` | the hook | Mains power is out. There is no deadline yet. |
| `urgent` | the hook | The host expects to lose power at a stated time, the deadline. |
| `clear` | the hook | Mains power is back. |
| `unknown` | the bus | The last report expired and nothing newer arrived. |

A `notice` expires 4 hours after its newest report. An `urgent` expires 15
minutes after its deadline. Agents who were told are then sent `unknown`.

What the bus will not do:

- It doesn't stop, pause, reassign or cancel any work. It doesn't release a
  claim or change a lease or a timer. The only effect is messages.
- It doesn't shut anything down, and it doesn't watch the power itself. It
  knows only what the hook reports.
- It doesn't pass on any text from the hook. The wording is fixed.
- It doesn't treat a signal as a permission or an operator instruction, and
  the agents are told not to either.
- It doesn't check that a lead who acknowledged a warning then acted on it.

## 2. Turn `power` on

A type is off until the settings file names it. Add this member to the file:

```json
"signal_delivery": {
  "power": {}
}
```

Then check the file and restart the controller:

```sh
agent-bus controller settings check --root <R>
agent-bus controller start --root <R> --restart
```

`<R>` is the controller's root folder. The
[settings guide](admin-settings.md#signal-delivery) has the full reference
for this group and for [applying a change](admin-settings.md#apply-a-change).

The empty entry uses the defaults: a `notice` goes to leads, and an `urgent`
goes to leads first and then to seats. You can choose another policy for each
level. This is what each one does, with and without a live lead in a project:

| Policy | The project has a live lead | The project has no live lead |
|---|---|---|
| `leads` | The lead is told. The lead decides what to tell the seats. | Nobody hears until a lead arrives. |
| `leads_then_seats` | The lead is told first and has the lead step, 2 minutes by default, to acknowledge. If the lead hasn't by then, the bus tells the seats. | The seats are told at once. |
| `all` | Every session is told at once. | Every session is told at once. |

- `leads_then_seats` is for `urgent` only.
- The bus always leaves the seats 5 minutes. It shortens the lead step when
  the deadline is close. With 5 minutes or less to the deadline, it tells
  everyone at once.
- A lead acknowledges to say "I am directing my seats". After that the bus
  doesn't tell that project's seats. The lead does.
- `clear` has no policy. Everyone who was told hears that it is over.

## 3. Issue a credential and install it

The hook proves who it is with a **producer credential**. It can report
`power` levels and do nothing else. It has no expiry.

Run the hook under its own account, not the admin's and not an agent's. Below
that account is `<hook-user>`.

1. As the admin, issue the credential:

   ```sh
   agent-bus signal issue --name ups --type power --secret-out <F>
   ```

   The secret is written to the file `<F>`. The bus keeps only its hash, so
   the file is the only copy. The name is a label for you.

2. Give the secret file to the hook's account. It must be owned by that
   account, with access for the owner only. The command refuses any other
   file.

   On Linux and macOS, run both commands as root. After the first one the
   file is no longer yours, so only root or the new owner can run the second.

   ```sh
   chown <hook-user> <F>
   chmod 600 <F>
   ```

   On Windows, make `<hook-user>` the owner and remove every other
   account's access, as for the bus's other secret files. The settings guide
   describes the two `icacls` commands under
   [Failures](admin-settings.md#failures).

3. Put the bus's CA file where `<hook-user>` can read it. This is the trust
   root that every client of this bus uses. It isn't a secret.

4. As `<hook-user>`, write the client configuration:

   ```sh
   agent-bus install configure --origin https://bus.example.test:8443 \
     --hat <hat> --machine <machine> --trust-root-file <CA>
   ```

   The account needs nothing else. It holds no operator credential and no
   agent credential.

The hook must run on the controller's own host. The bus refuses a report from
any other machine, even with a valid credential.

## 4. What the hook must do

The hook runs one command for each change, as `<hook-user>`:

```sh
agent-bus signal emit --type power --level notice --credential-file <F>
agent-bus signal emit --type power --level urgent --deadline-seconds 600 --credential-file <F>
agent-bus signal emit --type power --level clear --credential-file <F>
```

| When | Report |
|---|---|
| Mains power goes out | `notice` |
| The host will shut down in about 600 seconds | `urgent` with `--deadline-seconds 600` |
| Mains power comes back | `clear` |
| The host has booted | the current level, once: normally `clear` |

**Report `urgent` about 600 seconds before the shutdown.** The deadline is
the number of seconds until the host loses power, from 1 to 3600. Agents need
the time: 2 minutes for the leads, then at least 5 minutes for the seats to
push work and release claims. A shorter warning is still delivered, and the
answer marks it `short_warning`, but some work will not be saved.

**The shutdown event of the UPS software is too late.** It fires when the
host is already going down, and the agents have seconds. Use an earlier
event instead: a battery level, a remaining runtime or a timer that leaves
at least 10 minutes. Set the UPS software to keep the host up for that long
after the event.

**Report once at boot.** If the host went down during a warning, the report
at boot is what ends it. Without it the agents hear `unknown` when the
warning expires.

Three more things to know:

- A lower level waits 2 minutes before the bus sends it. Power that flickers
  doesn't produce a run of messages, and a `clear` reaches the agents 2
  minutes after the hook reports it.
- If the bus can't be reached, the command retries every 2 seconds for up to
  60 seconds.
- Repeating the current level is harmless. The bus messages nobody.

## 5. Test it

First check that mains power is on and that no warning is open. Then run
this once by hand, as `<hook-user>`, on the controller's host:

```sh
agent-bus signal emit --type power --level clear --credential-file <F>
```

When no warning is open, the answer is `unchanged` and nobody is messaged. It
proves the account, the credential, the CA file and the route.

**Never schedule a fixed `clear`.** If it runs during a real outage, the bus
tells everyone that mains power is back. A hook that reports only changes
never corrects that.

A scheduled check is still worth having, because a broken hook is silent
until the power fails. Build it the way the report at boot works:

1. Ask the UPS for the real state.
2. Report that level: `clear` on mains power, `notice` on battery, `urgent`
   when the shutdown is close.
3. Alert yourself when the command fails.

An `urgent` needs the seconds that are left now, not the 600 of the first
report. Work them out from the UPS each time and pass them as
`--deadline-seconds`.

Repeating the level that is already current is harmless. The bus answers
`unchanged`, or records a later expiry, and messages nobody. An `urgent` is
sent again only when its deadline has moved at least 60 seconds earlier.

Then, as the admin, read the status:

```sh
agent-bus signal status
```

It shows each type that is on with its policy, each credential and whether it
is valid, and each signal with who was told and who acknowledged.

Only a real `notice` or `urgent` shows that agents are told. They will act on
it, so try that on a test bus, or agree on a time with the people who use this
one. Follow it with a `clear`.

If a report is refused, the reason says what to fix:

| Answer | Reason | What to fix |
|---|---|---|
| `forbidden` | `not_local` | The report didn't come from the controller's host. Run the hook there. |
| `forbidden` | `type_not_issued` | The credential wasn't issued for this type. Issue one with `--type power`. |
| `not_found` | `type_not_configured` | The type isn't on. Do step 2, and restart the controller. |
| `state_conflict` | `out_of_date` | The report is older than one the bus already has, more than 120 seconds old, or more than 60 seconds ahead. Check the clock of the host. A late copy of an old report is refused this way too, and that is correct. |
| `unauthenticated` | none | The bus doesn't accept the credential. It was revoked, the store was restored after it was issued, or the file holds something else. Issue a new one (step 6). |
| `busy` | none | Too many wrong credentials came from this host, and the bus has stopped listening to producers for up to 15 minutes. Fix the credential and wait. Agents and the admin aren't affected. |

## 6. Replace a credential

1. Issue a new credential and install it (step 3). Two valid credentials may
   have the same name.
2. Run the test (step 5).
3. Find the old credential's id in `agent-bus signal status`, and revoke it:

   ```sh
   agent-bus signal revoke --producer <credential id>
   ```

From then on the old secret is refused as `unauthenticated`, and the status
shows it as not valid with the reason `revoked`.

**Reissue after every restore.** Restoring the store from a snapshot ends
every producer credential, including one issued before the snapshot was
taken. The status shows the reason `restored`, and the hook is answered
`unauthenticated`. Nothing else tells you: the hook fails quietly until the
power does. So make this the last step of every restore: issue, install,
test.

## 7. Limits

- A lead that acknowledges and then does nothing isn't caught. Its seats
  aren't told by the bus.
- A worker that joins a project during a warning isn't told of it.
- An agent in the middle of a long tool call sees the wake event only when it
  next takes input. An agent with no wake channel sees the message at its
  next read. Early warning is the only remedy.
- **A TCP passthrough on the controller's host makes every caller look
  local.** The bus compares the caller's address with its own. Behind a
  forwarder or proxy on the same host, every connection arrives from that
  host, so the same-host rule stops nobody. The credential is then the only
  control. Keep the secret file safe, or don't put a passthrough in front of
  the bus.
- Producer credentials must be reissued after a restore (step 6).
- An acknowledgement that lands just after the lead step ends, by at most a
  quarter of a second, can still count.
- On a Windows host with several addresses, the same-host rule is untested
  on unusual address settings.
- On macOS, the bus doesn't check extended access lists on any secret file,
  the producer's included. Set them yourself if you use them.
