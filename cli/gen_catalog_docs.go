package cli

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"
)

// The two stubs are a publication unit. Validate both before touching either page.
func (g *ExtensionGenerator) usagePair(name string) ([2]string, error) {
	var pair [2]string
	if !filepath.IsLocal(name) || filepath.Base(name) != name {
		return pair, fmt.Errorf("invalid catalog page name %q", name)
	}
	for i, source := range []struct{ dir, base, heading string }{
		{g.StubDir, "stub", "## Usage"}, {g.ChineseStubDir, "stub-zh", "## 用法"},
	} {
		dir, err := SourceStubDir(source.dir, source.base)
		if err != nil {
			return pair, err
		}
		path := filepath.Join(dir, name+".md")
		doc, err := ReadValidatedStub(path)
		if err != nil {
			return pair, err
		}
		if !strings.Contains("\n"+strings.TrimSpace(strings.ReplaceAll(doc, "\r\n", "\n"))+"\n", "\n"+source.heading+"\n") {
			return pair, fmt.Errorf("%s: missing usage heading %s", path, source.heading)
		}
		pair[i] = doc
	}
	return pair, nil
}

func (g ExtensionGenerator) writePair(ext *Extension, stubs [2]string, intro func(ExtensionGenerator) string) error {
	for i, lang := range []DocsLocale{DocsEN, DocsZH} {
		g.Locale = lang
		path := filepath.Join(g.OutputDir, ext.Name+lang.t(".zh.md", ".md"))
		if err := WriteMarkdownFile(path, intro(g)+"\n"+stubs[i]); err != nil {
			return err
		}
	}
	return nil
}

// GenerateCatalogPages publishes one language pair per Universe name. Only the
// ready packaged baseline has distribution packages and install matrices.
func (g *ExtensionGenerator) GenerateCatalogPages(ctx context.Context, names []string) error {
	rows, err := g.DB.Query(ctx, `
		SELECT id, name, pkg, lead_ext, category, license, lang, version, coalesce(repo_url, url, home_url),
		       en_desc, zh_desc, pg_ver, requires
		FROM pgext.universe ORDER BY id`)
	if err != nil {
		return err
	}
	defer rows.Close()
	wanted := make(map[string]bool, len(names))
	for _, name := range names {
		wanted[name] = true
	}
	g.catalogNames = make(map[string]bool)
	var entries []*Extension
	for rows.Next() {
		ext := new(Extension)
		if err := rows.Scan(&ext.ID, &ext.Name, &ext.Pkg, &ext.LeadExt, &ext.Category, &ext.License,
			&ext.Lang, &ext.Version, &ext.URL, &ext.EnDesc, &ext.ZhDesc, &ext.PgVer, &ext.Requires); err != nil {
			return err
		}
		g.catalogNames[ext.Name] = true
		if len(names) == 0 || wanted[ext.Name] {
			entries = append(entries, ext)
			delete(wanted, ext.Name)
		}
	}
	if err := rows.Err(); err != nil {
		return err
	}
	if len(entries) == 0 {
		return fmt.Errorf("no catalog entries to generate")
	}
	for _, name := range names {
		if wanted[name] {
			return fmt.Errorf("unknown extension %q", name)
		}
	}
	// Also preflight a standalone multi-name "gen page" before its first write.
	for _, ext := range entries {
		if _, err := g.usagePair(ext.Name); err != nil {
			return err
		}
	}
	for _, ext := range entries {
		if packaged := g.Cache.ExtMap[ext.Name]; packaged != nil && packaged.IsReady() {
			if err := g.GenerateExtensionPage(ctx, packaged); err != nil {
				return err
			}
			continue
		}
		stubs, err := g.usagePair(ext.Name)
		if err != nil {
			return err
		}
		err = g.writePair(ext, stubs, func(page ExtensionGenerator) string {
			body := page.generateFrontmatter(ext) + page.generateOverview(ext)
			if len(ext.PgVer) > 0 {
				body += fmt.Sprintf("PostgreSQL · %s\n\n", strings.Join(ext.PgVer, ", "))
			}
			return body + page.generateRelationships(ext, nil)
		})
		if err != nil {
			return err
		}
	}
	return nil
}
