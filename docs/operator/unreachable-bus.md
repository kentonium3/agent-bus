# An unfinished acknowledgement when the bus is gone

When an agent acknowledges the instructions of a first join and the reply is
lost, the client keeps the attempt record and a copy of the join's credential.
Together they are the only way back to the session that the bus may have
created. Since agent-bus#273 (freeze row D117) the client keeps them until the
session is saved or the bus says that the join is over.

## Symptom

`agent-bus governance acknowledge --attempt <A> --discard` is refused with
`state_conflict` and the reason `unfinished_join`. Both commands that it names
keep failing:

- `agent-bus enroll advance --conversation <C>`
- `agent-bus session cancel --intent <J>`

`<A>` is the attempt reference that was given to `--attempt`. With `--json`,
the refusal also shows it in `attempt`.

## Cause

The bus that the join was sent to is gone for good, or was reset and no
longer knows the join. Only a reply from that bus can save the session or end
the join, so the record stays, and the discard stays refused.

## Remedy

**Warning.** If the bus still exists, this gives up the session that it
created for the join. Never do this because a command failed once. A bus that
is stopped, restarting or unreachable for a while comes back: run
`agent-bus enroll advance --conversation <C>` again then.

If the bus was reset and this machine has registered with it again, try
`agent-bus governance acknowledge --attempt <A> --discard` first. The new
registration removed the credential copy, so the discard isn't refused any
more, and no file needs to be deleted by hand.

Otherwise:

1. Stop every `agent-bus` command for that conversation on this machine, and
   the agent session that runs them. A file that is deleted by hand isn't
   protected by the client's attempt lock.
2. Delete the one attempt file `attempts/<A>.json` in the client's state
   folder. Delete nothing else there.

| System | State folder |
|---|---|
| Linux, macOS | `$XDG_STATE_HOME/agent-bus` if `XDG_STATE_HOME` is set, otherwise `~/.local/state/agent-bus` |
| Windows | `%XDG_STATE_HOME%\agent-bus` if `XDG_STATE_HOME` is set, otherwise `.local\state\agent-bus` in the folder that `HOME` names, or in `%USERPROFILE%` if `HOME` isn't set |

The credential copy isn't in that file. It is in the client's credential
store, which you don't edit. The client removes the copy when it next cleans
up the store and finds the record gone: with its next `agent-bus session
join`, or with a later command. Not every command cleans up.

## Scope

- This is for the operator of the machine. An agent doesn't delete client
  files.
- It applies only to the attempt that the refusal names. Every other attempt
  is given up with `--attempt <A> --discard`.
- The client can't tell a bus that is gone for good from one that is
  unreachable now. That is why it never removes this record on its own.
