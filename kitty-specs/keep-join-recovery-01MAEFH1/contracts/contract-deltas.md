# Contract changes

One freeze row, **D117**, in `docs/design/slice-1-contracts/freeze.md`. It amends D111, D114 and D115 and cites the lead's ruling of 2026-12-22 (`m-uy4pkmhxq87i0fevmuvq4o0n41`).

| Document | Change |
|---|---|
| `surfaces.md`, join flow | When a join is over, and which replies say so. A later reply can remove an older join's unfinished acknowledgement. A successful `session cancel` removes the join's records and entries on this machine. A refused one names `enroll advance`. |
| `surfaces.md`, enrolment steps 2 to 4 | Replay the unfinished acknowledgements of the join that this client acknowledged last, newest first. `choice_required` and `state_conflict` keep the record, and the run goes on. If a poll names another open join, check that it is ours and follow it. A live session removes every record left from a first join. |
| `surfaces.md`, prospective secrets | A verified newer join removes the replaced join's entry in every command. The note that only attach does it goes (#291). |
| `surfaces.md`, attempts and discard | A replay whose refusal names its own join as over removes the record and names no attempt. The discard rule below. |
| `schemas/common.schema.json` | `refusal_data.reason` gains `unfinished_join`. |
| `state-machines.md` | The attempt rows for a refused replay and for discard. |
| `contract-standard.md` | One sentence in the replay rules, with a link to D117. |
| `docs/operator/` | A new page: a bus that is gone for good or was reset, and the file to delete by hand. |
| `--discard` help | The text for `governance acknowledge` says when it is refused and what to run. |

## The discard refusal

`governance acknowledge --attempt A --discard`, for an unfinished acknowledgement of a first join whose session isn't saved. Exit 2, nothing sent, nothing changed:

```json
{
  "code": "state_conflict",
  "data": {
    "reason": "unfinished_join",
    "choices": [
      {"number": 1, "label": "Recover the session or continue the join", "command": "agent-bus enroll advance --conversation C", "approver": "agent"},
      {"number": 2, "label": "Give up the join", "command": "agent-bus session cancel --intent J", "approver": "agent"}
    ]
  },
  "attempt": "A",
  "next_step": {"command": "agent-bus enroll advance --conversation C"}
}
```

No HTTP route, server reply or stored format changes.
