// effects.js — hoạt ảnh và hiệu ứng (giai đoạn 7).
// Mỗi hàm chỉ làm hiệu ứng, KHÔNG đổi state hay gọi Go.
// Tôn trọng state.settings.animations và prefers-reduced-motion.
import { state } from './state.js';
import { createIcon } from './icons.js';

function animationsEnabled() {
  if (!state.settings?.animations) return false;
  if (window.matchMedia?.('(prefers-reduced-motion: reduce)').matches) return false;
  return true;
}

export function floatScore(cellEl, text) {
  if (!animationsEnabled() || !cellEl || !text) return;
  const rect = cellEl.getBoundingClientRect();
  const el = document.createElement('span');
  el.className = 'float-score';
  el.textContent = text;
  el.style.left = `${rect.left + rect.width / 2}px`;
  el.style.top = `${rect.top + rect.height / 2}px`;
  document.body.appendChild(el);

  const anim = el.animate(
    [
      { transform: 'translate(-50%, -20%) scale(0.9)', opacity: 1 },
      { transform: 'translate(-50%, -140%) scale(1.05)', opacity: 0 },
    ],
    { duration: 650, easing: 'cubic-bezier(0.22, 1, 0.36, 1)', fill: 'forwards' }
  );
  anim.onfinish = () => el.remove();
}

export function rippleUnit(cellEls) {
  if (!animationsEnabled() || !cellEls?.length) return;
  cellEls.forEach((el, idx) => {
    if (!el) return;
    el.animate(
      [
        { transform: 'scale(1)', opacity: 1 },
        { transform: 'scale(1.06)', opacity: 0.85 },
        { transform: 'scale(1)', opacity: 1 },
      ],
      { duration: 320, delay: idx * 28, easing: 'ease-out' }
    );
  });
}

export function confetti(large = false) {
  if (!animationsEnabled()) return;
  const colors =
    state.settings?.theme === 'winter'
      ? ['#ffffff', '#7dd3fc', '#ef4444', '#22c55e', '#fbbf24']
      : ['#6c8cff', '#7fb2ff', '#4cd964', '#ffd166', '#ff6b6b'];
  const count = large ? 42 : 22;
  const container = document.createElement('div');
  container.className = 'confetti-layer';
  document.body.appendChild(container);

  let remaining = count;
  for (let i = 0; i < count; i++) {
    const piece = document.createElement('span');
    piece.className = 'confetti-piece';
    piece.style.background = colors[i % colors.length];
    piece.style.left = `${Math.random() * 100}vw`;
    piece.style.top = `${-10 - Math.random() * 20}px`;
    container.appendChild(piece);

    const dx = (Math.random() - 0.5) * 180;
    const dy = (large ? 80 : 55) + Math.random() * 30;
    const rot = (Math.random() - 0.5) * 540;
    const anim = piece.animate(
      [
        { transform: 'translate(0, 0) rotate(0deg)', opacity: 1 },
        { transform: `translate(${dx}px, ${dy}vh) rotate(${rot}deg)`, opacity: 0 },
      ],
      {
        duration: 700 + Math.random() * 200,
        delay: Math.random() * 150,
        easing: 'cubic-bezier(0.25, 0.8, 0.4, 1)',
        fill: 'forwards',
      }
    );
    anim.onfinish = () => {
      remaining--;
      if (remaining === 0) container.remove();
    };
  }
}

export function shakeCell(cellEl) {
  if (!animationsEnabled() || !cellEl) return;
  cellEl.animate(
    [
      { transform: 'translateX(0)' },
      { transform: 'translateX(-4px)' },
      { transform: 'translateX(4px)' },
      { transform: 'translateX(-3px)' },
      { transform: 'translateX(3px)' },
      { transform: 'translateX(0)' },
    ],
    { duration: 260, easing: 'ease-in-out' }
  );
}

let snowLayer = null;

/**
 * Bật/tắt hiệu ứng tuyết rơi Noel cho theme 'winter' (tôn trọng cài đặt hoạt ảnh).
 */
export function syncThemeEffects() {
  const shouldSnow = state.settings?.theme === 'winter' && animationsEnabled();
  if (!shouldSnow) {
    if (snowLayer) {
      snowLayer.remove();
      snowLayer = null;
    }
    return;
  }
  if (snowLayer) return;

  const layer = document.createElement('div');
  layer.id = 'winter-snow-layer';
  layer.setAttribute('aria-hidden', 'true');

  const count = 28;
  for (let i = 0; i < count; i++) {
    const flake = document.createElement('div');
    const isIcon = i % 3 !== 0; // 2/3 là bông tuyết SVG Noel, 1/3 là hạt tuyết tròn
    flake.className = isIcon ? 'snowflake snowflake-icon' : 'snowflake snowflake-dot';

    const size = isIcon ? 11 + (i % 5) * 3 : 3.5 + (i % 4) * 1.4;
    const left = ((i * 37) % 100) + Math.random() * 2.5;
    const fallDur = 8 + (i % 7) * 1.8 + Math.random() * 2;
    const swayDur = 3.2 + (i % 4) * 1.1;
    const delay = -Math.random() * fallDur;
    const drift = (i % 2 === 0 ? 1 : -1) * (16 + (i % 4) * 10);
    const opacity = isIcon ? 0.32 + (i % 4) * 0.14 : 0.35 + (i % 3) * 0.18;

    flake.style.left = `${Math.min(left, 99)}%`;
    flake.style.width = `${size}px`;
    flake.style.height = `${size}px`;
    flake.style.setProperty('--fall-dur', `${fallDur.toFixed(2)}s`);
    flake.style.setProperty('--sway-dur', `${swayDur.toFixed(2)}s`);
    flake.style.setProperty('--delay', `${delay.toFixed(2)}s`);
    flake.style.setProperty('--drift', `${drift}px`);
    flake.style.setProperty('--flake-opacity', opacity.toFixed(2));

    if (isIcon) {
      const inner = document.createElement('span');
      inner.className = 'snowflake-spin';
      inner.style.setProperty('--spin-dur', `${(6 + (i % 5) * 2.2).toFixed(1)}s`);
      inner.appendChild(createIcon('snowflake', 'snowflake-svg'));
      flake.appendChild(inner);
    }

    layer.appendChild(flake);
  }

  document.body.appendChild(layer);
  snowLayer = layer;
}
