// shareCard.js — vẽ ảnh PNG chia sẻ thành tích kèm ma trận đề gốc (chưa giải) và mã ngắn.

function readThemeVar(name, fallback) {
  const val = getComputedStyle(document.documentElement).getPropertyValue(name).trim();
  return val || fallback;
}

function drawRoundedRect(ctx, x, y, w, h, r) {
  ctx.beginPath();
  ctx.moveTo(x + r, y);
  ctx.arcTo(x + w, y, x + w, y + h, r);
  ctx.arcTo(x + w, y + h, x, y + h, r);
  ctx.arcTo(x, y + h, x, y, r);
  ctx.arcTo(x, y, x + w, y, r);
  ctx.closePath();
}

export function renderShareCardDataURL({
  cells,
  difficultyLabel,
  elapsedText,
  score,
  mistakes,
  shareCode,
  isNewBestScore,
  isNewBestTime,
}) {
  const width = 720;
  const height = 940;
  const canvas = document.createElement('canvas');
  canvas.width = width;
  canvas.height = height;
  const ctx = canvas.getContext('2d');

  const bg = readThemeVar('--bg', '#0f172a');
  const surface = readThemeVar('--surface', '#1e293b');
  const surface2 = readThemeVar('--surface-2', '#263349');
  const text = readThemeVar('--text', '#f8fafc');
  const textDim = readThemeVar('--text-dim', '#94a3b8');
  const accent = readThemeVar('--accent', '#38bdf8');
  const accentText = readThemeVar('--accent-text', '#0f172a');
  const gridLine = readThemeVar('--grid-line', 'rgba(148, 163, 184, 0.25)');
  const gridStrong = readThemeVar('--grid-line-strong', 'rgba(248, 250, 252, 0.55)');
  const success = readThemeVar('--success', '#4ade80');

  // Nền ngoài
  ctx.fillStyle = bg;
  ctx.fillRect(0, 0, width, height);

  // Thẻ chính
  const pad = 32;
  drawRoundedRect(ctx, pad, pad, width - pad * 2, height - pad * 2, 24);
  ctx.fillStyle = surface;
  ctx.fill();
  ctx.lineWidth = 2;
  ctx.strokeStyle = gridLine;
  ctx.stroke();

  // Header: GODOKI + Badge độ khó
  ctx.fillStyle = text;
  ctx.font = '800 32px system-ui, -apple-system, sans-serif';
  ctx.textAlign = 'left';
  ctx.textBaseline = 'middle';
  ctx.fillText('GODOKI', 64, 84);

  ctx.fillStyle = textDim;
  ctx.font = '600 15px system-ui, -apple-system, sans-serif';
  ctx.fillText('SUDOKU ACHIEVEMENT', 64, 114);

  // Pill độ khó bên phải
  const badgeText = `${difficultyLabel.toUpperCase()} • HOÀN THÀNH`;
  ctx.font = '700 14px system-ui, -apple-system, sans-serif';
  const badgeW = ctx.measureText(badgeText).width + 28;
  drawRoundedRect(ctx, width - 64 - badgeW, 68, badgeW, 34, 17);
  ctx.fillStyle = accent;
  ctx.fill();
  ctx.fillStyle = accentText;
  ctx.textAlign = 'center';
  ctx.fillText(badgeText, width - 64 - badgeW / 2, 85);

  // Hàng 3 chỉ số thành tích
  const statY = 148;
  const statH = 78;
  const statGap = 14;
  const statW = (width - 128 - statGap * 2) / 3;
  const stats = [
    { label: 'THỜI GIAN', value: elapsedText, highlight: isNewBestTime },
    { label: 'ĐIỂM SỐ', value: String(score), highlight: isNewBestScore },
    { label: 'LỖI', value: String(mistakes), highlight: false },
  ];

  stats.forEach((st, i) => {
    const sx = 64 + i * (statW + statGap);
    drawRoundedRect(ctx, sx, statY, statW, statH, 14);
    ctx.fillStyle = surface2;
    ctx.fill();
    ctx.lineWidth = 1.5;
    ctx.strokeStyle = st.highlight ? success : gridLine;
    ctx.stroke();

    ctx.fillStyle = textDim;
    ctx.font = '700 12px system-ui, -apple-system, sans-serif';
    ctx.textAlign = 'center';
    ctx.fillText(st.label, sx + statW / 2, statY + 24);

    ctx.fillStyle = st.highlight ? success : text;
    ctx.font = '800 26px system-ui, -apple-system, sans-serif';
    ctx.fillText(st.value, sx + statW / 2, statY + 54);
  });

  // Nhãn bàn cờ đề gốc chưa giải
  ctx.fillStyle = textDim;
  ctx.font = '700 13px system-ui, -apple-system, sans-serif';
  ctx.textAlign = 'center';
  ctx.fillText('MA TRẬN ĐỀ GỐC (CHƯA GIẢI)', width / 2, 258);

  // Lưới Sudoku 9x9
  const gridSize = 468; // 52 * 9
  const cellSize = gridSize / 9;
  const gx = (width - gridSize) / 2;
  const gy = 278;

  drawRoundedRect(ctx, gx - 6, gy - 6, gridSize + 12, gridSize + 12, 12);
  ctx.fillStyle = bg;
  ctx.fill();

  // Tô nền nhẹ cho các ô đề gốc
  for (let i = 0; i < 81; i++) {
    const c = cells[i];
    if (!c?.given || !c.value) continue;
    const r = Math.floor(i / 9);
    const col = i % 9;
    ctx.fillStyle = surface2;
    ctx.fillRect(gx + col * cellSize, gy + r * cellSize, cellSize, cellSize);
  }

  // Đường kẻ lưới
  for (let i = 0; i <= 9; i++) {
    const isStrong = i % 3 === 0;
    ctx.strokeStyle = isStrong ? gridStrong : gridLine;
    ctx.lineWidth = isStrong ? 2.5 : 1;

    // Ngang
    ctx.beginPath();
    ctx.moveTo(gx, gy + i * cellSize);
    ctx.lineTo(gx + gridSize, gy + i * cellSize);
    ctx.stroke();

    // Dọc
    ctx.beginPath();
    ctx.moveTo(gx + i * cellSize, gy);
    ctx.lineTo(gx + i * cellSize, gy + gridSize);
    ctx.stroke();
  }

  // Điền các số đề gốc (given)
  ctx.fillStyle = text;
  ctx.font = '700 28px system-ui, -apple-system, sans-serif';
  ctx.textAlign = 'center';
  ctx.textBaseline = 'middle';
  for (let i = 0; i < 81; i++) {
    const c = cells[i];
    if (!c?.given || !c.value) continue;
    const r = Math.floor(i / 9);
    const col = i % 9;
    ctx.fillText(
      String(c.value),
      gx + col * cellSize + cellSize / 2,
      gy + r * cellSize + cellSize / 2 + 1
    );
  }

  // Khung mã chia sẻ ở dưới
  const codeBoxY = gy + gridSize + 28;
  const codeBoxH = 104;
  drawRoundedRect(ctx, 64, codeBoxY, width - 128, codeBoxH, 16);
  ctx.fillStyle = surface2;
  ctx.fill();
  ctx.lineWidth = 1.5;
  ctx.strokeStyle = accent;
  ctx.stroke();

  ctx.fillStyle = textDim;
  ctx.font = '700 12px system-ui, -apple-system, sans-serif';
  ctx.textAlign = 'center';
  ctx.fillText('MÃ CHIA SẺ ĐỀ NÀY (NHẬP TRONG GODOKI ĐỂ CHƠI LẠI)', width / 2, codeBoxY + 28);

  ctx.fillStyle = accent;
  ctx.font = '800 32px ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace';
  ctx.fillText(shareCode || '—', width / 2, codeBoxY + 68);

  return canvas.toDataURL('image/png');
}

