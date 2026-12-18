#!/usr/bin/env bash
# Changed paths must be on the allowlist (or under this mission's kitty-specs dir),
# and docs/design/README.md may gain exactly one line and lose none.
set -euo pipefail
here="$(cd "$(dirname "$0")" && pwd)"
mission="kitty-specs/$(basename "$(dirname "$here")")/"
base="${1:-origin/main}"
bad=0
while IFS= read -r -d '' path; do
  case "$path" in "$mission"*) continue;; esac
  if ! grep -Fxq -- "$path" "$here/allowlist.txt"; then echo "outside scope: $path"; bad=1; fi
done < <(git diff -z --name-only --no-renames "$base"...HEAD)
numstat="$(git diff --numstat "$base"...HEAD -- docs/design/README.md)"
added="$(cut -f1 <<<"$numstat")"; removed="$(cut -f2 <<<"$numstat")"
if [[ -n "${added:-}" && ( "$added" != 1 || "$removed" != 0 ) ]]; then echo "docs/design/README.md: +$added -$removed (want +1 -0)"; bad=1; fi
[[ $bad == 0 ]] && echo "scope: ok"
exit $bad
