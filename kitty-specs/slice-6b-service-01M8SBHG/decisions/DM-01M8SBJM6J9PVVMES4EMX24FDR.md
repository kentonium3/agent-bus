# Decision Moment `01M8SBJM6J9PVVMES4EMX24FDR`

- **Mission:** `slice-6b-service-01M8SBHG`
- **Origin flow:** `specify`
- **Slot key:** `specify.contract.codes`
- **Input key:** `contract_codes`
- **Status:** `resolved`
- **Created:** `2026-12-01T17:48:55.378033+00:00`
- **Resolved:** `2026-12-01T17:48:56.823160+00:00`
- **Opened by:** `cli`
- **Other answer:** `false`

## Question

Where do new codes and vectors live, and what does CI prove?

## Options

_(none)_

## Final answer

Lead rulings E7 and E8 (binding): new codes go into the slice-1 runtime catalogue with coverage delegated to the slice-6 package (6a CR-1 precedent and the repo-level delegation gate); every new code has a CI vector; golden-file vectors for all three unit formats run on every OS; a real register/start/stop smoke runs per runner (ubuntu with linger enabled for the runner user in the CI job only, macOS launchctl bootstrap gui/UID, Windows XML task registration with the runner's admin token); a smoke impossible on a runner is recorded as a gap, never faked; live checks only later under Kent's go.

## Rationale

_(none)_

## Change log

- `2026-12-01T17:48:55.378033+00:00` - opened
- `2026-12-01T17:48:56.823160+00:00` - resolved (final_answer="Lead rulings E7 and E8 (binding): new codes go into the slice-1 runtime catalogue with coverage delegated to the slice-6 package (6a CR-1 precedent and the repo-level delegation gate); every new code has a CI vector; golden-file vectors for all three unit formats run on every OS; a real register/start/stop smoke runs per runner (ubuntu with linger enabled for the runner user in the CI job only, macOS launchctl bootstrap gui/UID, Windows XML task registration with the runner's admin token); a smoke impossible on a runner is recorded as a gap, never faked; live checks only later under Kent's go.")
