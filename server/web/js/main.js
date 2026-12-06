/* Page interactions and catalog-backed islands on server-rendered pages. */
import { pgMajor, comparePG, esc, fmtInt, extHref, catVar, debounce, copyText } from './util.js';
import { getLang, t, desc, preferredHomePath } from './i18n.js';
import { catalog, S, parsePGs, decodeBoot, migrateLegacyHash, pushState, readState } from './state.js';
import { navSuggest } from './filter.js';
import { hydrateErr, showTip, hideTip, bindHovercard, currentTheme, ICON_EYE } from './components.js';
import { MATRIX_REPO_VIEWS, hydrateGlobalMatrix, hydrateRepoMatrix, rerenderMatrixView } from './matrix.js';
import { dynamicHTML, drawField, setFieldHover, fieldHit } from './views.js';

/* ---------------- Google Analytics (GA4) ---------------- */
const GA_ID = 'G-5HDLR6CMB4';
const GA_ON = typeof location !== 'undefined' && !['localhost', '127.0.0.1', '[::1]'].includes(location.hostname);
let gaLastPath = null;
if (typeof window !== 'undefined') window.dataLayer = window.dataLayer || [];
function gtag() { window.dataLayer.push(arguments); }
if (GA_ON && typeof document !== 'undefined') {
  gtag('js', new Date());
  gtag('config', GA_ID, { send_page_view: false });
  const ga = document.createElement('script');
  ga.async = true;
  ga.src = 'https://www.googletagmanager.com/gtag/js?id=' + GA_ID;
  document.head.appendChild(ga);
}
function gaPageView(path) {
  if (!GA_ON || path === gaLastPath) return;
  gaLastPath = path;
  gtag('event', 'page_view', { page_location: location.href, page_title: document.title });
}

/* ---------------- language ---------------- */
const inLang = (path, lang) => lang === 'zh' ? (path === '/' ? '/zh/' : '/zh' + path) : path;

// The current page in another UI language: same path, query and hash.
function langURL(target) {
  const path = location.pathname.replace(/^\/zh(?=\/|$)/, '') || '/';
  return inLang(path, target) + location.search + location.hash;
}

function redirectHome() {
  let stored;
  try { stored = localStorage.getItem('pgext.lang'); } catch (e) {}
  const languages = navigator.languages?.length ? navigator.languages : [navigator.language];
  const target = preferredHomePath(location, stored, languages);
  if (!target) return false;
  location.replace(target);
  return true;
}

/* ---------------- router ---------------- */
const APP = typeof document !== 'undefined' ? document.getElementById('app') : null;
const SSR = (APP && APP.dataset.ssr) || '';
const repo = APP?.querySelector('#repo-matrix')?.dataset.repo;

// CONTRIB and MIXED use the catalog to filter rows of the global matrix.
async function route() {
  if (SSR === 'home') {
    document.getElementById('dynamic').innerHTML = dynamicHTML();
    drawField(true);
  } else if (repo && !MATRIX_REPO_VIEWS[repo]) {
    await hydrateRepoMatrix(repo);
  } else {
    return;
  }
  restoreLangScroll();
}

function renderDynamic() {
  const d = document.getElementById('dynamic');
  if (!d) return;
  d.innerHTML = dynamicHTML();
  pushState();
  for (const link of document.querySelectorAll('a[data-lang-set]')) link.href = langURL(link.dataset.langSet);
}

function bindNavigation() {
  const header = document.getElementById('nav');
  const drawer = header.querySelector('.nav-opener');
  const toggles = [...header.querySelectorAll('.nav-chevron')];
  const mobile = matchMedia('(max-width: 767px)');
  const hover = matchMedia('(hover: hover) and (pointer: fine)');
  const expanded = button => button.getAttribute('aria-expanded') === 'true';
  const set = (button, open) => button.setAttribute('aria-expanded', String(open));
  const close = () => { set(drawer, false); toggles.forEach(button => set(button, false)); };
  const showGroup = button => toggles.forEach(item => set(item, item === button));
  const updateShadow = () => header.classList.toggle('nav-scrolled', window.scrollY > 60);
  header.classList.add('nav-ready');
  window.addEventListener('scroll', updateShadow, { passive: true });
  updateShadow();
  drawer.addEventListener('click', () => {
    const open = !expanded(drawer);
    close();
    set(drawer, open);
    if (open) header.querySelector('.nav-link').focus();
  });
  for (const button of toggles) {
    const group = button.parentElement;
    button.addEventListener('click', () => showGroup(expanded(button) ? null : button));
    group.addEventListener('pointerenter', () => {
      if (!mobile.matches && hover.matches) showGroup(button);
    });
    group.addEventListener('pointerleave', () => {
      if (!mobile.matches && !group.contains(document.activeElement)) set(button, false);
    });
  }
  document.addEventListener('pointerdown', e => {
    if (!header.contains(e.target)) close();
    else if (!e.target.closest('.nav-drop')) showGroup(null);
  });
  header.addEventListener('focusout', e => {
    if (!header.contains(e.relatedTarget)) close();
    else if (!e.relatedTarget.closest('.nav-drop')) showGroup(null);
  });
  header.addEventListener('keydown', e => {
    if (e.key !== 'Escape') return;
    const button = toggles.find(expanded);
    if (button) { showGroup(null); button.focus(); }
    else if (expanded(drawer)) { close(); drawer.focus(); }
  });
  mobile.addEventListener('change', close);
}

function bindNavSearch() {
  const input = document.getElementById('nav-q');
  const box = document.getElementById('nav-sugg');
  if (!input || !box) return;
  let items = [], active = -1;
  const close = () => { box.hidden = true; box.innerHTML = ''; items = []; active = -1; };
  const paint = () => box.querySelectorAll('.ns-item').forEach((el, i) => el.classList.toggle('on', i === active));
  const render = () => {
    items = navSuggest(input.value);
    active = items.length ? 0 : -1;
    if (!items.length) { close(); return; }
    box.hidden = false;
    box.innerHTML = items.map(e =>
      '<a class="ns-item" href="' + extHref(e.name) + '" ' + catVar(e.cat) + '><i></i><b>' + esc(e.name) + '</b>'
      + (e.pkg !== e.name ? '<code>' + esc(e.pkg) + '</code>' : '')
      + '<span>' + esc(desc(e)) + '</span></a>').join('');
    paint();
  };
  input.addEventListener('input', debounce(render, 60));
  input.addEventListener('focus', () => { if (input.value.trim()) render(); });
  input.addEventListener('blur', () => setTimeout(close, 160));
  input.addEventListener('keydown', ev => {
    if (ev.key === 'ArrowDown' || ev.key === 'ArrowUp') {
      if (!items.length) return;
      ev.preventDefault();
      active = (active + (ev.key === 'ArrowDown' ? 1 : items.length - 1)) % items.length;
      paint();
    } else if (ev.key === 'Enter') {
      const pick = items[active] || items[0];
      if (pick) { location.href = extHref(pick.name); input.value = ''; close(); input.blur(); }
    } else if (ev.key === 'Escape') {
      input.value = ''; close(); input.blur();
    }
  });
}

function bindSearch() {
  const q = document.getElementById('q');
  if (!q) return;
  q.addEventListener('input', debounce(() => { S.q = q.value; renderDynamic(); }, 130));
  q.addEventListener('keydown', ev => {
    if (ev.key === 'Escape') { q.value = ''; S.q = ''; renderDynamic(); }
  });
}

/* ---------------- theme & language controls ---------------- */
function cycleTheme() {
  const next = currentTheme() === 'dark' ? 'light' : 'dark';
  document.documentElement.dataset.theme = next;
  try { localStorage.setItem('pgext.theme', next); } catch {}
  refreshAppearance();
}

function refreshAppearance() {
  const button = document.getElementById('theme-toggle');
  const dark = currentTheme() === 'dark';
  button.setAttribute('aria-pressed', String(dark));
  document.querySelectorAll('meta[name="theme-color"]').forEach(meta => { meta.content = dark ? '#161513' : '#f7f6f3'; });
  drawField(true);
  rerenderMatrixView();
}

// Switching language remembers the choice and loads the same page under the
// other language's URL, keeping the reader's scroll position.
const LANG_SCROLL_KEY = 'pgext.langScroll';

function setLang(next) {
  if (next !== 'zh' && next !== 'en') return;
  try { localStorage.setItem('pgext.lang', next); } catch (e) {}
  if (next === getLang()) return;
  const target = langURL(next);
  try { sessionStorage.setItem(LANG_SCROLL_KEY, JSON.stringify({ to: target, y: window.scrollY })); } catch (e) {}
  location.href = target;
}

function restoreLangScroll() {
  try {
    const saved = JSON.parse(sessionStorage.getItem(LANG_SCROLL_KEY) || 'null');
    sessionStorage.removeItem(LANG_SCROLL_KEY);
    if (saved && saved.to === location.pathname + location.search + location.hash) window.scrollTo({ top: saved.y, behavior: 'instant' });
  } catch (e) {}
}

/* ---------------- global events ---------------- */
function attachEvents() {
  bindHovercard();
  window.addEventListener('resize', debounce(() => { drawField(false); rerenderMatrixView(); }, 150));
  window.addEventListener('scroll', hideTip, { passive: true });

  document.addEventListener('click', ev => {
    const el = ev.target.closest('[data-fkey],[data-pg-toggle],[data-entity],[data-layout],[data-sql],[data-copy],[data-scroll],[data-itab],[data-ftab],[data-fall],[data-target-ext],[data-target-pkg],[data-lang-set],[data-random-ext],#theme-toggle,#ufield');
    if (!el) return;
    if (el.dataset.langSet) {
      if (ev.metaKey || ev.ctrlKey || ev.shiftKey || ev.altKey) return;
      ev.preventDefault();
      return setLang(el.dataset.langSet);
    }
    if (el.id === 'theme-toggle') return cycleTheme();
    if (el.hasAttribute('data-random-ext')) {
      const packed = catalog.ext.filter(x => x.avail);
      const rest = catalog.ext.filter(x => !x.avail);
      const pool = Math.random() * (packed.length * 5 + rest.length) < packed.length * 5 && packed.length ? packed : rest;
      const pick = (pool.length ? pool : catalog.ext)[Math.floor(Math.random() * (pool.length || catalog.ext.length))];
      if (pick) location.href = extHref(pick.name);
      return;
    }
    if (el.dataset.scroll) {
      const target = document.getElementById(el.dataset.scroll);
      if (target) target.scrollIntoView({ behavior: 'smooth', block: 'start' });
      return;
    }
    if (el.id === 'ufield') {
      const e = fieldHit(ev);
      if (e) location.href = extHref(e.name);
      return;
    }
    if (el.dataset.fkey) {
      const k = el.dataset.fkey, v = el.dataset.fval;
      S[k] = S[k] === v ? '' : v;
      renderDynamic(); return;
    }
    if (el.dataset.pgToggle !== undefined) {
      const pg = pgMajor(el.dataset.pgToggle);
      const selected = new Set(parsePGs(S.pg));
      if (!pg) selected.clear();
      else if (selected.has(pg)) selected.delete(pg);
      else selected.add(pg);
      S.pg = [...selected].sort((a, b) => comparePG(b, a)).join(',');
      renderDynamic(); return;
    }
    if (el.dataset.entity) { S.entity = el.dataset.entity; renderDynamic(); return; }
    if (el.dataset.layout) { S.layout = el.dataset.layout; renderDynamic(); return; }
    if (el.dataset.sql) {
      copyText(el.dataset.sql, ok => {
        if (!ok) return;
        const r = el.querySelector('.rcount');
        if (r) { const old = r.textContent; r.textContent = t('search.copied'); r.classList.add('copied'); setTimeout(() => { r.textContent = old; r.classList.remove('copied'); }, 1200); }
      });
      return;
    }
    if (el.dataset.copy) {
      const old = el.textContent;
      copyText(el.dataset.copy, ok => {
        if (ok) { el.textContent = 'copied ✓'; el.classList.add('ok'); setTimeout(() => { el.textContent = old; el.classList.remove('ok'); }, 1200); }
      });
      return;
    }
    if (el.dataset.targetExt || el.dataset.targetPkg) {
      const install = document.getElementById(el.dataset.targetExt ? 'd-install' : 'p-install');
      if (install) install.scrollIntoView({ behavior: 'smooth', block: 'center' });
      return;
    }
    if (el.dataset.itab !== undefined) {
      const box = el.closest('.install');
      box.querySelectorAll('[data-itab]').forEach(b => b.setAttribute('aria-selected', b === el));
      box.querySelectorAll('[data-ipane]').forEach(p => { p.hidden = p.dataset.ipane !== el.dataset.itab; });
      return;
    }
    if (el.dataset.ftab !== undefined) {
      const box = el.closest('.file-browser');
      if (!box) return;
      box.querySelectorAll('[data-ftab]').forEach(b => b.setAttribute('aria-selected', b === el));
      box.querySelectorAll('[data-fpane]').forEach(p => { p.hidden = p.dataset.fpane !== el.dataset.ftab; });
      return;
    }
    if (el.dataset.fall !== undefined) {
      const wrap = el.closest('.files-wrap');
      if (!wrap) return;
      wrap.classList.toggle('show-all');
      const total = wrap.querySelectorAll('tbody tr').length;
      el.textContent = wrap.classList.contains('show-all') ? t('files.collapse') : t('files.showall', { n: total });
    }
  });

  document.addEventListener('change', ev => {
    const el = ev.target.closest('[data-skey]');
    if (!el) return;
    S[el.dataset.skey] = el.value;
    renderDynamic();
  });

  document.addEventListener('input', ev => {
    const input = ev.target.closest('[data-dim-search]');
    if (!input) return;
    const query = input.value.trim().toLowerCase();
    const rows = [...document.querySelectorAll('[data-dim-row]')];
    let shown = 0;
    for (const row of rows) {
      row.hidden = query !== '' && !row.dataset.dimValue.includes(query);
      if (!row.hidden) shown++;
    }
    const count = document.querySelector('[data-dim-count]');
    if (count) count.textContent = t('dim.showing', { shown: fmtInt(shown), all: fmtInt(rows.length) });
  });

  document.addEventListener('keydown', ev => {
    if (ev.key === '/' && !ev.metaKey && !ev.ctrlKey && !ev.altKey) {
      const tag = (document.activeElement && document.activeElement.tagName) || '';
      if (tag === 'INPUT' || tag === 'TEXTAREA' || tag === 'SELECT') return;
      ev.preventDefault();
      const target = SSR === 'home' ? document.getElementById('q') : document.getElementById('nav-q');
      if (target) target.focus();
    }
  });

  document.addEventListener('mousemove', ev => {
    const cv = ev.target.id === 'ufield' ? ev.target : null;
    if (cv) {
      const e = fieldHit(ev);
      if (e) {
        setFieldHover(e.name);
        showTip('<b>' + esc(e.name) + '</b> <span style="color:var(--c-' + esc(e.cat) + ')">' + esc(e.cat) + '</span><br><span class="d">' + esc(desc(e)) + '</span>', ev.clientX, ev.clientY);
        cv.style.cursor = 'pointer';
      } else {
        setFieldHover(null);
        hideTip();
        cv.style.cursor = 'crosshair';
      }
      return;
    }
    const el = ev.target.closest('[data-tip]');
    if (el && el.dataset.tip) showTip(esc(el.dataset.tip), ev.clientX, ev.clientY);
    else hideTip();
  });
  document.addEventListener('mouseout', ev => { if (!ev.relatedTarget) hideTip(); });
}

/* ---------------- boot ---------------- */
const BOOT_CACHE_KEY = 'pgext.boot.v6';

function bootError(err) {
  const box = document.getElementById('dynamic');
  if (!box) return;
  box.innerHTML = hydrateErr(err) + '<button class="chip" id="boot-retry">↻ ' + t('boot.retry') + '</button>';
  document.getElementById('boot-retry').addEventListener('click', boot);
}

// Server-rendered detail pages count a visit as soon as they load.
function recordVisit() {
  const name = APP && APP.dataset.visit;
  if (!name) return;
  fetch('/api/v1/ext/' + encodeURIComponent(name) + '/visit', { method: 'POST' })
    .then(res => res.ok ? res.json() : null)
    .then(v => {
      const chip = document.getElementById(SSR === 'pkg' ? 'p-visits' : 'd-visits');
      if (!v || !chip) return;
      chip.hidden = false;
      chip.innerHTML = ICON_EYE + fmtInt(v.visits);
      chip.dataset.tip = fmtInt(v.visits) + ' ' + t('ext.visits');
    }).catch(() => {});
}

async function boot() {
  let cached = null;
  try { cached = JSON.parse(localStorage.getItem(BOOT_CACHE_KEY) || 'null'); } catch (e) {}
  if (cached && Array.isArray(cached.rows) && cached.rows.length && cached.rows[0].length >= 34) {
    try { decodeBoot(cached); await route(); } catch (e) { cached = null; }
  } else { cached = null; }
  try {
    const headers = { Accept: 'application/json' };
    if (cached && cached.version) headers['If-None-Match'] = '"b35-' + cached.version + '"';
    const res = await fetch('/api/v1/bootstrap?fmt=b35', { headers });
    if (res.status === 304) return;
    if (!res.ok) throw new Error('HTTP ' + res.status);
    const b = await res.json();
    decodeBoot(b);
    try { localStorage.setItem(BOOT_CACHE_KEY, JSON.stringify(b)); } catch (e) {}
    await route();
  } catch (err) {
    if (!cached) bootError(err);
  }
}

if (typeof document !== 'undefined' && !redirectHome() && !migrateLegacyHash()) {
  bindNavigation();
  refreshAppearance();
  window.matchMedia('(prefers-color-scheme: dark)').addEventListener('change', refreshAppearance);
  attachEvents();
  bindNavSearch();
  if (SSR === 'home') {
    readState(new URLSearchParams(location.search));
    document.getElementById('q').value = S.q;
    bindSearch();
  } else if (SSR === 'matrix') {
    hydrateGlobalMatrix().then(restoreLangScroll);
  } else if (repo && MATRIX_REPO_VIEWS[repo]) {
    hydrateRepoMatrix(repo).then(restoreLangScroll);
  } else if (!repo) {
    restoreLangScroll();
  }
  gaPageView(location.pathname);
  recordVisit();
  boot();
}
