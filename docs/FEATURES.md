# Đặc tả chức năng

Tài liệu này mô tả CHÍNH XÁC từng chức năng hoạt động thế nào, để AI không phải đoán. Khi một chi tiết chưa được ghi ở đây, hãy chọn phương án đơn giản nhất và ghi thêm vào file này.

Ký hiệu: **Go** = việc của `internal/`, **UI** = việc của `frontend/`. Chỉ số ô `idx = hàng*9 + cột` (0–80).

---

## 1. Ván chơi

### 1.1 Tạo ván mới
- Người chơi chọn độ khó: `easy`, `medium`, `hard`, `expert`. **Go** sinh đề có **nghiệm duy nhất** và lưu đáp án.
- Ô có sẵn trong đề là `given = true`, không sửa/xoá được.
- Đồng hồ bắt đầu khi ván bắt đầu (UI đếm, Go chỉ nhận `elapsedSec` khi lưu).

### 1.2 Kết thúc ván
- **Thắng** (`status = "won"`): cả 81 ô có số và đều khớp đáp án.
- **Thua** (`status = "lost"`): `mistakes >= maxMistakes` (mặc định 3).
- Khi ván đã kết thúc, mọi thao tác điền/ghi chú/xoá/undo bị từ chối (trả lỗi), đồng hồ dừng.
- Có thể tắt giới hạn lỗi trong cài đặt (`maxMistakes = 0` nghĩa là không giới hạn).

### 1.3 Điền số (Place)
- Chỉ điền được vào ô không phải `given`.
- Điền số **đúng** (khớp đáp án): ô nhận số, `wrong = false`, cộng điểm, tăng combo, tự xoá ghi chú (mục 3.3).
- Điền số **sai**: ô vẫn nhận số nhưng `wrong = true` (hiện đỏ), `mistakes++`, `combo = 0`.
- Điền đè lên ô đang có số: thay bằng số mới, tính lại đúng/sai như trên. Điền lại đúng số đang có thì không làm gì (không tính lỗi, không cộng điểm).
- Điền số vào ô xoá luôn ghi chú của ô đó.
- Ô sai không bị khoá: người chơi sửa bằng cách điền số khác hoặc xoá.

### 1.3b Xoá (Erase)
- Xoá số và ghi chú của ô không phải `given`. Xoá số sai không trừ thêm lỗi, không hoàn lại lỗi đã tính.

### 1.4 Hoàn tác / Làm lại
- Mỗi thao tác Place, ToggleNote, Erase là một lệnh trong ngăn xếp.
- Undo khôi phục **trọn vẹn** trạng thái ô và ghi chú trước thao tác, kể cả các ghi chú bị tự xoá ở ô khác.
- Undo **không** hoàn lại `mistakes`, `score`, `combo` (chống gian lận). Điểm và lỗi chỉ tăng theo hành động.
- Thao tác mới sau khi Undo sẽ xoá ngăn xếp Redo.

---

## 2. Nhập liệu

### 2.1 Hai chế độ bút
- **Bút số** (`mode = "pen"`): bấm số = điền số vào ô đang chọn.
- **Bút ghi chú** (`mode = "note"`): bấm số = bật/tắt ghi chú số đó trong ô đang chọn. Ghi chú chỉ áp dụng cho ô trống; với ô đã có số thì bỏ qua.
- Ghi chú lưu dạng bitmask `notes` (bit n = số n).
- Ghi chú là của người chơi; **không tự điền** ứng viên (trừ khi có tính năng "Điền ghi chú tự động" ở mục 5, mặc định tắt).

### 2.2 Bút nhanh (Số trước / Number First)
- Người chơi "cầm" một chữ số: bấm đúp vào nút số hoặc giữ chuột lên nút số. Số đang cầm sáng lên rõ ràng.
- Khi đang cầm số: bấm vào ô nào là điền (hoặc ghi chú, nếu đang ở bút ghi chú) số đó vào ô ấy, không cần chọn ô rồi bấm số.
- Bấm lại nút số đang cầm, hoặc nhấn `Esc`, để thả.
- **Tự chọn số tiếp theo**: khi chữ số đang cầm đã đủ 9 ô trên bảng (đúng, không tính ô sai), tự chuyển sang chữ số kế tiếp còn thiếu (vòng từ 1 đến 9); nếu hết thì thả.
- **Chế độ Tia chớp** (cài đặt): bật thì mỗi ván mới bắt đầu với bút nhanh đã cầm sẵn chữ số nhỏ nhất còn thiếu.
- Bút nhanh chỉ là trạng thái giao diện (`state.quickDigit`); mỗi lần chạm ô vẫn gọi `placeNumber`/`toggleNote` của Go.

### 2.3 Phím tắt

| Phím | Tác dụng |
|---|---|
| `1`–`9` | Điền số (hoặc ghi chú nếu đang ở bút ghi chú) vào ô chọn |
| `Shift` + `1`–`9` | Ghi chú số đó (bất kể đang ở bút nào) |
| `N` hoặc `Space` | Đổi bút số / bút ghi chú |
| `Backspace`, `Delete`, `0` | Xoá ô chọn |
| Mũi tên | Di chuyển ô chọn (không vòng qua mép) |
| `Ctrl+Z` | Hoàn tác |
| `Ctrl+Y` hoặc `Ctrl+Shift+Z` | Làm lại |
| `H` | Gợi ý |
| `Esc` | Thả số đang cầm (bút nhanh); đóng hộp thoại |
| `Ctrl+N` | Ván mới |

---

## 3. Hỗ trợ trực quan (tất cả bật/tắt được trong Cài đặt)

### 3.1 Tô nổi vùng
Khi chọn một ô: tô nhẹ hàng, cột và khối 3x3 chứa ô đó; ô được chọn tô đậm hơn.

### 3.2 Tô nổi số giống nhau
Khi ô chọn có số: tô tất cả ô khác có cùng số. Ghi chú trùng số đó cũng được nhấn mạnh.

### 3.3 Tự xoá ghi chú
Khi điền số **đúng** vào ô, **Go** xoá số đó khỏi ghi chú của 20 ô cùng hàng/cột/khối. (Điền sai thì không xoá, vì số chưa chắc đúng.)

### 3.4 Số còn lại
Dưới mỗi nút số hiện `remaining[n]` = 9 trừ số ô đang chứa số n **đúng**. Khi bằng 0, nút mờ đi và không điền được thêm.

### 3.5 Báo xung đột
Số điền trùng số khác trong cùng hàng/cột/khối hiện màu cảnh báo (khác với `wrong`, vốn so với đáp án). Mục đích: giúp người chơi tự thấy lỗi dù chưa bị tính lỗi.

---

## 4. Điểm số và thống kê

Mọi hằng số nằm ở một chỗ duy nhất (`internal/game/scoring.go`) để dễ chỉnh.

- **Điểm điền đúng** = `base(độ khó) + 2 * min(combo-1, 5)`, với base: easy 10, medium 15, hard 20, expert 30. `combo` tăng 1 sau mỗi ô đúng liên tiếp (tính trước khi cộng).
- **Điền sai**: không trừ điểm, `combo = 0`, `mistakes++`.
- **Dùng gợi ý**: trừ 20 điểm mỗi lần chốt ô (điểm không xuống dưới 0), `combo = 0`.
- **Thắng**: cộng thêm `max(0, thời gian chuẩn - elapsedSec) * 2`, thời gian chuẩn: easy 600s, medium 900s, hard 1500s, expert 2400s.
- **Điểm cao** và **thời gian tốt nhất** lưu riêng theo độ khó, chỉ xét ván thắng.
- **Thống kê** theo độ khó: số ván chơi, số ván thắng, tỉ lệ thắng, thời gian trung bình, thời gian tốt nhất, điểm cao, chuỗi thắng.

---

## 5. Gợi ý và hoàn thành tự động

### 5.1 Gợi ý thông minh (Hint)
- Dùng bộ giải kiểu người (`sudoku.NextStep`) trên trạng thái hiện tại; **không** dùng đáp án để "tra cứu" nước đi.
- Hai bước, mỗi lần bấm Gợi ý tiến một bước:
  1. Tô các ô liên quan và nêu **tên kỹ thuật** ("Ô duy nhất trong hàng").
  2. Nêu rõ ô nào điền số mấy, kèm lý do bằng tiếng Việt. Người chơi tự điền, hoặc bấm "Điền giúp" (trừ điểm như mục 4).
- Nếu bộ giải kiểu người bó tay: báo "Chưa tìm được bước suy luận dễ, thử tìm ô có ít ứng viên nhất" và không điền hộ.
- Nếu trong bảng đang có số sai, gợi ý trước tiên báo "Có số điền sai" và tô ô sai.

### 5.2 Hoàn thành tự động
- Nút "Hoàn thành" chỉ bật khi mọi ô trống còn lại có thể giải bằng chuỗi Naked Single liên tiếp.
- Bấm thì điền lần lượt (có hoạt ảnh ngắn), tính điểm như điền đúng bình thường, rồi kết thúc ván thắng.

---

## 6. Hoạt ảnh (tắt được; tôn trọng `prefers-reduced-motion`)

| Sự kiện | Hiệu ứng |
|---|---|
| Điền đúng | Điểm (`+10`) bay lên từ ô vừa điền, mờ dần |
| Điền sai | Ô rung nhẹ, viền đỏ chớp một lần |
| Hoàn thành hàng/cột/khối 3x3 | Gợn sóng sáng chạy dọc vùng đó |
| Đạt 50% số ô cần điền | Pháo giấy một lần (mỗi ván chỉ một lần) |
| Thắng | Pháo giấy lớn hơn, hiện màn kết quả |

Thời lượng mỗi hiệu ứng dưới 900 ms; không chặn thao tác của người chơi.

---

## 7. Lưu trữ

- **Tự lưu ván dở**: khi đóng cửa sổ, khi cửa sổ bị ẩn, và mỗi 30 giây. Mở app thấy ván dở thì hỏi "Tiếp tục" hay "Ván mới".
- Ván đã kết thúc thì xoá file lưu, chỉ cập nhật thống kê.
- Dữ liệu ở `~/.config/sudoku/` (hàm `os.UserConfigDir`), định dạng JSON, ghi file tạm rồi đổi tên.
- File lưu hỏng hoặc sai phiên bản: bỏ qua và báo nhẹ nhàng, không làm app sập. Có trường `version` trong file.

## 8. Cài đặt

| Mục | Mặc định |
|---|---|
| Giao diện sáng/tối | tối |
| Tô nổi vùng | bật |
| Tô nổi số giống nhau | bật |
| Hiện số còn lại | bật |
| Báo xung đột | bật |
| Hoạt ảnh | bật |
| Giới hạn lỗi | 3 (0 = không giới hạn) |
| Chế độ Tia chớp | tắt |
| Điền ghi chú tự động (nút riêng, không tự chạy) | có nút, người chơi bấm mới chạy |

## 9. Ngoài phạm vi (không làm)

Rung, thông báo nhắc nhở, giải đấu/bảng xếp hạng online, tài khoản, quảng cáo, gửi dữ liệu ra mạng. App hoạt động 100% offline.
