// main.js — điểm vào của frontend: khởi tạo, ghép các component, chạy đồng hồ.
import { state } from './state.js';
import { newGame, saveGame } from './api.js';
import { mountBoard } from './board.js';
import { mountNumpad } from './numpad.js';

const DIFFICULTIES = [
  { id: 'easy', label: 'Dễ' },
  { id: 'medium', label: 'Vừa' },
  { id: 'hard', label: 'Khó' },
  { id: 'expert', label: 'Cực khó' },
];

function diffLabel(id) {
  return DIFFICULTIES.find((d) => d.id === id)?.label ?? id;
}

function formatTime(sec) {
  const m = String(Math.floor(sec / 60)).padStart(2, '0');
  const s = String(sec % 60).padStart(2, '0');
  return `${m}:${s}`;
}

function mountTopbar(root) {
  root.textContent = '';

  const left = document.createElement('div');
  left.className = 'topbar-group';

  const diffEl = document.createElement('span');
  diffEl.className = 'badge';

  const mistakeEl = document.createElement('span');
  mistakeEl.className = 'stat-pill';

  left.append(diffEl, mistakeEl);

  const timerEl = document.createElement('span');
  timerEl.className = 'stat-pill';

  root.append(left, timerEl);

  state.subscribe((s) => {
    const v = s.view;
    if (!v) return;
    diffEl.textContent = diffLabel(v.difficulty);
    mistakeEl.textContent = `Lỗi: ${v.mistakes}/${v.maxMistakes}`;
    timerEl.textContent = formatTime(v.elapsedSec || 0);
  });
}

function mountOverlay(root) {
  async function startNewGame(diff) {
    const view = await newGame(diff);
    state.set({
      view: { ...view, elapsedSec: 0 },
      selected: -1,
      quickDigit: 0,
      mode: 'pen',
      modal: null,
    });
  }

  function renderNewGameModal() {
    const modal = document.createElement('div');
    modal.className = 'modal';
    modal.setAttribute('role', 'dialog');
    modal.setAttribute('aria-modal', 'true');
    modal.setAttribute('aria-label', 'Chọn độ khó');

    const title = document.createElement('h2');
    title.textContent = 'Chọn độ khó';

    const desc = document.createElement('p');
    desc.textContent = 'Chọn một mức độ để bắt đầu ván Sudoku mới.';

    const list = document.createElement('div');
    list.className = 'diff-list';
    for (const d of DIFFICULTIES) {
      const btn = document.createElement('button');
      btn.type = 'button';
      btn.className = 'diff-btn';
      btn.textContent = d.label;
      btn.addEventListener('click', () => startNewGame(d.id));
      list.appendChild(btn);
    }

    modal.append(title, desc, list);

    if (state.view) {
      const actions = document.createElement('div');
      actions.className = 'modal-actions';
      const cancelBtn = document.createElement('button');
      cancelBtn.type = 'button';
      cancelBtn.className = 'tool-btn';
      cancelBtn.textContent = 'Đóng';
      cancelBtn.addEventListener('click', () => state.set({ modal: null }));
      actions.appendChild(cancelBtn);
      modal.appendChild(actions);
    }

    return modal;
  }

  function renderWonModal(v) {
    const modal = document.createElement('div');
    modal.className = 'modal';
    modal.setAttribute('role', 'dialog');
    modal.setAttribute('aria-modal', 'true');
    modal.setAttribute('aria-label', 'Hoàn thành ván chơi');

    const title = document.createElement('h2');
    title.textContent = 'Chúc mừng, bạn đã thắng!';

    const desc = document.createElement('p');
    desc.textContent = `Độ khó: ${diffLabel(v.difficulty)} • Thời gian: ${formatTime(v.elapsedSec || 0)} • Lỗi: ${v.mistakes}`;

    const actions = document.createElement('div');
    actions.className = 'modal-actions';
    const nextBtn = document.createElement('button');
    nextBtn.type = 'button';
    nextBtn.className = 'tool-btn primary';
    nextBtn.textContent = 'Chơi ván mới';
    nextBtn.addEventListener('click', () => state.set({ modal: 'new-game' }));
    actions.appendChild(nextBtn);

    modal.append(title, desc, actions);
    return modal;
  }

  let lastModalKey = '';

  state.subscribe((s) => {
    const mode = s.modal ?? (s.view?.status === 'won' ? 'won' : null);
    const key = mode ? `${mode}:${Boolean(s.view)}` : '';
    if (key === lastModalKey) return;
    lastModalKey = key;

    root.textContent = '';
    if (!mode) {
      root.classList.add('hidden');
      return;
    }
    root.classList.remove('hidden');
    if (mode === 'new-game') {
      root.appendChild(renderNewGameModal());
    } else if (mode === 'won' && s.view) {
      root.appendChild(renderWonModal(s.view));
    }
  });
}

function start() {
  mountTopbar(document.getElementById('topbar'));
  mountBoard(document.getElementById('board'));
  mountNumpad(document.getElementById('numpad'), document.getElementById('toolbar'));
  mountOverlay(document.getElementById('overlay'));

  // Hiện màn chọn độ khó trước khi vào ván.
  state.set({ modal: 'new-game' });

  // Đồng hồ chạy ở frontend (mỗi giây +1); gửi elapsedSec cho Go khi lưu ván.
  setInterval(() => {
    if (state.view?.status === 'playing' && !state.modal) {
      state.set({ view: { ...state.view, elapsedSec: (state.view.elapsedSec || 0) + 1 } });
    }
  }, 1000);

  // Tự lưu khi đóng/ẩn cửa sổ (giai đoạn 6).
  document.addEventListener('visibilitychange', () => {
    if (document.hidden && state.view) saveGame(state.view.elapsedSec).catch(() => {});
  });
}

start();
