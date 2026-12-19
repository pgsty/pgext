// Native kernel recipes carry inputs which cannot be inferred from an extension control.
package build

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

var kernelNamePattern = regexp.MustCompile("^(ivorysql|pgedge|pgtde|babelfish|orioledb|polardb)-([0-9]+)$")

func kernelAlias(name string) (string, int, bool) {
	if name == "ivorysql-18-contrib" {
		return "ivorysql-contrib", 18, true
	}
	m := kernelNamePattern.FindStringSubmatch(name)
	if m == nil {
		return "", 0, false
	}
	pg, err := strconv.Atoi(m[2])
	if err != nil || pg == 0 {
		pg = -1
	}
	return m[1], pg, true
}

func (j *Job) verifyInput(name, path, expected string) error {
	f, err := fileInfo(path)
	if err != nil {
		return err
	}
	if f.Size == 0 || expected != "" && f.SHA256 != expected || j.InputSHA256[name] != "" && f.SHA256 != j.InputSHA256[name] {
		return fmt.Errorf("recipe input checksum mismatch: %s", name)
	}
	if local, ok := j.RecipeInputs[name]; ok && local.SHA256 != f.SHA256 {
		return fmt.Errorf("recipe input changed: %s", name)
	}
	return nil
}

func (j *Job) addLocal(name, path string) error {
	f, err := fileInfo(path)
	if err != nil {
		return err
	}
	if sum := j.InputSHA256[name]; sum != "" && sum != f.SHA256 {
		return fmt.Errorf("%s differs from recipe lock", path)
	}
	if j.RecipeInputs == nil {
		j.RecipeInputs = map[string]File{}
	}
	j.RecipeInputs[name] = f
	return nil
}

// A split kernel needs a patched PostgreSQL tree, a separate SDK and
// component locks. A leftover monolithic manifest cannot describe that build.
var splitKernelRecipe = regexp.MustCompile(`(?m)^[ \t]*(?:Source[0-9]*:[ \t]+pg-sources\.json|include[ \t]+\.\./kernels/kernel\.mk)[ \t]*$`)

func (e *Engine) recipeInputs(j *Job, raw []byte) error {
	if j.Recipe == "" {
		return nil
	}
	dir := filepath.Dir(j.Recipe)
	if j.Component != "" {
		return e.mimusInputs(j, dir)
	}
	switch j.Package {
	case "pgtde", "babelfish", "orioledb":
		if splitKernelRecipe.Match(raw) {
			return fmt.Errorf("split kernel recipe requires its native bundle target; use the published recipes from pgext env spec for this CLI")
		}
	}
	switch j.Package {
	case "pgedge", "ivorysql", "babelfish", "orioledb":
		if e.Platform.Family == "deb" && len(makeAssignPattern.FindSubmatch(raw)) != 0 {
			return debKernelArchives(j, dir, string(raw))
		}
	case "pgtde":
		return e.perconaInputs(j, raw, dir)
	case "ivorysql-contrib":
		if e.Platform.Family == "deb" {
			b, err := os.ReadFile(filepath.Join(dir, "versions.mk"))
			if err != nil {
				return err
			}
			j.Sources = recipeSources(string(b))
		} else {
			// Single fixed PG18 ABI. The spec uses literal globals for its
			// name and version rather than a numeric Version header.
			spec := string(raw)
			for _, m := range literalRPMGlobal.FindAllStringSubmatch(spec, -1) {
				spec = strings.ReplaceAll(spec, "%{"+m[1]+"}", m[2])
			}
			if v := rpmVersionLine.FindStringSubmatch(spec); v != nil {
				spec = strings.ReplaceAll(spec, "%{version}", v[1])
			}
			for _, m := range rpmSourceLines.FindAllStringSubmatch(spec, -1) {
				j.Sources = append(j.Sources, m[1])
			}
		}
		if len(j.Sources) == 0 {
			return fmt.Errorf("missing contrib source archive")
		}
	}
	return nil
}

var literalRPMGlobal = regexp.MustCompile(`(?m)^%global[ \t]+(\w+)[ \t]+([\w.+~-]+)[ \t]*$`)
var perconaVersion = regexp.MustCompile(`(?m)^(?:PG_VERSION[ \t]*[?:]?=[ \t]*|%global pgversion[ \t]+)([0-9.]+)[ \t]*$`)
var perconaManifest = regexp.MustCompile(`(?m)^Source\d*:[ \t]+(pgtde-%\{pgversion\}[^ \t\r\n]*\.sha256)`)

func (e *Engine) perconaInputs(j *Job, raw []byte, dir string) error {
	content := string(raw)
	pattern := "pgtde-@VERSION@.sources.sha256"
	rpm := e.Platform.Family == "rpm"
	if rpm {
		m := perconaManifest.FindStringSubmatch(content)
		if m == nil {
			return nil // Legacy recipe without per-version manifests.
		}
		pattern = strings.ReplaceAll(m[1], "%{pgversion}", "@VERSION@")
		dir = filepath.Join(dir, "manifests")
	} else {
		if !strings.Contains(content, "include versions.mk") {
			return nil
		}
		b, err := os.ReadFile(filepath.Join(dir, "versions.mk"))
		if err != nil {
			return err
		}
		content = string(b)
	}
	j.Sources = nil
	j.InputsByPG = map[int][]string{}
	j.InputSHA256 = map[string]string{}
	for _, pg := range j.PG {
		var version string
		for _, m := range perconaVersion.FindAllStringSubmatch(content, -1) {
			if strings.HasPrefix(m[1], strconv.Itoa(pg)+".") {
				version = m[1]
				if !rpm || e.Platform.OS != "el8" {
					break
				}
			}
		}
		manifest := strings.ReplaceAll(pattern, "@VERSION@", version)
		if version == "" || !safeName(manifest) {
			return fmt.Errorf("invalid source manifest for PG%d: %q", pg, manifest)
		}
		path := filepath.Join(dir, manifest)
		b, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		var names []string
		for _, line := range strings.Split(strings.TrimSpace(string(b)), "\n") {
			f := strings.Fields(line)
			if len(f) != 2 || !sha256HexPattern.MatchString(f[0]) || !safeName(f[1]) {
				return fmt.Errorf("invalid %s entry", manifest)
			}
			f[0] = strings.ToLower(f[0])
			if old := j.InputSHA256[f[1]]; old != "" && old != f[0] {
				return fmt.Errorf("conflicting checksums for %s", f[1])
			}
			j.InputSHA256[f[1]] = f[0]
			names = append(names, f[1])
		}
		if rpm {
			if err := j.addLocal(manifest, path); err != nil {
				return err
			}
			names = append(names, manifest)
		}
		j.InputsByPG[pg] = names
		j.Sources = append(j.Sources, names...)
	}
	j.Sources = unique(j.Sources)
	return nil
}

func (e *Engine) mimusInputs(j *Job, dir string) error {
	rpm := e.Platform.Family == "rpm"
	var localDirs []string
	if rpm {
		localDirs = []string{filepath.Join(dir, "patches")}
		dir = filepath.Join(dir, "mimus")
	} else {
		root := filepath.Dir(dir)
		localDirs = []string{filepath.Join(root, "pg_anon", "patches"), filepath.Join(root, "babelfish", "debian"), filepath.Join(root, "documentdb")}
	}
	lock := filepath.Join(dir, "mimus-19.sources.lock")
	b, err := os.ReadFile(lock)
	if err != nil {
		return err
	}
	j.InputSHA256 = map[string]string{}
	j.Sources = nil
	for _, line := range strings.Split(string(b), "\n") {
		fields := strings.Fields(line)
		if len(fields) == 0 || fields[0] != j.Component {
			continue
		}
		if len(fields) < 3 || !sha256HexPattern.MatchString(fields[1]) || !safeName(fields[2]) {
			return fmt.Errorf("invalid %s lock entry", j.Component)
		}
		name := fields[2]
		if _, ok := j.InputSHA256[name]; ok {
			return fmt.Errorf("duplicate %s input %s", j.Component, name)
		}
		j.InputSHA256[name] = strings.ToLower(fields[1])
		j.Sources = append(j.Sources, name)
		for _, d := range append([]string{dir}, localDirs...) {
			for _, alias := range fields[2:] {
				if !safeName(alias) {
					continue
				}
				if p := filepath.Join(d, alias); fileExists(p) {
					if err := j.addLocal(name, p); err != nil {
						return err
					}
					break
				}
			}
			if _, ok := j.RecipeInputs[name]; ok {
				break
			}
		}
	}
	if len(j.Sources) == 0 {
		return fmt.Errorf("component %q absent from %s", j.Component, lock)
	}
	if rpm {
		helpers := []string{"mimus-extension.sh", "mimus-19.sources.lock"}
		if j.Component == "kernel" {
			helpers = []string{"mimus-kernel.sh"}
		}
		for _, n := range helpers {
			if err := j.addLocal(n, filepath.Join(dir, n)); err != nil {
				return err
			}
			j.Sources = append(j.Sources, n)
		}
	}
	return nil
}

func (j *Job) kernelPrefix(pg int) string {
	forks := map[string]string{"ivorysql": "ivory", "pgedge": "pgedge", "polardb": "polar", "babelfish": "babelfish", "orioledb": "oriole", "pgtde": "pgtde", openHaloPackage: "halo", "mimus": "mimus"}
	if fork := forks[j.Package]; fork != "" {
		return fmt.Sprintf("/usr/%s-%d", fork, pg)
	}
	return ""
}

// These kernel recipes declare archives before check-src. Only interpret their
// version assignments and PG_MAJOR branches. Never execute recipe commands.
var kernelBranch = regexp.MustCompile(`^(?:else )?ifeq\s*\(\$\(PG_MAJOR\),\s*([0-9]+)\)$`)

func debKernelArchives(j *Job, dir, content string) error {
	header, _, _ := strings.Cut(content, "\ncheck-src:")
	if strings.Contains(header, "include versions.mk") {
		data, err := os.ReadFile(filepath.Join(dir, "versions.mk"))
		if err != nil {
			return err
		}
		header = strings.ReplaceAll(header, "include versions.mk", string(data))
	}
	j.InputsByPG = map[int][]string{}
	j.Sources = nil
	for _, pg := range j.PG {
		major := strconv.Itoa(pg)
		active, matched := true, false
		values := map[string]string{"PG_MAJOR": major}
		if j.Package == "ivorysql" {
			// Only snapshot builds define this optional suffix in versions.mk.
			values["IVORY_SNAPSHOT"] = ""
		}
		var archives []string
		for line := range strings.SplitSeq(header, "\n") {
			switch {
			case kernelBranch.MatchString(line):
				active = kernelBranch.FindStringSubmatch(line)[1] == major
				matched = active || strings.HasPrefix(line, "else ") && matched
			case line == "else":
				active = !matched
			case line == "endif":
				active, matched = true, false
			case strings.HasPrefix(line, "if"), strings.HasPrefix(line, "else "):
				return fmt.Errorf("unsupported kernel source condition %q", line)
			case active:
				m := makeAssignPattern.FindStringSubmatch(line)
				if m == nil || m[1] == "PG_MAJOR" || strings.Contains(m[1], "SOURCE") {
					continue
				}
				values[m[1]] = strings.TrimSpace(strings.Split(m[2], "#")[0])
				if m[1] == "TARBALL" || strings.HasSuffix(m[1], "_TARBALL") {
					archives = append(archives, m[1])
				}
			}
		}
		var names []string
		for _, key := range archives {
			name := values[key]
			for range 4 {
				next := makeVarRefPattern.ReplaceAllStringFunc(name, func(ref string) string {
					if value, ok := values[ref[2:len(ref)-1]]; ok {
						return value
					}
					return ref
				})
				if next == name {
					break
				}
				name = next
			}
			if !safeName(name) {
				return fmt.Errorf("invalid %s for PG%d: %q", key, pg, name)
			}
			names = append(names, name)
		}
		if len(names) == 0 {
			return fmt.Errorf("missing kernel archive declarations for PG%d", pg)
		}
		j.InputsByPG[pg] = names
		j.Sources = append(j.Sources, names...)
	}
	j.Sources = unique(j.Sources)
	return nil
}
