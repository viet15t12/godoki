# Godoki — Tài liệu kỹ thuật giải Sudoku

Chào mừng đến với trang tài liệu kỹ thuật giải Sudoku của **Godoki**. Mỗi kỹ thuật được viết một lần dưới dạng YAML và tự động sinh ra sơ đồ SVG tương tác từng bước dùng chung giữa trang web này và ứng dụng Godoki trên máy tính (Windows & Linux).

## Cách sử dụng

- Trên mỗi bàn cờ minh hoạ, nhấn `◀` / `▶` (hoặc phím mũi tên `←` / `→` khi đang chọn khung) để xem tới/lui từng bước, nhấn `⏯` hoặc `Space` để tự phát.
- Đổi giao diện sáng / tối ngay trên thanh tiêu đề — mọi bàn cờ SVG tự động đổi màu theo CSS variables.
- Nút **VI / en** trên thanh tiêu đề cho phép chuyển nhanh giữa tiếng Việt (mặc định) và tiếng Anh cho phần mô tả kỹ thuật và chú thích từng bước.

## 6 cấp độ suy luận trong Godoki

| Cấp độ | Tên tiếng Việt | Tên tiếng Anh | Kỹ thuật tiêu biểu |
| :---: | --- | --- | --- |
| 1 | Dễ | Easy | [Ô cuối cùng (Full House)](techniques/singles.md#o-cuoi-cung-full-house), [Đơn ẩn (Hidden Single)](techniques/singles.md#on-an-hidden-single), [Đơn trần (Naked Single)](techniques/singles.md#on-tran-naked-single) |
| 2 | Trung bình | Medium | [Ứng viên khoá loại 1 (Pointing)](techniques/intersections.md#ung-vien-khoa-loai-1-pointing), Naked/Hidden Pair |
| 3 | Khó | Hard | Triple, Quad, X-Wing, Skyscraper, 2-String Kite, Empty Rectangle |
| 4 | Chuyên gia | Expert | Swordfish, XY/XYZ/W-Wing, Unique Rectangle, Simple Colors |
| 5 | Bậc thầy | Master | X-Chain, XY-Chain, AIC, Sue de Coq, ALS-XZ |
| 6 | Cực khó | Extreme | ALS Chain, Death Blossom, Forcing Chain/Net, Kraken Fish |
