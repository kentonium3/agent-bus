# Decision Moment `01M8TQBVB2QVW37WX9H9A97JR6`

- **Mission:** `slice-6c-machine-01M8TQB2`
- **Origin flow:** `specify`
- **Slot key:** `specify.install.repair`
- **Input key:** `repair_semantics`
- **Status:** `resolved`
- **Created:** `2026-12-02T06:34:10.658719+00:00`
- **Resolved:** `2026-12-02T06:34:12.088137+00:00`
- **Opened by:** `cli`
- **Other answer:** `false`

## Question

What does install repair do?

## Options

_(none)_

## Final answer

Lead ruling G4 (binding): no approval; exactly two parts. (a) protected paths: check and fix owner-only on the install root tree, the credential store and the release source; unfixable refuses protected_path_unsafe. (b) prune: keep the current and previous releases and the newest 20 closed journals; delete beyond that plus stale installer copies; list everything changed and removed. Never resumes an interrupted operation.

## Rationale

_(none)_

## Change log

- `2026-12-02T06:34:10.658719+00:00` - opened
- `2026-12-02T06:34:12.088137+00:00` - resolved (final_answer="Lead ruling G4 (binding): no approval; exactly two parts. (a) protected paths: check and fix owner-only on the install root tree, the credential store and the release source; unfixable refuses protected_path_unsafe. (b) prune: keep the current and previous releases and the newest 20 closed journals; delete beyond that plus stale installer copies; list everything changed and removed. Never resumes an interrupted operation.")
