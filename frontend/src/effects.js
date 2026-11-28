// effects.js — hoạt ảnh và hiệu ứng (giai đoạn 7).
// Mỗi hàm chỉ làm hiệu ứng, KHÔNG đổi state hay gọi Go.
// Tôn trọng state.settings.animations và prefers-reduced-motion.
import { state } from './state.js';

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
  const colors = ['#6c8cff', '#7fb2ff', '#4cd964', '#ffd166', '#ff6b6b'];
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
