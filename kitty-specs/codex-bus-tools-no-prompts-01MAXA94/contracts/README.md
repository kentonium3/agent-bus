# Contracts for this mission

The authoritative contracts are the frozen files under `docs/design/` (P2). The files here are
the planned shapes that the contracts work package copies into them; they are not loaded by
any test.

| File | What it fixes | Lands in |
|---|---|---|
| `codex-entry.toml` | The exact `created` entry `install configure --agents codex` writes when no profile variable is resolved (no `env` table): 23 `approve` values, none for `wake_configure`. `<executable>` is the installing executable. The FR-005 probe generates its entry from the planner instead of copying this text (post-plan r1 fold 6). | `internal/install/codexconfig_test.go` golden; `docs/design/slice-1-contracts/surfaces.md` *The entry* |
| `catalogue-entry.json` | The new code `location_not_writable` (decision B). `data` is `{"role": <role>}` with the role vocabulary of `unsafe_location`; no path. | `docs/design/slice-1-contracts/catalogue.json`, `schemas/envelope.schema.json`, and exactly 12 slice-1 CLI response schemas: `message.send`, `message.reply`, `message.ack`, `message.reconcile`, `work.assign`, `work.begin`, `work.defer`, `work.finish`, `work.cancel`, `governance.acknowledge`, `enroll.advance`, `session.join` (post-plan r1 fold 2) |

No HTTP route, request or response body changes. No store format changes. MCP tool
descriptors change only by the new code in the join tools' code enums and in the CLI result
schemas the tools reference; no `annotations` change (ruling R1, research A).
*Corrected 2026-12-28 (post-plan r1 folds 1 and 2):* slice-4a `mcp-tools.schema.json` does not
change at all: the join tools never return the new code (the MCP server's `Local` is not
marked), and the other tools reference the CLI schemas by URN. Only the referenced CLI schemas
and their mirrors in `internal/wake` change. No `annotations` change (R1 confirmed).
