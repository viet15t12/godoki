// main.js — điểm vào của frontend: khởi tạo, ghép các component, chạy đồng hồ, lưu ván, thống kê & cài đặt theme.
import { state, THEMES } from './state.js';
import {
  newGame,
  newGameFromCode,
  saveShareImage,
  autoNotes,
  saveGame,
  loadGame,
  hasSavedGame,
  finishGame,
  getStats,
  getDashboard,
  getAchievements,
  resetStats,
  getSettings,
  saveSettings,
} from './api.js';
import { mountBoard } from './board.js';
import { mountNumpad } from './numpad.js';
import { mountDashboard, renderBrainPowerModal } from './dashboard.js';
import { renderAchievementsModal, showAchievementToasts } from './achievements.js';
import { createIcon, createThemePreviewSvg } from './icons.js';
import { syncThemeEffects } from './effects.js';
import { playToggle, playAutoNotes, playAchievement } from './sound.js';
import { renderShareCardDataURL } from './shareCard.js';
import { LEVELS, getLevelLabel } from './levels.js';

const DIFFICULTIES = LEVELS;

function diffLabel(id) {
  return getLevelLabel(id);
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

function mountTopbar(root, { onGoHome }) {
  root.textContent = '';

  const left = document.createElement('div');
  left.className = 'topbar-group';

  const homeBtn = document.createElement('button');
  homeBtn.type = 'button';
  homeBtn.className = 'topbar-btn';
  homeBtn.title = 'Về bảng điều khiển chính';
  homeBtn.setAttribute('aria-label', 'Về bảng điều khiển chính');
  homeBtn.appendChild(createIcon('home', 'icon icon-sm'));
  const homeLabel = document.createElement('span');
  homeLabel.className = 'topbar-btn-label';
  homeLabel.textContent = 'Trang chủ';
  homeBtn.appendChild(homeLabel);
  homeBtn.addEventListener('click', onGoHome);

  const diffEl = document.createElement('span');
  diffEl.className = 'badge';

  const winterBadge = document.createElement('span');
  winterBadge.className = 'winter-badge hidden';
  winterBadge.title = 'Winter Noel';
  winterBadge.setAttribute('aria-hidden', 'true');
  const winterFlakeIcon = createIcon('snowflake', 'icon icon-sm');
  const winterTreeIcon = createIcon('christmas-tree', 'icon icon-sm hidden');
  winterBadge.append(winterFlakeIcon, winterTreeIcon);

  const streakPill = document.createElement('button');
  streakPill.type = 'button';
  streakPill.className = 'stat-pill topbar-streak';
  streakPill.title = 'Chuỗi ngày chơi — nhấn để xem Báo cáo Năng lực trí não';
  streakPill.appendChild(createIcon('flame', 'icon icon-sm'));
  const streakText = document.createElement('span');
  streakText.textContent = '0';
  streakPill.appendChild(streakText);
  streakPill.addEventListener('click', () =>
    state.set({ modal: 'brain-power', modalData: { tab: 'current' } })
  );

  const mistakeEl = document.createElement('span');
  mistakeEl.className = 'stat-pill';
  mistakeEl.appendChild(createIcon('mistake', 'icon icon-sm'));
  const mistakeText = document.createElement('span');
  mistakeEl.appendChild(mistakeText);

  const scoreEl = document.createElement('span');
  scoreEl.className = 'stat-pill';
  scoreEl.appendChild(createIcon('star', 'icon icon-sm'));
  const scoreText = document.createElement('span');
  scoreEl.appendChild(scoreText);

  left.append(homeBtn, diffEl, winterBadge, streakPill, mistakeEl, scoreEl);

  const right = document.createElement('div');
  right.className = 'topbar-group';

  const soundBtn = document.createElement('button');
  soundBtn.type = 'button';
  soundBtn.className = 'topbar-btn topbar-sound-btn';
  const soundIconOn = createIcon('volume-on', 'icon icon-sm');
  const soundIconOff = createIcon('volume-off', 'icon icon-sm hidden');
  soundBtn.append(soundIconOn, soundIconOff);
  soundBtn.addEventListener('click', () => {
    const enabled = state.settings?.soundEnabled === false;
    const next = { ...state.settings, soundEnabled: enabled };
    state.set({ settings: next });
    saveSettings(next).catch(() => {});
    if (enabled) playToggle(true);
  });

  const statsBtn = document.createElement('button');
  statsBtn.type = 'button';
  statsBtn.className = 'topbar-btn';
  statsBtn.title = 'Xem thống kê';
  statsBtn.setAttribute('aria-label', 'Xem thống kê');
  statsBtn.appendChild(createIcon('chart', 'icon icon-sm'));
  const statsLabel = document.createElement('span');
  statsLabel.className = 'topbar-btn-label';
  statsLabel.textContent = 'Thống kê';
  statsBtn.appendChild(statsLabel);
  statsBtn.addEventListener('click', () => state.set({ modal: 'stats' }));

  const timerEl = document.createElement('span');
  timerEl.className = 'stat-pill';
  timerEl.appendChild(createIcon('clock', 'icon icon-sm'));
  const timerText = document.createElement('span');
  timerEl.appendChild(timerText);

  right.append(soundBtn, statsBtn, timerEl);
  root.append(left, right);

  state.subscribe((s) => {
    const soundOn = s.settings?.soundEnabled !== false;
    soundIconOn.classList.toggle('hidden', !soundOn);
    soundIconOff.classList.toggle('hidden', soundOn);
    soundBtn.classList.toggle('is-muted', !soundOn);
    soundBtn.setAttribute('aria-pressed', soundOn ? 'true' : 'false');
    soundBtn.title = soundOn ? 'Âm thanh: Đang bật (M)' : 'Âm thanh: Đã tắt (M)';
    soundBtn.setAttribute('aria-label', soundOn ? 'Tắt âm thanh (M)' : 'Bật âm thanh (M)');

    const curTheme = s.settings?.theme;
    const isWinter = curTheme === 'winter' || curTheme === 'winter-v2';
    winterBadge.classList.toggle('hidden', !isWinter);
    winterFlakeIcon.classList.toggle('hidden', curTheme !== 'winter');
    winterTreeIcon.classList.toggle('hidden', curTheme !== 'winter-v2');
    winterBadge.title = curTheme === 'winter-v2' ? 'Winter Noel v2' : 'Winter Noel';
    const curStreak = s.dashboard?.streak?.currentStreak ?? 0;
    streakText.textContent = String(curStreak);
    streakPill.classList.toggle('is-lit', curStreak > 0);
    const v = s.view;
    if (!v) return;
    diffEl.textContent = diffLabel(v.difficulty);
    diffEl.dataset.level = v.difficulty || 'easy';
    const boardWrap = document.getElementById('board-wrap');
    if (boardWrap) boardWrap.dataset.level = v.difficulty || 'easy';
    mistakeText.textContent =
      v.maxMistakes > 0 ? `${v.mistakes}/${v.maxMistakes}` : String(v.mistakes);
    mistakeEl.classList.toggle('is-error', v.mistakes > 0);
    mistakeEl.title =
      v.maxMistakes > 0 ? `Lỗi: ${v.mistakes}/${v.maxMistakes}` : `Lỗi: ${v.mistakes}`;
    scoreText.textContent = String(v.score || 0);
    scoreEl.title = `Điểm: ${v.score || 0}`;
    timerText.textContent = formatTime(v.elapsedSec || 0);
    timerEl.title = `Thời gian: ${formatTime(v.elapsedSec || 0)}`;
  });
}

function mountOverlay(root, { onRefreshDashboard, onGoHome }) {
  let hasSaved = false;
  let finishInfo = null;
  let finishingForView = null;

  root.addEventListener('click', (e) => {
    if (e.target !== root) return;
    if (
      state.modal === 'settings' ||
      state.modal === 'stats' ||
      state.modal === 'achievements' ||
      state.modal === 'brain-power' ||
      state.modal === 'auto-notes-confirm' ||
      (state.modal === 'new-game' && (state.view || state.screen === 'dashboard'))
    ) {
      state.set({ modal: null });
    }
  });

  async function startNewGame(diff) {
    const view = await newGame(diff);
    hasSaved = false;
    finishInfo = null;
    finishingForView = null;
    const quick = state.settings?.lightningMode ? firstAvailableDigit(view.remaining) : 0;
    state.set({
      screen: 'game',
      view: { ...view, elapsedSec: 0 },
      selected: -1,
      quickDigit: quick,
      mode: 'pen',
      hint: null,
      modal: null,
    });
  }

  async function startNewGameFromCode(code) {
    const view = await newGameFromCode(code);
    hasSaved = false;
    finishInfo = null;
    finishingForView = null;
    const quick = state.settings?.lightningMode ? firstAvailableDigit(view.remaining) : 0;
    state.set({
      screen: 'game',
      view: { ...view, elapsedSec: 0 },
      selected: -1,
      quickDigit: quick,
      mode: 'pen',
      hint: null,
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
        screen: 'game',
        view,
        selected: -1,
        quickDigit: quick,
        mode: 'pen',
        hint: null,
        modal: null,
      });
    } catch {
      hasSaved = false;
      state.set({ modal: 'new-game' });
    }
  }

  async function runAutoNotes(overwrite) {
    if (state.view?.status !== 'playing') return;
    try {
      const elapsed = state.view.elapsedSec || 0;
      const view = await autoNotes(overwrite);
      playAutoNotes();
      state.set({
        view: { ...view, elapsedSec: elapsed },
        hint: null,
        modal: null,
      });
    } catch {
      state.set({ modal: null });
    }
  }

  function renderNewGameModal() {
    const modal = document.createElement('div');
    modal.className = 'modal';
    modal.setAttribute('role', 'dialog');
    modal.setAttribute('aria-modal', 'true');
    modal.setAttribute('aria-label', 'Chọn độ khó');

    const title = document.createElement('h2');
    title.appendChild(createIcon('plus', 'icon'));
    const titleText = document.createElement('span');
    titleText.textContent = hasSaved ? 'Chào mừng trở lại' : 'Chọn độ khó';
    title.appendChild(titleText);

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
      btn.className = 'diff-btn level-pill-btn';
      btn.dataset.level = d.id;
      btn.appendChild(createIcon(d.icon, 'icon icon-sm'));
      const span = document.createElement('span');
      span.textContent = d.label;
      btn.appendChild(span);
      btn.addEventListener('click', () => startNewGame(d.id));
      list.appendChild(btn);
    }

    modal.appendChild(list);

    const codeSection = document.createElement('div');
    codeSection.className = 'code-join-section';
    const codeLabel = document.createElement('div');
    codeLabel.className = 'modal-section-title';
    codeLabel.textContent = 'Hoặc nhập mã chia sẻ (13 ký tự)';

    const codeRow = document.createElement('div');
    codeRow.className = 'code-join-row';
    const codeInput = document.createElement('input');
    codeInput.type = 'text';
    codeInput.className = 'code-input';
    codeInput.maxLength = 13;
    codeInput.placeholder = 'VD: 1E00000000042';
    codeInput.setAttribute('aria-label', 'Nhập mã chia sẻ');

    const codeBtn = document.createElement('button');
    codeBtn.type = 'button';
    codeBtn.className = 'tool-btn primary';
    codeBtn.textContent = 'Chơi mã';

    const codeErr = document.createElement('div');
    codeErr.className = 'code-error';
    codeErr.hidden = true;

    const submitCode = async () => {
      const val = codeInput.value.trim();
      if (!val) {
        codeErr.textContent = 'Vui lòng nhập mã chia sẻ.';
        codeErr.hidden = false;
        return;
      }
      codeBtn.disabled = true;
      codeErr.hidden = true;
      try {
        await startNewGameFromCode(val);
      } catch (err) {
        codeErr.textContent = String(err?.message || err || 'Mã không hợp lệ');
        codeErr.hidden = false;
        codeBtn.disabled = false;
      }
    };

    codeBtn.addEventListener('click', submitCode);
    codeInput.addEventListener('keydown', (e) => {
      if (e.key === 'Enter') {
        e.preventDefault();
        submitCode();
      }
    });

    codeRow.append(codeInput, codeBtn);
    codeSection.append(codeLabel, codeRow, codeErr);
    modal.appendChild(codeSection);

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

  function renderAutoNotesConfirmModal() {
    const modal = document.createElement('div');
    modal.className = 'modal';
    modal.setAttribute('role', 'dialog');
    modal.setAttribute('aria-modal', 'true');
    modal.setAttribute('aria-label', 'Bút chì nhanh');

    const title = document.createElement('h2');
    title.appendChild(createIcon('pencil-sparkle', 'icon'));
    const titleText = document.createElement('span');
    titleText.textContent = 'Bút chì nhanh';
    title.appendChild(titleText);

    const desc = document.createElement('p');
    desc.textContent =
      'Một số ô trống đã có ghi chú nháp. Bạn muốn giữ nháp cũ hay ghi đè toàn bộ các ô trống?';

    const actions = document.createElement('div');
    actions.className = 'modal-actions';

    const cancelBtn = document.createElement('button');
    cancelBtn.type = 'button';
    cancelBtn.className = 'tool-btn';
    cancelBtn.textContent = 'Huỷ';
    cancelBtn.addEventListener('click', () => state.set({ modal: null }));

    const keepBtn = document.createElement('button');
    keepBtn.type = 'button';
    keepBtn.className = 'tool-btn';
    keepBtn.textContent = 'Giữ nháp cũ';
    keepBtn.addEventListener('click', () => runAutoNotes(false));

    const overwriteBtn = document.createElement('button');
    overwriteBtn.type = 'button';
    overwriteBtn.className = 'tool-btn primary';
    overwriteBtn.textContent = 'Ghi đè';
    overwriteBtn.addEventListener('click', () => runAutoNotes(true));

    actions.append(cancelBtn, keepBtn, overwriteBtn);
    modal.append(title, desc, actions);
    return modal;
  }

  function renderSettingsModal() {
    const modal = document.createElement('div');
    modal.className = 'modal settings-modal';
    modal.setAttribute('role', 'dialog');
    modal.setAttribute('aria-modal', 'true');
    modal.setAttribute('aria-label', 'Cài đặt');

    const title = document.createElement('h2');
    title.appendChild(createIcon('settings', 'icon'));
    const titleText = document.createElement('span');
    titleText.textContent = 'Cài đặt';
    title.appendChild(titleText);

    const themeHeading = document.createElement('div');
    themeHeading.className = 'modal-section-title';
    themeHeading.textContent = 'Giao diện (Theme)';

    const themeGrid = document.createElement('div');
    themeGrid.className = 'theme-grid';
    const currentTheme = state.settings?.theme || 'dark';
    const themeCards = new Map();

    for (const t of THEMES) {
      const card = document.createElement('button');
      card.type = 'button';
      card.className = 'theme-card';
      if (t.id === currentTheme) card.classList.add('active');
      card.setAttribute('aria-pressed', t.id === currentTheme ? 'true' : 'false');
      card.setAttribute('aria-label', `Chọn giao diện ${t.label}`);

      card.appendChild(createThemePreviewSvg(t.id));

      const name = document.createElement('span');
      name.className = 'theme-card-name';
      if (t.icon) {
        name.appendChild(createIcon(t.icon, 'theme-card-icon'));
      }
      const nameText = document.createElement('span');
      nameText.textContent = t.label;
      name.appendChild(nameText);
      card.appendChild(name);

      card.addEventListener('click', () => {
        document.documentElement.dataset.theme = t.id;
        for (const [id, el] of themeCards) {
          const isCur = id === t.id;
          el.classList.toggle('active', isCur);
          el.setAttribute('aria-pressed', isCur ? 'true' : 'false');
        }
        const next = { ...state.settings, theme: t.id };
        state.set({ settings: next });
        saveSettings(next).catch(() => {});
      });

      themeCards.set(t.id, card);
      themeGrid.appendChild(card);
    }

    const optHeading = document.createElement('div');
    optHeading.className = 'modal-section-title';
    optHeading.textContent = 'Hỗ trợ & lối chơi';

    const list = document.createElement('div');
    list.className = 'settings-list';

    const SETTING_ITEMS = [
      { key: 'soundEnabled', label: 'Âm thanh hiệu ứng' },
      { key: 'autoClearNotes', label: 'Tự xoá nháp khi điền số' },
      { key: 'highlightAreas', label: 'Highlight hàng, cột, khối' },
      { key: 'highlightSame', label: 'Highlight số giống nhau' },
      { key: 'showRemaining', label: 'Hiện số lượng còn lại' },
      { key: 'animations', label: 'Hoạt ảnh' },
    ];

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
        const next = { ...state.settings, [item.key]: input.checked };
        state.set({ settings: next });
        saveSettings(next).catch(() => {});
        if (item.key === 'soundEnabled' && input.checked) {
          playToggle(true);
        }
      });

      row.append(text, input);
      list.appendChild(row);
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
      const next = { ...state.settings, maxMistakes: limitInput.checked ? 3 : 0 };
      state.set({ settings: next });
      saveSettings(next).catch(() => {});
    });
    limitRow.append(limitText, limitInput);
    list.appendChild(limitRow);

    const dataHeading = document.createElement('div');
    dataHeading.className = 'modal-section-title';
    dataHeading.textContent = 'Dữ liệu';

    const resetRow = document.createElement('div');
    resetRow.className = 'setting-reset-row';

    const resetInfo = document.createElement('div');
    resetInfo.className = 'setting-reset-info';
    const resetLabel = document.createElement('span');
    resetLabel.className = 'setting-reset-label';
    resetLabel.textContent = 'Thống kê ván chơi';
    const resetStatus = document.createElement('span');
    resetStatus.className = 'setting-reset-status';
    resetStatus.textContent = 'Xoá toàn bộ số ván, kỷ lục thời gian và điểm cao';
    resetInfo.append(resetLabel, resetStatus);

    const resetActions = document.createElement('div');
    resetActions.className = 'setting-reset-actions';

    const renderResetIdle = () => {
      resetActions.textContent = '';
      const resetBtn = document.createElement('button');
      resetBtn.type = 'button';
      resetBtn.className = 'tool-btn danger';
      resetBtn.textContent = 'Đặt lại thống kê';
      resetBtn.addEventListener('click', renderResetConfirm);
      resetActions.appendChild(resetBtn);
    };

    const renderResetConfirm = () => {
      resetActions.textContent = '';
      const cancelBtn = document.createElement('button');
      cancelBtn.type = 'button';
      cancelBtn.className = 'tool-btn';
      cancelBtn.textContent = 'Huỷ';
      cancelBtn.addEventListener('click', renderResetIdle);

      const confirmBtn = document.createElement('button');
      confirmBtn.type = 'button';
      confirmBtn.className = 'tool-btn danger-solid';
      confirmBtn.textContent = 'Xác nhận xoá';
      confirmBtn.addEventListener('click', async () => {
        confirmBtn.disabled = true;
        try {
          await resetStats();
          await onRefreshDashboard();
          resetStatus.textContent = 'Đã đặt lại toàn bộ thống kê, chuỗi và báo cáo tuần.';
          resetStatus.classList.add('is-success');
          renderResetIdle();
        } catch {
          resetStatus.textContent = 'Không thể đặt lại thống kê.';
          renderResetIdle();
        }
      });

      resetActions.append(cancelBtn, confirmBtn);
    };

    renderResetIdle();
    resetRow.append(resetInfo, resetActions);

    const actions = document.createElement('div');
    actions.className = 'modal-actions';
    const closeBtn = document.createElement('button');
    closeBtn.type = 'button';
    closeBtn.className = 'tool-btn primary';
    closeBtn.textContent = 'Đóng';
    closeBtn.addEventListener('click', () => state.set({ modal: null }));
    actions.appendChild(closeBtn);

    modal.append(title, themeHeading, themeGrid, optHeading, list, dataHeading, resetRow, actions);
    return modal;
  }

  function renderWonModal(v) {
    const modal = document.createElement('div');
    modal.className = 'modal';
    modal.setAttribute('role', 'dialog');
    modal.setAttribute('aria-modal', 'true');
    modal.setAttribute('aria-label', 'Hoàn thành ván chơi');

    const hero = document.createElement('div');
    hero.className = 'modal-hero';
    hero.appendChild(createIcon('trophy-hero', 'hero-illustration won-illustration'));

    const title = document.createElement('h2');
    title.textContent = 'Chúc mừng, bạn đã thắng!';

    const score = finishInfo?.score ?? v.score ?? 0;
    const desc = document.createElement('p');
    desc.textContent = `Độ khó: ${diffLabel(v.difficulty)} • Thời gian: ${formatTime(v.elapsedSec || 0)} • Điểm: ${score} • Lỗi: ${v.mistakes}`;

    hero.append(title, desc);
    modal.appendChild(hero);

    if (finishInfo?.newBestScore || finishInfo?.newBestTime) {
      const rec = document.createElement('div');
      rec.className = 'record-badge';
      rec.appendChild(createIcon('star', 'icon icon-sm'));
      const parts = [];
      if (finishInfo.newBestScore) parts.push('Kỷ lục điểm mới!');
      if (finishInfo.newBestTime) parts.push('Kỷ lục thời gian mới!');
      const recText = document.createElement('span');
      recText.textContent = parts.join(' ');
      rec.appendChild(recText);
      modal.appendChild(rec);
    }

    if (v.shareCode) {
      const shareBox = document.createElement('div');
      shareBox.className = 'share-code-box';

      const shareTop = document.createElement('div');
      shareTop.className = 'share-code-row';
      const shareLabel = document.createElement('span');
      shareLabel.className = 'share-code-label';
      shareLabel.textContent = 'Mã đề:';
      const shareVal = document.createElement('code');
      shareVal.className = 'share-code-value';
      shareVal.textContent = v.shareCode;

      const copyBtn = document.createElement('button');
      copyBtn.type = 'button';
      copyBtn.className = 'tool-btn share-mini-btn';
      copyBtn.textContent = 'Copy mã';
      copyBtn.addEventListener('click', async () => {
        try {
          await navigator.clipboard.writeText(v.shareCode);
          copyBtn.textContent = 'Đã chép!';
          setTimeout(() => {
            copyBtn.textContent = 'Copy mã';
          }, 1600);
        } catch {
          copyBtn.textContent = 'Lỗi copy';
        }
      });

      shareTop.append(shareLabel, shareVal, copyBtn);

      const pngBtn = document.createElement('button');
      pngBtn.type = 'button';
      pngBtn.className = 'tool-btn share-png-btn';
      pngBtn.textContent = 'Lưu ảnh PNG chia sẻ (kèm đề gốc)';
      pngBtn.addEventListener('click', async () => {
        pngBtn.disabled = true;
        const origText = pngBtn.textContent;
        try {
          const dataURL = renderShareCardDataURL({
            cells: v.cells,
            difficultyLabel: diffLabel(v.difficulty),
            elapsedText: formatTime(v.elapsedSec || 0),
            score,
            mistakes: v.mistakes ?? 0,
            shareCode: v.shareCode,
            isNewBestScore: Boolean(finishInfo?.newBestScore),
            isNewBestTime: Boolean(finishInfo?.newBestTime),
          });
          const savedPath = await saveShareImage(dataURL, `godoki-${v.shareCode}.png`);
          pngBtn.textContent = savedPath ? 'Đã lưu ảnh PNG!' : origText;
          if (savedPath) {
            setTimeout(() => {
              pngBtn.textContent = origText;
            }, 2000);
          }
        } catch {
          pngBtn.textContent = 'Không thể lưu ảnh';
          setTimeout(() => {
            pngBtn.textContent = origText;
          }, 2000);
        } finally {
          pngBtn.disabled = false;
        }
      });

      shareBox.append(shareTop, pngBtn);
      modal.appendChild(shareBox);
    }

    const actions = document.createElement('div');
    actions.className = 'modal-actions';
    const homeBtn = document.createElement('button');
    homeBtn.type = 'button';
    homeBtn.className = 'tool-btn';
    homeBtn.textContent = 'Về trang chủ';
    homeBtn.addEventListener('click', onGoHome);
    const nextBtn = document.createElement('button');
    nextBtn.type = 'button';
    nextBtn.className = 'tool-btn primary';
    nextBtn.textContent = 'Chơi ván mới';
    nextBtn.addEventListener('click', () => state.set({ modal: 'new-game' }));
    actions.append(homeBtn, nextBtn);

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
    title.appendChild(createIcon('mistake', 'icon'));
    const titleText = document.createElement('span');
    titleText.textContent = 'Hết lượt!';
    title.appendChild(titleText);

    const desc = document.createElement('p');
    desc.textContent = `Bạn đã mắc ${v.mistakes}/${v.maxMistakes} lỗi ở mức ${diffLabel(v.difficulty)}. Điểm đạt được: ${v.score || 0}.`;

    const actions = document.createElement('div');
    actions.className = 'modal-actions';
    const homeBtn = document.createElement('button');
    homeBtn.type = 'button';
    homeBtn.className = 'tool-btn';
    homeBtn.textContent = 'Về trang chủ';
    homeBtn.addEventListener('click', onGoHome);
    const nextBtn = document.createElement('button');
    nextBtn.type = 'button';
    nextBtn.className = 'tool-btn primary';
    nextBtn.textContent = 'Chơi ván mới';
    nextBtn.addEventListener('click', () => state.set({ modal: 'new-game' }));
    actions.append(homeBtn, nextBtn);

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
    title.appendChild(createIcon('chart', 'icon'));
    const titleText = document.createElement('span');
    titleText.textContent = 'Thống kê';
    title.appendChild(titleText);

    const totalPlayed = DIFFICULTIES.reduce(
      (sum, d) => sum + (stats.byDiff?.[d.id]?.played || 0),
      0
    );

    modal.appendChild(title);

    if (totalPlayed === 0) {
      const empty = document.createElement('div');
      empty.className = 'modal-hero';
      empty.appendChild(createIcon('empty-stats', 'hero-illustration'));
      const msg = document.createElement('p');
      msg.textContent =
        'Chưa có dữ liệu thống kê. Hoàn thành ván đầu tiên để xem thành tích của bạn!';
      empty.appendChild(msg);
      modal.appendChild(empty);
    } else {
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
      modal.appendChild(table);
    }

    const actions = document.createElement('div');
    actions.className = 'modal-actions';
    const closeBtn = document.createElement('button');
    closeBtn.type = 'button';
    closeBtn.className = 'tool-btn primary';
    closeBtn.textContent = 'Đóng';
    closeBtn.addEventListener('click', () => state.set({ modal: null }));
    actions.appendChild(closeBtn);

    modal.appendChild(actions);
    container.textContent = '';
    container.appendChild(modal);
  }

  let lastModalKey = '';

  state.subscribe((s) => {
    const v = s.view;
    if (v && (v.status === 'won' || v.status === 'lost') && finishingForView !== v.status) {
      finishingForView = v.status;
      finishGame(v.elapsedSec || 0)
        .then(async (res) => {
          finishInfo = res;
          lastModalKey = '';
          if (res?.newlyUnlocked?.length) {
            showAchievementToasts(res.newlyUnlocked);
            setTimeout(() => playAchievement(), 650);
          }
          state.set({ view: { ...s.view, score: res.score ?? s.view.score } });
          await onRefreshDashboard();
        })
        .catch(() => {});
    }

    const mode =
      s.modal ??
      (s.screen === 'game' ? (v?.status === 'won' ? 'won' : v?.status === 'lost' ? 'lost' : null) : null);
    const key = mode
      ? `${mode}:${s.modalData?.tab ?? ''}:${Boolean(v)}:${hasSaved}:${Boolean(finishInfo)}:${finishInfo?.score ?? 0}:${s.dashboard?.currentWeek?.total ?? 0}:${s.dashboard?.lastWeek?.total ?? 0}`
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
    } else if (mode === 'settings') {
      root.appendChild(renderSettingsModal());
    } else if (mode === 'auto-notes-confirm') {
      root.appendChild(renderAutoNotesConfirmModal());
    } else if (mode === 'brain-power') {
      root.appendChild(
        renderBrainPowerModal({
          currentWeek: s.dashboard?.currentWeek,
          lastWeek: s.dashboard?.lastWeek,
          initialTab: s.modalData?.tab || 'current',
          onClose: () => state.set({ modal: null }),
        })
      );
    } else if (mode === 'won' && v) {
      root.appendChild(renderWonModal(v));
    } else if (mode === 'lost' && v) {
      root.appendChild(renderLostModal(v));
    } else if (mode === 'stats') {
      renderStatsModal(root);
    } else if (mode === 'achievements') {
      getAchievements()
        .then((items) => {
          if (state.modal !== 'achievements') return;
          root.textContent = '';
          root.appendChild(
            renderAchievementsModal({
              items: Array.isArray(items) ? items : [],
              onClose: () => state.set({ modal: null }),
            })
          );
        })
        .catch(() => {});
    }
  });

  return {
    setHasSaved(val) {
      hasSaved = val;
      lastModalKey = '';
    },
    startNewGame,
    continueSavedGame,
  };
}

async function start() {
  async function refreshDashboard() {
    try {
      const dash = await getDashboard();
      state.set({ dashboard: dash });
      return dash;
    } catch {
      return null;
    }
  }

  async function goHome() {
    if (state.view?.status === 'playing') {
      await saveGame(state.view.elapsedSec || 0).catch(() => {});
    }
    await refreshDashboard();
    state.set({ screen: 'dashboard', modal: null });
  }

  mountTopbar(document.getElementById('topbar'), { onGoHome: goHome });
  mountBoard(document.getElementById('board'));
  mountNumpad(document.getElementById('numpad'), document.getElementById('toolbar'));
  const overlay = mountOverlay(document.getElementById('overlay'), {
    onRefreshDashboard: refreshDashboard,
    onGoHome: goHome,
  });

  mountDashboard(document.getElementById('dashboard'), {
    onStartGame: (diff) => overlay.startNewGame(diff),
    onContinueGame: () => overlay.continueSavedGame(),
    onResumeCurrent: () => state.set({ screen: 'game', modal: null }),
    onOpenBrainReport: (tab = 'current') =>
      state.set({ modal: 'brain-power', modalData: { tab } }),
    onOpenStats: () => state.set({ modal: 'stats' }),
    onOpenAchievements: () => state.set({ modal: 'achievements' }),
    onOpenSettings: () => state.set({ modal: 'settings' }),
  });

  state.subscribe(() => {
    syncThemeEffects();
  });

  try {
    const loadedSettings = await getSettings();
    document.documentElement.dataset.theme = loadedSettings.theme || 'dark';
    state.set({ settings: { ...state.settings, ...loadedSettings } });
  } catch {
    document.documentElement.dataset.theme = state.settings.theme;
    syncThemeEffects();
  }

  const dash = await refreshDashboard();
  if (dash) {
    overlay.setHasSaved(Boolean(dash.hasSavedGame));
  } else {
    try {
      overlay.setHasSaved(await hasSavedGame());
    } catch {
      overlay.setHasSaved(false);
    }
  }

  // Khởi động vào Dashboard quản lý chính.
  state.set({ screen: 'dashboard', modal: null });

  // Đồng hồ chạy ở frontend (mỗi giây +1) và tự lưu mỗi 30 giây.
  let tick = 0;
  setInterval(() => {
    if (state.screen === 'game' && state.view?.status === 'playing' && !state.modal) {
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
