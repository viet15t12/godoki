// state.js — trạng thái CỦA GIAO DIỆN (không phải luật chơi).
// Luật chơi và dữ liệu ván nằm ở Go; ở đây chỉ giữ thứ thuần UI:
//   - view: bản View mới nhất nhận từ Go (xem docs/ARCHITECTURE.md)
//   - selected: ô đang chọn (0-80 hoặc -1)
//   - mode: "pen" (điền số) | "note" (ghi chú)
//   - quickDigit: số đang "cầm" ở chế độ Số trước / bút nhanh (0 = tắt)
//   - settings: bật/tắt highlight, hoạt ảnh, giao diện sáng/tối
//
// Cách dùng: state.set({...}) rồi các component đăng ký subscribe để vẽ lại.

export const state = {
  view: null,
  selected: -1,
  mode: 'pen',
  quickDigit: 0,
  settings: {
    highlightAreas: true,
    highlightSame: true,
    showRemaining: true,
    animations: true,
    theme: 'dark',
    maxMistakes: 3,
    lightningMode: false,
  },
  _subs: new Set(),
  set(patch) {
    Object.assign(this, patch);
    this._subs.forEach((fn) => fn(this));
  },
  subscribe(fn) {
    this._subs.add(fn);
    return () => this._subs.delete(fn);
  },
};
