# Research: R2-4 deny precedence

## R-1 Where the order dependence is
- **Finding:** `effective()` in `internal/governance/exceptions.go` (origin/main 2ee22c97, lines 35-56) walks `policy.Exceptions` in export order. An allow appends the grant if absent, and a deny deletes it if present. So with [deny send, allow send], `send` ends present; with [allow send, deny send], it ends absent.
- **Decision:** two phases. Filter as today (scope, D20 `appliesToBase`, expiry) and build `live`. Collect allows in first-seen order, append those absent, then delete every denied grant.
- **Rationale:** this is the smallest change with deny precedence. For any policy without a same-grant allow/deny pair, the result (grants and their order) is identical to today's, so existing digests and every existing vector are unchanged.
- **Alternatives considered:** reject conflicting exceptions at plan and publish (refused by lead ruling, spec C-003: a base deny is often added later to override a broad allow); sort exceptions denies-last (equivalent, but it mutates the digest input order).

## R-2 Why the after-restore case is not a vector
- **Finding:** restore revokes every base credential and registration key. An exception names `base:<id>`, so after restore only a reused base ID can match. A fresh registration gets a fresh random ID. The existing D20 proof (`TestRestoreSlice2D20BaseExceptions`) seeds the identity store to re-enable the base, which the public surface can't do.
- **Decision:** test the after-restore case in a new function beside the D20 test, through a real `POST /v1/message/send`. Lead agreed at 16:58Z; the PR body must say why.

## R-3 Digest and order
- **Finding:** the effective digest covers the live exception list in export order plus the effective role. Two exports with the same exceptions in different orders are different published policies, with different project digests before and after this fix.
- **Decision:** FR-002 is narrowed to the effective grants (spec edited at plan time, dated). The effective grants must be equal across orders, and the digest is not required to be.

## R-4 Scope of "applies"
- **Finding:** which exceptions apply is unchanged: project scope; `role:<role>`; and `base:<base>` if it is a deny, or an allow published after the last restore (D20). An inert base allow is not an allow for precedence.
- **Decision:** no change to applicability; precedence is decided only among applicable live exceptions.

## R-5 Post-plan review (Codex gpt-6.2-astra, read-only, 2026-11-30)
Answer saved locally. Folded in:
- **Blocker: vector IDs and gates.** A contract-tests row needs its vector, and each new vector ID must be in `internal/contracttest/gates/testdata/frozen-vector-ids.txt`, kept sorted. So the contract-tests rows, the vectors and the frozen IDs all land in WP02. WP01 keeps the surfaces sentence and the freeze row.
- **FR-002** is narrowed to grant membership across permutations, with exact order and digest kept for any one conflict-free export.
- **Implementation:** keep the existing allow append inside the filtering loop, collect only the denied grant names, and after the loop remove them with one stable `slices.DeleteFunc`. Pin compatibility with an exact regression case: role `[respond, work]` with `deny roster`, `allow observe`, `deny respond`, `allow send`, `allow observe` gives `[work, observe, send]` and the exact pre-fix digest. The absent-grant deny and the repeated allow both stay in `live`.
- **Baseline:** on today's code only `gov-exception-deny-first` fails; `gov-exception-allow-first` already passes, and it pins the second order. The failure must be visible at the write: bind the inspected digest without asserting the corrected grant list.
- **Restore test:** the deny and allow get distinct deadlines inside the 60 s lease (for example 5 s and 30 s), and the reset mints a live non-self recipient. For each order, on one session: `forbidden` (capability `send`) while the deny is live; `acknowledgement_required` at the deny's exact deadline; and HTTP 201 after inspecting and acknowledging the changed digest. Fresh keys and no publication in between.
- **Note (follow-up, not this mission):** `message.plan` offers `agent-bus work assign` to a lead whose `assign` is denied, because that branch checks only the role. The write itself enforces `assign`. File it as a P3 follow-up.
