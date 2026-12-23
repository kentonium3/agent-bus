# Quickstart: checking Directive 6 foundations

Run against a throwaway bus root, never a live one.

1. **Stale scopes.** Join a session, acknowledge the project and one program, then republish both. `message read --conversation <C> --json` lists two `acknowledgement_stale` warnings, project first, each with a `command`.
2. **Follow the commands.** Run the program warning's command unchanged. The reply has `data.acknowledge_command` with `--scope program:<P>`. Run it unchanged. The next read shows only the project warning.
3. **Full role.** Fill the worker role. `enroll advance --conversation <new> --role worker --json` lists `data.full_roles` with the limit, the holders and the command. The operator runs that command. The entries with role `worker` are the holders.
4. **Slot opens.** Have one holder run `session leave`. Run the returned `next_command` for the same conversation. It reaches the acknowledgement step.
5. **Requested role.** Hold the lead role and leave a worker slot open. Run `enroll advance --conversation <new> --role lead`, then its `next_command` three times. It never leaves the role choice. Also fill the lead role after the instructions were shown, then run the shown `--digest` command: no worker join starts.
6. **Wake menu.** Start a listener on each menu state. The notification shows number, label, approver and command for each choice.

Checks: `go test ./...`, `go vet ./...`, `go run ./cmd/hygiene`.
