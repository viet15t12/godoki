(function () {
  const STORAGE_KEY = 'godoki-docs-lang';

  function getLang() {
    const saved = localStorage.getItem(STORAGE_KEY);
    return saved === 'vi' || saved === 'en' ? saved : 'vi';
  }

  function applyLang(lang) {
    document.documentElement.setAttribute('data-sd-lang', lang);
    localStorage.setItem(STORAGE_KEY, lang);
    const btn = document.querySelector('.sd-lang-toggle');
    if (btn) {
      btn.textContent = lang === 'vi' ? 'VI / en' : 'vi / EN';
      btn.setAttribute('aria-label', lang === 'vi' ? 'Switch language to English' : 'Chuyển ngôn ngữ sang tiếng Việt');
    }
  }

  function mountToggle() {
    const lang = getLang();
    applyLang(lang);

    if (document.querySelector('.sd-lang-toggle')) return;
    const headerInner = document.querySelector('.md-header__inner');
    if (!headerInner) return;

    const btn = document.createElement('button');
    btn.type = 'button';
    btn.className = 'sd-lang-toggle';
    btn.addEventListener('click', () => {
      const next = getLang() === 'vi' ? 'en' : 'vi';
      applyLang(next);
    });
    headerInner.appendChild(btn);
    applyLang(lang);
  }

  if (document.readyState === 'loading') {
    document.addEventListener('DOMContentLoaded', mountToggle);
  } else {
    mountToggle();
  }
})();
