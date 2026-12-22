# Quickstart: check the change

Run from the repository root, at low priority on a shared machine.

```sh
export GOMAXPROCS=8
nice -n 19 go test ./internal/membership ./internal/wake
nice -n 19 go test ./internal/api -run 'Cancelled|Seat|Launch|Hosted|Join|Attach'
nice -n 19 go test ./internal/contracttest/gates ./internal/buildgate
```

What to look for:

1. After a lost launch reply and a cancel, there is one refusal that names the cancelled join, and then one join with a new credential.
2. A join that is already open with a cancelled credential can still be finished.
3. Attach does this by itself, once, for a launch and for an ordinary join.
4. The new tests for FR-001, FR-002 and FR-005 to FR-008 fail without the product change.
