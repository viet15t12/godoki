// numpad.js — bàn phím số 1-9, bút nháp, bút nhanh, undo/redo và phím tắt đầy đủ.
import { state } from './state.js';
import {
  placeNumber,
  toggleNote,
  erase,
  undo,
  redo,
  hint,
  applyHint,
  autoComplete,
  saveSettings,
} from './api.js';

const TECH_LABELS = {
  naked_single: 'Ô chỉ còn 1 ứng viên (Naked Single)',
  hidden_single: 'Số duy nhất trong vùng (Hidden Single)',
  naked_pair: 'Cặp ứng viên (Naked Pair)',
  pointing_pair: 'Ứng viên chỉ hướng (Pointing Pair)',
  x_wing: 'Kỹ thuật X-Wing',
  wrong_cells: 'Có số điền sai',
  none: 'Chưa có gợi ý dễ',
};

function nextQuickDigit(remaining, current) {
  if (!remaining || !current || remaining[current] > 0) return current;
  for (let step = 1; step <= 9; step++) {
    const candidate = ((current - 1 + step) % 9) + 1;
    if (remaining[candidate] > 0) return candidate;
  }
  return 0;
}

export function mountNumpad(numpadRoot, toolbarRoot) {
  numpadRoot.textContent = '';
  toolbarRoot.textContent = '';

  const noteBtn = document.createElement('button');
  noteBtn.type = 'button';
  noteBtn.className = 'tool-btn';
  noteBtn.textContent = 'Ghi chú';
  noteBtn.setAttribute('aria-label', 'Bật hoặc tắt chế độ ghi chú');
  noteBtn.addEventListener('click', toggleMode);

  const eraseBtn = document.createElement('button');
  eraseBtn.type = 'button';
  eraseBtn.className = 'tool-btn';
  eraseBtn.textContent = 'Xoá';
  eraseBtn.setAttribute('aria-label', 'Xoá ô đang chọn');
  eraseBtn.addEventListener('click', handleErase);

  const undoBtn = document.createElement('button');
  undoBtn.type = 'button';
  undoBtn.className = 'tool-btn';
  undoBtn.textContent = 'Hoàn tác';
  undoBtn.setAttribute('aria-label', 'Hoàn tác thao tác vừa rồi');
  undoBtn.addEventListener('click', handleUndo);

  const redoBtn = document.createElement('button');
  redoBtn.type = 'button';
  redoBtn.className = 'tool-btn';
  redoBtn.textContent = 'Làm lại';
  redoBtn.setAttribute('aria-label', 'Làm lại thao tác');
  redoBtn.addEventListener('click', handleRedo);

  const hintBtn = document.createElement('button');
  hintBtn.type = 'button';
  hintBtn.className = 'tool-btn';
  hintBtn.textContent = 'Gợi ý';
  hintBtn.setAttribute('aria-label', 'Gợi ý bước tiếp theo');
  hintBtn.addEventListener('click', handleHint);

  const autoBtn = document.createElement('button');
  autoBtn.type = 'button';
  autoBtn.className = 'tool-btn';
  autoBtn.textContent = 'Hoàn thành';
  autoBtn.setAttribute('aria-label', 'Tự hoàn thành các ô còn lại');
  autoBtn.addEventListener('click', handleAutoComplete);

  const newGameBtn = document.createElement('button');
  newGameBtn.type = 'button';
  newGameBtn.className = 'tool-btn primary';
  newGameBtn.textContent = 'Ván mới';
  newGameBtn.setAttribute('aria-label', 'Chọn ván mới');
  newGameBtn.addEventListener('click', () => {
    state.set({ modal: 'new-game' });
  });

  let settingsOpen = false;
  const settingsBtn = document.createElement('button');
  settingsBtn.type = 'button';
  settingsBtn.className = 'tool-btn';
  settingsBtn.textContent = 'Cài đặt';
  settingsBtn.setAttribute('aria-label', 'Mở hoặc đóng bảng cài đặt');
  settingsBtn.setAttribute('aria-expanded', 'false');

  toolbarRoot.append(
    noteBtn,
    eraseBtn,
    undoBtn,
    redoBtn,
    hintBtn,
    autoBtn,
    newGameBtn,
    settingsBtn
  );

  const hintBanner = document.createElement('div');
  hintBanner.className = 'hint-banner hidden';
  const hintText = document.createElement('p');
  hintText.className = 'hint-text';
  const hintFillBtn = document.createElement('button');
  hintFillBtn.type = 'button';
  hintFillBtn.className = 'tool-btn primary hint-fill-btn';
  hintFillBtn.textContent = 'Điền giúp (-20đ)';
  hintFillBtn.addEventListener('click', handleApplyHint);
  hintBanner.append(hintText, hintFillBtn);
  toolbarRoot.after(hintBanner);

  const settingsPanel = document.createElement('div');
  settingsPanel.className = 'settings-panel hidden';
  settingsPanel.setAttribute('role', 'region');
  settingsPanel.setAttribute('aria-label', 'Cài đặt hỗ trợ trực quan');

  const SETTING_ITEMS = [
    { key: 'highlightAreas', label: 'Highlight vùng' },
    { key: 'highlightSame', label: 'Highlight số giống nhau' },
    { key: 'showRemaining', label: 'Hiện số còn lại' },
    { key: 'animations', label: 'Hoạt ảnh' },
    { key: 'lightningMode', label: 'Chế độ Tia chớp' },
  ];
  const settingInputs = {};

  for (const item of SETTING_ITEMS) {
    const row = document.createElement('label');
    row.className = 'setting-row';

    const text = document.createElement('span');
    text.textContent = item.label;

    const input = document.createElement('input');
    input.type = 'checkbox';
    input.className = 'setting-toggle';
    input.checked = Boolean(state.settings?.[item.key]);
    input.addEventListener('change', () => {
      const next = {
        ...state.settings,
        [item.key]: input.checked,
      };
      state.set({ settings: next });
      saveSettings(next).catch(() => {});
    });

    row.append(text, input);
    settingsPanel.appendChild(row);
    settingInputs[item.key] = input;
  }

  const limitRow = document.createElement('label');
  limitRow.className = 'setting-row';
  const limitText = document.createElement('span');
  limitText.textContent = 'Giới hạn 3 lỗi';
  const limitInput = document.createElement('input');
  limitInput.type = 'checkbox';
  limitInput.className = 'setting-toggle';
  limitInput.checked = (state.settings?.maxMistakes ?? 3) > 0;
  limitInput.addEventListener('change', () => {
    const next = {
      ...state.settings,
      maxMistakes: limitInput.checked ? 3 : 0,
    };
    state.set({ settings: next });
    saveSettings(next).catch(() => {});
  });
  limitRow.append(limitText, limitInput);
  settingsPanel.appendChild(limitRow);

  const themeRow = document.createElement('label');
  themeRow.className = 'setting-row';
  const themeText = document.createElement('span');
  themeText.textContent = 'Giao diện sáng';
  const themeInput = document.createElement('input');
  themeInput.type = 'checkbox';
  themeInput.className = 'setting-toggle';
  themeInput.checked = state.settings?.theme === 'light';
  themeInput.addEventListener('change', () => {
    const theme = themeInput.checked ? 'light' : 'dark';
    document.documentElement.dataset.theme = theme;
    const next = { ...state.settings, theme };
    state.set({ settings: next });
    saveSettings(next).catch(() => {});
  });
  themeRow.append(themeText, themeInput);
  settingsPanel.appendChild(themeRow);

  toolbarRoot.after(settingsPanel);

  function setSettingsOpen(open) {
    settingsOpen = open;
    settingsPanel.classList.toggle('hidden', !open);
    settingsBtn.classList.toggle('active', open);
    settingsBtn.setAttribute('aria-expanded', open ? 'true' : 'false');
  }

  settingsBtn.addEventListener('click', () => setSettingsOpen(!settingsOpen));

  const numBtns = [];
  const remEls = [];
  for (let n = 1; n <= 9; n++) {
    const btn = document.createElement('button');
    btn.type = 'button';
    btn.className = 'num-btn';
    btn.setAttribute('aria-label', `Số ${n}`);

    const digitEl = document.createElement('span');
    digitEl.className = 'num-digit';
    digitEl.textContent = String(n);

    const remEl = document.createElement('span');
    remEl.className = 'num-rem';

    btn.append(digitEl, remEl);

    let holdTimer = null;
    let heldTriggered = false;

    const clearHold = () => {
      if (holdTimer) {
        clearTimeout(holdTimer);
        holdTimer = null;
      }
    };

    btn.addEventListener('pointerdown', () => {
      if (btn.disabled) return;
      heldTriggered = false;
      clearHold();
      holdTimer = setTimeout(() => {
        heldTriggered = true;
        state.set({ quickDigit: state.quickDigit === n ? 0 : n });
      }, 350);
    });

    btn.addEventListener('pointerup', clearHold);
    btn.addEventListener('pointerleave', clearHold);
    btn.addEventListener('pointercancel', clearHold);

    btn.addEventListener('dblclick', (e) => {
      e.preventDefault();
      if (btn.disabled) return;
      state.set({ quickDigit: state.quickDigit === n ? 0 : n });
    });

    btn.addEventListener('click', () => {
      if (heldTriggered) {
        heldTriggered = false;
        return;
      }
      if (state.quickDigit === n) {
        state.set({ quickDigit: 0 });
        return;
      }
      handleDigit(n, state.mode === 'note');
    });

    numpadRoot.appendChild(btn);
    numBtns.push(btn);
    remEls.push(remEl);
  }

  function toggleMode() {
    state.set({ mode: state.mode === 'pen' ? 'note' : 'pen' });
  }

  async function handleDigit(n, asNote) {
    if (state.selected < 0 || state.view?.status !== 'playing') return;
    try {
      const elapsed = state.view.elapsedSec || 0;
      const view = asNote
        ? await toggleNote(state.selected, n)
        : await placeNumber(state.selected, n);
      const nextQuick = nextQuickDigit(view.remaining, state.quickDigit);
      state.set({
        view: { ...view, elapsedSec: elapsed },
        quickDigit: nextQuick,
        hint: null,
      });
    } catch {
      // Bỏ qua lỗi thao tác không hợp lệ.
    }
  }

  async function handleErase() {
    if (state.selected < 0 || state.view?.status !== 'playing') return;
    try {
      const elapsed = state.view.elapsedSec || 0;
      const view = await erase(state.selected);
      state.set({ view: { ...view, elapsedSec: elapsed } });
    } catch {
      // Bỏ qua lỗi khi xoá ô đề cho sẵn.
    }
  }

  async function handleUndo() {
    if (state.view?.status !== 'playing' || !state.view?.canUndo) return;
    const elapsed = state.view.elapsedSec || 0;
    const view = await undo();
    state.set({ view: { ...view, elapsedSec: elapsed } });
  }

  async function handleRedo() {
    if (state.view?.status !== 'playing' || !state.view?.canRedo) return;
    const elapsed = state.view.elapsedSec || 0;
    const view = await redo();
    state.set({ view: { ...view, elapsedSec: elapsed }, hint: null });
  }

  async function handleHint() {
    if (state.view?.status !== 'playing') return;
    if (state.hint?.step === 1 && state.hint.cell >= 0) {
      state.set({
        selected: state.hint.cell,
        hint: { ...state.hint, step: 2 },
      });
      return;
    }
    try {
      const h = await hint();
      state.set({ hint: { ...h, step: 1 } });
    } catch {
      // Bỏ qua nếu không gọi được gợi ý.
    }
  }

  async function handleApplyHint() {
    if (state.view?.status !== 'playing' || !state.hint || state.hint.cell < 0 || !state.hint.value) {
      return;
    }
    try {
      const elapsed = state.view.elapsedSec || 0;
      const view = await applyHint(state.hint.cell, state.hint.value);
      state.set({
        view: { ...view, elapsedSec: elapsed },
        hint: null,
      });
    } catch {
      // Bỏ qua lỗi.
    }
  }

  async function handleAutoComplete() {
    if (state.view?.status !== 'playing' || !state.view?.canAutoComplete) return;
    try {
      const elapsed = state.view.elapsedSec || 0;
      const view = await autoComplete();
      state.set({
        view: { ...view, elapsedSec: elapsed },
        hint: null,
      });
    } catch {
      // Bỏ qua.
    }
  }

  function moveSelection(dr, dc) {
    const cur = state.selected < 0 ? 0 : state.selected;
    const r = Math.max(0, Math.min(8, Math.floor(cur / 9) + dr));
    const c = Math.max(0, Math.min(8, (cur % 9) + dc));
    state.set({ selected: r * 9 + c });
  }

  document.addEventListener('keydown', (e) => {
    if (e.key === 'Escape') {
      if (state.modal) {
        if (state.view) state.set({ modal: null });
        return;
      }
      if (settingsOpen) {
        setSettingsOpen(false);
        return;
      }
      if (state.quickDigit > 0) {
        state.set({ quickDigit: 0 });
      }
      return;
    }
    if (state.modal) return;
    if (e.target instanceof HTMLInputElement || e.target instanceof HTMLTextAreaElement) return;

    const mod = e.ctrlKey || e.metaKey;
    if (mod && !e.altKey) {
      const k = e.key.toLowerCase();
      if (k === 'z' && !e.shiftKey) {
        e.preventDefault();
        handleUndo();
        return;
      }
      if (k === 'y' || (k === 'z' && e.shiftKey)) {
        e.preventDefault();
        handleRedo();
        return;
      }
    }

    if (e.shiftKey && !mod && !e.altKey) {
      const m = /^Digit([1-9])$/.exec(e.code) || /^Numpad([1-9])$/.exec(e.code);
      if (m) {
        e.preventDefault();
        handleDigit(Number(m[1]), true);
        return;
      }
    }

    if (!e.shiftKey && !mod && !e.altKey && e.key >= '1' && e.key <= '9') {
      e.preventDefault();
      handleDigit(Number(e.key), state.mode === 'note');
      return;
    }

    if ((e.key === 'h' || e.key === 'H') && !mod && !e.altKey) {
      e.preventDefault();
      handleHint();
      return;
    }

    if ((e.key === 'n' || e.key === 'N' || e.key === ' ') && !mod && !e.altKey) {
      e.preventDefault();
      toggleMode();
      return;
    }

    switch (e.key) {
      case 'Backspace':
      case 'Delete':
      case '0':
        e.preventDefault();
        handleErase();
        break;
      case 'ArrowUp':
        e.preventDefault();
        moveSelection(-1, 0);
        break;
      case 'ArrowDown':
        e.preventDefault();
        moveSelection(1, 0);
        break;
      case 'ArrowLeft':
        e.preventDefault();
        moveSelection(0, -1);
        break;
      case 'ArrowRight':
        e.preventDefault();
        moveSelection(0, 1);
        break;
    }
  });

  state.subscribe((s) => {
    const playing = s.view?.status === 'playing';
    const rem = s.view?.remaining;
    const noteActive = s.mode === 'note';

    noteBtn.classList.toggle('active', noteActive);
    noteBtn.textContent = noteActive ? 'Ghi chú: BẬT' : 'Ghi chú';
    noteBtn.setAttribute('aria-pressed', noteActive ? 'true' : 'false');

    eraseBtn.disabled = !playing || s.selected < 0;
    undoBtn.disabled = !playing || !s.view?.canUndo;
    redoBtn.disabled = !playing || !s.view?.canRedo;
    hintBtn.disabled = !playing;
    autoBtn.disabled = !playing || !s.view?.canAutoComplete;

    if (s.hint && playing) {
      hintBanner.classList.remove('hidden');
      if (s.hint.step === 1) {
        const tech = TECH_LABELS[s.hint.technique] || s.hint.technique;
        hintText.textContent =
          s.hint.cell >= 0
            ? `${tech}. Bấm "Gợi ý" lần nữa để xem chi tiết.`
            : s.hint.reason;
        hintFillBtn.classList.add('hidden');
      } else {
        hintText.textContent = s.hint.reason;
        hintFillBtn.classList.toggle('hidden', s.hint.cell < 0 || !s.hint.value);
      }
    } else {
      hintBanner.classList.add('hidden');
    }

    const showRem = Boolean(s.settings?.showRemaining);
    for (const item of SETTING_ITEMS) {
      settingInputs[item.key].checked = Boolean(s.settings?.[item.key]);
    }
    limitInput.checked = (s.settings?.maxMistakes ?? 3) > 0;
    themeInput.checked = s.settings?.theme === 'light';

    for (let n = 1; n <= 9; n++) {
      const count = rem ? rem[n] : 0;
      const done = rem && count === 0;
      const btn = numBtns[n - 1];
      const remEl = remEls[n - 1];
      btn.disabled = !playing || done;
      btn.classList.toggle('quick', playing && !done && s.quickDigit === n);
      btn.setAttribute('aria-pressed', s.quickDigit === n ? 'true' : 'false');
      remEl.textContent = rem ? String(count) : '';
      remEl.classList.toggle('hidden', !showRem || !rem);
    }
  });
}
