# Quickstart: verify one live listener per conversation

Use an isolated Go-only root and profile, never a live bus (standing go 2026-12-12).

1. **Holder:** start a seat, or run `agent-bus attach --conversation C` under a provider. It runs.
2. **Duplicate:** from another shell with the same client profile, run `agent-bus attach --conversation C </dev/null`.
   - Expect, after at most 10 s, `agent-bus: conversation_held: conversation C is already held …` on stderr and exit status 2.
3. **Holder unaffected:** send the seat a message; it still gets the wake.
4. **Crash release:** `kill -9` the holder's attach (Windows: `Stop-Process -Force`), then start a new attach for C. It holds at once.
5. **Restart:** `launch print --resume` (or the autostart restart) for the seat works as before.
