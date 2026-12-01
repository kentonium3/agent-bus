# Caller routes v1

The route table in plan.md is authoritative for event-to-mode/target/apply
mapping. Every route additionally requires exact enrolled repository and main ref.
Only manual dispatch may forward explicit selections and the optional action
guard. Disabled automatic routes execute no administration job.

Enrollment follows GitHub's case-insensitive string equality, not an exact-case
parser. These expected values apply to otherwise eligible automatic routes:

| Repository variable value | Expected enrollment comparison |
|---|---|
| true, TRUE, True | true |
| false, FALSE, absent, empty string, yes, 1 | false |

These are reviewed expectations from the [official expression semantics](https://docs.github.com/en/actions/reference/workflows-and-actions/expressions), not a claim that a separate local interpreter or hosted run executed each case.

The caller uses GitHub's versioned native workflow syntax rather than a parallel
custom routing API. The existing shared policy remains the version-1 policy
contract and the shared runtime owns validation and writer handoff.
