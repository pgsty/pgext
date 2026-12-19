package build

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

var (
	ivoryContribArchive = regexp.MustCompile(`^ivorysql-([0-9]+)-contrib-([0-9]+(?:\.[0-9]+)*)-sources(?:-[\w.+~-]+)?\.tar\.gz$`)
	ivoryRPMBranch      = regexp.MustCompile(`^%(?:if|elif)\s+0%\{\?pgmajorversion\}\s*==\s*([0-9]+)$`)
	ivoryRPMGlobal      = regexp.MustCompile(`^%global\s+(\w+)\s+(\S+)`)
	ivoryRPMHeader      = regexp.MustCompile(`(?i)^(Name|Version|Source[0-9]*):\s*(\S+)`)
	ivoryRPMMacro       = regexp.MustCompile(`%\{(\w+)\}`)
)

// Both native recipes use the same bundle. Older PG18 archives also carry
// a suffix such as "-pgroonga-4.1.1" after "-sources".
func ivorySQLContribVersion(pg int, name string) (string, error) {
	m := ivoryContribArchive.FindStringSubmatch(name)
	if m == nil || m[1] != strconv.Itoa(pg) {
		return "", fmt.Errorf("expected ivorysql-%d-contrib source archive, got %q", pg, name)
	}
	return m[2], nil
}

func (j *Job) ivoryDEBVersion(pg int) (string, error) {
	names := j.InputsByPG[pg]
	if len(names) != 1 {
		return "", fmt.Errorf("expected one ivorysql-contrib source archive for PG%d, got %v", pg, names)
	}
	return ivorySQLContribVersion(pg, names[0])
}

// The native setup target substitutes a default Groonga version and one
// suite override. Read the literal assignments without running the recipe.
var ivoryGroongaVersions = regexp.MustCompile(`(?m)^[ \t]*groonga_version=([0-9.]+);\s+if \[ "\$\$OS_CODENAME" = (\w+) \]; then groonga_version=([0-9.]+); fi;`)

func (j *Job) ivoryDEBDepends(pg int, deps, makefile, suite string) (string, error) {
	version, err := j.ivoryDEBVersion(pg)
	if err != nil {
		return "", err
	}
	major, _, _ := strings.Cut(version, ".")
	n, err := strconv.ParseUint(major, 10, 32)
	if err != nil || n == 0 {
		return "", fmt.Errorf("invalid IvorySQL version %q for PG%d", version, pg)
	}
	deps = strings.NewReplacer("@IVORY_VERSION@", version, "@IVORY_MAJOR@", major, "@IVORY_NEXT@", strconv.FormatUint(n+1, 10)).Replace(deps)
	if strings.Contains(deps, "@GROONGA_VERSION@") {
		m := ivoryGroongaVersions.FindStringSubmatch(makefile)
		if m == nil || !numericVersionPattern.MatchString(m[1]) || !numericVersionPattern.MatchString(m[3]) {
			return "", fmt.Errorf("cannot resolve Groonga versions in %s", j.Recipe)
		}
		groonga := m[1]
		if suite == m[2] {
			groonga = m[3]
		}
		deps = strings.ReplaceAll(deps, "@GROONGA_VERSION@", groonga)
	}
	if strings.Contains(deps, "@") {
		return "", fmt.Errorf("unresolved ivorysql-contrib Build-Depends for PG%d: %s", pg, deps)
	}
	return deps, nil
}

// The PG19 setup target copies patches from two sibling recipes. Preserve
// their relative paths in the isolated build, outside the source cache.
func (j *Job) ivoryPatchPath(rel string) (string, error) {
	dir, name := filepath.Split(rel)
	if (dir != "pg_anon/patches/" && dir != "zhparser/patches/") || !safeName(name) || !strings.HasSuffix(name, ".patch") {
		return "", fmt.Errorf("unsupported ivorysql-contrib patch path %q", rel)
	}
	path := filepath.Dir(filepath.Dir(j.Recipe))
	for part := range strings.SplitSeq(rel, "/") {
		path = filepath.Join(path, part)
		info, err := os.Lstat(path)
		if err != nil {
			return "", err
		}
		if part != name && !info.IsDir() || part == name && (!info.Mode().IsRegular() || info.Size() == 0) {
			return "", fmt.Errorf("invalid ivorysql-contrib patch input: %s", path)
		}
	}
	return path, nil
}

func (j *Job) addIvoryDEBPatches(makefile string) error {
	if !slices.Contains(j.PG, 19) {
		return nil
	}
	for _, word := range strings.Fields(makeCommentPattern.ReplaceAllString(makefile, "")) {
		rel, ok := strings.CutPrefix(strings.Trim(word, "'\"\\"), "../")
		if !ok || !strings.Contains(rel, "/patches/") {
			continue
		}
		path, err := j.ivoryPatchPath(rel)
		if err != nil {
			return err
		}
		if err := j.addLocal(rel, path); err != nil {
			return err
		}
	}
	return nil
}

func (j *Job) stageIvoryDEBPatches(root string) error {
	for rel := range j.RecipeInputs {
		path, err := j.ivoryPatchPath(rel)
		if err != nil {
			return err
		}
		staged := filepath.Join(root, rel)
		if err := copyFile(path, staged, 0644); err != nil {
			return err
		}
		if err := j.verifyInput(rel, staged, ""); err != nil {
			return err
		}
	}
	return nil
}

func rpmIvorySQLContribInputs(j *Job, raw []byte) error {
	j.InputsByPG = map[int][]string{}
	j.Sources = nil
	for _, pg := range j.PG {
		names, err := ivoryRPMSourceNames(pg, string(raw))
		if err != nil {
			return err
		}
		j.InputsByPG[pg] = names
		j.Sources = append(j.Sources, names...)
	}
	j.Sources = unique(j.Sources)
	return nil
}

// Both get and standalone mak expand the native spec independently. Do not
// download or stage inputs if rpmspec selected a different ABI or bundle.
func (j *Job) checkIvoryRPM(pg int, expanded string) error {
	if j.Package != "ivorysql-contrib" {
		return nil
	}
	actual, err := ivoryRPMSourceNames(pg, expanded)
	if err != nil {
		return err
	}
	if !slices.Equal(actual, j.InputsByPG[pg]) {
		return fmt.Errorf("ivorysql-contrib PG%d sources differ from plan: %v", pg, actual)
	}
	return nil
}

// Preview the spec without executing RPM macros. Only PG-major branches may
// select the package identity or its sources. Other conditionals in these
// specs govern distribution-specific release tags, dependencies and patches.
func ivoryRPMSourceNames(pg int, spec string) ([]string, error) {
	major := strconv.Itoa(pg)
	vars := map[string]string{"pgmajorversion": major}
	expand := func(value string) string {
		return ivoryRPMMacro.ReplaceAllStringFunc(value, func(ref string) string {
			if v, ok := vars[ref[2:len(ref)-1]]; ok {
				return v
			}
			return ref
		})
	}
	type branch struct{ active, matched, unknown bool }
	var stack []branch
	var name, archive string
	var helpers []string
	header, _, _ := strings.Cut(spec, "\n%description")
	for line := range strings.SplitSeq(header, "\n") {
		line = strings.TrimSpace(line)
		switch {
		case strings.HasPrefix(line, "%if"):
			m := ivoryRPMBranch.FindStringSubmatch(line)
			selected := m != nil && m[1] == major
			stack = append(stack, branch{active: selected, matched: selected, unknown: m == nil})
			continue
		case strings.HasPrefix(line, "%elif"), line == "%else", line == "%endif":
			if len(stack) == 0 {
				return nil, fmt.Errorf("unmatched RPM conditional %q", line)
			}
			b := &stack[len(stack)-1]
			if line == "%endif" {
				stack = stack[:len(stack)-1]
			} else if line == "%else" {
				b.active, b.matched = !b.matched, true
			} else if m := ivoryRPMBranch.FindStringSubmatch(line); m != nil {
				b.active = !b.matched && m[1] == major
				b.matched = b.matched || b.active
			} else {
				b.unknown = true
			}
			continue
		}
		global := ivoryRPMGlobal.FindStringSubmatch(line)
		field := ivoryRPMHeader.FindStringSubmatch(line)
		if global == nil && field == nil {
			continue
		}
		active := true
		for _, b := range stack {
			if b.unknown {
				return nil, fmt.Errorf("unsupported RPM condition around %q", line)
			}
			active = active && b.active
		}
		if !active {
			continue
		}
		if global != nil {
			value := expand(global[2])
			if global[1] == "pgmajorversion" && value != major {
				return nil, fmt.Errorf("ivorysql-contrib spec pins PG%s, requested PG%d", value, pg)
			}
			vars[global[1]] = value
			continue
		}
		value := expand(field[2])
		switch strings.ToLower(field[1]) {
		case "name":
			name = value
		case "version":
			vars["version"] = value
		default:
			source, err := rpmSourceName(value)
			if err != nil {
				return nil, fmt.Errorf("invalid ivorysql-contrib source for PG%d: %w", pg, err)
			}
			if strings.EqualFold(field[1], "Source0") || strings.EqualFold(field[1], "Source") {
				if archive != "" {
					return nil, fmt.Errorf("multiple ivorysql-contrib Source0 entries for PG%d", pg)
				}
				archive = source
			} else {
				helpers = append(helpers, source)
			}
		}
	}
	if len(stack) != 0 {
		return nil, fmt.Errorf("unclosed RPM conditional in ivorysql-contrib")
	}
	if name != "ivorysql-"+major+"-contrib" {
		return nil, fmt.Errorf("unexpected ivorysql-contrib package %q for PG%d", name, pg)
	}
	version, err := ivorySQLContribVersion(pg, archive)
	if err != nil {
		return nil, err
	}
	if version != vars["version"] {
		return nil, fmt.Errorf("ivorysql-contrib archive %s disagrees with RPM version %q", archive, vars["version"])
	}
	return append([]string{archive}, helpers...), nil
}
