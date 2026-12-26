---
affected_files: []
cycle_number: 1
mission_slug: operator-join-form-01MAQW4B
reproduction_command:
reviewed_at: '2026-12-26T13:58:21Z'
reviewer_agent: claude:claude-opus-5-5:reviewer-renata
wp_id: WP08
---

# WP08 review cycle 1: changes needed (reviewer-renata, Opus 5.5, 2026-12-26)

Everything else holds: the form path, the stale frozen text, the rehearsals, the hook removal and the docs. Full review: wp08-review.md.

## F1 (plausible, fix)
`internal/install/skills/agent-bus/shared.md` (around lines 52, 63 and 73): the "Joining by command" section never says what to do when the bus stops at a boundary the operator left open. Example: "join as lead" with several projects open stops at `project` with `next_command` null and code `ok`, not `choice_required`. The model then picks the project itself, which is the agent-bus#430 failure. "Join project X" while the lead is vacant does the same at `role`. Fix: one sentence, for example "When the bus stops at project or role and the operator did not name that one, do not choose: call `join_form`, or ask the operator." Pin that phrase in `TestAgentInstructionsJoinForm`, red first.

## Cheap wording folds (do in the same commit)
- F2: `docs/concepts.md:45`. The Codex setup command lists only the origin, hat, machine and trust-root options, but `install configure` clears `--connect` when it is left out (`internal/install/configure.go:32-65`). Say "the same options as the profile's first install configure".
- F3: in slice-1 `surfaces.md`, D107 says a full-role line has "its command and the operator line" every time. In the code, both appear only when they apply. Say so. If this is a frozen row, regenerate its pin.

Scope: wording plus one test assertion. Then run the targeted tests, TestFreezeRows, TestSizeGate and an untagged `go test ./...`, and run gofmt.
