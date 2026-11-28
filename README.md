<p align="center">
  <img src="./logo.svg" alt="Godoki Logo" width="120" height="120" />
</p>

<h1 align="center">Godoki</h1>

<p align="center">
  <strong>Ứng dụng Sudoku offline đa nền tảng cho máy tính — viết bằng Go &amp; Wails v2</strong><br />
  Không quảng cáo · Nhẹ, nhanh · Dashboard Chuỗi &amp; Năng lực trí não · 11 giao diện
</p>

<p align="center">
  <a href="https://github.com/viet15t12/godoki/actions/workflows/build.yml">
    <img src="https://github.com/viet15t12/godoki/actions/workflows/build.yml/badge.svg" alt="Build Status" />
  </a>
  <img src="https://img.shields.io/badge/Go-1.26-00ADD8?logo=go&logoColor=white" alt="Go" />
  <img src="https://img.shields.io/badge/Wails-v2-DF0000" alt="Wails v2" />
  <img src="https://img.shields.io/badge/Themes-11-7c3aed" alt="11 Themes" />
  <img src="https://img.shields.io/badge/Platform-Linux%20%7C%20Windows%20%7C%20macOS-4b5563" alt="Platforms" />
</p>

---

## Dashboard quản lý chính & Hệ thống Chuỗi (Streak)

Ngay khi mở ứng dụng, **Dashboard quản lý chính** hiển thị toàn cảnh tiến độ luyện tập của bạn:
- **Hệ thống Chuỗi ngày (Streak)**: theo dõi số ngày hoàn thành Sudoku liên tiếp, kỷ lục chuỗi dài nhất, trạng thái giữ chuỗi trong ngày và lịch hoạt động **7 ngày trong tuần (`T2` – `CN`)**.
- **Thẻ Năng lực trí não**: hiển thị nhanh điểm tuần hiện tại (`0–100`), so sánh với tuần trước và mở báo cáo chi tiết chỉ bằng 1 chạm.
- **Chơi nhanh & Tiếp tục ván dở**: chọn ngay 1 trong 4 độ khó hoặc quay lại ván đang chơi dở bất cứ lúc nào (đồng hồ tự động tạm dừng & lưu khi về trang chủ).
- **Tổng quan KPI**: Tổng ván chơi, Tỉ lệ thắng, Số ván thắng hoàn hảo và Điểm cao nhất.

<p align="center">
  <img src="./assets/preview-dashboard.svg" alt="Dashboard quản lý chính của Godoki" width="100%" />
</p>

---

## Báo cáo Năng lực trí não (Brain Power)

Mỗi tuần (Thứ Hai – Chủ Nhật), Godoki tổng hợp lịch sử các ván thắng để tính điểm **Năng lực trí não** trên thang **100 điểm**, hỗ trợ chuyển đổi giữa **Tuần này** và **Tuần trước** kèm hộp giải thích chi tiết `(i)`:

<p align="center">
  <img src="./assets/preview-brainpower.svg" alt="Báo cáo Năng lực trí não và giải thích 5 hạng mục" width="100%" />
</p>

| Hạng mục | Điểm tối đa | Ý nghĩa cốt lõi |
| :--- | :---: | :--- |
| **Độ chính xác** | **30** | Tỉ lệ & số lượng ván thắng hoàn hảo (`0` lỗi, không gợi ý, không hoàn tác) |
| **Tốc độ** | **25** | Thời gian hoàn thành nhanh so với mốc chuẩn độ khó (Dễ `300s`, Vừa `600s`, Khó `900s`, Cực khó `1500s`) |
| **Cường độ** | **20** | Độ khó trung bình của các câu đố đã giải trong tuần |
| **Sức bền** | **15** | Số ngày hoạt động hoàn thành câu đố trong tuần (tối đa `7/7` ngày) |
| **Bùng nổ** | **10** | Kỷ lục số câu đố hoàn thành nhiều nhất trong một ngày của tuần |

---

## Giao diện chơi Sudoku

<p align="center">
  <img src="./assets/preview-gameplay.svg" alt="Giao diện chơi Godoki" width="100%" />
</p>

### Tính năng nổi bật

- **4 mức độ khó chuẩn kiểu người**: **Dễ**, **Vừa**, **Khó**, **Cực khó** — bộ sinh đề và chấm độ khó đánh giá theo kỹ thuật suy luận của người chơi, đảm bảo mỗi đề có **duy nhất 1 nghiệm**.
- **Bút chì & Bút chì nhanh (Auto Notes)**: Ghi chú ứng viên theo từng ô, tự động xoá nháp khi điền số đúng, và điền nhanh toàn bộ nháp hợp lệ cho các ô trống (có tuỳ chọn giữ nháp cũ hoặc ghi đè).
- **Chế độ Tia chớp (Lightning Mode)**: Chọn số trước trên bảng chọn số hoặc nhấn phím `1–9` để tự động làm nổi bật các số trùng và ghi chú nháp tương ứng, sau đó chạm nhanh liên tiếp vào các ô cần điền.
- **Chia sẻ đề bằng mã ngắn Base62 & ảnh PNG thành tích**: Mỗi ván chơi gắn với một mã ngắn **13 ký tự** (`0-9`, `a-z`, `A-Z`) kết hợp độ khó và seed sinh đề. Khi thắng, bạn có thể copy mã hoặc xuất **ảnh PNG thành tích** kèm **ma trận đề gốc chưa giải** và mã ngắn để người khác nhập lại và giải đúng cùng một đề.
- **Gợi ý hai bước & Tự hoàn thành**: Giải thích kỹ thuật và vùng liên quan trước khi điền giúp; tự hoàn thành bảng khi chỉ còn các bước đơn giản.
- **Tính điểm, Combo & Giới hạn lỗi**: Tuỳ chọn bật/tắt giới hạn 3 lỗi, lưu tự động ván đang chơi dở khi đóng ứng dụng hoặc quay về Dashboard.

---

## Bộ sưu tập 11 Giao diện (Theme)

Godoki hỗ trợ chuyển đổi trực tiếp giữa **11 theme** sáng/tối ngay trong mục **Cài đặt**, với thẻ xem trước trực quan cho từng theme — đặc biệt theme **Winter Noel** đi kèm **hiệu ứng tuyết rơi, icon bông tuyết Noel xoay nhẹ** và pháo giấy chiến thắng sắc màu Giáng sinh:

<p align="center">
  <img src="./assets/themes-showcase.svg" alt="Bộ sưu tập 11 theme của Godoki" width="100%" />
</p>

| Theme | Mã (`data-theme`) | Phong cách | Màu nền | Màu nhấn |
| :--- | :---: | :--- | :---: | :---: |
| **Tối mặc định** | `dark` | Tối hiện đại, cân bằng tương phản | `#12141a` | `#5575f0` |
| **Trắng đen** | `mono` | Tối giản, tương phản cao như in giấy | `#ffffff` | `#111111` |
| **Vàng nhạt** | `cream` | Tông giấy ấm, dịu mắt khi chơi lâu | `#fbf4dc` | `#d9a400` |
| **Xanh dương sáng** | `sky` | Sáng sủa, tươi mới | `#eaf3ff` | `#2570e0` |
| **Xanh đen** | `navy` | Tối sâu, tông xanh navy | `#0b1626` | `#5aa9ff` |
| **Xanh lục nhạt** | `mint` | Nhẹ nhàng, thư giãn | `#eaf6ec` | `#2d8a4e` |
| **Đen tím** | `purple-dark` | Tối huyền bí, điểm nhấn tím | `#110c1c` | `#9333ea` |
| **Tím nhạt** | `lavender` | Sáng dịu, tông oải hương | `#f3ecff` | `#7c3aed` |
| **Đỏ** | `red` | Đỏ ruby trầm ấm, cá tính | `#1a0b0e` | `#e11d48` |
| **Hồng** | `pink` | Hồng phấn ngọt ngào, nhẹ mắt | `#fff0f6` | `#ec4899` |
| **Winter Noel** ❄️ | `winter` | Đêm đông Giáng sinh kèm hiệu ứng & bông tuyết rơi | `#0b192c` | `#dc2626` |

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
│   └── themes-showcase.svg       # Bộ sưu tập 11 giao diện
├── build/appicon.png             # Biểu tượng ứng dụng Wails (sinh từ logo.svg)
├── frontend/                     # Giao diện HTML/CSS/JS thuần (Vite)
│   ├── assets/icons/             # Bộ biểu tượng SVG đơn sắc (bông tuyết, bộ não, ngọn lửa...)
│   ├── public/logo.svg           # Favicon ứng dụng
│   └── src/
│       ├── api.js                # Cầu nối duy nhất gọi Go (có mock khi dev)
│       ├── dashboard.js          # Dashboard chính, Chuỗi & Báo cáo Năng lực trí não
│       ├── board.js              # Bảng 9x9, highlight & điều khiển bàn phím
│       ├── numpad.js             # Bàn phím số 1-9 & thanh công cụ
│       ├── effects.js            # Hoạt ảnh điểm, confetti & hiệu ứng tuyết rơi Winter Noel
│       ├── shareCard.js          # Vẽ ảnh PNG thành tích kèm đề gốc chưa giải & mã chia sẻ
│       ├── main.js               # Khởi tạo, đồng hồ, modal Cài đặt & Thống kê
│       └── styles/
│           ├── theme.css         # Toàn bộ biến màu của 11 theme
│           └── app.css           # Bố cục responsive & kiểu dáng
├── internal/
│   ├── sudoku/                   # Sinh đề, giải, chấm độ khó & gợi ý
│   ├── game/                     # Quản lý ván chơi, undo/redo, tính điểm & perfect win
│   └── storage/                  # Lưu cài đặt, ván dở, thống kê, lịch sử, chuỗi & Brain Power
├── app.go                        # Binding các phương thức Go sang JS
├── main.go                       # Điểm vào Wails & cấu hình cửa sổ
├── logo.svg                      # Logo gốc dạng vector của Godoki
└── wails.json                    # Cấu hình build Wails
```
