# Godoki — Tài liệu kỹ thuật giải Sudoku

Chào mừng đến với trang tài liệu kỹ thuật giải Sudoku của **Godoki**. Toàn bộ **50 kỹ thuật** thuộc **12 nhóm** được viết một lần dưới dạng YAML (song ngữ Việt/Anh) và tự động sinh ra sơ đồ SVG tương tác từng bước dùng chung giữa trang web này và ứng dụng Godoki trên máy tính (Windows & Linux).

## Cách sử dụng

- Trên mỗi bàn cờ minh hoạ, nhấn `◀` / `▶` (hoặc phím mũi tên `←` / `→` khi đang chọn khung) để xem tới/lui từng bước, nhấn `⏯` hoặc `Space` để tự phát.
- Đổi giao diện sáng / tối ngay trên thanh tiêu đề — mọi bàn cờ SVG tự động đổi màu theo CSS variables.
- Nút **VI / en** trên thanh tiêu đề cho phép chuyển nhanh giữa tiếng Việt (mặc định) và tiếng Anh cho phần mô tả kỹ thuật và chú thích từng bước.

## 6 cấp độ suy luận & Danh mục đầy đủ

| Cấp độ | Tên tiếng Việt | Tên tiếng Anh | Kỹ thuật tiêu biểu |
| :---: | --- | --- | --- |
| 1 | Dễ | Easy | [Full House, Hidden Single, Naked Single](techniques/singles.md) |
| 2 | Trung bình | Medium | [Locked Candidates (Pointing & Claiming)](techniques/intersections.md), [Naked / Hidden Pair](techniques/subsets.md) |
| 3 | Khó | Hard | [Triple & Quad](techniques/subsets.md), [X-Wing](techniques/fish.md#x-wing), [Skyscraper, 2-String Kite, Turbot Fish, Empty Rectangle](techniques/sdp.md) |
| 4 | Chuyên gia | Expert | [Swordfish, Finned X-Wing](techniques/fish.md), [UR Type 1–6, Hidden/Avoidable Rectangle, BUG+1](techniques/uniqueness.md), [XY/XYZ/W-Wing](techniques/wings.md), [Simple & Multi Colors](techniques/coloring.md) |
| 5 | Bậc thầy | Master | [Jellyfish, Finned Swordfish, Franken/Mutant Fish](techniques/fish.md), [Sue de Coq](techniques/misc.md), [Remote Pair, X-Chain, XY-Chain, AIC, Grouped Nice Loop](techniques/chains.md), [ALS-XZ, ALS-XY-Wing](techniques/als.md) |
| 6 | Cực khó | Extreme | [ALS Chain, Death Blossom](techniques/als.md), [Templates, Forcing Chain, Forcing Net, Kraken Fish, Brute Force](techniques/last-resort.md) |
