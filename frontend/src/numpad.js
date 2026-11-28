// numpad.js — bàn phím số 1-9, thanh công cụ và phím tắt cơ bản.
import { state } from './state.js';
import { placeNumber, erase } from './api.js';

export function mountNumpad(numpadRoot, toolbarRoot) {
  numpadRoot.textContent = '';
  toolbarRoot.textContent = '';

  const eraseBtn = document.createElement('button');
  eraseBtn.type = 'button';
  eraseBtn.className = 'tool-btn';
  eraseBtn.textContent = 'Xoá';
  eraseBtn.setAttribute('aria-label', 'Xoá ô đang chọn');
  eraseBtn.addEventListener('click', handleErase);

  const newGameBtn = document.createElement('button');
  newGameBtn.type = 'button';
  newGameBtn.className = 'tool-btn primary';
  newGameBtn.textContent = 'Ván mới';
  newGameBtn.setAttribute('aria-label', 'Chọn ván mới');
  newGameBtn.addEventListener('click', () => {
    state.set({ modal: 'new-game' });
  });

  toolbarRoot.append(eraseBtn, newGameBtn);

  const numBtns = [];
  for (let n = 1; n <= 9; n++) {
    const btn = document.createElement('button');
    btn.type = 'button';
    btn.className = 'num-btn';
    btn.textContent = String(n);
    btn.setAttribute('aria-label', `Điền số ${n}`);
    btn.addEventListener('click', () => handlePlace(n));
    numpadRoot.appendChild(btn);
    numBtns.push(btn);
  }

  async function handlePlace(n) {
    if (state.selected < 0 || state.view?.status !== 'playing') return;
    try {
      const elapsed = state.view.elapsedSec || 0;
      const view = await placeNumber(state.selected, n);
      state.set({ view: { ...view, elapsedSec: elapsed } });
    } catch {
      // Bỏ qua lỗi thao tác không hợp lệ (vd: ô đề cho sẵn).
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

  function moveSelection(dr, dc) {
    const cur = state.selected < 0 ? 0 : state.selected;
    const r = Math.max(0, Math.min(8, Math.floor(cur / 9) + dr));
    const c = Math.max(0, Math.min(8, (cur % 9) + dc));
    state.set({ selected: r * 9 + c });
  }

  document.addEventListener('keydown', (e) => {
    if (e.key === 'Escape' && state.modal) {
      if (state.view) state.set({ modal: null });
      return;
    }
    if (state.modal) return;
    if (e.target instanceof HTMLInputElement || e.target instanceof HTMLTextAreaElement) return;

    if (e.key >= '1' && e.key <= '9' && !e.ctrlKey && !e.metaKey && !e.altKey) {
      e.preventDefault();
      handlePlace(Number(e.key));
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
    eraseBtn.disabled = !playing || s.selected < 0;
    for (let n = 1; n <= 9; n++) {
      const done = rem && rem[n] === 0;
      numBtns[n - 1].disabled = !playing || done;
    }
  });
}
