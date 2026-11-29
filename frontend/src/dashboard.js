// dashboard.js — Dashboard quản lý chính (6 cấp độ, màu token, SVG, Hero, Chuỗi, Trí não & Thành tựu).
import { state } from './state.js';
import { createIcon } from './icons.js';
import { LEVELS, getLevelMeta } from './levels.js';

const BRAIN_METRICS = [
  {
    key: 'consistency',
    fallbackKey: 'endurance',
    label: 'Đều đặn',
    max: 30,
    desc: 'Số ngày trong tuần có ít nhất một ván thắng.',
  },
  {
    key: 'accuracy',
    label: 'Chính xác',
    max: 25,
    desc: 'Ít lỗi và ít dùng gợi ý trong các ván thắng.',
  },
  {
    key: 'speed',
    label: 'Tốc độ',
    max: 25,
    desc: 'Thời gian hoàn thành so với thời gian chuẩn (par) của cấp độ.',
  },
  {
    key: 'difficulty',
    fallbackKey: 'intensity',
    label: 'Độ khó',
    max: 20,
    desc: 'Mức độ thử thách trung bình của các cấp độ đã chinh phục.',
  },
];

const SVG_NS = 'http://www.w3.org/2000/svg';

function formatShortTime(sec) {
  if (!sec || sec <= 0) return '–';
  const m = Math.floor(sec / 60);
  const s = String(sec % 60).padStart(2, '0');
  return `${m}:${s}`;
}

function hoursLeftToday() {
  const now = new Date();
  const midnight = new Date(now);
  midnight.setHours(24, 0, 0, 0);
  return Math.max(1, Math.ceil((midnight - now) / 3600000));
}

function metricValue(report, m) {
  if (!report) return 0;
  if (typeof report[m.key] === 'number') return report[m.key];
  if (m.fallbackKey && typeof report[m.fallbackKey] === 'number') return report[m.fallbackKey];
  return 0;
}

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

    const metricsCard = document.createElement('div');
    metricsCard.className = 'bp-card bp-metrics-card';

    for (const m of BRAIN_METRICS) {
      const val = metricValue(report, m);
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

    const footer = document.createElement('div');
    footer.className = 'bp-footer';
    footer.textContent = `Ngày cập nhật tiếp theo:  ${report?.nextUpdateDate || '--/--/----'}`;

    modal.append(header, tabs, heroCard, metricsCard, footer);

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
      sheetSub.textContent = 'Tính theo tuần lịch (T2 đến CN) trên 4 hạng mục chính.';

      const list = document.createElement('div');
      list.className = 'bp-sheet-list';
      for (const m of BRAIN_METRICS) {
        const entry = document.createElement('div');
        entry.className = 'bp-sheet-item';

        const h4 = document.createElement('div');
        h4.className = 'bp-sheet-item-title';
        h4.textContent = `${m.label} (tối đa ${m.max})`;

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
    onOpenAchievements,
    onOpenSettings,
  }
) {
  function render(s) {
    const isDash = s.screen === 'dashboard';
    root.classList.toggle('hidden', !isDash);
    const shell = document.getElementById('shell');
    if (shell) shell.classList.toggle('hidden', isDash);
    if (!isDash) return;

    const d = s.dashboard || {};
    const streak = d.streak || {
      currentStreak: 0,
      bestStreak: 0,
      playedToday: false,
      todayCount: 0,
      freezes: 0,
      weekDays: [],
    };
    const curWeek = d.currentWeek || { total: 0, dateRange: '--.--' };
    const lastWeek = d.lastWeek || { total: 0, dateRange: '--.--' };
    const levelStats = d.levelStats || {};
    const hasActiveSession = s.view?.status === 'playing';
    const hasSaved = Boolean(d.hasSavedGame);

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
    brandSub.textContent = 'Bảng điều khiển chính';
    brand.append(brandTitle, brandSub);

    const nav = document.createElement('div');
    nav.className = 'dash-nav';

    const statsBtn = document.createElement('button');
    statsBtn.type = 'button';
    statsBtn.className = 'topbar-btn';
    statsBtn.appendChild(createIcon('chart', 'icon icon-sm'));
    const statsLbl = document.createElement('span');
    statsLbl.textContent = 'Thống kê';
    statsBtn.appendChild(statsLbl);
    statsBtn.addEventListener('click', onOpenStats);

    const achBtn = document.createElement('button');
    achBtn.type = 'button';
    achBtn.className = 'topbar-btn';
    achBtn.appendChild(createIcon('award', 'icon icon-sm'));
    const achLbl = document.createElement('span');
    achLbl.textContent = 'Thành tựu';
    achBtn.appendChild(achLbl);
    achBtn.addEventListener('click', () => onOpenAchievements && onOpenAchievements());

    const settingsBtn = document.createElement('button');
    settingsBtn.type = 'button';
    settingsBtn.className = 'topbar-btn';
    settingsBtn.appendChild(createIcon('settings', 'icon icon-sm'));
    const settingsLbl = document.createElement('span');
    settingsLbl.textContent = 'Cài đặt';
    settingsBtn.appendChild(settingsLbl);
    settingsBtn.addEventListener('click', onOpenSettings);

    nav.append(statsBtn, achBtn, settingsBtn);
    header.append(brand, nav);

    // 2. Top Grid: Cột trái (Hero + Chuỗi ngày), Cột phải (Năng lực trí não)
    const topGrid = document.createElement('div');
    topGrid.className = 'dash-top-grid';

    const topLeft = document.createElement('div');
    topLeft.className = 'dash-top-left';

    // --- Hero Card ---
    const heroLevelId = hasActiveSession
      ? s.view.difficulty
      : d.savedDifficulty || d.lastDifficulty || 'medium';
    const heroMeta = getLevelMeta(heroLevelId);

    const heroCard = document.createElement('section');
    heroCard.className = 'dash-card dash-hero';
    heroCard.dataset.level = heroMeta.id;

    const heroContent = document.createElement('div');
    heroContent.className = 'dash-hero-content';

    const heroIconBox = document.createElement('div');
    heroIconBox.className = 'dash-hero-icon';
    heroIconBox.appendChild(createIcon(heroMeta.icon, 'icon'));

    const heroText = document.createElement('div');
    heroText.className = 'dash-hero-text';

    const heroKicker = document.createElement('div');
    heroKicker.className = 'dash-hero-kicker';
    const heroHeading = document.createElement('div');
    heroHeading.className = 'dash-hero-heading';

    const heroBtn = document.createElement('button');
    heroBtn.type = 'button';
    heroBtn.className = 'dash-hero-cta';

    if (hasActiveSession) {
      const filled = (s.view.cells || []).filter((c) => c.value > 0).length;
      heroKicker.textContent = 'VÁN ĐANG CHƠI';
      heroHeading.textContent = `${heroMeta.label} • ${formatShortTime(s.view.elapsedSec || 0)} • ${filled}/81 ô`;
      heroBtn.textContent = 'Tiếp tục';
      heroBtn.addEventListener('click', onResumeCurrent);
    } else if (hasSaved) {
      heroKicker.textContent = 'VÁN DANG DỞ ĐÃ LƯU';
      const metaParts = [heroMeta.label];
      if (d.savedElapsedSec > 0) metaParts.push(formatShortTime(d.savedElapsedSec));
      if (d.savedFilledCells > 0) metaParts.push(`${d.savedFilledCells}/81 ô`);
      heroHeading.textContent = metaParts.join(' • ');
      heroBtn.textContent = 'Tiếp tục';
      heroBtn.addEventListener('click', onContinueGame);
    } else {
      heroKicker.textContent = 'CHƠI NHANH';
      heroHeading.textContent = `${heroMeta.label} — ${heroMeta.sub}`;
      heroBtn.textContent = 'Chơi ngay';
      heroBtn.addEventListener('click', () => onStartGame(heroMeta.id));
    }

    heroText.append(heroKicker, heroHeading);
    heroContent.append(heroIconBox, heroText);
    heroCard.append(heroContent, heroBtn);

    // --- Streak Card ---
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
    streakCap.textContent = streak.playedToday
      ? `Đã giữ chuỗi hôm nay (${streak.todayCount} ván)`
      : `Còn ${hoursLeftToday()} giờ để giữ chuỗi`;
    streakNumWrap.append(streakNum, streakCap);
    streakHero.append(flameWrap, streakNumWrap);

    const streakBadges = document.createElement('div');
    streakBadges.className = 'streak-badges';

    if ((streak.freezes || 0) > 0) {
      const freezePill = document.createElement('span');
      freezePill.className = 'streak-freeze-pill';
      freezePill.title = 'Thẻ bảo vệ chuỗi tự động giữ chuỗi nếu bỏ lỡ 1 ngày';
      freezePill.appendChild(createIcon('snowflake', 'icon icon-xs'));
      const fTxt = document.createElement('span');
      fTxt.textContent = `${streak.freezes} thẻ bảo vệ`;
      freezePill.appendChild(fTxt);
      streakBadges.appendChild(freezePill);
    }

    const bestPill = document.createElement('span');
    bestPill.className = 'streak-status';
    bestPill.textContent = `Kỷ lục: ${streak.bestStreak} ngày`;
    streakBadges.appendChild(bestPill);

    streakTop.append(streakHero, streakBadges);

    const weekBar = document.createElement('div');
    weekBar.className = 'streak-week';
    const weekDays = streak.weekDays?.length
      ? streak.weekDays
      : ['T2', 'T3', 'T4', 'T5', 'T6', 'T7', 'CN'].map((label) => ({
          label,
          count: 0,
          active: false,
          frozen: false,
          isToday: false,
        }));

    for (const day of weekDays) {
      const col = document.createElement('div');
      col.className =
        'streak-day' +
        (day.active ? ' is-active' : '') +
        (day.frozen ? ' is-frozen' : '') +
        (day.isToday ? ' is-today' : '');
      col.title = day.frozen
        ? `${day.label}: đã dùng thẻ bảo vệ chuỗi`
        : day.count > 0
          ? `${day.label}: ${day.count} ván thắng`
          : `${day.label}: chưa có ván`;

      const dot = document.createElement('span');
      dot.className = 'streak-day-dot';
      if (day.frozen) {
        dot.appendChild(createIcon('snowflake', 'streak-check-icon'));
      } else if (day.active) {
        dot.appendChild(createIcon('check', 'streak-check-icon'));
      }

      const lbl = document.createElement('span');
      lbl.className = 'streak-day-label';
      lbl.textContent = day.label;

      col.append(dot, lbl);
      weekBar.appendChild(col);
    }

    streakCard.append(streakTop, weekBar);
    topLeft.append(heroCard, streakCard);

    // --- Brain Power Card ---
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

    const curScore = curWeek.total ?? 0;
    const prevScore = lastWeek.total ?? 0;
    const diffScore = curScore - prevScore;
    const trendChar = diffScore >= 3 ? '▲' : diffScore <= -3 ? '▼' : '–';
    const trendCls = diffScore >= 3 ? 'is-up' : diffScore <= -3 ? 'is-down' : 'is-flat';

    const brainScoreRow = document.createElement('div');
    brainScoreRow.className = 'brain-card-score-row';
    const brainScoreVal = document.createElement('span');
    brainScoreVal.className = 'brain-card-score';
    brainScoreVal.textContent = String(curScore);
    const brainScoreMax = document.createElement('span');
    brainScoreMax.className = 'brain-card-max';
    brainScoreMax.textContent = '/100';
    const trendEl = document.createElement('span');
    trendEl.className = `brain-trend ${trendCls}`;
    trendEl.textContent = `${trendChar} ${diffScore > 0 ? `+${diffScore}` : diffScore}`;
    brainScoreRow.append(brainScoreVal, brainScoreMax, trendEl);

    brainInfo.append(brainHeading, brainRange, brainScoreRow);
    brainBody.append(brainInfo, createBrainRing(curScore, 86));

    // 4 thanh phụ gọn trên Dashboard
    const subBars = document.createElement('div');
    subBars.className = 'brain-sub-bars';
    for (const m of BRAIN_METRICS) {
      const val = metricValue(curWeek, m);
      const pct = Math.max(0, Math.min(100, (val / m.max) * 100));
      const row = document.createElement('div');
      row.className = 'brain-sub-row';
      const lbl = document.createElement('span');
      lbl.className = 'brain-sub-label';
      lbl.textContent = m.label;
      const track = document.createElement('div');
      track.className = 'brain-sub-track';
      const fill = document.createElement('div');
      fill.className = 'brain-sub-fill';
      fill.style.width = `${pct}%`;
      track.appendChild(fill);
      const num = document.createElement('span');
      num.className = 'brain-sub-val';
      num.textContent = `${val}/${m.max}`;
      row.append(lbl, track, num);
      subBars.appendChild(row);
    }

    const brainFoot = document.createElement('div');
    brainFoot.className = 'dash-card-foot';
    const lastWeekSpan = document.createElement('span');
    lastWeekSpan.textContent = `Tuần trước: ${prevScore}/100`;
    const reportBtn = document.createElement('button');
    reportBtn.type = 'button';
    reportBtn.className = 'dash-link-btn';
    reportBtn.textContent = 'Xem báo cáo →';
    reportBtn.addEventListener('click', () => onOpenBrainReport('current'));
    brainFoot.append(lastWeekSpan, reportBtn);

    brainCard.append(brainBody, subBars, brainFoot);
    topGrid.append(topLeft, brainCard);

    // 3. Lưới 6 cấp độ (3x2 desktop, 2x3 hẹp)
    const playSection = document.createElement('section');
    playSection.className = 'dash-levels-section';

    const playHeader = document.createElement('div');
    playHeader.className = 'play-card-header';
    const playTitle = document.createElement('h2');
    playTitle.className = 'play-card-title';
    playTitle.textContent = 'Bắt đầu ván mới';
    playHeader.appendChild(playTitle);

    const levelGrid = document.createElement('div');
    levelGrid.className = 'level-grid';

    for (const lv of LEVELS) {
      const ls = levelStats[lv.id] || {};
      const wins = ls.gamesWon || 0;
      const bestTime = ls.bestTimeSec || 0;
      const masteryPct = Math.min(100, Math.round((wins / lv.masteryTarget) * 100));

      const card = document.createElement('button');
      card.type = 'button';
      card.className = 'level-card';
      card.dataset.level = lv.id;
      card.addEventListener('click', () => onStartGame(lv.id));

      const cardTop = document.createElement('div');
      cardTop.className = 'level-card-top';

      const iconWrap = document.createElement('span');
      iconWrap.className = 'level-card-icon';
      iconWrap.appendChild(createIcon(lv.icon, 'icon'));

      const stars = document.createElement('span');
      stars.className = 'level-card-stars';
      stars.setAttribute('aria-label', `${lv.stars} sao`);
      stars.textContent = '★'.repeat(lv.stars);

      cardTop.append(iconWrap, stars);

      const name = document.createElement('div');
      name.className = 'level-card-name';
      name.textContent = lv.label;

      const sub = document.createElement('div');
      sub.className = 'level-card-sub';
      sub.textContent = lv.sub;

      const tech = document.createElement('div');
      tech.className = 'level-card-tech';
      tech.textContent = lv.tech;

      const metaRow = document.createElement('div');
      metaRow.className = 'level-card-meta';
      const bestEl = document.createElement('span');
      bestEl.textContent = `Kỷ lục: ${formatShortTime(bestTime)}`;
      const winsEl = document.createElement('span');
      winsEl.textContent = `${wins} thắng`;
      metaRow.append(bestEl, winsEl);

      const bar = document.createElement('div');
      bar.className = 'level-mastery-track';
      bar.title = `Thông thạo: ${masteryPct}%`;
      const fill = document.createElement('div');
      fill.className = 'level-mastery-fill';
      fill.style.width = `${masteryPct}%`;
      bar.appendChild(fill);

      card.append(cardTop, name, sub, tech, metaRow, bar);
      levelGrid.appendChild(card);
    }

    playSection.append(playHeader, levelGrid);

    // 4. Hàng cuối: Thành tựu (trái) + Thống kê nhanh (phải)
    const bottomGrid = document.createElement('div');
    bottomGrid.className = 'dash-bottom-grid';

    // --- Thành tựu preview ---
    const achCard = document.createElement('section');
    achCard.className = 'dash-card dash-ach-card';

    const achHead = document.createElement('div');
    achHead.className = 'play-card-header';
    const achTitle = document.createElement('h3');
    achTitle.className = 'play-card-title';
    const unlockedCount = d.achievementsUnlocked ?? 0;
    const totalAch = d.achievementsTotal ?? 0;
    achTitle.textContent = totalAch > 0 ? `Thành tựu (${unlockedCount}/${totalAch})` : 'Thành tựu';
    const achAllBtn = document.createElement('button');
    achAllBtn.type = 'button';
    achAllBtn.className = 'dash-link-btn';
    achAllBtn.textContent = 'Xem tất cả →';
    achAllBtn.addEventListener('click', () => onOpenAchievements && onOpenAchievements());
    achHead.append(achTitle, achAllBtn);

    const achBody = document.createElement('div');
    achBody.className = 'dash-ach-body';
    const recentAchs = d.recentAchievements || [];
    if (recentAchs.length > 0) {
      const badgesRow = document.createElement('div');
      badgesRow.className = 'dash-ach-badges';
      for (const a of recentAchs.slice(0, 3)) {
        const chip = document.createElement('div');
        chip.className = `dash-ach-chip tier-${a.tier || 'bronze'}`;
        chip.title = a.description || a.name;
        chip.appendChild(createIcon('award', 'icon icon-sm'));
        const nm = document.createElement('span');
        nm.textContent = a.name;
        chip.appendChild(nm);
        badgesRow.appendChild(chip);
      }
      achBody.appendChild(badgesRow);
    } else {
      const emptyAch = document.createElement('div');
      emptyAch.className = 'dash-ach-empty';
      emptyAch.textContent = 'Hoàn thành ván chơi để mở khóa huy hiệu đầu tiên.';
      achBody.appendChild(emptyAch);
    }

    if (d.nextAchievement) {
      const next = d.nextAchievement;
      const pct = next.target > 0 ? Math.min(100, Math.round((next.progress / next.target) * 100)) : 0;
      const nextBox = document.createElement('div');
      nextBox.className = 'dash-ach-next';
      const nextRow = document.createElement('div');
      nextRow.className = 'dash-ach-next-row';
      const nextLabel = document.createElement('span');
      nextLabel.textContent = `Sắp đạt: ${next.name}`;
      const nextProg = document.createElement('span');
      nextProg.textContent = `${next.progress}/${next.target}`;
      nextRow.append(nextLabel, nextProg);
      const track = document.createElement('div');
      track.className = 'brain-sub-track';
      const fill = document.createElement('div');
      fill.className = 'brain-sub-fill';
      fill.style.width = `${pct}%`;
      track.appendChild(fill);
      nextBox.append(nextRow, track);
      achBody.appendChild(nextBox);
    }

    achCard.append(achHead, achBody);

    // --- Thống kê nhanh ---
    const statsCard = document.createElement('section');
    statsCard.className = 'dash-card dash-stats-card';

    const statsHead = document.createElement('div');
    statsHead.className = 'play-card-header';
    const statsTitle = document.createElement('h3');
    statsTitle.className = 'play-card-title';
    statsTitle.textContent = 'Thống kê nhanh';
    const statsLink = document.createElement('button');
    statsLink.type = 'button';
    statsLink.className = 'dash-link-btn';
    statsLink.textContent = 'Chi tiết →';
    statsLink.addEventListener('click', onOpenStats);
    statsHead.append(statsTitle, statsLink);

    const totalPlayed = d.totalPlayed ?? 0;
    const totalWon = d.totalWon ?? 0;
    const winRate = totalPlayed > 0 ? `${Math.round((totalWon * 100) / totalPlayed)}%` : '0%';

    const kpis = document.createElement('div');
    kpis.className = 'dash-kpis';
    for (const k of [
      { label: 'Tổng ván', value: String(totalPlayed) },
      { label: 'Tỉ lệ thắng', value: winRate },
      { label: 'Thắng hoàn hảo', value: String(d.totalPerfect ?? 0) },
      { label: 'Điểm cao nhất', value: String(d.bestScore ?? 0) },
    ]) {
      const tile = document.createElement('button');
      tile.type = 'button';
      tile.className = 'dash-kpi';
      tile.addEventListener('click', onOpenStats);
      const v = document.createElement('div');
      v.className = 'dash-kpi-val';
      v.textContent = k.value;
      const l = document.createElement('div');
      l.className = 'dash-kpi-label';
      l.textContent = k.label;
      tile.append(v, l);
      kpis.appendChild(tile);
    }

    statsCard.append(statsHead, kpis);
    bottomGrid.append(achCard, statsCard);

    root.append(header, topGrid, playSection, bottomGrid);
  }

  state.subscribe(render);
  render(state);
}
