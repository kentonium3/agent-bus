# Data model: 5b

- `storage/meta.identity_epoch`: a positive integer, required in format 3; set to 1 by the 2-to-3 step; incremented by restore.
- `identity/credentials.epoch` and `identity/registration_keys.epoch`: positive integers, required in format 3; set to the store epoch at creation, and to 1 by the step.
- Invariant: an identity credential or key authenticates only if its epoch equals the meta epoch.
- governance/approvals: unchanged by 5b. Both S2 forms of intent approval (legacy and scoped) are valid and migrate unchanged.
