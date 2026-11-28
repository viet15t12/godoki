# Quy tắc cho AI khi làm dự án này

Đọc file này trước khi viết bất kỳ dòng code nào. Vi phạm quy tắc nào thì sửa lại trước khi báo xong.

## 1. Quy trình làm việc

1. Đọc `docs/ARCHITECTURE.md` (cấu trúc), `docs/FEATURES.md` (chức năng), `docs/PLAN.md` (giai đoạn).
2. Chỉ làm **một giai đoạn** mỗi lần, đúng phạm vi prompt. Không làm trước việc của giai đoạn sau.
3. Chỉ sửa các file prompt nêu. Cần sửa file ngoài danh sách thì nói rõ lý do ngắn gọn trước khi sửa.
4. Chưa rõ yêu cầu: chọn phương án đơn giản nhất phù hợp `FEATURES.md`, ghi lại quyết định vào `FEATURES.md`. Chỉ hỏi lại người dùng khi hai cách hiểu cho kết quả khác nhau rõ rệt.
5. Làm xong: chạy kiểm tra (mục 6), rồi tóm tắt ngắn: đã làm gì, file nào đổi, cách thử.

## 2. Phân vai kiến trúc (không được phá)

- **Luật và dữ liệu ở Go.** Frontend không tự tính đúng/sai, điểm, combo, ghi chú tự xoá, kiểm tra thắng/thua. Frontend gọi Go và vẽ lại theo `View`.
- `internal/sudoku`: logic thuần, **chỉ thư viện chuẩn**, không import `game`, `storage`, hay Wails.
- `internal/game`: chỉ import `internal/sudoku` và `internal/storage`.
- `app.go`: chỉ chuyển lời gọi, không chứa luật. Thêm chức năng = thêm method vào `game.Game` rồi bọc một dòng trong `app.go`.
- Chỉ `frontend/src/api.js` được gọi Go (`window.go...`). Đổi hợp đồng `View`/`HintView` thì sửa đủ ba nơi: `game.go`, `api.js` (mock), mục API trong `ARCHITECTURE.md`.

## 3. Quy tắc code Go

- Chạy `gofmt` và `go vet`; code phải qua cả hai.
- Lỗi trả về bằng `error`, không `panic` ở logic game. Kiểm tra đầu vào hợp lệ (`idx` 0–80, `n` 1–9) và trả lỗi rõ ràng bằng tiếng Việt.
- Không biến toàn cục có thể thay đổi. Hằng số điểm, thời gian chuẩn... gom ở `internal/game/scoring.go`.
- Không thêm thư viện ngoài (ngoài Wails) khi chưa hỏi. Dùng `math/rand/v2` hoặc `math/rand`, `encoding/json`, `os`, `time` của thư viện chuẩn.
- Tên hàm, biến, kiểu bằng tiếng Anh; **chú thích và thông báo lỗi bằng tiếng Việt**.
- Hàm công khai có chú thích một dòng mô tả. Giữ hàm ngắn, mỗi hàm một việc.
- Thread-safety: các method Wails có thể được gọi đồng thời; `Game` phải có `sync.Mutex` bảo vệ trạng thái khi bắt đầu giai đoạn 2.
- Hiệu năng: `Generate` dưới 1 giây mỗi đề; `Solve` đề khó dưới 100 ms. Đo bằng benchmark khi sửa.

## 4. Quy tắc test

- Mọi hàm trong `internal/sudoku` có test (bảng test `[]struct{...}`).
- Logic `internal/game` có test cho từng quy tắc trong `FEATURES.md` (điền sai tăng lỗi, undo khôi phục ghi chú, thua khi đủ lỗi...).
- Test `storage` dùng `t.TempDir()`, không ghi vào thư mục thật của người dùng.
- Sửa lỗi thì thêm test tái hiện lỗi trước.

## 5. Quy tắc frontend

- **JavaScript thuần (ES modules) + CSS thuần + Vite.** Không React/Vue/Tailwind, không thư viện hoạt ảnh. Thêm dependency chỉ khi người dùng đồng ý.
- **Offline 100%**: không CDN, không Google Fonts, không `fetch` ra mạng. Phông dùng phông hệ thống, hoặc file phông nằm trong `frontend/src/assets/`.
- Không chèn chuỗi người dùng vào `innerHTML`. Dùng `textContent` hoặc tạo phần tử bằng DOM API.
- Cập nhật giao diện theo kiểu "state đổi → vẽ lại phần cần thiết". Không dựng lại cả bảng 81 ô mỗi lần chọn ô; chỉ đổi class/nội dung ô thay đổi.
- Màu, cỡ chữ, bo góc, thời lượng hoạt ảnh là **biến CSS trong `theme.css`**. Không viết mã màu cứng trong `app.css` hay JS.
- Văn bản hiển thị cho người dùng bằng **tiếng Việt**, gom vào một chỗ (`frontend/src/i18n.js`, tạo khi cần) để dễ đổi sau.
- Mọi thao tác phải làm được bằng bàn phím; nút có `aria-label`, ô có `role` và `aria-selected`. Xem `docs/UI_GUIDE.md`.
- Tôn trọng `prefers-reduced-motion` và công tắc "Hoạt ảnh".

## 6. Định nghĩa "xong"

Một giai đoạn chỉ xong khi:
- [ ] `gofmt -l .` không in gì, `go vet ./...` sạch
- [ ] `go test ./internal/...` xanh
- [ ] `cd frontend && npm run build` thành công
- [ ] Chạy thử được (`wails dev -tags webkit2_41`, hoặc `npm run dev` với mock nếu chỉ sửa giao diện) và đúng tiêu chí "Xong khi" trong `PLAN.md`
- [ ] Không còn `TODO` của chính giai đoạn này; `TODO` của giai đoạn sau để nguyên
- [ ] Tài liệu liên quan đã cập nhật (`FEATURES.md` nếu có quyết định mới, `ARCHITECTURE.md` nếu đổi API)

## 7. Điều cấm

- Gọi mạng, thu thập dữ liệu, thêm quảng cáo hay theo dõi người dùng.
- Để frontend giữ "nguồn sự thật" về ván chơi.
- Xoá hoặc viết lại test để cho qua thay vì sửa code.
- Đổi cấu trúc thư mục hoặc tên file trong `ARCHITECTURE.md` mà không cập nhật tài liệu.
- Commit file build (`build/bin/`, `frontend/dist/`, `node_modules/`).

## 8. Git

- Commit nhỏ, một ý một commit, theo giai đoạn: `phase2: dựng lưới 9x9 và chọn ô`.
- Không commit khi test đang đỏ.
