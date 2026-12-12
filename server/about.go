/*
Copyright 2018-2026 Ruohang Feng <rh@vonng.com>
*/
package server

func (c rc) aboutHTML() string {
	out := func(href, label, text string) string {
		return `<li><span class="tag">` + label + `</span><a href="` + href + `" target="_blank" rel="noopener">` + text + ` ↗</a></li>`
	}
	return `<article class="page wrap">` +
		`<header class="page-head"><p class="eyebrow">pgext.cloud</p>` +
		`<h1>` + c.t("about.title") + `</h1><p class="lede">` +
		c.t("about.lede") + `</p></header>` +
		`<div class="about-cols">` +
		`<div><h3>` + c.t("about.what") + `</h3>` +
		`<p>` + c.t("about.census", "all", fmtInt(len(c.snap.Exts)), "avail", fmtInt(c.snap.CountPackaged), "os", fmtInt(len(c.snap.OSs)), "pg", fmtInt(len(c.snap.PGs))) + `</p>` +
		`<p>` + c.t("about.site") +
		`<a href="https://medium.com/@fengruohang/postgres-is-eating-the-database-world-157c204dcfc4" target="_blank" rel="noopener"><i>PostgreSQL is eating the Database World</i> ↗</a></p>` +
		`<a class="about-eco" href="` + c.u("/matrix") + `"><img src="https://pigsty.io/img/pigsty/ecosystem.png" alt="` + esc(c.t("about.ecosystem")) + `" loading="lazy"></a>` +
		`</div>` +
		`<div><h3>` + c.t("about.highlights") + `</h3><ul class="roadmap about-highlights">` +
		`<li><span class="tag">catalog</span>` + c.t("about.packaged", "avail", fmtInt(c.snap.CountPackaged)) + `</li>` +
		`<li><span class="tag">native</span>` + c.t("about.native") + `</li>` +
		`<li><span class="tag">pig</span><a href="` + c.t("about.pigUrl") + `" target="_blank" rel="noopener">` + c.t("about.pig") + ` ↗</a></li>` +
		`<li><span class="tag">pgdg</span>` + c.t("about.pgdg") + `</li>` +
		`<li><span class="tag">cdn</span>` + c.t("about.cdn") + `</li>` +
		`<li><span class="tag">oss</span>` + c.t("about.oss") + `</li>` +
		`</ul></div>` +
		`<div><h3>` + c.t("about.start") + `</h3>` +
		mdCodeHTML(`bash`, "curl -fsSL https://repo.pigsty.io/pig | bash  # install pig cli\npig repo set                  # setup package repositories\npig install pg18              # install PostgreSQL 18\npig install pg_duckdb -v 18    # install pg_duckdb for PG 18") +
		`<p><a href="` + c.t("about.startUrl") + `" target="_blank" rel="noopener">` + c.t("about.guide") + ` ↗</a></p></div>` +
		`<div><h3>` + c.t("about.build") + `</h3>` +
		`<p>` + c.t("about.buildIntro") + `</p>` +
		mdCodeHTML(`bash`, "pgext env repo\npgext env tool --pg 18\npgext env spec\npgext pkg pgvector --pg 18") +
		`<p><a href="https://github.com/pgsty/pgext/blob/v1.9.1/docs/build-workflow.md" target="_blank" rel="noopener">` + c.t("about.workflow") + ` ↗</a></p></div>` +
		`<div><h3>` + c.t("about.friends") + `</h3><ul class="roadmap">` +
		out(`https://pigsty.io`, `pigsty.io`, c.t("about.pigsty")) +
		out(`https://pigsty.cc`, `pigsty.cc`, c.t("about.china")) +
		out(c.t("about.pigUrl"), `pig.pgsty.com`, c.t("about.pigManager")) +
		out(`https://github.com/pgsty/pgext`, `github`, c.t("about.github")) +
		`</ul></div>` +
		`<div><h3>` + c.t("about.data") + `</h3>` +
		`<p>` + c.t("about.csv") + `</p>` +
		`<p><a href="https://github.com/pgsty/pgext/tree/main/db" target="_blank" rel="noopener">github.com/pgsty/pgext/tree/main/db ↗</a></p></div>` +
		`<div><h3>` + c.t("about.api") + `</h3><ul class="roadmap">` +
		`<li><span class="tag">GET</span><code>/api/v1/ext?q=vector&cate=RAG</code></li>` +
		`<li><span class="tag">GET</span><code>/api/v1/ext/postgis</code></li>` +
		`<li><span class="tag">GET</span><code>/api/v1/ext/postgis/matrix</code></li>` +
		`<li><span class="tag">GET</span><code>/api/v1/ext/postgis/files?pg=18</code></li>` +
		`<li><span class="tag">GET</span><code>/api/v1/ext/postgis/doc?lang=zh</code></li>` +
		`<li><span class="tag">GET</span><code>/api/v1/matrix</code></li>` +
		`</ul></div>` +
		`</div>` +
		`<p class="universe-note" style="margin-top:34px">` + c.t("about.snapshot", "date", c.snapshotDate()) + `</p>` +
		`</article>`
}
