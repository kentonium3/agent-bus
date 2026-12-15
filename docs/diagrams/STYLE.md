# Diagram style

Every diagram in `docs/` is drawn the same way, so a reader learns the visual language once. This page is the rule set. Follow it for any new diagram.

## Ground and frame

- Every diagram sits on a black panel: a full-size `<rect>` with `fill="#000"` and rounded corners (`rx="10"`), the first thing drawn. The panel is part of the image, so a diagram looks the same on GitHub's light and dark themes.
- The title sits at the top left: 13 px, bold, `#f2f2f2`.
- One or two caption lines sit at the bottom left: 11 px, `#9a9a9a`. They state the rule the picture shows, not a description of it.

## Colours

Colour carries meaning. Use it the same way in every figure.

| Colour | Stroke | Fill | Means |
|---|---|---|---|
| Teal | `#5aa395` | `#0a1514` | The main path and the actors |
| Purple | `#a07fd8` | `#13101c` | Constraints, governance and asynchronous signals |
| Orange | `#d08a45` | `#1a1209` | Where execution or a state change happens |
| Grey | `#6e6e6e` | `#0d0d0d` | Supporting parts |

Text inside boxes is `#f2f2f2` for the name and `#cfcfcf` for the line beneath it.

## Boxes

- A box has a bold name (14-17 px) and one plain line beneath it (12-13 px) that says what it is or does.
- Corners are rounded (`rx="9"` or `rx="10"`), with a stroke width of 1.4-1.6.
- If a box needs a second explanatory line, the idea belongs in the caption or in the text around the figure.
- Exception for sequence diagrams: lifeline headers and state markers (such as "obligation closed") carry the bold name only, because the lifeline and the numbered arrows explain them.

## Arrows

- Arrows are light (`#e6e6e6`, 1.4 px) and labelled with a verb ("calls", "owns", "publishes").
- A **dashed purple** arrow (`stroke="#a07fd8"`, `stroke-dasharray="6 5"`) is a signal or feedback the system pushes, never a call an actor makes.
- Labels are 11 px, `#bdbdbd`, placed beside the arrow, not on it.
- Arrowheads are `<marker>` paths defined in the diagram's own `<defs>`.

## Grouping

- Group related boxes with a thin grey frame: `fill="none"`, `stroke="#4a4a4a"`, `rx="12"`.
- Label the frame in plain text at its top left (13-15 px, `#d8d8d8`): a machine, a boundary or a phase.
- A frame is not a box and does not count towards the box limit.

## Planned parts

Anything not built yet is drawn with a dashed outline (`stroke-dasharray="6 5"`). Its name or line includes the word **planned**. Never draw a planned part with a solid outline.

## Size

- One figure makes one claim, in five to nine boxes. This is a limit, not a target: a figure that needs more is two figures.
- Use a `viewBox` about 760 units wide; the height follows the content.

## Text and fonts

- All text is real `<text>`, so it is searchable and readable by screen readers.
- Use `font-family="Instrument Sans,sans-serif"`. GitHub shows diagrams as images, and an image loads no web fonts, so readers see the `sans-serif` fallback. Leave room for slightly wider letterforms.

## Files

- Diagrams are hand-written SVG files in `docs/diagrams/`, named after their subject. Gap diagrams start with their letter: `a-who-is-on-the-bus.svg`.
- The root element carries `role="img"` and an `aria-label` that states the diagram's claim in one sentence.
- Not allowed: `<script>`, `<style>`, `<foreignObject>`, `<image>`, event attributes, `href` pointing outside the file, and web-font imports.
- Keep coordinates as plain numbers. Don't run the file through an optimiser; the next author edits it by hand.

## Embedding

Embed a diagram as a Markdown image whose alt text is the claim, followed by a one-line italic caption:

```markdown
![Only the running server writes the store.](diagrams/record-ownership.svg)

*Every record family has one owner package.*
```

## Checking a diagram

The checks used for these documents are kept with the mission that wrote them: `kitty-specs/go-docs-phase1-01M9W7K0/checks/svg_lint.py`. They test the file rules above, the panel and the box count:

```sh
python3 -I kitty-specs/go-docs-phase1-01M9W7K0/checks/svg_lint.py docs/diagrams/*.svg
```

## A skeleton to copy

```xml
<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 760 300" role="img"
     aria-label="One sentence stating the claim.">
  <defs>
    <marker id="arrow" viewBox="0 0 10 10" refX="9" refY="5" markerWidth="7" markerHeight="7" orient="auto">
      <path d="M0 0 L10 5 L0 10" fill="none" stroke="#e6e6e6" stroke-width="1.6"/>
    </marker>
  </defs>
  <rect width="760" height="300" rx="10" fill="#000"/>
  <text x="14" y="24" fill="#f2f2f2" font-family="Instrument Sans,sans-serif" font-size="13" font-weight="700">Title</text>
  <rect x="40" y="60" width="200" height="62" rx="9" fill="#0a1514" stroke="#5aa395" stroke-width="1.6"/>
  <text x="140" y="87" text-anchor="middle" fill="#f2f2f2" font-family="Instrument Sans,sans-serif" font-size="16" font-weight="700">Name</text>
  <text x="140" y="108" text-anchor="middle" fill="#cfcfcf" font-family="Instrument Sans,sans-serif" font-size="12">what it is or does</text>
  <line x1="240" y1="91" x2="330" y2="91" stroke="#e6e6e6" stroke-width="1.4" marker-end="url(#arrow)"/>
  <text x="250" y="83" fill="#bdbdbd" font-family="Instrument Sans,sans-serif" font-size="11">verb</text>
  <text x="14" y="282" fill="#9a9a9a" font-family="Instrument Sans,sans-serif" font-size="11">The rule this picture shows.</text>
</svg>
```

---

Written for main at 267fc8d9.
