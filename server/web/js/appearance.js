// Set the Paper palette before the stylesheet paints. With no preference,
// CSS follows the system, including when JavaScript is disabled.
(() => {
  try {
    const preview = new URLSearchParams(location.search).get('theme');
    const mode = ['light', 'dark'].includes(preview) ? preview : localStorage.getItem('pgext.theme');
    if (mode === 'light' || mode === 'dark') document.documentElement.dataset.theme = mode;
  } catch {}
})();
