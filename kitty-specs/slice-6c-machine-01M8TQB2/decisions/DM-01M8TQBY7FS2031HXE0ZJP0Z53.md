# Decision Moment `01M8TQBY7FS2031HXE0ZJP0Z53`

- **Mission:** `slice-6c-machine-01M8TQB2`
- **Origin flow:** `specify`
- **Slot key:** `specify.windows.acl`
- **Input key:** `windows_acl`
- **Status:** `resolved`
- **Created:** `2026-12-02T06:34:13.615369+00:00`
- **Resolved:** `2026-12-02T06:34:15.017544+00:00`
- **Opened by:** `cli`
- **Other answer:** `false`

## Question

What is the Windows ACL scope (#21)?

## Options

_(none)_

## Final answer

Lead ruling G6 (binding): one audit that every owner-only path gets the protected DACL, proven on Windows CI with CheckOwnerOnly over install, configure, start and remove; write-through for the MoveFileEx fallback if small, else documented as the accepted limit; close #21 with evidence; the ordinary-user check stays manual.

## Rationale

_(none)_

## Change log

- `2026-12-02T06:34:13.615369+00:00` - opened
- `2026-12-02T06:34:15.017544+00:00` - resolved (final_answer="Lead ruling G6 (binding): one audit that every owner-only path gets the protected DACL, proven on Windows CI with CheckOwnerOnly over install, configure, start and remove; write-through for the MoveFileEx fallback if small, else documented as the accepted limit; close #21 with evidence; the ordinary-user check stays manual.")
