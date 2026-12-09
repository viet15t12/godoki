// achievements.js — trang Thành tựu có lọc đa tag, lọc theo bậc, và thông báo toast mở khóa.
import { createIcon } from './icons.js';

export const ACH_TAGS = [
  { id: 'streak', label: '#streak • Chuỗi', color: '#FB923C' },
  { id: 'speed', label: '#speed • Tốc độ', color: '#FACC15' },
  { id: 'accuracy', label: '#accuracy • Chính xác', color: '#4ADE80' },
  { id: 'level', label: '#level • Cấp độ', color: '#38BDF8' },
  { id: 'skill', label: '#skill • Kỹ thuật', color: '#A78BFA' },
  { id: 'volume', label: '#volume • Số lượng', color: '#38BDF8' },
  { id: 'brain', label: '#brain • Trí não', color: '#2DD4BF' },
  { id: 'secret', label: '#secret • Bí mật', color: '#94A3B8' },
];

const TIERS = [
  { id: 'all', label: 'Mọi bậc' },
  { id: 'bronze', label: 'Đồng' },
  { id: 'silver', label: 'Bạc' },
  { id: 'gold', label: 'Vàng' },
  { id: 'platinum', label: 'Bạch kim' },
];

const TIER_LABELS = {
  bronze: 'Đồng',
  silver: 'Bạc',
  gold: 'Vàng',
  platinum: 'Bạch kim',
};

function tagMeta(id) {
  return ACH_TAGS.find((t) => t.id === id) || { id, label: `#${id}`, color: '#94A3B8' };
}

function formatUnlockedDate(iso) {
  if (!iso) return '';
  const d = new Date(iso);
  if (Number.isNaN(d.getTime())) return iso;
  return d.toLocaleDateString('vi-VN', {
    day: '2-digit',
    month: '2-digit',
    year: 'numeric',
  });
}

/**
 * Hiển thị lần lượt các toast mở khóa thành tựu ở góc dưới phải (cách nhau 400ms, hiển thị 3s).
 */
export function showAchievementToasts(items = []) {
  if (!Array.isArray(items) || items.length === 0) return;

  let container = document.getElementById('ach-toast-container');
  if (!container) {
    container = document.createElement('div');
    container.id = 'ach-toast-container';
    container.className = 'ach-toast-container';
    container.setAttribute('aria-live', 'polite');
    document.body.appendChild(container);
  }

  items.forEach((a, index) => {
    setTimeout(() => {
      const toast = document.createElement('div');
      toast.className = `ach-toast tier-${a.tier || 'bronze'}`;

      const badge = document.createElement('span');
      badge.className = 'ach-toast-badge';
      badge.appendChild(createIcon('award', 'icon'));

      const body = document.createElement('div');
      body.className = 'ach-toast-body';
      const kicker = document.createElement('div');
      kicker.className = 'ach-toast-kicker';
      kicker.textContent = `Mở khóa thành tựu • ${TIER_LABELS[a.tier] || a.tier}`;
      const title = document.createElement('div');
      title.className = 'ach-toast-title';
      title.textContent = a.name;
      body.append(kicker, title);

      toast.append(badge, body);
      container.appendChild(toast);

      setTimeout(() => {
        toast.classList.add('is-leaving');
        setTimeout(() => toast.remove(), 260);
      }, 3000);
    }, index * 400);
  });
}

/**
 * Vẽ modal trang Thành tựu với bộ lọc đa tag, lọc bậc và chi tiết từng huy hiệu.
 */
export function renderAchievementsModal({ items = [], onClose }) {
  const selectedTags = new Set();
  let selectedTier = 'all';
  let focusedItem = null;

  const modal = document.createElement('div');
  modal.className = 'modal ach-modal';
  modal.setAttribute('role', 'dialog');
  modal.setAttribute('aria-modal', 'true');
  modal.setAttribute('aria-label', 'Thành tựu');

  function render() {
    modal.textContent = '';

    const total = items.length;
    const unlockedCount = items.filter((a) => a.unlocked).length;
    const pct = total > 0 ? Math.round((unlockedCount * 100) / total) : 0;

    // Header
    const header = document.createElement('div');
    header.className = 'ach-header';

    const titleWrap = document.createElement('div');
    titleWrap.className = 'ach-title-wrap';
    const h2 = document.createElement('h2');
    h2.appendChild(createIcon('award', 'icon'));
    const h2Text = document.createElement('span');
    h2Text.textContent = `Thành tựu (${unlockedCount}/${total})`;
    h2.appendChild(h2Text);
    titleWrap.appendChild(h2);

    const closeBtn = document.createElement('button');
    closeBtn.type = 'button';
    closeBtn.className = 'topbar-btn';
    closeBtn.textContent = 'Đóng';
    closeBtn.addEventListener('click', onClose);

    header.append(titleWrap, closeBtn);

    // Thanh tổng tiến độ
    const progressWrap = document.createElement('div');
    progressWrap.className = 'ach-total-bar';
    const progressTrack = document.createElement('div');
    progressTrack.className = 'brain-sub-track';
    const progressFill = document.createElement('div');
    progressFill.className = 'brain-sub-fill';
    progressFill.style.width = `${pct}%`;
    progressTrack.appendChild(progressFill);
    const progressLabel = document.createElement('span');
    progressLabel.className = 'ach-total-pct';
    progressLabel.textContent = `${pct}%`;
    progressWrap.append(progressTrack, progressLabel);

    // Bộ lọc Tag (multi-select chip)
    const tagRow = document.createElement('div');
    tagRow.className = 'ach-tag-filters';
    for (const tag of ACH_TAGS) {
      const chip = document.createElement('button');
      chip.type = 'button';
      const active = selectedTags.has(tag.id);
      chip.className = 'ach-tag-chip' + (active ? ' is-active' : '');
      chip.style.setProperty('--tag-c', tag.color);
      chip.textContent = tag.label;
      chip.addEventListener('click', () => {
        if (selectedTags.has(tag.id)) selectedTags.delete(tag.id);
        else selectedTags.add(tag.id);
        render();
      });
      tagRow.appendChild(chip);
    }

    // Bộ lọc Bậc
    const tierRow = document.createElement('div');
    tierRow.className = 'ach-tier-filters';
    for (const tier of TIERS) {
      const btn = document.createElement('button');
      btn.type = 'button';
      btn.className = 'ach-tier-btn' + (selectedTier === tier.id ? ' is-active' : '');
      btn.textContent = tier.label;
      btn.addEventListener('click', () => {
        selectedTier = tier.id;
        render();
      });
      tierRow.appendChild(btn);
    }

    // Lọc danh sách
    const filtered = items.filter((a) => {
      if (selectedTags.size > 0 && !selectedTags.has(a.tag)) return false;
      if (selectedTier !== 'all' && a.tier !== selectedTier) return false;
      return true;
    });

    // Lưới huy hiệu
    const grid = document.createElement('div');
    grid.className = 'ach-grid';
    for (const a of filtered) {
      const card = document.createElement('button');
      card.type = 'button';
      card.className =
        `ach-item tier-${a.tier || 'bronze'}` + (a.unlocked ? ' is-unlocked' : ' is-locked');
      card.addEventListener('click', () => {
        focusedItem = a;
        render();
      });

      const top = document.createElement('div');
      top.className = 'ach-item-top';

      const iconWrap = document.createElement('span');
      iconWrap.className = 'ach-item-icon';
      iconWrap.appendChild(createIcon('award', 'icon icon-sm'));

      const tagPill = document.createElement('span');
      tagPill.className = 'ach-item-tag';
      const tm = tagMeta(a.tag);
      tagPill.style.color = tm.color;
      tagPill.textContent = `#${a.tag}`;

      top.append(iconWrap, tagPill);

      const name = document.createElement('div');
      name.className = 'ach-item-name';
      name.textContent = a.name;

      const desc = document.createElement('div');
      desc.className = 'ach-item-desc';
      desc.textContent = a.description;

      const foot = document.createElement('div');
      foot.className = 'ach-item-foot';
      if (a.unlocked) {
        foot.textContent = `Đã mở • ${formatUnlockedDate(a.unlockedAt)}`;
      } else {
        const ratio = a.target > 0 ? Math.min(100, Math.round((a.progress / a.target) * 100)) : 0;
        const bar = document.createElement('div');
        bar.className = 'brain-sub-track';
        const fill = document.createElement('div');
        fill.className = 'brain-sub-fill';
        fill.style.width = `${ratio}%`;
        bar.appendChild(fill);
        const cnt = document.createElement('span');
        cnt.className = 'ach-item-prog';
        cnt.textContent = a.hidden ? 'Bí mật' : `${Math.min(a.progress, a.target)}/${a.target}`;
        foot.append(bar, cnt);
      }

      card.append(top, name, desc, foot);
      grid.appendChild(card);
    }

    modal.append(header, progressWrap, tagRow, tierRow, grid);

    // Thanh chi tiết nhanh khi bấm vào 1 huy hiệu
    if (focusedItem) {
      const detail = document.createElement('div');
      detail.className = `ach-detail tier-${focusedItem.tier || 'bronze'}`;
      const dTitle = document.createElement('div');
      dTitle.className = 'ach-detail-title';
      dTitle.textContent = `${focusedItem.name} (${TIER_LABELS[focusedItem.tier] || focusedItem.tier} • #${focusedItem.tag})`;
      const dDesc = document.createElement('div');
      dDesc.className = 'ach-detail-desc';
      dDesc.textContent = focusedItem.unlocked
        ? `${focusedItem.description} — Mở khóa ngày ${formatUnlockedDate(focusedItem.unlockedAt)}.`
        : `${focusedItem.description} — Tiến độ: ${Math.min(focusedItem.progress, focusedItem.target)}/${focusedItem.target}.`;
      detail.append(dTitle, dDesc);
      modal.appendChild(detail);
    }
  }

  render();
  return modal;
}

