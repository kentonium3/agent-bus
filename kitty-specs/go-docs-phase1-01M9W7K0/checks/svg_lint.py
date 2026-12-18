"""Lint hand-authored diagrams against docs/diagrams/STYLE.md rules (FR-008, NFR-005)."""
import sys, re
import xml.etree.ElementTree as ET
NS = "{http://www.w3.org/2000/svg}"
bad = 0
for path in sys.argv[1:]:
    errs = []
    try:
        root = ET.parse(path).getroot()
    except ET.ParseError as e:
        print(f"{path}: XML parse error: {e}"); bad += 1; continue
    if root.tag != NS + "svg": errs.append("root is not <svg> in the SVG namespace")
    if root.get("role") != "img": errs.append('missing role="img"')
    if not (root.get("aria-label") or "").strip(): errs.append("missing aria-label")
    vb = (root.get("viewBox") or "").split()
    if len(vb) != 4: errs.append("missing viewBox")
    for el in root.iter():
        t = el.tag.replace(NS, "")
        if t in ("script", "foreignObject", "image", "style"): errs.append(f"forbidden <{t}>")
        for k, v in el.attrib.items():
            if k.endswith("href") and not v.startswith("#"): errs.append(f"external href {v}")
            if k.startswith("on"): errs.append(f"event attribute {k}")
    drawn = [e for e in root if e.tag.replace(NS, "") not in ("defs", "title", "desc")]
    if len(vb) == 4 and drawn:
        p = drawn[0]
        full = p.tag == NS + "rect" and p.get("width") == vb[2] and p.get("height") == vb[3]
        dark = (p.get("fill") or "").lower() in ("#000", "#000000")
        if not (full and dark): errs.append("first drawn element is not a full-size dark panel rect")
    # boxes: rects with rx that are filled (not frames) and not the panel
    boxes = [e for e in root.iter(NS + "rect") if e.get("rx") and (e.get("fill") or "none") != "none" and e is not (drawn[0] if drawn else None)]
    if not 5 <= len(boxes) <= 9: errs.append(f"{len(boxes)} boxes (want 5-9)")
    if not any(e.tag == NS + "text" for e in root.iter()): errs.append("no real <text>")
    for e in errs: print(f"{path}: {e}")
    bad += bool(errs)
    if not errs: print(f"{path}: ok ({len(boxes)} boxes)")
sys.exit(1 if bad else 0)
