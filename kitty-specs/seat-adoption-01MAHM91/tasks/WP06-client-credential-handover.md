---
work_package_id: WP06
title: 'Client: the credential handover (stage, send, screen, promote, compare-delete, reconcile)'
dependencies: [WP02]
requirement_refs:
- FR-002
- FR-005
- FR-008
- NFR-001
- NFR-002
- C-003
planning_base_branch: feat/seat-adoption
merge_target_branch: feat/seat-adoption
branch_strategy: Planning artifacts for this mission were generated on feat/seat-adoption. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/seat-adoption unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-seat-adoption-01MAHM91
base_commit: e2ca859db83a6fdac053f283d10b68b640d698a2
created_at: '2026-12-24T07:54:26.259967+00:00'
subtasks: [T027, T028, T029, T030, T031, T032, T033]
phase: Phase 4 - Client adoption
agent: claude
history:
- at: '2026-12-24T04:52:38Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: internal/cli/
create_intent:
- internal/cli/adopt.go
- internal/cli/adopt_test.go
execution_mode: code_change
model: claude-fable-5-2
owned_files:
- internal/cli/adopt.go
- internal/cli/adopt_test.go
- internal/cli/bearers.go
- internal/cli/bearers_test.go
- internal/cli/secrets.go
- internal/cli/secrets_test.go
- internal/cli/renew.go
- internal/cli/renew_test.go
- internal/cli/attempts.go
- internal/cli/attempts_test.go
- internal/cli/launch_child.go
- internal/cli/launch_child_test.go
- internal/cli/client.go
- internal/cli/client_test.go
- internal/cli/seat.go
- docs/design/slice-1-contracts/schemas/local/bearer-store.schema.json
role: implementer
tags: []
task_type: implement
tracker_refs: []
---
# Work Package Prompt: WP06 - Client: the credential handover (stage, send, screen, promote, compare-delete, reconcile)

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile in the frontmatter, and behave according to its guidance before reading the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `claude` (model Fable 5.2)

---

## Review Feedback

Check `review_ref` in the event log (`spec-kitty agent tasks status --mission seat-adoption-01MAHM91`). If there is feedback, address every item, and record each change with `spec-kitty agent tasks add-history WP06 --note "..."`.

---

## Objective

The client half of option R (Kent decided 2026-12-23): one `seat.adopt` attempt, end to end, with the session's usable credential moving from the default ("source") profile to the seat's launch profile and **no secret in any record or output** (plan AD-2 "What happens", "After the reply", "A lost reply", the 401 bullet; research R-2 steps 0-7, "Lost reply", "Initial refusal"; data-model.md "Seat launch profile `bearers.json`" and "`<seat dir>/adoption-source.sha256`"; contract deltas CD-6 client part, CD-11).

This WP builds the reusable handover and its reconcile. It fakes the server's replies from WP01's schemas, so it runs in parallel with the server lane (WP03 to WP05). Its callers come later: `seat add --conversation` (WP07) and `start --seat S [--provider-exited]` plus `attempt replay|discard` (WP08). Until then the entry point is exercised by this WP's owning test only; the integration-check rule is met when WP07 and WP08 land, and both are blocked on this WP.

Renewal already does almost all of this for one profile. **Reuse it**:
- staging and intent order: `prepareSecret` (`cli/secrets.go:249-345`; `published("pending_unrecorded")` at `:324-327`, intent recorded with the digest only at `:339-340`);
- predecessor proof: `renewalPredecessor` and `savePredecessor` (`cli/renew.go:21-30`, `secrets.go:328-335`);
- lost-reply order: `replayRenewal` (`renew.go:32-59`, staged first, then the old bearer at `:54-56`);
- reply screen: `renewalReplyExposesSecret` (`renew.go:76-124`), today applied only to `identity.renew` (`cli/attempts.go:506-510`);
- promotion: `promoteRenewal` (`renew.go:126-155`).

What is new: the staging target is **another** profile (the seat's), the source bearer travels in WP02's `sessionBearer` header field, and the outcome is read from `adoption.{session, credential, candidate}`.

## Subtasks

### T027 - Kind `adoption` in the bearer store (CD-11), the sweep and `initializeProfile`

1. Contracts first: `docs/design/slice-1-contracts/schemas/local/bearer-store.schema.json` pending `kind` enum (`:123-127`) gains `adoption`. Then the runtime shape `cli/bearers.go:71` (`Enum: []string{"registration", "base", "session"}`) gains it; it is enforced on every write (`bearers.go:148`).
2. The sweep (`secrets.go:74-80`) drops a pending entry with a null intent whose attempt is missing **from that profile's own** attempts folder. An `adoption` entry's attempt lives in the default profile, so exempt `Kind == "adoption"` from this sweep.
3. `initializeProfile` (`launch_child.go:161-181`) clears `Sessions` and `Pending` when the child's base is absent or differs (`:174-176`). Keep `adoption` pending entries there (only those; sessions keep today's rule).
4. Tests (in `bearers_test.go`, `secrets_test.go`, `launch_child_test.go`, one each): risk "a staged candidate is swept or wiped before reconcile, so the session's only usable credential is lost". KL-3 (an older client can't read a profile mid-adoption) is accepted.

### T028 - The seam: request, outcome, pinned reference, checkpoint members, lock order

In `internal/cli/adopt.go`:

```go
// AdoptRequest is one seat.adopt attempt. Add form when Seat config is set; deferred form otherwise.
type AdoptRequest struct {
    Seat, Conversation, Session, Agent string
    Config        *AdoptSeatConfig // nil for the deferred form (start --seat)
    WorkspaceRef  string
    ProviderExited bool
    RetryKey      string // retry_keys[0] at seat add, [1] at start
}
type AdoptOutcome struct { // bearer-free; persisted as provision.json "outcome"
    Credential  string `json:"credential"`   // moved | pending
    Reason      string `json:"reason"`       // "" | session_live | provider_exit_unconfirmed
    SourceEntry string `json:"source_entry"` // deleted | kept_changed | ""
}
// AdoptCheckpoint is the adopt members of <seat dir>/provision.json. install's
// seatProvision embeds it (WP07); start reads it (WP08). It never holds a bearer,
// a bearer's digest or the source proof.
type AdoptCheckpoint struct {
    Mode               string        `json:"mode,omitempty"`          // "" means "new" (legacy)
    AdoptSession       string        `json:"adopt_session,omitempty"`
    ProviderExited     bool          `json:"provider_exited,omitempty"`
    Outcome            *AdoptOutcome `json:"outcome,omitempty"`
    SeatProfileCreated bool          `json:"seat_profile_created,omitempty"`
}
func (c *Client) Adopt(ctx context.Context, req AdoptRequest, cp *AdoptCheckpoint, save func() error) (AdoptOutcome, Reply, error)
```

- Field names are a sketch; the JSON members are fixed by WP07's `seat-provision` schema and data-model.md.
- **Pinned reference** (research R-2 step 0): `sha256(operation \0 origin \0 seat \0 key)[:16]`, exactly as `seat.start` does (`cli/seat_attempt.go:104`). The generic writer allocates a fresh reference (`attempts.go:453`), so adoption must pass its pinned reference in.
- **Lock order** for every entry point: provision lock (held by the caller, `install/seatadd.go:118`) → attempt lock → one bearer-store lock at a time, taken and released per step. Never hold two bearer stores at once. Document this in the type comment.
- `save` persists `cp` through the caller's checkpoint writer, so the outcome reaches disk **before** cleanup (round-2 item 2).

### T029 - Read the source, validate the seat profile, stage, record (R-2 steps 1-3)

1. **Read the source**: lock the default profile's `bearers.json`, read the session entry for C (`sessionFor`, `bearers.go:160`), copy it and the base into memory, unlock. Refuse locally: tuple, project or role differs → `state_conflict`; entry already has `seat` → `state_conflict`; no entry → `credential_missing` ("run from the profile that joined C"). The source bearer lives only in a local variable and in the header; never in the attempt, the checkpoint, refusal data or output.
2. **Source proof**: SHA-256 of the entry's canonical JSON (the value `renewalPredecessor` computes, `renew.go:21-30`) to `<seat dir>/adoption-source.sha256` (`Local.SeatDir`, `cli/operator_profile.go:36`), mode 0600, atomic write. It is not SHA-256(bearer).
3. **Validate the seat profile** (finding 6), staging nothing on failure, `state_conflict` with `path` and command `agent-bus seat status --seat S`, unless:
   - its tuple is empty or equals the source's (`checkProvisioning`, `bearers.go:200-204`);
   - it holds no operator (`checkLaunchProfile`, `launch_child.go:148-159`);
   - its base is absent or has the source base's agent;
   - it has no session entry for C;
   - **the seat's launch account holds the source base's agent** (2026-12-24 revision, AD-5): run slice 2's launch-child check with `Agents: []string{sourceBase.Agent}` (`launch_child.go:58-66`, failure `identity`, mapped at `cli/seat.go:181-182`). Without this the first start's resume preflight (`launch_child.go:152`) would refuse a seat whose credential had already moved. Today `seat add` refuses a separate launch account outright (`install/seatadd.go:108-111`), so the launch account is the default profile's; the check is cheap and stays as the guard for when that refusal is lifted.
4. **Stage**: if the seat profile has no `bearers.json`, set `cp.SeatProfileCreated = true` and `save()` first. Generate the replacement (`GenerateSecret`), then under the seat profile's lock write the tuple if absent and insert `{kind: "adoption", attempt: <pinned ref>, intent: null, conversation_ref: C, scope: {P, R}, bearer, replaces_session: S}`, fsync. **Do not** install a missing base here (it goes in at promotion).
5. **Record the intent** only after the candidate is durable, with `bearer_sha256` = SHA-256(replacement) as the body's digest, and the rest of the body from `AdoptRequest` (`seat.adopt.request` schema). Same order as `prepareSecret`; call `published("pending_unrecorded")` between them so the fault tests can stop there.

### T030 - Send and screen (R-2 steps 4 and 6 "Screen first")

1. Transmit with `Authorization: Bearer <operator>` and WP02's `request.sessionBearer` = the bearer being presented (source on a first send; see T032 for reconcile). Set it from memory at the transmit call (`attempts.go:504-505`), never from the stored intent.
2. Generalize the screen: `renewalReplyExposesSecret` becomes a function that takes the list of known secrets, and `attempts.go:506-510` applies it to `seat.adopt` as well as `identity.renew`. For adoption the list is: the operator bearer, the base, the source bearer, the candidate, every session and pending bearer in **both** profiles, each with its SHA-256, and the retry key. Screen every raw reply (fresh, replayed or refused) **before** any fallback, refusal forwarding, diagnostic or rendering. A suspect reply is `response_invalid`, prints nothing, and keeps the candidate and the attempt.
3. `client.go` response code list (`:189-195`): admit `workspace_mismatch`, so a 409 refusal is rendered as itself and not turned into `outcome_unknown` (CD-6). The next-step text check (`:286`) uses WP01's new code-wide text automatically.

### T031 - Settle the reply (R-2 steps 6 and 7)

- **Verified `moved`**: `seat`, `adoption.session` and `adoption.candidate` equal the pinned seat, S and `hex(SHA-256("agent-bus seat.adopt candidate\x00" + bearer_sha256))`. Under the seat profile's lock, check the pending entry is unchanged, install the source base if absent, and move the entry to `sessions[]` as `{conversation_ref, session, project, role, bearer, seat: S}` (`promoteRenewal`'s shape). Persist `cp.Outcome = {moved, reason, ""}` and `save()`.
- **Then delete the source**: under the default profile's lock, delete C's entry only if its canonical-JSON digest still equals `adoption-source.sha256`; otherwise keep it and report `source_entry: "kept_changed"` (the server already refuses that copy). Update and save the outcome, then settle the attempt. A crash between promotion and deletion reruns into the promoted branch (T032).
- **Verified `unchanged`** (fresh or replayed) or **a definite refusal**: persist the outcome (`pending` with its reason, or the refusal), then drop **only** the candidate. Never touch the source entry on these paths. If `cp.SeatProfileCreated` and the store now holds only the tuple, remove `bearers.json` and the directories this attempt created, under the child lock (round-2 item 3; KL-9 Linux only).
- **Inconclusive** (`outcome_unknown`, `response_invalid`, `busy`, `bus_unreachable`, an operator-credential `unauthenticated`, or neither session bearer authenticating): keep the candidate; the attempt stays `pending_reconciliation`. **A candidate that has authenticated as the subject is never dropped.**

### T032 - Reconcile on rerun (R-2 "Lost reply" and the 401 branch)

Entry is from the **pinned attempt and the checkpoint**, not from the presence of a pending entry (round-2 item 2). Handle these states, before reading the source entry or interpreting `--provider-exited`:

| State on disk | Action |
|---|---|
| candidate durable, attempt record absent (`pending_unrecorded`) | nothing was sent; rebuild the identical intent from the request and the candidate's digest under the same key, record it, continue to send |
| candidate staged, attempt recorded, no reply | resend the same body and key presenting the **staged** bearer first (`replayRenewal` order) |
| `moved` promoted, no pending entry, source not deleted | check the promoted entry's bearer digest equals the intent's `bearer_sha256`; compare-delete the source; settle |
| outcome persisted, candidate gone, attempt unsettled | finish cleanup and answer from `cp.Outcome`; send nothing |

**The 401 branch**: `unauthenticated` doesn't say which header failed (`identity/issuer.go:29-33`). Read `seat status --seat S` with the operator credential alone (`seatStatus`, as `start_decision.go:378` uses it). The CLI's `seatView` (`cli/seat.go:51-62`) gains `Adoption *struct{ Session, Credential string } `json:"adoption"`` for this read (WP01's CD-3 shape; WP08 reads it too):
- that read is refused too → the operator credential failed; keep everything; report operator recovery;
- the view shows the mark `seat` for S → the move committed but the candidate was refused: keep candidate and attempt, report `credential_missing`;
- no mark, or `source` → the move did not commit.

**Source retry rule** (round-2 item 1): present the source bearer only when (a) the body has `provider_exited: false`, or (b) the caller's `AdoptRequest.ProviderExited` is true **for this run** (the operator just declared again), and in both cases the current source entry still equals `adoption-source.sha256`. A replayed `unchanged` under the source bearer confirms the hand provider's bearer still works; only then drop the candidate. If the source entry changed (the hand provider rejoined and rotated, `membership/join.go:617`), discard the not-committed attempt and its candidate and restart from the current entry with new keys (the caller supplies them). If neither bearer authenticates: keep the candidate, `credential_missing` with the identity-recovery step.

The server never mints and the body never changes, so `retry_key_reused` cannot happen here.

### T033 - The owning test: `TestSeatAdoptClient`

`internal/cli/adopt_test.go`, driver of vector `adopt-client`, one subtest per case name. Use the existing crash hook (`crashPoint`, `attempts.go:76-80`) for fault injection and a fake bus for replies. Each case names its risk:

| Case | Risk | Expect |
|---|---|---|
| `staged-before-send` | a reply is lost before the candidate is durable, so no copy of the new credential exists | crash at `pending_unrecorded`: the candidate is on disk, no request was sent |
| `promote-on-moved` | the seat profile never gets the credential | verified `moved`: candidate in `sessions[]` with `seat: S`, base installed, source entry deleted |
| `drop-on-unchanged` | an unchanged adoption leaves a dead candidate or touches the source | `unchanged`: candidate dropped, source intact, created profile removed |
| `keep-on-inconclusive` | an unknown outcome drops the only usable credential | `outcome_unknown`, `busy`, `response_invalid`: candidate and attempt kept |
| `screen-refuses-secret` | a reply carrying a bearer or its digest is printed or trusted | a reply containing the candidate's `bearer_sha256`: `response_invalid`, nothing rendered |
| `old-bearer-refused` | two profiles hold usable credentials (NFR-002) | after `moved`, the fake bus refuses the source bearer; the default profile has no entry for C |
| `no-source-entry` (analyze fold, 2026-12-24) | adoption from a profile that never joined C (FR-002, US3 scenario 1) | the default profile has no entry for C: `credential_missing` ("run from the profile that joined C"); nothing staged, no source proof written, nothing sent |
| `source-kept-changed` | compare-delete removes a newer hand entry | source rotated between read and delete: kept, `source_entry: "kept_changed"` |
| `workspace-mismatch-rendered` | the 409 refusal becomes `outcome_unknown` | `workspace_mismatch` with `data.workspace_ref` reaches the caller as itself; candidate dropped |
| `launch-account-other-agent` | the credential moves into a seat that can never start (slice 2 KL-3) | launch account without the source agent: `state_conflict` before staging; nothing written |
| `restore-absent-profile` | a refused adoption leaves a new child profile behind | `SeatProfileCreated` and a definite refusal: no `bearers.json`, no created directories |

Reconcile cases (T032), same test:

| Case | Risk | Expect |
|---|---|---|
| `lost-reply-staged-first` | a lost reply mints again or loses the moved credential | server committed, reply dropped; rerun presents the staged bearer first, gets `moved` from the receipt, promotes; no second `bearer_sha256` is ever sent |
| `unauthenticated-reads-status` | a 401 is misread and the candidate dropped | 401 on the staged bearer: one operator-only `seat status` read; mark `seat` → candidate kept, `credential_missing`; operator also refused → everything kept |
| `source-retry-needs-declaration` | a flagged body moves a credential from a provider that came back (round-2 item 1) | flagged body, not committed, rerun **without** a fresh `ProviderExited`: the source bearer is never presented; with it and an unchanged source entry: presented |
| `rejoined-source-restarts` | a stale attempt falls back to a rotated hand bearer | source entry changed since the proof: attempt and candidate discarded, caller told to restart with new keys |
| `publication-states` | each interruption point strands the adoption (FR-008) | the four rows of the T032 table each end with one seat-profile credential, or with the persisted outcome repeated and nothing sent |

The command-level reruns (`seat add` again, `start --seat`, `attempt replay|discard`) are WP07's (`seat add`) and WP08's (`start`, `attempt`) tests; they call this code and do not re-check these rules.

Every assertion that reads a file also asserts the file holds no bearer (grep the bytes for every known bearer and its hash). Remove the "Expected red until WP06." marker for `adopt-client` once green.

## Test strategy

`TestSeatAdoptClient` owns the client handover rules at the CLI layer. Kind and sweep rules get one test each beside their file. The server's answers are faked here; WP04 owns their correctness. Must-cover security cases: `screen-refuses-secret`, `keep-on-inconclusive`, `old-bearer-refused`, `staged-before-send`, `source-retry-needs-declaration`. Estimate: about 285 non-test lines and about 470 test lines (research R-7).

## Definition of Done

- `Client.Adopt` performs steps 0-7 with the lock order, the screen and the three settle branches; no bearer, digest or source proof reaches any record or output.
- Kind `adoption` is in the schema and the runtime shape, survives the sweep and `initializeProfile`.
- `workspace_mismatch` is an admitted response code.
- `TestSeatAdoptClient` passes; its marker is removed; all gates pass; `cli` cap raised by the measured delta in the same commit; freeze pins regenerated for the bearer-store schema.
- No file outside `owned_files` changed without an `add-history` rationale.

## Risks

- Dropping a candidate that authenticated loses the session's only usable credential (review bar (b)). The keep-on-inconclusive rule is the defence.
- Presenting the source bearer without a fresh declaration can move a credential from a provider that came back (round-2 item 1).
- Holding two bearer-store locks at once can deadlock with the hand provider's own writes.

## Reviewer guidance

- Security property (C-003): after the credential step, only the seat's launch profile holds a usable credential for that session, and nothing secret is ever returned, journaled, replayed or printed. Trace the source bearer and the replacement through the diff: each may appear only in memory, in the seat profile's `bearers.json`, and in the outgoing header. Check `adoption-source.sha256` is not SHA-256(bearer).
- Check that every reply is screened before any branch reads it.
- **Review bar:** Fix a finding only if (a) normal operation can reach it, or (b) it loses data, kills a live provider, or overwrites a conversation or credential. Everything else is a one-line known limit, with no new test and no extra review round.
- Review routing: Fable 5.2 builds; a different model (Opus) reviews, with the security lens named. Record the model in the review record.

## Lean delivery posture (quote verbatim to any test author or reviewer)

**Lean delivery (Kent, 2026-12-05).** Working code first; real use shows which edge cases matter. Reviews look for real design misses, not licence to engineer for rare or theoretical cases.
1. Triage every finding as likely, plausible or rare. Fix likely ones, and any that could lose or corrupt data, leak a secret or weaken security. Fold plausible ones only when cheap (wording or one test). Rare ones get one line in known limitations or one follow-up issue: no defence, no test.
2. Every test names the risk it guards. One owning test per behaviour, at one layer. Don't duplicate what upstream or project CI already covers.
3. Budget tests up front: the plan states the test layers and must-cover security cases before work starts.
4. Caps: two review rounds per checkpoint (one for test-only or tooling fixes); after the cap the lead decides fix, accept with a note, or park. Harden test tools only when they actually gave a wrong result.
5. Quote this rule verbatim in every reviewer and test-author prompt. Paraphrase is where drift starts.
6. Lean audit at each mission or slice end: cut untested or non-normal-use machinery, and record any overrun with its reason.
Project charters may tighten or relax this; say so explicitly.

**Amendments in force:**
- Tightened: Codex reviews run one effort level lower (Kent, 2026-12-01).
- Tightened: size caps in `internal/buildgate` are soft; a cap is raised only by the measured delta, with the reason, in the same commit (Kent, 2026-12-01).
- Tightened: the design spike sizes for the thin slice and its seams; anything speculative goes in the roadmap-fit list.

posture: lean-delivery@1 body:sha256:b80b2dba46e1504ac6ac985259cd10397063614701de8a131603f35ef4bdc2cc block:sha256:0a96fb54ddae735f2b77f55a7b66623cf80746b6a6242690ae01d846de39634e

The project charter (`.kittify/charter/charter.md`) tightens this posture (contracts first under P2, black-box vectors) and does not relax it.

## Gates (CI-faithful; run every command under `nice -n 19`)

These mirror `.github/workflows/ci.yml` (the `test` job's steps at `:39-71`, the slice-1 vector job at `:129-157`, the hosted steps at `:360-394`, and the slice-4 job at `:409-424`). Run them from the lane worktree root.

```bash
export GOTOOLCHAIN=local PATH=/home/kgale/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.27.4.linux-amd64/bin:$PATH
test -z "$(gofmt -l .)"                                   # ci.yml:39
nice -n 19 go build ./...                                 # ci.yml:41
nice -n 19 go vet ./...                                   # ci.yml:42
GOOS=windows nice -n 19 go vet ./... && GOOS=darwin nice -n 19 go vet ./...   # CI's matrix builds both
nice -n 19 go test -count=1 <the packages this WP touches>   # targeted first, red-first
nice -n 19 go test ./...                                  # ci.yml:43, untagged
nice -n 19 go test -count=1 -tags hostedintegration ./internal/contract                 # ci.yml:45
nice -n 19 go test -tags contractclock ./internal/api ./internal/contracttest/clockwire  # ci.yml:50
nice -n 19 go test -count=1 -tags hostedintegration ./internal/api ./internal/cli ./internal/install ./internal/hostedtransport/... ./internal/membership   # ci.yml:394
nice -n 19 go test -count=1 -v -run 'TestSizeGate|TestLinkedModules|TestImportGraph' ./internal/buildgate   # ci.yml:59
nice -n 19 go test -count=1 -run '^TestMoves$' ./internal/contracttest/gates             # ci.yml:409
for d in slice-1 slice-5 slice-6 slice-4 slice-4a; do nice -n 19 go run ./cmd/contract-test validate docs/design/$d-contracts || break; done   # ci.yml:63-71
```

**Vector gate**, whenever a schema, vector, catalogue entry, store shape or frozen shape changes (WP01, WP03, and any WP that removes a pending marker). `vectorgate` takes one contracts directory per run:

```bash
W=$(mktemp -d)
nice -n 19 go build -tags contractclock -o "$W/agent-bus" ./cmd/agent-bus                                  # ci.yml:135
nice -n 19 go build -o "$W/agent-bus-release" ./cmd/agent-bus                                               # ci.yml:362
nice -n 19 go build -tags hostedintegration,contractclock -o "$W/agent-bus-tagged" ./cmd/agent-bus          # ci.yml:373
nice -n 19 go test -c -tags hostedintegration,contractclock -o "$W/hosted-integration.test" ./cmd/agent-bus # ci.yml:371
for pin in 7e40c52ca0e811e298ecc13864478b6ed42851e0:format2 218db5506eb0c79b94e8ec4179a0628713f6fe15:format4; do  # FORMAT2_PIN, FORMAT4_PIN (ci.yml:12-14)
  mkdir "$W/${pin#*:}-src" && git archive "${pin%%:*}" | tar -x -C "$W/${pin#*:}-src"
  (cd "$W/${pin#*:}-src" && nice -n 19 go build -o "$W/agent-bus-${pin#*:}" ./cmd/agent-bus)
done
nice -n 19 go run ./internal/buildgate/vectorgate --logical-time --bin "$W/agent-bus" --secondary-bin "$W/agent-bus-format2" \
  --secondary-format4-bin "$W/agent-bus-format4" --select all-ci --require-zero-gaps --vector-timeout 15m docs/design/slice-1-contracts
AGENT_BUS_4D_PRODUCT_BIN="$W/agent-bus-release" AGENT_BUS_4D_TEST_BIN="$W/hosted-integration.test" \
AGENT_BUS_4E2A_TAGGED_CANDIDATE_BIN="$W/agent-bus-tagged" AGENT_BUS_4D_CANDIDATE_BIN="$W/agent-bus" \
  nice -n 19 go run ./internal/buildgate/vectorgate --logical-time --bin "$W/agent-bus" --secondary-bin "$W/agent-bus-format2" \
  --select all-ci --require-zero-gaps --require-zero-exclusions --trace-steps docs/design/slice-4-contracts
for d in slice-4a slice-5; do nice -n 19 go run ./internal/buildgate/vectorgate --logical-time --bin "$W/agent-bus" \
  --secondary-bin "$W/agent-bus-format2" --select all-ci --require-zero-gaps docs/design/$d-contracts || break; done
rm -rf "$W"
```

Each run must report `product failures (0)` and `harness gaps (0)`, except slice-4 cases whose `contract-tests.md` cell says "Expected red until WPnn." for a later WP. Report the counts. CI's slice-4 *base* gate (`ci.yml:412-416`) runs the pinned format-3 contracts and is not affected by this mission.

## Working rules (all WPs)

- **Tests red-first.** Write the owning test, watch it fail for the stated reason, then implement. Name the risk each test guards in a one-line comment.
- **Secrets.** No bearer, no SHA-256 of a bearer, and no source proof may reach a response, retry receipt, attempt record, journal, log, checkpoint, refusal data, test log line (`t.Log`, `t.Fatalf` with the value) or rendered output (C-003, NFR-001). Test fixtures that print a value print its name, never the value.
- **Out-of-map rule.** Stay inside `owned_files`. A file owned elsewhere gets only the smallest edit, recorded with `spec-kitty agent tasks add-history WP06 --note "<path and reason>"`.
- **Sanctioned shared edits** (no other WP owns these lines, so they need only the add-history note):
  - `internal/buildgate/gates_test.go`: raise the cap of a package this WP grew, **by exactly the measured delta**, with a reason comment naming this WP (`// seat-adoption WP06: measured +N for ...`), **in the same commit** as the growth (posture amendment). Measure with `nice -n 19 go test -count=1 -v -run TestSizeGate ./internal/buildgate`. The `contract` budget is exact: set it to the measured value whenever `internal/contract` or the embedded contracts change.
  - Generated pins: `internal/contracttest/gates/testdata/freeze-rows.txt` (`go test ./internal/contracttest/gates -run TestFreezeRows -update-freeze-rows`) and `slice4b-contract-pins.txt` (`-run '^TestSlice4bContractPins$' -update-slice4b-pins`), regenerated, never hand-edited, whenever this WP changes a file a freeze row or pin covers.
  - `docs/design/slice-4-contracts/contract-tests.md`: remove only the "Expected red until WP06." sentences that name this WP, once the driver test passes.
- **No bare issue numbers** in code or docs. Write `agent-bus#N`.
- **The format number is provisional** (lead ruling m-yx340ybl69mlptj1qt4co2ehx8): 8, or 9 if mission agent-bus#354 merges first. Code reads `storage.CurrentFormat`; never write the literal outside the places data-model.md lists under "Where the format number appears".
- **Integration check.** Every new function and seam must be reached from a live entry point (an op in `seatOps()`, a CLI command row, or `seat add`'s handler `seatAdd` in `internal/install/seatadd.go:68`). Code reachable only from tests is a review rejection. Name the entry point in the commit message.

## Branch Strategy

- **Planning base**: `feat/seat-adoption`. **Merge target**: `feat/seat-adoption`.
- The execution worktree is allocated per computed lane from `lanes.json`. Never pick a base branch by hand.
- Implement with: `spec-kitty agent action implement WP06 --agent claude --mission seat-adoption-01MAHM91`
