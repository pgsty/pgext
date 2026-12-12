import assert from 'node:assert/strict';
import { test } from 'node:test';
import { setLangValue, loc, preferredHomePath } from './web/js/i18n.js';
import { extHref, dimHref, pgRange } from './web/js/util.js';
import { B, decodeBoot, S, resetState, readState } from './web/js/state.js';
import { projectGroups, runFilter, scopeMatch } from './web/js/filter.js';
import { hovercardHTML, pkgHovercardHTML } from './web/js/components.js';
import { dynamicHTML } from './web/js/views.js';

function fixture() {
  const row = (name, pkg, packaged, cat, flags = 0, overrides = {}) => {
    const r = Array(34).fill(null);
    Object.assign(r, { 0: name, 1: cat, 2: packaged, 4: 'MIT', 5: 'C', 13: [18, 17], 14: flags, 17: pkg, 18: name }, overrides);
    return r;
  };
  return {
    rows: [
      row('spatial', 'spatial', 1, 'GIS', 0, { 3: 'PGDG', 7: 0, 10: 'standard' }),
      row('spatial_helper', 'spatial', 1, 'GIS', 0, { 3: 'PGDG', 7: null, 10: 'standard' }),
      row('source_only', 'source_only', 0, 'GIS', 0, { 11: 'AWS', 10: 'puresql' }),
      row('contrib', 'contrib', 1, 'ADMIN', 2, { 3: 'CONTRIB', 7: 50, 10: 'standard' })
    ],
    cats: [{ name: 'GIS', count: 3 }, { name: 'ADMIN', count: 1 }],
    pg: [18, 17], os: ['el9.x86_64', 'el9.aarch64'],
    counts: { total: 999, packaged: 600, packages: 2, build_slots: 5 }
  };
}

for (const lang of ['en', 'zh']) {
  test('live scope and project counts (' + lang + ')', () => {
    resetState();
    setLangValue(lang);
    decodeBoot(fixture());
    assert.match(dynamicHTML(), /data-fval="packaged"[^>]*><span>[^<]+<\/span><small>3<\/small>/);
    S.scope = 'packaged';
    const filtered = dynamicHTML();
    assert.match(filtered, /class="result-summary"><strong>3<\/strong>/);
    assert.match(filtered, /data-fval="GIS"[^>]*>[\s\S]*?<small>2<\/small>/);
    S.entity = 'pkg';
    assert.match(dynamicHTML(), /class="result-summary"><strong>2<\/strong>/);
  });
}

test('filter and sort parity with Go backend', () => {
  setLangValue('en');
  decodeBoot(fixture());

  // Stars sort places 0-star entries ahead of unknown-star (null) entries.
  resetState();
  assert.deepEqual(runFilter().list.map(e => e.name), ['contrib', 'spatial', 'source_only', 'spatial_helper']);

  // Legacy scope=cloud normalizes to vendor; repo/kind matching is case-insensitive.
  readState(new URLSearchParams('scope=cloud&kind=PURESQL'));
  assert.equal(S.scope, 'vendor');
  assert.deepEqual(runFilter().list.map(e => e.name), ['source_only']);

  readState(new URLSearchParams('repo=pgdg'));
  assert.deepEqual(runFilter().list.map(e => e.name), ['spatial', 'spatial_helper']);
});

test('package hovercard shares body renderer without string slicing', () => {
  setLangValue('en');
  decodeBoot(fixture());
  const e = { name: 'spatial', pkg: 'spatial', cat: 'GIS', avail: true, repo: 'PGDG', license: 'MIT', lang: 'C', ver: '1.0', pg: [18], flags: 16, en: 'desc', active: '2026-01-01' };
  const extCard = hovercardHTML(e, null);
  const pkgCard = pkgHovercardHTML('spatial', [e], e, null);
  assert.match(extCard, /class="hc-title" href="\/ext\/spatial"/);
  assert.match(pkgCard, /class="hc-title" href="\/pkg\/spatial"/);
  assert.match(pkgCard, /class="hc-exts"/);
});

test('internal links follow the page language', () => {
  setLangValue('zh');
  assert.equal(loc('/'), '/zh/');
  assert.equal(loc('/?tag=vector'), '/zh/?tag=vector');
  assert.equal(loc('/matrix'), '/zh/matrix');
  assert.equal(extHref('pg_trgm'), '/zh/ext/pg_trgm');
  assert.equal(dimHref('license'), '/zh/list/license');
  assert.equal(loc('https://pig.pgsty.com'), 'https://pig.pgsty.com');
  assert.equal(loc('//cdn.example'), '//cdn.example');
  setLangValue('en');
  assert.equal(loc('/'), '/');
  assert.equal(extHref('pg_trgm'), '/ext/pg_trgm');
});

test('language preferences apply only to the bare home URL', () => {
  for (const [path, stored, languages, expected] of [
    ['/', 'en', ['zh-CN'], ''],
    ['/', 'zh', ['en-US'], '/zh/'],
    ['/', null, ['zh-TW'], '/zh/'],
    ['/', null, ['en-US'], ''],
    ['/zh/', 'en', ['en-US'], ''],
    ['/zh/ext/vector', 'en', ['en-US'], ''],
    ['/ext/vector', 'zh', ['zh-CN'], ''],
    ['/?lang=C', 'zh', ['zh-CN'], ''],
    ['/#/ext/vector', 'zh', ['zh-CN'], ''],
  ]) {
    assert.equal(preferredHomePath(new URL(path, 'https://example.test'), stored, languages), expected, path);
  }
});

test('historical release lines remain distinct in filters, facets and ranges', () => {
  resetState();
  const boot = fixture();
  boot.rows[0][13] = ['9.0', '9.1', '9.6', 16, 18];
  boot.rows[0][24] = [0];
  decodeBoot(boot);
  readState(new URLSearchParams('pg=9.0,9.6&layout=row'));
  assert.deepEqual(runFilter().list.map(e => e.name), ['spatial']);
  assert.match(dynamicHTML(), /data-pg-toggle="9.6" aria-pressed="true"/);
  assert.equal(pgRange(boot.rows[0][13]), '9.0–9.1, 9.6, 16, 18');
  readState(new URLSearchParams('pg=9.6&os=el9.x86_64'));
  assert.deepEqual(runFilter().list, []);
  readState(new URLSearchParams('pg=18&os=el9.x86_64'));
  assert.deepEqual(runFilter().list.map(e => e.name), ['spatial']);
});

test('PolarDB kernel components remain outside packaged and source-only counts', () => {
  const e = { name: 'pase', avail: false, kernel: 'polardb', buildbits: B.SOURCE,
    rpmPkg: 'polardb-$v', debPkg: 'polardb-$v' };
  assert.equal(scopeMatch(e, 'unpacked'), true);
  assert.equal(scopeMatch(e, 'packaged'), false);
  assert.equal(scopeMatch(e, 'source'), false);
  assert.equal(scopeMatch({ ...e, rpmPkg: '', debPkg: '' }, 'source'), true);
});

test('unrelated source projects do not inherit same-name packages', () => {
  resetState();
  setLangValue('en');
  const boot = fixture();
  const other = boot.rows[2];
  other[17] = 'spatial';
  other[7] = 100;
  boot.other_projects = { source_only: 'source_only' };
  boot.package_leads = { spatial: 'spatial' };
  [boot.rows[0], boot.rows[1]] = [boot.rows[1], boot.rows[0]];
  decodeBoot(boot);
  const groups = projectGroups(runFilter().list).filter(g => g.pkg === 'spatial');
  assert.equal(groups.length, 2);
  assert.deepEqual(groups[0].all.map(e => e.name), ['source_only']);
  assert.equal(groups[0].lead.name, 'source_only');
  assert.equal(groups[1].lead.name, 'spatial');
  assert.equal(groups[1].all.length, 2);
  S.entity = 'pkg';
  assert.match(dynamicHTML(), /data-hover-ext="source_only"><a class="card-cover" href="\/ext\/source_only"/);
  assert.match(dynamicHTML(), /data-hover-pkg="spatial"><a class="card-cover" href="\/pkg\/spatial"/);
});
