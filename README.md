<p align="center">
  <img src="./logo.svg" alt="Godoki Logo" width="120" height="120" />
</p>

<h1 align="center">Godoki</h1>

<p align="center">
  <strong>Ứng dụng Sudoku offline đa nền tảng cho máy tính — viết bằng Go &amp; Wails v2</strong><br />
  Không quảng cáo · Nhẹ, nhanh · 8 giao diện (Theme) · Gợi ý thông minh kiểu người
</p>

<p align="center">
  <a href="https://github.com/viet15t12/godoki/actions/workflows/build.yml">
    <img src="https://github.com/viet15t12/godoki/actions/workflows/build.yml/badge.svg" alt="Build Status" />
  </a>
  <img src="https://img.shields.io/badge/Go-1.26-00ADD8?logo=go&logoColor=white" alt="Go" />
  <img src="https://img.shields.io/badge/Wails-v2-DF0000" alt="Wails v2" />
  <img src="https://img.shields.io/badge/Themes-8-7c3aed" alt="8 Themes" />
  <img src="https://img.shields.io/badge/Platform-Linux%20%7C%20Windows%20%7C%20macOS-4b5563" alt="Platforms" />
</p>

---

## Giao diện ứng dụng

<p align="center">
  <img src="./assets/preview-gameplay.svg" alt="Giao diện chơi Godoki" width="100%" />
</p>

---

## Tính năng nổi bật

- **4 mức độ khó chuẩn kiểu người**: **Dễ**, **Vừa**, **Khó**, **Cực khó** — bộ sinh đề và chấm độ khó đánh giá theo kỹ thuật suy luận của người chơi, đảm bảo mỗi đề có **duy nhất 1 nghiệm**.
- **Bút chì & Bút chì nhanh (Auto Notes)**: Ghi chú ứng viên theo từng ô, tự động xoá nháp khi điền số đúng, và điền nhanh toàn bộ nháp hợp lệ cho các ô trống (có tuỳ chọn giữ nháp cũ hoặc ghi đè).
- **Chế độ Tia chớp (Lightning Mode)**: Chọn số trước rồi chạm nhanh liên tiếp vào các ô cần điền.
- **Gợi ý hai bước & Tự hoàn thành**: Giải thích kỹ thuật và vùng liên quan trước khi điền giúp; tự hoàn thành bảng khi chỉ còn các bước đơn giản.
- **Tính điểm, Combo & Giới hạn lỗi**: Tuỳ chọn bật/tắt giới hạn 3 lỗi, lưu tự động ván đang chơi dở khi đóng ứng dụng.
- **Thống kê chi tiết & Đặt lại thống kê**: Theo dõi số ván chơi, số ván thắng, tỉ lệ thắng, thời gian tốt nhất và điểm cao nhất theo từng độ khó — kèm nút **Đặt lại thống kê** (có xác nhận 2 bước) ngay trong mục **Cài đặt**.
- **Bố cục Responsive**: Tự động thích ứng giữa chế độ **Ngang** (cửa sổ rộng) và **Dọc** (cửa sổ hẹp).

---

## Bộ sưu tập 8 Giao diện (Theme)

Godoki hỗ trợ chuyển đổi trực tiếp giữa **8 theme** sáng/tối ngay trong mục **Cài đặt**, với thẻ xem trước trực quan cho từng theme:

<p align="center">
  <img src="./assets/themes-showcase.svg" alt="Bộ sưu tập 8 theme của Godoki" width="100%" />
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

---

## Tải file thực thi

Mỗi lần đẩy mã lên nhánh `main` hoặc tạo tag phiên bản `v*` (ví dụ `v1.0.0`), GitHub Actions sẽ tự động chạy unit test và build file thực thi cho cả 3 hệ điều hành:

- **Linux (amd64)**: `godoki-linux-amd64.tar.gz`
- **Windows (amd64)**: `godoki-windows-amd64.exe`
- **macOS (Universal — Apple Silicon & Intel)**: `godoki-macos-universal.zip`

Bạn có thể tải bản build mới nhất tại mục [Releases](https://github.com/viet15t12/godoki/releases) hoặc tab [Actions](https://github.com/viet15t12/godoki/actions).

Để tạo bản phát hành mới từ Git:

```bash
git tag v1.0.0
git push origin v1.0.0
```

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
├── assets/                       # Hình ảnh minh hoạ cho README
├── build/appicon.png             # Biểu tượng ứng dụng Wails (sinh từ logo.svg)
├── frontend/                     # Giao diện HTML/CSS/JS thuần (Vite)
│   ├── public/logo.svg           # Favicon ứng dụng
│   └── src/
│       ├── api.js                # Cầu nối duy nhất gọi Go (có mock khi dev)
│       ├── board.js              # Bảng 9x9, highlight & điều khiển bàn phím
│       ├── numpad.js             # Bàn phím số 1-9 & thanh công cụ
│       ├── main.js               # Khởi tạo, đồng hồ, modal Cài đặt & Thống kê
│       └── styles/
│           ├── theme.css         # Toàn bộ biến màu của 8 theme
│           └── app.css           # Bố cục responsive & kiểu dáng
├── internal/
│   ├── sudoku/                   # Sinh đề, giải, chấm độ khó & gợi ý
│   ├── game/                     # Quản lý ván chơi, undo/redo, tính điểm
│   └── storage/                  # Lưu/tải/đặt lại cài đặt, ván dở & thống kê
├── app.go                        # Binding các phương thức Go sang JS
├── main.go                       # Điểm vào Wails & cấu hình cửa sổ
├── logo.svg                      # Logo gốc dạng vector của Godoki
└── wails.json                    # Cấu hình build Wails
```
