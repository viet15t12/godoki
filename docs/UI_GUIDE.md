# Hướng dẫn giao diện

Mục tiêu: đẹp, gọn, dễ nhìn lâu, thao tác nhanh như app điện thoại. Mọi giá trị cụ thể (màu, cỡ, thời lượng) là **biến trong `theme.css`**, tài liệu này chỉ nêu nguyên tắc và hành vi.

## 1. Bố cục

- Cửa sổ mặc định 1000x740, tối thiểu 760x620.
- Hai cột, căn giữa: **bảng 9x9** (tâm điểm) bên trái; **bên phải** là thanh công cụ và bàn phím số (khoảng 260 px).
- Thanh trên: độ khó, đồng hồ, số lỗi (`1/3`), điểm, nút Cài đặt.
- Bảng luôn vuông, tự co theo cửa sổ: `width: min(80vh, 100% - cột phải)`. Không cuộn trang.
- Cửa sổ hẹp (dưới ~900 px): chuyển bàn phím số xuống dưới bảng, xếp hàng ngang.

## 2. Bảng Sudoku

- Đường kẻ phân cấp: đường mảnh giữa các ô, **đường dày giữa các khối 3x3**, viền ngoài dày nhất.
- Số trong ô căn giữa, phông số rõ nét (chữ số đồng đều, ưu tiên `font-variant-numeric: tabular-nums`).
- Ba loại số, phân biệt bằng màu và độ đậm:
  - Đề cho sẵn: đậm, màu `--given`
  - Người chơi điền đúng: màu `--user`
  - Điền sai: màu `--wrong`
- Ghi chú: lưới 3x3 chữ nhỏ trong ô, số n luôn ở **cùng một vị trí** (1 góc trên trái ... 9 góc dưới phải).
- Trạng thái ô, ưu tiên từ cao xuống thấp: ô đang chọn, cùng số, vùng liên quan (hàng/cột/khối), bình thường.
- Chuyển màu mượt khi chọn ô: `transition` ngắn (khoảng 100 ms).

## 3. Bàn phím số và thanh công cụ

- 9 nút số xếp lưới 3x3, to, dễ bấm. Mỗi nút có số lần còn thiếu ở góc nhỏ; hết thì mờ và vô hiệu.
- Số đang "cầm" (bút nhanh) sáng nổi bật hơn nút thường, có viền/phát sáng nhẹ.
- Nút công cụ: Ghi chú (bật/tắt, có trạng thái rõ), Xoá, Hoàn tác, Làm lại, Gợi ý, Ván mới. Nút có icon + chữ ngắn, hover và active rõ ràng.
- Nút Ghi chú khi bật phải **nhìn là biết** (đổi màu nền và hiện chữ "BẬT"), vì người chơi hay quên đang ở chế độ ghi chú.

## 4. Các màn hình

| Màn | Nội dung |
|---|---|
| Chọn độ khó | 4 thẻ (Dễ, Vừa, Khó, Cực khó), mỗi thẻ kèm thống kê nhỏ (thời gian tốt nhất); nút "Tiếp tục" nếu có ván dở |
| Đang chơi | Như mục 1 |
| Tạm dừng | Che bảng (không cho nhìn trộm lúc dừng đồng hồ), nút Tiếp tục |
| Thắng | Điểm, thời gian, kỷ lục mới (nếu có), nút Ván mới / Về menu |
| Thua | Thông báo hết lượt, nút Thử lại ván này / Ván mới |
| Thống kê | Bảng theo độ khó |
| Cài đặt | Các công tắc ở `FEATURES.md` mục 8 |

Hộp thoại là lớp phủ (`#overlay`), đóng được bằng `Esc`.

## 5. Hoạt ảnh

- Thời lượng và easing là biến CSS (`--dur-fast`, `--dur-base`, `--ease`). Hiệu ứng nhẹ ≤ 200 ms, hiệu ứng ăn mừng ≤ 900 ms.
- Chỉ animate `transform` và `opacity` để mượt.
- Không chặn thao tác: người chơi tiếp tục bấm trong khi hiệu ứng chạy.
- Tắt hoàn toàn khi `settings.animations = false` hoặc `prefers-reduced-motion: reduce`.

## 6. Giao diện sáng/tối

- Đổi bằng `data-theme="dark|light"` trên `<html>`; mặc định theo cài đặt người dùng, lần đầu có thể theo `prefers-color-scheme`.
- Cả hai theme đạt tương phản chữ/nền tối thiểu 4.5:1 (WCAG AA), kể cả số ghi chú nhỏ.
- Không dựa vào **màu đơn thuần** để báo lỗi: số sai ngoài màu đỏ còn có viền hoặc gạch chân.

## 7. Khả năng truy cập và thao tác

- Làm được toàn bộ bằng bàn phím (xem `FEATURES.md` mục 2.3). Focus nhìn thấy rõ.
- Ô: `role="gridcell"`, bảng `role="grid"`, ô chọn `aria-selected="true"`; nút có `aria-label` tiếng Việt.
- Vùng bấm mỗi nút tối thiểu 40x40 px.
- `user-select: none` cho bảng và nút để không bôi đen nhầm khi bấm nhanh.

## 8. Khi vibe code giao diện

- Muốn đổi diện mạo: chỉ sửa `theme.css` (và `app.css` nếu đổi bố cục). Đừng sửa JS/DOM chỉ để làm đẹp.
- Làm đẹp từng phần nhỏ (bảng → số → bàn phím → màn hình phụ), xem kết quả mỗi bước bằng `npm run dev`.
- Sau mỗi lần sửa, thử cả hai theme và thử thu nhỏ cửa sổ về cỡ tối thiểu.
