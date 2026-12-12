/*
Copyright 2018-2025 Ruohang Feng <rh@vonng.com>
*/
package cli

import (
	"context"
	"database/sql"
	"fmt"
	"path/filepath"
	"sort"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ExtensionGenerator generates Hugo content for PostgreSQL extensions
type ExtensionGenerator struct {
	Cache          *ExtensionCache
	OutputDir      string
	StubDir        string
	ChineseStubDir string
	Locale         DocsLocale
	catalogNames   map[string]bool
	DB             *pgxpool.Pool
}

// NewExtensionGenerator creates a new extension generator
func NewExtensionGenerator(cache *ExtensionCache, outputDir string) *ExtensionGenerator {
	return &ExtensionGenerator{
		Cache:     cache,
		OutputDir: outputDir,
		DB:        DB, // Use the global DB connection
	}
}

// GenerateExtensionPage generates a single extension detail page
func (g *ExtensionGenerator) GenerateExtensionPage(ctx context.Context, ext *Extension) error {
	stubs, err := g.usagePair(ext.Name)
	if err != nil {
		return err
	}
	packages, err := loadMemberPackages(ctx, ext.Name)
	if err != nil {
		return fmt.Errorf("load packages: %w", err)
	}
	binaries, err := LoadBinaries(ctx, ext.Name)
	if err != nil {
		return fmt.Errorf("load binaries: %w", err)
	}
	siblings := g.Cache.GetSiblingExtensions(ext.Pkg, ext.Name)
	return g.writePair(ext, stubs, func(page ExtensionGenerator) string {
		return page.generateExtensionContent(ext, packages, binaries, siblings)
	})
}

func (g *ExtensionGenerator) generateExtensionContent(ext *Extension, packages []*PkgInfo, binaries []*Binary, siblings []*Extension) string {
	var b strings.Builder

	// Frontmatter
	b.WriteString(g.generateFrontmatter(ext))

	// Overview section
	b.WriteString(g.generateOverview(ext))

	// Attributes section
	b.WriteString(g.generateAttributes(ext))

	// Relationships section
	if rel := g.generateRelationships(ext, siblings); rel != "" {
		b.WriteString(rel)
	}

	// Comment note
	if note := g.generateCommentNote(ext); note != "" {
		b.WriteString(note)
	}

	// Packages section
	b.WriteString(g.generatePackagesTable(ext, packages))

	// For non-contrib extensions, add detailed availability info
	if !ext.Contrib {
		b.WriteString(g.generateAvailabilityMatrix(packages, binaries))
		b.WriteString(g.generatePackageDetailsTabs(ext.Name, packages, binaries))
	} else {
		b.WriteString(g.generateContribTip(ext))
	}

	// Source section
	if source := g.generateSourceSection(ext); source != "" {
		b.WriteString(source)
	}

	// Install section
	b.WriteString(g.generateInstallSection(ext))

	return b.String()
}

func (g *ExtensionGenerator) generateFrontmatter(ext *Extension) string {
	categoryTitle := "Unknown"
	if ext.Category.Valid {
		// Category codes are canonical display labels (for example RAG, GIS).
		categoryTitle = ext.Category.String
	}

	desc := g.Locale.extDesc(ext)
	subtitle := fmt.Sprintf("**%s** · %s", ext.Pkg, desc)
	if ext.URL.String != "" {
		subtitle = fmt.Sprintf("[**%s**](%s) · %s", ext.Pkg, ext.URL.String, desc)
	}

	// The four catalog dimensions are Hugo taxonomies, so every dimension the
	// site filters by — category, language, licence, repository — has real
	// term pages instead of a hand-written index.
	dims := ""
	if g.Cache != nil {
		if row := g.Cache.ExtMap[ext.Name]; row != nil && row.IsReady() {
			dims = "packaged: true\n"
		}
	}
	dims += taxonomyLine("languages", ext.Lang)
	dims += taxonomyLine("licenses", ext.License)
	dims += taxonomyLine("repos", ext.Repo)
	return fmt.Sprintf(`---
title: %q
linkTitle: %q
description: %q
weight: %d
pgext_generated: true
categories: [%q]
%spage_width: full
---

%s

`, ext.Name, ext.Name, desc, ext.ID, categoryTitle, dims, subtitle)
}

// taxonomyLine emits one front matter taxonomy line, or nothing when the
// catalog has no value for that dimension: an empty term page helps no one.
func taxonomyLine(key string, value sql.NullString) string {
	if !value.Valid {
		return ""
	}
	v := strings.TrimSpace(value.String)
	if v == "" {
		return ""
	}
	// Hugo drops the hash from C#, which otherwise collides with C.
	if key == "languages" && v == "C#" {
		v = "csharp"
	}
	return fmt.Sprintf("%s: [%q]\n", key, v)
}

func (g *ExtensionGenerator) generateOverview(ext *Extension) string {
	category := ""
	if ext.Category.Valid {
		category = CategoryShortcode(ext.Category.String)
	}

	license := ""
	if ext.License.Valid {
		license = LicenseShortcode(ext.License.String)
	}

	lang := ""
	if ext.Lang.Valid {
		lang = LanguageShortcode(ext.Lang.String)
	}

	url := ""
	if ext.URL.Valid {
		url = ext.URL.String
	}
	extBadge := Badge(ext.Name, "", "", url, "")

	pkgShortcode := ExtShortcode(ext.Name, ext.Pkg)

	version := "-"
	if ext.Version.Valid {
		version = ext.Version.String
	}

	var b strings.Builder
	b.WriteString(g.Locale.t("\n## 概览\n\n", "\n## Overview\n\n"))
	b.WriteString(g.Locale.t("| ID | 扩展 | 软件包 | 版本 | 类别 | 许可证 | 编程语言 |\n", "|    ID    | Extension |  Package   | Version |        Category        |           License            |       Language       |\n"))
	b.WriteString("|:--------:|:---------:|:----------:|:-------:|:----------------------:|:----------------------------:|:--------------------:|\n")
	b.WriteString(fmt.Sprintf("| **%d** | %s | %s | `%s` | %s | %s | %s |\n\n",
		ext.ID, extBadge, pkgShortcode, version, category, license, lang))

	return b.String()
}

func (g *ExtensionGenerator) generateAttributes(ext *Extension) string {
	attrs := ext.GetAttributeBadge()

	hasBin := Badge(g.Locale.t("否", "No"), "blue", "", "", "")
	if ext.HasBin {
		hasBin = Badge(g.Locale.t("是", "Yes"), "green", "", "", "")
	}

	hasLib := Badge(g.Locale.t("否", "No"), "blue", "", "", "")
	if ext.HasLib {
		hasLib = Badge(g.Locale.t("是", "Yes"), "green", "", "", "")
	}

	needLoad := Badge(g.Locale.t("否", "No"), "blue", "", "", "")
	if ext.NeedLoad {
		needLoad = Badge(g.Locale.t("是", "Yes"), "orange", "", "", "")
	}

	needDDL := Badge(g.Locale.t("否", "No"), "orange", "", "", "")
	if ext.NeedDDL {
		needDDL = Badge(g.Locale.t("是", "Yes"), "green", "", "", "")
	}

	relocatable := Badge(g.Locale.t("否", "no"), "orange", "", "", "")
	if ext.Relocatable.Valid && ext.Relocatable.Bool {
		relocatable = Badge(g.Locale.t("是", "yes"), "green", "", "", "")
	}

	trusted := Badge(g.Locale.t("否", "no"), "orange", "", "", "")
	if ext.Trusted.Valid && ext.Trusted.Bool {
		trusted = Badge(g.Locale.t("是", "yes"), "green", "", "", "")
	}

	// Skip first two characters (c and l flags)
	attrBadge := Badge("--"+attrs[2:], "blue", "", "", "")

	return fmt.Sprintf(`
%s
|:----------:|:----------:|:-----------:|:---------:|:-------:|:-----------:|:-------:|
| %s | %s | %s | %s | %s | %s | %s |

`, g.Locale.t("| 属性 | 可执行文件 | 动态库 | 需显式加载 | 需要建扩展 | 可迁移 | 可信 |", "|  Attribute | Has Binary | Has Library | Need Load | Has DDL | Relocatable | Trusted |"), attrBadge, hasBin, hasLib, needLoad, needDDL, relocatable, trusted)
}

// Relationship metadata can include extensions outside the generated catalog.
// Keep their names visible without linking to pages this site does not publish.
func (g *ExtensionGenerator) extensionReference(name string) string {
	if name == "" {
		return ""
	}
	if g.catalogNames[name] {
		return ExtShortcode(name, "")
	}
	if g.Cache != nil {
		if ext, ok := g.Cache.ExtMap[name]; ok && ext != nil && ext.IsReady() {
			return ExtShortcode(name, "")
		}
	}
	return fmt.Sprintf("`%s`", name)
}

func (g *ExtensionGenerator) generateRelationships(ext *Extension, siblings []*Extension) string {
	if len(ext.Schemas) == 0 && len(ext.Requires) == 0 && len(ext.RequireBy) == 0 && len(ext.SeeAlso) == 0 && len(siblings) == 0 {
		return ""
	}

	var b strings.Builder
	b.WriteString(g.Locale.t("\n| **关联** |   |\n", "\n| **Relationships** |   |\n"))
	b.WriteString("|:-----------------:|:----|\n")

	if len(ext.Schemas) > 0 {
		schemas := make([]string, len(ext.Schemas))
		for i, s := range ext.Schemas {
			schemas[i] = fmt.Sprintf("`%s`", s)
		}
		b.WriteString(fmt.Sprintf(g.Locale.t("| **模式** | %s |\n", "|    **Schemas**    | %s |\n"), strings.Join(schemas, " ")))
	}

	if len(ext.Requires) > 0 {
		requires := make([]string, len(ext.Requires))
		for i, e := range ext.Requires {
			requires[i] = g.extensionReference(e)
		}
		b.WriteString(fmt.Sprintf(g.Locale.t("| **依赖** | %s |\n", "|   **Requires**    | %s |\n"), strings.Join(requires, " ")))
	}

	if len(ext.RequireBy) > 0 {
		requireBy := make([]string, len(ext.RequireBy))
		for i, e := range ext.RequireBy {
			requireBy[i] = g.extensionReference(e)
		}
		b.WriteString(fmt.Sprintf(g.Locale.t("| **被依赖** | %s |\n", "|    **Need By**    | %s |\n"), strings.Join(requireBy, " ")))
	}

	if len(ext.SeeAlso) > 0 {
		seeAlso := make([]string, len(ext.SeeAlso))
		for i, e := range ext.SeeAlso {
			seeAlso[i] = g.extensionReference(e)
		}
		b.WriteString(fmt.Sprintf(g.Locale.t("| **相关扩展** | %s |\n", "|   **See Also**    | %s |\n"), strings.Join(seeAlso, " ")))
	}

	if len(siblings) > 0 {
		siblingLinks := make([]string, len(siblings))
		for i, sib := range siblings {
			siblingLinks[i] = g.extensionReference(sib.Name)
		}
		b.WriteString(fmt.Sprintf(g.Locale.t("| **同包扩展** | %s |\n", "|    **Siblings**   | %s |\n"), strings.Join(siblingLinks, " ")))
	}

	b.WriteString("\n")
	return b.String()
}

func (g *ExtensionGenerator) generateContribTip(ext *Extension) string {
	if !ext.Contrib {
		return ""
	}
	return g.Locale.t("> [!Tip] 此 contrib 扩展随 PostgreSQL 一起发行。\n\n", "> [!Tip] This contrib extension ships with PostgreSQL.\n\n")
}

func (g *ExtensionGenerator) generateCommentNote(ext *Extension) string {
	if !ext.Comment.Valid || ext.Comment.String == "" {
		return ""
	}
	return fmt.Sprintf("> [!Note] %s\n\n", ext.Comment.String)
}

func (g *ExtensionGenerator) generatePackagesTable(ext *Extension, packages []*PkgInfo) string {
	// Special handling for contrib extensions
	if ext.Contrib {
		return g.generateContribPackagesTable(ext)
	}

	var rows []string

	// SRC row - add source package row first
	if ext.Repo.Valid || ext.Version.Valid || len(ext.PgVer) > 0 {
		srcPgVersions := ParsePGVersions(ext.PgVer)
		srcRow := g.buildPackageSummaryRow("EXT", ext.Repo.String, ext.Version.String,
			ext.Pkg, srcPgVersions, ext.Requires, ext, true) // true indicates this is a EXT row
		if srcRow != "" {
			rows = append(rows, srcRow)
		}
	}

	// RPM row
	if ext.RpmRepo.Valid || ext.RpmVer.Valid || ext.RpmPkg.Valid || len(ext.RpmPg) > 0 {
		rpmPgVersions := ParsePGVersions(ext.RpmPg)
		rpmRow := g.buildPackageSummaryRow("RPM", ext.RpmRepo.String, ext.RpmVer.String,
			ext.RpmPkg.String, rpmPgVersions, ext.RpmDeps, ext, false)
		if rpmRow != "" {
			rows = append(rows, rpmRow)
		}
	}

	// DEB row
	if ext.DebRepo.Valid || ext.DebVer.Valid || ext.DebPkg.Valid || len(ext.DebPg) > 0 {
		debPgVersions := ParsePGVersions(ext.DebPg)
		debRow := g.buildPackageSummaryRow("DEB", ext.DebRepo.String, ext.DebVer.String,
			ext.DebPkg.String, debPgVersions, ext.DebDeps, ext, false)
		if debRow != "" {
			rows = append(rows, debRow)
		}
	}

	if len(rows) == 0 {
		return ""
	}

	var b strings.Builder
	b.WriteString(g.Locale.t("\n## 软件包\n\n", "\n## Packages\n\n"))
	b.WriteString(g.Locale.t("| 类型 | 仓库 | 版本 | 兼容的 PostgreSQL 大版本 | 包名模式 | 依赖 |\n", "| Type | Repo | Version | PG Major Compatibility | Package Pattern | Dependencies |\n"))
	b.WriteString("|:----:|:----:|:-------:|:---------------------:|:----------------|:------------:|\n")

	for _, row := range rows {
		b.WriteString(row)
		b.WriteString("\n")
	}
	// `{.packages}` is the site's own table marker: the theme passes an unknown
	// class straight through to the table element, which is all the stylesheet
	// needs to give the delivery summary its own column rhythm.
	b.WriteString("{.packages}\n\n")

	return b.String()
}

func (g *ExtensionGenerator) buildPackageSummaryRow(label, repo, version, pattern string,
	supportedPg []int, deps []string, ext *Extension, isSrcRow bool) string {

	if repo == "" && version == "" && pattern == "" && len(deps) == 0 && len(supportedPg) == 0 {
		return ""
	}

	// Generate repo badge with correct link
	repoLabel := repo
	if repoLabel == "" {
		repoLabel = "N/A"
	}

	// Determine the repo link based on repo name
	repoLink := "/repo/pgsql" // Default to PIGSTY
	if strings.ToUpper(repo) == "PGDG" {
		repoLink = "/repo/pgdg"
	}
	repoBadge := Badge(repoLabel, "", "", repoLink, "")

	versionDisplay := "-"
	if version != "" {
		versionDisplay = fmt.Sprintf("`%s`", version)
	}

	patternDisplay := "-"
	if pattern != "" {
		patternDisplay = fmt.Sprintf("`%s`", pattern)
	}

	// Build PG badges using bg shortcode
	supported := make(map[int]bool)
	for _, pg := range supportedPg {
		supported[pg] = true
	}

	var pgBadges []string
	for _, pg := range g.Cache.PGVersions {
		text := fmt.Sprintf("%d", pg)
		color := "red"

		// For SRC row, don't include alt text; for RPM/DEB rows, include package name pattern
		alt := ""
		if !isSrcRow && pattern != "" {
			alt = strings.ReplaceAll(pattern, "$v", fmt.Sprintf("%d", pg))
		}

		if supported[pg] {
			color = "green"
		}

		pgBadges = append(pgBadges, BgShortcode(text, alt, color))
	}
	pgCell := strings.Join(pgBadges, " ")

	depsStr := "-"
	if len(deps) > 0 {
		depsList := make([]string, len(deps))
		for i, dep := range deps {
			depsList[i] = fmt.Sprintf("`%s`", dep)
		}
		depsStr = strings.Join(depsList, ", ")
	}

	return fmt.Sprintf("| **%s** | %s | %s | %s | %s | %s |",
		label, repoBadge, versionDisplay, pgCell, patternDisplay, depsStr)
}

func (g *ExtensionGenerator) generateContribPackagesTable(ext *Extension) string {
	// Get available PG versions from pg_ver field
	availablePgs := make(map[int]bool)
	for _, pgStr := range ext.PgVer {
		if pgVersions := ParsePGVersions([]string{pgStr}); len(pgVersions) > 0 {
			for _, pg := range pgVersions {
				availablePgs[pg] = true
			}
		}
	}

	var b strings.Builder
	b.WriteString(g.Locale.t("\n## 软件包\n\n", "\n## Packages\n\n"))

	// Build table header
	b.WriteString("|")
	for _, pg := range g.Cache.PGVersions {
		b.WriteString(fmt.Sprintf(" **PG%d** |", pg))
	}
	b.WriteString("\n")

	// Separator
	b.WriteString("|")
	for range g.Cache.PGVersions {
		b.WriteString(":--------:|")
	}
	b.WriteString("\n")

	// Availability row
	b.WriteString("|")
	version := "-"
	if ext.Version.Valid {
		version = ext.Version.String
	}

	for _, pg := range g.Cache.PGVersions {
		if availablePgs[pg] {
			alt := fmt.Sprintf(g.Locale.t("PostgreSQL %d 版本 %s", "PostgreSQL %d: version %s"), pg, version)
			b.WriteString(fmt.Sprintf(" %s |", BgShortcode(version, alt, "green")))
		} else {
			alt := fmt.Sprintf(g.Locale.t("PostgreSQL %d 暂无软件包", "PostgreSQL %d: not available"), pg)
			b.WriteString(fmt.Sprintf(" %s |", BgShortcode("N/A", alt, "red")))
		}
	}
	b.WriteString("\n\n")

	return b.String()
}

// getBadgeColor determines the badge color based on state and org
func getBadgeColor(state, org string) string {
	// First check state
	switch state {
	case "MISS":
		return "red"
	case "N/A":
		return "gray"
	case "AVAIL":
		// For AVAIL, check org
		switch strings.ToUpper(org) {
		case "PGDG":
			return "blue"
		case "PIGSTY":
			return "green"
		default:
			return "green"
		}
	default:
		return ""
	}
}

func (g *ExtensionGenerator) generateAvailabilityMatrix(packages []*PkgInfo, binaries []*Binary) string {
	// Build package lookup map from pgext.pkg data
	pkgMap := make(map[string]*PkgInfo)
	for _, pkg := range packages {
		key := fmt.Sprintf("%d-%s", pkg.PG, pkg.OS)
		pkgMap[key] = pkg
	}

	var b strings.Builder
	b.WriteString("\n| **Linux** / **PG** |")
	for _, pg := range g.Cache.PGVersions {
		b.WriteString(fmt.Sprintf("                  **PG%d**                   |", pg))
	}
	b.WriteString("\n")

	b.WriteString("|:------------------:|")
	for range g.Cache.PGVersions {
		b.WriteString(":-------------------------------------------:|")
	}
	b.WriteString("\n")

	// Generate rows for each OS (already sorted by os_major, os_arch DESC in cache)
	for _, os := range g.Cache.OSVersions {
		b.WriteString(fmt.Sprintf("| %s |", OsShortcode(os.OS)))

		for _, pg := range g.Cache.PGVersions {
			key := fmt.Sprintf("%d-%s", pg, os.OS)

			if pkg, ok := pkgMap[key]; ok {
				// Get package info from pgext.pkg
				name := ""
				if pkg.Name.Valid {
					name = pkg.Name.String
				} else {
					name = pkg.Pkg // fallback to package name
				}

				version := ""
				if pkg.Version.Valid {
					version = pkg.Version.String
				}

				org := ""
				if pkg.Org.Valid {
					org = strings.ToUpper(pkg.Org.String)
				}

				state := "MISS" // default state
				if pkg.State.Valid {
					state = pkg.State.String
				}

				count := "0"
				if pkg.Count.Valid {
					count = fmt.Sprintf("%d", pkg.Count.Int64)
				}

				// Build badge text from the database state only.
				text := state
				if state == "AVAIL" && org != "" && version != "" {
					text = fmt.Sprintf("%s %s", org, version)
				}

				// Build alt text: "package_name : STATE count"
				alt := fmt.Sprintf("%s : %s %s", name, state, count)

				color := getBadgeColor(state, org)

				// Generate bg shortcode
				cellContent := BgShortcode(text, alt, color)

				b.WriteString(fmt.Sprintf(" %s |", cellContent))
			} else {
				cellContent := BgShortcode("N/A", "N/A 0", "gray")
				b.WriteString(fmt.Sprintf(" %s |", cellContent))
			}
		}
		b.WriteString("\n")
	}

	// `{.matrix}` gives the table OINK's matrix presentation: a sticky header
	// row and sticky first column, so the OS label stays visible while the
	// reader scrolls sixteen platforms against five majors.
	b.WriteString("{.matrix}\n\n")
	return b.String()
}

func (g *ExtensionGenerator) generatePackageDetailsTabs(extName string, packages []*PkgInfo, binaries []*Binary) string {
	// Group binaries by PG version (binaries are already properly sorted from SQL)
	activePG := make(map[int]bool, len(g.Cache.PGVersions))
	for _, pg := range g.Cache.PGVersions {
		activePG[pg] = true
	}

	pgGroups := make(map[int][]*Binary)
	for _, binary := range binaries {
		if !activePG[binary.PG] {
			continue
		}
		pgGroups[binary.PG] = append(pgGroups[binary.PG], binary)
	}

	if len(pgGroups) == 0 {
		return ""
	}

	// Sort PG versions in descending order
	var pgVersions []int
	for pg := range pgGroups {
		pgVersions = append(pgVersions, pg)
	}
	sort.Sort(sort.Reverse(sort.IntSlice(pgVersions)))

	var b strings.Builder
	b.WriteString("\n")

	// Start tabs
	tabContent := ""
	for _, pg := range pgVersions {
		pkgList := pgGroups[pg]

		var body strings.Builder
		body.WriteString("\n")
		if len(pkgList) > 0 {
			body.WriteString(g.Locale.t("| **软件包** | **版本** | **平台** | **仓库** | **大小** | **下载** |\n", "| **Package** | **Version** | **OS** | **ORG** | **SIZE** | **File URL** |\n"))
			body.WriteString("|:------------|:-----------:|:------:|:-------:|:--------:|:--------------|\n")

			// Packages are already sorted by os_major ASC, version DESC, file DESC from SQL
			for _, pkg := range pkgList {
				sizeStr := FormatSize(pkg.Size)
				org := pkg.Org.String
				if org == "" {
					org = "N/A"
				}

				url := pkg.GetDownloadURL(g.Locale.region())
				fileName := pkg.File
				if fileName == "" {
					fileName = filepath.Base(url)
				}

				body.WriteString(fmt.Sprintf("| `%s` | `%s` | [%s](%s/os/%s) | %s | %s | [%s](%s) |\n",
					pkg.Name, pkg.Version, pkg.OS, g.Locale.t("/zh", ""), pkg.OS, org, sizeStr, fileName, url))
			}
			body.WriteString("{.downloads}\n")
		} else {
			body.WriteString(g.Locale.t("*此 PostgreSQL 版本暂无软件包。*\n", "*No packages available for this PostgreSQL version.*\n"))
		}
		tabContent += TabShortcode(fmt.Sprintf("PG%d", pg), fmt.Sprintf("pg%d", pg), body.String())
	}

	b.WriteString(TabsShortcode("pgmajor", tabContent))
	b.WriteString("\n")

	return b.String()
}

func (g *ExtensionGenerator) generateSourceSection(ext *Extension) string {
	// Skip for contrib extensions
	if ext.Contrib {
		return ""
	}

	var cards []string

	if ext.URL.Valid && ext.URL.String != "" {
		url := ext.URL.String
		icon := "link"
		subtitle := strings.TrimPrefix(url, "https://")
		subtitle = strings.TrimPrefix(subtitle, "http://")

		if strings.Contains(url, "github.com") {
			icon = "github"
		}

		cards = append(cards, CardShortcode(g.Locale.t("上游仓库", "Repository"), subtitle, url, icon))
	}

	if ext.Source.Valid && ext.Source.String != "" {
		for _, file := range strings.Fields(ext.Source.String) {
			cards = append(cards, CardShortcode(g.Locale.t("源文件", "Source file"), sourceFilename(file), sourceURL(file, g.Locale.region()), "clipboard-list"))
		}
	}

	if len(cards) == 0 {
		return ""
	}

	section := g.Locale.t("\n## 源码\n\n", "\n## Source\n\n")
	section += CardsShortcode(3, strings.Join(cards, "\n"))
	section += "\n\n"

	buildRPM, buildDEB := extBuildFlags(ext)
	if ext.Source.Valid && ext.Source.String != "" && (buildRPM || buildDEB) {
		var buildHint string
		if buildRPM && buildDEB {
			buildHint = "build rpm/deb"
		} else if buildRPM {
			buildHint = "build rpm"
		} else {
			buildHint = "build deb"
		}
		commands := fmt.Sprintf("pig build pkg %s;\t\t# %s", ext.Pkg, buildHint)
		section += "\n" + TripleQuoteBash(commands) + "\n\n"
	}

	return section
}

func (g *ExtensionGenerator) generateInstallSection(ext *Extension) string {

	// Build the "Install" section with better formatting
	var b strings.Builder
	b.WriteString(g.Locale.t("\n## 安装\n\n", "\n## Install\n\n"))

	loadCreate := g.generateLoadCreate(ext)
	// Special handling for contrib extensions
	if ext.Contrib {
		return b.String() + loadCreate
	}

	pgVersions := activePackageMajors(g.Cache, ext.RpmPg, ext.DebPg)

	// Generate install commands
	var installCmds []string
	for _, pg := range pgVersions {
		installCmds = append(installCmds, fmt.Sprintf("pig install %s -v %d;   # install for PG %d", ext.Name, pg, pg))
	}

	// Build the Repo Section based on extension repo
	if ext.UsesPGDGOnly() {
		b.WriteString(g.Locale.t("启用 [PGDG 仓库](/zh/repo/pgdg/) 并更新缓存。\n\n", "Make sure [**PGDG**](/repo/pgdg) repo available:\n\n"))
		b.WriteString(TripleQuoteBash("pig repo add pgdg -u    # add pgdg repo and update cache"))
	} else {
		b.WriteString(g.Locale.t("启用 [PGDG](/zh/repo/pgdg/) 和 [PIGSTY](/zh/repo/pgsql/) 仓库并更新缓存。\n\n", "Make sure [**PGDG**](/repo/pgdg) and [**PIGSTY**](/repo/pgsql) repo available:\n\n"))
		b.WriteString(TripleQuoteBash("pig repo add pgsql -u   # add both repo and update cache"))
	}
	b.WriteString("\n\n")

	// Build install commands
	b.WriteString(g.Locale.t("使用 [pig](https://pig.pgsty.com/zh/) [安装扩展](https://pigsty.cc/docs/pgsql/ext/install/)。\n\n", "[**Install**](https://pigsty.io/docs/pgsql/ext/install/) this extension with [**pig**](https://pig.pgsty.com):\n\n"))
	installScript := fmt.Sprintf("pig install %s;\t\t# install by package name\n", ext.Pkg)
	if ext.Name != ext.Pkg {
		installScript = installScript + fmt.Sprintf("pig install %s;\t\t# install by extension name\n", ext.Name)
	}
	if len(installCmds) > 0 {
		installScript += "\n" + strings.Join(installCmds, "\n") + "\n"
	}
	b.WriteString(TripleQuoteBash(installScript))
	b.WriteString("\n\n")

	// load + create
	b.WriteString(loadCreate)
	return b.String()
}

func (g *ExtensionGenerator) generateLoadCreate(ext *Extension) string {
	var b strings.Builder
	if ext.RequiresPreload() {
		b.WriteString(g.Locale.t("\n将扩展加入 [`shared_preload_libraries`](https://www.postgresql.org/docs/current/runtime-config-client.html#GUC-SHARED-PRELOAD-LIBRARIES)，详见[配置说明](https://pigsty.cc/docs/pgsql/ext/config/)。\n\n", "\n[**Config**](https://pigsty.io/docs/pgsql/ext/config/) this extension to [**`shared_preload_libraries`**](https://www.postgresql.org/docs/current/runtime-config-client.html#GUC-SHARED-PRELOAD-LIBRARIES):\n\n"))
		libConfig := strings.Join(preloadLibraries(g.Cache, ext), ", ")
		b.WriteString(TripleQuoteINI(fmt.Sprintf("shared_preload_libraries = '%s'", libConfig)))
		b.WriteString("\n\n")
	} else if ext.NeedLoad {
		b.WriteString(explicitLoadNote(g.Locale))
	}

	// Add CREATE section
	if ext.NeedDDL {
		b.WriteString(g.Locale.t("\n在数据库中[创建扩展](https://pigsty.cc/docs/pgsql/ext/create/)。\n\n", "\n[**Create**](https://pigsty.io/docs/pgsql/ext/create/) this extension with:\n\n"))
		if len(ext.Requires) > 0 {
			b.WriteString(TripleQuoteSQL(fmt.Sprintf("CREATE EXTENSION %s CASCADE; -- requires %s", pgx.Identifier{ext.Name}.Sanitize(), strings.Join(ext.Requires, ", "))))
		} else {
			b.WriteString(TripleQuoteSQL(fmt.Sprintf("CREATE EXTENSION %s;", pgx.Identifier{ext.Name}.Sanitize())))
		}

	} else {
		b.WriteString(g.Locale.t("\n此扩展无需执行 `CREATE EXTENSION`。\n\n", "\nThis extension does not need `CREATE EXTENSION` DDL command\n\n"))
	}
	b.WriteString("\n")

	return b.String()
}
