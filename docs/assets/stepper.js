(function () {
  const reducedMotion = window.matchMedia && window.matchMedia('(prefers-reduced-motion: reduce)').matches;

  function initStepper(root) {
    if (root.dataset.sdInit === '1') return;
    root.dataset.sdInit = '1';

    const svg = root.querySelector('.sd-board');
    if (!svg) return;

    const frames = [...svg.querySelectorAll('.sd-frame')];
    const caps = [...root.querySelectorAll('.sd-captions li')];
    const posEl = root.querySelector('.sd-pos');
    const playBtn = root.querySelector('.sd-play');
    const total = frames.length;
    let n = 0;
    let timer = null;

    function show(k) {
      n = Math.max(0, Math.min(total, k));
      let from = 1;
      frames.forEach((f) => {
        if (f.dataset.reset === 'true' && +f.dataset.step <= n) {
          from = +f.dataset.step;
        }
      });
      frames.forEach((f) => {
        const s = +f.dataset.step;
        f.classList.toggle('active', s >= from && s <= n);
      });
      caps.forEach((c) => {
        c.classList.toggle('active', +c.dataset.step === n);
      });
      if (posEl) posEl.textContent = `${n}/${total}`;
    }

    function stop() {
      if (timer) {
        clearInterval(timer);
        timer = null;
      }
      if (playBtn) playBtn.classList.remove('playing');
    }

    function play() {
      if (timer) return stop();
      if (reducedMotion) return;
      if (n >= total) show(0);
      if (playBtn) playBtn.classList.add('playing');
      timer = setInterval(() => {
        if (n >= total) return stop();
        show(n + 1);
      }, 1500);
    }

    const prevBtn = root.querySelector('.sd-prev');
    const nextBtn = root.querySelector('.sd-next');
    const resetBtn = root.querySelector('.sd-reset');

    if (prevBtn) prevBtn.addEventListener('click', () => { stop(); show(n - 1); });
    if (nextBtn) nextBtn.addEventListener('click', () => { stop(); show(n + 1); });
    if (playBtn) playBtn.addEventListener('click', play);
    if (resetBtn) resetBtn.addEventListener('click', () => { stop(); show(0); });

    root.addEventListener('keydown', (e) => {
      if (e.key === 'ArrowLeft') {
        e.preventDefault();
        stop();
        show(n - 1);
      } else if (e.key === 'ArrowRight') {
        e.preventDefault();
        stop();
        show(n + 1);
      } else if (e.key === ' ' || e.code === 'Space') {
        e.preventDefault();
        play();
      } else if (e.key === 'Home') {
        e.preventDefault();
        stop();
        show(0);
      } else if (e.key === 'End') {
        e.preventDefault();
        stop();
        show(total);
      }
    });

    show(0);
  }

  function initAll() {
    document.querySelectorAll('.sd-lesson').forEach(initStepper);
  }

  if (document.readyState === 'loading') {
    document.addEventListener('DOMContentLoaded', initAll);
  } else {
    initAll();
  }

  // Re-initialize on MkDocs Material instant navigation if enabled
  if (typeof document$ !== 'undefined') {
    document$.subscribe(initAll);
  }
})();

