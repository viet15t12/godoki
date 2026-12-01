// sound.js — âm thanh hiệu ứng (SFX): ưu tiên backend Go bản địa trên Linux (tránh lỗi WebKitGTK
// im lặng Web Audio API) và tự fallback sang Web Audio API thuần trên Windows / macOS / trình duyệt.
import { state } from './state.js';
import { hasNativeAudio, playNativeSound } from './api.js';

let audioCtx = null;
let masterGain = null;
let unlocked = false;
let nativeAudioState = 'unknown'; // 'unknown' | 'yes' | 'no'

if (typeof window !== 'undefined') {
  hasNativeAudio()
    .then((ok) => {
      nativeAudioState = ok ? 'yes' : 'no';
    })
    .catch(() => {
      nativeAudioState = 'no';
    });
}

function isEnabled() {
  return state.settings?.soundEnabled !== false;
}

function ensureContext() {
  const Ctor = window.AudioContext || window.webkitAudioContext;
  if (!Ctor) return null;
  if (!audioCtx) {
    try {
      audioCtx = new Ctor();
      masterGain = audioCtx.createGain();
      masterGain.gain.value = 0.85;
      masterGain.connect(audioCtx.destination);
    } catch {
      return null;
    }
  }
  return audioCtx;
}

/**
 * Mở khoá AudioContext ngay trong cử chỉ đồng bộ của người dùng (pointerdown / keydown / click).
 * Cần thiết trên WebKitGTK (Linux Wails) và WKWebView (macOS) vì gọi sau `await` sẽ mất user-gesture token.
 */
function unlockAudio() {
  const ctx = ensureContext();
  if (!ctx) return;

  if (ctx.state === 'suspended') {
    ctx.resume().catch(() => {});
  }

  if (!unlocked) {
    try {
      const buf = ctx.createBuffer(1, 1, 22050);
      const src = ctx.createBufferSource();
      src.buffer = buf;
      src.connect(ctx.destination);
      src.start(0);
      unlocked = true;
    } catch {
      // Bỏ qua nếu chưa thể phát buffer rỗng.
    }
  }
}

if (typeof window !== 'undefined') {
  const opts = { capture: true, passive: true };
  window.addEventListener('pointerdown', unlockAudio, opts);
  window.addEventListener('keydown', unlockAudio, opts);
  window.addEventListener('click', unlockAudio, opts);
}

/**
 * Chỉ lập lịch phát âm khi AudioContext đang ở trạng thái running.
 * Nếu đang suspended, đợi resume() hoàn tất rồi mới lập lịch để không bị rớt nốt ngắn.
 */
function withContext(fn) {
  if (!isEnabled()) return;
  const ctx = ensureContext();
  if (!ctx || !masterGain) return;

  if (ctx.state === 'running') {
    fn(ctx);
    return;
  }

  if (ctx.state === 'suspended') {
    ctx
      .resume()
      .then(() => {
        if (isEnabled() && ctx.state === 'running') {
          fn(ctx);
        }
      })
      .catch(() => {});
  }
}

function playTone(
  ctx,
  {
    type = 'sine',
    freq = 440,
    endFreq = null,
    delay = 0,
    duration = 0.09,
    gain = 0.22,
    attack = 0.008,
    filterFreq = null,
  }
) {
  // Cộng 5ms đệm để tránh mốc thời gian rơi về quá khứ trên pipeline GStreamer/WebKitGTK.
  const start = ctx.currentTime + 0.005 + delay;
  const stop = start + duration;

  const osc = ctx.createOscillator();
  const env = ctx.createGain();
  osc.type = type;
  osc.frequency.setValueAtTime(freq, start);
  if (endFreq !== null && endFreq !== freq) {
    osc.frequency.exponentialRampToValueAtTime(Math.max(20, endFreq), stop);
  }

  env.gain.setValueAtTime(0.0001, start);
  env.gain.linearRampToValueAtTime(gain, start + Math.min(attack, duration * 0.35));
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

  env.connect(masterGain);
  osc.start(start);
  osc.stop(stop + 0.02);
}

// Thang ngũ cung C trưởng để âm đặt số liên tiếp (combo) nghe mượt và hứng thú.
const COMBO_NOTES = [523.25, 587.33, 659.25, 783.99, 880.0, 1046.5];

function dispatchSound(name, arg, webAudioFn) {
  if (!isEnabled()) return;
  if (nativeAudioState === 'yes') {
    playNativeSound(name, arg).catch(() => {});
    return;
  }
  if (nativeAudioState === 'unknown') {
    playNativeSound(name, arg)
      .then((handled) => {
        nativeAudioState = handled ? 'yes' : 'no';
        if (!handled && isEnabled()) {
          withContext(webAudioFn);
        }
      })
      .catch(() => {
        nativeAudioState = 'no';
        if (isEnabled()) withContext(webAudioFn);
      });
    return;
  }
  withContext(webAudioFn);
}

/** Chạm / di chuyển chọn ô nhẹ nhàng. */
export function playSelect() {
  dispatchSound('select', 0, (ctx) => {
    playTone(ctx, {
      type: 'triangle',
      freq: 520,
      endFreq: 380,
      duration: 0.05,
      gain: 0.14,
      attack: 0.005,
      filterFreq: 1800,
    });
  });
}

/** Điền số đúng — cao độ nâng nhẹ theo chuỗi combo. */
export function playPlace(combo = 0) {
  const idx = Math.max(0, Math.min(COMBO_NOTES.length - 1, Math.floor(combo)));
  dispatchSound('place', idx, (ctx) => {
    const root = COMBO_NOTES[idx];
    playTone(ctx, {
      type: 'sine',
      freq: root,
      endFreq: root * 1.015,
      duration: 0.14,
      gain: 0.24,
      attack: 0.006,
    });
    playTone(ctx, {
      type: 'triangle',
      freq: root * 2,
      duration: 0.08,
      gain: 0.08,
      attack: 0.005,
      filterFreq: 2800,
    });
  });
}

/** Ghi chú bút chì (nháp) — tiếng gõ mảnh, cao và gọn. */
export function playNote() {
  dispatchSound('note', 0, (ctx) => {
    playTone(ctx, {
      type: 'sine',
      freq: 920,
      endFreq: 700,
      duration: 0.055,
      gain: 0.16,
      attack: 0.004,
    });
  });
}

/** Tự điền nháp nhanh toàn bàn. */
export function playAutoNotes() {
  dispatchSound('autoNotes', 0, (ctx) => {
    const notes = [659.25, 783.99, 987.77];
    notes.forEach((freq, i) => {
      playTone(ctx, {
        type: 'sine',
        freq,
        delay: i * 0.045,
        duration: 0.1,
        gain: 0.18,
      });
    });
  });
}

/** Xoá số hoặc nháp. */
export function playErase() {
  dispatchSound('erase', 0, (ctx) => {
    playTone(ctx, {
      type: 'triangle',
      freq: 340,
      endFreq: 185,
      duration: 0.085,
      gain: 0.2,
      filterFreq: 1200,
    });
  });
}

/** Hoàn tác (Undo). */
export function playUndo() {
  dispatchSound('undo', 0, (ctx) => {
    playTone(ctx, {
      type: 'sine',
      freq: 440,
      endFreq: 330,
      duration: 0.09,
      gain: 0.19,
    });
  });
}

/** Làm lại (Redo). */
export function playRedo() {
  dispatchSound('redo', 0, (ctx) => {
    playTone(ctx, {
      type: 'sine',
      freq: 350,
      endFreq: 466.16,
      duration: 0.09,
      gain: 0.19,
    });
  });
}

/** Bật / tắt chế độ (Bút chì, Tia chớp, Âm thanh). */
export function playToggle(on = true) {
  dispatchSound('toggle', on ? 1 : 0, (ctx) => {
    playTone(ctx, {
      type: 'sine',
      freq: on ? 460 : 520,
      endFreq: on ? 660 : 360,
      duration: 0.08,
      gain: 0.2,
    });
  });
}

/** Hiện gợi ý. */
export function playHint() {
  dispatchSound('hint', 0, (ctx) => {
    playTone(ctx, {
      type: 'sine',
      freq: 659.25,
      delay: 0,
      duration: 0.13,
      gain: 0.2,
    });
    playTone(ctx, {
      type: 'sine',
      freq: 987.77,
      delay: 0.07,
      duration: 0.18,
      gain: 0.22,
    });
  });
}

/** Điền số sai — âm trầm ấm, rõ lỗi nhưng không gắt. */
export function playWrong() {
  dispatchSound('wrong', 0, (ctx) => {
    playTone(ctx, {
      type: 'sawtooth',
      freq: 185,
      endFreq: 145,
      delay: 0,
      duration: 0.13,
      gain: 0.24,
      filterFreq: 540,
    });
    playTone(ctx, {
      type: 'triangle',
      freq: 145,
      endFreq: 118,
      delay: 0.1,
      duration: 0.16,
      gain: 0.26,
      filterFreq: 460,
    });
  });
}

/** Hoàn thành 1 hàng, 1 cột hoặc 1 khối 3×3. */
export function playUnitComplete() {
  dispatchSound('unitComplete', 0, (ctx) => {
    const notes = [523.25, 659.25, 783.99];
    notes.forEach((freq, i) => {
      playTone(ctx, {
        type: 'sine',
        freq,
        delay: i * 0.065,
        duration: 0.19,
        gain: 0.24,
      });
      playTone(ctx, {
        type: 'triangle',
        freq: freq * 2,
        delay: i * 0.065,
        duration: 0.11,
        gain: 0.07,
        filterFreq: 2800,
      });
    });
  });
}

/** Hoàn thành đủ cả 9 ô của một chữ số. */
export function playDigitComplete() {
  dispatchSound('digitComplete', 0, (ctx) => {
    const notes = [783.99, 1046.5];
    notes.forEach((freq, i) => {
      playTone(ctx, {
        type: 'sine',
        freq,
        delay: i * 0.075,
        duration: 0.22,
        gain: 0.24,
      });
    });
  });
}

/** Đạt mốc 50% bàn cờ. */
export function playHalfway() {
  dispatchSound('halfway', 0, (ctx) => {
    const notes = [587.33, 739.99, 880.0];
    notes.forEach((freq, i) => {
      playTone(ctx, {
        type: 'sine',
        freq,
        delay: i * 0.075,
        duration: 0.2,
        gain: 0.22,
      });
    });
  });
}

/** Giải xong ván Sudoku (Chiến thắng) — hợp âm rải Cmaj7 rộn ràng. */
export function playWin() {
  dispatchSound('win', 0, (ctx) => {
    const arpeggio = [523.25, 659.25, 783.99, 987.77, 1046.5];
    arpeggio.forEach((freq, i) => {
      const isLast = i === arpeggio.length - 1;
      playTone(ctx, {
        type: 'sine',
        freq,
        delay: i * 0.085,
        duration: isLast ? 0.6 : 0.26,
        gain: isLast ? 0.28 : 0.24,
      });
      playTone(ctx, {
        type: 'triangle',
        freq: freq * 1.5,
        delay: i * 0.085,
        duration: isLast ? 0.34 : 0.14,
        gain: 0.07,
        filterFreq: 3000,
      });
    });
    // Hợp âm nền ấm ở nốt cuối
    playTone(ctx, {
      type: 'sine',
      freq: 523.25,
      delay: 0.34,
      duration: 0.55,
      gain: 0.18,
    });
    playTone(ctx, {
      type: 'sine',
      freq: 783.99,
      delay: 0.34,
      duration: 0.55,
      gain: 0.16,
    });
  });
}

/** Thua ván (hết lượt sai) — chuỗi nốt đi xuống nhẹ nhàng. */
export function playLose() {
  dispatchSound('lose', 0, (ctx) => {
    const notes = [329.63, 293.66, 261.63, 220.0];
    notes.forEach((freq, i) => {
      const isLast = i === notes.length - 1;
      playTone(ctx, {
        type: 'triangle',
        freq,
        delay: i * 0.11,
        duration: isLast ? 0.42 : 0.2,
        gain: 0.24,
        filterFreq: 1000,
      });
    });
  });
}

/** Mở khoá thành tựu mới. */
export function playAchievement() {
  dispatchSound('achievement', 0, (ctx) => {
    const notes = [880.0, 1108.73, 1318.51];
    notes.forEach((freq, i) => {
      playTone(ctx, {
        type: 'sine',
        freq,
        delay: i * 0.075,
        duration: 0.24,
        gain: 0.22,
      });
    });
  });
}
