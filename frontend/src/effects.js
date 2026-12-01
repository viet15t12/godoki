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
  const theme = state.settings?.theme;
  const colors =
    theme === 'winter-v2'
      ? ['#ffffff', '#c81d25', '#146b3a', '#fbbf24', '#ef4444']
      : theme === 'winter'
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
let noelV2DecorLayer = null;

const SVG_NS = 'http://www.w3.org/2000/svg';

function svgNode(tag, attrs = {}) {
  const el = document.createElementNS(SVG_NS, tag);
  for (const [k, v] of Object.entries(attrs)) {
    el.setAttribute(k, String(v));
  }
  return el;
}

function createChristmasTreeSvg() {
  const svg = svgNode('svg', {
    viewBox: '0 0 96 116',
    class: 'noel-decor noel-decor-tree',
    'aria-hidden': 'true',
  });
  // Bóng tuyết dưới gốc
  svg.appendChild(svgNode('ellipse', { cx: 48, cy: 109, rx: 32, ry: 5, fill: '#dceee0' }));
  // Thân cây
  svg.appendChild(svgNode('rect', { x: 41, y: 90, width: 14, height: 18, rx: 3, fill: '#7c4a21' }));
  // 3 tầng tán lá thông xanh
  svg.appendChild(svgNode('polygon', { points: '48,46 14,94 82,94', fill: '#146b3a' }));
  svg.appendChild(svgNode('polygon', { points: '48,28 20,70 76,70', fill: '#198247' }));
  svg.appendChild(svgNode('polygon', { points: '48,14 28,46 68,46', fill: '#229954' }));
  // Dải ruy-băng vàng
  svg.appendChild(
    svgNode('path', {
      d: 'M30,44 Q48,52 64,42 M22,68 Q48,78 72,64 M17,91 Q48,99 78,86',
      fill: 'none',
      stroke: '#fde68a',
      'stroke-width': 2.2,
      'stroke-linecap': 'round',
      opacity: 0.9,
    })
  );
  // Ngôi sao vàng đỉnh cây
  svg.appendChild(
    svgNode('polygon', {
      points: '48,2 51,9 58.5,9.5 52.8,14 54.6,21.5 48,17.5 41.4,21.5 43.2,14 37.5,9.5 45,9',
      fill: '#f59e0b',
    })
  );
  // Quả châu đỏ / trắng / vàng
  const ornaments = [
    { cx: 42, cy: 36, r: 3.4, fill: '#dc2626' },
    { cx: 56, cy: 38, r: 3, fill: '#ffffff' },
    { cx: 36, cy: 58, r: 3.8, fill: '#f59e0b' },
    { cx: 52, cy: 55, r: 3.6, fill: '#dc2626' },
    { cx: 63, cy: 61, r: 3.2, fill: '#ffffff' },
    { cx: 30, cy: 81, r: 4, fill: '#dc2626' },
    { cx: 48, cy: 79, r: 3.8, fill: '#ffffff' },
    { cx: 66, cy: 82, r: 4, fill: '#f59e0b' },
  ];
  for (const o of ornaments) {
    svg.appendChild(svgNode('circle', o));
  }
  return svg;
}

function createSantaSvg() {
  const svg = svgNode('svg', {
    viewBox: '0 0 96 112',
    class: 'noel-decor noel-decor-santa',
    'aria-hidden': 'true',
  });
  // Bóng tuyết
  svg.appendChild(svgNode('ellipse', { cx: 48, cy: 105, rx: 32, ry: 5, fill: '#dceee0' }));
  // Áo choàng đỏ ông già Noel
  svg.appendChild(svgNode('path', { d: 'M18,104 C18,74 30,66 48,66 C66,66 78,74 78,104 Z', fill: '#c81d25' }));
  // Nẹp trắng & thắt lưng đen khoá vàng
  svg.appendChild(svgNode('rect', { x: 43, y: 68, width: 10, height: 36, fill: '#ffffff' }));
  svg.appendChild(svgNode('rect', { x: 20, y: 85, width: 56, height: 8, rx: 2, fill: '#18181b' }));
  svg.appendChild(
    svgNode('rect', {
      x: 42,
      y: 83.5,
      width: 12,
      height: 11,
      rx: 2,
      fill: 'none',
      stroke: '#f59e0b',
      'stroke-width': 2.6,
    })
  );
  // Khuôn mặt & má hồng
  svg.appendChild(svgNode('circle', { cx: 48, cy: 48, r: 19, fill: '#fde2c4' }));
  svg.appendChild(svgNode('circle', { cx: 37, cy: 52, r: 3.8, fill: '#f87171', opacity: 0.45 }));
  svg.appendChild(svgNode('circle', { cx: 59, cy: 52, r: 3.8, fill: '#f87171', opacity: 0.45 }));
  // Chòm râu trắng bồng bềnh
  svg.appendChild(
    svgNode('path', {
      d: 'M29,51 C28,74 40,81 48,81 C56,81 68,74 67,51 C62,56 55,55 48,55 C41,55 34,56 29,51 Z',
      fill: '#ffffff',
    })
  );
  // Mắt & mũi đỏ
  svg.appendChild(svgNode('circle', { cx: 41, cy: 45, r: 2.3, fill: '#1f2937' }));
  svg.appendChild(svgNode('circle', { cx: 55, cy: 45, r: 2.3, fill: '#1f2937' }));
  svg.appendChild(svgNode('circle', { cx: 48, cy: 50, r: 3.2, fill: '#dc2626' }));
  // Ria mép trắng
  svg.appendChild(
    svgNode('path', {
      d: 'M48,54 C42,52 36,54 34,58 C39,60 44,59 48,56 C52,59 57,60 62,58 C60,54 54,52 48,54 Z',
      fill: '#f8fafc',
      stroke: '#e2e8f0',
      'stroke-width': 0.8,
    })
  );
  // Mũ đỏ ông già Noel
  svg.appendChild(svgNode('path', { d: 'M27,36 C32,12 58,8 73,26 C64,28 58,31 69,36 Z', fill: '#c81d25' }));
  // Viền bông trắng & quả bông đỉnh mũ
  svg.appendChild(svgNode('rect', { x: 25, y: 31, width: 46, height: 9, rx: 4.5, fill: '#ffffff' }));
  svg.appendChild(svgNode('circle', { cx: 74, cy: 27, r: 6, fill: '#ffffff' }));
  return svg;
}

/**
 * Bật/tắt hiệu ứng tuyết rơi Noel cho theme 'winter' / 'winter-v2' và trang trí cây thông + ông già Noel.
 */
export function syncThemeEffects() {
  const theme = state.settings?.theme;
  const isWinterV2 = theme === 'winter-v2';

  if (isWinterV2) {
    if (!noelV2DecorLayer) {
      const decor = document.createElement('div');
      decor.id = 'winter-v2-decor-layer';
      decor.setAttribute('aria-hidden', 'true');
      decor.append(createChristmasTreeSvg(), createSantaSvg());
      document.body.appendChild(decor);
      noelV2DecorLayer = decor;
    }
  } else if (noelV2DecorLayer) {
    noelV2DecorLayer.remove();
    noelV2DecorLayer = null;
  }

  const shouldSnow = (theme === 'winter' || isWinterV2) && animationsEnabled();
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
