# Decision Moment `01M8RGJVBEJX8R388CRNTDD242`

- **Mission:** `slice-6a-release-update-01M8RGJ9`
- **Origin flow:** `specify`
- **Slot key:** `specify.trust.anchor`
- **Input key:** `trust_anchor`
- **Status:** `resolved`
- **Created:** `2026-12-01T09:57:11.150101+00:00`
- **Resolved:** `2026-12-01T09:57:12.524226+00:00`
- **Opened by:** `cli`
- **Other answer:** `false`

## Question

What anchors trust in a release, and which sources are allowed?

## Options

_(none)_

## Final answer

Lead ruling D2 (binding): an operator-pinned sha256 of the manifest or the package; sources are a local directory or this repository's GitHub release over HTTPS; the release never supplies the anchor; a missing pin gives approval_required; release_untrusted means a digest mismatch; no signing (kentonium3/agent-bus#75).

## Rationale

_(none)_

## Change log

- `2026-12-01T09:57:11.150101+00:00` - opened
- `2026-12-01T09:57:12.524226+00:00` - resolved (final_answer="Lead ruling D2 (binding): an operator-pinned sha256 of the manifest or the package; sources are a local directory or this repository's GitHub release over HTTPS; the release never supplies the anchor; a missing pin gives approval_required; release_untrusted means a digest mismatch; no signing (kentonium3/agent-bus#75).")
