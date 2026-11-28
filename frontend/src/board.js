// board.js — vẽ bảng 9x9 và xử lý chuột.
import { state } from './state.js';

export function mountBoard(root) {
  root.textContent = '';
  root.setAttribute('role', 'grid');
  root.setAttribute('aria-label', 'Bảng Sudoku');

  const cellEls = [];
  let prevSelected = -1;
  let prevCells = null;

  for (let i = 0; i < 81; i++) {
    const row = Math.floor(i / 9);
    const col = i % 9;
    const btn = document.createElement('button');
    btn.type = 'button';
    btn.className = 'cell';
    if (col === 2 || col === 5) btn.classList.add('box-right');
    if (row === 2 || row === 5) btn.classList.add('box-bottom');

    btn.setAttribute('role', 'gridcell');
    btn.setAttribute('aria-selected', 'false');
    btn.setAttribute('aria-label', `Hàng ${row + 1} cột ${col + 1}, trống`);
    btn.dataset.idx = String(i);

    btn.addEventListener('click', () => {
      state.set({ selected: i });
    });

    root.appendChild(btn);
    cellEls.push(btn);
  }

  function updateCell(idx, cell, isSelected) {
    const el = cellEls[idx];
    const row = Math.floor(idx / 9) + 1;
    const col = (idx % 9) + 1;

    el.textContent = cell.value ? String(cell.value) : '';
    el.classList.toggle('given', Boolean(cell.given));
    el.classList.toggle('user', !cell.given && cell.value > 0);
    el.classList.toggle('wrong', Boolean(cell.wrong));
    el.classList.toggle('selected', isSelected);
    el.setAttribute('aria-selected', isSelected ? 'true' : 'false');

    const desc = cell.value ? `số ${cell.value}${cell.wrong ? ' (sai)' : ''}` : 'trống';
    el.setAttribute('aria-label', `Hàng ${row} cột ${col}, ${desc}`);
  }

  state.subscribe((s) => {
    const cells = s.view?.cells;
    if (!cells) return;

    if (prevSelected !== s.selected) {
      if (prevSelected >= 0 && cells[prevSelected]) {
        updateCell(prevSelected, cells[prevSelected], false);
      }
      if (s.selected >= 0 && cells[s.selected]) {
        updateCell(s.selected, cells[s.selected], true);
      }
      prevSelected = s.selected;
    }

    for (let i = 0; i < 81; i++) {
      const c = cells[i];
      const p = prevCells?.[i];
      if (!p || p.value !== c.value || p.given !== c.given || p.wrong !== c.wrong) {
        updateCell(i, c, i === s.selected);
      }
    }

    prevCells = cells.map((c) => ({ value: c.value, given: c.given, wrong: c.wrong }));
  });
}
