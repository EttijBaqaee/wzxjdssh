(() => {
  'use strict';
  for (const button of document.querySelectorAll('.deployment-example button')) {
    if (!navigator.clipboard?.writeText) continue;
    button.hidden = false;
    const label = button.textContent;
    button.addEventListener('click', async () => {
      button.disabled = true;
      try {
        await navigator.clipboard.writeText(button.previousElementSibling.textContent);
        button.textContent = '已复制 · Copied';
      } catch {
        button.textContent = '请手动复制 · Copy manually';
      }
      setTimeout(() => { button.textContent = label; button.disabled = false; }, 2500);
    });
  }
  const status = document.getElementById('recovery-status');
  status.hidden = false;
  let timer, checking = false;
  async function check() {
    if (checking || document.hidden || !navigator.onLine) return;
    checking = true;
    clearTimeout(timer);
    const controller = new AbortController();
    const timeout = setTimeout(() => controller.abort(), 4000);
    try {
      const response = await fetch('healthz', {cache: 'no-store', redirect: 'error', signal: controller.signal});
      if (response.ok && (await response.json()).ok === true) location.reload();
    } catch {
      // The management endpoint can briefly disappear while the container is recreated.
    } finally {
      clearTimeout(timeout);
      checking = false;
      timer = setTimeout(check, 5000);
    }
  }
  document.addEventListener('visibilitychange', check);
  addEventListener('online', check);
  timer = setTimeout(check, 5000);
})();
