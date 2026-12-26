package buildgate

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"go/parser"
	"go/token"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"
)

type budget struct {
	name string
	max  int
	dirs []string
}

const embeddedContracts, hostedTransport, hostedDouble, clock = "docs/design/slice-1-contracts", "internal/hostedtransport", "internal/hostedtransport/t3double", "internal/contracttest/clockwire"

var budgets = []budget{
	{"contract", 1766, []string{"internal/contract", "internal/core", embeddedContracts}}, // operator-join-form-01MAQW4B WP01: measured +14 (1752 -> 1766, exact) in codes.go: the ten join outcome codes (D134); external-signals WP09, merge of WP07 and WP08 into one branch: every row re-measured, each equal to its cap except service (2103 of 2140, untouched by the mission), so no cap moves; merge of external-signals WP02 and WP03: 1752 = 1701 + 36 + 15 (exact); external-signals WP03: measured +15 for core.SignalPolicy and the three deliver values, the type governance hands to manager; external-signals WP02: measured +36 (1701 -> 1737, exact) for the signal object of an alert, the four signal rule names with their deadline order and the four levels; merge of mission C (84d73e25) into lane-m: measured 1701 (lane-m 1651, mission C 1663); merge of main (94058895): measured 1651 (with WP06); admin-settings WP11: measured +49 (1438 -> 1487, exact) for the closed shape of the restore record and its file name, shared by the storage guard, the refusal and the restore; admin-settings WP03: measured +4 (1445, exact) for the four code constants admin_settings_invalid, admin_settings_missing, admin_setting_in_export and role_owner_ambiguous; admin-settings WP04: measured -7 (1438, exact) for core.InactiveSeconds, a default at the point of use, removed; merge of main (94058895, with mission B) with mission C format 6: measured 1613; Mission C WP01 (D110); WP12 reconciles; merge of mission B format 5 into mission C lane-b: measured 1441 (1394 base +17 mission B +30 mission C); post-merge group 1 (agent-bus#225, FR-006, FR-007, FR-013): measured 1584 (+21 over prior cap) for the shared conversation-option rule and the enrol, leave and away-status command builders moved here from membership and messaging so every returned command uses it; merge of main (eecf6d30) with seat-lifecycle-resume (agent-bus#225, D109): measured 1563 (+44 over main's 1519) for the away codes, rule and alert members; attach-adopt-race WP01: measured +1 for CodeAcknowledgementUnsettled; attach-bounds: measured +5 for three codes and their catalogue entries; WP02: measured +15 for inactivity policy default and rule constants; #226 WP01: +1 for CodeConversationHeld; commitments WP01: +12 for expiry thresholds and ProgramFloors; commitments WP05: measured +8 (exact) for the widened alert event and the four ladder rule constants; merge of main (seat-lifecycle-defects, #251) into feat/commitments: measured 1394 (exact); next-step-commands WP02 (#258): measured +72 (exact) for nextcommands.go, the returned-command builders and placeholder list; declared-waits WP01: measured +10 (+10 over prior cap) for the request wait summary; declared-waits WP03: measured +8 (exact) for RuleWaitExpired and the alert event's recipient_role, command and cause; declared-waits WP06: measured +18 (exact) for the shared exactly-one validator (agent-bus#244), moved here from manager and messaging; merge of main (D105, D106, D111, D114; #258, #270, attach-bounds) into feat/waits: measured 1507 (exact); D6 foundations WP01: measured +6 for warning command on the result and wire item; D6 foundations WP03: measured +5 (+5 over prior cap) for a relayed warning's received text on the result; Mission C WP06: measured +40 for the operator-profile type and the shell-exact operator command rendering in internal/core (C-6); Mission C WP03: measured +9 for core.RepoPointer and PolicyView.Repos
	{"platform", 2085, []string{"internal/platform"}},                                     // land/fixes-1224, merge of #402 with its Windows fix: measured +4 (2081 -> 2085, exact); its row: agent-bus#284: measured +4 (2071 -> 2075, exact) for ClientHome, the one place that says which home the default folders are under; #328: measured +10 (2071 -> 2081, exact) for AGENT_BUS_CLIENT_DIR, the one client profile directory, and the refusal of a relative value; admin-settings fix round 1 (whole-diff review): measured +11 (2060 -> 2071, exact) for OwnedByCaller, which lets the settings refusal name a repair of the owner and not only the mode; merge of main (94058895): measured 2060; agent-bus#260 WP02: measured +41 for the LockHeld probe on Unix and Windows, review round 1 +4 for the hook that lets a test remove the file as the probe opens it, round 2 +1 for calling it at the open on both platforms; kentonium3/agent-bus#88a: measured +95 for Windows service log
	{"adminsettings", 1201, []string{"internal/adminsettings"}},                           // external-signals WP03: measured +184 (1017 -> 1201, exact) for the signal_delivery group: its types, levels and defaults, the lookup with sources, the walker with its failures, the encoder and the policies in the check answer (160 in signals.go, 24 in the file shape, the names and bounds, the walker root, the encoder and the check); admin-settings fix round 1, CI on Windows and macOS: measured +4 (1013 -> 1017, exact) for Absolute leaving a path that already works from any folder exactly as typed; admin-settings fix round 1, absolute roots (lead ruling, bus sequence 2649): measured +6 (1007 -> 1013, exact) for Absolute, the one helper that makes the root of a printed command and the repaired file absolute; admin-settings fix round 1, corrections (lead ruling, bus sequence 2645): measured +8 (999 -> 1007, exact) for the absolute path of the file in the unsafe_mode repair command; admin-settings fix round 1 (whole-diff review): measured +9 (990 -> 999, exact) for the owner repair command of unsafe_mode when another account owns the file; admin-settings WP11, Windows path form: measured +1 (989 -> 990, exact) for the contract path in the refusal data; admin-settings WP11: measured +15 (974 -> 989, exact) for the refusal that names the command of an unfinished restore; lane merge of WP05 and WP08: measured 974; admin-settings WP08 review round 2: measured +16 (940 -> 956, exact) for joining two commands for the admin's shell; WP08 review round 1: measured +18 (922 -> 940, exact) for the one store-format decision every start path shares and the Windows permission repair; WP08: measured +253 (669 -> 922, exact) for the start refusals with their shell-quoted repair commands (84) and the comparison of the file with the store, shared by status and the offline check (169); admin-settings WP01: measured 634 (exact) for the new settings file package; review round 1: measured +30 (664) for duplicates in every object, case-folded values, the UTF-8 check and the unreadable reason; round 2: measured +5 (669) for the hat mismatch beside the pattern failure and two comments; WP05 review round 2: measured +18 (687) for Bounds, which the export converter reads so that no second table of bounds exists
	{"storage", 4985, []string{"internal/storage"}},                                       // merge of main (a4edd514) into external-signals: 4985 = 4964 + 21 (exact); agent-bus#322: measured +21 (4861 -> 4882, exact) for the read-only check before every writable open of an existing store, and the opener Create keeps for its empty file; external-signals WP02: measured +103 (4861 -> 4964, exact) for the 7 to 8 step: the frozen shapes of the producer credential, the signal alert and manager/signals, the source check of the two widened families, the settings report of a run from format 7 and the manager/signals key layout; merge of main (94058895): measured 4861; admin-settings WP11 review round 3: measured +34 (4775 -> 4809, exact) for the opener comparing the opened file with the size the store states before any data page is read; admin-settings WP11 review round 2: measured +26 (4749 -> 4775, exact) for the size rule that names a file cut short, and a joined error counting as unreadable only when every member does; admin-settings WP11 review round 1: measured +12 (4737 -> 4749, exact) for the named errors that mean a file is not a readable store; admin-settings WP11: measured +38 (4699 -> 4737, exact) for the unfinished-restore check under the root lock on every exclusive open; admin-settings WP10 review round 1: measured +1 (4698 -> 4699, exact) for the statement that ReadSnapshot does not hash the database; admin-settings WP10: measured +115 (4583 -> 4698, exact) for the settings a snapshot carries: the manifest member and the published settings member (54), the verified read with the format rule for the member (56), and the name from the store and settings digests together (5); admin-settings WP09 review round 2: measured +24 (4559 -> 4583, exact) for the trial translation that finds an impossible date before publishing (22) and the path and command in the refusal of a changed settings file (2); admin-settings WP09 review round 1: measured +5 (4554 -> 4559, exact) for the settings check before the commit and the source check before publishing, less the removal of a duplicate copy; admin-settings WP09: measured +759 (3795 -> 4554, exact) for the 6 to 7 migration: the settings extraction, its one publication, the converted governance rows, the carried acknowledgements and the frozen format-7 shapes; merge of main (94058895, with mission B) with mission C format 6: measured 3847; seat-entry-point WP02: measured +105 for the format-6 step (57), the frozen format-6 shapes (47) and the format-5 target validation (1); WP02 round 1: measured +10 for the format-5 source check of policies and approvals; merge of main (eecf6d30) with seat-lifecycle-resume (agent-bus#225, D109): measured 3732 (+135 over main's 3597) for store format 5 and its migration; WP04: measured +23 for the inclusive history scan; slice 3 WP02: +34 format-3 shapes and capacity layout; merge with main: measured 3,409; commitments WP01: +3 frozen thresholds and floors; commitments WP02: +3 the three manager key layouts; commitments WP04: measured +7 (+7 over prior cap) for the format-3 relates_to commitment member and its exactly-one check; commitments WP05: measured +2 (+2 over prior cap) for the format-3 message alert widening; merge of main (seat-lifecycle-defects, #251) into feat/commitments: measured 3505, +40 freezing the three commitment families in format 4 (3545); #245: measured +6 for the test-only bbolt NoSync hook (3551); declared-waits WP01: measured +43 (+43 over prior cap) for the wait key layout and frozen format-4 shape; declared-waits WP03: measured +3 (+3 over prior cap) for the frozen alert members and lead_alert.cause; second merge of main (D115, D116; #289, #293, #294) into feat/waits: measured 3597 (exact; main's cap 3551 plus the declared-waits measured delta of +46)
	{"identity", 1118, []string{"internal/identity"}},                                     // external-signals WP04: measured +148 (970 -> 1118, exact; the cap was 979) for the producer credential: its view, signal.issue and signal.revoke with their request shapes, the list a status read uses, the producer principal with its signal types and the producer lockout class
	{"governance", 1809, []string{"internal/governance"}},                                 // external-signals WP03: measured +12 (1797 -> 1809, exact) for SignalPolicy, the one method that hands the delivery policy to manager; merge of mission C (84d73e25) into lane-m: measured 1797 (lane-m 1734, mission C 1487); merge of main (94058895): measured 1734; admin-settings WP04: measured +53 (1420 -> 1473) for serving timers, floors, limits and capacities from the injected settings value, less ProgramFloors; WP04 review round 1: measured +7 (1480) for FlooredExpiry, so that only the commitment thresholds scan programs; admin-settings WP05: measured +202 (1480 -> 1682) for the export converter (129), the one refusal that lists every obsolete export member and program floors before the shape check, the role without admin values and the explicit digest version; WP05 review round 1: measured +16 (1698) for checking the source export before the converter rewrites it; WP05 review round 2: measured +32 (1730) for refusing an unknown role member at its pointer (+7) and checking an old export's bounds and required members before dropping them (+25); merge of main (94058895, with mission B) with mission C format 6: measured 1424; seat-entry-point WP02: measured +14 (+13 over prior cap) for the format-6 policy repos and seat grant basis shapes; program-messaging WP02: role filter and stale notice, +94 measured; commitments WP01: +11 over cap for floors and ProgramFloors; D6 foundations WP01: measured +3 for session inspect acknowledgement command; Mission C WP05: measured +45 for the governance-owned seat grant, the basis on the approval record, and the seat owner seam; Mission C WP03: measured +19 for the stored, sorted repo list, its approval-digest input and the inspect projection
	{"membership", 7313, []string{"internal/membership"}},                                 // operator-join-form-01MAQW4B WP02: measured +85 (7228 -> 7313, exact): 81 in joinchoices.go for the read-only join.choices operation, its pair and the lead-first order, and 4 in lead.go for isLeadRole (D134); merge of main (e2480f8c) into external-signals: 7228 = 6955 + 273 (exact); seat-questions-01MAK6B2 WP02 review round 1: measured +3 (7206 -> 7209, exact) for taking a question's intent owner from the bound session, or the seat's own session when unbound, never a hand-joined one; seat-questions-01MAK6B2 WP02: measured +270 (exact) for seat questions, the operator projection and the D126 fence; external-signals WP05: measured +19 (6936 -> 6955, exact) for Present, the one read of every session that has not left or retired, away and gone ones included, each in its state at the given time; seat-restart-01MAGJTN post-merge review finding 1 (lead ruling m-esnyy0w3ys45nz3ggrsbdak9gl): measured 6936 (+15 over the measured 6921, +13 over prior cap) for the fresh refusal of a revoked base naming every unrevoked agent of the seat's machine and provider; merge of main (b086c2c3, with admin settings agent-bus#252) into feat/seat-restart (seat-restart-01MAGJTN, d770006b): measured 6923, over both sides (main 6725, mission 6691): main plus the mission's own +199 over its base, -1 for the merge, where the resume decision keeps main's roleOccupancy and the mission's slotFree goes; merge of mission C (84d73e25) into lane-m: measured 6725 (lane-m 6409, mission C 6497); merge of main (f43a11b7): measured 6409 (-5, exact) for Service.Current, which agent-bus#301 removed; admin-settings WP12 review round 1: measured +12 (6402 -> 6414, exact) for the read that returns before any comparison, binding or rotation, and the inspect command; admin-settings WP12: measured +31 (6371 -> 6402, exact) for the command on each changed-digest refusal and the proof read of a redeemed hosted launch; admin-settings WP07 review round 1: measured +8 (6363 -> 6371, exact) for leaving out only the reservation that resumes the rejoining session itself; admin-settings WP07: measured +88 (6275 -> 6363, exact) for the one occupancy count with reservations and their launch deadline, the comparison data on each full-role refusal, the late-redemption refusal and the holder list for role-owned commitments, less the two counts it replaces; admin-settings WP06: measured +74 (5564 -> 5638) for the lease guard (7), the restart floor (11), verified replay renewal with the actual deadline (49), and the settings read for the lease, retirement, hosted renewal and join intent in place of defaults at the point of use (7); WP06 review round 1: measured +22 (5660) for the replay's credential check, the launch confirmation exclusion, the deadline-only patch and the write-time clock sample; merge of main (94058895): measured 6275 (with WP06); merge of main (94058895, with mission B) with mission C format 6: measured 6181; seat-entry-point WP02: measured +22 for the format-6 seat shape (attended backend, native workspace, three seat members and the schema branch check); post-merge group 2 (agent-bus#225, FR-011): measured 6159 (+2 over prior cap) for the reconnect hint a resumable rule-retired session now gets; post-merge group 1 (agent-bus#225): measured 6157 (-4) for the enrol and leave command texts moved to core; merge of main (eecf6d30) with seat-lifecycle-resume (agent-bus#225, D109): measured 6161 (+571 over main's 5590) for the away state, the hold and resume; program-messaging WP02: role admission, replay and holder reads, +86 measured; slice 3 WP06: +28 departure and continuity hooks; commitments WP02: +37 OwnerSession, the live session of a commitment owner; commitments WP06: measured +18 (+18 over prior cap) for LeadHook.LeadDeparted and its calls at depart and lease expiry; merge of main (seat-lifecycle-defects, #251) into feat/commitments: measured 5528; next-step-commands WP03: measured +2 (+2 over prior cap) for the caller's conversation in the removal preview command; merge of main (D105, D106, D111, D114; #258, #270, attach-bounds) into feat/waits: measured 5530 (exact); D6 foundations WP02: measured +52 (+52 over prior cap) for the computed join menu, its full roles and the scoped offer answers; D6 foundations WP02 review round 1: measured +8 (+8 over prior cap) for offer answers that must name the offered scope and are rebuilt on every read; hosted closeout fix in the main merge (lead ruling m-42qe4v5lg3belquu1afj5rapld): measured 6497 (+4 over prior cap) for the comment on the hosted-only uncertain release; Mission C WP05: measured +309 (+279 in round 1, +17 in round 2, +13 in round 3) for the seat configure fields and standing role approval, the derived phase and session members of the seat view, conversation ownership at configure and reserve with admission over the whole conversation history, the launch and epoch pins on start, the expected binding on an unwitnessed stop and the launch-proof witness (attended seat and reserving credential only), any live session of the conversation refusing a start, configure refusing a conversation joined elsewhere, the guarded uncertain release, and the seat grant on a launch-bound join and on an eligible resume; Mission C WP03: measured +3 for repos in the presented join policy
	{"messaging", 4121, []string{"internal/messaging"}},                                   // external-signals WP02: measured +66 (4055 -> 4121, exact) for the signal alert shape with its branch check and PublishSignal with the seven fixed wordings; merge of main (94058895): measured 4055; admin-settings WP04: measured -5 (3673) for the handover and not-begun defaults removed; post-merge fix round 1 (agent-bus#225, D109): measured 4060 (+13 over prior cap) for no inactive stall, alert or timer when a request wait ends while its holder is away; merge of main (eecf6d30) with seat-lifecycle-resume (agent-bus#225, D109): measured 4047 (+152 over main's 3895) for the away note, held claims and the session_away alert shape; WP04: measured +86 for program history, paging and per-snapshot access; slice 3: +444 related discussion, cancel, defer and stall rules; slice 3 follow-up WP01: measured +131 for capacity proposals; WP03: measured +43 for the delivery stall record and work-read facts; follow-up WP04: measured +7 for rule-specific not_begun currency and the kept assignee_gone stamp; commitments WP04: measured +77 (+77 over prior cap) for the commitment relation, the Commitments seam, tagged sends with live-lead or no-recipient routing, and the work-step progress helper at six call sites; commitments WP05: measured +11 (+11 over prior cap) for the widened alert shape and the four alert texts; commitments WP06: measured +15 (+15 over prior cap) for OpenWork, the open-obligation read for lead absence; next-step-commands WP03: measured +61 (+48 over prior cap) for the full begin, finish, reply and assign commands, the visible-assignee check, the program-address Explain step and the project notice; declared-waits WP01: measured +101 (+88 over prior cap) for request subject lookup and lease reads; declared-waits WP02: measured +5 (+5 over prior cap) for the same-transaction wait close callback; declared-waits WP03: measured +7 (+7 over prior cap) for the alert shape members and the per-cause texts; declared-waits WP04: measured +65 (+65 over prior cap) for the request hold (no arming while held, Suspend, Resume, Raise and the shared stall write), release on defer and reconciliation, work.read waits and progress_recorded_for; WP04 review cycle 1: measured +27 (+27 over prior cap) for the holder's copy of a wait-raised alert, met as recorded activity and the kept stall onset; merge of main (D105, D106, D111, D114; #258, #270, attach-bounds) into feat/waits: measured 3875 (exact) (main's cap 3719 plus the declared-waits measured delta of +156; the feat/waits cap of 3863 had 49 lines of slack); post-merge review of declared waits (2026-12-22): measured +13 (+13 over prior cap) for RequestEnded, which lets a declaration refuse an awaited request that has already closed, and the comments that fix tracked progress before the close in finish and cancel: measured 3888 (exact); post-merge round 2 (2026-12-22): measured +6 (+6 over prior cap) for the work.read view RequestEnded reports for the caller: measured 3894 (exact); D6 foundations merge of main: +1 for per-scope stale warnings on capacity.request
	{"roster", 424, []string{"internal/roster"}},                                          // merge of main (94058895): measured 424; merge of main (eecf6d30) with seat-lifecycle-resume (agent-bus#225, D109): measured 424 (+52 over main's 372) for effective candidates and the away projection; commitments WP07: measured +12 (+2 over prior cap) for the Commitments dep and the candidate commitments fact; merge of main (seat-lifecycle-defects, #251) into feat/commitments: measured 361; declared-waits WP06: measured +6 (+6 over prior cap) for the Waiting dep and the candidate waits fact; merge of main (D105, D106, D111, D114; #258, #270, attach-bounds) into feat/waits: measured 367 (exact); post-merge review of declared waits (2026-12-22): measured +5 (+5 over prior cap) for waits on an excluded row: measured 372 (exact)
	{"manager", 3780, []string{"internal/manager"}},                                       // external-signals final review (2026-12-24): measured +16 (3764 -> 3780, exact) for the time limit of a lead who takes over: an arriving lead's urgent placed by the current policy through the one policy step, the seats told with it when no time is left, and the project lookup shared with the end of the lead step; external-signals WP06: measured +254 (3510 -> 3764, exact; review round 1 took one line off by dropping a redundant duplicate check): +155 for the three timed signal rules through the existing due and apply functions, the end of the lead step (the lead's acknowledgement, the seats, the passed deadline), a lead's arrival, the one read of the lead's delivery, and the rule's own time against the current time; +99 for signal.status: the record without its store members, each told session's acknowledgement in role order, the types that are on and the producers seam; external-signals WP05: measured +407 (3103 -> 3510, exact) for signal.emit and its request shape, the one decision function for levels, settling, deadlines and who is told, the policy step per project, the one function that publishes and saves, and the three seams it reads (PublishSignal, Present, SignalPolicy); external-signals WP02: measured +97 (3006 -> 3103, exact) for the manager/signals record: its shape, family and stored types; admin-settings fix round 1, corrections (lead ruling, bus sequence 2645): measured +14 (2992 -> 3006, exact) for the project or the caller's conversation in the role_owner_ambiguous command, read from the caller's session; merge of main (f43a11b7): measured 2992 (+10 over 2982, exact) for the waits follow-ups WP01 (agent-bus#301, 2026-12-22): the session renewal that does not extend (D108 point 10), the replay of a saved declaration that skips the commitment state and the awaited event (point 11), and the renew command chosen by reason; admin-settings WP07: measured +45 (2937 -> 2982, exact) for the role_owner_ambiguous refusal with each failed condition and the lookup that holds a role owning commitments at one holder; merge of main (94058895): measured 2937; admin-settings WP04: measured -18 (1798) for the threshold defaults and floor read removed from the ladder; merge of main (eecf6d30) with seat-lifecycle-resume (agent-bus#225, D109): measured 2957 (+165 over main's 2792) for away pauses, the away note and waiting-alert order; WP06: measured +53 for rule-specific episode retention and queued-alert guards; commitments WP02: measured +431 (+429 over prior cap) for commitment.create/read with the stored record metadata, owner checks and the three family shapes; commitments WP03: measured +202 (+202 over prior cap) for keep, withdraw, pause and resume, the SetAway seam and the shared find and save helpers; commitments WP04: measured +57 (+57 over prior cap) for WorkProgress, Tagged and the shared progress effect; commitments WP05: measured +316 (+316 over prior cap) for the ladder rule source (thresholds with the program floor, deadline table, Due/Apply), operator steps with the OperatorChannel seam, and retained lead-alert delivery; commitments WP06: measured +174 (+174 over prior cap) for lead absence (open on departure and create, close on arrival, Due/Apply with T and its floor, owesWork, retained lead_absent step delivery) and the putStep/deliverStep generalization; review cycle 1: every absence write attributed to the lead_absent rule (-5); commitments WP07: measured +25 (+25 over prior cap) for Owned (the roster fact) and the shared activeCommitments scan, which replaces the WorkProgress and owesWork scans; commitments post-merge: measured -11 (ladder recipients at entry +2, find wrapper -3, putStep duplicate-step scan -10); declared-waits WP01: measured +388 (+388 over prior cap) for wait records, declaration authority, listing and delivery callbacks; declared-waits WP02: measured +241 (+241 over prior cap) for wait mutation authority, renewal budgets, report and subject-end transitions; declared-waits WP03: measured +226 (+226 over prior cap) for the derived hold, wait expiry, hold-end transitions, enterStage shared by sweep and hold end, alert recipient/command/cause, next_stage/next_due_at and read actions; WP03 review cycle 1: measured +4 (+4 over prior cap) for action needs and closing the episode when a wait is met under a pause; declared-waits WP04: measured +43 (+43 over prior cap) for the request hold end (lease and declarer check, last-hold rule, resume or raise), suspend on declare, Released and the project-scoped, ordered OpenWaits; WP04 review cycle 1: measured +4 (+4 over prior cap) for met as progress ahead of the last-hold check; declared-waits WP06: measured +6 (+6 over prior cap), the net of Waiting (the roster waits fact) and the shared scanCommitments and ownedBy helpers against the exactly-one validator moved to contract, the named read through loadCommitment and the standing check removed for D97; merge of main (D105, D106, D111, D114; #258, #270, attach-bounds) into feat/waits: measured 2707 (exact); post-merge review of declared waits (2026-12-22): measured +68 (+68 over prior cap) for the renewal budget applied to a new declaration, the refusal of a wait on an event that has already ended, and the exact session-scoped or operator commands on wait refusals (D111): measured 2775 (exact); post-merge ruling (2026-12-22): measured +2 (+2 over prior cap) for charging a later session declaration as the renewal: measured 2777 (exact); post-merge round 2 (2026-12-22): measured +15 (+15 over prior cap) for the spent-budget check ahead of the session cap, the ended-request read chosen by the caller's relation (requested view, assigned view, or the held subject), and no command for a past renewal deadline: measured 2792 (exact)
	{"status", 1807, []string{"internal/status"}},                                         // external-signals WP02: measured +1 (1806 -> 1807, exact) for the read that names manager/signals; admin-settings fix round 1 (whole-diff review): measured +1 (1805 -> 1806, exact) for the counters of admin_setting_in_export and role_owner_ambiguous; merge of main (94058895): measured 1805; admin-settings WP08 review round 2: measured +5 (1802 -> 1807, exact) for the stored-format seam the status test answers through at each format; WP08: measured +64 (1738 -> 1802, exact) for the six settings members of controller status, their reader and the format from which they show; merge of main (eecf6d30) with seat-lifecycle-resume (agent-bus#225, D109): measured 1739 (+1 over main's 1738) for the away session count; lead recalibration 2026-12-01 (4): 6a and 4a estimates after plan; go-statusline WP01: measured +47 for the non-renewing wake.self read; commitments WP02: +3 family read mappings; declared-waits WP01: measured +1 (+1 over prior cap) for the wait family read mapping; merge of main (D105, D106, D111, D114; #258, #270, attach-bounds) into feat/waits: measured 1738 (exact)
	{"api", 2541, []string{"internal/api"}},                                               // merge of main (a4edd514) into external-signals: 2541 = 2538 + 3 (exact); agent-bus#322: measured +3 (2485 -> 2488, exact) for the refusal of a store cut short at a start; external-signals WP06: measured +2 (2536 -> 2538, exact) for the producers read wired from identity into signal.status and the three signal rule names in the log allowlist; external-signals WP04: measured +51 (2485 -> 2536, exact) for the producer bearer kind and its issued-type check, the local-only mark of an operation, the same-host check ahead of the lockout and credential checks, and the wrong-kind refusal that names a producer route; merge of mission C (84d73e25) into lane-m: measured 2485 (lane-m 2467, mission C 2271); admin-settings WP07: measured +1 (2466 -> 2467, exact) for the wiring assertion of that lookup; merge of main (94058895): measured 2466; admin-settings WP11: measured +10 (2346 -> 2356, exact) for the unfinished-restore refusal of a start and of controller migrate; lane merge of WP05 and WP08: measured 2346; admin-settings WP08 review round 1: measured +18 (2288 -> 2306, exact) for the migrate command on a direct run; WP08: measured +123 (2165 -> 2288, exact) for the required settings file at start, the refusal in the service log, the store facts read and the status wiring; admin-settings WP04: measured +22 (2143 -> 2165) for loading the settings file at start, its refusal and the injection; admin-settings WP05: measured +40 (2165 -> 2205) for the obsolete-member check ahead of the key, shape and replay steps, and the converter's read of the root's settings; post-merge fix round 2 (agent-bus#225): measured +7 so a held read tells an away caller from a gone one; merge of main (eecf6d30) with seat-lifecycle-resume (agent-bus#225, D109): measured 2246 (+83 over main's 2163) for the away wiring and rule log names; WP02: measured +9 for the fenced hosted admission transaction; estate-cutover WP04: retain held program-read scan position, +13 measured (+1 above prior cap); merge with main (slice 3): measured 2,137; commitments WP02: +3 manager wiring of membership and governance; commitments WP04: measured +2 (+2 over prior cap) for the Commitments wiring and assertion; commitments WP07: measured +1 (+1 over prior cap) for the roster Commitments wiring; commitments post-merge: measured +1 for the six sweeper rules added to the server logger registry; next-step-commands WP03: measured +8 (+7 over prior cap) for the optional Explain step on a decode refusal; declared-waits WP05: measured +1 (+1 over prior cap) for the capacity stale-warning wiring; declared-waits WP01: measured +7 (+6 over prior cap) for request and wait wiring; merge of main (D105, D106, D111, D114; #258, #270, attach-bounds) into feat/waits: measured 2159 (exact) (main's cap 2151 plus the declared-waits measured delta of +8; the feat/waits tree measured 2151); D6 foundations merge of main: +4 for the per-scope stale commands handed to write paths; Mission C WP05: measured +17 for the seat entry wiring seam and the seat grant wiring
	{"cli", 12759, []string{"internal/cli", "cmd/agent-bus"}},                             // merge of lane-g into lane-d (consolidate route): 12741 + 18 (WP07) = 12759; merge of lane-g (WP07) into lane-h: 12759 = 12741 + 18 (WP07, 12655 -> 12673 on lane-a, exact); operator-join-form-01MAQW4B WP07 review round 2: measured +4 (12669 -> 12673, exact) in render.go: the refused Codex entry hint says the file may have changed and names the backup; operator-join-form-01MAQW4B WP07 review round 1: measured +6 (12663 -> 12669, exact) in render.go: the hint for a refused Codex entry that names the causes of unsupported_form and says a re-run is safe; operator-join-form-01MAQW4B WP07: measured +8 (12655 -> 12663, exact) in render.go: the one text line of install configure --agents for the Codex server entry (case, file, backup, readback; D134); operator-join-form-01MAQW4B WP04 rulings: measured +6 (12735 -> 12741, exact) in seat_questions.go: the seat questions text shows no approver tag, never numbers a choice without a command and says who runs an operator's command (D134); operator-join-form-01MAQW4B WP04: measured +35 (12700 -> 12735, exact) in enroll.go: the run that names nothing is asked for the only open project, status entries move from choices to data.waits, and the text names no approver tag but says who runs an operator's command (D134, agent-bus#430 items 1 and 2); operator-join-form-01MAQW4B WP02: measured +45 (12655 -> 12700, exact) in joinchoices.go: the typed JoinChoices read and the result form from the frozen schema (D134); operator-join-form-01MAQW4B WP01: measured +5 (12650 -> 12655, exact) in commands.go: the join.choices row, and the attach row with its Codex form --provider codex and the guard that keeps the provider enum off it (D134); agent-bus#428: measured +1 (12649 -> 12650, exact) in claude.go: the comment on the launcher's MCP config names its --wait-for-join attach form; join-from-session final review fix 1: measured +8 (12641 -> 12649, exact) in claude.go: the launcher checks the base credential before it writes the MCP config, so a configured client with no agent starts plain claude with credential_missing; join-from-session-01MAMWND WP06 review round 2: measured +6 (12635 -> 12641, exact) in render.go for the words of a skill refused after the client config and the registration are written; join-from-session-01MAMWND WP06 review round 1: measured +15 (12620 -> 12635, exact): the retry delay of a refused registration kept in agent_register.go (+3) and the operator words for a refused rc file or skill link in render.go (+12); join-from-session-01MAMWND WP06: measured +64 (12556 -> 12620, exact) for install configure --agents: RegisterAgent in agent_register.go, the exported entry that runs identity.register through the command line's own grammar, attempt record and store (+22), and the text lines of render.go for the registration, each skill and the alias states (+42); the four new options in commands.go add no line; join-from-session-01MAMWND WP05: measured +31 (12525 -> 12556, exact) in enroll.go for the D133 enrol menu: the lead-vacant project label, lead first at the role choice with no default, and the worker shortcut with its guard; join-from-session-01MAMWND WP04 review round 1: measured +7 (12518 -> 12525, exact) for starting claude without the bus, with one line naming the reason, when an attach fails (lead ruling, 2026-12-24); join-from-session-01MAMWND WP04: measured +143 (12375 -> 12518, exact): +129 for claude.go (the agent-bus claude entry, the invoked-executable rule, the per-run MCP config and its prune; 5 of them keep the Windows wait alive through Ctrl+C, from the WP03 review), +7 for the pre-dispatch, +3 for the registry row and its description, +4 for the help line; merge of main (2231fcd0) into external-signals: 12375 = 12127 + 248 (exact); merge of main e2480f8c (#417) into seat-autostart-01MAK5TT: measured 12175 (exact; main 11927, +248: the mission +247, +1 for the merged start request carrying both auto and dispatched); merge of main (e2480f8c) into external-signals: 12127 = 11749 + 378 (exact); merge of main a4edd514 (land/fixes-1224, cli 11549) into feat/seat-questions: measured 11927 over both sides (main +138 over 11411, mission +378), exact; seat-questions-01MAK6B2 post-merge review (Codex F1, F4): measured +17 (11772 -> 11789, exact): +9 for never replaying a saved seat.configure that carries replace_unknown_history (S4), and +8 for telling the replacement start whether its attempt dispatched, so the "not started" sentence is printed only before a dispatch; seat-questions-01MAK6B2 WP04 review round 2 (Codex F1, F2): measured +8 (11764 -> 11772, exact) for the sentence after a start refused behind a committed replacement and the usage refusal of a retry key on the replacement; seat-questions-01MAK6B2 WP04: measured +115 (exact) for seat attach and the D126 start --new; seat-questions-01MAK6B2 WP03: measured +238 (exact) for seat questions, seat list and dispatch; seat-restart-01MAGJTN scoped re-review, N1 stderr part (lead task after m-esnyy0w3ys45nz3ggrsbdak9gl): measured 11411 (+20 over prior cap, exact) for the one helper that names the launch profile and the full register command, used by the server-recover answer and by the launch account check; seat-restart-01MAGJTN post-merge review finding 1 (lead ruling m-esnyy0w3ys45nz3ggrsbdak9gl): measured 11391 (+62 over prior cap, exact) for checking the launch account's agent before a fresh start replaces the conversation, and the recover refusal with the register command when it is not a named agent; merge of main (b086c2c3) into feat/seat-restart (seat-restart-01MAGJTN, d770006b): measured 11329, over both sides (main 11315, mission 10996): main plus the mission's own +14 for start --seat following the server's disposition, +0 for the merge; admin-settings fix round 1 (whole-diff review): measured +34 (11281 -> 11315, exact) for the full-role members hosted attach passes through by an allowlist (+14), the status probe that also returns the store generation (+18) and the maintain cadence sentinel (+2); merge of main (0e6b638b): measured 11281, mission C's +4 for F13; merge of mission C (84d73e25) into lane-m: measured 11277 (lane-m 10528, mission C 10978); admin-settings WP12 review round 1: measured +11 (10517 -> 10528, exact) for the kept attach mode and the kept command of a refused read; admin-settings WP12: measured +40 (10477 -> 10517, exact) for the one re-read of changed instructions in hosted attach and the timers from the channel confirmation; merge of main (94058895): measured 10477; admin-settings WP11 review round 2: measured +8 (8293 -> 8301, exact) for the plain-text next step of an unconfirmed restore; admin-settings WP10 review round 1: measured +10 (8283 -> 8293, exact) for the manifest rule in the snapshot reply: settings from format 7 and none below it, the digest form and the size floor; admin-settings WP10: measured +2 (8281 -> 8283, exact) for the settings member in the snapshot reply shape; lane merge of WP05 and WP08: measured 8281; admin-settings WP08 narrow check: measured +5 (8127 -> 8132, exact) for the case-sensitive store format reader; admin-settings WP08: measured +7 (8120 -> 8127, exact) for the two settings commands, their help and their handler; admin-settings WP02: measured +49 (8054 -> 8103) for the surface class of every command, the admin help list and the registry view the surface test reads; review round 1: measured +17 (8120) for the session-callable flag, the named hosted attach texts and the default help taking its classes explicitly; admin-settings WP05: measured +125 (8120 -> 8245) for the governance convert command and the repair command a refused export names; WP05 review round 1: measured +24 (8269) for ShellCommand, the one OS-aware quoting function, moved here from install; post-merge fix round 2 (agent-bus#225): measured +15 for the retired-binding cleanup on unkeyed reads and session renewal; merge of main (eecf6d30) with seat-lifecycle-resume (agent-bus#225, D109): measured 10214 (+121 over main's 10093) for resume commands and the retired-session path; agent-bus#273: measured +396 for keeping what recovers a first join until its session is saved or the join is over, following a lost join, and pinned workspace requests, and +45 for combining them with D107's scope rules (merge with main, d6-foundations); agent-bus#260 whole-diff review round 2: measured +14 for a "none" that only a new record of the same join, or one already gone, can unsettle, and the first-join rule of the pending-join check; agent-bus#260 whole-diff review: measured +41 for a "none" from the journal scan that must be stable, the journal flush before the wait file is deleted, and one read-only check of the pending join and the session; agent-bus#260 WP04 review round 1: measured +2 for the unfinished-acknowledgement lookup on any origin; agent-bus#260 WP03 review round 3: measured +1 for the status command a saving answer now gives (lead ruling, 2026-12-22); the clean-second-pass rule measured +0; round 2: measured +22 for counting every look at a record with its own real time, and the second check after an origin change; round 1: measured +31 for an observation that describes one moment, the target resolved again after each look and the answer limited to the typed command; WP03: measured +246 for the attach wait file (read, write, delete), the shared saving/needs-action decision and the local wake status answer; WP02: measured +22 for moving the journal scan out of enrollRecover into one shared function, and +83 for the two unfinished-acknowledgement lookups; review round 1: measured +38 for a file removed during the path check counting as missing, the second read after a free probe with its bounded retry, and the creation-time check of every match; round 2: measured +5 for limiting that rule to a reader's state file; agent-bus#285: measured +15 for the expired case of dropCancelledJoin, which keeps the credential and clears only the intents that are over; client-durability WP04: measured +72 for the four-step discard routine and the check for a marked record (+54), the recovered join that uses it and its stderr line (+7), the skip of an installed credential in a new join (+6) and the --discard warning in the help (+5); client-durability WP03: measured +20 for the attempt lock taken before the record is visible (-4), the flush that confirms a saved record before a resend (+17), the record check after a failed settlement (+4) and the store-save seam (+3); client-durability WP02: measured +103 for the --secret-out folder check, the durable proof save and the unchanged-store flush; agent-bus#270: measured +44 for the replay step under the attempt lock, the enrolment rule that only choice_required and state_conflict settle a refused replay, and the busy answer for a waiting caller; attach-bounds: measured +112 for channel answer files and the unsaved-answer report; next-step-commands WP05: measured +10 for the membership_changed reply, the plain-text attempt id and the enrolment skip, review round 1 +25 for the shared earlier-session check, and round 2 +1 for the stale-join intent (agent-bus#258); final review: measured +4 for the join-journal mark of an earlier session; slice 3 follow-up WP01: measured +4 for the capacity commands and help (merged with go-statusline); go-statusline WP03: measured +215 for the statusline command (agent-bus#223), +24 for the Codex R1 fixes, +7 for R2; #186 F7/F9: measured +3 for message read help and provider values; agent-bus#217: measured +2 for relates_to nesting; program-messaging WP04: measured +1 for the program read command (merge with #172); post-merge review P-1: measured +1; lane merge for WP07: WP04 retained ack; slice 3: +14 relates-to and lifecycle helpnowledgement replay +78; WP03 review R1 +2; WP03 enroll advance and terminal-intent restart +420; WP05 command-only text output +3; WP02 EnrollJoin +6; WP01 grammar +4 (all measured); prior: lead recalibration 2026-12-11: post-merge keeper fold +21 and macOS TTY fix +48 (was 7157 on 2026-12-08); #226 WP02: measured +32 for the per-conversation attach hold; commitments WP03: measured +20 (+20 over prior cap) for the six commitment commands, their help and the --relates-to prefix; merge of main (seat-lifecycle-defects, #251) into feat/commitments: measured 8054; declared-waits WP02: measured +47 (+47 over prior cap) for the five wait and event commands and stable relative deadlines; declared-waits WP06: measured +46 (+46 over prior cap) for the narrow union handling of CLI result shapes (agent-bus#244: owner, creator, end, wait subject); WP06 review cycle 1: measured +52 (+52 over prior cap) for fitting exactly one object alternative and the declared_by form check; merge of main (D105, D106, D111, D114; #258, #270, attach-bounds) into feat/waits: measured 8395 (exact); second merge of main (D115, D116; #289, #293, #294) into feat/waits: measured 8605 (exact; main's cap 8460 plus the declared-waits measured delta of +145); D6 foundations WP01: measured +11 for preserve and render received warning commands; D6 foundations WP03: measured +225 (+225 over prior cap): +110 for the remembered enrolment request file, its closed shape and the scoped command and conflict builders, +78 in enroll advance for the requested scope on every command, the scope check on each reply, full roles, the waiting choice and warnings, +37 for clearing on cancel, leave and join; D6 foundations WP03 review round 1 fixes: measured +131 (+131 over prior cap): +50 to bind the remembered request to the intent being cancelled and remove only that one, +24 for offer answers built from the offered project and role, +18 for telling a kept acknowledgement from a pending join, +39 in enroll advance and the request helpers for filtered menu choices, refused menus, the deferred record and removal that checks the conversation; D6 foundations WP03 review round 2 fixes: measured -2 (cap lowered to 8,419): the cancel mark and its directory scan are replaced by request access under the bearer-store lock and a scope-matched removal; D6 foundations WP03 review round 3 fixes: measured +27 (+27 over prior cap) for the no-default fallback at a known intent, the stale-selection check at save and the first request saved at an offer; D6 foundations WP03 final round fixes: measured +20 (+20 over prior cap) for the marker a cancel leaves in place of a cleared request and for refusing a scope conflict before a saved acknowledgement is replayed; D6 foundations WP03 named default (D107): measured +14 (+14 over prior cap) for saving the worker default as the remembered request before its join is sent, the requested scope on the acknowledgement command, and keeping a kept acknowledgement out of the join scope; D6 foundations WP03 last-named-role guard (D107, lead's final ruling): measured +74 (+74 over prior cap) for the named_role field of the remembered request, the one guard and its two-command refusal, and its calls before enrolment recovery and at every join acknowledgement (wake: measured +7 for the call at attach's first join, inside its cap); D6 foundations post-merge fix pass G-1 (D107): measured +9 (+9 over prior cap) for the same guard on the replay of a saved acknowledgement; D6 foundations whole-diff fix round D6-01 and D6-02 (D107): measured +29 (+29 over prior cap) for the named_project field and the guard comparing and naming project and role; D6 foundations fix D6-01-R1 (D107): measured +4 (+4 over prior cap) for the same guard on the scope a menu answer selects; Mission C WP12: measured +1 for the line that tells the operator a removed seat's session does not resume, above the seat add next step (lead grant m-gwmucb7ghoa86mukryhguou59c); Mission C WP06: measured +52 for the seat add command row, the client profile as an operator profile with its command rendering, and the seat-owned local directory; Mission C WP05: measured +95 (+28 in round 1, +39 in round 2, +17 in round 3, +11 in round 4 for the decided identity saved in the attempt and compared on a same-key retry) for the expected binding on an unwitnessed stop, the launch proof on a witnessed one, start's re-probe before its own absence evidence and that stop first written ready to send, the decided identity carried into a refused resume, the retirement cause and resume window read by the fenced fresh-start decision, no hosted exemption from the unknown-history refusal, and the usage refusal of autostart off a terminal seat; Mission C WP04 round 7: measured +15 for no explicit stop while the bound session is live or unknown, in the shared decision, with the reboot exception and the pinned-stop refusal; Mission C WP04 round 6: measured +6 for the replay-only dispatched attempt, the unreadable proof and the fenced restart; Mission C WP04 round 5: measured +80 for the unknown-history refusal, live adoption, the released pinned restart, the closed journal targets and the boot id refusal; Mission C WP04: measured +507 for the start decision, the attended run, launch pins, the terminal_required stderr route and the review round 1 and 2 fixes; merge of main (a4edd514) into external-signals: 11749 = 11611 + 138 (exact); land/fixes-1224, merge of #402 with its Windows fix: measured +32 (11517 -> 11549, exact); its row: #284 Windows fix (lead ruling m-zi0i3vdlulrl3cdvmfczz0359l) and its security review: measured +6 (11437 -> 11443, exact) for skipping a home the operating system can't report, never together with the account home; land/fixes-1224, merge of #399: measured +26 (11491 -> 11517, exact); its row: agent-bus#329: measured +26 (11411 -> 11437, exact) for the configure command that names a skipped terminal program (+17) and the start refusal that carries its path (+9); land/fixes-1224, merge of #398: measured +15 (11476 -> 11491, exact); its row: agent-bus#331: measured +15 (11411 -> 11426, exact) for the stop that answers could_not_check, with its stderr line, when the seat still reserves the pinned launch; #328, merge of main (its cap 11411): measured 11476 (+65, exact): +47 for the base-only profile an attended start gives the provider (the shared provider helper and read-only profile check, the preflight before the reservation, AGENT_BUS_CLIENT_DIR in the provider environment with inherited entries dropped), +8 from the security review for the absolute attended profile, the seat a resumed session may name, another seat's sessions dropped from a launch profile and inherited variables that carry the operator bearer or name its store, and +10 for matching the store path in either separator and any letter case on Windows; external-signals WP07: measured +200 (11411 -> 11611, exact) for the four signal commands: +168 for signal.go (emit with its bounded retry of one stamped report, and the status table) and +32 in the command table, grammar, help text, result shapes and the issue path shared with identity issue; seat-restart-01MAGJTN scoped re-review, N1 stderr part (lead task after m-esnyy0w3ys45nz3ggrsbdak9gl): measured 11411 (+20 over prior cap, exact) for the one helper that names the launch profile and the full register command, used by the server-recover answer and by the launch account check; seat-restart-01MAGJTN post-merge review finding 1 (lead ruling m-esnyy0w3ys45nz3ggrsbdak9gl): measured 11391 (+62 over prior cap, exact) for checking the launch account's agent before a fresh start replaces the conversation, and the recover refusal with the register command when it is not a named agent; merge of main (b086c2c3) into feat/seat-restart (seat-restart-01MAGJTN, d770006b): measured 11329, over both sides (main 11315, mission 10996): main plus the mission's own +14 for start --seat following the server's disposition, +0 for the merge; admin-settings fix round 1 (whole-diff review): measured +34 (11281 -> 11315, exact) for the full-role members hosted attach passes through by an allowlist (+14), the status probe that also returns the store generation (+18) and the maintain cadence sentinel (+2); merge of main (0e6b638b): measured 11281, mission C's +4 for F13; merge of mission C (84d73e25) into lane-m: measured 11277 (lane-m 10528, mission C 10978); admin-settings WP12 review round 1: measured +11 (10517 -> 10528, exact) for the kept attach mode and the kept command of a refused read; admin-settings WP12: measured +40 (10477 -> 10517, exact) for the one re-read of changed instructions in hosted attach and the timers from the channel confirmation; merge of main (94058895): measured 10477; admin-settings WP11 review round 2: measured +8 (8293 -> 8301, exact) for the plain-text next step of an unconfirmed restore; admin-settings WP10 review round 1: measured +10 (8283 -> 8293, exact) for the manifest rule in the snapshot reply: settings from format 7 and none below it, the digest form and the size floor; admin-settings WP10: measured +2 (8281 -> 8283, exact) for the settings member in the snapshot reply shape; lane merge of WP05 and WP08: measured 8281; admin-settings WP08 narrow check: measured +5 (8127 -> 8132, exact) for the case-sensitive store format reader; admin-settings WP08: measured +7 (8120 -> 8127, exact) for the two settings commands, their help and their handler; admin-settings WP02: measured +49 (8054 -> 8103) for the surface class of every command, the admin help list and the registry view the surface test reads; review round 1: measured +17 (8120) for the session-callable flag, the named hosted attach texts and the default help taking its classes explicitly; admin-settings WP05: measured +125 (8120 -> 8245) for the governance convert command and the repair command a refused export names; WP05 review round 1: measured +24 (8269) for ShellCommand, the one OS-aware quoting function, moved here from install; post-merge fix round 2 (agent-bus#225): measured +15 for the retired-binding cleanup on unkeyed reads and session renewal; merge of main (eecf6d30) with seat-lifecycle-resume (agent-bus#225, D109): measured 10214 (+121 over main's 10093) for resume commands and the retired-session path; agent-bus#273: measured +396 for keeping what recovers a first join until its session is saved or the join is over, following a lost join, and pinned workspace requests, and +45 for combining them with D107's scope rules (merge with main, d6-foundations); agent-bus#260 whole-diff review round 2: measured +14 for a "none" that only a new record of the same join, or one already gone, can unsettle, and the first-join rule of the pending-join check; agent-bus#260 whole-diff review: measured +41 for a "none" from the journal scan that must be stable, the journal flush before the wait file is deleted, and one read-only check of the pending join and the session; agent-bus#260 WP04 review round 1: measured +2 for the unfinished-acknowledgement lookup on any origin; agent-bus#260 WP03 review round 3: measured +1 for the status command a saving answer now gives (lead ruling, 2026-12-22); the clean-second-pass rule measured +0; round 2: measured +22 for counting every look at a record with its own real time, and the second check after an origin change; round 1: measured +31 for an observation that describes one moment, the target resolved again after each look and the answer limited to the typed command; WP03: measured +246 for the attach wait file (read, write, delete), the shared saving/needs-action decision and the local wake status answer; WP02: measured +22 for moving the journal scan out of enrollRecover into one shared function, and +83 for the two unfinished-acknowledgement lookups; review round 1: measured +38 for a file removed during the path check counting as missing, the second read after a free probe with its bounded retry, and the creation-time check of every match; round 2: measured +5 for limiting that rule to a reader's state file; agent-bus#285: measured +15 for the expired case of dropCancelledJoin, which keeps the credential and clears only the intents that are over; client-durability WP04: measured +72 for the four-step discard routine and the check for a marked record (+54), the recovered join that uses it and its stderr line (+7), the skip of an installed credential in a new join (+6) and the --discard warning in the help (+5); client-durability WP03: measured +20 for the attempt lock taken before the record is visible (-4), the flush that confirms a saved record before a resend (+17), the record check after a failed settlement (+4) and the store-save seam (+3); client-durability WP02: measured +103 for the --secret-out folder check, the durable proof save and the unchanged-store flush; agent-bus#270: measured +44 for the replay step under the attempt lock, the enrolment rule that only choice_required and state_conflict settle a refused replay, and the busy answer for a waiting caller; attach-bounds: measured +112 for channel answer files and the unsaved-answer report; next-step-commands WP05: measured +10 for the membership_changed reply, the plain-text attempt id and the enrolment skip, review round 1 +25 for the shared earlier-session check, and round 2 +1 for the stale-join intent (agent-bus#258); final review: measured +4 for the join-journal mark of an earlier session; slice 3 follow-up WP01: measured +4 for the capacity commands and help (merged with go-statusline); go-statusline WP03: measured +215 for the statusline command (agent-bus#223), +24 for the Codex R1 fixes, +7 for R2; #186 F7/F9: measured +3 for message read help and provider values; agent-bus#217: measured +2 for relates_to nesting; program-messaging WP04: measured +1 for the program read command (merge with #172); post-merge review P-1: measured +1; lane merge for WP07: WP04 retained ack; slice 3: +14 relates-to and lifecycle helpnowledgement replay +78; WP03 review R1 +2; WP03 enroll advance and terminal-intent restart +420; WP05 command-only text output +3; WP02 EnrollJoin +6; WP01 grammar +4 (all measured); prior: lead recalibration 2026-12-11: post-merge keeper fold +21 and macOS TTY fix +48 (was 7157 on 2026-12-08); #226 WP02: measured +32 for the per-conversation attach hold; commitments WP03: measured +20 (+20 over prior cap) for the six commitment commands, their help and the --relates-to prefix; merge of main (seat-lifecycle-defects, #251) into feat/commitments: measured 8054; declared-waits WP02: measured +47 (+47 over prior cap) for the five wait and event commands and stable relative deadlines; declared-waits WP06: measured +46 (+46 over prior cap) for the narrow union handling of CLI result shapes (agent-bus#244: owner, creator, end, wait subject); WP06 review cycle 1: measured +52 (+52 over prior cap) for fitting exactly one object alternative and the declared_by form check; merge of main (D105, D106, D111, D114; #258, #270, attach-bounds) into feat/waits: measured 8395 (exact); second merge of main (D115, D116; #289, #293, #294) into feat/waits: measured 8605 (exact; main's cap 8460 plus the declared-waits measured delta of +145); D6 foundations WP01: measured +11 for preserve and render received warning commands; D6 foundations WP03: measured +225 (+225 over prior cap): +110 for the remembered enrolment request file, its closed shape and the scoped command and conflict builders, +78 in enroll advance for the requested scope on every command, the scope check on each reply, full roles, the waiting choice and warnings, +37 for clearing on cancel, leave and join; D6 foundations WP03 review round 1 fixes: measured +131 (+131 over prior cap): +50 to bind the remembered request to the intent being cancelled and remove only that one, +24 for offer answers built from the offered project and role, +18 for telling a kept acknowledgement from a pending join, +39 in enroll advance and the request helpers for filtered menu choices, refused menus, the deferred record and removal that checks the conversation; D6 foundations WP03 review round 2 fixes: measured -2 (cap lowered to 8,419): the cancel mark and its directory scan are replaced by request access under the bearer-store lock and a scope-matched removal; D6 foundations WP03 review round 3 fixes: measured +27 (+27 over prior cap) for the no-default fallback at a known intent, the stale-selection check at save and the first request saved at an offer; D6 foundations WP03 final round fixes: measured +20 (+20 over prior cap) for the marker a cancel leaves in place of a cleared request and for refusing a scope conflict before a saved acknowledgement is replayed; D6 foundations WP03 named default (D107): measured +14 (+14 over prior cap) for saving the worker default as the remembered request before its join is sent, the requested scope on the acknowledgement command, and keeping a kept acknowledgement out of the join scope; D6 foundations WP03 last-named-role guard (D107, lead's final ruling): measured +74 (+74 over prior cap) for the named_role field of the remembered request, the one guard and its two-command refusal, and its calls before enrolment recovery and at every join acknowledgement (wake: measured +7 for the call at attach's first join, inside its cap); D6 foundations post-merge fix pass G-1 (D107): measured +9 (+9 over prior cap) for the same guard on the replay of a saved acknowledgement; D6 foundations whole-diff fix round D6-01 and D6-02 (D107): measured +29 (+29 over prior cap) for the named_project field and the guard comparing and naming project and role; D6 foundations fix D6-01-R1 (D107): measured +4 (+4 over prior cap) for the same guard on the scope a menu answer selects; Mission C WP12: measured +1 for the line that tells the operator a removed seat's session does not resume, above the seat add next step (lead grant m-gwmucb7ghoa86mukryhguou59c); Mission C WP06: measured +52 for the seat add command row, the client profile as an operator profile with its command rendering, and the seat-owned local directory; Mission C WP05: measured +95 (+28 in round 1, +39 in round 2, +17 in round 3, +11 in round 4 for the decided identity saved in the attempt and compared on a same-key retry) for the expected binding on an unwitnessed stop, the launch proof on a witnessed one, start's re-probe before its own absence evidence and that stop first written ready to send, the decided identity carried into a refused resume, the retirement cause and resume window read by the fenced fresh-start decision, no hosted exemption from the unknown-history refusal, and the usage refusal of autostart off a terminal seat; Mission C WP04 round 7: measured +15 for no explicit stop while the bound session is live or unknown, in the shared decision, with the reboot exception and the pinned-stop refusal; Mission C WP04 round 6: measured +6 for the replay-only dispatched attempt, the unreadable proof and the fenced restart; Mission C WP04 round 5: measured +80 for the unknown-history refusal, live adoption, the released pinned restart, the closed journal targets and the boot id refusal; Mission C WP04: measured +507 for the start decision, the attended run, launch pins, the terminal_required stderr route and the review round 1 and 2 fixes
	{"transport", 749, []string{hostedTransport}},                                         // WP05: measured +13 for decoding the thread archive state
	{"t3double", 583, []string{hostedDouble}},                                             // WP05: measured +4 for archived-thread projection fixtures
	{"service", 2399, []string{"internal/service"}},                                       // merge of main e2480f8c (#417) into seat-autostart-01MAK5TT: measured 2399 (exact; main 2140, +259: the autostart service kind); lead ruling 2026-12-02: 6c measured + ~3% (2,069)
	{"launcher", 1543, []string{"internal/launcher"}},                                     // join-from-session-01MAMWND WP03: measured +213 (1330 -> 1543, exact) for the plain `agent-bus claude` start: the argv planner with its value table, the attached argv and the environment rule (plain.go, +187), and the process replace on Linux and macOS and the spawn-and-wait on Windows (+9 and +17); the plan estimated about +180, and the difference is the one path lookup shared by both platforms and the comments that name the contract and the source of the value table; merge of main e2480f8c (#417) into seat-autostart-01MAK5TT: measured 1330 (exact; main 1323, +7: the consent outcome); merge of main a4edd514 (land/fixes-1224, launcher 1313) into feat/seat-questions: measured 1323 over both sides (main 1313, mission +10), exact; seat-questions-01MAK6B2 WP04: measured +10 (exact) for seat attach and the D126 start --new (the attach argv the printed command is rendered from); seat-restart-01MAGJTN post-merge review finding 1 (lead ruling m-esnyy0w3ys45nz3ggrsbdak9gl): measured 1237 (+3, exact) for the named agents on the child input; merge of mission C (84d73e25) into lane-m: measured 1234 (lane-m 800, mission C 1234); WP05: ProviderArgs extraction, measured +3; Mission C WP07: measured +112 for tmux consent (consent.go; +27 in review round 1, +4 in round 2); Mission C WP04 round 6: measured +8 for the boot id format check; Mission C WP04 round 5: measured -2 for the exact macOS boot id; Mission C WP04: measured +316 for Foreground, provider process identity, the verified stop and the terminal test
	{"install", 11497, []string{"internal/install"}},                                      // operator-join-form-01MAQW4B WP07 review round 2: measured +21 (11476 -> 11497, exact) in codexconfig.go: the legacy entry needs -m agent_bus.cli among Python's own options, the program name follows the host's rules, and a line with four quotes in a row is refused; operator-join-form-01MAQW4B WP07 review round 1: measured +80 (11396 -> 11476, exact) in codexconfig.go: multi-line strings followed through the whole file so their text is never read as the entry, names written with an escape or as a quoted string and tables or keys given twice refused, ownership by the agent-bus executable and the Python invocation in argument order, the backup published through an owner-only directory handle under a name never replaced, and the mode compared before the write; operator-join-form-01MAQW4B WP07: measured +486 (10910 -> 11396, exact) for the Codex server entry of install configure --agents (D134): codexconfig.go (+465, of which 14 are the resolver of the T035 commit: the Codex home resolver, the line scanner that finds the mcp_servers.agent-bus entry with no TOML library and refuses every form it is not sure of, the classification into the installer's own, the legacy Python-bus and a foreign entry, the renderer that keeps the operator's approval_mode values, the whole-file backup, the atomic write that keeps the mode, the re-read before the write and the readback through codex) and its wiring in agentskills.go (+21). The plan estimated +160; the scanner's refusals and the single-line string and array readers are the difference; join-from-session final review fix 2: measured +4 (10906 -> 10910, exact) in agentskills.go: the registration hand-back names the provider the run itself would register (codex on a Codex-only install); join-from-session-01MAMWND WP06 review round 2: measured +21 (10885 -> 10906, exact) in agentskills.go: the final SKILL.md entry is looked at again just before the replace, so a link, another non-regular entry or an unreadable file is refused and left alone, and that late refusal carries the command to run again; join-from-session-01MAMWND WP06 review round 1: measured +32 (10853 -> 10885, exact): the re-read of each target after the registration, so an edited rc file is refused and an edited skill is backed up as it is now (alias.go +16, agentskills.go +16), with a same-name backup of other bytes refused instead of replaced; join-from-session-01MAMWND WP06: measured +383 (10470 -> 10853, exact) for install configure --agents: agentskills.go (the option grammar, the skill targets with their containment and overlap checks, the existing-file compare, the verified backups under the client state directory, the registration hand-off and the response data; +237), alias.go (the two-step quoted line, the rc file by shell, the one marked block; +125) and the wiring in configure.go (+21); join-from-session-01MAMWND WP02: measured +48 (10422 -> 10470, exact) for skills.go: the three embedded skill sources and renderSkill, which puts the frontmatter, the header (hat, origin, executable), the shared text and the provider section in D91's order with stable bytes; merge of main (2231fcd0) into external-signals: 10422 = 10322 + 100 (exact); merge of main e2480f8c (#417) into seat-autostart-01MAK5TT: measured 10402 (exact; main 10302, +100: the autostart enable and disable handler); merge of main (a4edd514) into external-signals: 10322 = 10308 + 14 (exact); agent-bus#329: measured +14 (10288 -> 10302, exact) for seat add resolving the terminal program as the start does; external-signals WP02 review round 1: measured +20 (10288 -> 10308, exact) for a store between the settings format and the current one: its snapshot restored with its own settings, its settings checked before an update stops it, and settings init writing beside it; admin-settings fix round 1 (whole-diff review): measured +20 (10268 -> 10288, exact) for the rollback refusal that a running controller's stamp proves before anything is stopped; merge of main (0e6b638b): measured 10268, mission C's +11 for F2 and F14; merge of mission C (84d73e25) into lane-m: measured 10257 (lane-m 9778, mission C 9012); admin-settings WP11 review round 2: measured -5 (9783 -> 9778, exact), the empty-file case moved to storage; admin-settings WP11 review round 1: measured +32 (9751 -> 9783, exact) for settings never replaced in place, the settings digest carried from its source, the second directory sync after the record is cleared, the abort when the original store cannot be prepared, the record read when the lock is held, and the stage name rule; admin-settings WP11: measured +909 (8842 -> 9751, exact) for the restore behind a durable record: the stage, the record, resume and finish, the rebuild of a damaged stage, the settings and store backups, a pre-cutover snapshot migrated in the stage, a pre-cutover live store read with its own format, and the blocked commands; admin-settings WP09 review round 1: measured +12 (8830 -> 8842, exact) for the settings check before each stop of a resumed update and the migration refusal kept with the migrated step; admin-settings WP09: measured +102 (8728 -> 8830, exact) for the migration refusal and superseded files an update reports, and the settings check before it stops a controller; lane merge of WP05 and WP08: measured 8728; admin-settings WP08 review round 2: measured +21 (8727 -> 8748, exact) for the way out a busy format check names; WP08 review round 1: measured +33 (8694 -> 8727, exact) for the store format asked of a running controller, the repair root and the settings rollback that removes only its own bytes; WP08: measured +161 (8533 -> 8694, exact) for the settings init and check commands, the defaults on a new root and the validation before start; admin-settings WP05 review round 1: measured -20 (8513), ShellCommand moved to cli; seat-lifecycle WP09: measured +110 (lane-j merge: cap set to the measured 8533) (incl. review r1 bound lookup) for the D101 launch print workspace source and wake-config workspace; 4d: min(main cap 8,240 + 4d 229, floor(8,258 x 1.03)); includes the 10-line tag-only restore hook; Mission C WP06: measured +479 for seat add (resolve, checkpoint under the provision lock, the two keyed seat writes, the staged and marked clone, the launch line), the seat-owned wake file and the launch print workspace_mismatch
	{"wake", 4018, []string{"internal/wake"}},                                             // operator-join-form-01MAQW4B WP08 lean audit: measured -4 (4022 -> 4018, exact) in joinform.go: the join tools' `joined` hook had no production caller (WP06 review F6; Codex mode binds through its own client wrapper) and is removed with its nil check; every row was re-measured on the integrated branch and equals its count; operator-join-form-01MAQW4B WP06 review round 2: measured -7 (4029 -> 4022, exact) in codex.go: the binding is made again on every admitted call from the saved entry, so the bound-session id and its mutex are gone; operator-join-form-01MAQW4B WP06 review cycle 1: measured +19 (4010 -> 4029, exact) in codex.go: a joined result binds the server before it is returned and a refused binding goes to the join's caller, and a call rebinds when the saved session of the fixed thread changed; operator-join-form-01MAQW4B WP06: measured +214 (3796 -> 4010, exact): codex.go (+211) for the Codex server mode (the thread-id identity gate in front of the peer, the lazy conversation lock, binding a saved session before a call runs, the server loop with no supervisor) and its hand-off in attach.go (+3); the plan estimated about +80 to +120, and the difference is the gate reading stdin ahead of the peer so that tools.go and mcp.go stay unedited (about +30), and the rewrite of enrolment's Claude channel boundary to hand_polling, which enrolment does not produce itself (about +15, R2-3a); operator-join-form-01MAQW4B WP05: measured +278 (3518 -> 3796, exact): joinform.go (+275) for join_form and join_acknowledge (the form, the commit point, the scoped advance and its boundary mapping, the accepted pair), and the dispatch and wiring in tools.go (+1) and attach.go (+2); the plan estimated about +170, and the difference is the later rulings: an offer for the accepted pair is accepted inside the call and another scope's pending join returns its cancel command (R2-8), the accepted pair holds the intent and follows re-presented instructions (R2-3a, T-8), and an open form is bounded; operator-join-form-01MAQW4B WP04 rulings: measured +3 (3515 -> 3518, exact) in seat_questions.go: a relayed seat question keeps the bus's own number (D110); operator-join-form-01MAQW4B WP04: measured +11 (3504 -> 3515, exact) in seat_questions.go and supervisor.go: the wake menu and the seat questions number only choices with a command, show a status entry and a full role without number or tag, and keep who runs an operator's command (D134, agent-bus#430 items 1 and 2); operator-join-form-01MAQW4B WP03: measured +124 (3380 -> 3504, exact) in mcp.go: outbound MCP requests with their pending registry, the response and notifications/cancelled branches of the reader, the per-call cancel registry and the form capability read at initialize (D6; the plan estimated about 80, the rest is the comments that state the shared-pointer and lock rules); operator-join-form-01MAQW4B WP01: measured +11 (3369 -> 3380, exact) in tools.go: the two join tool descriptors, the optional title and annotations descriptor members, their two schema definitions and the interim join_form_unavailable hold (D134); agent-bus#428: measured +39 (3330 -> 3369, exact): the launcher's attach form --wait-for-join in attachArgs, the supervisor's wait for the session the operator's /agent-bus run saves (no join, no notification), and a terminal report without the bus's join or enrol command; merge of main (e2480f8c) into external-signals: 3330 = 3268 + 62 (exact); seat-questions-01MAK6B2 WP05: measured +62 (3227 -> 3289, exact) for the seat questions relay: the new seat_questions.go with the per-binding reader and the one numbered choice renderer with the operator line (+67), the reader's start and stop in live (+3), and the join menu and the continuity approval moved onto that renderer (-8); the plan estimated +52, and the difference is the new file's header and the reply shape; external-signals WP08: measured +41 (3227 -> 3268, exact) for keeping the signal of an alert from the inbox read, checking every word of it, and naming the newest pending signal of each type on a line before the hint; merge of main (d72f2455, with agent-bus#364) into feat/seat-restart (seat-restart-01MAGJTN): measured 3227, over both sides (main 3199, branch 3195): main's +32 for agent-bus#363 on the branch's count, +0 for the merge; merge of main (b086c2c3) into feat/seat-restart (d770006b): measured 3195 (main 3167, mission 3139), main plus the mission's own +28 for the launch-bound join first on an unredeemed reservation; agent-bus#363: measured +32 for the long poll that replaces the heartbeat sleep of a non-empty inbox; merge of mission C (84d73e25) into lane-m: measured 3167 (lane-m 3152, mission C 3111); merge of main (94058895): measured 3152; lane merge of WP05 and WP08: measured 2652; admin-settings WP05: measured +56 (2596 -> 2652) for leaving operator-only and admin-only envelope clauses out of what the MCP tools advertise; merge of main (94058895, with mission B) with mission C format 6: measured 3096; Mission C WP01 (D110); WP12 reconciles. merge of main into seat-lifecycle: measured 2596; merge of main (eecf6d30) with seat-lifecycle-resume (agent-bus#225, D109): measured 3092 (+36 over main's 3056) for the terminal command passed through from the bus; attach waits for its running tool calls: measured +31; agent-bus#260 whole-diff review round 2: measured +2 for ending the wait when the read before the expiry report or the notification finds the pending join gone; agent-bus#260 whole-diff review: measured +10 for the read of the conversation before a terminal exit of join, the pending join checked during the wait, and a wait file kept when its deletion is not confirmed; agent-bus#260 WP04 review round 1: measured -10, one rule settles the wait file at start-up and at the end of a wait; WP04: measured +361 for the wait on an unfinished acknowledgement (D113); attach-bounds: measured +1 for the merge with next-step-commands; attach-bounds WP03: measured +36 for answer reporting; attach-bounds WP02: measured +27 for the provider handshake bound; merge of main into seat-lifecycle: measured 2596; seat-lifecycle post-merge review F2: measured +11 (2583 -> 2594; +8 in round 2 to keep an accepted prompt's handle) for the bounded confirmation prompt; lane-j merge: measured 2583 (WP07 then WP08); seat-lifecycle WP08: measured +91 (2492 -> 2583, +20 in review round 1 for the bounded writer wait and saved-receipt notice) for the D100 terminal report, the saved-receipt exit and the D99 stale wake reminders; seat-lifecycle WP07: measured +90 (2402 -> 2492, +16 in review round 1 for the binding-long poller) for process-scoped confirmation (AD-9) and expiry-driven worker restart (AD-10); program-messaging WP05: measured +124 for program wake events and output-armed replies (2370 after post-merge fixes); prior #143: min(2288, 2214 * 103 / 100); attach-bounds review: measured +1 for the unsaved-answer report; D6 foundations post-merge fix pass W04-2 (D107): measured +3 (+1 over prior cap) for the wake menu title when the only choice has no command; Mission C WP03: measured +15 for repo pointers in the attach instructions notification
}

var excluded = []string{
	"internal/storage/stoppedstore", "internal/storage/storagetest", "internal/contract/shapetest", "internal/buildgate", "internal/e2e",
	"internal/adminsettings/settingstest",
}

func moduleRoot(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("go.mod not found")
		}
		dir = parent
	}
}

func countLines(root, dir string, skip []string) (int, error) {
	tree := os.DirFS(root)
	lines := 0
	err := fs.WalkDir(tree, dir, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			if slices.Contains(skip, path) || dir == hostedTransport && path == hostedDouble {
				return fs.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		data, err := fs.ReadFile(tree, path)
		if err != nil {
			return err
		}
		lines += bytes.Count(data, []byte{'\n'})
		if len(data) != 0 && data[len(data)-1] != '\n' {
			lines++
		}
		return nil
	})
	return lines, err
}

func checkBudget(name string, lines, max int) error {
	if lines > max {
		return fmt.Errorf("%s: %d lines exceeds budget %d", name, lines, max)
	}
	return nil
}

func TestSizeGate(t *testing.T) {
	root := moduleRoot(t)
	t.Logf("%-14s %6s %6s", "component", "lines", "limit")
	total := 0
	for _, b := range budgets {
		count := 0
		for _, dir := range b.dirs {
			n, err := countLines(root, dir, excluded)
			if err != nil {
				t.Fatal(err)
			}
			count += n
		}
		t.Logf("%-14s %6d %6d", b.name, count, b.max)
		if b.name == "contract" || b.name == "launcher" {
			if count != b.max {
				t.Errorf("%s: %d lines differs from exact budget %d", b.name, count, b.max)
			}
		} else if err := checkBudget(b.name, count, b.max); err != nil {
			t.Error(err)
		}
		total += count
	}
	// Kent 2026-12-01: total tracking-only. The total is reported, not gated;
	// the component budgets above remain the gates.
	t.Logf("%-14s %6d (tracking only)", "total", total)
	for _, dir := range excluded {
		n, err := countLines(root, dir, nil)
		if os.IsNotExist(err) {
			t.Logf("excluded %-32s %6d", dir, 0)
			continue
		}
		if err != nil {
			t.Fatal(err)
		}
		t.Logf("excluded %-32s %6d", dir, n)
	}
}

func runGo(t *testing.T, root string, args ...string) []byte {
	t.Helper()
	cmd := exec.Command("go", args...)
	cmd.Dir = root
	out, err := cmd.Output()
	if err != nil {
		if exit, ok := err.(*exec.ExitError); ok {
			t.Fatalf("go %v: %v\n%s", args, err, exit.Stderr)
		}
		t.Fatalf("go %v: %v", args, err)
	}
	return out
}

func checkModules(info []byte, native bool) error {
	var deps []string
	scanner := bufio.NewScanner(bytes.NewReader(info))
	for scanner.Scan() {
		fields := strings.Fields(scanner.Text())
		if len(fields) >= 2 && fields[0] == "dep" {
			deps = append(deps, fields[1])
		}
	}
	if err := scanner.Err(); err != nil {
		return err
	}
	want := []string{"go.etcd.io/bbolt", "golang.org/x/sys"}
	if native {
		want = append([]string{"github.com/coder/websocket"}, want...)
	}
	slices.Sort(deps)
	if !slices.Equal(deps, want) {
		return fmt.Errorf("linked modules = %v, want %v", deps, want)
	}
	return nil
}

func TestLinkedModules(t *testing.T) {
	root := moduleRoot(t)
	bin := filepath.Join(t.TempDir(), "agent-bus")
	if runtime.GOOS == "windows" {
		bin += ".exe"
	}
	runGo(t, root, "build", "-o", bin, "./cmd/agent-bus")
	if err := checkModules(runGo(t, root, "version", "-m", bin), runtime.GOOS == "linux" || runtime.GOOS == "darwin"); err != nil {
		t.Fatal(err)
	}
}

const module = "github.com/kentonium3/agent-bus/"

var allowedEdges = map[string][]string{
	"internal/contract":                   {embeddedContracts},
	"internal/core":                       {"internal/contract"},
	"internal/adminsettings":              {"internal/contract", "internal/core", "internal/platform"},
	"internal/adminsettings/settingstest": {"internal/adminsettings", "internal/core"},
	"internal/storage":                    {"internal/contract", "internal/platform", "internal/storage/keylayout"},
	"internal/storage/migrate": {"internal/storage", "internal/contract", "internal/platform",
		"internal/adminsettings", // Admin-settings WP09: the 6 to 7 step writes the settings file.
		"internal/identity", "internal/governance", "internal/membership", "internal/messaging", "internal/roster", "internal/manager", "internal/status"},
	"internal/api/op": {"internal/core", "internal/storage", "internal/contract"},
	"internal/api": {"internal/api/op", "internal/storage/migrate", "internal/core", "internal/storage", "internal/contract", "internal/platform", "internal/adminsettings",
		"internal/identity", "internal/governance", "internal/membership", "internal/messaging", "internal/roster", "internal/manager", "internal/status"},
	"internal/cli":      {"internal/core", "internal/contract", "internal/platform", "internal/launcher", "internal/wake/instructions", embeddedContracts},
	"internal/install":  {"internal/storage", "internal/storage/migrate", "internal/identity", "internal/cli", "internal/launcher", "internal/platform", "internal/contract", "internal/service", "internal/adminsettings"},
	"internal/service":  {"internal/cli", "internal/storage", "internal/platform", "internal/contract"},
	"internal/launcher": {"internal/contract"},
	"internal/wake":     {"internal/cli", "internal/launcher", "internal/contract", "internal/wake/instructions"},
	"cmd/agent-bus":     {"internal/api", "internal/cli", "internal/install", "internal/wake"},
}

var serverComponents = []string{
	"internal/identity", "internal/governance", "internal/membership", "internal/messaging",
	"internal/roster", "internal/manager", "internal/status",
}

var serverEdges = []string{"internal/core", "internal/storage", "internal/contract", "internal/platform", "internal/api/op", "internal/governance/admission"}

var forbidden = []string{
	"internal/storage/stoppedstore", "internal/storage/storagetest", "internal/contracttest", "internal/schemacheck",
	"internal/hygiene", "internal/contract/shapetest", "internal/buildgate", "internal/e2e", "internal/adminsettings/settingstest",
}

type listedPackage struct {
	ImportPath, Dir                              string
	GoFiles, CgoFiles, TestGoFiles, XTestGoFiles []string
	Imports                                      []string
	Module                                       *struct{ Path string }
}

func isUnder(path, dir string) bool { return path == dir || strings.HasPrefix(path, dir+"/") }

func checkDependency(pkg listedPackage) error {
	for _, dir := range forbidden {
		if isUnder(pkg.ImportPath, module+dir) {
			return fmt.Errorf("forbidden product dependency %s", pkg.ImportPath)
		}
	}
	if pkg.Module != nil && strings.Contains(strings.ToLower(pkg.Module.Path), "jsonschema") {
		return fmt.Errorf("forbidden product module %s", pkg.Module.Path)
	}
	return nil
}

func checkEdges(pkg listedPackage) error { return checkBuiltEdges(pkg, "") }
func checkBuiltEdges(pkg listedPackage, tag string) error {
	from, ok := strings.CutPrefix(pkg.ImportPath, module)
	if !ok {
		return nil
	}
	allowed := allowedEdges[from]
	if slices.Contains(serverComponents, from) {
		allowed = serverEdges
	}
	if from == "internal/governance" {
		// Governance alone holds the settings value and serves it to the others (admin settings AD-1).
		allowed = append(slices.Clone(allowed), "internal/adminsettings")
	}
	for _, path := range pkg.Imports {
		to, internal := strings.CutPrefix(path, module)
		if internal && !slices.Contains(allowed, to) && !(tag == "contractclock" && (from == "cmd/agent-bus" && to == clock ||
			from == clock && (to == "internal/api" || to == "internal/platform" || to == "internal/wake"))) && !(from == "internal/cli" && to == hostedTransport && slices.Contains(pkg.GoFiles, "hosted_create_integration.go")) {
			if from == "internal/platform" && to == "internal/contract" {
				if err := checkPlatformStubImport(pkg, path); err != nil {
					return err
				}
				continue
			}
			return fmt.Errorf("forbidden import edge %s -> %s", from, to)
		}
	}
	return nil
}

// WP02's disposable platform stub returns the shared ErrNotBuilt sentinel.
// Every other platform source is subject to the production edge table.
func checkPlatformStubImport(pkg listedPackage, path string) error {
	found := false
	for _, name := range slices.Concat(pkg.GoFiles, pkg.CgoFiles) {
		file, err := parser.ParseFile(token.NewFileSet(), filepath.Join(pkg.Dir, name), nil, parser.ImportsOnly)
		if err != nil {
			return err
		}
		for _, imported := range file.Imports {
			importPath, _ := strconv.Unquote(imported.Path.Value)
			if importPath != path {
				continue
			}
			if name != "stub_wp02.go" {
				return fmt.Errorf("forbidden import edge internal/platform -> internal/contract from %s", name)
			}
			found = true
		}
	}
	if !found {
		return fmt.Errorf("forbidden import edge internal/platform -> internal/contract")
	}
	return nil
}

func checkListed(t *testing.T, out []byte, check func(listedPackage) error) {
	t.Helper()
	decoder := json.NewDecoder(bytes.NewReader(out))
	for {
		var pkg listedPackage
		err := decoder.Decode(&pkg)
		if err == io.EOF {
			return
		}
		if err != nil {
			t.Fatal(err)
		}
		if err := check(pkg); err != nil {
			t.Error(err)
		}
	}
}

func TestImportGraph(t *testing.T) {
	root := moduleRoot(t)
	checkListed(t, runGo(t, root, "list", "-deps", "-json", "./cmd/agent-bus"), checkDependency)
	// Independently list every component, including ones not yet used by the skeleton.
	patterns := []string{"./cmd/agent-bus"}
	for _, b := range budgets {
		for _, dir := range b.dirs {
			if isUnder(dir, "internal") && !isUnder(dir, hostedTransport) {
				patterns = append(patterns, "./"+dir+"/...")
			}
		}
	}
	checkListed(t, runGo(t, root, append([]string{"list", "-json"}, patterns...)...), func(pkg listedPackage) error {
		path := strings.TrimPrefix(pkg.ImportPath, module)
		if slices.ContainsFunc(forbidden, func(dir string) bool { return isUnder(path, dir) }) {
			return nil
		}
		if err := checkDependency(pkg); err != nil {
			return err
		}
		for _, path := range pkg.Imports {
			if err := checkDependency(listedPackage{ImportPath: path}); err != nil {
				return err
			}
		}
		return checkEdges(pkg)
	})
}

func TestHostedIntegrationIsolation(t *testing.T) {
	root, native := moduleRoot(t), runtime.GOOS == "linux" || runtime.GOOS == "darwin"
	runGo(t, root, "build", "-mod=readonly", "-tags=hostedintegration", "-o", filepath.Join(t.TempDir(), "agent-bus"), "./cmd/agent-bus")
	for _, tag := range []string{"", "contractclock", "hostedintegration"} {
		tagged := tag == "hostedintegration" && native
		sources := map[string][]string{
			"cmd/agent-bus": {"hosted_attach_integration.go"},
			"internal/cli": {"hosted_attach_integration.go", "hosted_closeout_integration.go", "hosted_create_integration.go",
				"hosted_preallow_integration.go", "hosted_resume_integration.go"},
			"internal/install":    {"t3_pairing_integration.go"},
			"internal/membership": {"hosted_attach_integration.go", "hosted_closeout_integration.go"},
			hostedTransport:       {"create.go", "discovery.go", "dispatch.go", "exchange.go", "rpc.go", "stop.go"},
		}
		checkListed(t, runGo(t, root, "list", "-mod=readonly", "-deps", "-json", "-tags="+tag, "./cmd/agent-bus"), func(pkg listedPackage) error {
			path := strings.TrimPrefix(pkg.ImportPath, module)
			if isUnder(path, hostedDouble) || !native && (isUnder(path, hostedTransport) || isUnder(path, "github.com/coder/websocket")) {
				t.Errorf("unexpected hosted dependency in %s with tags %q", path, tag)
			}
			for _, file := range sources[path] {
				if slices.Contains(pkg.GoFiles, file) != native {
					t.Errorf("unexpected selection of %s in %s with tags %q", file, path, tag)
				}
			}
			delete(sources, path)
			switch path {
			case "cmd/agent-bus":
				if slices.Contains(pkg.TestGoFiles, "hosted_create_test.go") != tagged {
					t.Errorf("unexpected hosted worker selection with tags %q", tag)
				}
			case "internal/install":
				if slices.Contains(pkg.GoFiles, "restore_hostedintegration.go") != tagged {
					t.Errorf("unexpected restore checkpoint selection with tags %q", tag)
				}
			case hostedTransport:
				if slices.Contains(pkg.GoFiles, "launch_hooks_hostedintegration.go") != tagged ||
					slices.Contains(pkg.GoFiles, "launch_hooks_shipped.go") != (native && !tagged) {
					t.Errorf("unexpected hosted crash callback selection with tags %q", tag)
				}
			case "internal/membership", "internal/cli":
				if slices.Contains(pkg.TestGoFiles, "hosted_attach_integration_test.go") != tagged ||
					path == "internal/membership" && slices.Contains(pkg.TestGoFiles, "hosted_closeout_integration_test.go") != tagged ||
					path == "internal/cli" && (slices.Contains(pkg.XTestGoFiles, "hosted_shipped_refusal_integration_test.go") != tagged ||
						slices.Contains(pkg.XTestGoFiles, "hosted_lifecycle_integration_test.go") != tagged) {
					t.Errorf("unexpected hosted fixture selection in %s with tags %q", path, tag)
				}
			}
			if path == "cmd/agent-bus" || path == "internal/cli" {
				checkHostedCreateFixture(t, path, pkg, tagged)
			}
			return checkBuiltEdges(pkg, tag)
		})
		if native && len(sources) != 0 {
			t.Errorf("missing hosted packages with tags %q: %v", tag, sources)
		}
	}
	if native {
		checkListed(t, runGo(t, root, "list", "-mod=readonly", "-json", "-tags=hostedintegration", "./"+hostedTransport+"/..."), checkEdges)
	}
}

func checkHostedCreateFixture(t *testing.T, path string, pkg listedPackage, tagged bool) {
	t.Helper()
	const fixture = "hosted_create_hostedintegration.go"
	if path == "internal/cli" && slices.Contains(pkg.GoFiles, fixture) != tagged {
		t.Error("unexpected hosted create fixture installer selection")
	}
	for _, name := range slices.Concat(pkg.GoFiles, pkg.CgoFiles, pkg.TestGoFiles, pkg.XTestGoFiles) {
		want := 0
		switch name {
		case "hosted_create_test.go", "hosted_shipped_refusal_integration_test.go", fixture:
			want = 1
		}
		src, err := os.ReadFile(filepath.Join(pkg.Dir, name))
		if err != nil || bytes.Count(src, []byte("InstallHostedCreate(")) != want ||
			name == "hosted_create_test.go" && !bytes.Contains(src, []byte("func TestMain(")) {
			t.Errorf("unexpected hosted create fixture installation in %s/%s", path, name)
		}
	}
}

func TestEmbeddedContractImports(t *testing.T) {
	root := moduleRoot(t)
	paths, err := fs.Glob(os.DirFS(root), embeddedContracts+"/*.go")
	if err != nil || len(paths) == 0 {
		t.Fatalf("finding embedded contract sources: %v, %v", paths, err)
	}
	for _, path := range paths {
		file, err := parser.ParseFile(token.NewFileSet(), filepath.Join(root, path), nil, parser.ImportsOnly)
		if err != nil {
			t.Fatal(err)
		}
		for _, imported := range file.Imports {
			name, _ := strconv.Unquote(imported.Path.Value)
			if name != "embed" {
				t.Errorf("%s imports %q, only embed is allowed", path, name)
			}
		}
	}
}

func TestCIWorkflowContract(t *testing.T) {
	tree := os.DirFS(moduleRoot(t))
	// Every run is full: the native jobs wait for select, but no job reads a decision from it.
	layout := ciLayout{condition: "${{ !cancelled() }}", selector: nil}
	t.Run("shell", checkGoCommands)
	if err := checkCIWorkflow(tree, layout); err != nil {
		t.Fatal(err)
	}
	checkCIMutants(t, tree, layout)
}

func TestSeededViolations(t *testing.T) {
	for name, err := range map[string]error{
		"size":          checkBudget("example", 2, 1),
		"module":        checkModules([]byte("dep go.etcd.io/bbolt v1\ndep golang.org/x/sys v1\ndep example.test/third v1\n"), false),
		"dependency":    checkDependency(listedPackage{ImportPath: module + "internal/contracttest/run"}),
		"platform edge": checkEdges(listedPackage{ImportPath: module + "internal/platform", Imports: []string{module + "internal/contract"}}),
		"import edge":   checkEdges(listedPackage{ImportPath: module + "internal/cli", Imports: []string{module + "internal/api"}}),
	} {
		if err == nil {
			t.Errorf("%s violation passed", name)
		}
	}
}
