# Data Model: 4f.1 wake handover

[H1–H5 design](../../docs/design/state-machines.md#handover) · [Mission specification](spec.md)

## Delivery and correlated records

| Field or record | Owner | Meaning and invariant |
|---|---|---|
| Delivery ID, message pointer and recipient | Messaging | The parent message supplies the delivery's project. Recipient visibility is checked against the delivery. The sender and recipient are the parties for evidence disclosure. |
| `handover` | Messaging | `not_handed`, `handing`, `handed`, or `handover_uncertain`. Handover is independent of consumption, work claim and obligation. |
| `handover_lease` | Messaging | Present only in `handing`. Internal fields `holder`, `handover_epoch` and millisecond UTC `deadline`. Holder is the recipient session. The claim response projects the lease as `epoch` and `deadline`. |
| `handover_epoch` | Messaging | Monotonic per delivery. Incremented on fresh H1; survives clearing the lease in H2/H3 and H4/H5. Independent of `claim_epoch`. A stale epoch cannot confirm or expire a newer lease. |
| `effect_key` | Messaging | Existing lowercase hex SHA-256 of the RFC 8785 canonical `["handover", delivery_id]`. Stable for the delivery across H1–H5, provider calls, reopen and reconciled retry. |
| `evidence` | Messaging | Durable entries use the existing shape (`kind`, optional `effect_key`, `reference`, `note`). For handover, the key must match the delivery and the reference resolves to a trusted provider record. A rejection record includes the disputed dispatch’s handover epoch. Return full evidence only to a party. |
| `pending_since` | Messaging | Optional millisecond UTC time in format 3. Absence reads as the legacy `updated_at`. Initialize on creation, preserve the baseline before any handover write, and reset on real entry back to `pending`. Populated age survives strict candidate reopen. |
| Deadline entry | Messaging | Existing `deadlines` index keyed by deadline milliseconds, rule and subject. The delivery lease is the authority. H2 or H3 clears active scheduling; stale entries have no transition effect. |
| Handover alert | Manager | Plain `handover_uncertain` alert through the existing alert path. The payload includes the delivery and an optional request link. The recipient is the delivery project's current live lead. |
| Request receipt and CLI attempt | Storage / CLI | Session-scoped request key plus operation and canonical intent digest returns the original result. The CLI journal stores the original reconcile or confirm intent and key. A confirm body contains delivery and epoch. The attempt scope binds origin, conversation, project and session. Apply current authorization and redaction before returning a historical handover reconcile result. |

## H1–H5 transitions

```mermaid
stateDiagram-v2
    [*] --> not_handed: Delivery created
    not_handed --> handing: H1 claim, epoch advances
    handing --> handed: H2 confirm before deadline
    handing --> handover_uncertain: H3 sweep at or after deadline
    handover_uncertain --> handed: H4 done with receipt
    handover_uncertain --> not_handed: H5 safe_to_retry with proof
```

| Transition | Preconditions | Committed changes |
|---|---|---|
| H1 | Recipient with effective `wake`, bound seat hold clear if seated, consumption neither acknowledged nor withdrawn, handover `not_handed`. A still-active competing lease yields `busy`. | Advance epoch, install holder/deadline using project policy (default 300 seconds), index deadline and save keyed result. Preserve consumption and effect key. |
| H2 | Recipient is current holder, state `handing`, delivery and lease epochs match the request, transactional server time strictly before deadline. | Set `handed`, clear lease and scheduling, save receipt. Fresh invalid lease returns `lease_not_held` for a visible delivery. Keyed success replay remains available after lease removal. |
| H3 | Scheduled current `handing` lease is due, including equality. Re-read in the sweep transaction. | Set `handover_uncertain`, clear lease and schedule, preserve consumption, work claim, effect key, pending age and session. Publish the plain alert to the delivery project's current live lead. Tied rules can independently change session and consumption. |
| H4 | `handover_uncertain`, recipient or current live own-project lead with `reconcile`, matching `provider_received` proof. | Append evidence once and set `handed`. |
| H5 | Same scope as H4, with verified `provider_rejected` proof that the dispatch for the current uncertain epoch cannot still take effect or `provider_idempotent` proof that the provider enforces deduplication for the key. | Append evidence once and set `not_handed`. The next H1 advances epoch and dispatches with the original key. |

A process exit, missing history entry or successful channel write supplies no provider proof. H4 and H5 keep consumption independent. A historical claim receipt contains the original epoch and deadline. The receiver must establish live authority before dispatch.

## Evidence verification and replay

The controller resolves the request’s `reference` through a trusted verifier. The provider record must establish receipt, conclusive rejection or enforced deduplication as claimed and correspond to the delivery’s stored effect key. For rejection, the record’s epoch must match the epoch being reconciled. The tagged fixture uses records from the provider double’s ledger. A caller-supplied reference or note alone supplies no proof.

For fresh H5 use the current uncertain epoch. For committed H5 replay use the epoch in the saved delivery result. Recheck current delivery identity, authority and provider proof, then return the saved decision with current party-based redaction. Replay leaves the newer lease, work claim and evidence count intact. An old rejection under a fresh key cannot reopen a later uncertain epoch. An absent required `/evidence` yields HTTP `request_invalid` or CLI `usage_invalid`. A well-formed object missing the matching key or proof yields `state_conflict`.

## Compatibility and recovery

The receiver persists H2 after provider acceptance and before sending confirm. A restarted, session-bound receiver finds its unsettled confirm attempts in the local journal by operation and scope before poll dispatch. It reuses the original delivery, epoch and request key and performs no provider dispatch during recovery. Receiver restart retains the controller. Controller reopen separately exercises the persisted server receipt, which can answer after lease clearance.

Shared MCP tool recovery reads the stored reconcile facet before dispatch. Consumption attempts may replay under the existing scope checks. Handover attempts receive a local refusal with no HTTP call. D51 and deferred #138 retain their scope.

The live and frozen format-3 delivery validators accept the optional timestamp. Read-only legacy access leaves the row intact; a relevant write preserves the legacy age before storage updates its metadata. Live consumption reconciliation from stalled work and the fixture-only D5 defer case exercise the same pending-entry logic. Strict reopen retains the reset age. Format-4 input still fails the existing `st-newer-format-3` control. Once a candidate has written the new member, use a pre-write snapshot to restore under a pre-change strict reader. WP01 checks that the pre-change frozen format-3 delivery shape rejects the populated record and accepts the pre-write snapshot copy. The [Charter Check](plan.md#charter-check) cites the existing snapshot-restore vectors.
