package cli

import (
	"database/sql"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestOverviewPagesOnlyEmitHTMLOutput(t *testing.T) {
	t.Run("cc", func(t *testing.T) {
		dir := t.TempDir()
		path := filepath.Join(dir, "_index.md")
		g := &CCListGenerator{
			Cache: &ExtensionCache{},
		}

		if err := g.GenerateOverviewPage(path); err != nil {
			t.Fatalf("GenerateOverviewPage() error = %v", err)
		}

		content, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("os.ReadFile() error = %v", err)
		}

		text := string(content)
		if !strings.Contains(text, extOverviewOutputsFrontMatter) {
			t.Fatalf("cc overview front matter missing HTML-only outputs config:\n%s", text)
		}
		if strings.Contains(text, "print") {
			t.Fatalf("cc overview front matter must not enable print output:\n%s", text)
		}
		if !strings.Contains(text, "已打包扩展目录") {
			t.Fatalf("cc overview must identify the catalog as packaged:\n%s", text)
		}
		if !strings.Contains(text, "已打包扩展总目录口径") {
			t.Fatalf("cc overview must distinguish total catalog count from platform coverage:\n%s", text)
		}
	})

	t.Run("io", func(t *testing.T) {
		dir := t.TempDir()
		path := filepath.Join(dir, "_index.md")
		g := NewIOListGenerator(&ExtensionCache{}, dir)

		if err := g.GenerateOverviewPage(path); err != nil {
			t.Fatalf("GenerateOverviewPage() error = %v", err)
		}

		content, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("os.ReadFile() error = %v", err)
		}

		text := string(content)
		if !strings.Contains(text, extOverviewOutputsFrontMatter) {
			t.Fatalf("io overview front matter missing HTML-only outputs config:\n%s", text)
		}
		if strings.Contains(text, "print") {
			t.Fatalf("io overview front matter must not enable print output:\n%s", text)
		}
		if !strings.Contains(text, "Packaged Extension Catalog") {
			t.Fatalf("io overview must identify the catalog as packaged:\n%s", text)
		}
	})
}

func TestCCPlatformSummaryUsesCatalogTotal(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "rpm.md")
	g := &CCListGenerator{
		Cache: &ExtensionCache{
			Extensions: []*Extension{
				{Name: "rpm_only", Lead: true, RpmRepo: validString("PIGSTY")},
				{Name: "deb_only", Lead: true, DebRepo: validString("PIGSTY")},
			},
		},
	}

	if err := g.GenerateRPMList(path); err != nil {
		t.Fatalf("GenerateRPMList() error = %v", err)
	}

	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("os.ReadFile() error = %v", err)
	}

	text := string(content)
	if !strings.Contains(text, "在 **2** 个已打包扩展总目录中，EL 系统当前覆盖 **1** 个 PostgreSQL 扩展") {
		t.Fatalf("platform summary must separate catalog total from platform coverage:\n%s", text)
	}
}

func validString(value string) sql.NullString {
	return sql.NullString{String: value, Valid: true}
}

func TestCatalogStatsCountPackageFamiliesAndFormatSuppliers(t *testing.T) {
	cache := &ExtensionCache{Extensions: []*Extension{
		{Name: "family", Lead: true, Repo: validString("PGDG"), RpmRepo: validString("PGDG"), DebRepo: validString("PIGSTY")},
		{Name: "member", RpmRepo: validString("PGDG"), DebRepo: validString("PIGSTY")},
		{Name: "builtin", Lead: true, Contrib: true, RpmRepo: validString("CONTRIB"), DebRepo: validString("CONTRIB")},
		{Name: "deb_only", Lead: true, DebRepo: validString("PGDG"), DebPg: []string{"18"}},
	}}
	stats := cache.catalogStats()
	all, el, deb := stats.PackageStats[0], stats.PackageStats[1], stats.PackageStats[2]
	if all.Total != 2 || all.PGDG != 2 || all.PIGSTY != 1 || el.Total != 1 || el.MISS != 1 || deb.Total != 2 || deb.MISS != 0 || deb.PGCounts[18] != 1 {
		t.Fatalf("package families by format: %+v", stats.PackageStats)
	}
	if row := stats.ExtensionStats[0]; row.Total != 4 || row.CONTRIB != 1 || row.PGDG != 3 || row.PIGSTY != 2 {
		t.Fatalf("extension supplier counts: %+v", row)
	}
}
