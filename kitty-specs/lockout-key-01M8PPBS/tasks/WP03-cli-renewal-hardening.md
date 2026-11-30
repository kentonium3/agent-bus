---
work_package_id: WP03
title: CLI renewal reply hardening (R1-18, R1-19)
dependencies: []
requirement_refs:
- FR-009
- FR-010
- SC-004
planning_base_branch: fix/lockout-key
merge_target_branch: fix/lockout-key
branch_strategy: Planning artifacts for this mission were generated on fix/lockout-key. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into fix/lockout-key unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-lockout-key-01M8PPBS
base_commit: bb8ec0f4a2b9bd5b33d38259d255a395d5208e5c
created_at: '2026-11-30T17:35:18.588190+00:00'
subtasks:
- T012
- T013
history: []
agent_profile: implementer-ivan
authoritative_surface: internal/cli/
create_intent: []
execution_mode: code_change
model: gpt-6.2-sol
owned_files:
- internal/cli/renew.go
- internal/cli/renew_test.go
role: implementer
tags: []
tracker_refs: []
---

# Work Package Prompt: WP03 - CLI renewal reply hardening (R1-18, R1-19)

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile specified in the frontmatter, and behave according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `codex`

If no profile is specified, run `spec-kitty agent profile list` and select the best match for this work package's `task_type` and `authoritative_surface`.

---

## Objective

Make the CLI verify a renewal reply only by its exact member names (R1-18) and never forward a renewal reply that echoes any bearer it holds, any such bearer's hash, the submitted hash or the retry key, in any JSON form (R1-19).

## Context

Read `kitty-specs/lockout-key-01M8PPBS/spec.md` (User Story 4, FR-009, FR-010) and `plan.md` "Engineering Alignment" items 6 and 7.

Code at the base:
- `internal/cli/renew.go` `matchesRenewal` (~line 60) unmarshals `reply.Data` into `struct{ Credential struct{ ID, Kind string } }`. Go's case-insensitive field matching lets a later case variant (`"Kind"`, `"ID"`, `"Credential"`) win over the canonical member.
- `renewalReplyExposesSecret` (~line 72) tokenizes `reply.Raw` and checks only string tokens against `run.bearer`, `run.renewalBearer`, `run.attempt.Key`.
- `internal/cli/attempts.go:458-466`: when a complete reply is accepted but exposes a secret, the code falls through; a sent write becomes `outcome_unknown` with the attempt and pending bearer kept. That outcome is correct and stays; do not change `attempts.go`.
- The CLI's bearer store (`internal/cli/bearers.go` `bearerStore`): `Operator.Bearer`, `Base.Bearer`, `Sessions[].Bearer`, `Pending[].Bearer`; `sha256Hex` exists in the package.
- A session renewal reply has no trusted credential id: session binding stays by bearer (comment at renew.go ~line 65). Contract wording about id checks for both kinds is R1-26 (#34), out of scope.

Size: cli is 3,944 of 4,000. Expect about +10. Report if over; don't squeeze.

Go toolchain: `~/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.27.4.linux-amd64/bin/go` if `go` is not on PATH.

## Branch Strategy

- Planning base and final merge target: `fix/lockout-key`. Execution worktree: lane b from `lanes.json`.
- Never move the mission branch by hand; never rebase.
- Implementation command (orchestrator): `spec-kitty agent action implement WP03 --agent codex --mission lockout-key-01M8PPBS`

## Owned files

`internal/cli/renew.go`, `internal/cli/renew_test.go` only. Any other file: STOP and report first.

### Subtask T012: R1-18 exact member names

**Steps**:
1. Rewrite `matchesRenewal` to decode `reply.Data` into `map[string]json.RawMessage`, take exactly `"credential"`, decode it into `map[string]json.RawMessage`, take exactly `"kind"` (both kinds) and `"id"` (base), each unmarshalled as a JSON string. Missing or non-string members → false.
2. Tests in `renew_test.go` with ordered raw replies where the conflicting case variant comes AFTER the canonical member:
   - base: canonical `id` = ours, later `"ID"` = another → accepted; canonical `id` = another, later `"ID"` = ours → rejected;
   - session: canonical `kind` = `session`, later `"Kind"` = `base` → accepted; canonical `kind` = `base`, later `"Kind"` = `session` → rejected;
   - the same with a case-variant `"Credential"` object after the canonical one.
   Confirm at least the rejection cases fail against the old decoder (run them before the fix).

### Subtask T013: R1-19 complete secret scan

**Steps**:
1. Build the secret list from every nonempty value among: `run.bearer`, `run.renewalBearer`, the store's operator, base, session and pending bearers (`run.store`), the sha256 hex of each of those, the submitted `bearer_sha256` (the pending bearer's hash), and `run.attempt.Key`.
2. Check the raw reply bytes for each secret (`bytes.Contains`), then tokenize with `decoder.UseNumber()` and check every string token (keys and values) and every `json.Number` token's text. A decode error still counts as exposure (as today).
3. Tests, one echo per case, in text and JSON output modes, through the real write path so the outcome is observed: an echoed submitted hash in an extra member; the hash of another held session bearer; the hash inside an object key; a hash written with JSON escapes (e.g. `a` for a letter) so only the decoded form matches; an all-digit retry key echoed as a JSON number; an operator bearer echoed raw. Each must produce `outcome_unknown`, keep the attempt and pending bearer, and print none of the secret text (assert on stdout and stderr).

## Definition of Done

- T012, T013 recorded done via `spec-kitty agent tasks mark-status`.
- `go test ./internal/cli/...` and `go test ./...` green; vet on linux, darwin, windows; `gofmt -l .` empty; `go run ./cmd/hygiene .`.
- Size gate: cli ≤ 4,000 or the number reported.

## Risks

- Over-matching: a short secret could match innocent text; all secrets here are long (bearers, 64-hex hashes, retry keys). An empty value must never be added to the list.

## Reviewer Guidance

- The decisive tests: the case-variant rejection cases and the hash/number echoes fail on the old code.
- No change to the `outcome_unknown` path in `attempts.go`.
