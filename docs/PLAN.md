# Kế hoạch Sudoku PC (Go + Wails)

Mục tiêu: Sudoku offline trên PC, không quảng cáo, thao tác nhanh như bản điện thoại, giao diện đẹp.

## Giai đoạn

| # | Giai đoạn | Việc chính | File chính | Xong khi |
|---|---|---|---|---|
| 1 | Lõi logic | Solver backtracking, đếm nghiệm, tạo bảng đầy, xoá ô giữ nghiệm duy nhất | `sudoku/solver.go`, `generator.go` | `go test` xanh; tạo 100 đề đều có nghiệm duy nhất |
| 2 | Chơi được một ván | `game.New/Place/View`, vẽ lưới, chọn ô, nhập số, đúng/sai, đồng hồ, chọn độ khó | `game/game.go`, `board.js`, `numpad.js` | Chơi trọn một ván từ đầu đến thắng |
| 3 | Bút nháp và thao tác nhanh | Ghi chú thủ công, bút nhanh (Số trước), tự chọn số tiếp theo, tự xoá ghi chú, undo/redo, phím tắt | `game.go`, `numpad.js`, `board.js` | Chơi hoàn toàn bằng bàn phím được |
| 4 | Hỗ trợ trực quan | Highlight hàng/cột/khối 3x3, cùng số, đếm số còn lại, cảnh báo xung đột | `board.js`, `app.css`, `game.go` | Mọi highlight bật/tắt được |
| 5 | Độ khó thật | Chấm độ khó bằng solver kiểu người, `Generate` thử lại tới khi đúng mức | `grader.go`, `hints.go`, `generator.go` | 4 mức khác biệt rõ, mỗi mức tạo đề dưới 1 giây |
| 6 | Luật chơi và lưu trữ | Giới hạn lỗi, điểm và combo, lưu ván dở, thống kê, điểm cao, cài đặt | `game.go`, `storage.go`, `app.go` | Tắt app mở lại vẫn tiếp tục được ván dở |
| 7 | Gợi ý và hoàn thiện | Gợi ý từng bước có giải thích, tự hoàn thành, hoạt ảnh, giao diện sáng/tối, đóng gói | `hints.go`, `effects.js`, `theme.css` | `wails build` ra file chạy trên Fedora |

Thứ tự khuyến nghị: làm 1 → 2 xong là đã có game chơi được. Các giai đoạn sau độc lập tương đối, đổi thứ tự 4 và 5 cũng được.

## Tính năng từ app điện thoại: giữ và bỏ

| Tính năng | Quyết định | Giai đoạn |
|---|---|---|
| Rung, Thông báo cục bộ, Giải đấu | **Bỏ** (không hợp PC / cần online) | |
| Timer | Giữ | 2 |
| Số trước (bút nhanh), tự chọn số tiếp theo | Giữ | 3 |
| Tự động xoá ghi chú | Giữ | 3 |
| Highlight vùng, highlight số giống nhau | Giữ | 4 |
| Số còn lại | Giữ | 4 |
| Giới hạn lỗi, điểm, combo, điểm cao | Giữ | 6 |
| Chế độ Tia chớp (mặc định vào bút nhanh) | Giữ, thành một mục trong cài đặt | 6 |
| Gợi ý thông minh có giải thích | Giữ | 7 |
| Tự hoàn thành | Giữ | 7 |
| Hoạt ảnh điểm, hoàn thành vùng, pháo giấy ở 50% | Giữ | 7 |

Thêm cho PC: phím tắt đầy đủ, nhớ cài đặt, giao diện sáng/tối, tuỳ chọn tắt hoạt ảnh.

## Cài môi trường (Fedora)

```bash
sudo dnf install golang nodejs npm gtk3-devel webkit2gtk4.1-devel gcc
go install github.com/wailsapp/wails/v2/cmd/wails@latest
export PATH=$PATH:$(go env GOPATH)/bin
wails doctor
```

Nếu `wails doctor` báo thiếu gói, cài theo gợi ý của nó. Với webkit2gtk-4.1 có thể cần thêm tag khi build:
`wails dev -tags webkit2_41` và `wails build -tags webkit2_41`.

Lần đầu: vào `frontend/`, chạy `npm install`, rồi ở thư mục gốc chạy `go mod tidy` và `wails dev`.
