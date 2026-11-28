# Prompt cho từng giai đoạn

Cách dùng: mở phiên AI mới (hoặc Claude Code ở thư mục dự án), dán **Prompt mở đầu**, rồi dán prompt của giai đoạn đang làm. Xong giai đoạn nào thì chạy kiểm tra ghi ở cuối prompt đó trước khi sang giai đoạn tiếp.

---

## Prompt mở đầu (dán đầu mỗi phiên)

```
Mình đang làm game Sudoku offline cho PC bằng Go + Wails v2, frontend HTML/CSS/JS thuần (Vite).
Hãy đọc docs/RULES.md, docs/ARCHITECTURE.md, docs/FEATURES.md, docs/UI_GUIDE.md và docs/PLAN.md trước khi làm
(nếu dùng Claude Code thì CLAUDE.md ở thư mục gốc đã trỏ sẵn tới các file này).
Hành vi chính xác của từng chức năng nằm ở FEATURES.md, làm đúng theo đó.
Quy tắc bắt buộc:
- Luật chơi và dữ liệu nằm ở Go (internal/sudoku, internal/game). Frontend chỉ vẽ và gọi Go qua frontend/src/api.js.
- internal/sudoku chỉ dùng thư viện chuẩn và phải có test.
- Màu, cỡ chữ, bo góc chỉ khai báo trong frontend/src/styles/theme.css (biến CSS).
- Nếu đổi hợp đồng View/HintView thì cập nhật cả game.go, api.js (mock) và mục "API giữa Go và JS" trong ARCHITECTURE.md.
- Chỉ sửa các file được nêu trong prompt, giữ nguyên phần còn lại. Giải thích ngắn gọn bằng tiếng Việt.
```

---

## Giai đoạn 1: Lõi logic

```
Làm giai đoạn 1: cài đặt internal/sudoku/solver.go và generator.go (phần chưa phụ thuộc độ khó).
Yêu cầu:
1. Solve(g Grid) (Grid, bool): backtracking, chọn ô có ít ứng viên nhất trước (MRV), dùng Candidates trong board.go.
2. CountSolutions(g Grid, limit int) int: đếm nghiệm, dừng sớm khi đạt limit.
3. GenerateFull() Grid: bảng đầy hợp lệ, ngẫu nhiên (xáo thứ tự thử số bằng math/rand).
4. Generate(d Difficulty): tạm thời dựa vào số ô gợi ý (easy ~40, medium ~34, hard ~28, expert ~24), xoá từng ô theo thứ tự ngẫu nhiên và chỉ giữ việc xoá nếu CountSolutions(g, 2) == 1. Trả về (đề, đáp án).
5. Viết test: giải đề mẫu trong board_test.go, đề không nghiệm, tạo 50 đề và kiểm tra mỗi đề có đúng 1 nghiệm và khớp đáp án.
Đừng sửa board.go ngoài việc thật cần thiết (nếu Candidates quá chậm có thể tối ưu nhưng phải giữ test cũ xanh).
Kiểm tra: go test ./internal/... -race
```

## Giai đoạn 2: Chơi được một ván

```
Làm giai đoạn 2: ván chơi cơ bản và giao diện đầu tiên.
Go (internal/game/game.go): cài New (gọi sudoku.Generate), View (dựng đủ 81 CellView, tính Remaining, Status), Place (đúng/sai so với đáp án; sai thì đánh dấu Wrong và tăng Mistakes; nếu bảng đầy và đúng hết thì Status="won"), Erase. Chưa cần ghi chú, undo, điểm.
Frontend: cài board.js (lưới 9x9, chọn ô bằng chuột và phím mũi tên, đường kẻ dày giữa các khối 3x3), numpad.js (9 nút số, nút Xoá, nút Ván mới), main.js (màn chọn độ khó trước khi vào ván, hiện đồng hồ và số lỗi ở #topbar).
Thiết kế giao diện: hiện đại, tối giản, nền tối, số đề cho sẵn đậm màu --given, số người chơi điền màu --user, số sai màu --wrong. Ô vuông, bảng căn giữa, tự co theo cửa sổ (dùng min() với vmin), phông số rõ ràng. Mọi màu lấy từ theme.css.
Kiểm tra: wails dev, chơi trọn một ván đến khi thắng; go test ./internal/...
```

## Giai đoạn 3: Bút nháp và thao tác nhanh

```
Làm giai đoạn 3: ghi chú và thao tác nhanh.
Go: cài ToggleNote (Notes là bitmask), Place tự xoá số vừa điền khỏi ghi chú của các ô cùng hàng/cột/khối (dùng sudoku.Peers), Undo/Redo (ngăn xếp lệnh; mỗi thao tác Place/ToggleNote/Erase là một lệnh, có thể hoàn tác trọn vẹn kể cả phần tự xoá ghi chú), cập nhật CanUndo/CanRedo.
Frontend:
- Chế độ bút: nút "Ghi chú" đổi state.mode giữa pen và note; ở note, bấm số gọi toggleNote.
- Bút nhanh (Số trước): giữ chuột lên nút số hoặc bấm đúp để "cầm" số đó (state.quickDigit), sau đó bấm nhiều ô liên tiếp để điền (hoặc ghi chú nếu đang ở note). Hiện rõ số đang cầm. Khi chữ số đã đủ 9 ô, tự chuyển sang số kế tiếp còn thiếu.
- Phím tắt: 1-9 điền, Shift+1-9 hoặc N để ghi chú, Space đổi mode, Backspace/Delete xoá, Ctrl+Z / Ctrl+Y hoặc Ctrl+Shift+Z, mũi tên di chuyển.
- Ghi chú vẽ thành lưới 3x3 chữ nhỏ trong ô, số n luôn ở cùng một vị trí.
Kiểm tra: chơi hoàn toàn bằng bàn phím; Undo sau khi điền số phải khôi phục cả các ghi chú đã bị tự xoá.
```

## Giai đoạn 4: Hỗ trợ trực quan

```
Làm giai đoạn 4: highlight và đếm số còn lại. Chỉ sửa board.js, numpad.js, app.css, theme.css, state.js (và game.go nếu cần).
1. Khi chọn một ô: tô nhẹ hàng, cột và khối 3x3 chứa nó (màu --hl-area), tô đậm hơn ô đang chọn (--hl-selected).
2. Nếu ô chọn có số: tô tất cả ô cùng số (--hl-same), và nếu bật cũng tô ghi chú trùng số đó.
3. Nút số hiện số lần còn thiếu (view.remaining[n]) ở góc nhỏ; mờ và vô hiệu khi bằng 0.
4. Ô điền xung đột (cùng số trong hàng/cột/khối) hiện viền hoặc màu --wrong.
5. Panel Cài đặt nhỏ với công tắc: highlight vùng, highlight số giống nhau, hiện số còn lại. Lưu tạm trong state.settings.
Giữ hiệu năng: chỉ cập nhật class của ô, không dựng lại cả bảng mỗi lần chọn.
Kiểm tra: mở bằng npm run dev (mock) và bằng wails dev; tắt từng công tắc phải có tác dụng ngay.
```

## Giai đoạn 5: Độ khó thật

```
Làm giai đoạn 5: chấm độ khó bằng kỹ thuật con người.
Trong internal/sudoku/hints.go cài bộ giải "kiểu người" dựa trên ghi chú ứng viên (bitmask), theo thứ tự từ dễ đến khó: Naked Single, Hidden Single, Naked Pair, Pointing Pair/Triple, X-Wing. Mỗi kỹ thuật trả về Step (xem kiểu Step hiện có).
Trong grader.go cài Grade(puzzle): chạy bộ giải lặp lại, ghi nhận kỹ thuật khó nhất đã dùng, ánh xạ sang Easy/Medium/Hard/Expert (xem chú thích đầu file). Nếu bộ giải kẹt thì trả Expert.
Trong generator.go: Generate(d) thử tạo đề, gọi Grade, lặp tới khi khớp độ khó (tối đa N lần, nếu quá thì chấp nhận đề gần nhất). Dưới 1 giây mỗi đề ở mọi mức.
Viết test với vài đề công khai đã biết mức khó, và benchmark Generate.
Kiểm tra: go test ./internal/... -bench=Generate
```

## Giai đoạn 6: Luật chơi và lưu trữ

```
Làm giai đoạn 6.
Go game: giới hạn lỗi (mặc định 3, Status="lost" khi vượt), điểm (cộng theo độ khó; thưởng combo cho chuỗi đúng liên tiếp; sai thì mất combo; trừ nhẹ khi dùng gợi ý), Save/Load.
Go storage: WriteJSON/ReadJSON ghi file tạm rồi os.Rename; lưu ván dở (đề, đáp án, ô, ghi chú, lỗi, điểm, thời gian), thống kê (số ván chơi/thắng, thời gian tốt nhất và điểm cao theo độ khó), cài đặt (lightning mode, giới hạn lỗi, theme, các công tắc highlight).
app.go: tự lưu khi shutdown; thêm GetStats() và GetSettings()/SaveSettings().
Frontend: màn "Tiếp tục ván dở" khi mở app nếu có file lưu, màn Game Over và màn Thắng (hiện điểm, thời gian, kỷ lục mới), màn Thống kê. Chế độ Tia chớp: nếu bật thì vào ván là cầm sẵn số đầu tiên còn thiếu.
Kiểm tra: tắt app giữa chừng rồi mở lại phải tiếp tục đúng ván; go test cho storage dùng thư mục tạm.
```

## Giai đoạn 7: Gợi ý và hoàn thiện

```
Làm giai đoạn 7.
Go: Game.Hint() dùng sudoku.NextStep trên trạng thái hiện tại (kể cả ghi chú người chơi), trả HintView có Reason bằng tiếng Việt giải thích TẠI SAO (ví dụ "Ô này là ô duy nhất trong hàng 3 có thể là số 5"). Gợi ý hai bước: lần 1 chỉ tô vùng liên quan và nêu kỹ thuật, lần 2 mới nói rõ ô và số. Tự hoàn thành: khi chỉ còn các ô giải được bằng Naked Single liên tiếp, nút "Hoàn thành" điền nốt.
Frontend effects.js: điểm bay lên tại ô vừa điền đúng ("+10"), gợn sóng dọc hàng/cột/khối khi hoàn thành, pháo giấy ở 50% tiến độ và khi thắng, rung nhẹ khi điền sai. Tất cả tắt được trong cài đặt và tôn trọng prefers-reduced-motion. Dùng CSS animation/Web Animations API, không thêm thư viện nặng.
Hoàn thiện: giao diện sáng/tối (đổi data-theme), icon app, tiêu đề cửa sổ, wails build.
Kiểm tra: wails build -tags webkit2_41, chạy file trong build/bin trên Fedora.
```

---

## Prompt dành riêng cho làm đẹp giao diện (dùng bất cứ lúc nào)

```
Chỉ sửa frontend/src/styles/theme.css và app.css (không đổi JS, không đổi cấu trúc DOM).
Mục tiêu: giao diện Sudoku đẹp, hiện đại, dễ nhìn lâu mà không mỏi mắt, cảm giác như app cao cấp.
Phong cách: [ví dụ: tối giản kiểu Linear/Things / pastel nhẹ nhàng / bảng gỗ ấm áp / neon tối].
Yêu cầu: bảng là tâm điểm, đường kẻ phân cấp rõ (khối 3x3 đậm hơn ô), phông số có độ đọc cao, chuyển màu mượt khi chọn ô (transition ngắn), nút bấm có hover/active rõ ràng, độ tương phản đạt WCAG AA ở cả hai theme sáng/tối. Chỉ dùng biến trong theme.css; thêm biến mới nếu cần.
Gửi lại cho mình ảnh chụp màn hình hoặc mô tả sau khi sửa để mình duyệt.
```

## Mẹo vibe code ổn định

- Mỗi lần chỉ một giai đoạn, xong là `git commit` (chạy `git init` ngay từ đầu).
- Khi AI sửa lỗi sai chỗ, nhắc lại "chỉ sửa file X, đừng đụng logic Go".
- Giao diện kẹt ở bước nào, dùng `npm run dev` với mock trong `api.js` để lặp nhanh, khỏi build Wails.
