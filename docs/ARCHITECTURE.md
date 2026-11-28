# Kiến trúc dự án Sudoku (Go + Wails)

Ý tưởng chính: **Go lo mọi luật và dữ liệu, frontend (HTML/CSS/JS) chỉ lo vẽ và bắt thao tác.**
Nhờ vậy phần giao diện đẹp có thể vibe code tự do mà không đụng vào logic.

## Cây thư mục

```
sudoku-go/
├── main.go                  Mở cửa sổ Wails, nhúng frontend/dist, bind struct App
├── app.go                   Cầu nối JS ↔ Go. Không chứa luật, chỉ gọi internal/game
├── wails.json               Cấu hình Wails (lệnh build/dev frontend)
├── go.mod
├── internal/
│   ├── sudoku/              LOGIC THUẦN, không phụ thuộc UI, dễ test
│   │   ├── board.go         Grid [81]uint8, Parse/String, Peers, Candidates, IsValidPlacement   (ĐÃ XONG)
│   │   ├── board_test.go    Test cho board.go                                                    (ĐÃ XONG)
│   │   ├── solver.go        Solve (backtracking + MRV), CountSolutions                           (giai đoạn 1)
│   │   ├── generator.go     GenerateFull, Generate theo độ khó, đảm bảo nghiệm duy nhất          (giai đoạn 1, 5)
│   │   ├── grader.go        Difficulty, Grade: chấm độ khó theo kỹ thuật cần dùng               (giai đoạn 5)
│   │   └── hints.go         NextStep: Naked/Hidden Single, Pairs, Pointing, X-Wing + lời giải thích (giai đoạn 7)
│   ├── game/
│   │   ├── game.go          Một ván chơi: ô, ghi chú, lỗi, điểm, combo, undo/redo; View/HintView  (giai đoạn 2-7)
│   │   └── scoring.go       Hằng số và công thức điểm (tạo ở giai đoạn 6, xem FEATURES.md mục 4)
│   └── storage/
│       └── storage.go       JSON trong ~/.config/sudoku/: ván dở, thống kê, cài đặt              (giai đoạn 6)
├── frontend/
│   ├── index.html           Khung trang (topbar, board, side)
│   ├── package.json         Vite
│   └── src/
│       ├── main.js          Khởi tạo, ghép component, đồng hồ, tự lưu
│       ├── api.js           DUY NHẤT nơi gọi Go; có bản mock để chỉnh giao diện trong trình duyệt
│       ├── state.js         Trạng thái UI: ô chọn, mode pen/note, quickDigit, settings
│       ├── board.js         Vẽ lưới 9x9, ghi chú trong ô, highlight, chuột
│       ├── numpad.js        Bàn phím số, thanh công cụ, phím tắt
│       ├── effects.js       Hoạt ảnh: điểm bay, gợn sóng, pháo giấy, rung ô sai
│       └── styles/
│           ├── theme.css    Biến màu/cỡ chữ, sáng/tối. Muốn đổi diện mạo chỉ sửa file này
│           └── app.css      Bố cục và kiểu dáng thành phần
└── docs/
    ├── ARCHITECTURE.md      File này
    ├── FEATURES.md          Đặc tả chính xác từng chức năng và quy tắc nghiệp vụ
    ├── RULES.md             Quy tắc bắt buộc cho AI: quy trình, code, test, điều cấm, định nghĩa "xong"
    ├── UI_GUIDE.md          Hướng dẫn giao diện: bố cục, trạng thái, hoạt ảnh, truy cập
    ├── PLAN.md              Kế hoạch 7 giai đoạn + tiêu chí hoàn thành
    └── PROMPTS.md           Prompt để dán cho AI ở từng giai đoạn
(ngoài docs/: CLAUDE.md ở thư mục gốc — Claude Code tự đọc, trỏ tới các file trên)
```

## Quy tắc phân vai (rất quan trọng khi vibe code)

1. `internal/sudoku` **không import** gì ngoài thư viện chuẩn. Mọi hàm có test.
2. `internal/game` chỉ import `internal/sudoku` và `internal/storage`.
3. `app.go` không chứa luật chơi. Thêm tính năng = thêm method vào `game.Game`, rồi thêm một dòng bọc trong `app.go`.
4. Frontend **không tự tính luật** (đúng/sai, điểm, ghi chú tự xoá). Nó gọi Go và vẽ lại theo `View` nhận về.
5. Chỉ `frontend/src/api.js` được gọi Go. Component khác import từ `api.js`.
6. Màu và kích thước chỉ khai báo trong `theme.css`.

## API giữa Go và JS

Mỗi method trả về `View` mới nhất để frontend vẽ lại. Chỉ số ô `idx = hàng*9 + cột` (0–80).

| JS gọi | Việc làm | Trả về |
|---|---|---|
| `newGame(difficulty)` | difficulty: `"easy" "medium" "hard" "expert"` | `View` |
| `placeNumber(idx, n)` | Điền số 1–9; sai thì tăng lỗi, đúng thì cộng điểm và tự xoá ghi chú | `View` |
| `toggleNote(idx, n)` | Bật/tắt ghi chú | `View` |
| `autoNotes(overwrite)` | Tự điền ghi chú nháp hợp lệ cho mọi ô trống (1 bước Undo) | `View` |
| `erase(idx)` | Xoá số/ghi chú (không xoá ô đề) | `View` |
| `undo()` / `redo()` | Hoàn tác / làm lại | `View` |
| `hint()` | Gợi ý từng bước (không điền hộ) | `HintView` |
| `applyHint(idx, n)` | Điền giúp từ gợi ý (trừ điểm) | `View` |
| `autoComplete()` | Tự hoàn thành khi chỉ còn Naked Single | `View` |
| `saveGame(elapsedSec)` / `loadGame()` | Lưu / tải ván dở | `null` / `View` |

```jsonc
// View
{
  "cells": [ { "value": 0, "given": false, "notes": 0, "wrong": false } /* x81 */ ],
  "remaining": [0, 9, 9, 9, 9, 9, 9, 9, 9, 9], // remaining[n] = số lần còn thiếu của chữ số n
  "mistakes": 0, "maxMistakes": 3,
  "score": 0, "combo": 0, "elapsedSec": 0,
  "difficulty": "easy",
  "status": "playing",                          // "playing" | "won" | "lost"
  "canUndo": false, "canRedo": false, "canAutoComplete": false
}
// notes là bitmask: bit n bật nghĩa là ghi chú số n (ví dụ ghi chú 1 và 3 => 0b1010 = 10)
// HintView
{ "technique": "naked_single", "cell": 12, "value": 5, "highlight": [3, 12, 21], "reason": "..." }
```

Khi đổi hợp đồng này, sửa **cả** `game.go` (tag json), `api.js` (mock) và mục này.

## Bước kiểm tra nhanh mỗi giai đoạn

- Logic Go: `go test ./internal/...`
- Giao diện riêng (không cần Go): `cd frontend && npm install && npm run dev`, mở trình duyệt. `api.js` tự dùng mock.
- App thật: `wails dev` (từ thư mục gốc).
