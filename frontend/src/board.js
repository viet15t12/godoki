// board.js — vẽ bảng 9x9, ghi chú 3x3 trong ô và xử lý chuột (kể cả bút nhanh).
import { state } from './state.js';
import { placeNumber, toggleNote } from './api.js';
import { floatScore, rippleUnit, confetti, shakeCell } from './effects.js';
import {
  playSelect,
  playPlace,
  playNote,
  playWrong,
  playUnitComplete,
  playDigitComplete,
  playHalfway,
  playWin,
  playLose,
} from './sound.js';

function nextQuickDigit(remaining, current) {
  if (!remaining || !current || remaining[current] > 0) return current;
  for (let step = 1; step <= 9; step++) {
    const candidate = ((current - 1 + step) % 9) + 1;
    if (remaining[candidate] > 0) return candidate;
  }
  return 0;
}

export function mountBoard(root) {
  root.textContent = '';
  root.setAttribute('role', 'grid');
  root.setAttribute('aria-label', 'Bảng Sudoku');

  const cellRefs = [];
  let prevSelected = -1;
  let prevQuickDigit = 0;
  let prevHighlightAreas = null;
  let prevHighlightSame = null;
  let prevSameDigit = 0;
  let prevCells = null;
  let prevConflicts = new Uint8Array(81);
  let prevScore = 0;
  let prevStatus = '';
  let halfCelebrated = false;
  let prevViewRef = null;
  let prevRemaining = null;

  function computeConflicts(cells) {
    const conflicts = new Uint8Array(81);
    for (let i = 0; i < 81; i++) {
      const val = cells[i].value;
      if (!val) continue;
      const r = Math.floor(i / 9);
      const c = i % 9;
      const br = Math.floor(r / 3) * 3;
      const bc = Math.floor(c / 3) * 3;

      for (let k = 0; k < 9; k++) {
        const rowIdx = r * 9 + k;
        if (rowIdx !== i && cells[rowIdx].value === val) {
          conflicts[i] = 1;
          break;
        }
        const colIdx = k * 9 + c;
        if (colIdx !== i && cells[colIdx].value === val) {
          conflicts[i] = 1;
          break;
        }
        const boxIdx = (br + Math.floor(k / 3)) * 9 + (bc + (k % 3));
        if (boxIdx !== i && cells[boxIdx].value === val) {
          conflicts[i] = 1;
          break;
        }
      }
    }
    return conflicts;
  }

  async function applyQuickDigit(idx) {
    const digit = state.quickDigit;
    if (!digit || state.view?.status !== 'playing') return;
    const target = state.view.cells?.[idx];
    if (!target || target.given || (target.value > 0 && !target.wrong)) return;
    try {
      const elapsed = state.view.elapsedSec || 0;
      const isNote = state.mode === 'note';
      const view = isNote
        ? await toggleNote(idx, digit)
        : await placeNumber(idx, digit);
      if (isNote) {
        playNote();
      }
      const nextQuick = nextQuickDigit(view.remaining, digit);
      state.set({
        view: { ...view, elapsedSec: elapsed },
        quickDigit: nextQuick,
        hint: null,
      });
    } catch {
      // Bỏ qua lỗi thao tác không hợp lệ (vd: ô đề cho sẵn).
    }
  }

  for (let i = 0; i < 81; i++) {
    const row = Math.floor(i / 9);
    const col = i % 9;

    const btn = document.createElement('button');
    btn.type = 'button';
    btn.className = 'cell';
    if ((Math.floor(row / 3) + Math.floor(col / 3)) % 2 === 1) {
      btn.classList.add('alt-box');
    }
    if (col === 2 || col === 5) btn.classList.add('box-right');
    if (row === 2 || row === 5) btn.classList.add('box-bottom');

    btn.setAttribute('role', 'gridcell');
    btn.setAttribute('aria-selected', 'false');
    btn.setAttribute('aria-label', `Hàng ${row + 1} cột ${col + 1}, trống`);
    btn.dataset.idx = String(i);

    const valueEl = document.createElement('span');
    valueEl.className = 'cell-value';

    const notesEl = document.createElement('span');
    notesEl.className = 'cell-notes hidden';
    const noteEls = [];
    for (let n = 1; n <= 9; n++) {
      const nEl = document.createElement('span');
      nEl.className = 'note-digit';
      nEl.textContent = String(n);
      notesEl.appendChild(nEl);
      noteEls.push(nEl);
    }

    btn.append(valueEl, notesEl);

    btn.addEventListener('click', () => {
      const target = state.view?.cells?.[i];
      const willQuickPlace =
        state.quickDigit > 0 &&
        state.view?.status === 'playing' &&
        target &&
        !target.given &&
        (target.value === 0 || target.wrong);
      if (!willQuickPlace) {
        playSelect();
      }
      state.set({ selected: i });
      if (state.quickDigit > 0) {
        applyQuickDigit(i);
      }
    });

    root.appendChild(btn);
    cellRefs.push({ btn, valueEl, notesEl, noteEls });
  }

  function updateCellContent(idx, cell, hasConflict) {
    const { btn, valueEl, notesEl, noteEls } = cellRefs[idx];
    const row = Math.floor(idx / 9) + 1;
    const col = (idx % 9) + 1;

    if (cell.value > 0) {
      valueEl.textContent = String(cell.value);
      notesEl.classList.add('hidden');
      for (let n = 1; n <= 9; n++) {
        noteEls[n - 1].classList.remove('active', 'hl-note');
      }
    } else {
      valueEl.textContent = '';
      const hasNotes = cell.notes > 0;
      notesEl.classList.toggle('hidden', !hasNotes);
      for (let n = 1; n <= 9; n++) {
        noteEls[n - 1].classList.toggle('active', hasNotes && (cell.notes & (1 << n)) !== 0);
      }
    }

    btn.classList.toggle('given', Boolean(cell.given));
    btn.classList.toggle('user', !cell.given && cell.value > 0);
    btn.classList.toggle('wrong', Boolean(cell.wrong));
    btn.classList.toggle('conflict', Boolean(hasConflict));

    const desc = cell.value
      ? `số ${cell.value}${cell.wrong ? ' (sai)' : hasConflict ? ' (xung đột)' : ''}`
      : 'trống';
    btn.setAttribute('aria-label', `Hàng ${row} cột ${col}, ${desc}`);
  }

  function updateHighlights(cells, selected, hlAreas, hlSame, quickDigit) {
    const hasSel = selected >= 0 && selected < 81;
    const selRow = hasSel ? Math.floor(selected / 9) : -1;
    const selCol = hasSel ? selected % 9 : -1;
    const selBoxRow = hasSel ? Math.floor(selRow / 3) : -1;
    const selBoxCol = hasSel ? Math.floor(selCol / 3) : -1;
    const sameDigit =
      quickDigit > 0
        ? quickDigit
        : hlSame && hasSel && cells[selected]?.value > 0
          ? cells[selected].value
          : 0;

    for (let i = 0; i < 81; i++) {
      const { btn, noteEls } = cellRefs[i];
      const isSelected = i === selected;
      let isArea = false;
      if (hlAreas && hasSel && !isSelected) {
        const r = Math.floor(i / 9);
        const c = i % 9;
        isArea =
          r === selRow ||
          c === selCol ||
          (Math.floor(r / 3) === selBoxRow && Math.floor(c / 3) === selBoxCol);
      }

      const cell = cells[i];
      const isSame = sameDigit > 0 && !isSelected && cell.value === sameDigit;

      btn.classList.toggle('selected', isSelected);
      btn.classList.toggle('hl-area', isArea);
      btn.classList.toggle('hl-same', isSame);
      btn.setAttribute('aria-selected', isSelected ? 'true' : 'false');

      if (prevSameDigit > 0 && prevSameDigit !== sameDigit) {
        noteEls[prevSameDigit - 1].classList.remove('hl-note');
      }
      if (sameDigit > 0 && cell.value === 0 && (cell.notes & (1 << sameDigit)) !== 0) {
        noteEls[sameDigit - 1].classList.add('hl-note');
      } else if (sameDigit > 0) {
        noteEls[sameDigit - 1].classList.remove('hl-note');
      }
    }
    prevSameDigit = sameDigit;
  }

  function checkUnitComplete(cells, idx) {
    const r = Math.floor(idx / 9);
    const c = idx % 9;
    const br = Math.floor(r / 3) * 3;
    const bc = Math.floor(c / 3) * 3;

    const unitIndices = [
      Array.from({ length: 9 }, (_, k) => r * 9 + k),
      Array.from({ length: 9 }, (_, k) => k * 9 + c),
      Array.from({ length: 9 }, (_, k) => (br + Math.floor(k / 3)) * 9 + (bc + (k % 3))),
    ];
    let completed = false;
    for (const u of unitIndices) {
      if (u.every((i) => cells[i].value > 0 && !cells[i].wrong)) {
        rippleUnit(u.map((i) => cellRefs[i].btn));
        completed = true;
      }
    }
    return completed;
  }

  state.subscribe((s) => {
    const cells = s.view?.cells;
    if (!cells) return;

    const hlAreas = Boolean(s.settings?.highlightAreas);
    const hlSame = Boolean(s.settings?.highlightSame);

    let cellsChanged = !prevCells;
    let conflicts = prevConflicts;
    const isNewGame =
      prevViewRef &&
      s.view &&
      prevCells &&
      cells.some((c, i) => c.given !== prevCells[i].given);

    if (!prevCells || isNewGame) {
      halfCelebrated = false;
      conflicts = computeConflicts(cells);
      for (let i = 0; i < 81; i++) {
        updateCellContent(i, cells[i], conflicts[i]);
      }
      cellsChanged = true;
    } else {
      for (let i = 0; i < 81; i++) {
        const c = cells[i];
        const p = prevCells[i];
        if (
          p.value !== c.value ||
          p.given !== c.given ||
          p.wrong !== c.wrong ||
          p.notes !== c.notes
        ) {
          cellsChanged = true;
          break;
        }
      }
      if (cellsChanged) {
        conflicts = computeConflicts(cells);
        const scoreDelta = (s.view.score || 0) - prevScore;
        let placedCorrectIdx = -1;
        let placedWrongIdx = -1;

        for (let i = 0; i < 81; i++) {
          const c = cells[i];
          const p = prevCells[i];
          if (
            p.value !== c.value ||
            p.given !== c.given ||
            p.wrong !== c.wrong ||
            p.notes !== c.notes ||
            prevConflicts[i] !== conflicts[i]
          ) {
            updateCellContent(i, c, conflicts[i]);
            if (c.value > 0 && !c.wrong && (p.value === 0 || p.wrong)) {
              placedCorrectIdx = i;
            } else if (c.wrong && (!p.wrong || p.value !== c.value)) {
              placedWrongIdx = i;
            }
          }
        }

        const justWon = s.view.status === 'won' && prevStatus !== 'won';
        const justLost = s.view.status === 'lost' && prevStatus !== 'lost';

        if (placedCorrectIdx >= 0) {
          if (scoreDelta > 0) {
            floatScore(cellRefs[placedCorrectIdx].btn, `+${scoreDelta}`);
          }
          const unitCompleted = checkUnitComplete(cells, placedCorrectIdx);
          const placedDigit = cells[placedCorrectIdx].value;
          const digitCompleted = Boolean(
            placedDigit >= 1 &&
              placedDigit <= 9 &&
              prevRemaining &&
              prevRemaining[placedDigit] > 0 &&
              s.view.remaining?.[placedDigit] === 0
          );
          let halfTriggered = false;
          if (!halfCelebrated) {
            const toFill = cells.filter((c) => !c.given).length;
            const filled = cells.filter((c) => !c.given && c.value > 0 && !c.wrong).length;
            if (toFill > 0 && filled >= Math.ceil(toFill / 2) && filled < toFill) {
              halfCelebrated = true;
              halfTriggered = true;
              confetti(false);
            }
          }
          if (!justWon && !justLost) {
            if (unitCompleted) {
              playUnitComplete();
            } else if (digitCompleted) {
              playDigitComplete();
            } else if (halfTriggered) {
              playHalfway();
            } else {
              playPlace(s.view.combo || 0);
            }
          }
        }
        if (placedWrongIdx >= 0) {
          shakeCell(cellRefs[placedWrongIdx].btn);
          if (!justLost) {
            playWrong();
          }
        }
      }
    }

    if (s.view.status === 'won' && prevStatus !== 'won') {
      confetti(true);
      playWin();
    } else if (s.view.status === 'lost' && prevStatus !== 'lost') {
      playLose();
    }
    prevStatus = s.view.status;
    prevScore = s.view.score || 0;
    prevViewRef = s.view;

    const hintCells = s.hint?.highlight || [];
    const hintTarget = s.hint?.step === 2 && s.hint.cell >= 0 ? s.hint.cell : -1;
    const hintSet = new Set(hintCells);
    for (let i = 0; i < 81; i++) {
      cellRefs[i].btn.classList.toggle('hl-hint', hintSet.has(i));
      cellRefs[i].btn.classList.toggle('hl-hint-target', i === hintTarget);
    }

    if (
      cellsChanged ||
      prevSelected !== s.selected ||
      prevQuickDigit !== s.quickDigit ||
      prevHighlightAreas !== hlAreas ||
      prevHighlightSame !== hlSame
    ) {
      updateHighlights(cells, s.selected, hlAreas, hlSame, s.quickDigit);
      prevSelected = s.selected;
      prevQuickDigit = s.quickDigit;
      prevHighlightAreas = hlAreas;
      prevHighlightSame = hlSame;
    }

    if (cellsChanged) {
      prevConflicts = conflicts;
      prevRemaining = s.view.remaining ? [...s.view.remaining] : null;
      prevCells = cells.map((c) => ({
        value: c.value,
        given: c.given,
        wrong: c.wrong,
        notes: c.notes,
      }));
    }
  });
}
