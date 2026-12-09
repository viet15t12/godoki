# SPEC: Tài liệu kỹ thuật giải Sudoku (MkDocs + SVG động) và tích hợp vào app

> Mục tiêu: viết nội dung mỗi kỹ thuật **một lần** dưới dạng dữ liệu (YAML), từ đó sinh ra
> (1) trang MkDocs có minh hoạ SVG từng bước, và (2) bài học / gợi ý / luyện tập trong app Sudoku (Godoki).
> Không vẽ SVG tay. Không viết lại nội dung ở hai nơi.

---

## 1. Phạm vi và nguyên tắc

| Nguyên tắc | Nội dung |
|---|---|
| Một nguồn duy nhất | YAML là nguồn sự thật cho tên, mô tả, ví dụ, các bước minh hoạ |
| Một renderer | Một hàm `render()` sinh SVG, dùng chung cho MkDocs và app |
| Theme bằng CSS variable | Màu không gán cứng trong SVG, đổi theme game / dark mode MkDocs đều ăn |
| Stepper thay animation tự chạy | Người học dừng lại, tới/lui từng bước; có nút phát tự động |
| Song ngữ | Mọi chuỗi hiển thị có `en` và `vi`; mặc định EN, bản dịch VI có sẵn (khớp site MkDocs song ngữ đã có) |
| Kiểm chứng tự động | Mỗi ví dụ phải được solver xác nhận (xem mục 10) |
| Nội dung tự viết | Danh sách kỹ thuật tham khảo cấu trúc HoDoKu, nhưng lời giải thích và đề ví dụ tự viết, không sao chép chữ/hình |

Ngoài phạm vi giai đoạn đầu: ALS Chain, Death Blossom, Forcing Net, Kraken Fish, Brute Force (xem mục 12).

---

## 2. Kiến trúc tổng thể

```
techniques/*.yaml  ──►  tools/gen_svg.py (renderer)  ──►  build/svg/<id>-<n>.svg
        │                        │                               │
        │                        ├──► MkDocs macro (inline SVG) ─┴─► site (docs/)
        │                        └──► app: bài học / gợi ý / luyện tập
        └──► solver finders (so khớp bằng test, mục 10)
```

- **Build time:** `gen_svg.py` đọc YAML, ghi SVG vào `build/svg/`.
- **MkDocs:** macro chèn SVG **inline** (để CSS variable và JS tác động được).
- **App:** đóng gói SVG đã sinh + YAML; app hiển thị SVG và có stepper riêng. Chỉ viết renderer bản địa nếu cần vẽ trực tiếp lên bàn cờ đang chơi.

---

## 3. Cấu trúc thư mục

```
sudoku-techniques/
├─ techniques/                 # nguồn dữ liệu
│  ├─ singles/
│  │   ├─ full-house.yaml
│  │   ├─ hidden-single.yaml
│  │   └─ naked-single.yaml
│  ├─ intersections/
│  ├─ subsets/
│  ├─ fish/
│  ├─ sdp/                     # single digit patterns
│  ├─ uniqueness/
│  ├─ wings/
│  ├─ misc/
│  ├─ coloring/
│  ├─ chains/
│  ├─ als/
│  └─ last-resort/
├─ tools/
│  ├─ gen_svg.py               # renderer: YAML -> SVG
│  ├─ validate.py              # kiểm tra schema YAML
│  └─ gen_pages.py             # (tuỳ chọn) sinh khung file md cho từng kỹ thuật
├─ assets/
│  ├─ sudoku.css               # biến màu + style SVG
│  └─ stepper.js               # điều khiển bước
├─ docs/                       # nguồn MkDocs
│  ├─ index.md
│  └─ techniques/
│     ├─ singles.md            # chứa {{ sudoku_lesson("hidden-single") }} ...
│     └─ ...
├─ main.py                     # định nghĩa macro cho mkdocs-macros-plugin
├─ mkdocs.yml
└─ tests/
   └─ test_examples.py         # solver xác nhận từng ví dụ
```

---

## 4. Schema YAML

### 4.1 Ký hiệu

| Ký hiệu | Ý nghĩa | Ví dụ |
|---|---|---|
| `rXcY` | ô hàng X, cột Y (1–9) | `r2c3` |
| `rXcY#D` | ứng viên D trong ô rXcY | `r2c3#5` |
| `rX` / `cY` / `bZ` | cả hàng / cột / khối (1–9) | `r2`, `c7`, `b5` |

### 4.2 File kỹ thuật

```yaml
id: x-wing                 # slug duy nhất, trùng tên file
category: fish             # singles | intersections | subsets | fish | sdp | uniqueness | wings | misc | coloring | chains | als | last-resort
level: 4                   # 1..6, khớp 6 cấp độ Godoki (mục 9.4)
phase: 1                   # giai đoạn triển khai (mục 12)
name:
  en: X-Wing
  vi: X-Wing
summary:                   # 1-3 câu
  en: "A digit is limited to the same two columns in two different rows..."
  vi: "Một chữ số chỉ có thể nằm ở cùng hai cột trong hai hàng khác nhau..."
rule:                      # luật suy luận, viết ngắn, có thể nhiều đoạn
  en: |
    If ...
  vi: |
    Nếu ...
how_to_find:               # cách tìm (tương ứng mục "How to find them")
  en: |
    ...
  vi: |
    ...
related: [swordfish, skyscraper]
examples:
  - id: 1
    grid: "004300209005009001070060043006002087190007400050083000600000105003508690042910300"   # 81 ký tự, 0 hoặc . là ô trống
    cands: auto            # auto = tự tính ứng viên cơ bản từ grid; hoặc chuỗi 81 token cách nhau dấu phẩy (token rỗng = ô đã có số)
    result:                # kết quả mà solver phải tái hiện (dùng cho test)
      eliminations: [r7c3#5, r4c7#5]
      placements: []
    frames:
      - caption:
          en: "In row 2, digit 5 has only two places."
          vi: "Ở hàng 2, chữ số 5 chỉ có hai vị trí."
        marks:
          - {houses: [r2], role: house}
          - {cells: [r2c3, r2c7], digit: 5, role: base}
          - {links: [[r2c3#5, r2c7#5]], type: strong}
      - caption: {en: "...", vi: "..."}
        marks:
          - {cells: [r5c3, r5c7], digit: 5, role: base}
      - caption: {en: "...", vi: "..."}
        marks:
          - {cells: [r7c3, r4c7], digit: 5, role: elim}
exercises:                 # dùng cho chế độ luyện tập trong app
  - grid: "..."
    cands: "..."
    expect: {technique: x-wing, eliminations: [r1c4#5]}
```

### 4.3 Marks

| Khoá | Kiểu | Ghi chú |
|---|---|---|
| `cells` | list `rXcY` | cần với `role` ở mức ô hoặc ứng viên |
| `digit` / `digits` | số hoặc list | có thì tô ở mức **ứng viên**; không có thì tô cả **ô** |
| `houses` | list `rX/cY/bZ` | tô nền cả hàng/cột/khối |
| `role` | xem 4.4 | quyết định màu và kiểu nét |
| `links` | list cặp `ref` | dây nối giữa hai ô hoặc hai ứng viên |
| `type` | `strong` / `weak` | cho `links`; strong = nét liền, weak = nét đứt |

Quy ước frame: mỗi frame **cộng dồn** lên frame trước (frame n hiện toàn bộ mark của 1..n). Frame cuối thường là bước loại bỏ/điền số. Dùng `reset: true` trong frame nếu muốn xoá mark cũ.

### 4.4 Bộ vai trò (`role`) và màu

Bộ từ vựng cố định cho mọi kỹ thuật. Mỗi role có biến CSS riêng, và có dấu hiệu phụ ngoài màu (mục cuối bảng).

| role | Dùng cho | CSS variable | Dấu hiệu phụ (không chỉ dựa vào màu) |
|---|---|---|---|
| `house` | hàng/cột/khối đang xét | `--sd-house` | nền nhạt |
| `base` | ứng viên/ô cơ sở của mẫu | `--sd-base` | nền đặc |
| `cover` | ô/house phủ (fish, ALS) | `--sd-cover` | nền khác sắc |
| `fin` | fin / sashimi | `--sd-fin` | viền đậm |
| `target` | ứng viên được chỉ ra (ví dụ ô then chốt) | `--sd-target` | viền kép |
| `elim` | ứng viên bị loại | `--sd-elim` | **gạch chéo** + màu đỏ |
| `place` | số được điền | `--sd-place` | chữ lớn, đậm |
| `color-a`, `color-b` | hai màu coloring | `--sd-col-a`, `--sd-col-b` | chữ A / B nhỏ ở góc ô |
| `chain-on`, `chain-off` | ứng viên bật/tắt trong chain | `--sd-on`, `--sd-off` | vòng tròn đặc / rỗng |
| `als-a`, `als-b`, `als-c` | các ALS | `--sd-als-a/b/c` | viền khác nét |
| `warn` | ô gây mâu thuẫn / ô xét độc nhất | `--sd-warn` | dấu `!` |

---

## 5. Renderer SVG (`tools/gen_svg.py`)

### 5.1 Hình học

- Ô vuông `CELL = 50`, lề `PAD = 10`, `viewBox = "0 0 470 470"`.
- Ô (r, c) (0-based): góc trên trái = `(PAD + c*CELL, PAD + r*CELL)`.
- Ứng viên `d` (1–9) nằm trong lưới 3x3 mini: `i=(d-1)%3`, `j=(d-1)//3`, tâm = `(x + CELL/6 + i*CELL/3, y + CELL/6 + j*CELL/3)`.
- Đường lưới mảnh giữa ô, đường dày giữa khối.

### 5.2 Thứ tự lớp (dưới lên)

1. `layer-house`: nền hàng/cột/khối
2. `layer-cell`: nền ô (role mức ô)
3. `layer-grid`: đường lưới
4. `layer-cand`: ứng viên + highlight ứng viên (hình tròn/chữ nhật nền)
5. `layer-value`: số đã có (given in đậm, người điền màu khác)
6. `layer-link`: dây strong/weak (đường thẳng; chain dài có thể dùng đường cong)
7. `layer-elim`: gạch chéo ứng viên bị loại

### 5.3 Cấu trúc SVG đầu ra

```xml
<svg class="sd-board" viewBox="0 0 470 470" data-steps="3" role="img" aria-label="...">
  <g class="sd-static">      <!-- lưới + số/ứng viên gốc, không đổi theo bước -->
    ...
  </g>
  <g class="sd-frame" data-step="1">   <!-- chỉ chứa mark của riêng frame 1 -->
    <rect class="sd-hl sd-base" .../>
    <line class="sd-link sd-strong" .../>
  </g>
  <g class="sd-frame" data-step="2"> ... </g>
  <g class="sd-frame" data-step="3"> ... </g>
</svg>
<ol class="sd-captions">
  <li data-step="1"><span class="lang-en">...</span><span class="lang-vi">...</span></li>
  ...
</ol>
```

`sd-frame` n hiện khi `n <= bước hiện tại` (cộng dồn). Nếu frame có `reset: true`, renderer xuất `data-reset="true"` và stepper ẩn các frame trước nó.

### 5.4 Khung code

```python
# tools/gen_svg.py
import re, yaml
from pathlib import Path

CELL, PAD = 50, 10

def cell_xy(r, c):
    return PAD + c * CELL, PAD + r * CELL

def cand_xy(r, c, d):
    x, y = cell_xy(r, c)
    i, j = (d - 1) % 3, (d - 1) // 3
    return x + CELL / 6 + i * CELL / 3, y + CELL / 6 + j * CELL / 3

REF = re.compile(r"^r(\d)c(\d)(?:#(\d))?$")
def parse_ref(s):
    m = REF.match(s)
    r, c, d = int(m[1]) - 1, int(m[2]) - 1, m[3]
    return r, c, (int(d) if d else None)

def auto_cands(grid):
    """Trả về dict (r,c) -> set các ứng viên cơ bản. Ô đã có số -> set()."""
    ...

def render_frame(frame, step):
    out = [f'<g class="sd-frame" data-step="{step}">']
    for mk in frame["marks"]:
        role = mk.get("role", "base")
        ...  # houses -> rect nền; cells(+digit) -> highlight; links -> line
    out.append("</g>")
    return "\n".join(out)

def render_example(tech, ex):
    ...  # ghép static + frames + captions
    return svg_str

def build_all(src="techniques", dst="build/svg"):
    for f in Path(src).rglob("*.yaml"):
        tech = yaml.safe_load(f.read_text(encoding="utf-8"))
        for ex in tech["examples"]:
            out = Path(dst) / f'{tech["id"]}-{ex["id"]}.svg.html'   # fragment inline
            out.parent.mkdir(parents=True, exist_ok=True)
            out.write_text(render_example(tech, ex), encoding="utf-8")

if __name__ == "__main__":
    build_all()
```

Ghi chú: file đầu ra là **fragment HTML** (SVG + danh sách caption) để nhúng inline. Nếu app cần SVG thuần, xuất thêm `.svg` cho từng frame (dùng cho ảnh tĩnh / thumbnail).

---

## 6. CSS (`assets/sudoku.css`)

```css
:root {
  --sd-bg: #ffffff;  --sd-line: #94a3b8;  --sd-line-thick: #1e293b;
  --sd-given: #0f172a;  --sd-cand: #64748b;
  --sd-house: #e0f2fe;  --sd-base: #86efac;  --sd-cover: #fde68a;
  --sd-fin: #fdba74;    --sd-target: #93c5fd; --sd-elim: #ef4444;
  --sd-place: #16a34a;  --sd-col-a: #a5b4fc;  --sd-col-b: #fda4af;
  --sd-on: #22c55e;     --sd-off: #f59e0b;
  --sd-als-a: #c4b5fd;  --sd-als-b: #67e8f9;  --sd-als-c: #fca5a5;
  --sd-warn: #f43f5e;
}
/* Dark mode của MkDocs Material */
[data-md-color-scheme="slate"] {
  --sd-bg: #0f172a; --sd-line: #475569; --sd-line-thick: #cbd5e1;
  --sd-given: #f1f5f9; --sd-cand: #94a3b8;
  --sd-house: #1e3a5f; --sd-base: #166534; --sd-cover: #854d0e;
  /* ... các role còn lại */
}
/* Theme của game: mỗi theme là một khối override cùng bộ biến */
.theme-light-yellow { --sd-bg: #fffbeb; /* ... */ }

.sd-board        { width: 100%; max-width: 480px; background: var(--sd-bg); }
.sd-frame        { opacity: 0; transition: opacity .25s; pointer-events: none; }
.sd-frame.active { opacity: 1; }
.sd-elim-x       { stroke: var(--sd-elim); stroke-width: 2; }
.sd-strong       { stroke-width: 2.5; }
.sd-weak         { stroke-width: 1.5; stroke-dasharray: 4 3; }
.sd-captions li  { display: none; }
.sd-captions li.active { display: list-item; }
@media (prefers-reduced-motion: reduce) { .sd-frame { transition: none; } }
```

Quy tắc: SVG và CSS **chỉ** tham chiếu `var(--sd-*)`. Thêm theme mới = thêm một khối override biến, không đụng renderer.

---

## 7. Stepper (`assets/stepper.js`)

Yêu cầu:
- Nút: Trước, Sau, Phát/Dừng, Về đầu. Phím tắt: ← → và Space khi widget đang focus.
- Hiện `.sd-frame` có `data-step <= n`; hiện caption đúng bước; ẩn frame trước `data-reset`.
- Không JS: hiển thị frame cuối (mặc định thêm class `active` cho mọi frame trong HTML, JS khi chạy sẽ ghi đè).
- Tôn trọng `prefers-reduced-motion` (không tự phát).
- Hỗ trợ nhiều widget trên một trang.

```js
// assets/stepper.js
function initStepper(root) {
  const svg = root.querySelector('.sd-board');
  const frames = [...svg.querySelectorAll('.sd-frame')];
  const caps = [...root.querySelectorAll('.sd-captions li')];
  const total = frames.length;
  let n = total, timer = null;

  function show(k) {
    n = Math.max(0, Math.min(total, k));
    let from = 1;
    frames.forEach(f => { if (f.dataset.reset === 'true' && +f.dataset.step <= n) from = +f.dataset.step; });
    frames.forEach(f => {
      const s = +f.dataset.step;
      f.classList.toggle('active', s >= from && s <= n);
    });
    caps.forEach(c => c.classList.toggle('active', +c.dataset.step === n));
    root.querySelector('.sd-pos').textContent = `${n}/${total}`;
  }
  function stop() { clearInterval(timer); timer = null; }
  function play() {
    if (timer) return stop();
    if (n >= total) show(0);
    timer = setInterval(() => { if (n >= total) return stop(); show(n + 1); }, 1500);
  }

  root.querySelector('.sd-prev').onclick  = () => { stop(); show(n - 1); };
  root.querySelector('.sd-next').onclick  = () => { stop(); show(n + 1); };
  root.querySelector('.sd-play').onclick  = play;
  root.querySelector('.sd-reset').onclick = () => { stop(); show(0); };
  show(0);
}
document.querySelectorAll('.sd-lesson').forEach(initStepper);
```

Cấu trúc widget bao ngoài (do macro sinh ra):

```html
<div class="sd-lesson" tabindex="0">
  <!-- svg.sd-board + ol.sd-captions -->
  <div class="sd-controls">
    <button class="sd-reset">⏮</button><button class="sd-prev">◀</button>
    <span class="sd-pos">0/3</span>
    <button class="sd-next">▶</button><button class="sd-play">⏯</button>
  </div>
</div>
```

---

## 8. Tích hợp MkDocs

### 8.1 `mkdocs.yml`

```yaml
theme:
  name: material
  palette:
    - scheme: default
    - scheme: slate
plugins:
  - search
  - macros:
      module_name: main
extra_css:
  - assets/sudoku.css
extra_javascript:
  - assets/stepper.js
```

(Đặt `assets/` trong `docs/` hoặc đặt đường dẫn tương ứng; nếu dùng chung site với LPIC/CCNA/AWS thì gom kỹ thuật Sudoku vào một mục riêng trong `nav`.)

### 8.2 Macro (`main.py`)

```python
import yaml
from pathlib import Path

TECH = {}
for f in Path("techniques").rglob("*.yaml"):
    t = yaml.safe_load(f.read_text(encoding="utf-8"))
    TECH[t["id"]] = t

def lang(d):
    return f'<span class="lang-en">{d["en"]}</span><span class="lang-vi">{d["vi"]}</span>'

def define_env(env):
    @env.macro
    def sudoku_lesson(tid, example=1):
        frag = Path(f"build/svg/{tid}-{example}.svg.html").read_text(encoding="utf-8")
        return (f'<div class="sd-lesson" tabindex="0">{frag}'
                '<div class="sd-controls"><button class="sd-reset">⏮</button>'
                '<button class="sd-prev">◀</button><span class="sd-pos"></span>'
                '<button class="sd-next">▶</button><button class="sd-play">⏯</button></div></div>')

    @env.macro
    def sudoku_summary(tid):
        t = TECH[tid]
        return f'**{lang(t["name"])}**: {lang(t["summary"])}'

    @env.macro
    def sudoku_rule(tid):
        return lang(TECH[tid]["rule"])
```

Quy trình build: `python tools/gen_svg.py && mkdocs build`.

### 8.3 Mẫu một trang (`docs/techniques/fish.md`)

```markdown
# Fish

## X-Wing
{{ sudoku_summary("x-wing") }}

{{ sudoku_lesson("x-wing", 1) }}

### Rule
{{ sudoku_rule("x-wing") }}
```

Song ngữ: dùng đúng cặp class `lang-en` / `lang-vi` như cơ chế nút dịch/bôi đen đã làm cho site LPIC để hai bên đồng bộ; nếu tên class khác, chỉ cần đổi hàm `lang()`.

### 8.4 Bố cục mỗi trang kỹ thuật

1. Khái niệm ngắn (summary).
2. Sơ đồ mẫu tổng quát (một ví dụ gọn).
3. Ví dụ chi tiết có stepper (1–2 ví dụ).
4. Cách tìm (how_to_find).
5. Bài tập nhỏ (tuỳ chọn, liên kết sang chế độ luyện tập trong app).

---

## 9. Tích hợp vào app

### 9.1 Cấu trúc `Hint` dùng chung

Cùng cấu trúc với `frames` của YAML nên cùng renderer vẽ được:

```
Hint {
  technique_id : string            // "x-wing"
  level        : int               // 1..6
  placements   : [ {cell, digit} ]
  eliminations : [ {cell, digit} ]
  frames       : [ { caption_key, marks[] } ]   // giống schema 4.3
}
```

### 9.2 Giao diện finder trong solver

```
interface TechniqueFinder {
  id()        : string
  find(state) : Hint | null        // tìm lần xuất hiện đầu tiên (hoặc tất cả)
}
```

Solver duyệt các finder theo thứ tự độ khó tăng dần; kỹ thuật dễ nhất áp dụng được là bước tiếp theo.

### 9.3 Ba chức năng dùng chung dữ liệu

| Chức năng | Cách dùng |
|---|---|
| Gợi ý trong game | Tầng 1: tên kỹ thuật. Tầng 2: tô vùng liên quan (frames đầu). Tầng 3: hiện đủ frames và đáp án. Vẽ bằng renderer trên bàn cờ đang chơi |
| Chế độ học | Menu "Kỹ thuật": liệt kê theo `category`/`level`; mỗi bài = summary + rule + ví dụ có stepper (SVG đã sinh sẵn) + how_to_find |
| Luyện tập | Nạp `exercises[]`: đề mà kỹ thuật đó là bước tiếp theo bắt buộc; người chơi chọn ứng viên cần loại; app so với `expect` và phản hồi |

### 9.4 Gắn cấp độ (đề xuất, điều chỉnh theo thiết kế Godoki)

| Level | Tên gợi ý | Kỹ thuật điển hình |
|---|---|---|
| 1 | Easy | Full House, Hidden Single, Naked Single |
| 2 | Medium | Locked Candidates, Naked/Hidden Pair |
| 3 | Hard | Naked/Hidden Triple, Quad, X-Wing, Skyscraper, 2-String Kite, Empty Rectangle |
| 4 | Expert | Swordfish, XY/XYZ/W-Wing, Unique Rectangle, Simple Colors, Finned Fish |
| 5 | Master | X-Chain, XY-Chain, AIC, Sue de Coq, ALS-XZ, Jellyfish, Franken/Mutant |
| 6 | Extreme | ALS Chain, Death Blossom, Forcing Chain/Net, Kraken Fish, Brute Force |

Độ khó của một đề = level của kỹ thuật khó nhất mà solver bắt buộc phải dùng. Có thể dùng cùng cơ chế để gắn thành tựu (ví dụ "Lần đầu dùng X-Wing") vào hệ tag thành tựu.

### 9.5 Đóng gói SVG cho app

- Build: `gen_svg.py` ghi thêm SVG thuần (`build/app/<id>-<n>-<step>.svg`) và `index.json` (id, level, tên EN/VI, số bước, caption).
- App đọc `index.json`, hiển thị SVG theo bước, stepper riêng của app.
- Màu: app áp dụng cùng bộ `--sd-*` cho theme đang chọn (nếu GUI không hỗ trợ CSS variable thì thay biến thành màu cụ thể lúc nạp SVG).

---

## 10. Kiểm thử và đảm bảo chất lượng

| Kiểm tra | Cách làm |
|---|---|
| Schema | `validate.py`: bắt buộc `id/category/level/name/summary/examples`, ref hợp lệ (`rXcY`, 1–9), `role` thuộc bộ cho phép, mọi chuỗi có đủ `en` và `vi` |
| Ví dụ đúng | `tests/test_examples.py`: với mỗi ví dụ, chạy finder cùng id trên `grid/cands`; so `eliminations/placements` với `result`; lệch thì test lỗi |
| Không hồi quy | Chạy trước mỗi `mkdocs build` và trước khi đóng gói app |
| Hiển thị | Chụp ảnh SVG từng ví dụ ở theme sáng và tối, xem bằng mắt khi thêm kỹ thuật mới |
| Truy cập | Có `aria-label`/caption cho SVG; không chỉ phân biệt bằng màu (xem cột "dấu hiệu phụ" ở 4.4) |

---

## 11. Danh mục kỹ thuật (tham khảo cấu trúc HoDoKu)

Cột Phase: 1 = làm trước, 2 = sau, 3 = cuối.

| Nhóm | Kỹ thuật | Level | Phase |
|---|---|---|---|
| Singles | Full House / Last Digit, Hidden Single, Naked Single | 1 | 1 |
| Intersections | Locked Candidates 1 (Pointing), 2 (Claiming) | 2 | 1 |
| Hidden Subsets | Pair | 2 | 1 |
| | Triple, Quadruple | 3 | 1 |
| Naked Subsets | Pair / Locked Pair | 2 | 1 |
| | Triple / Locked Triple, Quadruple | 3 | 1 |
| Basic Fish | X-Wing | 3 | 1 |
| | Swordfish | 4 | 1 |
| | Jellyfish | 5 | 2 |
| Finned / Sashimi | Finned X-Wing, Swordfish, Jellyfish | 4–5 | 2 |
| Complex Fish | Franken, Mutant, Siamese | 5 | 3 |
| Single Digit Patterns | Skyscraper, 2-String Kite, Turbot Fish, Empty Rectangle | 3 | 1 |
| Uniqueness | Unique Rectangle 1–6, Hidden Rectangle, Avoidable Rectangle, BUG+1 | 4 | 1 (Type 1–4), 2 (còn lại) |
| Wings | XY-Wing, XYZ-Wing | 4 | 1 |
| | W-Wing | 4 | 2 |
| Misc | Sue de Coq | 5 | 2 |
| Coloring | Simple Colors, Multi Colors | 4 | 1 |
| Chains and Loops | Remote Pair, X-Chain, XY-Chain | 5 | 1 |
| | Nice Loop / AIC, Grouped Nice Loop | 5 | 2 |
| ALS | ALS-XZ, ALS-XY-Wing | 5 | 2 |
| | ALS Chain, Death Blossom | 6 | 3 |
| Last Resort | Templates, Forcing Chain, Forcing Net, Kraken Fish, Brute Force | 6 | 3 |

---

## 12. Lộ trình

| Giai đoạn | Việc | Kết quả |
|---|---|---|
| 0 | Chốt schema 4.x, bộ role/màu, hình học 5.1; viết `validate.py` | Khung dữ liệu cố định |
| 1 | `gen_svg.py` + `stepper.js` + `sudoku.css`; làm trọn Singles và Locked Candidates làm mẫu (cả MkDocs lẫn app) | Một luồng chạy end-to-end |
| 2 | Phase 1 còn lại: Subsets, X-Wing/Swordfish, SDP, UR 1–4, XY/XYZ-Wing, Simple Colors, X-Chain/XY-Chain | Đủ bộ kỹ thuật phổ biến |
| 3 | Chế độ luyện tập + gợi ý theo tầng trong app; chấm độ khó theo kỹ thuật | Tích hợp gameplay |
| 4 | Phase 2: Finned Fish, W-Wing, Sue de Coq, AIC, ALS-XZ, Jellyfish | Kỹ thuật nâng cao |
| 5 | Phase 3: ALS Chain, Death Blossom, Forcing Net, Kraken, Brute Force (cân nhắc có làm hay không) | Hoàn chỉnh |

---

## 13. Rủi ro và lưu ý

- **Bản quyền:** chỉ tham khảo cấu trúc phân loại; tự viết mô tả và chọn đề ví dụ riêng. Tên kỹ thuật là thuật ngữ chung nên dùng được.
- **Chain/ALS khó vẽ:** dây cong, nhiều nhóm màu; giữ số frame ít, mỗi frame một mệnh đề suy luận.
- **Đồng bộ tên class song ngữ** với site MkDocs hiện có để nút dịch hoạt động cho cả caption trong SVG.
- **Hiệu năng:** SVG inline mỗi ví dụ vài chục KB; trang có nhiều ví dụ nên tách theo kỹ thuật, không nhồi tất cả vào một trang.
- **Kiểm chứng:** không chấp nhận ví dụ chưa qua test mục 10, tránh tài liệu sai.

---

## 14. Checklist thêm một kỹ thuật mới

- [ ] Tạo `techniques/<nhóm>/<id>.yaml` đủ trường, đủ EN/VI
- [ ] Chọn đề ví dụ, ghi `result` (eliminations/placements)
- [ ] Viết `frames` (3–6 bước, mỗi bước một ý)
- [ ] Viết finder trong solver (nếu chưa có) và chạy `test_examples.py`
- [ ] Chạy `gen_svg.py`, xem lại ở theme sáng và tối
- [ ] Thêm `{{ sudoku_lesson("<id>") }}` vào trang tương ứng, cập nhật `nav` nếu cần
- [ ] Thêm vào `index.json` của app (tự động qua build) và gắn `level`
