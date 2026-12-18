# Quickstart: checking agent-bus docs phase 1

Run from the repository root on the mission branch, or on a WP lane. The check scripts are in this mission's `checks/` directory. The private pattern file stays outside the clone; set its path once:

```sh
CHECKS=kitty-specs/go-docs-phase1-01M9W7K0/checks
PATTERNS="$HOME/path/outside/the/clone/hygiene-patterns.txt"   # your copy
```

## 1. Privacy gate (before every push; NFR-001)

```sh
"$CHECKS/hygiene_gate.sh" "$PATTERNS" origin/main
```

The gate:
- scans commit messages and added lines over `origin/main..HEAD`;
- scans every added, modified or renamed path, as a NUL-safe list, and is skipped with a note when the list is empty, so it never falls back to a whole-repository scan;
- runs a positive control: a scratch file outside the repository holding a blocked pattern must be caught.

It exits 0 only when both scans are clean and the control is caught.

## 2. Scope (C-001, C-002, FR-012)

```sh
"$CHECKS/scope_check.sh" origin/main
```

- Every changed path must be on the exact list in `checks/allowlist.txt`, or inside this mission's `kitty-specs/` directory.
- `docs/design/README.md` may show `+1 -0` and nothing else.

Negative control: `"$CHECKS/scope_check.sh" origin/main~1` must fail, because main's own last merge is outside the allowlist.

## 3. Diagrams (FR-008, NFR-005)

```sh
python3 -I "$CHECKS/svg_lint.py" docs/diagrams/*.svg
```

Each file must:
- parse as XML;
- have `role="img"` and an `aria-label`;
- contain no `script`, `style`, `foreignObject`, `image`, event attribute or external `href`;
- start with a full-size `#000` panel;
- have 5 to 9 filled rounded boxes;
- contain real `<text>`.

## 4. Links (NFR-004)

```sh
python3 -I "$CHECKS/link_check.py" README.md docs/*.md
```

- Each relative link and image resolves to a file.
- Each `issues/N` link has the right number of `../` for its depth and names a public issue (open or closed: the Done lane links closed ones).
- Absolute GitHub links are refused.

## 5. Code untouched (ratchet)

```sh
go vet ./... && go test ./...
```

## 6. Review by eye

Open each document on the pushed branch in GitHub's light and dark themes. The diagrams should look identical in both, the relative issue links should open the right issues, and the captions should read as sentences.
