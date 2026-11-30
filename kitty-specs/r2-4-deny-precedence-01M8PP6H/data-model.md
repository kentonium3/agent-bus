# Data model: R2-4 deny precedence

No stored data changes. Exceptions live only in the published policy (D22).

## Exception (unchanged)
- `name`, `scope` (`project` | `role:<role>` | `base:<base id>`), `rule` {`grant`, `effect`: `allow` | `deny`}, `valid_until`.

## Effective grants (rule change)
- **Inputs:** the role's grants, plus the live exceptions that apply to the session's role and authenticated base (D20 decides base-scoped allows after restore).
- **Rule:** effective = (role grants ∪ allowed grants, keeping role order then first-seen allow order) − denied grants.
- **Invariant:** for every grant g, if any applicable live exception denies g, g ∉ effective, whatever the order.
- **Unchanged:** expiry changes the effective grants and digest without a publish; the digest covers the live exceptions (export order) and the effective role.
