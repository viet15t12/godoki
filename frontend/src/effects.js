// effects.js — hoạt ảnh và hiệu ứng (giai đoạn 7).
// Mỗi hàm chỉ làm hiệu ứng, KHÔNG đổi state hay gọi Go:
//   - floatScore(cellEl, "+10")   : điểm bay lên tại ô vừa điền đúng
//   - rippleUnit(cells[])         : gợn sóng khi hoàn thành hàng/cột/khối
//   - confetti()                  : pháo giấy khi đạt 50% tiến độ và khi thắng
//   - shakeCell(cellEl)           : rung nhẹ khi điền sai
// Tất cả phải tắt được bằng settings.animations và tôn trọng prefers-reduced-motion.

export function floatScore(cellEl, text) {}
export function rippleUnit(cellEls) {}
export function confetti() {}
export function shakeCell(cellEl) {}
