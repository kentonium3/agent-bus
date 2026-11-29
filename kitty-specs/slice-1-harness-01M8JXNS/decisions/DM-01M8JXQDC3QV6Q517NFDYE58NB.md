# Decision Moment `01M8JXQDC3QV6Q517NFDYE58NB`

- **Mission:** `slice-1-harness-01M8JXNS`
- **Origin flow:** `specify`
- **Slot key:** `specify.seams.store-reader`
- **Input key:** `store_reader`
- **Status:** `resolved`
- **Created:** `2026-11-29T05:51:25.571327+00:00`
- **Resolved:** `2026-11-29T05:51:35.956335+00:00`
- **Opened by:** `cli`
- **Other answer:** `false`

## Question

Which store-reader interface does the store-access harness part use?

## Options

_(none)_

## Final answer

The stoppedstore package agreed with worker B (internal/storage/stoppedstore: Open/Scan/Put/KeyLayout/EncodeKey/DecodeKey, ReadOnly/ReadWrite, ErrServerRunning/ErrNoStore/ErrUnknownFamily). Worker B owns and lands it; this mission codes against a local interface in internal/contracttest with a fake until it is on main, and never edits the package.

## Rationale

_(none)_

## Change log

- `2026-11-29T05:51:25.571327+00:00` - opened
- `2026-11-29T05:51:35.956335+00:00` - resolved (final_answer="The stoppedstore package agreed with worker B (internal/storage/stoppedstore: Open/Scan/Put/KeyLayout/EncodeKey/DecodeKey, ReadOnly/ReadWrite, ErrServerRunning/ErrNoStore/ErrUnknownFamily). Worker B owns and lands it; this mission codes against a local interface in internal/contracttest with a fake until it is on main, and never edits the package.")
