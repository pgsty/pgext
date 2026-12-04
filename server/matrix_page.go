/*
Copyright 2018-2026 Ruohang Feng <rh@vonng.com>
*/
package server

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"strconv"
	"strings"
)

func skeleton(lines int) string {
	var b strings.Builder
	b.WriteString(`<div class="skel">`)
	for i := 0; i < lines; i++ {
		b.WriteString(`<div class="bar" style="width:` + strconv.Itoa(55+i*17%40) + `%"></div>`)
	}
	return b.String() + "</div>"
}

func (c rc) globalMatrixShellHTML() string {
	combos := len(c.snap.OSs) * len(c.snap.PGs)
	return `<article class="page wrap page-wide gmx-page"><header class="page-head"><p class="eyebrow">` + c.t("gmx.eyebrow") + `</p><div class="gmx-titleline"><div><h1>` + c.t("gmx.title") + `</h1><p class="gmx-lede">` + c.t("gmx.lede", "pkgs", fmtInt(c.snap.CountPackages), "combos", fmtInt(combos)) + `</p></div><a class="gmx-api" href="/api/v1/matrix" target="_blank" rel="noopener">` + c.t("gmx.api") + ` ↗</a></div></header><div id="gmx-root">` + skeleton(7) + "</div></article>"
}

func (c rc) osNavHTML(current string) string {
	var bases []string
	for _, os := range c.snap.OSs {
		base, _, _ := strings.Cut(os, ".")
		if !slices.Contains(bases, base) {
			bases = append(bases, base)
		}
	}
	var b strings.Builder
	b.WriteString(`<nav class="os-nav" style="--os-cols:` + strconv.Itoa(max(len(bases), 1)) + `">`)
	for _, arch := range []string{"x86_64", "aarch64"} {
		for _, base := range bases {
			os := base + "." + arch
			if !slices.Contains(c.snap.OSs, os) {
				b.WriteString(`<span class="os-cell off"></span>`)
				continue
			}
			b.WriteString(`<a class="os-cell" href="` + esc(c.u("/os/"+encodeURIComponent(os))) + `" aria-current="` + strconv.FormatBool(os == current) + `">` + esc(os) + "</a>")
		}
	}
	return b.String() + "</nav>"
}

func sliceCell(row matrixRow, i int) string {
	code := byte('N')
	if i < len(row.Codes) {
		code = row.Codes[i]
	}
	class, label := "st-na", "N/A"
	switch code {
	case 'P', 'G':
		class, label = "org-pigsty", "✓"
		if code == 'G' {
			class = "org-pgdg"
		}
		if i < len(row.VIdx) {
			idx, err := strconv.ParseUint(row.VIdx[i:i+1], 36, 8)
			if err == nil && int(idx) < len(row.Versions) {
				label = esc(firstNonEmpty(row.Versions[idx], label))
			}
		}
	case 'M':
		class, label = "st-miss", "MISS"
	}
	return `<td><span class="cellv ` + class + `">` + label + "</span></td>"
}

func (a *api) sliceMatrixHTML(ctx context.Context, c rc, kind, value string) string {
	var data struct {
		PG   []int
		OS   []string
		Rows []matrixRow
	}
	payload, err := a.matrixPayload(ctx, false, matrixView{})
	if err == nil {
		err = json.Unmarshal(payload, &data)
	}
	if err != nil {
		return c.hydrateErr(err)
	}
	if len(data.PG) == 0 || len(data.OS) == 0 {
		return c.hydrateErr(errors.New("empty matrix payload"))
	}
	fixedPG := kind == "pg"
	var columns []int
	var headers strings.Builder
	corner := c.bi("PACKAGE / PG", "扩展包 / PG")
	if fixedPG {
		pg, _ := strconv.Atoi(value)
		pi := slices.Index(data.PG, pg)
		if pi >= 0 {
			for oi, os := range data.OS {
				base, arch, _ := strings.Cut(os, ".")
				columns = append(columns, oi*len(data.PG)+pi)
				headers.WriteString(`<th class="os-th-cell"><a class="os-th" href="` + esc(c.u("/os/"+encodeURIComponent(os))) + `"><b>` + esc(base) + "</b><span>" + esc(arch) + "</span></a></th>")
			}
		}
		corner = c.bi("PACKAGE / PLATFORM", "扩展包 / 平台")
	} else if oi := slices.Index(data.OS, value); oi >= 0 {
		for pi, pg := range data.PG {
			n := strconv.Itoa(pg)
			columns = append(columns, oi*len(data.PG)+pi)
			headers.WriteString(`<th><a href="` + c.u("/pg/"+n) + `">PG ` + n + "</a></th>")
		}
	}
	if len(columns) == 0 {
		return `<p class="empty-note">` + c.t("gmx.empty") + "</p>"
	}
	var b strings.Builder
	b.WriteString(`<div class="matrix-scroll"><table class="fmx slice-mx"><thead><tr><th class="corner">` + corner + "</th>" + headers.String() + "</tr></thead><tbody>")
	for _, row := range data.Rows {
		b.WriteString(`<tr><td class="oslab"><a href="` + esc(c.pkgHref(row.Pkg)) + `"><b>` + esc(row.Pkg) + "</b></a></td>")
		for _, i := range columns {
			b.WriteString(sliceCell(row, i))
		}
		b.WriteString("</tr>")
	}
	b.WriteString(`</tbody></table></div><div class="mx-legend">`)
	for _, item := range [][3]string{{"org-pgdg", "PGDG", "pgdg"}, {"org-pigsty", "PIGSTY", "pigsty"}, {"st-miss", "MISS", "miss"}, {"st-na", "N/A", "na"}} {
		b.WriteString(`<span><span class="cellv ` + item[0] + `">` + item[1] + "</span> " + c.t("mx.legend."+item[2]) + "</span>")
	}
	return b.String() + "</div>"
}
