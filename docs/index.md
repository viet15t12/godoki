# Godoki — Tài liệu kỹ thuật giải Sudoku

Chào mừng đến với trang tài liệu kỹ thuật giải Sudoku của **Godoki**. Toàn bộ kỹ thuật được viết một lần dưới dạng YAML (song ngữ Việt/Anh) và tự động sinh ra sơ đồ SVG tương tác từng bước dùng chung giữa trang web này và ứng dụng Godoki trên máy tính (Windows & Linux).

## Cách sử dụng

- Trên mỗi bàn cờ minh hoạ, nhấn `◀` / `▶` (hoặc phím mũi tên `←` / `→` khi đang chọn khung) để xem tới/lui từng bước, nhấn `⏯` hoặc `Space` để tự phát.
- Đổi giao diện sáng / tối ngay trên thanh tiêu đề — mọi bàn cờ SVG tự động đổi màu theo CSS variables.
- Nút **VI / en** trên thanh tiêu đề cho phép chuyển nhanh giữa tiếng Việt (mặc định) và tiếng Anh cho phần mô tả kỹ thuật và chú thích từng bước.

## 6 cấp độ suy luận & Danh mục kỹ thuật

| Cấp độ | Tên tiếng Việt | Tên tiếng Anh | Kỹ thuật tiêu biểu |
| :---: | --- | --- | --- |
| 1 | Dễ | Easy | [Full House](techniques/singles.md#o-cuoi-cung-full-house), [Hidden Single](techniques/singles.md#on-an-hidden-single), [Naked Single](techniques/singles.md#on-tran-naked-single) |
| 2 | Trung bình | Medium | [Locked Candidates (Pointing & Claiming)](techniques/intersections.md), [Naked / Hidden Pair](techniques/subsets.md) |
| 3 | Khó | Hard | [Triple & Quad](techniques/subsets.md), [X-Wing](techniques/fish.md#x-wing), [Skyscraper, 2-String Kite, Empty Rectangle](techniques/sdp.md) |
| 4 | Chuyên gia | Expert | [Swordfish](techniques/fish.md#swordfish), [Unique Rectangle & BUG+1](techniques/uniqueness.md), [XY-Wing & XYZ-Wing](techniques/wings.md), [Simple Colors](techniques/coloring.md) |
| 5 | Bậc thầy | Master | [Remote Pair, X-Chain, XY-Chain](techniques/chains.md) |
| 6 | Cực khó | Extreme | ALS Chain, Death Blossom, Forcing Net, Kraken Fish *(Giai đoạn sau)* |
