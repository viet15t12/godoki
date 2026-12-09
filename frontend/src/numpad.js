// numpad.js — bàn phím số 1-9, thanh công cụ 3 nhóm dùng biểu tượng SVG, bút chì & bút chì nhanh, phím tắt.
import { state } from './state.js';
import {
  placeNumber,
  toggleNote,
  autoNotes,
  erase,
  undo,
  redo,
  hint,
  applyHint,
  autoComplete,
  saveSettings,
} from './api.js';
import { createIcon } from './icons.js';
import {
  playSelect,
  playNote,
  playAutoNotes,
  playErase,
  playUndo
  playRedo,
  playToggle,
  playHint,
} from './sound.js';

const TECH_LABELS = {
  naked_single: 'Ô chỉ còn 1 ứng viên (Naked Single)',
  hidden_single: 'Số duy nhất trong vùng (Hidden Single)',
  pointing_pair: 'Ứng viên chỉ hướng (Pointing)',
  locked_claiming: 'Khóa ứng viên khối-hàng/cột (Claiming)',
  naked_pair: 'Cặp ứng viên (Naked Pair)',
  hidden_pair: 'Cặp ẩn (Hidden Pair)',
  naked_triple: 'Bộ ba trần (Naked Triple)',
  hidden_triple: 'Bộ ba ẩn (Hidden Triple)',
  x_wing: 'Kỹ thuật X-Wing',
  naked_quad: 'Bộ bốn trần (Naked Quad)',
  hidden_quad: 'Bộ bốn ẩn (Hidden Quad)',
  swordfish: 'Kỹ thuật Swordfish',
  xy_wing: 'Kỹ thuật XY-Wing',
  xyz_wing: 'Kỹ thuật XYZ-Wing',
  unique_rectangle: 'Hình chữ nhật duy nhất (Unique Rectangle)',
  jellyfish: 'Kỹ thuật Jellyfish',
  x_chain: 'Chuỗi tô màu (X-Chain)',
  aic: 'Chuỗi suy luận xen kẽ (AIC)',
  forcing_chain: 'Chuỗi ép buộc (Forcing Chain / Nishio)',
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

function stepAvailableDigit(remaining, current, dir) {
  const stepDir = dir >= 0 ? 1 : -1;
  if (!current || current < 1 || current > 9) {
    for (let i = 0; i < 9; i++) {
      const d = stepDir > 0 ? i + 1 : 9 - i;
      if (!remaining || remaining[d] > 0) return d;
    }
    return 0;
  }
  for (let step = 1; step <= 9; step++) {
    const candidate = ((((current - 1 + stepDir * step) % 9) + 9) % 9) + 1;
    if (!remaining || remaining[candidate] > 0) return candidate;
  }
  return 0;
}

function makeToolButton({ icon, label, tooltip, ariaLabel, className = 'tool-btn', onClick }) {
  const btn = document.createElement('button');
  btn.type = 'button';
  btn.className = className;
  btn.title = tooltip || label;
  btn.setAttribute('aria-label', ariaLabel || tooltip || label);

  btn.appendChild(createIcon(icon, 'icon'));
  const span = document.createElement('span');
  span.className = 'tool-label';
  span.textContent = label;
  btn.appendChild(span);

  if (onClick) btn.addEventListener('click', onClick);
  return btn;
}

function makeToolGroup(title, colsClass, buttons) {
  const group = document.createElement('div');
  group.className = 'tool-group';

  const heading = document.createElement('div');
  heading.className = 'tool-group-title';
  heading.textContent = title;

  const grid = document.createElement('div');
  grid.className = `tool-group-grid ${colsClass}`;
  grid.append(...buttons);

  group.append(heading, grid);
  return group;
}

export function mountNumpad(numpadRoot, toolbarRoot) {
  numpadRoot.textContent = '';
  toolbarRoot.textContent = '';

  // Nhóm 1: Chỉnh sửa (Bút chì, Bút chì nhanh, Xoá, Hoàn tác, Làm lại)
  const noteBtn = makeToolButton({
    icon: 'pencil',
    label: 'Bút chì',
    tooltip: 'Bút chì (P / Chuột phải)',
    ariaLabel: 'Bật hoặc tắt chế độ bút chì (P hoặc chuột phải)',
    className: 'tool-btn stacked',
    onClick: toggleMode,
  });

  const autoNotesBtn = makeToolButton({
    icon: 'pencil-sparkle',
    label: 'Nháp nhanh',
    tooltip: 'Bút chì nhanh — Tự điền ghi chú nháp cho mọi ô trống',
    ariaLabel: 'Tự động điền ghi chú nháp cho tất cả các ô trống',
    className: 'tool-btn stacked',
    onClick: handleAutoNotesTrigger,
  });

  const eraseBtn = makeToolButton({
    icon: 'eraser',
    label: 'Xoá',
    tooltip: 'Xoá ô đang chọn (Backspace)',
    ariaLabel: 'Xoá ô đang chọn',
    className: 'tool-btn stacked',
    onClick: handleErase,
  });

  const undoBtn = makeToolButton({
    icon: 'undo',
    label: 'Hoàn tác',
    tooltip: 'Hoàn tác (Ctrl+Z)',
    ariaLabel: 'Hoàn tác thao tác vừa rồi',
    className: 'tool-btn stacked',
    onClick: handleUndo,
  });

  const redoBtn = makeToolButton({
    icon: 'redo',
    label: 'Làm lại',
    tooltip: 'Làm lại (Ctrl+Y)',
    ariaLabel: 'Làm lại thao tác',
    className: 'tool-btn stacked',
    onClick: handleRedo,
  });

  // Nhóm 2: Hỗ trợ (Tia chớp, Gợi ý, Hoàn thành)
  const lightningBtn = makeToolButton({
    icon: 'bolt',
    label: 'Tia chớp',
    tooltip: 'Chế độ Tia chớp — Chọn số trước, lăn chuột để đổi số (L)',
    ariaLabel: 'Bật hoặc tắt chế độ Tia chớp (L)',
    className: 'tool-btn stacked',
    onClick: toggleLightningMode,
  });

  const hintBtn = makeToolButton({
    icon: 'lightbulb',
    label: 'Gợi ý',
    tooltip: 'Gợi ý bước tiếp theo (H)',
    ariaLabel: 'Gợi ý bước tiếp theo',
    className: 'tool-btn stacked',
    onClick: handleHint,
  });

  const autoBtn = makeToolButton({
    icon: 'check',
    label: 'Hoàn thành',
    tooltip: 'Tự hoàn thành các ô còn lại',
    ariaLabel: 'Tự hoàn thành các ô còn lại',
    className: 'tool-btn stacked',
    onClick: handleAutoComplete,
  });

  // Nhóm 3: Ván chơi (Ván mới, Cài đặt)
  const newGameBtn = makeToolButton({
    icon: 'plus',
    label: 'Ván mới',
    tooltip: 'Bắt đầu ván mới',
    ariaLabel: 'Chọn ván mới',
    className: 'tool-btn primary',
    onClick: () => state.set({ modal: 'new-game' }),
  });

  const settingsBtn = makeToolButton({
    icon: 'settings',
    label: 'Cài đặt',
    tooltip: 'Cài đặt và giao diện',
    ariaLabel: 'Mở bảng cài đặt và chọn giao diện',
    onClick: () => state.set({ modal: 'settings' }),
  });

  toolbarRoot.append(
    makeToolGroup('Chỉnh sửa', 'cols-5', [noteBtn, autoNotesBtn, eraseBtn, undoBtn, redoBtn]),
    makeToolGroup('Hỗ trợ', 'cols-3', [lightningBtn, hintBtn, autoBtn]),
    makeToolGroup('Ván chơi', 'cols-2', [newGameBtn, settingsBtn])
  );

  // Banner gợi ý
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

  // Bàn phím số 1-9 dạng lưới 3x3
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
      if (state.settings?.lightningMode) {
        if (state.quickDigit !== n) playSelect();
        state.set({ quickDigit: n });
        return;
      }
      if (state.quickDigit === n) {
        playToggle(false);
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
    const nextMode = state.mode === 'pen' ? 'note' : 'pen';
    playToggle(nextMode === 'note');
    state.set({ mode: nextMode });
  }

  function toggleSound() {
    const enabled = state.settings?.soundEnabled === false;
    const nextSettings = { ...state.settings, soundEnabled: enabled };
    state.set({ settings: nextSettings });
    saveSettings(nextSettings).catch(() => { });
    if (enabled) playToggle(true);
  }

  function firstAvailableDigit(remaining) {
    if (!remaining) return 0;
    for (let d = 1; d <= 9; d++) {
      if (remaining[d] > 0) return d;
    }
    return 0;
  }

  function toggleLightningMode() {
    const enabled = !Boolean(state.settings?.lightningMode);
    const nextSettings = { ...state.settings, lightningMode: enabled };
    let nextQuick = 0;
    if (enabled) {
      const rem = state.view?.remaining;
      const selVal =
        state.selected >= 0 ? state.view?.cells?.[state.selected]?.value || 0 : 0;
      if (selVal >= 1 && selVal <= 9 && rem && rem[selVal] > 0) {
        nextQuick = selVal;
      } else {
        nextQuick = firstAvailableDigit(rem);
      }
    }
    playToggle(enabled);
    state.set({ settings: nextSettings, quickDigit: nextQuick });
    saveSettings(nextSettings).catch(() => { });
  }

  async function handleAutoNotesTrigger() {
    if (state.view?.status !== 'playing') return;
    const hasExistingNotes = state.view.cells?.some((c) => c.value === 0 && c.notes > 0);
    if (hasExistingNotes) {
      state.set({ modal: 'auto-notes-confirm' });
      return;
    }
    try {
      const elapsed = state.view.elapsedSec || 0;
      const view = await autoNotes(true);
      playAutoNotes();
      state.set({ view: { ...view, elapsedSec: elapsed }, hint: null });
    } catch {
      // Bỏ qua lỗi.
    }
  }

  async function handleDigit(n, asNote) {
    if (state.selected < 0 || state.view?.status !== 'playing') return;
    try {
      const elapsed = state.view.elapsedSec || 0;
      const view = asNote
        ? await toggleNote(state.selected, n)
        : await placeNumber(state.selected, n);
      if (asNote) {
        playNote();
      }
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
      playErase();
      state.set({ view: { ...view, elapsedSec: elapsed } });
    } catch {
      // Bỏ qua lỗi khi xoá ô đề cho sẵn.
    }
  }

  async function handleUndo() {
    if (state.view?.status !== 'playing' || !state.view?.canUndo) return;
    const elapsed = state.view.elapsedSec || 0;
    const view = await undo();
    playUndo();
    state.set({ view: { ...view, elapsedSec: elapsed } });
  }

  async function handleRedo() {
    if (state.view?.status !== 'playing' || !state.view?.canRedo) return;
    const elapsed = state.view.elapsedSec || 0;
    const view = await redo();
    playRedo();
    state.set({ view: { ...view, elapsedSec: elapsed }, hint: null });
  }

  async function handleHint() {
    if (state.view?.status !== 'playing') return;
    if (state.hint?.step === 1 && state.hint.cell >= 0) {
      playHint();
      state.set({
        selected: state.hint.cell,
        hint: { ...state.hint, step: 2 },
      });
      return;
    }
    try {
      const h = await hint();
      playHint();
      state.set({ hint: { ...h, step: 1 } });
    } catch {
      // Bỏ qua nếu không gọi được gợi ý.
    }
  }

  async function handleApplyHint() {
    if (
      state.view?.status !== 'playing' ||
      !state.hint ||
      state.hint.cell < 0 ||
      !state.hint.value
    ) {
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
    const nextIdx = r * 9 + c;
    if (nextIdx !== state.selected) {
      playSelect();
      state.set({ selected: nextIdx });
    }
  }

  document.addEventListener('keydown', (e) => {
    if (e.key === 'Escape') {
      if (state.modal) {
        if (state.view || state.screen === 'dashboard') state.set({ modal: null });
        return;
      }
      if (state.screen !== 'game') return;
      if (state.settings?.lightningMode) {
        toggleLightningMode();
      } else if (state.quickDigit > 0) {
        state.set({ quickDigit: 0 });
      }
      return;
    }
    if (state.screen !== 'game' || state.modal) return;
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
      const n = Number(e.key);
      if (state.settings?.lightningMode) {
        if ((state.view?.remaining?.[n] ?? 1) > 0) {
          if (state.quickDigit !== n) playSelect();
          state.set({ quickDigit: n });
        }
        return;
      }
      handleDigit(n, state.mode === 'note');
      return;
    }

    if ((e.key === 'h' || e.key === 'H') && !mod && !e.altKey) {
      e.preventDefault();
      handleHint();
      return;
    }

    if ((e.key === 'l' || e.key === 'L') && !mod && !e.altKey) {
      e.preventDefault();
      toggleLightningMode();
      return;
    }

    if ((e.key === 'm' || e.key === 'M') && !mod && !e.altKey) {
      e.preventDefault();
      toggleSound();
      return;
    }

    if (
      (e.key === 'p' || e.key === 'P' || e.key === 'n' || e.key === 'N' || e.key === ' ') &&
      !mod &&
      !e.altKey
    ) {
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

  // Chuột phải trong ván chơi: bật/tắt chế độ bút chì.
  document.addEventListener('contextmenu', (e) => {
    if (state.screen !== 'game' || state.modal || state.view?.status !== 'playing') return;
    if (e.target instanceof HTMLInputElement || e.target instanceof HTMLTextAreaElement) return;
    e.preventDefault();
    toggleMode();
  });

  // Lăn chuột trong chế độ Tia chớp: đổi số theo thứ tự trong các số còn chọn được.
  let wheelAccum = 0;
  let lastWheelTs = 0;
  document.addEventListener(
    'wheel',
    (e) => {
      if (
        state.screen !== 'game' ||
        state.modal ||
        state.view?.status !== 'playing' ||
        !state.settings?.lightningMode
      ) {
        return;
      }
      if (e.target instanceof HTMLInputElement || e.target instanceof HTMLTextAreaElement) return;
      if (e.deltaY === 0) return;

      e.preventDefault();

      const now = performance.now();
      if (now - lastWheelTs > 250) {
        wheelAccum = 0;
      }
      lastWheelTs = now;

      let dir = 0;
      if (e.deltaMode !== 0 || Math.abs(e.deltaY) >= 40) {
        dir = e.deltaY > 0 ? 1 : -1;
        wheelAccum = 0;
      } else {
        wheelAccum += e.deltaY;
        if (Math.abs(wheelAccum) >= 40) {
          dir = wheelAccum > 0 ? 1 : -1;
          wheelAccum = 0;
        }
      }
      if (dir === 0) return;

      const next = stepAvailableDigit(state.view?.remaining, state.quickDigit, dir);
      if (next > 0 && next !== state.quickDigit) {
        playSelect();
        state.set({ quickDigit: next });
      }
    },
    { passive: false }
  );

  state.subscribe((s) => {
    const playing = s.view?.status === 'playing';
    const rem = s.view?.remaining;
    const noteActive = s.mode === 'note';
    const lightningActive = Boolean(s.settings?.lightningMode);
    const selCell = s.selected >= 0 ? s.view?.cells?.[s.selected] : null;
    const selLocked = Boolean(selCell && (selCell.given || (selCell.value > 0 && !selCell.wrong)));

    noteBtn.classList.toggle('active', noteActive);
    noteBtn.setAttribute('aria-pressed', noteActive ? 'true' : 'false');
    noteBtn.title = noteActive ? 'Bút chì: ĐANG BẬT (P / Chuột phải)' : 'Bút chì (P / Chuột phải)';

    lightningBtn.classList.toggle('active', lightningActive);
    lightningBtn.setAttribute('aria-pressed', lightningActive ? 'true' : 'false');
    lightningBtn.title = lightningActive
      ? 'Chế độ Tia chớp: ĐANG BẬT — Lăn chuột để đổi số (L)'
      : 'Chế độ Tia chớp — Chọn số trước, lăn chuột để đổi số (L)';

    autoNotesBtn.disabled = !playing;
    eraseBtn.disabled = !playing || s.selected < 0 || selLocked;
    undoBtn.disabled = !playing || !s.view?.canUndo;
    redoBtn.disabled = !playing || !s.view?.canRedo;
    hintBtn.disabled = !playing;
    autoBtn.disabled = !playing || !s.view?.canAutoComplete;
    settingsBtn.classList.toggle('active', s.modal === 'settings');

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
