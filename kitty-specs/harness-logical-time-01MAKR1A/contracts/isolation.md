# Contract: nothing in the release program

**Hard requirement of the project lead.** The brief for the review after the merge must name both hooks.

| Item | Where | In the release build |
|---|---|---|
| Hook 1: delayed flush | A tagged file in `internal/storage` | Absent |
| Hook 2: first clean-up pass finished | A pair of files in `internal/status`: tagged with a callback, untagged with an empty type and an empty method | An empty call that the compiler removes |
| Handler wrapper and passing the hooks on | A pair of files in `internal/api` | Returns the handler unchanged. `api.Config` has nothing that could be set |
| Route, token, process clock, markers | `internal/contracttest/clockwire/candidate.go`, tagged | The package is not linked |

## Checks

One list of items drives all checks, so an item cannot be tested in one build only.

1. **Files:** without tags, none of the tagged files is selected and `clockwire` is no dependency of `cmd/agent-bus`. With `contractclock`, all are selected. The same for `hostedintegration` alone.
2. **Program:** a release build contains neither the route's path, the names `catchup`, `catchup-token` and `retained` in their unique marker spelling, nor a symbol of the hooks. **The same search must find every one of them in the tagged build.** To make them searchable, marker names get a unique prefix.
3. **Behaviour:** the release program, started with the clock variable set, answers the route like any unknown path and writes no marker.
4. **Callers:** a test lists the only files that may name hook 1, like `TestSyncHookCallers`.
5. **Red once:** remove the build tag from each tagged file in a scratch copy. A check must fail each time. The output is filed with the mission.
