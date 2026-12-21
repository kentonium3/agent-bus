---
affected_files: []
cycle_number: 1
mission_slug: seat-lifecycle-defects-01MAAT2P
reproduction_command:
reviewed_at: '2026-12-21T13:22:46Z'
reviewer_agent: codex:gpt-6.2-astra:reviewer-renata
wp_id: WP10
---

Reviewer: Codex gpt-6.2-astra (high), cross-vendor, 2026-12-21. Round 1 of 2: REJECT.

**REJECT — WP10, round 1.** The lean cuts preserve live behavior. The operator docs still describe a project acknowledgement gate, and two quickstart rows claim more than their cited vectors demonstrate.

### Likely

1. **The concepts diagram still tells operators that stale project standing blocks work.** Its footer says sends, replies, assign, begin, defer and finish return `acknowledgement_required`. The caption reinforces that claim, and delivery step E2 still describes a generic acknowledgement check before send. D96 allows those project writes under current grants. Correct or remove the diagram and caption, and scope E2’s acknowledgement check to program participation. [Concepts caption] · [Diagram footer] · [E2]
2. **The program docs describe every send as a broadcast.** A direct send reaches its addressed session, a qualified role expands to its admitted holders, and omitting `to` reaches all other admitted sessions. The docs also promise change notices to every admitted session. A notice requires a stored acknowledgement for an older program digest. A newly admitted session can receive addressed mail before it has such an acknowledgement. [Concepts] · [Collaboration] · [State machine] · [Notice contract]
3. **Quickstart row 10 lacks the cited evidence.** `gov-republish` shows the stale worker reading a system-generated `instruction_changed` notice. Its subsequent sends originate from that worker. The acceptance scenario calls for a peer or lead to send an ordinary project message **to** the stale worker and for the worker to see it. Cite that send/read sequence or mark the row partial. [Hand-in row 10](wp10-handin.md:76) · [Acceptance scenario](kitty-specs/seat-lifecycle-defects-01MAAT2P/spec.md:47)
4. **The `launch print` contract misstates credential access and wake-file contents.** Grammar says no secret is read. Secrets says only the conversation bearer is read. The lookup decodes the whole owner-only bearer store and selects only the conversation’s session credential for the request. The wake file can also carry the top-level `workspace` described in step 2. Align both paragraphs with those behaviors. [Grammar] · [Secrets] · [Bearer-store read]

### Plausible

- **AD-9 has a first-check exception.** Collaboration and the state table promise a prompt on the first check. If that check accepts the outstanding enrolment nonce, confirmation succeeds immediately without a separate prompt. The one-per-process limit and fresh server challenge per launch binding are otherwise described correctly. [Confirmation table] · [Wake contract]
- **Rejoin preserves standing, but an explicit acknowledgement is not the only way standing becomes current.** Republishing an effective digest that matches the stored acknowledgement also clears the stale mark. Narrow the parenthetical to what rejoin itself does. [Rejoin wording] · [Publish contract]
- **Quickstart row 8 covers each side separately.** `gov-stale-work-assign` changes only the lead’s instructions. `gov-stale-assignee` changes only the worker’s. Describe that split or cite a run where both were stale during the same assignment. [Hand-in row 8](wp10-handin.md:74)
- **Row 20’s server evidence holds.** Correct the attribution on the supervisor side. Its fake server accepts the observation, and the test checks the captured challenge afterward. `TestSeatLifecycleReopensAndFences` exercises real server enforcement, and the saved mutation log shows all three subtests failing when the check is skipped. The accepted fallback stands. [Hand-in row 20](wp10-handin.md:86) · [Supervisor assertion] · [Mutation evidence](wp10/red-row20-challenge.txt)
- **D102 overstates vector coverage.** The schema requirement and updated row pin are correct. “Every such vector pins it” goes further than the evidence. Slice-5 `cmp-ok` ignores the entire `/data` object on a successful refresh. **Rare:** the same row says the server always sends `expiry`, although WP06 already records the no-published-policy exception. Keep the requirement and scope the implementation and evidence claims. [D102] · [Vector expectation] · [Refresh handler]

**Verified.** `requireStanding` returned `nil`, and the messaging `Standing` dependency had no production reader. The D96 vectors exercise all six stale-caller writes. `msg-program-stale-recipient` refuses stale program send, reply and CLI history with `data.stale` at steps 14, 15 and 17, and `msg-program-access` independently covers HTTP history. The hand-in’s line count needs a factual correction: `600b4f11` has 126 deletions and 8 insertions from fixture rewrites, a net removal of 118 lines.

The wake reminder matches `poller.go:225` byte-for-byte after substitution, and its test uses independent literal wording. The two contract-test descriptions, workspace error row, replay expiry members, migration title, operational timer refresh and rollout paragraph check out. I reviewed source and saved test evidence in the read-only sandbox. I did not run `go test`.

Orchestrator disposition: fix every likely and plausible item in round 2 (docs wording, hand-in rows 8, 10 and 20, the D102 scope, the launch print paragraphs, the line count). The diagram SVG and its caption are an out-of-map edit.
