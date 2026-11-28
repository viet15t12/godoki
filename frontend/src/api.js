// api.js — LỚP DUY NHẤT nói chuyện với Go.
// Trong ứng dụng Wails, window.go.main.App.* do Wails tự gắn vào.
// Khi mở frontend bằng trình duyệt thường (npm run dev) thì dùng bản GIẢ (mock)
// để bạn chỉnh giao diện mà không cần chạy Go.
//
// Quy tắc: các file khác KHÔNG gọi window.go trực tiếp, chỉ import từ đây.

const bridge = () => window.go?.main?.App;

const mockView = () => ({
  cells: Array.from({ length: 81 }, (_, i) => ({
    value: i % 7 === 0 ? ((i % 9) + 1) : 0,
    given: i % 7 === 0,
    notes: 0,
    wrong: false,
  })),
  remaining: [0, 9, 9, 9, 9, 9, 9, 9, 9, 9],
  mistakes: 0, maxMistakes: 3, score: 0, combo: 0, elapsedSec: 0,
  difficulty: 'easy', status: 'playing', canUndo: false, canRedo: false, canAutoComplete: false,
});

const call = async (name, mock, ...args) => {
  const b = bridge();
  if (b) return b[name](...args);
  return mock();
};

export const newGame = (difficulty) => call('NewGame', mockView, difficulty);
export const placeNumber = (idx, n) => call('PlaceNumber', mockView, idx, n);
export const toggleNote = (idx, n) => call('ToggleNote', mockView, idx, n);
export const erase = (idx) => call('Erase', mockView, idx);
export const undo = () => call('Undo', mockView);
export const redo = () => call('Redo', mockView);
export const hint = () => call('Hint', () => ({ technique: 'mock', cell: -1, value: 0, highlight: [], reason: 'Gợi ý giả (chưa chạy trong Wails).' }));
export const applyHint = (idx, n) => call('ApplyHint', mockView, idx, n);
export const autoComplete = () => call('AutoComplete', mockView);
export const saveGame = (elapsedSec) => call('SaveGame', () => null, elapsedSec);
export const loadGame = () => call('LoadGame', mockView);
export const hasSavedGame = () => call('HasSavedGame', () => false);
export const finishGame = (elapsedSec) =>
  call('FinishGame', () => ({ score: 0, elapsedSec, newBestTime: false, newBestScore: false }), elapsedSec);
export const getStats = () =>
  call('GetStats', () => ({ version: 1, byDiff: {} }));
export const getSettings = () =>
  call('GetSettings', () => ({
    theme: 'dark',
    highlightAreas: true,
    highlightSame: true,
    showRemaining: true,
    animations: true,
    maxMistakes: 3,
    lightningMode: false,
  }));
export const saveSettings = (settings) => call('SaveSettings', () => null, settings);
