package build

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"pgext/db"
)

type Options struct {
	CatalogFile, PG, SpecDir, Root, Platform, SourceURL, Checksums string
	Mirror, Force, NoDebug, Plan                                   bool
	Jobs                                                           int
}

type Job struct {
	Package          string            `json:"package"`
	Requested        []string          `json:"requested"`
	PG               []int             `json:"pg,omitempty"`
	Recipe           string            `json:"recipe,omitempty"`
	RecipeSHA256     string            `json:"recipe_sha256,omitempty"`
	RecipeTreeSHA256 string            `json:"recipe_tree_sha256,omitempty"`
	Sources          []string          `json:"sources"`
	Stages           []string          `json:"stages"`
	Extension        *Extension        `json:"-"`
	Component        string            `json:"component,omitempty"`
	InputsByPG       map[int][]string  `json:"inputs_by_pg,omitempty"`
	RecipeInputs     map[string]File   `json:"recipe_inputs,omitempty"`
	InputSHA256      map[string]string `json:"input_sha256,omitempty"`
	controls         []string
	standaloneBuild  bool // the recipe builds PostgreSQL itself without an installed pg_config
}
type Plan struct {
	Action   string   `json:"action"`
	Platform Platform `json:"platform"`
	Catalog  *Catalog `json:"catalog"`
	Root     string   `json:"root"`
	Jobs     []*Job   `json:"jobs"`
}
type StageResult struct {
	Package  string  `json:"package"`
	Stage    string  `json:"stage"`
	PG       int     `json:"pg,omitempty"`
	Success  bool    `json:"success"`
	Error    string  `json:"error,omitempty"`
	Duration float64 `json:"seconds"`
	Log      string  `json:"log,omitempty"`
}
type File struct {
	Path   string `json:"path"`
	SHA256 string `json:"sha256"`
	Size   int64  `json:"size"`
}
type Artifact struct {
	File
	Package string `json:"package"`
	Version string `json:"version"`
	Arch    string `json:"arch"`
}
type Result struct {
	Plan
	Success      bool              `json:"success"`
	Error        string            `json:"error,omitempty"`
	Manifest     string            `json:"manifest,omitempty"`
	Stages       []StageResult     `json:"stages"`
	Sources      []File            `json:"sources"`
	Artifacts    []Artifact        `json:"artifacts"`
	ToolVersions map[string]string `json:"tools,omitempty"`
	Image        string            `json:"image,omitempty"`
}

type Engine struct {
	Options       Options
	Platform      Platform
	Catalog       *Catalog
	Exec          Executor
	Err           io.Writer
	Version       string
	aptUpdated    bool
	checksumsPath string
	checksums     map[string]string
}

func New(opts Options, diagnostics io.Writer) (*Engine, error) {
	e, err := NewEnvironment(opts, diagnostics)
	if err != nil {
		return nil, err
	}
	e.Catalog, err = LoadCatalog(opts.CatalogFile)
	return e, err
}

// NewEnvironment does not load extension metadata: repairing a builder must
// remain possible when its local catalog is absent or invalid.
func NewEnvironment(opts Options, diagnostics io.Writer) (*Engine, error) {
	p, err := DetectPlatform()
	if err != nil {
		return nil, err
	}
	if opts.Platform != "" {
		q, e := PlanPlatform(opts.Platform)
		if e != nil {
			return nil, e
		}
		if !opts.Plan && (q.OS != p.OS || q.Arch != p.Arch) {
			return nil, fmt.Errorf("--platform can select a different system only with --plan")
		}
		if opts.Plan && (q.OS != p.OS || q.Arch != p.Arch) {
			p = q
		}
	}
	h, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}
	if opts.Root == "" {
		opts.Root = filepath.Join(h, "ext")
	}
	opts.Root, err = filepath.Abs(opts.Root)
	if err != nil {
		return nil, err
	}
	if opts.SpecDir == "" {
		if p.Family == "rpm" {
			opts.SpecDir = filepath.Join(h, "rpmbuild")
		} else {
			opts.SpecDir = filepath.Join(h, "debbuild")
		}
	}
	opts.SpecDir, err = filepath.Abs(opts.SpecDir)
	if err != nil {
		return nil, err
	}
	if opts.Jobs < 0 {
		return nil, fmt.Errorf("jobs cannot be negative")
	}
	if _, err := ParsePG(opts.PG); err != nil {
		return nil, err
	}
	if diagnostics == nil {
		diagnostics = io.Discard
	}
	return &Engine{Options: opts, Platform: p, Exec: NativeExecutor{}, Err: diagnostics}, nil
}

func (e *Engine) Prepare(action string, names []string) (*Plan, error) {
	if _, err := e.getChecksums(); err != nil {
		return nil, err
	}
	stages := map[string][]string{"get": {"get"}, "dep": {"dep"}, "make": {"make"}, "pkg": {"get", "dep", "make"}}[action]
	if stages == nil {
		return nil, fmt.Errorf("unknown action %s", action)
	}
	if len(names) == 0 {
		return nil, fmt.Errorf("specify at least one extension or package")
	}
	if action != "get" && e.Platform.Family == "" {
		return nil, fmt.Errorf("package operations require a supported Linux builder; use --plan --platform for a preview")
	}
	p := &Plan{Action: action, Platform: e.Platform, Catalog: e.Catalog, Root: e.Options.Root}
	seen := map[string]*Job{}
	for _, name := range names {
		j, err := e.resolveJob(name)
		if err != nil {
			return nil, err
		}
		key := fmt.Sprintf("%s/%v", j.Package, j.PG)
		if previous := seen[key]; previous != nil {
			previous.Requested = append(previous.Requested, name)
			previous.controls = unique(append(previous.controls, j.controls...))
			continue
		}
		j.Stages = stages
		if e.Platform.Family == "rpm" {
			j.Recipe = filepath.Join(e.Options.SpecDir, "SPECS", j.Package+".spec")
		} else {
			dir := j.Package
			if j.Component != "" {
				dir = "mimus"
			}
			j.Recipe = filepath.Join(e.Options.SpecDir, dir, "Makefile")
		}
		raw, err := os.ReadFile(j.Recipe)
		if err != nil {
			if action != "get" {
				return nil, fmt.Errorf("recipe for %s: %w; run pgext env spec", name, err)
			}
			j.Recipe = ""
		} else {
			if e.Platform.Family == "rpm" && action != "get" {
				if match := minimumELPattern.FindSubmatch(raw); match != nil {
					minimum, _ := strconv.Atoi(string(match[1]))
					current, _ := strconv.Atoi(strings.TrimPrefix(e.Platform.OS, "el"))
					if current < minimum {
						return nil, fmt.Errorf("%s requires EL%d or newer", j.Package, minimum)
					}
				}
			}
			j.RecipeSHA256 = Hash(raw)
			j.RecipeTreeSHA256, err = recipeTreeHashFor(e.Platform.Family, j.Recipe)
			if err != nil {
				return nil, err
			}
		}
		if !j.standaloneBuild && (action != "get" || e.Options.PG != "" || (j.Recipe != "" && e.Platform.Family != "")) {
			// Source preparation must also work before development tools are
			// installed, and fetch every declared per-major source variant.
			j.PG, err = e.jobPG(j, raw, e.Options.Plan || action == "get")
			if err != nil {
				return nil, err
			}
		}
		j.Sources = e.sourceNames(j, raw)
		if err := e.recipeInputs(j, raw); err != nil {
			return nil, fmt.Errorf("%s inputs: %w", name, err)
		}
		if action == "get" && len(j.Sources) == 0 && j.Recipe == "" {
			return nil, fmt.Errorf("no source declared for %s", name)
		}
		for _, s := range j.Sources {
			if !safeName(s) {
				return nil, fmt.Errorf("unsafe source filename %q", s)
			}
		}
		seen[key] = j
		p.Jobs = append(p.Jobs, j)
	}
	return p, nil
}

func (e *Engine) resolveJob(name string) (*Job, error) {
	if !safeName(name) {
		return nil, fmt.Errorf("invalid extension/package/source name %q", name)
	}
	j := &Job{Package: recipeName(e.Platform.Family, name), Requested: []string{name}}
	if j.Package != openHaloPackage && !openHaloVersionedName.MatchString(name) {
		j.Extension = e.Catalog.Resolve(name)
		if j.Extension == nil {
			// A native recipe name must carry the same catalog inputs as its
			// extension alias, even when it is the first argument in a batch.
			for _, candidate := range e.Catalog.Packages {
				if candidate.nativeRecipe(e.Platform.Family) == j.Package &&
					(j.Extension == nil || candidate.Package < j.Extension.Package) {
					j.Extension = candidate
				}
			}
		}
		if j.Extension != nil {
			j.Package = j.Extension.nativeRecipe(e.Platform.Family)
		}
	}
	var pinned int
	if base, major, ok := kernelAlias(name); ok {
		j.Package, pinned = base, major
	}
	if name == "mimus" || name == "mimus-19" || strings.HasPrefix(name, "mimus-") {
		j.Component = strings.TrimPrefix(strings.TrimPrefix(name, "mimus-"), "19-")
		if name == "mimus" || name == "mimus-19" {
			j.Component = "kernel"
		}
		if j.Component == "kernel" {
			j.Package = "mimus"
		} else {
			j.Package = "mimus-" + j.Component
		}
	}
	var supported []int
	switch j.Package {
	case openHaloPackage:
		supported = []int{19}
		// Older catalogs also list tarballs for obsolete OpenHalo branches.
		j.Extension = nil
	case "ivorysql":
		supported = []int{19, 18, 17, 16, 15}
	case "pgedge":
		supported = []int{18, 19, 17, 16, 15}
	case "polardb":
		supported = []int{17}
	case "babelfish":
		supported = []int{17, 18, 19}
	case "orioledb":
		supported = []int{18, 17, 16}
	case "ivorysql-contrib":
		supported = []int{19, 18}
	case "pgtde":
		supported = []int{18, 19}
	case "libpgfeutils15", "libpgfeutils16", "libpgfeutils17", "libpgfeutils18":
		if e.Platform.Family != "rpm" {
			return j, nil
		}
		// Each RPM compiles a static library from its own PostgreSQL tree.
		major, _ := strconv.Atoi(strings.TrimPrefix(j.Package, "libpgfeutils"))
		supported = []int{major}
	default:
		if openHaloVersionedName.MatchString(j.Package) {
			return nil, fmt.Errorf("unsupported OpenHalo target %q, use openhalo", j.Package)
		}
		if j.Component == "" {
			return j, nil
		}
		supported = []int{19}
	}
	majors, err := ParsePG(e.Options.PG)
	if err != nil {
		return nil, err
	}
	if pinned != 0 {
		if len(majors) > 0 && (len(majors) != 1 || majors[0] != pinned) {
			return nil, fmt.Errorf("%s requires PG%d", name, pinned)
		}
		majors = []int{pinned}
	}
	member := e.Catalog.Extensions[name]
	if member == nil {
		member = e.Catalog.kernelAliases[name]
	}
	if member != nil && j.Package != openHaloPackage && name != j.Package && member.PG != nil {
		supported = slices.DeleteFunc(slices.Clone(supported), func(pg int) bool { return !slices.Contains(member.PG, pg) })
		if len(supported) == 0 {
			return nil, fmt.Errorf("%s is unavailable in the supported kernel versions", name)
		}
	}
	if member != nil && member.NeedDDL {
		j.controls = []string{name}
	}
	if len(majors) == 0 {
		majors = supported[:1] // the native recipe's default kernel
	}
	for _, pg := range majors {
		if !slices.Contains(supported, pg) {
			return nil, fmt.Errorf("%s requires --pg in %v, got %d", j.Package, supported, pg)
		}
		// IvorySQL ships its own PG19 kernel and libpq on EL8.
		if j.Package != "ivorysql" && !db.SupportsOSPG(e.Platform.OS, pg) {
			return nil, fmt.Errorf("%s PG%d is unavailable on %s", j.Package, pg, e.Platform.OS)
		}
	}
	j.PG = majors
	j.standaloneBuild = true
	return j, nil
}

func (e *Engine) jobPG(j *Job, recipe []byte, planOnly bool) ([]int, error) {
	requested, err := ParsePG(e.Options.PG)
	if err != nil {
		return nil, err
	}
	supported := recipePG(e.Platform, e.Options.SpecDir, j.Package, recipe)
	// A recipe's declared targets are authoritative. The source compatibility
	// list is only a fallback; rpm_pg/deb_pg describe published packages.
	if len(supported) == 0 && j.Extension != nil {
		supported = j.Extension.PG
	}
	perPG := strings.Contains(string(recipe), "pgmajorversion") || strings.Contains(string(recipe), "PG_VERSIONS") || strings.Contains(string(recipe), "PG_MAJOR")
	if e.Platform.Family == "deb" {
		_, err := os.Stat(filepath.Join(filepath.Dir(j.Recipe), "debian", "pgversions"))
		perPG = perPG || err == nil
	}
	if j.Extension != nil {
		template := j.Extension.DEB
		if e.Platform.Family == "rpm" {
			template = j.Extension.RPM
		}
		perPG = perPG || strings.Contains(template, "$v")
	}
	if !perPG {
		if len(requested) > 0 {
			return nil, fmt.Errorf("%s is not a PostgreSQL-major-specific recipe; omit --pg", j.Package)
		}
		return nil, nil
	}
	if supported != nil && len(supported) == 0 {
		return nil, fmt.Errorf("catalog lists no supported PostgreSQL majors for %s", j.Package)
	}
	if len(requested) > 0 {
		for _, pg := range requested {
			if !db.SupportsOSPG(e.Platform.OS, pg) {
				return nil, fmt.Errorf("%s does not support PG%d on %s", j.Package, pg, e.Platform.OS)
			}
			if len(supported) > 0 && !slices.Contains(supported, pg) {
				return nil, fmt.Errorf("%s recipe does not support PG%d (declared: %v)", j.Package, pg, supported)
			}
		}
		return requested, nil
	}
	if len(supported) == 0 {
		supported = db.SupportedPGVersionsForOS(e.Platform.OS)
	}
	var out []int
	for _, pg := range supported {
		if !db.SupportsOSPG(e.Platform.OS, pg) {
			continue
		}
		if planOnly {
			out = append(out, pg)
		} else if _, err := os.Stat(e.Platform.PGConfig(pg)); err == nil {
			out = append(out, pg)
		}
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("no supported PostgreSQL development installation for %s; run pgext env tool or specify --pg", j.Package)
	}
	return out, nil
}

// Run emits a result even on failure. No stage invokes another stage implicitly.
func (e *Engine) Run(ctx context.Context, p *Plan) (r *Result, runErr error) {
	r = &Result{Plan: *p, Stages: []StageResult{}, Sources: []File{}, Artifacts: []Artifact{}, ToolVersions: map[string]string{"pgext": e.Version}, Image: os.Getenv("PGEXT_BUILD_IMAGE")}
	defer func() {
		if runErr != nil {
			r.Success, r.Error = false, runErr.Error()
		}
		if r.Manifest != "" {
			if err := writeJSON(r.Manifest, r); err != nil {
				runErr = errors.Join(runErr, fmt.Errorf("save result: %w", err))
				r.Success, r.Error = false, runErr.Error()
			}
		}
	}()
	if e.Options.Plan {
		r.Success = true
		return r, nil
	}
	if err := os.MkdirAll(filepath.Join(e.Options.Root, "log"), 0755); err != nil {
		return r, err
	}
	run, err := os.MkdirTemp(filepath.Join(e.Options.Root, "log"), "run-")
	if err != nil {
		return r, err
	}
	r.Manifest = filepath.Join(run, "result.json")
	for _, j := range p.Jobs {
		for _, stage := range j.Stages {
			if j.Recipe != "" {
				b, err := os.ReadFile(j.Recipe)
				if err != nil {
					return r, err
				}
				tree, err := recipeTreeHashFor(e.Platform.Family, j.Recipe)
				if err != nil {
					return r, err
				}
				if Hash(b) != j.RecipeSHA256 || tree != j.RecipeTreeSHA256 {
					return r, fmt.Errorf("recipe changed after planning: %s", j.Recipe)
				}
			}
			start := time.Now()
			s := StageResult{Package: j.Package, Stage: stage}
			log, logErr := os.CreateTemp(run, j.Package+"-"+stage+"-*.log")
			if logErr != nil {
				return r, logErr
			}
			s.Log = log.Name()
			w := io.MultiWriter(e.Err, log)
			fmt.Fprintf(w, "pgext %s %s: %s PG%v\n", p.Action, j.Package, stage, j.PG)
			switch stage {
			case "get":
				err = e.get(ctx, j, r, w)
			case "dep":
				err = e.dep(ctx, j, w)
			case "make":
				err = e.make(ctx, j, r, w)
			}
			_ = log.Close()
			s.Success = err == nil
			s.Duration = time.Since(start).Seconds()
			if err != nil {
				s.Error = err.Error()
				r.Error = err.Error()
			}
			r.Stages = append(r.Stages, s)
			if err != nil {
				return r, err
			}
		}
	}
	r.Success = true
	return r, nil
}

func writeJSON(path string, v any) error {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	return AtomicWrite(path, append(b, '\n'), 0644)
}
