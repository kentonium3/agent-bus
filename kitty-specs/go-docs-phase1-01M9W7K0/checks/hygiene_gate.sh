#!/usr/bin/env bash
# Privacy gate before every push (NFR-001). Usage: hygiene_gate.sh <patterns-file> [base]
set -euo pipefail
patterns="$1"; base="${2:-origin/main}"
export AGENT_BUS_HYGIENE_PATTERNS_FILE="$patterns"
go run ./cmd/hygiene --range "$base..HEAD"
paths=()
while IFS= read -r -d '' p; do paths+=("$p"); done < <(git diff -z --name-only --no-renames --diff-filter=AMR "$base"...HEAD)
if (( ${#paths[@]} == 0 )); then echo "no changed paths"; else go run ./cmd/hygiene -- "${paths[@]}"; fi
# positive control: a scratch file outside the repo holding a known blocked pattern must be caught
# The blocked address is assembled at run time so this script itself stays clean.
ctl="$(mktemp -d)/positive-control.txt"; printf 'server at %s.%s.1.2\n' 100 64 > "$ctl"
if go run ./cmd/hygiene -- "$ctl" >/dev/null 2>&1; then echo "positive control NOT caught: gate is vacuous"; exit 1; fi
echo "hygiene: ok (range and ${#paths[@]} paths clean; positive control caught)"
