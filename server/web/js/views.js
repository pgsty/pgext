/* ================================================================
   Interactive home filters, result lists and universe dot-field canvas.
   ================================================================ */
import { esc, fmtInt, dimHref, licenseHue, langHue, dimSeg } from './util.js';
import { t, catName, loc } from './i18n.js';
import { catalog, S, effSort, parsePGs } from './state.js';
import { DIMS, dimValueName, dimValues, scopeMatch, runFilter, projectGroups, buildSQL } from './filter.js';
import { tileHTML, packageTileHTML, packageRowHTML, extTableHTML } from './components.js';

/* ---------------- home ---------------- */
export function dynamicHTML() {
  const { f, list } = runFilter();
  const { sql, html: sqlHTML } = buildSQL(f, list.length);
  const sortOpts = [['name', t('sort.name')], ['stars', t('sort.stars')], ['updated', t('sort.updated')]].map(([v, l]) =>
    '<option value="' + v + '"' + (effSort() === v ? ' selected' : '') + '>' + l + '</option>').join('');

  const scopedEXT = S.scope ? catalog.ext.filter(e => scopeMatch(e, S.scope)) : catalog.ext;
  const countMap = dim => new Map(dimValues(dim, scopedEXT).map(x => [String(x.v), x.n]));
  const button = (key, value, label, on, count, cls, style, tip) => {
    const data = key === 'pg' ? ' data-pg-toggle="' + esc(value) + '"' : ' data-fkey="' + key + '" data-fval="' + esc(value) + '"';
    return '<button class="facet-btn' + (cls ? ' ' + cls : '') + '"' + data + ' aria-pressed="' + on + '"'
      + (style ? ' style="' + esc(style) + '"' : '') + (tip ? ' data-tip="' + esc(tip) + '"' : '') + '>'
      + (cls === 'category' || cls === 'hued' ? '<i></i>' : '') + '<span>' + label + '</span>'
      + (count == null ? '' : '<small>' + fmtInt(count) + '</small>') + '</button>';
  };
  const huedButton = (key, value, label, on, count, hue) =>
    button(key, value, label, on, count, hue ? 'hued' : '', hue ? '--seg:var(--h-' + hue + ')' : '');
  const any = (key, on) => button(key, '', t('filter.any'), on, null, 'any');
  const row = (label, values, cls, href) => '<div class="facet-row' + (cls ? ' ' + cls : '') + '"><div class="facet-name">'
    + (href ? '<a class="facet-head" href="' + href + '"><b>' + label + '</b><i>→</i></a>' : '<b>' + label + '</b>')
    + '</div><div class="facet-values">' + values + '</div></div>';

  const scopeValues = [
    ['', t('chip.all'), catalog.nAll], ['packaged', t('chip.packaged'), catalog.nAvail], ['unpacked', t('chip.unpacked'), catalog.nAll - catalog.nAvail],
    ['kernel', t('chip.kernel'), catalog.nKernel], ['vendor', t('chip.vendor'), catalog.nVendor], ['contrib', t('chip.contrib'), catalog.nContrib]
  ].map(([v, label, count]) => v === 'contrib'
    ? huedButton('scope', v, label, S.scope === v, count, 'pgnavy')
    : button('scope', v, label, S.scope === v, count)).join('');

  const catCounts = countMap('category');
  const categoryValues = any('cat', !S.cat) + catalog.catOrder.map(c =>
    button('cat', c, '<code>' + esc(c) + '</code>', S.cat === c, catCounts.get(c) || 0, 'category', '--seg:var(--c-' + c + ')', catName(c))).join('');

  const pgCounts = countMap('pg'), selectedPGs = parsePGs(S.pg);
  const pgValues = parsePGs([...catalog.pgs, ...pgCounts.keys(), ...selectedPGs].join(','));
  const pgButtons = button('pg', '', t('filter.any'), !selectedPGs.length, null, 'any')
    + pgValues.map(pg => button('pg', String(pg), 'PG ' + pg, selectedPGs.includes(pg), pgCounts.get(String(pg)) || 0)).join('');

  const langCounts = countMap('lang');
  const langButtons = any('lang', !S.lang) + [...langCounts.entries()]
    .map(([v, count]) => huedButton('lang', v, esc(v), S.lang === v, count, langHue(v))).join('');

  const allLicenses = dimValues('license', scopedEXT);
  const licenses = allLicenses.filter(x => x.n > 2);
  if (S.license && !licenses.some(x => x.v === S.license)) {
    licenses.push(allLicenses.find(x => x.v === S.license) || { v: S.license, n: 0 });
  }
  const licenseButtons = any('license', !S.license)
    + '<span class="facet-sub">' + licenses.map(x => huedButton('license', x.v, esc(x.v), S.license === x.v, x.n, licenseHue(x.v))).join('')
    + '<a class="facet-more" href="' + dimHref('license') + '">' + t('filter.license.more', { n: fmtInt(allLicenses.length) }) + '</a></span>';

  const facets = '<section class="facet-panel" aria-label="filters">'
    + row(t('filter.scope'), scopeValues, 'scope-facet', dimHref('distribution'))
    + row(t('filter.category'), categoryValues, 'category-facet', dimHref('category'))
    + row(t('filter.license'), licenseButtons, 'license-facet', dimHref('license'))
    + row(t('filter.lang'), langButtons, 'lang-facet', dimHref('lang'))
    + row(t('filter.pg'), pgButtons, 'pg-facet', dimHref('pg')) + '</section>';

  const projects = S.entity === 'pkg' ? projectGroups(list) : [];
  const itemTotal = S.entity === 'pkg' ? projects.length : list.length;
  let results;
  if (!itemTotal) {
    results = '<div class="result-empty">' + t('wall.empty') + '</div>';
  } else if (S.entity === 'pkg' && S.layout === 'card') {
    results = '<ul class="wall ext-wall pkg-wall">' + projects.map(packageTileHTML).join('') + '</ul>';
  } else if (S.entity === 'pkg') {
    results = '<div class="rows"><div class="rows-scroll"><table class="ext-table pkg-table"><thead><tr>'
      + '<th>' + t('rows.package') + '</th><th>' + t('rows.desc') + '</th><th>' + t('rows.cat') + '</th>'
      + '<th>' + t('rows.license') + '</th><th>' + t('rows.pg') + '</th><th>' + t('rows.stars') + '</th>'
      + '</tr></thead><tbody>' + projects.map(packageRowHTML).join('') + '</tbody></table></div></div>';
  } else if (S.layout === 'list') {
    results = extTableHTML(list);
  } else {
    results = '<ul class="wall ext-wall">' + list.map(tileHTML).join('') + '</ul>';
  }

  const advanced = [
    ['repo', 'repo'], ['lifecycle', 'lifecycle'], ['os', 'os'], ['kind', 'kind'],
    ['vendor', 'vendor'], ['kernel', 'kernel'], ['tag', 'tag'], ['pkg', 'package'],
    ['capability', 'capability'], ['build', 'build'], ['docs', 'docs'], ['relation', 'relation'],
    ['pgrx', 'pgrx'], ['active', 'activity']
  ].filter(([key]) => S[key]);
  const activeFilters = advanced.length
    ? '<div class="active-filters"><span>' + t('filter.active') + '</span>' + advanced.map(([key, dim]) => {
      const seg = dimSeg(dim, S[key]);
      return '<button data-fkey="' + key + '" data-fval="' + esc(S[key]) + '"><b>' + t(DIMS[dim].label) + '</b>'
        + '<code' + (seg ? ' style="color:' + seg + '"' : '') + '>' + esc(dimValueName(dim, S[key])) + '</code><i>×</i></button>';
    }).join('') + '</div>'
    : '';
  const toolbar = '<div class="catalog-toolbar"><div class="result-summary"><strong>' + fmtInt(itemTotal) + '</strong><span>'
    + t(S.entity === 'pkg' ? 'filter.results.pkg' : 'filter.results.ext') + '</span></div><div class="catalog-controls">'
    + '<a class="dimension-link" href="' + loc('/list') + '">＋ ' + t('filter.dimensions') + '</a>'
    + '<label class="sortctl"><span>' + t('sort.label') + '</span>'
    + '<select data-skey="sort" aria-label="sort">' + sortOpts + '</select></label>'
    + '<span class="viewtoggle" role="group" aria-label="catalog entity">'
    + '<button data-entity="ext" aria-pressed="' + (S.entity === 'ext') + '">' + t('view.ext') + '</button>'
    + '<button data-entity="pkg" aria-pressed="' + (S.entity === 'pkg') + '">' + t('view.pkg') + '</button></span>'
    + '<span class="viewtoggle" role="group" aria-label="layout">'
    + '<button data-layout="card" aria-pressed="' + (S.layout === 'card') + '">' + t('view.card') + '</button>'
    + '<button data-layout="list" aria-pressed="' + (S.layout === 'list') + '">' + t('view.list') + '</button></span></div></div>';

  return '<button class="sql-readout" data-sql="' + esc(sql) + '" title="' + esc(t('search.copy')) + '">' + sqlHTML + '</button>'
    + activeFilters + facets + toolbar + results;
}

/* ---------------- universe dot-field canvas ---------------- */
let ucells = null;
let rafPending = false;

export function drawField(forceColors = false) {
  const cv = document.getElementById('ufield');
  if (!cv) return;
  const dpr = window.devicePixelRatio || 1;
  const W = cv.clientWidth || cv.parentElement.clientWidth;
  const pitch = W > 900 ? 8 : W > 560 ? 7 : 6;
  const dot = pitch - 2;
  const cols = Math.max(24, Math.floor(W / pitch));

  // Rebuild cell coordinates and CSS color palette only when layout, catalog
  // or theme changes — hover redraws reuse both without getComputedStyle.
  if (!ucells || forceColors || ucells.W !== W || ucells.dpr !== dpr || ucells.src !== catalog.ufield) {
    const root = getComputedStyle(document.documentElement);
    const colors = {};
    for (const c of catalog.catOrder) colors[c] = root.getPropertyValue('--c-' + c).trim() || '#888';
    const cells = [];
    const byPos = new Map();
    let cell = 0, prevCat = null;
    for (const e of catalog.ufield) {
      if (prevCat && e.cat !== prevCat) cell += 1;
      const col = cell % cols, row = Math.floor(cell / cols);
      const item = { col, row, e };
      cells.push(item);
      byPos.set(row * cols + col, e);
      prevCat = e.cat; cell++;
    }
    const H = (Math.floor(cell / cols) + 1) * pitch;
    cv.width = W * dpr; cv.height = H * dpr;
    cv.style.height = H + 'px';
    ucells = { cells, byPos, colors, pitch, dot, cols, W, H, dpr, src: catalog.ufield, hoverName: ucells ? ucells.hoverName : null };
  }

  const ctx = cv.getContext('2d');
  ctx.setTransform(dpr, 0, 0, dpr, 0, 0);
  ctx.clearRect(0, 0, ucells.W, ucells.H);
  const hov = ucells.hoverName;
  for (const c of ucells.cells) {
    ctx.fillStyle = ucells.colors[c.e.cat];
    const x = c.col * ucells.pitch, y = c.row * ucells.pitch;
    if (hov && c.e.name === hov) {
      ctx.globalAlpha = 1;
      ctx.fillRect(x - 1, y - 1, ucells.dot + 2, ucells.dot + 2);
    } else {
      ctx.globalAlpha = c.e.avail ? 0.95 : 0.45;
      ctx.fillRect(x, y, ucells.dot, ucells.dot);
    }
  }
  ctx.globalAlpha = 1;
}

export function setFieldHover(name) {
  if (!ucells || ucells.hoverName === name) return;
  ucells.hoverName = name;
  if (rafPending) return;
  rafPending = true;
  requestAnimationFrame(() => { rafPending = false; drawField(false); });
}

export function fieldHit(ev) {
  if (!ucells) return null;
  const cv = document.getElementById('ufield');
  if (!cv) return null;
  const r = cv.getBoundingClientRect();
  const col = Math.floor((ev.clientX - r.left) / ucells.pitch);
  const row = Math.floor((ev.clientY - r.top) / ucells.pitch);
  if (col < 0 || col >= ucells.cols || row < 0) return null;
  return ucells.byPos.get(row * ucells.cols + col) || null;
}
