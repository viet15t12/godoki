// sound.js — tổng hợp âm thanh hiệu ứng (SFX) thuần Web Audio API, không cần file audio ngoài.
import { state } from './state.js';

let audioCtx = null;

function isEnabled() {
  return state.settings?.soundEnabled !== false;
}

function getContext() {
  if (!isEnabled()) return null;
  const Ctor = window.AudioContext || window.webkitAudioContext;
  if (!Ctor) return null;
  if (!audioCtx) {
    try {
      audioCtx = new Ctor();
    } catch {
      return null;
    }
  }
  if (audioCtx.state === 'suspended') {
    audioCtx.resume().catch(() => {});
  }
  return audioCtx;
}

function playTone(
  ctx,
  {
    type = 'sine',
    freq = 440,
    endFreq = null,
    delay = 0,
    duration = 0.08,
    gain = 0.06,
    attack = 0.006,
    filterFreq = null,
  }
) {
  const start = ctx.currentTime + delay;
  const stop = start + duration;

  const osc = ctx.createOscillator();
  const env = ctx.createGain();
  osc.type = type;
  osc.frequency.setValueAtTime(freq, start);
  if (endFreq !== null && endFreq !== freq) {
    osc.frequency.exponentialRampToValueAtTime(Math.max(20, endFreq), stop);
  }

  env.gain.setValueAtTime(0.0001, start);
  env.gain.linearRampToValueAtTime(gain, start + Math.min(attack, duration * 0.4));
  env.gain.exponentialRampToValueAtTime(0.0001, stop);

  if (filterFreq) {
    const filter = ctx.createBiquadFilter();
    filter.type = 'lowpass';
    filter.frequency.setValueAtTime(filterFreq, start);
    osc.connect(filter);
    filter.connect(env);
  } else {
    osc.connect(env);
  }

  env.connect(ctx.destination);
  osc.start(start);
  osc.stop(stop + 0.015);
}

// Thang ngũ cung C trưởng để âm đặt số liên tiếp (combo) nghe mượt và hứng thú.
const COMBO_NOTES = [523.25, 587.33, 659.25, 783.99, 880.0, 1046.5];

/** Chạm / di chuyển chọn ô nhẹ nhàng. */
export function playSelect() {
  const ctx = getContext();
  if (!ctx) return;
  playTone(ctx, {
    type: 'triangle',
    freq: 520,
    endFreq: 380,
    duration: 0.032,
    gain: 0.035,
    attack: 0.004,
    filterFreq: 1600,
  });
}

/** Điền số đúng — cao độ nâng nhẹ theo chuỗi combo. */
export function playPlace(combo = 0) {
  const ctx = getContext();
  if (!ctx) return;
  const idx = Math.max(0, Math.min(COMBO_NOTES.length - 1, Math.floor(combo)));
  const root = COMBO_NOTES[idx];
  playTone(ctx, {
    type: 'sine',
    freq: root,
    endFreq: root * 1.015,
    duration: 0.11,
    gain: 0.075,
    attack: 0.005,
  });
  playTone(ctx, {
    type: 'triangle',
    freq: root * 2,
    duration: 0.06,
    gain: 0.022,
    attack: 0.004,
    filterFreq: 2600,
  });
}

/** Ghi chú bút chì (nháp) — tiếng gõ mảnh, cao và gọn. */
export function playNote() {
  const ctx = getContext();
  if (!ctx) return;
  playTone(ctx, {
    type: 'sine',
    freq: 920,
    endFreq: 700,
    duration: 0.038,
    gain: 0.04,
    attack: 0.003,
  });
}

/** Tự điền nháp nhanh toàn bàn. */
export function playAutoNotes() {
  const ctx = getContext();
  if (!ctx) return;
  const notes = [659.25, 783.99, 987.77];
  notes.forEach((freq, i) => {
    playTone(ctx, {
      type: 'sine',
      freq,
      delay: i * 0.04,
      duration: 0.075,
      gain: 0.045,
    });
  });
}

/** Xoá số hoặc nháp. */
export function playErase() {
  const ctx = getContext();
  if (!ctx) return;
  playTone(ctx, {
    type: 'triangle',
    freq: 340,
    endFreq: 185,
    duration: 0.065,
    gain: 0.055,
    filterFreq: 1100,
  });
}

/** Hoàn tác (Undo). */
export function playUndo() {
  const ctx = getContext();
  if (!ctx) return;
  playTone(ctx, {
    type: 'sine',
    freq: 440,
    endFreq: 330,
    duration: 0.07,
    gain: 0.05,
  });
}

/** Làm lại (Redo). */
export function playRedo() {
  const ctx = getContext();
  if (!ctx) return;
  playTone(ctx, {
    type: 'sine',
    freq: 350,
    endFreq: 466.16,
    duration: 0.07,
    gain: 0.05,
  });
}

/** Bật / tắt chế độ (Bút chì, Tia chớp, Âm thanh). */
export function playToggle(on = true) {
  const ctx = getContext();
  if (!ctx) return;
  playTone(ctx, {
    type: 'sine',
    freq: on ? 460 : 520,
    endFreq: on ? 640 : 370,
    duration: 0.055,
    gain: 0.05,
  });
}

/** Hiện gợi ý. */
export function playHint() {
  const ctx = getContext();
  if (!ctx) return;
  playTone(ctx, {
    type: 'sine',
    freq: 659.25,
    delay: 0,
    duration: 0.11,
    gain: 0.055,
  });
  playTone(ctx, {
    type: 'sine',
    freq: 987.77,
    delay: 0.065,
    duration: 0.15,
    gain: 0.06,
  });
}

/** Điền số sai — âm trầm ấm, rõ lỗi nhưng không gắt. */
export function playWrong() {
  const ctx = getContext();
  if (!ctx) return;
  playTone(ctx, {
    type: 'sawtooth',
    freq: 185,
    endFreq: 145,
    delay: 0,
    duration: 0.11,
    gain: 0.075,
    filterFreq: 480,
  });
  playTone(ctx, {
    type: 'triangle',
    freq: 145,
    endFreq: 118,
    delay: 0.095,
    duration: 0.14,
    gain: 0.08,
    filterFreq: 420,
  });
}

/** Hoàn thành 1 hàng, 1 cột hoặc 1 khối 3×3. */
export function playUnitComplete() {
  const ctx = getContext();
  if (!ctx) return;
  const notes = [523.25, 659.25, 783.99];
  notes.forEach((freq, i) => {
    playTone(ctx, {
      type: 'sine',
      freq,
      delay: i * 0.06,
      duration: 0.16,
      gain: 0.075,
    });
    playTone(ctx, {
      type: 'triangle',
      freq: freq * 2,
      delay: i * 0.06,
      duration: 0.09,
      gain: 0.02,
      filterFreq: 2800,
    });
  });
}

/** Hoàn thành đủ cả 9 ô của một chữ số. */
export function playDigitComplete() {
  const ctx = getContext();
  if (!ctx) return;
  const notes = [783.99, 1046.5];
  notes.forEach((freq, i) => {
    playTone(ctx, {
      type: 'sine',
      freq,
      delay: i * 0.07,
      duration: 0.18,
      gain: 0.07,
    });
  });
}

/** Đạt mốc 50% bàn cờ. */
export function playHalfway() {
  const ctx = getContext();
  if (!ctx) return;
  const notes = [587.33, 739.99, 880.0];
  notes.forEach((freq, i) => {
    playTone(ctx, {
      type: 'sine',
      freq,
      delay: i * 0.07,
      duration: 0.18,
      gain: 0.065,
    });
  });
}

/** Giải xong ván Sudoku (Chiến thắng) — hợp âm rải Cmaj7 rộn ràng. */
export function playWin() {
  const ctx = getContext();
  if (!ctx) return;
  const arpeggio = [523.25, 659.25, 783.99, 987.77, 1046.5];
  arpeggio.forEach((freq, i) => {
    const isLast = i === arpeggio.length - 1;
    playTone(ctx, {
      type: 'sine',
      freq,
      delay: i * 0.085,
      duration: isLast ? 0.55 : 0.24,
      gain: isLast ? 0.095 : 0.08,
    });
    playTone(ctx, {
      type: 'triangle',
      freq: freq * 1.5,
      delay: i * 0.085,
      duration: isLast ? 0.32 : 0.12,
      gain: 0.02,
      filterFreq: 3000,
    });
  });
  // Hợp âm nền ấm ở nốt cuối
  playTone(ctx, {
    type: 'sine',
    freq: 523.25,
    delay: 0.34,
    duration: 0.5,
    gain: 0.055,
  });
  playTone(ctx, {
    type: 'sine',
    freq: 783.99,
    delay: 0.34,
    duration: 0.5,
    gain: 0.05,
  });
}

/** Thua ván (hết lượt sai) — chuỗi nốt đi xuống nhẹ nhàng. */
export function playLose() {
  const ctx = getContext();
  if (!ctx) return;
  const notes = [329.63, 293.66, 261.63, 220.0];
  notes.forEach((freq, i) => {
    const isLast = i === notes.length - 1;
    playTone(ctx, {
      type: 'triangle',
      freq,
      delay: i * 0.11,
      duration: isLast ? 0.38 : 0.18,
      gain: 0.075,
      filterFreq: 900,
    });
  });
}

/** Mở khoá thành tựu mới. */
export function playAchievement() {
  const ctx = getContext();
  if (!ctx) return;
  const notes = [880.0, 1108.73, 1318.51];
  notes.forEach((freq, i) => {
    playTone(ctx, {
      type: 'sine',
      freq,
      delay: i * 0.075,
      duration: 0.22,
      gain: 0.065,
    });
  });
}

