# Data model: agent-bus docs phase 1

This mission adds no data or code. Its "entities" are the documentation set and the rules each item must satisfy.

## Document

| Field | Rule |
|---|---|
| path | One of `README.md`, `docs/architecture.md`, `docs/concepts.md`, `docs/collaboration.md`, `docs/deployment.md`, `docs/roadmap.md` |
| subject | The question it answers (SC-001) |
| diagrams | The SVGs it embeds, each with a one-line caption below it |
| claims | Each claim names its package (`internal/<pkg>`) or command (`agent-bus <group> <verb>`), and is in research.md's inventory or adds its own citation |
| design differences | Each difference from `docs/design/target-design.md` is stated and linked (FR-011) |
| footer | `Describes main at 267fc8d9.` (FR-010) |

**Invariants:**
- No owner handle, machine or tailnet name, IP, personal path, person's name or quote, estate project name, or account or hat name (NFR-002).
- Links are relative.
- Issue links point only to this repository's public issues.

## Diagram

| Field | Rule |
|---|---|
| file | `docs/diagrams/<name>.svg`, hand-authored |
| claim | One claim, stated in `aria-label` and in the caption |
| root | `<svg viewBox=... role="img" aria-label="...">` |
| panel | First drawn element: a full-size `<rect fill="#000">`, with rounded corners where the frame allows |
| title | Top left, small (13 px) and bold |
| caption rule | One or two grey (`#9a9a9a`) lines bottom left, stating the rule the picture shows |
| boxes | 5 to 9. Each has a bold name and one plain line beneath |
| colours | Teal `#5aa395` / `#0a1514`: main path and actors. Purple `#a07fd8` / `#13101c`: constraints, governance, asynchronous signals. Orange `#d08a45` / `#1a1209`: execution or state change. Grey `#6e6e6e` / `#0d0d0d`: supporting parts |
| arrows | Light (`#e6e6e6`), labelled with a verb. Dashed purple means a signal or feedback, not a call |
| grouping | A thin grey frame (`#4a4a4a`) with a plain label |
| planned parts | Dashed outline, with the label "planned" |
| forbidden | `<script>`, `<foreignObject>`, `<image>`, external `href`, web-font imports |

## Roadmap item

| Field | Rule |
|---|---|
| lane | Done, Next or Later (a proposal for the operator) |
| link | A relative link to a public issue or RFC in this repository, or the words "no public issue yet" |

## Claim (review record)

| Field | Rule |
|---|---|
| text | The statement as written in a document |
| source | `file:line` at `267fc8d9` (in research.md), or the reviewer's note |
| status | verified, corrected or unverified. Every unverified claim is listed in the PR (NFR-003) |
