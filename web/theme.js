(() => {
  'use strict';
  const key = 'wzxjdssh-theme';
  const browserTheme = matchMedia('(prefers-color-scheme: dark)');
  let chosen = null;
  try { const saved = localStorage.getItem(key); if (saved === 'light' || saved === 'dark') chosen = saved; } catch {}
  function apply() {
    const dark = (chosen || (browserTheme.matches ? 'dark' : 'light')) === 'dark';
    document.documentElement.dataset.theme = dark ? 'dark' : 'light';
    const logo = dark ? 'logo.svg' : 'logo-light.svg';
    document.querySelectorAll('img.brandmark').forEach(img => {
      if (img.getAttribute('src') !== logo) img.src = logo;
    });
    document.querySelectorAll('[data-theme-toggle]').forEach(button => {
      button.textContent = dark ? t('☀ 明亮模式') : t('☾ 暗黑模式');
      button.setAttribute('aria-label', dark ? t('切换到明亮模式') : t('切换到暗黑模式'));
      button.setAttribute('aria-pressed', String(dark));
    });
  }
  apply();
  browserTheme.addEventListener('change', () => { if (!chosen) apply(); });
  addEventListener('storage', event => {
    if (event.key === key) { chosen = ['light', 'dark'].includes(event.newValue) ? event.newValue : null; apply(); }
  });
  document.addEventListener('DOMContentLoaded', () => {
    document.querySelectorAll('[data-theme-toggle]').forEach(button => button.addEventListener('click', () => {
      chosen = document.documentElement.dataset.theme === 'dark' ? 'light' : 'dark';
      try { localStorage.setItem(key, chosen); } catch {}
      apply();
    }));
    apply();
    requestAnimationFrame(()=>requestAnimationFrame(()=>document.documentElement.classList.add('theme-ready')));
  });
})();
