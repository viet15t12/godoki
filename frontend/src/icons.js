// icons.js — bộ biểu tượng SVG đơn sắc dùng currentColor và hình minh hoạ.
import pencilSvg from '../assets/icons/pencil.svg?raw';
import pencilSparkleSvg from '../assets/icons/pencil-sparkle.svg?raw';
import eraserSvg from '../assets/icons/eraser.svg?raw';
import undoSvg from '../assets/icons/undo.svg?raw';
import redoSvg from '../assets/icons/redo.svg?raw';
import lightbulbSvg from '../assets/icons/lightbulb.svg?raw';
import boltSvg from '../assets/icons/bolt.svg?raw';
import checkSvg from '../assets/icons/check.svg?raw';
import plusSvg from '../assets/icons/plus.svg?raw';
import settingsSvg from '../assets/icons/settings.svg?raw';
import chartSvg from '../assets/icons/chart.svg?raw';
import clockSvg from '../assets/icons/clock.svg?raw';
import mistakeSvg from '../assets/icons/mistake.svg?raw';
import trophySvg from '../assets/icons/trophy.svg?raw';
import starSvg from '../assets/icons/star.svg?raw';
import trophyHeroSvg from '../assets/icons/trophy-hero.svg?raw';
import emptyStatsSvg from '../assets/icons/empty-stats.svg?raw';
import snowflakeSvg from '../assets/icons/snowflake.svg?raw';
import christmasTreeSvg from '../assets/icons/christmas-tree.svg?raw';
import brainSvg from '../assets/icons/brain.svg?raw';
import flameSvg from '../assets/icons/flame.svg?raw';
import homeSvg from '../assets/icons/home.svg?raw';
import infoSvg from '../assets/icons/info.svg?raw';
import arrowLeftSvg from '../assets/icons/arrow-left.svg?raw';
import lvEasySvg from '../assets/icons/lv-easy.svg?raw';
import lvMediumSvg from '../assets/icons/lv-medium.svg?raw';
import lvHardSvg from '../assets/icons/lv-hard.svg?raw';
import lvExpertSvg from '../assets/icons/lv-expert.svg?raw';
import lvMasterSvg from '../assets/icons/lv-master.svg?raw';
import lvExtremeSvg from '../assets/icons/lv-extreme.svg?raw';
import awardSvg from '../assets/icons/award.svg?raw';
import volumeOnSvg from '../assets/icons/volume-on.svg?raw';
import volumeOffSvg from '../assets/icons/volume-off.svg?raw';

const ICONS = {
  pencil: pencilSvg,
  'pencil-sparkle': pencilSparkleSvg,
  eraser: eraserSvg,
  undo: undoSvg,
  redo: redoSvg,
  lightbulb: lightbulbSvg,
  bolt: boltSvg,
  check: checkSvg,
  plus: plusSvg,
  settings: settingsSvg,
  chart: chartSvg,
  clock: clockSvg,
  mistake: mistakeSvg,
  trophy: trophySvg,
  star: starSvg,
  'trophy-hero': trophyHeroSvg,
  'empty-stats': emptyStatsSvg,
  snowflake: snowflakeSvg,
  'christmas-tree': christmasTreeSvg,
  brain: brainSvg,
  flame: flameSvg,
  home: homeSvg,
  info: infoSvg,
  'arrow-left': arrowLeftSvg,
  'lv-easy': lvEasySvg,
  'lv-medium': lvMediumSvg,
  'lv-hard': lvHardSvg,
  'lv-expert': lvExpertSvg,
  'lv-master': lvMasterSvg,
  'lv-extreme': lvExtremeSvg,
  award: awardSvg,
  'volume-on': volumeOnSvg,
  'volume-off': volumeOffSvg,
};

const parser = new DOMParser();

/**
 * Tạo phần tử SVG an toàn từ bộ icon tĩnh (không dùng innerHTML).
 */
export function createIcon(name, className = 'icon') {
  const raw = ICONS[name];
  if (!raw) {
    const fallback = document.createElement('span');
    fallback.className = className;
    return fallback;
  }
  const doc = parser.parseFromString(raw, 'image/svg+xml');
  const svg = document.importNode(doc.documentElement, true);
  if (className) {
    svg.classList.add(...className.split(' ').filter(Boolean));
  }
  return svg;
}

const SVG_NS = 'http://www.w3.org/2000/svg';

function svgEl(tag, attrs = {}) {
  const el = document.createElementNS(SVG_NS, tag);
  for (const [k, v] of Object.entries(attrs)) {
    el.setAttribute(k, String(v));
  }
  return el;
}

/**
 * Vẽ SVG bàn cờ thu nhỏ cho từng theme bằng đúng bảng màu của theme đó.
 */
export function createThemePreviewSvg(themeId) {
  const svg = svgEl('svg', {
    viewBox: '0 0 72 54',
    class: 'theme-preview-svg',
    'aria-hidden': 'true',
  });
  // Gán data-theme trực tiếp lên SVG để nó tự lấy đúng biến CSS của theme tương ứng!
  svg.dataset.theme = themeId;

  // Nền cửa sổ
  svg.appendChild(svgEl('rect', { x: 0, y: 0, width: 72, height: 54, rx: 6, fill: 'var(--bg)' }));

  // Bàn cờ 3x3 thu nhỏ bên trái (36x36 tại x=6, y=9)
  const bx = 6;
  const by = 9;
  const size = 36;
  const cell = size / 3;
  const isMonoDark = themeId === 'mono-dark';
  const bSurface = isMonoDark ? '#ffffff' : 'var(--surface)';
  const bSurfaceAlt = isMonoDark ? '#f1f3f6' : 'var(--surface-alt)';
  const bLineStrong = isMonoDark ? '#09090b' : 'var(--grid-line-strong)';
  const bHighlight = isMonoDark ? 'rgba(15, 23, 42, 0.09)' : 'var(--highlight)';
  const bSelected = isMonoDark ? 'rgba(29, 78, 216, 0.34)' : 'var(--hl-selected)';
  const bText = isMonoDark ? '#09090b' : 'var(--text)';
  const bTextUser = isMonoDark ? '#1d4ed8' : 'var(--text-user)';
  const bError = isMonoDark ? '#dc2626' : 'var(--error)';

  svg.appendChild(
    svgEl('rect', {
      x: bx,
      y: by,
      width: size,
      height: size,
      rx: 3,
      fill: bSurface,
      stroke: bLineStrong,
      'stroke-width': 1.2,
    })
  );

  // Ô nền xen kẽ (--surface-alt)
  for (let r = 0; r < 3; r++) {
    for (let c = 0; c < 3; c++) {
      if ((r + c) % 2 === 1) {
        svg.appendChild(
          svgEl('rect', {
            x: bx + c * cell + 0.5,
            y: by + r * cell + 0.5,
            width: cell - 1,
            height: cell - 1,
            fill: bSurfaceAlt,
          })
        );
      }
    }
  }

  // Ô highlight vùng & ô đang chọn
  svg.appendChild(
    svgEl('rect', {
      x: bx + cell,
      y: by,
      width: cell,
      height: size,
      fill: bHighlight,
    })
  );
  svg.appendChild(
    svgEl('rect', {
      x: bx + cell,
      y: by + cell,
      width: cell,
      height: cell,
      fill: bSelected,
    })
  );

  // Đường kẻ lưới
  for (let i = 1; i < 3; i++) {
    svg.appendChild(
      svgEl('line', {
        x1: bx + i * cell,
        y1: by,
        x2: bx + i * cell,
        y2: by + size,
        stroke: bLineStrong,
        'stroke-width': 1,
      })
    );
    svg.appendChild(
      svgEl('line', {
        x1: bx,
        y1: by + i * cell,
        x2: bx + size,
        y2: by + i * cell,
        stroke: bLineStrong,
        'stroke-width': 1,
      })
    );
  }

  // Chấm tượng trưng số đề (--text), số người chơi (--text-user), số lỗi (--error)
  svg.appendChild(svgEl('circle', { cx: bx + 6, cy: by + 6, r: 2.3, fill: bText }));
  svg.appendChild(svgEl('circle', { cx: bx + 30, cy: by + 6, r: 2.3, fill: bText }));
  svg.appendChild(svgEl('circle', { cx: bx + 18, cy: by + 18, r: 2.5, fill: bTextUser }));
  svg.appendChild(svgEl('circle', { cx: bx + 6, cy: by + 30, r: 2.3, fill: bTextUser }));
  svg.appendChild(svgEl('circle', { cx: bx + 30, cy: by + 30, r: 2.1, fill: bError }));

  // Cụm nút thu nhỏ bên phải
  svg.appendChild(
    svgEl('rect', {
      x: 47,
      y: 9,
      width: 19,
      height: 8,
      rx: 2.5,
      fill: 'var(--accent)',
    })
  );
  svg.appendChild(
    svgEl('rect', {
      x: 47,
      y: 20,
      width: 19,
      height: 7,
      rx: 2,
      fill: 'var(--surface)',
      stroke: 'var(--grid-line)',
      'stroke-width': 0.8,
    })
  );
  svg.appendChild(
    svgEl('rect', {
      x: 47,
      y: 30,
      width: 19,
      height: 15,
      rx: 2.5,
      fill: 'var(--surface)',
      stroke: 'var(--grid-line)',
      'stroke-width': 0.8,
    })
  );

  // Trang trí bông tuyết nhỏ cho theme Winter Noel
  if (themeId === 'winter') {
    const drawMiniFlake = (cx, cy, r) => {
      const g = svgEl('g', {
        stroke: '#e0f2fe',
        'stroke-width': 0.9,
        'stroke-linecap': 'round',
        opacity: 0.9,
      });
      const dx = r * 0.866;
      const dy = r * 0.5;
      g.appendChild(svgEl('line', { x1: cx, y1: cy - r, x2: cx, y2: cy + r }));
      g.appendChild(svgEl('line', { x1: cx - dx, y1: cy - dy, x2: cx + dx, y2: cy + dy }));
      g.appendChild(svgEl('line', { x1: cx + dx, y1: cy - dy, x2: cx - dx, y2: cy + dy }));
      svg.appendChild(g);
    };
    drawMiniFlake(56.5, 37.5, 3.8);
    drawMiniFlake(10, 4.5, 2.2);
    svg.appendChild(svgEl('circle', { cx: 34, cy: 4.5, r: 1.1, fill: '#ffffff', opacity: 0.85 }));
    svg.appendChild(svgEl('circle', { cx: 64, cy: 4.8, r: 1.3, fill: '#bae6fd', opacity: 0.9 }));
    svg.appendChild(svgEl('circle', { cx: 44, cy: 49, r: 1.2, fill: '#ffffff', opacity: 0.75 }));
  }

  // Trang trí cây thông Noel & ông già Noel thu nhỏ cho theme Winter Noel v2
  if (themeId === 'winter-v2') {
    // Cây thông Noel thu nhỏ
    svg.appendChild(svgEl('polygon', { points: '52.5,31.5 48.2,37.8 56.8,37.8', fill: '#146b3a' }));
    svg.appendChild(svgEl('polygon', { points: '52.5,35.2 47.4,41.8 57.6,41.8', fill: '#1b7a46' }));
    svg.appendChild(svgEl('rect', { x: 51.6, y: 41.8, width: 1.8, height: 2.4, fill: '#7c4a21' }));
    svg.appendChild(svgEl('circle', { cx: 52.5, cy: 31.2, r: 1.2, fill: '#f59e0b' }));
    svg.appendChild(svgEl('circle', { cx: 51.4, cy: 37.2, r: 0.9, fill: '#dc2626' }));
    svg.appendChild(svgEl('circle', { cx: 54.0, cy: 39.6, r: 0.9, fill: '#f59e0b' }));

    // Ông già Noel thu nhỏ
    svg.appendChild(svgEl('circle', { cx: 61.5, cy: 37.8, r: 2.6, fill: '#fde2c4' }));
    svg.appendChild(svgEl('path', { d: 'M58.9,38.4 C58.9,41.6 64.1,41.6 64.1,38.4 Z', fill: '#ffffff' }));
    svg.appendChild(svgEl('polygon', { points: '58.6,36.2 61.5,31.6 64.4,36.2', fill: '#c81d25' }));
    svg.appendChild(svgEl('rect', { x: 58.4, y: 35.6, width: 6.2, height: 1.3, rx: 0.6, fill: '#ffffff' }));
    svg.appendChild(svgEl('circle', { cx: 61.5, cy: 31.4, r: 1.1, fill: '#ffffff' }));
  }

  return svg;
}

