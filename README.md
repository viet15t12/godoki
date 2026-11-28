# Sudoku (Go + Wails)

Sudoku offline cho PC, không quảng cáo.

- Kế hoạch: `docs/PLAN.md`
- Kiến trúc và nhiệm vụ từng file: `docs/ARCHITECTURE.md`
- Prompt cho từng giai đoạn: `docs/PROMPTS.md`

## Bắt đầu nhanh

```bash
# 1. Cài công cụ (Fedora) — xem docs/PLAN.md, mục "Cài môi trường"
# 2. Trong thư mục dự án:
git init
go mod tidy
cd frontend && npm install && cd ..
wails dev -tags webkit2_41      # chạy app
go test ./internal/...          # chạy test logic
```

Chỉnh giao diện nhanh không cần Go: `cd frontend && npm run dev` rồi mở địa chỉ Vite in ra (dùng dữ liệu giả).
