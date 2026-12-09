from pathlib import Path
import html
import yaml

ROOT = Path(__file__).resolve().parent
TECH_DIR = ROOT / "techniques"
SVG_DIR = ROOT / "build" / "svg"

LEVEL_NAMES = {
    1: {"en": "Easy", "vi": "Dễ"},
    2: {"en": "Medium", "vi": "Trung bình"},
    3: {"en": "Hard", "vi": "Khó"},
    4: {"en": "Expert", "vi": "Chuyên gia"},
    5: {"en": "Master", "vi": "Bậc thầy"},
    6: {"en": "Extreme", "vi": "Cực khó"},
}


def _load_techniques():
    techs = {}
    if not TECH_DIR.exists():
        return techs
    for f in sorted(TECH_DIR.rglob("*.yaml")):
        t = yaml.safe_load(f.read_text(encoding="utf-8"))
        if t and "id" in t:
            techs[t["id"]] = t
    return techs


def _lang_inline(d):
    en = html.escape(str(d.get("en", "")).strip())
    vi = html.escape(str(d.get("vi", "")).strip())
    return f'<span class="lang-en">{en}</span><span class="lang-vi">{vi}</span>'


def _lang_block(d):
    def fmt(text):
        parts = [p.strip() for p in str(text).strip().split("\n\n") if p.strip()]
        return "".join(f"<p>{html.escape(p).replace(chr(10), '<br>')}</p>" for p in parts)

    return f'<div class="lang-en">{fmt(d.get("en", ""))}</div><div class="lang-vi">{fmt(d.get("vi", ""))}</div>'


def define_env(env):
    techs = _load_techniques()

    @env.macro
    def sudoku_meta(tid):
        t = techs[tid]
        lvl = t["level"]
        lvl_name = LEVEL_NAMES.get(lvl, {"en": f"Level {lvl}", "vi": f"Cấp {lvl}"})
        cat = html.escape(str(t["category"]))
        return (
            f'<div class="sd-meta">'
            f'<span class="sd-badge sd-level-{lvl}">Lv.{lvl} · {_lang_inline(lvl_name)}</span>'
            f'<span class="sd-badge sd-cat">{cat}</span>'
            f"</div>"
        )

    @env.macro
    def sudoku_summary(tid):
        t = techs[tid]
        return f'<p class="sd-summary"><strong>{_lang_inline(t["name"])}</strong>: {_lang_inline(t["summary"])}</p>'

    @env.macro
    def sudoku_rule(tid):
        t = techs[tid]
        return f'<div class="sd-text-block">{_lang_block(t["rule"])}</div>'

    @env.macro
    def sudoku_how_to_find(tid):
        t = techs[tid]
        if not t.get("how_to_find"):
            return ""
        return f'<div class="sd-text-block">{_lang_block(t["how_to_find"])}</div>'

    @env.macro
    def sudoku_lesson(tid, example=1):
        frag_path = SVG_DIR / f"{tid}-{example}.svg.html"
        if not frag_path.exists():
            return f'<div class="admonition warning"><p>Missing SVG fragment: <code>{frag_path.name}</code>. Run <code>python3 tools/gen_svg.py</code>.</p></div>'
        frag = frag_path.read_text(encoding="utf-8")
        return (
            f'<div class="sd-lesson" tabindex="0" data-tech="{html.escape(tid)}" data-example="{example}">'
            f"{frag}"
            '<div class="sd-controls" role="group" aria-label="Điều khiển từng bước">'
            '<button type="button" class="sd-btn sd-reset" title="Về đầu (Home)" aria-label="Về đầu">⏮</button>'
            '<button type="button" class="sd-btn sd-prev" title="Bước trước (←)" aria-label="Bước trước">◀</button>'
            '<span class="sd-pos" aria-live="polite">0/0</span>'
            '<button type="button" class="sd-btn sd-next" title="Bước sau (→)" aria-label="Bước sau">▶</button>'
            '<button type="button" class="sd-btn sd-play" title="Tự phát / Dừng (Space)" aria-label="Tự phát hoặc dừng">⏯</button>'
            "</div>"
            "</div>"
        )

