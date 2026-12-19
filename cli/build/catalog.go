// Package build implements database-free extension builds. Published package
// availability is deliberately not an input to source-build target selection.
package build

import (
	"bytes"
	"crypto/sha256"
	"encoding/csv"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"pgext/db"
)

type Extension struct {
	Name, Package, Lead, Source, RPM, DEB string
	NeedDDL                               bool
	PG                                    []int
}

type Catalog struct {
	Path                string `json:"path"`
	SHA256              string `json:"sha256"`
	KernelCatalogSHA256 string `json:"kernel_catalog_sha256,omitempty"`
	kernelAliases       map[string]*Extension
	Extensions          map[string]*Extension `json:"-"`
	Packages            map[string]*Extension `json:"-"`
}

func ConfigDir() (string, error) {
	if d := os.Getenv("XDG_CONFIG_HOME"); d != "" {
		if !filepath.IsAbs(d) {
			return "", fmt.Errorf("XDG_CONFIG_HOME must be absolute")
		}
		return filepath.Join(d, "pgext"), nil
	}
	h, err := os.UserHomeDir()
	return filepath.Join(h, ".config", "pgext"), err
}

// LoadCatalog never falls back after an explicitly selected or existing local
// catalog fails validation. PIG's optional extra.matrix is accepted but ignored.
func LoadCatalog(path string) (*Catalog, error) {
	var b []byte
	var err error
	if path == "" {
		d, e := ConfigDir()
		if e != nil {
			return nil, e
		}
		p := filepath.Join(d, "extension.csv")
		if _, e = os.Stat(p); e == nil {
			path = p
		} else if !os.IsNotExist(e) {
			return nil, e
		}
	}
	if path != "" {
		b, err = os.ReadFile(path)
	} else {
		b, err = db.ReadFile("extension.csv")
		path = "embedded:db/extension.csv"
	}
	if err != nil {
		return nil, err
	}
	c, err := ParseCatalog(b)
	if err != nil {
		return nil, fmt.Errorf("catalog %s: %w", path, err)
	}
	// Kernel components outside the packaged baseline can still select a native
	// recipe. Keep this fallback separate so a user catalog always wins.
	universe, err := db.ReadFile("universe.csv")
	if err != nil {
		return nil, err
	}
	bundles, err := parseCatalog(universe, true)
	if err != nil {
		return nil, fmt.Errorf("embedded kernel components: %w", err)
	}
	c.kernelAliases = bundles.Extensions
	c.KernelCatalogSHA256 = bundles.SHA256
	c.Path = path
	return c, nil
}

func ParseCatalog(b []byte) (*Catalog, error) {
	return parseCatalog(b, false)
}

func parseCatalog(b []byte, kernelComponents bool) (*Catalog, error) {
	source := "source"
	if kernelComponents {
		source = "tarball"
	}
	r := csv.NewReader(bytes.NewReader(b))
	head, err := r.Read()
	if err != nil {
		return nil, err
	}
	cols := map[string]int{}
	for i, h := range head {
		if _, ok := cols[h]; ok {
			return nil, fmt.Errorf("duplicate column %q", h)
		}
		cols[h] = i
	}
	for _, k := range []string{"name", "pkg", source} {
		if _, ok := cols[k]; !ok {
			return nil, fmt.Errorf("missing column %s", k)
		}
	}
	c := &Catalog{SHA256: Hash(b), Extensions: map[string]*Extension{}, Packages: map[string]*Extension{}}
	packageMembers := map[string][]*Extension{}
	leadFlags := map[string]bool{}
	_, hasLeadExt := cols["lead_ext"]
	for line := 2; ; line++ {
		row, err := r.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("row %d: %w", line, err)
		}
		get := func(k string) string {
			if i, ok := cols[k]; ok {
				return row[i]
			}
			return ""
		}
		if kernelComponents && (get("packaged") != "f" || !db.IsPolarDBBundle(get("kernel"), get("rpm_pkg"), get("deb_pkg"))) {
			continue
		}
		e := &Extension{NeedDDL: get("need_ddl") == "t", Name: get("name"), Package: get("pkg"), Lead: get("lead_ext"), Source: get(source), RPM: get("rpm_pkg"), DEB: get("deb_pkg")}
		if !safeName(e.Name) || !safeName(e.Package) {
			return nil, fmt.Errorf("row %d: invalid extension/package name", line)
		}
		if _, ok := c.Extensions[e.Name]; ok {
			return nil, fmt.Errorf("duplicate extension %s", e.Name)
		}
		if s := get("extra"); s != "" && !json.Valid([]byte(s)) {
			return nil, fmt.Errorf("%s extra: invalid JSON", e.Name)
		}
		if versions := get("pg_ver"); versions == "{}" {
			e.PG = []int{}
		} else if versions != "" {
			for _, value := range strings.Split(strings.Trim(versions, "{}"), ",") {
				major, err := strconv.Atoi(value)
				if err != nil {
					return nil, fmt.Errorf("%s pg_ver: %w", e.Name, err)
				}
				e.PG = append(e.PG, major)
			}
		}
		c.Extensions[e.Name] = e
		packageMembers[e.Package] = append(packageMembers[e.Package], e)
		leadFlags[e.Name] = get("lead") == "t"
	}
	if !kernelComponents && len(c.Extensions) == 0 {
		return nil, fmt.Errorf("empty extension catalog")
	}
	for pkg, members := range packageMembers {
		if !hasLeadExt {
			c.Packages[pkg] = members[0]
			continue
		}
		leadName := members[0].Lead
		if leadName == "" {
			return nil, fmt.Errorf("package %s has an empty lead_ext", pkg)
		}
		for _, member := range members[1:] {
			if member.Lead != leadName {
				return nil, fmt.Errorf("package %s has conflicting lead_ext values %q and %q", pkg, leadName, member.Lead)
			}
		}
		lead := c.Extensions[leadName]
		if lead == nil || lead.Package != pkg || lead.Lead != lead.Name {
			return nil, fmt.Errorf("package %s has invalid lead extension %q", pkg, leadName)
		}
		if _, hasLeadColumn := cols["lead"]; hasLeadColumn {
			count := 0
			for _, member := range members {
				if leadFlags[member.Name] {
					count++
				}
			}
			if count != 1 || !leadFlags[lead.Name] {
				return nil, fmt.Errorf("package %s must have exactly one lead row, got %d", pkg, count)
			}
		}
		c.Packages[pkg] = lead
	}
	return c, nil
}

func (c *Catalog) Resolve(name string) *Extension {
	if e := c.Extensions[name]; e != nil {
		if lead := c.Extensions[e.Lead]; lead != nil {
			return lead
		}
		return e
	}
	if e := c.Packages[name]; e != nil {
		return e
	}
	return c.kernelAliases[name]
}

var namePattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_.+~-]*$`)

func safeName(s string) bool { return namePattern.MatchString(s) && s != "." && s != ".." }
func Hash(b []byte) string   { s := sha256.Sum256(b); return hex.EncodeToString(s[:]) }

func ParsePG(s string) ([]int, error) {
	if s == "" {
		return nil, nil
	}
	var out []int
	seen := map[int]bool{}
	for _, v := range strings.Split(s, ",") {
		n, err := strconv.Atoi(strings.TrimSpace(v))
		if err != nil || !db.SupportsPGVersion(n) {
			return nil, fmt.Errorf("invalid PostgreSQL major %q (supported: %d–%d)", v, db.MinPGVersion, db.MaxPGVersion)
		}
		if !seen[n] {
			out = append(out, n)
			seen[n] = true
		}
	}
	return out, nil
}
