#!/usr/bin/env python3
"""Render Sudoku technique YAML files into inline SVG+caption HTML fragments and app index.json."""

import html
import json
import re
from pathlib import Path
import yaml

ROOT = Path(__file__).resolve().parent.parent
SRC_DIR = ROOT / "techniques"
SVG_OUT_DIR = ROOT / "build" / "svg"
APP_OUT_DIR = ROOT / "build" / "app"

CELL = 50
PAD = 10
SIZE = PAD * 2 + CELL * 9  # 470

REF_RE = re.compile(r"^r([1-9])c([1-9])(?:#([1-9]))?$")
HOUSE_RE = re.compile(r"^([rcb])([1-9])$")


def cell_xy(r: int, c: int) -> tuple[float, float]:
    return PAD + c * CELL, PAD + r * CELL


def cell_center(r: int, c: int) -> tuple[float, float]:
    x, y = cell_xy(r, c)
    return x + CELL / 2, y + CELL / 2


def cand_xy(r: int, c: int, d: int) -> tuple[float, float]:
    x, y = cell_xy(r, c)
    i, j = (d - 1) % 3, (d - 1) // 3
    return x + CELL / 6 + i * CELL / 3, y + CELL / 6 + j * CELL / 3


def parse_ref(ref: str) -> tuple[int, int, int | None]:
    m = REF_RE.match(ref)
    if not m:
        raise ValueError(f"Invalid ref: {ref}")
    r, c, d = int(m[1]) - 1, int(m[2]) - 1, m[3]
    return r, c, (int(d) if d else None)


def parse_grid(grid_str: str) -> list[list[int]]:
    vals = [0 if ch in ("0", ".") else int(ch) for ch in grid_str]
    return [vals[r * 9 : (r + 1) * 9] for r in range(9)]


def auto_cands(grid: list[list[int]]) -> dict[tuple[int, int], set[int]]:
    cands: dict[tuple[int, int], set[int]] = {}
    for r in range(9):
        for c in range(9):
            if grid[r][c] != 0:
                cands[(r, c)] = set()
                continue
            used = set()
            for k in range(9):
                if grid[r][k]:
                    used.add(grid[r][k])
                if grid[k][c]:
                    used.add(grid[k][c])
            br, bc = (r // 3) * 3, (c // 3) * 3
            for dr in range(3):
                for dc in range(3):
                    if grid[br + dr][bc + dc]:
                        used.add(grid[br + dr][bc + dc])
            cands[(r, c)] = set(range(1, 10)) - used
    return cands


def parse_cands(grid: list[list[int]], cands_spec) -> dict[tuple[int, int], set[int]]:
    if cands_spec in (None, "auto"):
        return auto_cands(grid)
    tokens = str(cands_spec).split(",")
    cands: dict[tuple[int, int], set[int]] = {}
    for idx, tok in enumerate(tokens):
        r, c = divmod(idx, 9)
        tok = tok.strip()
        if grid[r][c] != 0 or not tok:
            cands[(r, c)] = set()
        else:
            cands[(r, c)] = {int(ch) for ch in tok if ch.isdigit() and ch != "0"}
    return cands


def render_static(grid: list[list[int]], cands: dict[tuple[int, int], set[int]]) -> str:
    out = ['  <g class="sd-static">']
    # Grid background
    out.append(f'    <rect x="{PAD}" y="{PAD}" width="{CELL*9}" height="{CELL*9}" fill="var(--sd-bg)"/>')

    # Grid lines
    out.append('    <g class="layer-grid">')
    for i in range(10):
        pos = PAD + i * CELL
        cls = "sd-grid-thick" if i % 3 == 0 else "sd-grid-thin"
        out.append(f'      <line class="{cls}" x1="{PAD}" y1="{pos}" x2="{PAD + CELL*9}" y2="{pos}"/>')
        out.append(f'      <line class="{cls}" x1="{pos}" y1="{PAD}" x2="{pos}" y2="{PAD + CELL*9}"/>')
    out.append("    </g>")

    # Candidates
    out.append('    <g class="layer-cand">')
    for r in range(9):
        for c in range(9):
            for d in sorted(cands[(r, c)]):
                cx, cy = cand_xy(r, c, d)
                out.append(f'      <text class="sd-cand" x="{cx:.1f}" y="{cy:.1f}">{d}</text>')
    out.append("    </g>")

    # Given values
    out.append('    <g class="layer-value">')
    for r in range(9):
        for c in range(9):
            v = grid[r][c]
            if v != 0:
                cx, cy = cell_center(r, c)
                out.append(f'      <text class="sd-given" x="{cx:.1f}" y="{cy:.1f}">{v}</text>')
    out.append("    </g>")

    out.append("  </g>")
    return "\n".join(out)


def render_house_mark(house: str, role: str) -> str:
    m = HOUSE_RE.match(house)
    if not m:
        raise ValueError(f"Invalid house: {house}")
    kind, num = m[1], int(m[2]) - 1
    if kind == "r":
        x, y, w, h = PAD, PAD + num * CELL, CELL * 9, CELL
    elif kind == "c":
        x, y, w, h = PAD + num * CELL, PAD, CELL, CELL * 9
    else:
        br, bc = divmod(num, 3)
        x, y, w, h = PAD + bc * CELL * 3, PAD + br * CELL * 3, CELL * 3, CELL * 3
    return f'    <rect class="sd-hl sd-{role}" x="{x}" y="{y}" width="{w}" height="{h}"/>'


def render_frame(frame: dict, step: int) -> str:
    reset_attr = ' data-reset="true"' if frame.get("reset") else ""
    # Default active in static HTML so no-JS displays the final state
    out = [f'  <g class="sd-frame active" data-step="{step}"{reset_attr}>']

    houses_svg = []
    cells_svg = []
    cands_svg = []
    values_svg = []
    links_svg = []
    elims_svg = []

    for mk in frame.get("marks", []):
        role = mk.get("role", "base")

        # House marks
        for h in mk.get("houses", []):
            houses_svg.append(render_house_mark(h, role))

        # Cell or candidate marks
        digits = []
        if "digit" in mk:
            digits = [mk["digit"]]
        elif "digits" in mk:
            digits = list(mk["digits"])

        for cref in mk.get("cells", []):
            r, c, _ = parse_ref(cref)
            x, y = cell_xy(r, c)
            if not digits:
                cells_svg.append(
                    f'    <rect class="sd-hl sd-{role}" x="{x+1.5:.1f}" y="{y+1.5:.1f}" '
                    f'width="{CELL-3:.1f}" height="{CELL-3:.1f}" rx="4"/>'
                )
                if role == "color-a":
                    cells_svg.append(f'    <text class="sd-tag" x="{x+5:.1f}" y="{y+11:.1f}">A</text>')
                elif role == "color-b":
                    cells_svg.append(f'    <text class="sd-tag" x="{x+5:.1f}" y="{y+11:.1f}">B</text>')
                elif role == "warn":
                    cells_svg.append(f'    <text class="sd-tag" x="{x+CELL-9:.1f}" y="{y+11:.1f}">!</text>')
            else:
                for d in digits:
                    if role == "place":
                        cx, cy = cell_center(r, c)
                        values_svg.append(
                            f'    <rect class="sd-hl sd-place-bg" x="{x+1.5:.1f}" y="{y+1.5:.1f}" '
                            f'width="{CELL-3:.1f}" height="{CELL-3:.1f}" rx="4"/>'
                        )
                        values_svg.append(
                            f'    <text class="sd-place-text" x="{cx:.1f}" y="{cy:.1f}">{d}</text>'
                        )
                    else:
                        cx, cy = cand_xy(r, c, d)
                        rad = 7.5
                        cands_svg.append(
                            f'    <circle class="sd-hl sd-{role}" cx="{cx:.1f}" cy="{cy:.1f}" r="{rad}"/>'
                        )
                        cands_svg.append(
                            f'    <text class="sd-cand-hl-text" x="{cx:.1f}" y="{cy:.1f}">{d}</text>'
                        )
                        if role == "elim":
                            elims_svg.append(
                                f'    <line class="sd-elim-x" x1="{cx-5:.1f}" y1="{cy-5:.1f}" x2="{cx+5:.1f}" y2="{cy+5:.1f}"/>'
                            )
                            elims_svg.append(
                                f'    <line class="sd-elim-x" x1="{cx+5:.1f}" y1="{cy-5:.1f}" x2="{cx-5:.1f}" y2="{cy+5:.1f}"/>'
                            )

        # Links
        if "links" in mk:
            ltype = mk.get("type", "strong")
            for a_ref, b_ref in mk["links"]:
                r1, c1, d1 = parse_ref(a_ref)
                r2, c2, d2 = parse_ref(b_ref)
                x1, y1 = cand_xy(r1, c1, d1) if d1 else cell_center(r1, c1)
                x2, y2 = cand_xy(r2, c2, d2) if d2 else cell_center(r2, c2)
                links_svg.append(
                    f'    <line class="sd-link sd-{ltype}" x1="{x1:.1f}" y1="{y1:.1f}" x2="{x2:.1f}" y2="{y2:.1f}"/>'
                )

    out.extend(houses_svg)
    out.extend(cells_svg)
    out.extend(cands_svg)
    out.extend(values_svg)
    out.extend(links_svg)
    out.extend(elims_svg)
    out.append("  </g>")
    return "\n".join(out)


def render_example(tech: dict, ex: dict) -> str:
    grid = parse_grid(ex["grid"])
    cands = parse_cands(grid, ex.get("cands", "auto"))
    frames = ex["frames"]
    total = len(frames)
    aria = html.escape(f'{tech["name"]["en"]} - Example {ex["id"]}')

    parts = [
        f'<svg class="sd-board" viewBox="0 0 {SIZE} {SIZE}" data-steps="{total}" role="img" aria-label="{aria}">',
        render_static(grid, cands),
    ]
    for idx, frame in enumerate(frames, start=1):
        parts.append(render_frame(frame, idx))
    parts.append("</svg>")

    # Captions (step 0 + step 1..N; last step active by default for no-JS)
    parts.append('<ol class="sd-captions">')
    parts.append(
        '  <li data-step="0">'
        '<span class="lang-en">Initial puzzle state. Press ▶ to step through.</span>'
        '<span class="lang-vi">Trạng thái bàn cờ ban đầu. Nhấn ▶ để xem từng bước.</span>'
        "</li>"
    )
    for idx, frame in enumerate(frames, start=1):
        cls = ' class="active"' if idx == total else ""
        en = html.escape(frame["caption"]["en"].strip())
        vi = html.escape(frame["caption"]["vi"].strip())
        parts.append(
            f'  <li data-step="{idx}"{cls}>'
            f'<span class="lang-en">{en}</span>'
            f'<span class="lang-vi">{vi}</span>'
            "</li>"
        )
    parts.append("</ol>")
    return "\n".join(parts) + "\n"


def build_all() -> None:
    SVG_OUT_DIR.mkdir(parents=True, exist_ok=True)
    APP_OUT_DIR.mkdir(parents=True, exist_ok=True)

    index = []
    files = sorted(SRC_DIR.rglob("*.yaml")) if SRC_DIR.exists() else []
    for f in files:
        tech = yaml.safe_load(f.read_text(encoding="utf-8"))
        ex_meta = []
        for ex in tech["examples"]:
            frag = render_example(tech, ex)
            out_path = SVG_OUT_DIR / f'{tech["id"]}-{ex["id"]}.svg.html'
            out_path.write_text(frag, encoding="utf-8")
            ex_meta.append(
                {
                    "id": ex["id"],
                    "steps": len(ex["frames"]),
                    "captions": [fr["caption"] for fr in ex["frames"]],
                }
            )
        index.append(
            {
                "id": tech["id"],
                "category": tech["category"],
                "level": tech["level"],
                "name": tech["name"],
                "summary": tech["summary"],
                "examples": ex_meta,
            }
        )

    (APP_OUT_DIR / "index.json").write_text(
        json.dumps(index, ensure_ascii=False, indent=2) + "\n", encoding="utf-8"
    )
    print(f"Generated SVG fragments for {len(index)} technique(s) in {SVG_OUT_DIR.relative_to(ROOT)}")


if __name__ == "__main__":
    build_all()

