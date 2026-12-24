# harnessdiff

Compares recordings of the contract harness, to prove that a faster harness checks no less. It takes two runs of the unchanged harness and one candidate, and judges every single observation. **When in doubt it fails.**

```
go run ./internal/buildgate/vectorgate --record DIR ...        # once for each run, see its README
go run ./internal/buildgate/harnessdiff --reference A1 --reference A2 --candidate B --expect expect-batch.json --noise noise.json
```

| Exit | Meaning |
|---|---|
| 0 | Everything is equal. A vector that used no new path may have undecidable observations; the report lists them |
| 1 | Something is different, undecidable in a vector with a batch, missing or incomplete, or a noise rule is not proven |
| 2 | Wrong use, or a faulty `--expect` or `--noise` file |

Recordings never leave the machine. Only the report may be uploaded: it replaces every word that could be a credential by a short hash.

## What it checks

1. **Inventory:** the same vectors as in `--expect`, complete files, and the same steps, controller starts, store dumps, jumps and waits. If one is missing, the lines that all runs have are still compared, to show where it began.
2. **Paths:** the references only replay. A vector on the batch list has at least one batch, and batches every jump of 1,000 beats or more; the report prints why one did not. Any other vector has no batch. The reason for a short replay is not compared.
3. **Every value**, in order, with the order of JSON members:

| Class | Meaning |
|---|---|
| equal | The same in all three runs |
| measured | Real time by nature, covered by a rule. Not compared, only its form is checked |
| noise | The two references differ, and a rule covers it |
| undecidable | The two references differ, and no rule covers it. Proves nothing |
| different | Anything else. Also a wait that asks for another time or sleeps less than half as long as in the shorter reference, and a candidate value of another type than both references |

**Order of alerts:** two subjects of one commit can exchange the numbers of their alerts if these agree in rule, role of the recipient and own time. The class follows from the rule. The tool finds the time in the records: `raised_at` of the alert, `since` of an away note, `entered_at` and `due_at` of a commitment. If it finds none, there is no tie. It exchanges the numbers in messages, message IDs, inbox, deliveries and answers, and then compares every record. An answer that lists such alerts in another order still fails.

**Weak evidence:** a vector without a controller and a store is listed and not called equal. Its recording shows almost nothing.

## `--expect`

Written by a person, never taken from a recording.

```json
{"schema_version": 1, "batch": ["commitment-away"],
 "systems": {"linux": {"vectors": ["commitment-away", "lx-gone"], "excluded": []}}}
```

A batch vector must be listed for the system, as a vector or as excluded.

## `--noise`

```json
{"schema_version": 1, "rules": [
  {"fields": ["store_at_end/store/records/identity/credentials/*/value/json/created_at"],
   "when": {"last_change/name": "controller.configure"},
   "form": "setup time", "reason": "The setup runs before the simulated clock.", "vector": "commitment-away"}]}
```

- **`fields`:** kind of line and path. A star stands for one inner part, such as an index. Store records are grouped by family.
- **`when`:** members that the store record must have in all three runs.
- **`form`:** how all three values must look.

| Form | Values | Class |
|---|---|---|
| `milliseconds` | A number | measured |
| `milliseconds or absent` | The same, or nothing. Only in a log line, because the log leaves out a zero | measured |
| `http date` | Time of an HTTP header | measured |
| `setup time` | A time below 10 seconds | measured |
| `sha256` | A hash | noise |
| `repeat` | The same three values were excused elsewhere in this vector | noise |

- **`vector`:** shows the noise. At least one system must run it. If it is not in this comparison, the rule excuses nothing and need not match.
- Every field of a rule must cover a difference between the references at least once. A field that matches nothing, or only the candidate, fails the run.
- In a vector that batches, no rule excuses a log line, a counter or an answer. Exceptions: `duration_ms` in the log, the `Date` header, and a `sha256` in an answer that is no status answer, because a hash of random IDs is never the same twice.
- A rule hides every value of its form at its place. Keep the place narrow, and say in the reason why the value cannot be the same twice.

## Reference runs

[reference/reference.md](reference/reference.md) has the verdict on today's harness, the commands to repeat it and the fault check. `expect-batch.json` and `noise.json` in that directory are the files for `--expect` and `--noise`.
