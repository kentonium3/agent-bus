# Quickstart: agent names and seat limits (scratch bus only)

Run on an isolated scratch root and port, never the live bus. Test values start with `example-`.

1. Build the branch binary. On a fresh root, write the scratch admin settings with `projects.example-proj.role_limits.worker: 4` (the built-in limit is 1; settings are read only at start), run `controller settings check`, then start the scratch controller (format 9).
2. Publish project `example-proj` with roles `lead` and `worker`.
3. Join two fresh conversations as worker on machine `example-m`. Expect `session.seat` = `example-m-example-proj-worker-1`, then `-2`.
3a. `enroll advance` prints `Agent name: example-m-example-proj-worker-1`.
4. Let conversation 1 lapse and come back with `session join --conversation <C1>`. Expect the same name, `-1`.
5. `session leave` conversation 2. Its seat is now `retired`. Join a third conversation; expect `-3` (2 is never reused).
6. Set `projects.example-proj.seat_maximum: 2` in the scratch admin settings. Run `controller settings check`, then `controller start --restart`.
7. Open the join form in a new conversation. Expect `example-proj` listed as not accepting, "project full". By command (`enroll advance --conversation <C4> --project example-proj --role worker`): the menu lists the pair under `full_roles` with "Project example-proj is full (2 of 2)". Acknowledging a pair that filled in the meantime gives `choice_required` with `reason: project_full`, `limit 2`.
8. `agent-bus project limits` with the operator credential shows `seat_maximum 2 (projects)` and the role limits. With a session credential it is refused `forbidden`, capability operator.
9. Upgrade path: on a format-8 scratch root, stop, run `controller migrate --root <root>` with the new binary, and run it again (`unchanged`). Counters are seeded from the existing `<m>-<p>-<r>-<n>` seat ids.
