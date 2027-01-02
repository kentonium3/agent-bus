#!/usr/bin/env bash
# Decides whether a pull request changes only documents (D-039). The select job of ci.yml runs
# this in a full-history checkout of the pull request's test merge. Only when every check below
# passes does it publish true, and the code matrix is then skipped. Any doubt and any error
# publish false, and every job runs in full.
#
# A document is README.md at the root, or a .md file under docs/ outside docs/design/.
# internal/buildgate/docs_only_script_test.go runs this script against scratch repositories.
set -euo pipefail
export LC_ALL=C GIT_NO_REPLACE_OBJECTS=1

: "${GITHUB_OUTPUT:?}"
decision=false
work=

# finish publishes the decision. It is the only write of the output and the last thing that runs.
finish() {
  local status=$?
  trap - EXIT
  if [[ -n "$work" ]]; then rm -rf -- "$work" || status=1; fi
  if [[ "$status" -ne 0 ]]; then
    decision=false
    echo 'Every job runs in full: the decision failed.' || :
  fi
  printf 'docs_only=%s\n' "$decision" >> "$GITHUB_OUTPUT" || exit 1
  exit "$status"
}
trap finish EXIT

say() {
  printf '%s\n' "$1"
  printf '%s\n' "$1" >> "${GITHUB_STEP_SUMMARY:-/dev/null}"
}

full() {
  say "Every job runs in full: $1."
  exit 0
}

# ancestor runs in full unless the first commit is an ancestor of the second.
ancestor() {
  local status=0
  git merge-base --is-ancestor "$1" "$2" || status=$?
  case "$status" in
    0) ;;
    1) full "$3" ;;
    *) full 'git merge-base failed' ;;
  esac
}

# document runs in full unless the path is a document that every system can check out.
# Names are matched in lower case: macOS and Windows fold case.
document() {
  local path="$1" lower part stem parts
  if [[ ! "$path" =~ $portable ]]; then full 'a changed path has a character outside A-Z a-z 0-9 . _ / -'; fi
  if [[ "${#path}" -gt 200 ]]; then full 'a changed path is longer than 200 characters'; fi
  lower="${path,,}"
  if [[ "$lower" == /* || "$lower" == */ || "$lower" == *//* ]]; then full "$path has an empty component"; fi
  IFS=/ read -r -a parts <<<"$lower"
  for part in "${parts[@]}"; do
    if [[ -z "$part" || "$part" == . || "$part" == .. ]]; then full "$path has an empty or dot component"; fi
    if [[ "$part" == *. ]]; then full "$path has a component that ends in a dot"; fi
    stem="${part%%.*}"
    case "$stem" in
      con | prn | aux | nul | com[1-9] | lpt[1-9]) full "$path has a name that Windows reserves" ;;
    esac
    # A folder with one of these names can hide a file from the Go tool or feed a test.
    case "$part" in
      go.mod | go.sum | go.work | testdata | fixtures) full "$path has the component $part" ;;
    esac
  done
  if [[ "$lower" == readme.md ]]; then return 0; fi
  if [[ "$lower" == docs/design/* ]]; then full "$path is under docs/design"; fi
  if [[ "$lower" == docs/*.md ]]; then return 0; fi
  full "$path is not a document"
}

sha='^[0-9a-f]{40}$'
portable='^[A-Za-z0-9._/-]+$'
# An added or changed plain file. A deletion, a rename (a deletion and an addition), a mode
# change, a symbolic link, an executable and a submodule all miss it.
record='^:(000000 100644 0{40} [0-9a-f]{40} A|100644 100644 [0-9a-f]{40} [0-9a-f]{40} M)$'

# 1. The event is a pull request to main, and HEAD is its test merge.
if [[ "${GITHUB_EVENT_NAME:-}" != pull_request ]]; then full 'this is not a pull request'; fi
if [[ "${BASE_REF:-}" != main ]]; then full 'the base is not main'; fi
for value in "${EVENT_BASE:-}" "${HEAD_SHA:-}" "${GITHUB_SHA:-}"; do
  if [[ ! "$value" =~ $sha ]]; then full 'the event does not name its commits'; fi
done
if ! shallow="$(git rev-parse --is-shallow-repository)"; then full 'git rev-parse failed'; fi
if [[ "$shallow" != false ]]; then full 'the history is not complete'; fi
if ! commits="$(git rev-list --parents -n 1 HEAD)"; then full 'git rev-list failed'; fi
# The base is the first parent of the test merge. The event's base commit can be older than that.
read -r tested base second more <<<"$commits"
if [[ "$tested" != "$GITHUB_SHA" ]]; then full 'the checkout is not the tested commit'; fi
if [[ ! "$base" =~ $sha || ! "$second" =~ $sha || -n "$more" ]]; then full 'the tested commit does not have two parents'; fi
if [[ "$second" != "$HEAD_SHA" ]]; then full "the second parent is not the pull request's head"; fi
ancestor "$base" refs/remotes/origin/main 'the merge is not built on main'
ancestor "$EVENT_BASE" "$base" "main no longer holds the event's base"
if ! fork="$(git merge-base --all "$base" "$HEAD_SHA")"; then full 'git merge-base failed'; fi
if [[ ! "$fork" =~ $sha ]]; then full 'there is no single merge base'; fi

if ! work="$(mktemp -d "${RUNNER_TEMP:-${TMPDIR:-/tmp}}/docs-only.XXXXXX")"; then
  work=
  full 'there is no work directory'
fi

# 2 to 4, and 6. Both comparisons, the pull request's own changes and what the test merge
# changes on main, hold only added or changed documents, and none starts with #!.
# A submodule may be set to be left out of comparisons; --ignore-submodules=none overrides that.
for range in "$fork $HEAD_SHA" "$base $GITHUB_SHA"; do
  read -r from to <<<"$range"
  if ! git diff-tree -r -z --raw --no-renames --no-abbrev --ignore-submodules=none "$from" "$to" > "$work/changes"; then full 'git diff-tree failed'; fi
  if [[ ! -s "$work/changes" ]]; then full 'a comparison is empty'; fi
  while IFS= read -r -d '' meta || [[ -n "$meta" ]]; do
    if ! IFS= read -r -d '' path; then full 'a comparison is not readable'; fi
    document "$path"
    if [[ ! "$meta" =~ $record ]]; then full "$path is not a plain added or changed file"; fi
    if ! git cat-file blob "HEAD:$path" > "$work/blob"; then full 'git cat-file failed'; fi
    if ! start="$(head -c 2 "$work/blob")"; then full "reading $path failed"; fi
    if [[ "$start" == '#!' ]]; then full "$path starts with #!"; fi
  done < "$work/changes"
done

# 3. No two tracked paths differ only in case: a system that folds case would check out one of them.
# Folders are listed too (-t), so a file cannot collide with a folder of another PR either.
# The listing takes no path pattern, because git ls-tree does not expand one and would print nothing.
if ! git ls-tree -r -t -z --name-only --full-tree HEAD > "$work/tree"; then full 'git ls-tree failed'; fi
if [[ ! -s "$work/tree" ]]; then full 'the tested tree is empty'; fi
if ! tr '[:upper:]' '[:lower:]' < "$work/tree" > "$work/lower"; then full 'folding the case of the tracked paths failed'; fi
if ! sort -z "$work/lower" > "$work/sorted"; then full 'sorting the tracked paths failed'; fi
if ! uniq -z -d "$work/sorted" > "$work/twice"; then full 'comparing the tracked paths failed'; fi
if [[ -s "$work/twice" ]]; then full 'two tracked paths differ only in case'; fi

# 5. No Go file is tracked at the root or under docs/ outside docs/design/. An embed pattern is
# relative to its package, so only such a file could put a document into a binary.
# grep exits with 0 for a match, 1 for none and more for an error.
status=0
grep -z -v -E '^docs/design/' "$work/lower" > "$work/outside" || status=$?
case "$status" in
  0) ;;
  1) full 'nothing is tracked outside docs/design' ;;
  *) full 'the search for what lies outside docs/design failed' ;;
esac
status=0
grep -z -q -E '^([^/]*|docs/.*)\.go$' "$work/outside" || status=$?
case "$status" in
  0) full 'a Go file is tracked at the root or under docs/ outside docs/design' ;;
  1) ;;
  *) full 'the search for Go files failed' ;;
esac

say 'Only documents change: the code matrix is skipped.'
decision=true
