---
affected_files: []
cycle_number: 1
mission_slug: seat-questions-01MAK6B2
reproduction_command:
reviewed_at: '2026-12-24T06:09:34Z'
reviewer_agent: claude
wp_id: WP01
---

**Review of WP01, round 1 (reviewer-renata, Opus 5.5, 2026-12-24; the implementer ran on Fable 5.2, so this is a same-vendor review with a different model).** Verdict: changes requested. There is one required fix, and it is a wording change.

Lean posture lean-delivery@1 applies. The review bar fixes only findings that normal operation reaches or that overwrite a conversation.

## Issue 1 (likely; required): `unknown-history-new` does not name the implicit or internal `new: true` negative

`docs/design/slice-4-contracts/vectors/seat-entry.json`, `entry-mode` case `unknown-history-new`, and the matching row in `contract-tests.md` ("Seat questions and seat list (D126)" table).

The expected result lists these negatives: a menu-selected `--new`, an off-machine run, a held seat and a prerequisite failure. It leaves out the internal `new: true` start, which is the path most likely to replace a conversation by accident. Q5 condition 1 says "never implicit". R-14 F1, data-model.md (`freshStart`'s internal start, attempt recovery, `refusedResume`) and the WP04 row in plan.md all name it as a negative that must leave the reference intact. `surfaces.md` already says so ("an internal start and an attempt recovery never take it"), but the vector is the pinned contract, and no later WP may edit a pinned file. So the negative has to be added here or it can't be added at all. If it is left out, a conversation could be overwritten without anyone being told (review bar (b)).

Fix: in the `expect` of `unknown-history-new`, add the internal path to the list. For example: "A menu-selected --new, an internal new:true start (the fresh-start retry or attempt recovery), an off-machine run, a held seat and a prerequisite failure each leave the recorded conversation unchanged." You may also add "and autostart" to cover Q5 condition 6. Make the same change in the `contract-tests.md` D126 table row. Then regenerate the slice-4b pins and the freeze rows, and rerun `go test ./internal/contracttest/gates`.

## Optional, only if you are already editing the file (plausible, cheap)

- `unknown-history-fence`: "a session bearer is refused" does not name the code. data-model.md says `forbidden` with capability `operator`. Naming the code would let the WP02 test assert it.

## Checked and passing (no action)

- Contract text matches the lead rulings Q1, Q2 and Q4. It also matches Q5's conditions: only an explicit operator `--new`, operator authority enforced by the server, a prompt that says the conversation is replaced, and a plain start that keeps D121's refusal (`removed-unknown-history` is still present). The autostart sentence is there.
- The schema sets `replace_unknown_history` as a boolean, with `dependentRequired` on `expected_conversation`, and keeps `additionalProperties: false`.
- The fence lists these negatives: no member, a recorded cause, a revoked base, a live holder, `conversation_changed`, held and a session bearer. The U2 empty read is asserted ("questions []").
- All 39 views are operator `GET /v1/seat/status` reads, and no session read or configure/start result changed. The `questions` and `reach` values follow data-model.md and the surfaces rule. The three `questions: 1` views are correct: two are an unbound reservation after its deadline (`late_launch`), and one is a bound session that is gone (`session_lost`). No other operator status view is missed.
- The counts are 103 for slice 4 and 41/40/1 for slice 4a. The owners, the driver move (QD-12, with its comment), `move_test.go` and `active_ids_test.go` are all updated.
- The D126 row has four cells, comes after D124, and D110 is not edited. There are no bare issue numbers. Every file is inside `owned_files`.
- `go test ./internal/contracttest/gates` passes, and `contract-test validate` reports 0 errors for both slice 4 and slice 4a.
