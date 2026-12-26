# Contract: join outcome codes

These are added to `internal/contract/codes.go` and the catalogue. Each has a fixed message and next step (P6), and none names an admin setting (P18).

| Code | When | Next step |
| --- | --- | --- |
| `join_form_unavailable` | The client declared no form capability. | This client cannot show a form. Run it in an interactive session, or the operator runs `agent-bus enroll advance --conversation C --project P --role R`. |
| `join_cancelled` | The client answered cancel, or the call was cancelled before the accept was committed. | Nothing joined. Invoke agent-bus again to choose. If no form appeared, this session cannot show one: the same as `join_form_unavailable`. |
| `join_declined` | The client answered decline. | Nothing joined. If no form appeared, this session cannot show one: the same as above. |
| `join_not_accepting` | No pair is accepting. | No project is accepting more agents. The fixed message says so, and `data.pairs` holds every pair and its reason; the skill relays every row. |
| `join_choice_invalid` | The answer is not one of the listed consts. | Invoke agent-bus again. |
| `join_choice_stale` | The accepted pair filled, or another scope's join conflicts. | Nothing joined. Invoke agent-bus again for a fresh list. |
| `join_choice_conflict` | Another scope's pending join conflicts and persists. | Operator work: the existing cancel command for that join, which the operator runs, then invoke agent-bus again. |
| `join_form_busy` | A form is already open in this server. | Answer or close the open form first. |
| `join_already_joined` | The conversation already has a session. | `agent-bus session status --conversation C`. |
| `join_acknowledge_unexpected` | `join_acknowledge` was called with no accepted join, or with a digest that was not presented. | Invoke agent-bus to join first. |

An accepted join whose reply is lost is reported with the existing `outcome_unknown` and recovery, never as nothing joined. The operator-work boundaries (`approval`, `workspace`) are returned with the existing enrol data and their operator commands.
