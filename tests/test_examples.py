#!/usr/bin/env python3
"""Verify consistency and candidate validity of every technique example in techniques/."""

import sys
from pathlib import Path
import yaml

ROOT = Path(__file__).resolve().parent.parent
sys.path.insert(0, str(ROOT / "tools"))

from gen_svg import parse_cands, parse_grid, parse_ref  # noqa: E402

TECH_DIR = ROOT / "techniques"


def check_grid_valid(grid: list[list[int]]) -> list[str]:
    errs = []
    for r in range(9):
        seen = set()
        for c in range(9):
            v = grid[r][c]
            if v:
                if v in seen:
                    errs.append(f"Duplicate {v} in row {r+1}")
                seen.add(v)
    for c in range(9):
        seen = set()
        for r in range(9):
            v = grid[r][c]
            if v:
                if v in seen:
                    errs.append(f"Duplicate {v} in col {c+1}")
                seen.add(v)
    for br in range(3):
        for bc in range(3):
            seen = set()
            for dr in range(3):
                for dc in range(3):
                    v = grid[br * 3 + dr][bc * 3 + dc]
                    if v:
                        if v in seen:
                            errs.append(f"Duplicate {v} in box {br*3 + bc + 1}")
                        seen.add(v)
    return errs


def verify_example(tid: str, ex: dict) -> list[str]:
    errs = []
    eid = ex["id"]
    grid = parse_grid(ex["grid"])
    errs.extend(f"[{tid}#{eid}] {e}" for e in check_grid_valid(grid))
    cands = parse_cands(grid, ex.get("cands", "auto"))

    # Check that explicit candidates don't conflict with givens
    for r in range(9):
        for c in range(9):
            if not cands[(r, c)]:
                continue
            peers = set()
            for k in range(9):
                if grid[r][k]:
                    peers.add(grid[r][k])
                if grid[k][c]:
                    peers.add(grid[k][c])
            br, bc = (r // 3) * 3, (c // 3) * 3
            for dr in range(3):
                for dc in range(3):
                    if grid[br + dr][bc + dc]:
                        peers.add(grid[br + dr][bc + dc])
            overlap = cands[(r, c)] & peers
            if overlap:
                errs.append(f"[{tid}#{eid}] r{r+1}c{c+1} has candidates {sorted(overlap)} conflicting with givens")

    # Check result placements and eliminations exist in candidates
    res = ex.get("result", {})
    for key in ("placements", "eliminations"):
        for ref in res.get(key, []):
            r, c, d = parse_ref(ref)
            if d not in cands[(r, c)]:
                errs.append(f"[{tid}#{eid}] result.{key} ref {ref} not in candidates {sorted(cands[(r, c)])}")

    # Check frame marks reference existing candidates when digit(s) specified
    for idx, fr in enumerate(ex.get("frames", []), start=1):
        for mk in fr.get("marks", []):
            digits = []
            if "digit" in mk:
                digits = [mk["digit"]]
            elif "digits" in mk:
                digits = list(mk["digits"])
            if digits:
                for cref in mk.get("cells", []):
                    r, c, _ = parse_ref(cref)
                    for d in digits:
                        if d not in cands[(r, c)]:
                            errs.append(
                                f"[{tid}#{eid}] frame {idx} mark {cref}#{d} not in candidates {sorted(cands[(r, c)])}"
                            )
            for pair in mk.get("links", []):
                for ref in pair:
                    r, c, d = parse_ref(ref)
                    if d is not None and d not in cands[(r, c)]:
                        errs.append(
                            f"[{tid}#{eid}] frame {idx} link {ref} not in candidates {sorted(cands[(r, c)])}"
                        )

    return errs


def main() -> int:
    files = sorted(TECH_DIR.rglob("*.yaml"))
    all_errs = []
    total_ex = 0
    for f in files:
        tech = yaml.safe_load(f.read_text(encoding="utf-8"))
        for ex in tech["examples"]:
            total_ex += 1
            errs = verify_example(tech["id"], ex)
            if errs:
                all_errs.extend(errs)
            else:
                print(f"PASS {tech['id']} (example {ex['id']})")

    if all_errs:
        print("\nFAILURES:", file=sys.stderr)
        for e in all_errs:
            print(f"  - {e}", file=sys.stderr)
        return 1

    print(f"\nAll {total_ex} example(s) across {len(files)} technique(s) passed.")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())

