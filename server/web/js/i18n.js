/* ================================================================
   Bilingual UI dictionary, page language and localized link helpers.
   ================================================================ */

import DICT from './dict.js';

// The vocabulary lives in dict.js, shared verbatim with the Go server.
export const CAT_NAMES = DICT.cats;
export const I18N = DICT.ui;

/* The page language is the URL's: Chinese pages live under /zh, English at
   the root. Visitor preferences only decide where main.js sends a visitor. */
let lang = typeof location !== 'undefined' && /^\/zh(?=\/|$)/.test(location.pathname) ? 'zh' : 'en';

export const getLang = () => lang;
export function setLangValue(next) {
  if (next === 'zh' || next === 'en') lang = next;
}

// Only the bare home page negotiates language. Shared links keep their URL.
export function preferredHomePath({ pathname, search, hash }, stored, languages) {
  if (pathname !== '/' || search || hash || stored === 'en') return '';
  return stored === 'zh' || languages.some(lang => /^zh\b/i.test(lang)) ? '/zh/' : '';
}

/* loc places a local path in the page language: '/ext/x' → '/zh/ext/x',
   '/' → '/zh/', '/?tag=x' → '/zh/?tag=x'. Other URLs pass through. */
export function loc(path) {
  const p = String(path);
  if (lang !== 'zh' || !p.startsWith('/') || p.startsWith('//')) return p;
  return p === '/' || p[1] === '?' || p[1] === '#' ? '/zh/' + p.slice(1) : '/zh' + p;
}

export function t(k, vars) {
  const pair = I18N[k];
  let s = pair ? pair[lang === 'zh' ? 1 : 0] : k;
  if (vars) for (const [kk, vv] of Object.entries(vars)) s = s.replaceAll('{' + kk + '}', vv);
  return s;
}

export const bi = (en, zh) => (lang === 'zh' ? zh : en);
export const catName = c => { const p = CAT_NAMES[c]; return p ? p[lang === 'zh' ? 1 : 0] : c; };
export const desc = e => (lang === 'zh' && e.zh) ? e.zh : (e.en || e.zh || '');
