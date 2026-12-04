/* ================================================================
   Pure formatting, escaping, URL, hue and clipboard utilities.
   ================================================================ */
import { loc } from './i18n.js';

const ESC_MAP = { '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' };
export const esc = s => String(s == null ? '' : s).replace(/[&<>"']/g, m => ESC_MAP[m]);
export const fmtNum = n => n == null ? '—' : n >= 1000 ? (n / 1000).toFixed(n >= 10000 ? 0 : 1) + 'k' : String(n);
export const fmtInt = n => n == null ? '—' : String(n).replace(/\B(?=(\d{3})+(?!\d))/g, ',');
export const starOf = e => (e && e.stars != null ? e.stars : -1);

// Keep integer majors numeric in the API and preserve the spelling of older lines.
export function pgMajor(raw) {
  const s = String(raw);
  if (/^[1-9]\d?$/.test(s)) return Number(s);
  if (/^[1-9]\.(?:0|[1-9]\d?)$/.test(s)) return s;
  return null;
}

export const comparePG = (a, b) => String(a).localeCompare(String(b), 'en', { numeric: true });

function consecutivePG(a, b) {
  const [am, an] = String(a).split('.').map(Number);
  const [bm, bn] = String(b).split('.').map(Number);
  if (an === undefined || bn === undefined) return an === bn && bm === am + 1;
  return am === bm && bn === an + 1;
}

export function pgRange(values) {
  const pgs = [...new Set(values || [])].sort(comparePG);
  const runs = [];
  for (let i = 0; i < pgs.length; i++) {
    const first = pgs[i];
    while (i + 1 < pgs.length && consecutivePG(pgs[i], pgs[i + 1])) i++;
    runs.push(first === pgs[i] ? String(first) : first + '–' + pgs[i]);
  }
  return runs.join(', ') || '—';
}

export const extHref = n => loc('/ext/' + encodeURIComponent(n));
export const pkgHref = n => loc('/pkg/' + encodeURIComponent(n));
export const dimHref = n => loc('/list/' + encodeURIComponent(n));
export const catVar = c => 'style="--seg:var(--c-' + esc(c) + ')"';

/* Dimension hues: cool = permissive/common, warm = copyleft/modern,
   red = restrictive/rare, violet = commercial/exotic. */
export function licenseHue(v) {
  const s = (v || '').toLowerCase();
  if (!s || s === 'unknown') return '';
  if (s.startsWith('postgresql')) return 'pgblue';
  if (s.startsWith('mit')) return 'blue';
  if (/^(bsd|0bsd|isc|zlib|unlicense|cc0|wtfpl|public)/.test(s)) return 'cyan';
  if (s.startsWith('apache')) return 'green';
  if (/^(mpl|epl|cddl|osl)/.test(s)) return 'teal';
  if (/^(artistic|eupl|cecill)/.test(s)) return 'olive';
  if (s.startsWith('lgpl')) return 'amber';
  if (s.startsWith('gpl')) return 'orange';
  if (s.startsWith('agpl')) return 'red';
  return 'violet';
}

const LANG_HUES = {
  C: 'blue', 'C++': 'indigo', SQL: 'green', 'PL/pgSQL': 'teal', Go: 'teal',
  Rust: 'orange', Python: 'amber', JavaScript: 'amber', TypeScript: 'amber',
  Java: 'red', R: 'red', Ruby: 'red', Shell: 'maroon', Perl: 'maroon', Data: 'slate'
};
const REPO_HUES = { PGDG: 'pgblue', PIGSTY: 'green', CONTRIB: 'pgnavy', MIXED: 'teal' };

export const langHue = v => LANG_HUES[v] || (v ? 'red' : '');
export const repoHue = v => REPO_HUES[v] || '';
export const hueVar = h => h ? 'style="--seg:var(--h-' + h + ')"' : '';

export function dimSeg(dim, v) {
  if (dim === 'category') return 'var(--c-' + v + ')';
  const h = dim === 'license' ? licenseHue(v) : dim === 'lang' ? langHue(v) : dim === 'repo' ? repoHue(v) : '';
  return h ? 'var(--h-' + h + ')' : '';
}

export const debounce = (fn, ms) => { let h; return (...a) => { clearTimeout(h); h = setTimeout(() => fn(...a), ms); }; };

export const osLabel = os => {
  const [base, arch] = String(os || '').split('.');
  const family = base.startsWith('el') ? 'EL ' + base.slice(2)
    : base.startsWith('d') ? 'Debian ' + base.slice(1)
    : base.startsWith('u') ? 'Ubuntu ' + base.slice(1) : base;
  return family + (arch ? ' · ' + arch : '');
};


export function copyText(txt, cb) {
  const done = ok => cb && cb(ok);
  if (typeof navigator !== 'undefined' && navigator.clipboard && navigator.clipboard.writeText) {
    navigator.clipboard.writeText(txt).then(() => done(true), () => done(false));
  } else if (typeof document !== 'undefined') {
    const ta = document.createElement('textarea');
    ta.value = txt; ta.style.position = 'fixed'; ta.style.opacity = '0';
    document.body.appendChild(ta); ta.select();
    let ok = false; try { ok = document.execCommand('copy'); } catch (e) {}
    ta.remove(); done(ok);
  } else {
    done(false);
  }
}

export function mdSafeURL(raw) {
  const url = String(raw || '').trim().replace(/^<|>$/g, '');
  return /^(https?:\/\/|mailto:|\/|#)/i.test(url) ? url : '';
}
