# Quickstart · Program messaging verification

Toolchain: Go 1.27.4 (`GOTOOLCHAIN=local GOPROXY=off GOWORK=off`). Never touch the Python bus, a live Go root, `~/.codex`, or any bearer or state file outside the isolated root below. Never print the environment.

## Offline, every WP

1. `gofmt -l ./internal ./cmd` prints nothing.
2. Run the targeted tests for the WP:
   - `go test ./internal/messaging ./internal/governance ./internal/membership ./internal/wake ./internal/storage ./internal/cli`
   - `go test ./internal/contracttest/...` (vector schema validation, frozen IDs, freeze-row pins)
   - if a `freeze.md` row changed: `go test ./internal/contracttest/gates -run TestFreezeRows$ -update-freeze-rows`, then commit the pin
   - `go test ./internal/buildgate` (caps rise only by measured delta, with the reason, in the same commit)
3. Once before calling the WP verified: the untagged `go test ./...`.

## Real-binary vectors

Build both binaries from their own checkouts, as in `internal/buildgate/vectorgate/README.md`:

```sh
go build -tags contractclock -o $PMBIN/agent-bus ./cmd/agent-bus          # candidate
# format-2 pin: build FORMAT2_PIN (.github/workflows/ci.yml) from its own checkout -> $PMBIN/agent-bus-format2
go run ./internal/buildgate/vectorgate --bin $PMBIN/agent-bus --secondary-bin $PMBIN/agent-bus-format2 \
  --select all-ci --require-zero-gaps docs/design/slice-1-contracts      # msg-program-*, st-program-widened-reopen
go run ./internal/buildgate/vectorgate --bin $PMBIN/agent-bus --secondary-bin $PMBIN/agent-bus-format2 \
  --select all-ci --require-zero-gaps docs/design/slice-4a-contracts     # wake-program-event
go run ./internal/buildgate/vectorgate --bin $PMBIN/agent-bus --secondary-bin $PMBIN/agent-bus-format2 \
  --select all-ci --require-zero-gaps docs/design/slice-5-contracts      # D86 enums
```

`$PMBIN` is a 0700 directory under `~/agent-notes/agent-bus-go-p5/` (durable files stay out of /tmp). Each vector runs on its own temporary root and port. `msg-program-three-projects` is the SC-001 owning check.

## Reviewer walk-through on an isolated root (SC-001 demonstration)

This uses Kent's standing go for the Go bus on isolated roots, hats and ports on this machine. Pick an unused port and a fresh hat. The root must not exist.

1. Run steps 01-07 of `scripts/live-check.sh --dry-run --bin <candidate> --root <newroot> --hat pm-check --port <port>`, using the exact commands that dry run prints. Then repeat steps 04-09 for three projects `pa`, `pb` and `pc`, each with a `lead`, and with a `worker` in `pa`. Each actor uses its own `XDG_CONFIG_HOME` and `XDG_STATE_HOME` under `<root>/work/<actor>`, as the dry run says.
2. Operator: `agent-bus program configure --export-file <work>/program.json --json`. The file holds:
   ```json
   {"schema_version": 1, "program": "pm", "projects": ["pa","pb","pc"],
    "directives": ["Discuss cross-project changes."],
    "role_filter": [{"project":"pa","roles":["lead"]},{"project":"pb","roles":["lead"]},{"project":"pc","roles":["lead"]}]}
   ```
3. Each lead runs `agent-bus governance inspect --conversation <c> --scope program:pm --json`, then `agent-bus governance acknowledge --conversation <c> --scope program:pm --digest <digest> --json`.
4. `pa` lead runs `agent-bus message send --conversation <pa-lead> --program pm --kind question --to pb:lead --to pc:lead --body-file <work>/q.txt --json`. Expect one message with `conversation: program:pm` and two deliveries.
5. `pb` and `pc` leads each run `agent-bus program read --conversation <c> --program pm --json`. Each sees the question.
6. `pb` lead runs `agent-bus message reply --conversation <pb-lead> --reply-to <m> --body-file <work>/a.txt --json`. `pa` lead's `agent-bus message read --conversation <pa-lead> --json` shows the reply, and `agent-bus message delivery --conversation <pa-lead> --message <m> --json` shows both recipients.
7. The leads-only filter: the `pa` worker's `program read` and `message send --program pm` return `not_member`. The `pa` lead's program-wide send (no `--to`) reaches `pb` and `pc` leads only.
8. Optional wake demo: start a Claude Code session for the `pb` lead with the attach channel (`agent-bus attach --conversation <pb-lead>` as its MCP server, per the slice-4a install), with `wake=on`. Repeat step 4. The session gets one channel event with `meta.decision_id = program:pm:<m>`. Answer with `reply_to_bus {decision_id, body}`. Calling it again identically returns the same reply.
9. Stop the controller. Archive `<root>/work/steps/*.json` as evidence after a key-name scan of the envelopes (`grep -l '"bearer\|secret\|retry_key\|nonce' …` must match nothing). Never open bearer files. Remove the root.

## What a reviewer checks first

- The `deliveries.go` scope fix, and that no `program:` conversation reaches a project equality check (`git grep -n "Conversation" internal/messaging`).
- The `Replay` hook on both `message.send` and `message.reply`.
- The inbox gate is evaluated per read snapshot (held reads included).
- `role_filter` is absent from the digest when it is unset (`program-configure-unchanged` stays green).
