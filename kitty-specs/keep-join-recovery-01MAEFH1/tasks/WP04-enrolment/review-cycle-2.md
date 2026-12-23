---
affected_files: []
cycle_number: 2
mission_slug: keep-join-recovery-01MAEFH1
reproduction_command:
reviewed_at: '2026-12-22T15:26:15Z'
reviewer_agent: codex:gpt-6.2-astra:reviewer-renata
wp_id: WP04
---

# WP04 review, round 2, and the lead's ruling

Codex gpt-6.2-astra (high) and Claude Sonnet 5.6 both REJECT, on one shared blocker. Ruling `m-iijfhxfbuj5m40or9gj5n8ovjd`, 2026-12-22: build fix 1, record the race as a known limit, correct the wording. Codex then checks only this change.

## 1. Fix: approval during `--wait` in the workspace step

`enroll advance --wait` polls with `choice: use_approved_clone`. When the operator approves the clone, the same join moves to `awaiting_approval` or `awaiting_acknowledgement`, and the server answers the old choice with `choice_required`. The run ends in that refusal without a next command. Before round 1's fix it reported the new step.

In `enrollPinned`: if the request carried the workspace choice, and the reply is `choice_required` and names the same join in one of those two states, send the pinned read once more without the choice. A refusal that names another join stays as it is. This also covers the automatic workspace request and the check of a followed join.

Test, red first: the operator approves the clone during the wait, and the run reports `acknowledgement`. Add the clause to D117 and `surfaces.md`, including the one extra request in this case only.

## 2. Known limit in D117, no code

If another command of this client ends the named join while `enroll advance` runs, the run goes on as a plain first join, which can replace another client's open join.

## 3. Wording in D117, checked against the code

- A plain first join "can replace" another client's open join.
- `enroll advance` "can keep answering" `restart`.
- Repeated refused runs "can leave extra pending entries" while an unanswered join record exists.
- An older record with no open join named: it can stay; a reply that ends its own join still removes it.
- Our own offered join after a lost reply: if no entry names the offer, replay the original `session join --attempt` first, then accept or decline. Check this in the code before you write it.
- The source that is gone: the guarantee that nothing is sent covers a source chosen by attempt reference (the second and third source). For an entry that names the join, a new credential could be sent; the request is pinned, so the bus refuses it. Say so only if the code does this.

Also correct the comment in the older-join row of `enroll_recover_acceptance_test.go`: the acknowledgement's refusal is a bare `state_conflict` and doesn't name the join as over.

## Not to change

A `discarded` record as a source, equal timestamps in the newer-join stop, and the choices shown when another client's join is current: rare, and nothing is lost.
