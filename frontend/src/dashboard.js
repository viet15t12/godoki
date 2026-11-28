// dashboard.js — Dashboard quản lý chính, hệ thống Chuỗi (Streak) & Báo cáo Năng lực trí não (Brain Power).
import { state } from './state.js';
import { createIcon } from './icons.js';

const DIFFICULTIES = [
  { id: 'easy', label: 'Dễ', sub: 'Khởi động nhẹ nhàng' },
  { id: 'medium', label: 'Vừa', sub: 'Cân bằng & thư giãn' },
  { id: 'hard', label: 'Khó', sub: 'Thử thách tư duy' },
  { id: 'expert', label: 'Cực khó', sub: 'Dành cho cao thủ' },
];

const BRAIN_METRICS = [
  {
    key: 'accuracy',
    label: 'Độ chính xác',
    max: 30,
    desc: 'Càng nhiều chiến thắng được hoàn thành một cách hoàn hảo.',
  },
  {
    key: 'speed',
    label: 'Tốc độ',
    max: 25,
    desc: 'Hoàn thành càng nhanh.',
  },
  {
    key: 'intensity',
    label: 'Cường độ',
    max: 20,
    desc: 'Câu đố càng khó.',
  },
  {
    key: 'endurance',
    label: 'Sức bền',
    max: 15,
    desc: 'Bạn hoàn thành Sudoku càng nhiều ngày.',
  },
  {
    key: 'burst',
    label: 'Bùng nổ',
    max: 10,
    desc: 'Hoàn thành càng nhiều câu đố trong một ngày.',
  },
];

const SVG_NS = 'http://www.w3.org/2000/svg';

/**
 * Vẽ vòng tròn tiến độ SVG với biểu tượng bộ não phát sáng ở chính giữa.
 */
function createBrainRing(score, size = 96) {
  const wrap = document.createElement('div');
  wrap.className = 'bp-ring-wrap';
  wrap.style.width = `${size}px`;
  wrap.style.height = `${size}px`;

  const stroke = size >= 90 ? 8 : 6;
  const r = (size - stroke) / 2;
  const c = 2 * Math.PI * r;
  const pct = Math.max(0, Math.min(100, Number(score) || 0));
  const offset = c * (1 - pct / 100);

  const svg = document.createElementNS(SVG_NS, 'svg');
  svg.setAttribute('viewBox', `0 0 ${size} ${size}`);
  svg.setAttribute('class', 'bp-ring-svg');
  svg.setAttribute('aria-hidden', 'true');

  const track = document.createElementNS(SVG_NS, 'circle');
  track.setAttribute('cx', String(size / 2));
  track.setAttribute('cy', String(size / 2));
  track.setAttribute('r', String(r));
  track.setAttribute('fill', 'none');
  track.setAttribute('stroke-width', String(stroke));
  track.setAttribute('class', 'bp-ring-track');

  const prog = document.createElementNS(SVG_NS, 'circle');
  prog.setAttribute('cx', String(size / 2));
  prog.setAttribute('cy', String(size / 2));
  prog.setAttribute('r', String(r));
  prog.setAttribute('fill', 'none');
  prog.setAttribute('stroke-width', String(stroke));
  prog.setAttribute('stroke-linecap', 'round');
  prog.setAttribute('stroke-dasharray', String(c));
  prog.setAttribute('stroke-dashoffset', String(offset));
  prog.setAttribute('class', 'bp-ring-progress');

  svg.append(track, prog);

  const iconWrap = document.createElement('span');
  iconWrap.className = 'bp-ring-brain';
  iconWrap.appendChild(createIcon('brain', 'bp-brain-svg'));

  wrap.append(svg, iconWrap);
  return wrap;
}

/**
 * Vẽ modal Báo cáo Năng lực trí não (Tuần này / Tuần trước) kèm sheet giải thích (i).
 */
export function renderBrainPowerModal({ currentWeek, lastWeek, initialTab = 'current', onClose }) {
  let activeTab = initialTab;
  let infoOpen = false;

  const modal = document.createElement('div');
  modal.className = 'modal bp-modal';
  modal.setAttribute('role', 'dialog');
  modal.setAttribute('aria-modal', 'true');
  modal.setAttribute('aria-label', 'Báo cáo Năng lực trí não');

  function render() {
    modal.textContent = '';
    const report = activeTab === 'last' ? lastWeek : currentWeek;

    // Header: Nút quay lại | Tiêu đề | Nút (i)
    const header = document.createElement('div');
    header.className = 'bp-header';

    const backBtn = document.createElement('button');
    backBtn.type = 'button';
    backBtn.className = 'bp-icon-btn';
    backBtn.title = 'Quay lại';
    backBtn.setAttribute('aria-label', 'Quay lại');
    backBtn.appendChild(createIcon('arrow-left', 'icon'));
    backBtn.addEventListener('click', onClose);

    const title = document.createElement('h2');
    title.className = 'bp-title';
    title.textContent = activeTab === 'last' ? 'Báo cáo tuần trước' : 'Báo cáo tuần này';

    const infoBtn = document.createElement('button');
    infoBtn.type = 'button';
    infoBtn.className = 'bp-icon-btn';
    infoBtn.title = 'Giải thích cách tính điểm';
    infoBtn.setAttribute('aria-label', 'Giải thích cách tính điểm');
    infoBtn.appendChild(createIcon('info', 'icon'));
    infoBtn.addEventListener('click', () => {
      infoOpen = true;
      render();
    });

    header.append(backBtn, title, infoBtn);

    // Chuyển đổi Tuần này / Tuần trước
    const tabs = document.createElement('div');
    tabs.className = 'bp-tabs';
    for (const t of [
      { id: 'current', label: 'Tuần này' },
      { id: 'last', label: 'Tuần trước' },
    ]) {
      const btn = document.createElement('button');
      btn.type = 'button';
      btn.className = 'bp-tab-btn' + (activeTab === t.id ? ' active' : '');
      btn.textContent = t.label;
      btn.addEventListener('click', () => {
        if (activeTab === t.id) return;
        activeTab = t.id;
        render();
      });
      tabs.appendChild(btn);
    }

    // Thẻ tổng điểm Năng lực trí não + vòng tròn bộ não
    const heroCard = document.createElement('div');
    heroCard.className = 'bp-card bp-hero-card';

    const heroLeft = document.createElement('div');
    heroLeft.className = 'bp-hero-left';

    const heroLabel = document.createElement('div');
    heroLabel.className = 'bp-hero-label';
    heroLabel.textContent = 'Năng lực trí não';

    const heroRange = document.createElement('div');
    heroRange.className = 'bp-hero-range';
    heroRange.textContent = report?.dateRange || '--.--';

    const heroScore = document.createElement('div');
    heroScore.className = 'bp-hero-score';
    heroScore.textContent = String(report?.total ?? 0);

    heroLeft.append(heroLabel, heroRange, heroScore);
    heroCard.append(heroLeft, createBrainRing(report?.total ?? 0, 98));

    // Thẻ 5 hạng mục thành phần
    const metricsCard = document.createElement('div');
    metricsCard.className = 'bp-card bp-metrics-card';

    for (const m of BRAIN_METRICS) {
      const val = report?.[m.key] ?? 0;
      const pct = Math.max(0, Math.min(100, (val / m.max) * 100));

      const item = document.createElement('div');
      item.className = 'bp-metric-item';

      const row = document.createElement('div');
      row.className = 'bp-metric-row';

      const name = document.createElement('span');
      name.className = 'bp-metric-name';
      name.textContent = m.label;

      const scoreEl = document.createElement('span');
      scoreEl.className = 'bp-metric-score';
      const valSpan = document.createElement('strong');
      valSpan.textContent = String(val);
      const maxSpan = document.createElement('span');
      maxSpan.className = 'bp-metric-max';
      maxSpan.textContent = `/${m.max}`;
      scoreEl.append(valSpan, maxSpan);

      row.append(name, scoreEl);

      const bar = document.createElement('div');
      bar.className = 'bp-bar-track';
      const fill = document.createElement('div');
      fill.className = 'bp-bar-fill';
      fill.style.width = `${pct}%`;
      bar.appendChild(fill);

      item.append(row, bar);
      metricsCard.appendChild(item);
    }

    // Dòng chân trang: Ngày cập nhật tiếp theo
    const footer = document.createElement('div');
    footer.className = 'bp-footer';
    footer.textContent = `Ngày cập nhật tiếp theo:  ${report?.nextUpdateDate || '--/--/----'}`;

    modal.append(header, tabs, heroCard, metricsCard, footer);

    // Sheet giải thích khi nhấn nút (i)
    if (infoOpen) {
      const sheetBackdrop = document.createElement('div');
      sheetBackdrop.className = 'bp-sheet-backdrop';
      sheetBackdrop.addEventListener('click', (e) => {
        if (e.target === sheetBackdrop) {
          infoOpen = false;
          render();
        }
      });

      const sheet = document.createElement('div');
      sheet.className = 'bp-sheet';

      const handle = document.createElement('div');
      handle.className = 'bp-sheet-handle';

      const sheetTitle = document.createElement('h3');
      sheetTitle.className = 'bp-sheet-title';
      sheetTitle.textContent = 'Năng lực trí não';

      const sheetSub = document.createElement('p');
      sheetSub.className = 'bp-sheet-sub';
      sheetSub.textContent = 'Dựa trên điểm số của bạn ở 5 hạng mục sau.';

      const list = document.createElement('div');
      list.className = 'bp-sheet-list';
      for (const m of BRAIN_METRICS) {
        const entry = document.createElement('div');
        entry.className = 'bp-sheet-item';

        const h4 = document.createElement('div');
        h4.className = 'bp-sheet-item-title';
        h4.textContent = m.label;

        const p = document.createElement('div');
        p.className = 'bp-sheet-item-desc';
        p.textContent = m.desc;

        entry.append(h4, p);
        list.appendChild(entry);
      }

      const okBtn = document.createElement('button');
      okBtn.type = 'button';
      okBtn.className = 'tool-btn primary bp-sheet-close';
      okBtn.textContent = 'Đã hiểu';
      okBtn.addEventListener('click', () => {
        infoOpen = false;
        render();
      });

      sheet.append(handle, sheetTitle, sheetSub, list, okBtn);
      sheetBackdrop.appendChild(sheet);
      modal.appendChild(sheetBackdrop);
    }
  }

  render();
  return modal;
}

/**
 * Gắn Dashboard quản lý chính vào #dashboard và tự cập nhật theo state.
 */
export function mountDashboard(
  root,
  {
    onStartGame,
    onContinueGame,
    onResumeCurrent,
    onOpenBrainReport,
    onOpenStats,
    onOpenSettings,
  }
) {
  function render(s) {
    const isDash = s.screen === 'dashboard';
    root.classList.toggle('hidden', !isDash);
    const shell = document.getElementById('shell');
    if (shell) shell.classList.toggle('hidden', isDash);
    if (!isDash) return;

    const d = s.dashboard;
    const streak = d?.streak || {
      currentStreak: 0,
      bestStreak: 0,
      playedToday: false,
      todayCount: 0,
      weekDays: [],
    };
    const curWeek = d?.currentWeek || { total: 0, dateRange: '--.--' };
    const lastWeek = d?.lastWeek || { total: 0, dateRange: '--.--' };
    const hasActiveSession = s.view?.status === 'playing';
    const hasSaved = Boolean(d?.hasSavedGame);

    root.textContent = '';

    // 1. Header
    const header = document.createElement('header');
    header.className = 'dash-header';

    const brand = document.createElement('div');
    brand.className = 'dash-brand';
    const brandTitle = document.createElement('h1');
    brandTitle.className = 'dash-title';
    brandTitle.textContent = 'Godoki';
    if (s.settings?.theme === 'winter') {
      brandTitle.appendChild(createIcon('snowflake', 'dash-winter-icon'));
    }
    const brandSub = document.createElement('span');
    brandSub.className = 'dash-subtitle';
    brandSub.textContent = 'Bảng điều khiển chính • Sudoku & Trí não';
    brand.append(brandTitle, brandSub);

    const nav = document.createElement('div');
    nav.className = 'dash-nav';

    if (hasActiveSession) {
      const resumeTopBtn = document.createElement('button');
      resumeTopBtn.type = 'button';
      resumeTopBtn.className = 'topbar-btn dash-resume-pill';
      resumeTopBtn.textContent = 'Quay lại ván';
      resumeTopBtn.addEventListener('click', onResumeCurrent);
      nav.appendChild(resumeTopBtn);
    }

    const statsBtn = document.createElement('button');
    statsBtn.type = 'button';
    statsBtn.className = 'topbar-btn';
    statsBtn.appendChild(createIcon('chart', 'icon icon-sm'));
    const statsLbl = document.createElement('span');
    statsLbl.textContent = 'Thống kê';
    statsBtn.appendChild(statsLbl);
    statsBtn.addEventListener('click', onOpenStats);

    const settingsBtn = document.createElement('button');
    settingsBtn.type = 'button';
    settingsBtn.className = 'topbar-btn';
    settingsBtn.appendChild(createIcon('settings', 'icon icon-sm'));
    const settingsLbl = document.createElement('span');
    settingsLbl.textContent = 'Cài đặt';
    settingsBtn.appendChild(settingsLbl);
    settingsBtn.addEventListener('click', onOpenSettings);

    nav.append(statsBtn, settingsBtn);
    header.append(brand, nav);

    // 2. Hai thẻ chính: Chuỗi (Streak) & Năng lực trí não (Brain Power)
    const bento = document.createElement('div');
    bento.className = 'dash-bento';

    // --- Card Chuỗi ---
    const streakCard = document.createElement('section');
    streakCard.className = 'dash-card streak-card';

    const streakTop = document.createElement('div');
    streakTop.className = 'streak-top';

    const streakHero = document.createElement('div');
    streakHero.className = 'streak-hero';

    const flameWrap = document.createElement('span');
    flameWrap.className = 'streak-flame' + (streak.currentStreak > 0 ? ' is-lit' : '');
    flameWrap.appendChild(createIcon('flame', 'icon'));

    const streakNumWrap = document.createElement('div');
    streakNumWrap.className = 'streak-num-wrap';
    const streakNum = document.createElement('div');
    streakNum.className = 'streak-num';
    streakNum.textContent = `${streak.currentStreak} ngày`;
    const streakCap = document.createElement('div');
    streakCap.className = 'streak-cap';
    streakCap.textContent = 'Chuỗi hiện tại';
    streakNumWrap.append(streakNum, streakCap);
    streakHero.append(flameWrap, streakNumWrap);

    const statusPill = document.createElement('span');
    statusPill.className = 'streak-status' + (streak.playedToday ? ' is-done' : '');
    statusPill.textContent = streak.playedToday
      ? `Đã giữ chuỗi (${streak.todayCount} ván)`
      : 'Chưa chơi hôm nay';

    streakTop.append(streakHero, statusPill);

    // Lịch 7 ngày trong tuần (T2..CN)
    const weekBar = document.createElement('div');
    weekBar.className = 'streak-week';
    const weekDays = streak.weekDays?.length
      ? streak.weekDays
      : ['T2', 'T3', 'T4', 'T5', 'T6', 'T7', 'CN'].map((label) => ({
          label,
          count: 0,
          active: false,
          isToday: false,
        }));

    for (const day of weekDays) {
      const col = document.createElement('div');
      col.className =
        'streak-day' + (day.active ? ' is-active' : '') + (day.isToday ? ' is-today' : '');
      col.title = day.count > 0 ? `${day.label}: ${day.count} ván thắng` : `${day.label}: chưa có ván`;

      const dot = document.createElement('span');
      dot.className = 'streak-day-dot';
      if (day.active) {
        dot.appendChild(createIcon('check', 'streak-check-icon'));
      }

      const lbl = document.createElement('span');
      lbl.className = 'streak-day-label';
      lbl.textContent = day.label;

      col.append(dot, lbl);
      weekBar.appendChild(col);
    }

    const streakFoot = document.createElement('div');
    streakFoot.className = 'dash-card-foot';
    const bestSpan = document.createElement('span');
    bestSpan.textContent = `Kỷ lục chuỗi: ${streak.bestStreak} ngày`;
    const todaySpan = document.createElement('span');
    todaySpan.textContent = `Hôm nay: ${streak.todayCount} ván`;
    streakFoot.append(bestSpan, todaySpan);

    streakCard.append(streakTop, weekBar, streakFoot);

    // --- Card Năng lực trí não ---
    const brainCard = document.createElement('section');
    brainCard.className = 'dash-card brain-card';

    const brainBody = document.createElement('div');
    brainBody.className = 'brain-card-body';

    const brainInfo = document.createElement('div');
    brainInfo.className = 'brain-card-info';

    const brainHeading = document.createElement('div');
    brainHeading.className = 'brain-card-label';
    brainHeading.textContent = 'Năng lực trí não';

    const brainRange = document.createElement('div');
    brainRange.className = 'brain-card-range';
    brainRange.textContent = `Tuần này (${curWeek.dateRange || '--.--'})`;

    const brainScoreRow = document.createElement('div');
    brainScoreRow.className = 'brain-card-score-row';
    const brainScoreVal = document.createElement('span');
    brainScoreVal.className = 'brain-card-score';
    brainScoreVal.textContent = String(curWeek.total ?? 0);
    const brainScoreMax = document.createElement('span');
    brainScoreMax.className = 'brain-card-max';
    brainScoreMax.textContent = '/100';
    brainScoreRow.append(brainScoreVal, brainScoreMax);

    brainInfo.append(brainHeading, brainRange, brainScoreRow);
    brainBody.append(brainInfo, createBrainRing(curWeek.total ?? 0, 82));

    const brainFoot = document.createElement('div');
    brainFoot.className = 'dash-card-foot';

    const lastWeekSpan = document.createElement('span');
    lastWeekSpan.textContent = `Tuần trước: ${lastWeek.total ?? 0}/100`;

    const reportBtn = document.createElement('button');
    reportBtn.type = 'button';
    reportBtn.className = 'dash-link-btn';
    reportBtn.textContent = 'Xem báo cáo →';
    reportBtn.addEventListener('click', () => onOpenBrainReport('current'));

    brainFoot.append(lastWeekSpan, reportBtn);
    brainCard.append(brainBody, brainFoot);

    bento.append(streakCard, brainCard);

    // 3. Thẻ Chơi nhanh (Tiếp tục / Chọn độ khó)
    const playCard = document.createElement('section');
    playCard.className = 'dash-card play-card';

    const playHeader = document.createElement('div');
    playHeader.className = 'play-card-header';
    const playTitle = document.createElement('h2');
    playTitle.className = 'play-card-title';
    playTitle.textContent = 'Bắt đầu ván mới';
    playHeader.appendChild(playTitle);

    if (hasActiveSession || hasSaved) {
      const contBtn = document.createElement('button');
      contBtn.type = 'button';
      contBtn.className = 'tool-btn primary dash-continue-btn';
      contBtn.textContent = hasActiveSession ? 'Tiếp tục ván đang chơi' : 'Tiếp tục ván dở';
      contBtn.addEventListener('click', () => {
        if (hasActiveSession) onResumeCurrent();
        else onContinueGame();
      });
      playHeader.appendChild(contBtn);
    }

    const diffGrid = document.createElement('div');
    diffGrid.className = 'dash-diff-grid';
    for (const diff of DIFFICULTIES) {
      const btn = document.createElement('button');
      btn.type = 'button';
      btn.className = 'dash-diff-btn';
      const lbl = document.createElement('span');
      lbl.className = 'dash-diff-label';
      lbl.textContent = diff.label;
      const sub = document.createElement('span');
      sub.className = 'dash-diff-sub';
      sub.textContent = diff.sub;
      btn.append(lbl, sub);
      btn.addEventListener('click', () => onStartGame(diff.id));
      diffGrid.appendChild(btn);
    }

    playCard.append(playHeader, diffGrid);

    // 4. Hàng chỉ số tổng quan nhanh
    const totalPlayed = d?.totalPlayed ?? 0;
    const totalWon = d?.totalWon ?? 0;
    const winRate = totalPlayed > 0 ? `${Math.round((totalWon * 100) / totalPlayed)}%` : '0%';

    const kpis = document.createElement('div');
    kpis.className = 'dash-kpis';
    for (const k of [
      { label: 'Tổng ván', value: String(totalPlayed) },
      { label: 'Tỉ lệ thắng', value: winRate },
      { label: 'Thắng hoàn hảo', value: String(d?.totalPerfect ?? 0) },
      { label: 'Điểm cao nhất', value: String(d?.bestScore ?? 0) },
    ]) {
      const tile = document.createElement('div');
      tile.className = 'dash-kpi';
      const v = document.createElement('div');
      v.className = 'dash-kpi-val';
      v.textContent = k.value;
      const l = document.createElement('div');
      l.className = 'dash-kpi-label';
      l.textContent = k.label;
      tile.append(v, l);
      kpis.appendChild(tile);
    }

    root.append(header, bento, playCard, kpis);
  }

  state.subscribe(render);
  render(state);
}

