// main.js — điểm vào của frontend: khởi tạo, ghép các component, chạy đồng hồ, lưu ván & thống kê.
import { state } from './state.js';
import {
  newGame,
  saveGame,
  loadGame,
  hasSavedGame,
  finishGame,
  getStats,
  getSettings,
} from './api.js';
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

function firstAvailableDigit(remaining) {
  if (!remaining) return 0;
  for (let d = 1; d <= 9; d++) {
    if (remaining[d] > 0) return d;
  }
  return 0;
}

function mountTopbar(root) {
  root.textContent = '';

  const left = document.createElement('div');
  left.className = 'topbar-group';

  const diffEl = document.createElement('span');
  diffEl.className = 'badge';

  const mistakeEl = document.createElement('span');
  mistakeEl.className = 'stat-pill';

  const scoreEl = document.createElement('span');
  scoreEl.className = 'stat-pill';

  left.append(diffEl, mistakeEl, scoreEl);

  const right = document.createElement('div');
  right.className = 'topbar-group';

  const statsBtn = document.createElement('button');
  statsBtn.type = 'button';
  statsBtn.className = 'topbar-btn';
  statsBtn.textContent = 'Thống kê';
  statsBtn.setAttribute('aria-label', 'Xem thống kê');
  statsBtn.addEventListener('click', () => state.set({ modal: 'stats' }));

  const timerEl = document.createElement('span');
  timerEl.className = 'stat-pill';

  right.append(statsBtn, timerEl);
  root.append(left, right);

  state.subscribe((s) => {
    const v = s.view;
    if (!v) return;
    diffEl.textContent = diffLabel(v.difficulty);
    mistakeEl.textContent =
      v.maxMistakes > 0 ? `Lỗi: ${v.mistakes}/${v.maxMistakes}` : `Lỗi: ${v.mistakes}`;
    scoreEl.textContent = `Điểm: ${v.score || 0}`;
    timerEl.textContent = formatTime(v.elapsedSec || 0);
  });
}

function mountOverlay(root) {
  let hasSaved = false;
  let finishInfo = null;
  let finishingForView = null;

  async function startNewGame(diff) {
    const view = await newGame(diff);
    hasSaved = false;
    finishInfo = null;
    finishingForView = null;
    const quick = state.settings?.lightningMode ? firstAvailableDigit(view.remaining) : 0;
    state.set({
      view: { ...view, elapsedSec: 0 },
      selected: -1,
      quickDigit: quick,
      mode: 'pen',
      modal: null,
    });
  }

  async function continueSavedGame() {
    try {
      const view = await loadGame();
      hasSaved = false;
      finishInfo = null;
      finishingForView = null;
      const quick = state.settings?.lightningMode ? firstAvailableDigit(view.remaining) : 0;
      state.set({
        view,
        selected: -1,
        quickDigit: quick,
        mode: 'pen',
        modal: null,
      });
    } catch {
      hasSaved = false;
      state.set({ modal: 'new-game' });
    }
  }

  function renderNewGameModal() {
    const modal = document.createElement('div');
    modal.className = 'modal';
    modal.setAttribute('role', 'dialog');
    modal.setAttribute('aria-modal', 'true');
    modal.setAttribute('aria-label', 'Chọn độ khó');

    const title = document.createElement('h2');
    title.textContent = hasSaved ? 'Chào mừng trở lại' : 'Chọn độ khó';

    const desc = document.createElement('p');
    desc.textContent = hasSaved
      ? 'Bạn có một ván đang chơi dở. Tiếp tục hay bắt đầu ván mới?'
      : 'Chọn một mức độ để bắt đầu ván Sudoku mới.';

    modal.append(title, desc);

    if (hasSaved) {
      const contBtn = document.createElement('button');
      contBtn.type = 'button';
      contBtn.className = 'tool-btn primary';
      contBtn.textContent = 'Tiếp tục ván dở';
      contBtn.addEventListener('click', continueSavedGame);
      modal.appendChild(contBtn);
    }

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

    modal.appendChild(list);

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

    const score = finishInfo?.score ?? v.score ?? 0;
    const desc = document.createElement('p');
    desc.textContent = `Độ khó: ${diffLabel(v.difficulty)} • Thời gian: ${formatTime(v.elapsedSec || 0)} • Điểm: ${score} • Lỗi: ${v.mistakes}`;

    modal.append(title, desc);

    if (finishInfo?.newBestScore || finishInfo?.newBestTime) {
      const rec = document.createElement('div');
      rec.className = 'record-badge';
      const parts = [];
      if (finishInfo.newBestScore) parts.push('Kỷ lục điểm mới!');
      if (finishInfo.newBestTime) parts.push('Kỷ lục thời gian mới!');
      rec.textContent = parts.join(' ');
      modal.appendChild(rec);
    }

    const actions = document.createElement('div');
    actions.className = 'modal-actions';
    const nextBtn = document.createElement('button');
    nextBtn.type = 'button';
    nextBtn.className = 'tool-btn primary';
    nextBtn.textContent = 'Chơi ván mới';
    nextBtn.addEventListener('click', () => state.set({ modal: 'new-game' }));
    actions.appendChild(nextBtn);

    modal.appendChild(actions);
    return modal;
  }

  function renderLostModal(v) {
    const modal = document.createElement('div');
    modal.className = 'modal';
    modal.setAttribute('role', 'dialog');
    modal.setAttribute('aria-modal', 'true');
    modal.setAttribute('aria-label', 'Thua cuộc');

    const title = document.createElement('h2');
    title.textContent = 'Hết lượt!';

    const desc = document.createElement('p');
    desc.textContent = `Bạn đã mắc ${v.mistakes}/${v.maxMistakes} lỗi ở mức ${diffLabel(v.difficulty)}. Điểm đạt được: ${v.score || 0}.`;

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

  async function renderStatsModal(container) {
    const stats = await getStats();
    const modal = document.createElement('div');
    modal.className = 'modal stats-modal';
    modal.setAttribute('role', 'dialog');
    modal.setAttribute('aria-modal', 'true');
    modal.setAttribute('aria-label', 'Thống kê');

    const title = document.createElement('h2');
    title.textContent = 'Thống kê';

    const table = document.createElement('table');
    table.className = 'stats-table';
    const thead = document.createElement('thead');
    const hr = document.createElement('tr');
    for (const col of ['Mức độ', 'Ván', 'Thắng', 'Tỉ lệ', 'Tốt nhất', 'Điểm cao']) {
      const th = document.createElement('th');
      th.textContent = col;
      hr.appendChild(th);
    }
    thead.appendChild(hr);
    table.appendChild(thead);

    const tbody = document.createElement('tbody');
    for (const d of DIFFICULTIES) {
      const ds = stats.byDiff?.[d.id] || {};
      const played = ds.played || 0;
      const won = ds.won || 0;
      const rate = played > 0 ? `${Math.round((won * 100) / played)}%` : '0%';
      const bestTime = ds.bestTime > 0 ? formatTime(ds.bestTime) : '--:--';
      const bestScore = ds.bestScore > 0 ? String(ds.bestScore) : '0';

      const tr = document.createElement('tr');
      for (const val of [d.label, String(played), String(won), rate, bestTime, bestScore]) {
        const td = document.createElement('td');
        td.textContent = val;
        tr.appendChild(td);
      }
      tbody.appendChild(tr);
    }
    table.appendChild(tbody);

    const actions = document.createElement('div');
    actions.className = 'modal-actions';
    const closeBtn = document.createElement('button');
    closeBtn.type = 'button';
    closeBtn.className = 'tool-btn primary';
    closeBtn.textContent = 'Đóng';
    closeBtn.addEventListener('click', () => state.set({ modal: state.view ? null : 'new-game' }));
    actions.appendChild(closeBtn);

    modal.append(title, table, actions);
    container.textContent = '';
    container.appendChild(modal);
  }

  let lastModalKey = '';

  state.subscribe((s) => {
    const v = s.view;
    if (v && (v.status === 'won' || v.status === 'lost') && finishingForView !== v.status) {
      finishingForView = v.status;
      finishGame(v.elapsedSec || 0)
        .then((res) => {
          finishInfo = res;
          lastModalKey = '';
          state.set({ view: { ...s.view, score: res.score ?? s.view.score } });
        })
        .catch(() => {});
    }

    const mode =
      s.modal ?? (v?.status === 'won' ? 'won' : v?.status === 'lost' ? 'lost' : null);
    const key = mode
      ? `${mode}:${Boolean(v)}:${hasSaved}:${Boolean(finishInfo)}:${finishInfo?.score ?? 0}`
      : '';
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
    } else if (mode === 'won' && v) {
      root.appendChild(renderWonModal(v));
    } else if (mode === 'lost' && v) {
      root.appendChild(renderLostModal(v));
    } else if (mode === 'stats') {
      renderStatsModal(root);
    }
  });

  return {
    setHasSaved(val) {
      hasSaved = val;
      lastModalKey = '';
    },
  };
}

async function start() {
  mountTopbar(document.getElementById('topbar'));
  mountBoard(document.getElementById('board'));
  mountNumpad(document.getElementById('numpad'), document.getElementById('toolbar'));
  const overlay = mountOverlay(document.getElementById('overlay'));

  try {
    const loadedSettings = await getSettings();
    document.documentElement.dataset.theme = loadedSettings.theme || 'dark';
    state.set({ settings: { ...state.settings, ...loadedSettings } });
  } catch {
    document.documentElement.dataset.theme = state.settings.theme;
  }

  try {
    overlay.setHasSaved(await hasSavedGame());
  } catch {
    overlay.setHasSaved(false);
  }

  // Hiện màn chọn độ khó / tiếp tục ván dở khi mở app.
  state.set({ modal: 'new-game' });

  // Đồng hồ chạy ở frontend (mỗi giây +1) và tự lưu mỗi 30 giây.
  let tick = 0;
  setInterval(() => {
    if (state.view?.status === 'playing' && !state.modal) {
      const nextSec = (state.view.elapsedSec || 0) + 1;
      state.set({ view: { ...state.view, elapsedSec: nextSec } });
      tick++;
      if (tick % 30 === 0) {
        saveGame(nextSec).catch(() => {});
      }
    }
  }, 1000);

  // Tự lưu khi ẩn cửa sổ.
  document.addEventListener('visibilitychange', () => {
    if (document.hidden && state.view?.status === 'playing') {
      saveGame(state.view.elapsedSec || 0).catch(() => {});
    }
  });
}

start();
