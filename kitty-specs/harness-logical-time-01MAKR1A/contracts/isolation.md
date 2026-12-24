# Contract: nothing in the release program

**Hard requirement of the project lead.** The brief for the review after the merge must name both hooks.

| Item | Where | In the release build |
|---|---|---|
| Hook 1: delayed flush *(first delivery)* | A tagged file in `internal/storage` | Absent |
| Hook 2: first clean-up pass finished *(second delivery)* | A pair of files in `internal/status`: tagged with a callback, untagged with an empty type and an empty method | An empty call that the compiler removes |
| Handler wrapper and passing the hooks on | A pair of files in `internal/api` | Returns the handler unchanged. `api.Config` has nothing that could be set |
| Route, token, process clock, markers | `internal/contracttest/clockwire/candidate.go`, tagged | The package is not linked |

## Checks

One list of items drives all checks, so an item cannot be tested in one build only.

1. **Files:** without tags, none of the tagged files is selected and `clockwire` is no dependency of `cmd/agent-bus`. With `contractclock`, all are selected. `hostedintegration` alone selects the same files as no tag.
2. **Program:** a release build contains neither the route's path, the names `catchup`, `catchup-token` and `retained` in their unique marker spelling, nor a symbol of the hooks. **The same search must find every one of them in the tagged build.** To make them searchable, marker names get a unique prefix.
3. **Behaviour:** the tagged program accepts a request with a valid token and writes its markers. The release program and one built only with `hostedintegration` get exactly the same setup, **with the valid token**, and answer like any unknown path. An invalid token would prove nothing.
4. **Callers:** a test lists the only files that may name hook 1, like `TestSyncHookCallers`.
5. **Red once:** for each item, a scratch copy that **builds** and leaks it, for example by swapping the tags of a pair. The named check must fail, not the compiler. The output is filed with the mission.

The direction of imports stays: `clockwire` imports `api`, never the reverse. The tagged tests of `internal/storage`, and in the second delivery `internal/status`, are added to the CI step that today runs only `api` and `clockwire`.
