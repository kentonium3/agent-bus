# Quickstart: verify guard-bypasses-01MAFF8S

From the mission's checkout, after each WP and before the PR:

```bash
export GOCACHE=/tmp/claude-1000/s/114089230074/scratchpad/gocache
go vet ./...
go test -count=1 ./...
go test -count=1 -run 'TestEnrollKeepsTheRequestedRole|TestEnrollExplainsAnUnavailableRole' ./internal/api/
go test -count=1 -run 'TestEnrollRequestFileName|TestFirstJoinChecksTheNamedScopeUnderTheStoreLock|TestRequestIsClearedOnlyForItsSession' ./internal/cli/
go run ./cmd/hygiene && go run ./cmd/hygiene --range "origin/main..HEAD"
for s in 1 4 4a 5 6; do go run ./cmd/contract-test validate docs/design/slice-$s-contracts; done
```

Gate results for a review, acceptance or the PR come only from the CI-faithful recipe at `/home/kgale/agent-bus-go/ci-faithful/` (`cigates.sh`). Run it on a `git archive` export of the commit at `nice -n 19`, after rereading `.github/workflows/ci.yml` for the pins. The bar is zero product failures in every slice. A failure is attributed by running the same recipe on the merge-base with `origin/main`.

Each FR's red output (before the fix) and green output (after) are saved to the scratchpad as `gb-<FR>-red.txt` and `gb-<FR>-green.txt`.
