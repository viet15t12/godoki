#!/usr/bin/env python3
"""Validate all Sudoku technique YAML files against SPEC.md schema."""

import re
import sys
from pathlib import Path
import yaml

ROOT = Path(__file__).resolve().parent.parent
TECH_DIR = ROOT / "techniques"

CATEGORIES = {
    "singles",
    "intersections",
    "subsets",
    "fish",
    "sdp",
    "uniqueness",
    "wings",
    "misc",
    "coloring",
    "chains",
    "als",
    "last-resort",
}

ROLES = {
    "house",
    "base",
    "cover",
    "fin",
    "target",
    "elim",
    "place",
    "color-a",
    "color-b",
    "chain-on",
    "chain-off",
    "als-a",
    "als-b",
    "als-c",
    "warn",
}

CELL_RE = re.compile(r"^r[1-9]c[1-9]$")
CAND_RE = re.compile(r"^r[1-9]c[1-9]#[1-9]$")
REF_RE = re.compile(r"^r[1-9]c[1-9](#[1-9])?$")
HOUSE_RE = re.compile(r"^[rcb][1-9]$")
GRID_RE = re.compile(r"^[0-9.]{81}$")


def check_bilingual(obj, field_path, errors):
    if not isinstance(obj, dict):
        errors.append(f"{field_path}: must be a mapping with 'en' and 'vi'")
        return
    for lang in ("en", "vi"):
        val = obj.get(lang)
        if not isinstance(val, str) or not val.strip():
            errors.append(f"{field_path}.{lang}: missing or empty")


def validate_file(path: Path) -> list[str]:
    errors = []
    try:
        data = yaml.safe_load(path.read_text(encoding="utf-8"))
    except Exception as exc:
        return [f"YAML parse error: {exc}"]

    if not isinstance(data, dict):
        return ["Root must be a YAML mapping"]

    tid = data.get("id")
    if not isinstance(tid, str) or not tid:
        errors.append("id: required non-empty string")
    elif tid != path.stem:
        errors.append(f"id: '{tid}' does not match filename '{path.stem}'")

    cat = data.get("category")
    if cat not in CATEGORIES:
        errors.append(f"category: '{cat}' not in allowed set")

    lvl = data.get("level")
    if not isinstance(lvl, int) or not (1 <= lvl <= 6):
        errors.append(f"level: must be int 1..6, got {lvl!r}")

    for field in ("name", "summary", "rule"):
        check_bilingual(data.get(field), field, errors)
    if "how_to_find" in data and data["how_to_find"] is not None:
        check_bilingual(data["how_to_find"], "how_to_find", errors)

    examples = data.get("examples")
    if not isinstance(examples, list) or not examples:
        errors.append("examples: must be a non-empty list")
        return errors

    for i, ex in enumerate(examples):
        prefix = f"examples[{i}]"
        if not isinstance(ex, dict):
            errors.append(f"{prefix}: must be a mapping")
            continue
        if "id" not in ex:
            errors.append(f"{prefix}.id: required")
        grid = ex.get("grid")
        if not isinstance(grid, str) or not GRID_RE.match(grid):
            errors.append(f"{prefix}.grid: must be 81 chars of 0-9 or '.'")

        cands = ex.get("cands", "auto")
        if cands != "auto":
            if not isinstance(cands, str) or len(cands.split(",")) != 81:
                errors.append(f"{prefix}.cands: must be 'auto' or 81 comma-separated tokens")

        result = ex.get("result")
        if not isinstance(result, dict):
            errors.append(f"{prefix}.result: required mapping")
        else:
            for key in ("eliminations", "placements"):
                items = result.get(key, [])
                if not isinstance(items, list):
                    errors.append(f"{prefix}.result.{key}: must be a list")
                    continue
                for ref in items:
                    if not isinstance(ref, str) or not CAND_RE.match(ref):
                        errors.append(f"{prefix}.result.{key}: invalid ref '{ref}' (expected rXcY#D)")

        frames = ex.get("frames")
        if not isinstance(frames, list) or not frames:
            errors.append(f"{prefix}.frames: must be a non-empty list")
            continue

        for j, fr in enumerate(frames):
            fprefix = f"{prefix}.frames[{j}]"
            if not isinstance(fr, dict):
                errors.append(f"{fprefix}: must be a mapping")
                continue
            check_bilingual(fr.get("caption"), f"{fprefix}.caption", errors)
            marks = fr.get("marks", [])
            if not isinstance(marks, list):
                errors.append(f"{fprefix}.marks: must be a list")
                continue
            for k, mk in enumerate(marks):
                mprefix = f"{fprefix}.marks[{k}]"
                if not isinstance(mk, dict):
                    errors.append(f"{mprefix}: must be a mapping")
                    continue
                if "role" in mk and mk["role"] not in ROLES:
                    errors.append(f"{mprefix}.role: invalid role '{mk['role']}'")
                for h in mk.get("houses", []):
                    if not isinstance(h, str) or not HOUSE_RE.match(h):
                        errors.append(f"{mprefix}.houses: invalid house '{h}'")
                for c in mk.get("cells", []):
                    if not isinstance(c, str) or not CELL_RE.match(c):
                        errors.append(f"{mprefix}.cells: invalid cell '{c}'")
                if "digit" in mk:
                    d = mk["digit"]
                    if not isinstance(d, int) or not (1 <= d <= 9):
                        errors.append(f"{mprefix}.digit: must be int 1..9")
                if "digits" in mk:
                    if not isinstance(mk["digits"], list) or not all(
                        isinstance(d, int) and 1 <= d <= 9 for d in mk["digits"]
                    ):
                        errors.append(f"{mprefix}.digits: must be list of int 1..9")
                if "links" in mk:
                    ltype = mk.get("type", "strong")
                    if ltype not in ("strong", "weak"):
                        errors.append(f"{mprefix}.type: must be 'strong' or 'weak'")
                    for pair in mk["links"]:
                        if not isinstance(pair, list) or len(pair) != 2:
                            errors.append(f"{mprefix}.links: each link must be a pair [a, b]")
                            continue
                        for ref in pair:
                            if not isinstance(ref, str) or not REF_RE.match(ref):
                                errors.append(f"{mprefix}.links: invalid ref '{ref}'")

    return errors


def main() -> int:
    files = sorted(TECH_DIR.rglob("*.yaml")) if TECH_DIR.exists() else []
    if not files:
        print(f"No YAML files found in {TECH_DIR}", file=sys.stderr)
        return 1

    failed = 0
    for f in files:
        errs = validate_file(f)
        if errs:
            failed += 1
            print(f"FAIL {f.relative_to(ROOT)}:")
            for e in errs:
                print(f"  - {e}")
        else:
            print(f"OK   {f.relative_to(ROOT)}")

    print(f"\nValidated {len(files)} file(s), {failed} failed.")
    return 1 if failed else 0


if __name__ == "__main__":
    raise SystemExit(main())

