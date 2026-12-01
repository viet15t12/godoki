<p align="center">
  <img src="./logo.svg" alt="Godoki Logo" width="120" height="120" />
</p>

<h1 align="center">Godoki</h1>

<p align="center">
  <strong>Ứng dụng Sudoku offline đa nền tảng cho máy tính — viết bằng Go &amp; Wails v2</strong><br />
  Không quảng cáo · 6 cấp độ suy luận chuẩn người chơi · 41 thành tựu · Âm thanh SFX bản địa &amp; Web Audio · 14 giao diện
</p>

<p align="center">
  <a href="https://github.com/viet15t12/godoki/actions/workflows/build.yml">
    <img src="https://github.com/viet15t12/godoki/actions/workflows/build.yml/badge.svg" alt="Build Status" />
  </a>
  <img src="https://img.shields.io/badge/Go-1.26-00ADD8?logo=go&logoColor=white" alt="Go" />
  <img src="https://img.shields.io/badge/Wails-v2-DF0000" alt="Wails v2" />
  <img src="https://img.shields.io/badge/Themes-14-7c3aed" alt="14 Themes" />
  <img src="https://img.shields.io/badge/Platform-Linux%20%7C%20Windows%20%7C%20macOS-4b5563" alt="Platforms" />
</p>

---

## Dashboard quản lý chính, Chuỗi & Thành tựu

Ngay khi mở ứng dụng, **Dashboard quản lý chính** hiển thị toàn cảnh tiến độ luyện tập của bạn:
- **Hệ thống Chuỗi ngày (Streak & Streak Freeze)**: theo dõi số ngày hoàn thành Sudoku liên tiếp, kỷ lục chuỗi dài nhất, trạng thái giữ chuỗi trong ngày, lịch hoạt động **7 ngày trong tuần (`T2` – `CN`)** và cơ chế đóng băng chuỗi bảo vệ tiến độ.
- **Thẻ Năng lực trí não**: hiển thị nhanh điểm tuần hiện tại (`0–100`), so sánh với tuần trước và mở báo cáo chi tiết chỉ bằng 1 chạm.
- **6 cấp độ khó & Chơi nhanh**: chọn ngay 1 trong 6 cấp độ (**Dễ**, **Trung bình**, **Khó**, **Chuyên gia**, **Bậc thầy**, **Cực khó**) với bộ sinh đề nền (puzzle pool) tức thì hoặc tiếp tục ván đang chơi dở bất cứ lúc nào (đồng hồ tự động tạm dừng & lưu khi về trang chủ).
- **Hệ thống 41 Thành tựu (Achievements)**: mở khoá huy hiệu theo cấp độ Đồng / Bạc / Vàng / Bạch kim, lọc theo nhóm thẻ, theo dõi tiến độ thành tựu sắp đạt và hiển thị thông báo nổi (toast) kèm âm thanh khi mở khoá.
- **Tổng quan KPI**: Tổng ván chơi, Tỉ lệ thắng, Số ván thắng hoàn hảo và Điểm cao nhất.

<p align="center">
  <img src="./assets/preview-dashboard.svg" alt="Dashboard quản lý chính của Godoki" width="100%" />
</p>

---

## Báo cáo Năng lực trí não (Brain Power)

Mỗi tuần (Thứ Hai – Chủ Nhật), Godoki tổng hợp lịch sử các ván thắng để tính điểm **Năng lực trí não** trên thang **100 điểm**, hỗ trợ chuyển đổi giữa **Tuần này** và **Tuần trước** kèm hộp giải thích chi tiết `(i)`:

<p align="center">
  <img src="./assets/preview-brainpower.svg" alt="Báo cáo Năng lực trí não" width="100%" />
</p>

| Hạng mục | Điểm tối đa | Ý nghĩa cốt lõi |
| :--- | :---: | :--- |
| **Đều đặn** | **30** | Số ngày trong tuần có ít nhất một ván thắng (tối đa `7/7` ngày) |
| **Chính xác** | **25** | Ít lỗi và ít dùng gợi ý trong các ván thắng |
| **Tốc độ** | **25** | Thời gian hoàn thành nhanh so với thời gian chuẩn (par) của từng cấp độ |
| **Độ khó** | **20** | Mức độ thử thách trung bình của các cấp độ đã chinh phục trong tuần |

---

## Giao diện chơi Sudoku

<p align="center">
  <img src="./assets/preview-gameplay.svg" alt="Giao diện chơi Godoki" width="100%" />
</p>

### Tính năng nổi bật

- **6 mức độ khó chuẩn kiểu người**: **Dễ**, **Trung bình**, **Khó**, **Chuyên gia**, **Bậc thầy**, **Cực khó** — bộ sinh đề và bộ giải mô phỏng kỹ thuật suy luận của người chơi (từ Naked/Hidden Single, Locked Candidates, Pair/Triple/Quad tới X-Wing, Swordfish, XY/XYZ-Wing, Unique Rectangle, Jellyfish, X-Chain, AIC, Forcing Chain), đảm bảo mỗi đề có **duy nhất 1 nghiệm**.
- **Âm thanh hiệu ứng SFX bản địa & Web Audio API**: Tổng hợp âm thanh nhẹ nhàng trực tiếp không cần file audio ngoài cho mọi thao tác (chọn ô, ghi chú bút chì, nháp nhanh, xoá, hoàn tác/làm lại, gợi ý) và quá trình giải (điền đúng tăng cao độ theo combo, báo lỗi trầm ấm, hoàn thành hàng/cột/khối 3×3, hoàn thành chữ số, chiến thắng & mở khoá thành tựu). Trên Linux phát trực tiếp qua backend Go bản địa (`pw-play` / `paplay` / `aplay`) tránh lỗi im lặng của WebKitGTK, tự động dùng Web Audio API trên Windows / macOS / trình duyệt. Hỗ trợ bật/tắt nhanh ngay trên **Topbar**, trong **Cài đặt** hoặc bằng phím tắt `M`.
- **Bút chì & Bút chì nhanh (Auto Notes)**: Ghi chú ứng viên theo từng ô, **bấm chuột phải trong ván chơi** (hoặc phím `P`) để bật/tắt nhanh chế độ bút chì, tự động xoá nháp khi điền số đúng, và điền nhanh toàn bộ nháp hợp lệ cho các ô trống (có tuỳ chọn giữ nháp cũ hoặc ghi đè).
- **Chế độ Tia chớp (Lightning Mode)**: Chọn số trước trên bảng chọn số, nhấn phím `1–9`, hoặc **lăn chuột** để chuyển nhanh theo thứ tự các số còn chọn được trong bảng chọn số — tự động làm nổi bật các số trùng và ghi chú nháp tương ứng, sau đó chạm nhanh liên tiếp vào các ô cần điền.
- **Chia sẻ đề bằng mã ngắn Base62 & ảnh PNG thành tích**: Mỗi ván chơi gắn với một mã ngắn **13 ký tự** (`0-9`, `a-z`, `A-Z`) kết hợp độ khó và seed sinh đề. Khi thắng, bạn có thể copy mã hoặc xuất **ảnh PNG thành tích** kèm **ma trận đề gốc chưa giải** và mã ngắn để người khác nhập lại và giải đúng cùng một đề.
- **Gợi ý hai bước & Tự hoàn thành**: Giải thích kỹ thuật và vùng liên quan trước khi điền giúp; tự hoàn thành bảng khi chỉ còn các bước đơn giản.
- **Tính điểm, Combo & Giới hạn lỗi**: Tuỳ chọn bật/tắt giới hạn 3 lỗi, lưu tự động ván đang chơi dở khi đóng ứng dụng hoặc quay về Dashboard.

---

## Bộ sưu tập 14 Giao diện (Theme)

Godoki hỗ trợ chuyển đổi trực tiếp giữa **14 theme** sáng/tối ngay trong mục **Cài đặt**, với thẻ xem trước trực quan cho từng theme — nổi bật với **Winter Noel** (đêm đông tuyết rơi), **Winter Noel v2** (tông trắng – đỏ – xanh lá kèm trang trí **Cây thông Noel** & **Ông già Noel**), **Trắng đen v2** (đơn sắc trắng tăng cường độ tương phản) và **Đen trắng** (giao diện đen hiện đại kết hợp ma trận các ô trắng viền đen sắc nét):

<p align="center">
  <img src="./assets/themes-showcase.svg" alt="Bộ sưu tập 14 theme của Godoki" width="100%" />
</p>

| Theme | Mã (`data-theme`) | Phong cách | Màu nền | Màu nhấn |
| :--- | :---: | :--- | :---: | :---: |
| **Tối mặc định** | `dark` | Tối hiện đại, cân bằng tương phản | `#12141a` | `#5575f0` |
| **Trắng đen** | `mono` | Tối giản, tương phản cao như in giấy | `#ffffff` | `#111111` |
| **Trắng đen v2** | `mono-v2` | Đơn sắc trắng cải thiện tương phản, viền & highlight sắc nét | `#f1f3f5` | `#111827` |
| **Đen trắng** | `mono-dark` | Giao diện đen hiện đại, ma trận các ô trắng viền đen | `#0c0e12` | `#f4f4f5` |
| **Vàng nhạt** | `cream` | Tông giấy ấm, dịu mắt khi chơi lâu | `#fbf4dc` | `#d9a400` |
| **Xanh dương sáng** | `sky` | Sáng sủa, tươi mới | `#eaf3ff` | `#2570e0` |
| **Xanh đen** | `navy` | Tối sâu, tông xanh navy | `#0b1626` | `#5aa9ff` |
| **Xanh lục nhạt** | `mint` | Nhẹ nhàng, thư giãn | `#eaf6ec` | `#2d8a4e` |
| **Đen tím** | `purple-dark` | Tối huyền bí, điểm nhấn tím | `#110c1c` | `#9333ea` |
| **Tím nhạt** | `lavender` | Sáng dịu, tông oải hương | `#f3ecff` | `#7c3aed` |
| **Đỏ** | `red` | Đỏ ruby trầm ấm, cá tính | `#1a0b0e` | `#e11d48` |
| **Hồng** | `pink` | Hồng phấn ngọt ngào, nhẹ mắt | `#fff0f6` | `#ec4899` |
| **Winter Noel** ❄️ | `winter` | Đêm đông Giáng sinh kèm hiệu ứng & bông tuyết rơi | `#0b192c` | `#dc2626` |
| **Winter Noel v2** 🎄 | `winter-v2` | Giáng sinh trắng – đỏ – xanh lá, Cây thông Noel & Ông già Noel | `#f6faf6` | `#c81d25` |

---

## Tải file thực thi

- **Linux (amd64)**: `godoki-linux-amd64.deb`, `godoki-linux-amd64.rpm`, `godoki-linux-amd64.AppImage`
- **Windows (amd64)**: `godoki-windows-amd64.exe`
- **macOS (Universal — Apple Silicon & Intel)**: `godoki-macos-universal.zip`

Bạn có thể tải bản build mới nhất tại mục [Releases](https://github.com/viet15t12/godoki/releases) hoặc tab [Actions](https://github.com/viet15t12/godoki/actions).

---

## Tự build & phát triển

### Yêu cầu môi trường
- **Go** >= 1.26
- **Node.js** >= 20
- **Wails CLI** v2 (`go install github.com/wailsapp/wails/v2/cmd/wails@v2.17.1`)
- Trên **Linux**: cần `gtk3` và `webkit2gtk-4.1` (`libgtk-3-dev libwebkit2gtk-4.1-dev` trên Ubuntu/Debian, hoặc `gtk3-devel webkit2gtk4.1-devel` trên Fedora).

### Các lệnh thường dùng

```bash
# Cài dependencies
go mod tidy
cd frontend && npm install && cd ..

# Chạy chế độ phát triển (hot-reload)
wails dev -tags webkit2_41      # Linux (webkit2gtk 4.1)
wails dev                       # Windows / macOS

# Build file thực thi production
wails build -tags webkit2_41    # Linux
wails build                     # Windows / macOS

# Chạy unit test logic Go
go test -v ./internal/...

# Chỉnh giao diện nhanh trên trình duyệt (dùng dữ liệu giả, không cần Go)
cd frontend && npm run dev
```

---

## Cấu trúc dự án

```text
godoki/
├── .github/workflows/build.yml   # GitHub Actions CI/CD build đa nền tảng
├── assets/                       # Hình ảnh minh hoạ SVG cho README
│   ├── preview-dashboard.svg     # Minh hoạ Dashboard & Chuỗi ngày
│   ├── preview-brainpower.svg    # Minh hoạ Báo cáo Năng lực trí não
│   ├── preview-gameplay.svg      # Minh hoạ giao diện chơi Sudoku
│   └── themes-showcase.svg       # Bộ sưu tập 14 giao diện
├── build/appicon.png             # Biểu tượng ứng dụng Wails (sinh từ logo.svg)
├── frontend/                     # Giao diện HTML/CSS/JS thuần (Vite)
│   ├── assets/icons/             # Bộ biểu tượng SVG đơn sắc (bông tuyết, cây thông, bộ não...)
│   ├── public/logo.svg           # Favicon ứng dụng
│   └── src/
│       ├── api.js                # Cầu nối duy nhất gọi Go (có mock khi dev)
│       ├── dashboard.js          # Dashboard chính, Chuỗi & Báo cáo Năng lực trí não
│       ├── achievements.js       # Giao diện 41 thành tựu & thông báo mở khoá
│       ├── levels.js             # Cấu hình 6 cấp độ khó & màu sắc
│       ├── board.js              # Bảng 9x9, highlight & điều khiển bàn phím
│       ├── numpad.js             # Bàn phím số 1-9, thanh công cụ, chuột phải & lăn chuột Tia chớp
│       ├── sound.js              # Điều phối âm thanh SFX bản địa (Linux) & Web Audio API
│       ├── effects.js            # Hoạt ảnh điểm, confetti, tuyết rơi & trang trí Winter Noel v2
│       ├── shareCard.js          # Vẽ ảnh PNG thành tích kèm đề gốc chưa giải & mã chia sẻ
│       ├── main.js               # Khởi tạo, đồng hồ, nút âm thanh, modal Cài đặt & Thống kê
│       └── styles/
│           ├── theme.css         # Toàn bộ biến màu của 14 theme
│           └── app.css           # Bố cục responsive & kiểu dáng
├── internal/
│   ├── audio/                    # Tổng hợp & phát âm thanh SFX bản địa trên Linux (PCM thuần Go)
│   ├── sudoku/                   # Sinh đề, pool nền, bộ giải người chơi nâng cao & gợi ý
│   ├── game/                     # Quản lý ván chơi, undo/redo, tính điểm & perfect win
│   └── storage/                  # Lưu cài đặt, ván dở, thống kê, chuỗi, Brain Power, thành tựu & migration
├── app.go                        # Binding các phương thức Go sang JS
├── main.go                       # Điểm vào Wails & cấu hình cửa sổ
├── logo.svg                      # Logo gốc dạng vector của Godoki
└── wails.json                    # Cấu hình build Wails
```
