// api.js — LỚP DUY NHẤT nói chuyện với Go.
// Trong ứng dụng Wails, window.go.main.App.* do Wails tự gắn vào.
// Khi mở frontend bằng trình duyệt thường (npm run dev) thì dùng bản GIẢ (mock)
// để bạn chỉnh giao diện mà không cần chạy Go.
//
// Quy tắc: các file khác KHÔNG gọi window.go trực tiếp, chỉ import từ đây.

const bridge = () => window.go?.main?.App;

const MOCK_PUZZLE =
  '530070000600195000098000060800060003400803001700020006060000280000419005000080079';

let mockCells = null;
let mockUndo = [];
let mockRedo = [];
let mockStats = { version: 1, byDiff: {} };
let mockSettings = {
  theme: 'dark',
  highlightAreas: true,
  highlightSame: true,
  showRemaining: true,
  animations: true,
  soundEnabled: true,
  maxMistakes: 3,
  lightningMode: false,
  autoClearNotes: true,
};

function initMockCells() {
  mockCells = Array.from({ length: 81 }, (_, i) => {
    const v = Number(MOCK_PUZZLE[i]);
    return { value: v, given: v !== 0, notes: 0, wrong: false };
  });
  mockUndo = [];
  mockRedo = [];
}

function mockView() {
  if (!mockCells) initMockCells();
  const remaining = [0, 9, 9, 9, 9, 9, 9, 9, 9, 9];
  for (const c of mockCells) {
    if (c.value >= 1 && c.value <= 9 && !c.wrong && remaining[c.value] > 0) {
      remaining[c.value]--;
    }
  }
  return {
    cells: mockCells.map((c) => ({ ...c })),
    remaining,
    mistakes: 0,
    maxMistakes: mockSettings.maxMistakes,
    score: 0,
    combo: 0,
    elapsedSec: 0,
    difficulty: 'easy',
    shareCode: '1E00000000042',
    status: 'playing',
    canUndo: mockUndo.length > 0,
    canRedo: mockRedo.length > 0,
    canAutoComplete: false,
  };
}

function mockCandidates(idx) {
  const r = Math.floor(idx / 9);
  const c = idx % 9;
  const br = Math.floor(r / 3) * 3;
  const bc = Math.floor(c / 3) * 3;
  let used = 0;
  for (let k = 0; k < 9; k++) {
    const rv = mockCells[r * 9 + k].value;
    const cv = mockCells[k * 9 + c].value;
    const bv = mockCells[(br + Math.floor(k / 3)) * 9 + (bc + (k % 3))].value;
    if (rv) used |= 1 << rv;
    if (cv) used |= 1 << cv;
    if (bv) used |= 1 << bv;
  }
  return 0b1111111110 & ~used;
}

function pushMockUndo(snapshot) {
  mockUndo.push(snapshot);
  mockRedo = [];
}

const call = async (name, mock, ...args) => {
  const b = bridge();
  if (b && typeof b[name] === 'function') return b[name](...args);
  return mock(...args);
};

export const newGame = (difficulty) =>
  call('NewGame', () => {
    initMockCells();
    return { ...mockView(), difficulty: difficulty || 'easy' };
  }, difficulty);

export const newGameFromCode = (code) =>
  call('NewGameFromCode', () => {
    const trimmed = String(code || '').trim();
    if (trimmed.length !== 13) {
      throw new Error('Mã chia sẻ phải gồm đúng 13 ký tự');
    }
    initMockCells();
    return { ...mockView(), shareCode: trimmed };
  }, code);

export const saveShareImage = (dataURL, defaultName) =>
  call('SaveShareImage', () => {
    const a = document.createElement('a');
    a.href = dataURL;
    a.download = defaultName || 'godoki-share.png';
    a.click();
    return defaultName || 'godoki-share.png';
  }, dataURL, defaultName);

export const placeNumber = (idx, n) =>
  call('PlaceNumber', () => {
    if (!mockCells) initMockCells();
    const cell = mockCells[idx];
    if (!cell.given && (cell.value === 0 || cell.wrong)) {
      pushMockUndo(mockCells.map((c) => ({ ...c })));
      cell.value = n;
      cell.notes = 0;
      cell.wrong = false;
    }
    return mockView();
  }, idx, n);

export const toggleNote = (idx, n) =>
  call('ToggleNote', () => {
    if (!mockCells) initMockCells();
    if (!mockCells[idx].given && mockCells[idx].value === 0) {
      pushMockUndo(mockCells.map((c) => ({ ...c })));
      mockCells[idx].notes ^= 1 << n;
    }
    return mockView();
  }, idx, n);

export const autoNotes = (overwrite) =>
  call('AutoNotes', () => {
    if (!mockCells) initMockCells();
    const snap = mockCells.map((c) => ({ ...c }));
    let changed = false;
    for (let i = 0; i < 81; i++) {
      if (mockCells[i].value !== 0) continue;
      if (!overwrite && mockCells[i].notes !== 0) continue;
      const cand = mockCandidates(i);
      if (mockCells[i].notes !== cand) {
        mockCells[i].notes = cand;
        changed = true;
      }
    }
    if (changed) pushMockUndo(snap);
    return mockView();
  }, overwrite);

export const erase = (idx) =>
  call('Erase', () => {
    if (!mockCells) initMockCells();
    const cell = mockCells[idx];
    if (!cell.given && (cell.value === 0 || cell.wrong)) {
      pushMockUndo(mockCells.map((c) => ({ ...c })));
      cell.value = 0;
      cell.notes = 0;
      cell.wrong = false;
    }
    return mockView();
  }, idx);

export const undo = () =>
  call('Undo', () => {
    if (mockUndo.length > 0) {
      mockRedo.push(mockCells.map((c) => ({ ...c })));
      mockCells = mockUndo.pop();
    }
    return mockView();
  });

export const redo = () =>
  call('Redo', () => {
    if (mockRedo.length > 0) {
      mockUndo.push(mockCells.map((c) => ({ ...c })));
      mockCells = mockRedo.pop();
    }
    return mockView();
  });

export const hint = () =>
  call('Hint', () => ({
    technique: 'mock',
    cell: -1,
    value: 0,
    highlight: [],
    reason: 'Gợi ý giả (chưa chạy trong Wails).',
  }));

export const applyHint = (idx, n) => call('ApplyHint', mockView, idx, n);
export const autoComplete = () => call('AutoComplete', mockView);
export const saveGame = (elapsedSec) => call('SaveGame', () => null, elapsedSec);
export const loadGame = () => call('LoadGame', mockView);
export const hasSavedGame = () => call('HasSavedGame', () => false);
export const finishGame = (elapsedSec) =>
  call(
    'FinishGame',
    () => ({ score: 0, elapsedSec, newBestTime: false, newBestScore: false }),
    elapsedSec
  );
export const getStats = () =>
  call('GetStats', () => ({ version: mockStats.version, byDiff: { ...mockStats.byDiff } }));
export const getDashboard = () =>
  call('GetDashboard', () => ({
    hasSavedGame: false,
    streak: {
      currentStreak: 0,
      bestStreak: 0,
      playedToday: false,
      todayCount: 0,
      weekDays: ['T2', 'T3', 'T4', 'T5', 'T6', 'T7', 'CN'].map((label, idx) => ({
        label,
        date: '',
        count: 0,
        active: false,
        isToday: idx === (new Date().getDay() + 6) % 7,
      })),
    },
    currentWeek: {
      weekStart: '11.23',
      weekEnd: '11.29',
      dateRange: '11.23-11.29',
      nextUpdateDate: '11/30/2026',
      gamesCompleted: 0,
      perfectWins: 0,
      activeDays: 0,
      maxInOneDay: 0,
      total: 0,
      accuracy: 0,
      speed: 0,
      intensity: 0,
      endurance: 0,
      burst: 0,
    },
    lastWeek: {
      weekStart: '11.16',
      weekEnd: '11.22',
      dateRange: '11.16-11.22',
      nextUpdateDate: '11/30/2026',
      gamesCompleted: 0,
      perfectWins: 0,
      activeDays: 0,
      maxInOneDay: 0,
      total: 0,
      accuracy: 0,
      speed: 0,
      intensity: 0,
      endurance: 0,
      burst: 0,
    },
    totalPlayed: 0,
    totalWon: 0,
    totalPerfect: 0,
    bestScore: 0,
    stats: { version: mockStats.version, byDiff: { ...mockStats.byDiff } },
  }));
export const getBrainPowerReport = (weekOffset = -1) =>
  call(
    'GetBrainPowerReport',
    () => ({
      weekStart: weekOffset === 0 ? '11.23' : '11.16',
      weekEnd: weekOffset === 0 ? '11.29' : '11.22',
      dateRange: weekOffset === 0 ? '11.23-11.29' : '11.16-11.22',
      nextUpdateDate: '11/30/2026',
      gamesCompleted: 0,
      perfectWins: 0,
      activeDays: 0,
      maxInOneDay: 0,
      total: 0,
      accuracy: 0,
      speed: 0,
      intensity: 0,
      endurance: 0,
      burst: 0,
    }),
    weekOffset
  );
export const getAchievements = () => call('GetAchievements', () => []);
export const resetStats = () =>
  call('ResetStats', () => {
    mockStats = { version: 1, byDiff: {} };
    return null;
  });
export const getSettings = () => call('GetSettings', () => ({ ...mockSettings }));
export const saveSettings = (settings) =>
  call('SaveSettings', () => {
    mockSettings = { ...mockSettings, ...settings };
    return null;
  }, settings);
export const hasNativeAudio = () => call('HasNativeAudio', () => false);
export const playNativeSound = (name, arg = 0) =>
  call('PlaySound', () => false, name, arg);
