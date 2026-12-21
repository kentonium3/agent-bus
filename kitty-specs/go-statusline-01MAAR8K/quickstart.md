# Quickstart: Go status line

1. Join a session on a test bus, then run:
   `printf '{"session_id":"<conversation>"}' | agent-bus statusline`
   It prints `agent-bus: <project> <role> · <presence> · wake ready|not ready`.
2. With an unknown id, it prints `agent-bus: not joined`.
3. Stop the controller and run step 1 again. Within 2.5 s it prints `agent-bus: <project> <role> · bus unreachable`.
4. Claude Code setting (operator step, not part of the PR):
   `{"statusLine": {"type": "command", "command": "<install>/agent-bus statusline"}}`
