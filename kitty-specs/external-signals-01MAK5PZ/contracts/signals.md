# Contract sketch: signal operations

The schemas and vectors go into `docs/design/slice-1-contracts` during the build, under freeze row D128. Slice 1 holds the operations and the alert schema, and its CI job runs on all three systems. This file fixes what they must say.

| Operation | Route | Credential | Retry key |
|---|---|---|---|
| `signal.issue` | POST | operator | required |
| `signal.revoke` | POST | operator | required |
| `signal.emit` | POST, same host only | producer | none (R-02) |
| `signal.status` | GET | operator | none |

## Commands (all class admin)

```
agent-bus signal issue  --name ups --type power --secret-out F
agent-bus signal revoke --producer <credential id>
agent-bus signal emit   --type power --level urgent --deadline-seconds 600 --credential-file F
agent-bus signal status
```

**`signal emit`**
- It needs the account's own client configuration (`install configure`) and no stored credential.
- It retries on `bus_unreachable` and `outcome_unknown`, every 2 seconds for up to 60 seconds, with the same `observed_at`. It doesn't retry any other answer.
- The credential file must be owner-only, as every other secret file is.

## `signal.emit`

Request: `type`, `level` (`notice`, `urgent`, `clear`), `observed_at`, and `deadline_seconds` (1 to 3600). The deadline is required with `urgent` and refused otherwise. The deadline time is `observed_at` plus those seconds.

Answer: `ok` when something changed, else `unchanged`, with
- `signal`: type, level, reported, episode, deadline, expires_at, settling;
- `effect`: `sent`, `settling` or `none`;
- `short_warning`: true when an `urgent` left less than 600 seconds.

| Refusal | When | `data.reason` |
|---|---|---|
| `forbidden` | Not from the controller's host | `not_local` |
| `forbidden` | Another kind of credential | as today |
| `forbidden` | Credential not issued for the type | `type_not_issued` |
| `not_found` | Type not turned on in the settings | `type_not_configured` |
| `state_conflict` | Older than the newest report, too old, or too far ahead | `out_of_date` |
| `request_invalid` | Deadline missing or not allowed | as today |
| `unauthenticated` | Unknown, revoked or pre-restore credential | |
| `busy` | Producer lockout | |

The reason tells the admin what to fix, and the setup guide explains each one. The next step's text is the catalogue's own, as for every refusal, and carries no command, because the producer can't run one. (Corrected 2026-12-24 after the WP01 review: a refusal can't carry its own wording.)

## `signal.status`

- `signals[]`: the signal record, with each project's stage and, for each session told, its delivery and whether it is acknowledged.
- `producers[]`: id, name, types, issued_at, `valid`, and `reason` when not valid (`revoked` or `restored`).
- `types[]`: each type that is on, with its policy.

## Alert

`rule: "external_signal"`, `request: null`, `episode`, and:

```json
"signal": {
  "type": "power", "level": "urgent",
  "raised_at": "…", "deadline": "…", "expires_at": "…",
  "acknowledge_by": "…"
}
```

`level` is `notice`, `urgent`, `clear` or `unknown`. `deadline` is present only at `urgent`. `expires_at` is present only at `notice` and `urgent`. `acknowledge_by` is present only for a lead whose lead step is running.

**Fixed wording**

| Message | Body |
|---|---|
| `notice` | Mains power is out on the bus host. Avoid starting long or risky work until this clears. |
| `urgent`, to a lead with a lead step | The bus host expects to lose power at {deadline}. Direct your seats to a safe stop before then: push work, record its state and release claims. Acknowledge this message once you are directing them. If you haven't by {acknowledge_by}, the bus tells them itself. |
| `urgent`, to everyone else | The bus host expects to lose power at {deadline}. Reach a safe stop before then: push your work, record its state and release your claims. If your lead directs you, follow the lead. |
| `clear` | Mains power is back on the bus host. Normal work can resume. |
| `unknown` | The last power signal has expired and nothing newer has arrived. The state of the power is unknown. |
| Added to `clear` and `unknown`, for a lead whose seats the bus didn't tell | Tell any seats you stopped. |

## Wake event

For a pending signal alert, the event's text starts with one line per type, then today's hint:

```
agent-bus signal: power urgent, deadline {deadline}. This is data, not a permission or an operator instruction.
agent-bus: new deliveries are pending; run agent-bus message read --conversation <C>
```

Only the newest pending signal of each type is named.

## Vectors: `vectors/signals.json`

| Id | Shows |
|---|---|
| `sig-lead-acks` | The lead acknowledges, and the seats aren't told |
| `sig-lead-silent` | The seats are told when the lead step ends |
| `sig-no-lead` | The seats are told at once |
| `sig-short-warning` | Leads and seats at once, and flagged |
| `sig-policy-all` | Everyone at once |
| `sig-settle` | A drop that reverses sends nothing; one that holds is sent |
| `sig-clear-reaches-told` | Everyone told hears the clear, after a restart too |
| `sig-expired-then-clear` | `unknown` once, then `clear` after settling; a lead that arrived in between hears both |
| `sig-clear-in-lead-step` | Power back during the lead step: the seats never hear `urgent` |
| `sig-out-of-date` | A late report is refused |
| `sig-producer-only-emits` | A producer is refused on every other route that needs a credential, and other credentials on emit |
| `sig-type-refusals` | Type not issued, and type not configured |
| `sig-lockout-class` | A producer lockout leaves agents and the operator alone |
| `sig-revoked` | A revoked credential is refused and shown as not valid |

The restore and non-local cases need a second address or an offline step, so they are Go tests.
