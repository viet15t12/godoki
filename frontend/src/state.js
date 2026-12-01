// state.js — trạng thái CỦA GIAO DIỆN (không phải luật chơi).
// Luật chơi và dữ liệu ván nằm ở Go; ở đây chỉ giữ thứ thuần UI:
//   - view: bản View mới nhất nhận từ Go (xem docs/ARCHITECTURE.md)
//   - selected: ô đang chọn (0-80 hoặc -1)
//   - mode: "pen" (điền số) | "note" (ghi chú bút chì)
//   - quickDigit: số đang "cầm" ở chế độ Số trước / bút nhanh (0 = tắt)
//   - settings: bật/tắt highlight, hoạt ảnh, tự xoá nháp, giao diện theme
//
// Cách dùng: state.set({...}) rồi các component đăng ký subscribe để vẽ lại.

export const THEMES = [
  { id: 'dark', label: 'Tối mặc định' },
  { id: 'mono', label: 'Trắng đen' },
  { id: 'mono-v2', label: 'Trắng đen v2' },
  { id: 'mono-dark', label: 'Đen trắng' },
  { id: 'cream', label: 'Vàng nhạt' },
  { id: 'sky', label: 'Xanh dương sáng' },
  { id: 'navy', label: 'Xanh đen' },
  { id: 'mint', label: 'Xanh lục nhạt' },
  { id: 'purple-dark', label: 'Đen tím' },
  { id: 'lavender', label: 'Tím nhạt' },
  { id: 'red', label: 'Đỏ' },
  { id: 'pink', label: 'Hồng' },
  { id: 'winter', label: 'Winter Noel', icon: 'snowflake' },
  { id: 'winter-v2', label: 'Winter Noel v2', icon: 'christmas-tree' },
];

export const state = {
  screen: 'dashboard', // 'dashboard' | 'game'
  dashboard: null,
  view: null,
  selected: -1,
  mode: 'pen',
  quickDigit: 0,
  modal: null,
  modalData: null,
  hint: null,
  settings: {
    highlightAreas: true,
    highlightSame: true,
    showRemaining: true,
    animations: true,
    soundEnabled: true,
    theme: 'dark',
    maxMistakes: 3,
    lightningMode: false,
    autoClearNotes: true,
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
