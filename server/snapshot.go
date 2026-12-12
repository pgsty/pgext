/*
Copyright 2018-2026 Ruohang Feng <rh@vonng.com>
*/
package server

import (
	"context"
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"pgext/db"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sirupsen/logrus"
)

// FamilyMember carries per-sibling fields needed by extension and package
// detail views without triggering N+1 /api/v1/ext/{sibling} lookups.
type FamilyMember struct {
	Name     string   `json:"name"`
	Schemas  []string `json:"schemas,omitempty"`
	Requires []string `json:"requires,omitempty"`
}

// Ext is one canonical extension record from pgext.universe.
type Ext struct {
	ID       int    `json:"id"`
	Name     string `json:"name"`
	Pkg      string `json:"pkg"`
	LeadExt  string `json:"lead_ext"`
	Category string `json:"category"`

	Packaged  bool     `json:"packaged"`
	Lifecycle string   `json:"lifecycle,omitempty"`
	Kind      string   `json:"kind"`
	Kernel    string   `json:"kernel,omitempty"`
	Vendor    string   `json:"vendor,omitempty"`
	Contrib   bool     `json:"contrib"`
	Lang      string   `json:"lang"`
	License   string   `json:"license,omitempty"`
	Tags      []string `json:"tags,omitempty"`

	Version    string `json:"version,omitempty"`
	URL        string `json:"url,omitempty"`
	RepoURL    string `json:"repo_url,omitempty"`
	HomeURL    string `json:"home_url,omitempty"`
	DocURL     string `json:"doc_url,omitempty"`
	LicenseURL string `json:"license_url,omitempty"`
	ControlURL string `json:"control_url,omitempty"`
	AuthorURL  string `json:"author_url,omitempty"`
	CargoURL   string `json:"cargo_url,omitempty"`
	PGXNURL    string `json:"pgxn_url,omitempty"`

	HasBin      bool `json:"has_bin"`
	HasLib      bool `json:"has_lib"`
	NeedDDL     bool `json:"need_ddl"`
	NeedLoad    bool `json:"need_load"`
	Trusted     bool `json:"trusted"`
	Relocatable bool `json:"relocatable"`
	Lead        bool `json:"lead"`

	Libs        []string       `json:"libs,omitempty"`
	PreloadLibs []string       `json:"preload_libs,omitempty"`
	Schemas     []string       `json:"schemas,omitempty"`
	PG          []PGMajor      `json:"pg_ver,omitempty"`
	Requires    []string       `json:"requires,omitempty"`
	RequiredBy  []string       `json:"required_by,omitempty"`
	SeeAlso     []string       `json:"see_also,omitempty"`
	Siblings    []string       `json:"siblings,omitempty"`
	Family      []FamilyMember `json:"family,omitempty"`

	Tarball  string   `json:"tarball,omitempty"`
	PGRXVer  string   `json:"pgrx_ver,omitempty"`
	Repo     string   `json:"repo,omitempty"`
	RPMVer   string   `json:"rpm_ver,omitempty"`
	RPMRepo  string   `json:"rpm_repo,omitempty"`
	RPMPkg   string   `json:"rpm_pkg,omitempty"`
	RPMPG    []int    `json:"rpm_pg,omitempty"`
	RPMDeps  []string `json:"rpm_deps,omitempty"`
	RPMBuild bool     `json:"rpm_build"`
	DEBVer   string   `json:"deb_ver,omitempty"`
	DEBRepo  string   `json:"deb_repo,omitempty"`
	DEBPkg   string   `json:"deb_pkg,omitempty"`
	DEBPG    []int    `json:"deb_pg,omitempty"`
	DEBDeps  []string `json:"deb_deps,omitempty"`
	DEBBuild bool     `json:"deb_build"`

	Stars    *int `json:"stars,omitempty"`
	Watchers *int `json:"watchers,omitempty"`
	Forks    *int `json:"forks,omitempty"`

	RepoCreatedAt string `json:"repo_created_at,omitempty"`
	LastCommit    string `json:"last_commit,omitempty"`
	LastRelease   string `json:"last_release,omitempty"`
	LastActive    string `json:"last_active,omitempty"`
	CheckedAt     string `json:"checked_at,omitempty"`
	MTime         string `json:"mtime,omitempty"`

	EnDesc  string          `json:"en_desc,omitempty"`
	ZhDesc  string          `json:"zh_desc,omitempty"`
	Comment string          `json:"comment,omitempty"`
	Extra   json.RawMessage `json:"extra,omitempty"`

	// Compact package availability indices. Each value is
	// pgIndex*len(snapshot.OSs)+osIndex for a binary containing this member.
	TargetIdx    []int  `json:"target_idx,omitempty"`
	otherProject string // lead of a distinct project sharing the canonical package handle
	FamilySize   int    `json:"family_size"`

	HasEnDoc bool `json:"has_en_doc"`
	HasZhDoc bool `json:"has_zh_doc"`
}

func (e *Ext) kernelBundle() bool {
	return !e.Packaged && db.IsPolarDBBundle(e.Kernel, e.RPMPkg, e.DEBPkg)
}

func (e *Ext) sourceOnly() bool {
	return !e.Packaged && !e.kernelBundle() && (e.RepoURL != "" || e.Tarball != "")
}

// Category is one row of pgext.category with a member count.
type Category struct {
	ID     int    `json:"id"`
	Name   string `json:"name"`
	ZhDesc string `json:"zh_desc"`
	EnDesc string `json:"en_desc"`
	Count  int    `json:"count"`
}

// Snapshot is an immutable in-memory copy of the slowly-changing catalog.
// It doubles as the query cache: list, detail, dimension and bootstrap
// endpoints are answered from here; only per-extension package/doc queries hit the pool.
type Snapshot struct {
	LoadedAt time.Time
	Version  string // stable content ETag for bootstrap/list payloads

	Exts   []*Ext
	ByName map[string]*Ext
	Cats   []Category
	PGs    []int    // active PostgreSQL majors, descending
	OSs    []string // active OS targets, canonical order

	CountPackaged        int
	CountProjects        int
	CountPackagedProject int
	CountVendor          int
	CountKernel          int
	CountContrib         int
	CountDocs            int
	CountSourceOnly      int
	CountPackages        int // distinct package families on active pg/os targets in pgext.pkg
	CountBuildSlots      int // recorded active pkg × pg × os combinations, including MISS and N/A

	packageLeads  map[string]string // only packages with more than one lead
	bootstrapJSON []byte
	bootstrapTag  string
}

// counts summarizes the snapshot totals for /api/v1/meta and /api/v1/bootstrap.
func (s *Snapshot) counts() map[string]int {
	return map[string]int{
		"total":             len(s.Exts),
		"packaged":          s.CountPackaged,
		"projects":          s.CountProjects,
		"packaged_projects": s.CountPackagedProject,
		"source_only":       s.CountSourceOnly,
		"vendor":            s.CountVendor,
		"kernel":            s.CountKernel,
		"contrib":           s.CountContrib,
		"docs":              s.CountDocs,
		"packages":          s.CountPackages,
		"build_slots":       s.CountBuildSlots,
	}
}

// Store holds the current snapshot and refreshes it in the background.
type Store struct {
	pool *pgxpool.Pool
	snap atomic.Pointer[Snapshot]

	mu         sync.Mutex // guards Reload
	lastReload time.Time
}

func NewStore(pool *pgxpool.Pool) *Store { return &Store{pool: pool} }

// Get returns the current snapshot (never nil after successful boot).
func (s *Store) Get() *Snapshot { return s.snap.Load() }

// Reload loads a fresh snapshot from the database and swaps it in.
// Calls within 5 seconds of the previous reload are coalesced into a no-op.
func (s *Store) Reload(ctx context.Context) (*Snapshot, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if cur := s.snap.Load(); cur != nil && time.Since(s.lastReload) < 5*time.Second {
		return cur, nil
	}
	snap, err := loadSnapshot(ctx, s.pool)
	if err != nil {
		return nil, err
	}
	s.snap.Store(snap)
	s.lastReload = time.Now()
	logrus.Infof("snapshot loaded: %d extensions, %d projects (%d packaged extensions), %d categories, pg=%v, %d os targets",
		len(snap.Exts), snap.CountProjects, snap.CountPackaged, len(snap.Cats), snap.PGs, len(snap.OSs))
	return snap, nil
}

// StartRefresher reloads the snapshot every ttl until ctx is done.
func (s *Store) StartRefresher(ctx context.Context, ttl time.Duration) {
	if ttl <= 0 {
		return
	}
	go func() {
		t := time.NewTicker(ttl)
		defer t.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-t.C:
				rctx, cancel := context.WithTimeout(ctx, 30*time.Second)
				if _, err := s.Reload(rctx); err != nil {
					logrus.Warnf("snapshot refresh failed (serving stale data): %v", err)
				}
				cancel()
			}
		}
	}()
}

// universeQuery selects every catalog column in Scan order; nullable columns
// are coalesced to their zero value so rows scan straight into Ext fields.
const universeQuery = `
SELECT id, name, pkg, lead_ext, category,
       packaged, coalesce(lifecycle, ''), kind, coalesce(kernel, ''), coalesce(vendor, ''),
       contrib, lang, coalesce(license, ''), tags,
       coalesce(version, ''), url, coalesce(repo_url, ''), coalesce(home_url, ''), coalesce(doc_url, ''),
       coalesce(license_url, ''), coalesce(control_url, ''), coalesce(author_url, ''), coalesce(cargo_url, ''), coalesce(pgxn_url, ''),
       coalesce(has_bin, false), coalesce(has_lib, false), need_ddl, coalesce(need_load, false), coalesce(trusted, false), coalesce(relocatable, false),
       libs, schemas, pg_ver, requires, required_by, see_also,
       coalesce(tarball, ''), coalesce(pgrx_ver, ''),
       coalesce(rpm_ver, ''), coalesce(rpm_repo, ''), coalesce(rpm_pkg, ''), rpm_pg, rpm_deps, rpm_build,
       coalesce(deb_ver, ''), coalesce(deb_repo, ''), coalesce(deb_pkg, ''), deb_pg, deb_deps, deb_build,
       stars, watchers, forks,
       coalesce(repo_created_at::text, ''), coalesce(last_commit::text, ''), coalesce(last_release::text, ''),
       coalesce(last_active::text, ''), coalesce(checked_at::text, ''),
       coalesce(en_desc, ''), coalesce(zh_desc, ''), coalesce(comment, ''), extra, mtime::text,
       COALESCE(extra->>'repo',
         CASE WHEN contrib THEN 'CONTRIB'
              WHEN rpm_repo = deb_repo THEN rpm_repo
              WHEN rpm_repo IS NULL THEN deb_repo
              WHEN deb_repo IS NULL THEN rpm_repo
              ELSE 'MIXED' END,
         'n/a') AS repo
FROM pgext.universe`

func verifyUniverseSchema(ctx context.Context, pool *pgxpool.Pool) error {
	const q = `
	SELECT coalesce(string_agg(required, ', ' ORDER BY required), '')
	FROM unnest(ARRAY['packaged','lifecycle','kind','kernel','vendor','repo_url','required_by','rpm_build','deb_build','last_active','checked_at']) AS required
	WHERE NOT EXISTS (
		SELECT 1 FROM information_schema.columns
		WHERE table_schema = 'pgext' AND table_name = 'universe' AND column_name = required
	)`
	var missing string
	if err := pool.QueryRow(ctx, q).Scan(&missing); err != nil {
		return fmt.Errorf("inspect pgext.universe schema: %w", err)
	}
	if missing != "" {
		return fmt.Errorf("pgext.universe uses an incompatible schema (missing: %s); load the current db/schema.sql before starting pgext serve", missing)
	}
	var hasVersionKey bool
	if err := pool.QueryRow(ctx, "SELECT to_regprocedure('pgext.package_version_key(text,text)') IS NOT NULL").Scan(&hasVersionKey); err != nil {
		return fmt.Errorf("check package version functions: %w", err)
	}
	if !hasVersionKey {
		return fmt.Errorf("package version functions missing: run pgext schema and pgext parse before starting pgext serve")
	}
	return nil
}

func loadSnapshot(ctx context.Context, pool *pgxpool.Pool) (*Snapshot, error) {
	if err := verifyUniverseSchema(ctx, pool); err != nil {
		return nil, err
	}
	snap := &Snapshot{LoadedAt: time.Now().UTC(), ByName: map[string]*Ext{}}
	if err := loadDimensions(ctx, pool, snap); err != nil {
		return nil, err
	}
	byPkg, err := loadUniverseRows(ctx, pool, snap)
	if err != nil {
		return nil, err
	}
	linkFamilies(snap, byPkg)
	if err := loadTargets(ctx, pool, snap); err != nil {
		return nil, err
	}
	sortBrowseOrder(snap.Exts)
	if err := loadCategories(ctx, pool, snap); err != nil {
		return nil, err
	}
	if err := loadDocPresence(ctx, pool, snap); err != nil {
		return nil, err
	}
	if err := snap.finalize(); err != nil {
		return nil, err
	}
	return snap, nil
}

func loadDimensions(ctx context.Context, pool *pgxpool.Pool, snap *Snapshot) error {
	if err := pool.QueryRow(ctx, `SELECT array_agg(pg ORDER BY pg DESC) FROM pgext.active_pg`).Scan(&snap.PGs); err != nil {
		return fmt.Errorf("query pgext.active_pg: %w", err)
	}
	if err := pool.QueryRow(ctx, `SELECT array_agg(os) FROM pgext.active_os`).Scan(&snap.OSs); err != nil {
		return fmt.Errorf("query pgext.active_os: %w", err)
	}
	sortOS(snap.OSs)
	return nil
}

func loadUniverseRows(ctx context.Context, pool *pgxpool.Pool, snap *Snapshot) (map[string][]*Ext, error) {
	rows, err := pool.Query(ctx, universeQuery)
	if err != nil {
		return nil, fmt.Errorf("query pgext.universe: %w", err)
	}
	defer rows.Close()

	byPkg := map[string][]*Ext{}
	packagedProjects := map[string]struct{}{}
	for rows.Next() {
		var e Ext
		var pgVer []string
		var rpmPG, debPG []int16
		if err := rows.Scan(
			&e.ID, &e.Name, &e.Pkg, &e.LeadExt, &e.Category,
			&e.Packaged, &e.Lifecycle, &e.Kind, &e.Kernel, &e.Vendor, &e.Contrib, &e.Lang, &e.License, &e.Tags,
			&e.Version, &e.URL, &e.RepoURL, &e.HomeURL, &e.DocURL, &e.LicenseURL, &e.ControlURL, &e.AuthorURL, &e.CargoURL, &e.PGXNURL,
			&e.HasBin, &e.HasLib, &e.NeedDDL, &e.NeedLoad, &e.Trusted, &e.Relocatable,
			&e.Libs, &e.Schemas, &pgVer, &e.Requires, &e.RequiredBy, &e.SeeAlso,
			&e.Tarball, &e.PGRXVer,
			&e.RPMVer, &e.RPMRepo, &e.RPMPkg, &rpmPG, &e.RPMDeps, &e.RPMBuild,
			&e.DEBVer, &e.DEBRepo, &e.DEBPkg, &debPG, &e.DEBDeps, &e.DEBBuild,
			&e.Stars, &e.Watchers, &e.Forks,
			&e.RepoCreatedAt, &e.LastCommit, &e.LastRelease, &e.LastActive, &e.CheckedAt,
			&e.EnDesc, &e.ZhDesc, &e.Comment, &e.Extra, &e.MTime, &e.Repo,
		); err != nil {
			return nil, fmt.Errorf("scan pgext.universe: %w", err)
		}
		e.Lead = e.Name == e.LeadExt
		e.PG, e.RPMPG, e.DEBPG = pgMajors(pgVer), ints16(rpmPG), ints16(debPG)

		snap.Exts = append(snap.Exts, &e)
		snap.ByName[e.Name] = &e
		byPkg[e.Pkg] = append(byPkg[e.Pkg], &e)
		if e.Packaged {
			snap.CountPackaged++
			packagedProjects[e.Pkg] = struct{}{}
		} else if e.sourceOnly() {
			snap.CountSourceOnly++
		}
		if e.Vendor != "" {
			snap.CountVendor++
		}
		if e.Kernel != "" {
			snap.CountKernel++
		}
		if e.Contrib {
			snap.CountContrib++
		}
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate pgext.universe: %w", err)
	}
	if len(snap.Exts) == 0 {
		return nil, fmt.Errorf("pgext.universe is empty — is the pgext catalog initialized? (try `pgext init`)")
	}
	snap.CountPackagedProject = len(packagedProjects)
	return byPkg, nil
}

// A package handle may also be used by an unrelated source distribution.
// Prefer the published lead, then the kernel bundle, then the lowest stable ID.
// Never choose a package owner from the popularity-sorted browse order.
func projectLead(snap *Snapshot, members []*Ext) *Ext {
	rank := func(e *Ext) int {
		switch {
		case e.Packaged:
			return 0
		case e.kernelBundle():
			return 1
		default:
			return 2
		}
	}
	var lead *Ext
	for _, member := range members {
		e := snap.ByName[member.LeadExt]
		if e == nil {
			e = member
		}
		if lead == nil || rank(e) < rank(lead) || rank(e) == rank(lead) && e.ID < lead.ID {
			lead = e
		}
	}
	return lead
}

func linkFamilies(snap *Snapshot, byPkg map[string][]*Ext) {
	snap.CountProjects = 0
	snap.packageLeads = make(map[string]string)
	for _, members := range byPkg {
		primary := projectLead(snap, members)
		groups := map[string][]*Ext{}
		for _, e := range members {
			// Compare the leads, not component URLs in a multi-project distribution.
			lead := snap.ByName[e.LeadExt]
			key := ""
			if lead != nil && lead != primary {
				snap.packageLeads[e.Pkg] = primary.Name
				if lead.Packaged != primary.Packaged ||
					lead.RepoURL != "" && primary.RepoURL != "" && lead.RepoURL != primary.RepoURL {
					key = firstNonEmpty(lead.RepoURL, lead.Name)
				}
			}
			groups[key] = append(groups[key], e)
		}
		snap.CountProjects += len(groups)
		for key, group := range groups {
			if key != "" {
				lead := projectLead(snap, group)
				for _, e := range group {
					e.otherProject = lead.Name
				}
			}
			linkProject(group)
		}
	}
	for _, e := range snap.Exts {
		e.PreloadLibs = preloadLibraries(e, snap.ByName)
	}
}

func linkProject(group []*Ext) {
	family := make([]FamilyMember, len(group))
	for i, m := range group {
		family[i] = FamilyMember{Name: m.Name, Schemas: m.Schemas, Requires: m.Requires}
	}
	sort.Slice(family, func(i, j int) bool { return family[i].Name < family[j].Name })
	for _, e := range group {
		e.FamilySize = len(group)
		e.Family = family
		if len(group) > 1 {
			for _, sibling := range group {
				if sibling.Name != e.Name {
					e.Siblings = append(e.Siblings, sibling.Name)
				}
			}
			sort.Strings(e.Siblings)
		}
	}
}

func sortBrowseOrder(exts []*Ext) {
	// Default browse order: stars, credible activity, then name.
	sort.SliceStable(exts, func(i, j int) bool {
		si, sj := starOf(exts[i]), starOf(exts[j])
		if si != sj {
			return si > sj
		}
		if exts[i].LastActive != exts[j].LastActive {
			return exts[i].LastActive > exts[j].LastActive
		}
		return exts[i].Name < exts[j].Name
	})
}

func loadCategories(ctx context.Context, pool *pgxpool.Pool, snap *Snapshot) error {
	catCount := map[string]int{}
	for _, e := range snap.Exts {
		catCount[e.Category]++
	}
	crows, err := pool.Query(ctx, `SELECT id, name, coalesce(zh_desc, ''), coalesce(en_desc, '') FROM pgext.category ORDER BY id`)
	if err != nil {
		return fmt.Errorf("query pgext.category: %w", err)
	}
	defer crows.Close()
	for crows.Next() {
		var c Category
		if err := crows.Scan(&c.ID, &c.Name, &c.ZhDesc, &c.EnDesc); err != nil {
			return fmt.Errorf("scan pgext.category: %w", err)
		}
		c.Count = catCount[c.Name]
		snap.Cats = append(snap.Cats, c)
	}
	if err := crows.Err(); err != nil {
		return fmt.Errorf("iterate pgext.category: %w", err)
	}
	return nil
}

func loadDocPresence(ctx context.Context, pool *pgxpool.Pool, snap *Snapshot) error {
	drows, err := pool.Query(ctx, `
		SELECT ext, en_doc IS NOT NULL AND en_doc != '', zh_doc IS NOT NULL AND zh_doc != ''
		FROM pgext.doc`)
	if err != nil {
		logrus.Warnf("pgext.doc unavailable, usage docs disabled: %v", err)
		return nil
	}
	defer drows.Close()
	for drows.Next() {
		var ext string
		var hasEn, hasZh bool
		if err := drows.Scan(&ext, &hasEn, &hasZh); err != nil {
			return fmt.Errorf("scan pgext.doc: %w", err)
		}
		if e, ok := snap.ByName[ext]; ok {
			e.HasEnDoc, e.HasZhDoc = hasEn, hasZh
			if hasEn || hasZh {
				snap.CountDocs++
			}
		}
	}
	if err := drows.Err(); err != nil {
		return fmt.Errorf("iterate pgext.doc: %w", err)
	}
	return nil
}

func (s *Snapshot) finalize() error {
	ver, err := s.contentVersion()
	if err != nil {
		return err
	}
	s.Version = ver
	body, tag, err := s.marshalBootstrap()
	if err != nil {
		return err
	}
	s.bootstrapJSON = body
	s.bootstrapTag = tag
	return nil
}

// contentVersion includes the matrix totals as well as the catalog rows:
// adding a missing/unsupported slot can change counts without changing an
// extension's available TargetIdx. LoadedAt is deliberately excluded so
// refreshing identical data keeps browser and query caches warm.
func (s *Snapshot) contentVersion() (string, error) {
	h := sha1.New()
	if err := json.NewEncoder(h).Encode(struct {
		Exts   []*Ext
		Cats   []Category
		PGs    []int
		OSs    []string
		Counts map[string]int
	}{s.Exts, s.Cats, s.PGs, s.OSs, s.counts()}); err != nil {
		return "", fmt.Errorf("hash catalog snapshot: %w", err)
	}
	return `"` + hex.EncodeToString(h.Sum(nil))[:16] + `"`, nil
}

// queryVersion also changes on a content-identical reload: documentation,
// package files and changelog bodies are queried live, outside the snapshot.
func (s *Snapshot) queryVersion() string {
	return s.Version + "|" + s.LoadedAt.Format(time.RFC3339Nano)
}

// bootstrapPayload returns the pre-serialized /api/v1/bootstrap JSON and ETag,
// falling back to on-demand encoding for synthetic snapshots in tests.
func (s *Snapshot) bootstrapPayload() ([]byte, string, error) {
	etag := bootstrapETag(s)
	if len(s.bootstrapJSON) > 0 && s.bootstrapTag == etag {
		return s.bootstrapJSON, etag, nil
	}
	return s.marshalBootstrap()
}

// preloadLibraries includes only entries explicitly classified as preload.
// need_load also covers LOAD, output plugins and authentication configuration.
// Preload dependencies precede the extension, with duplicates removed.
func preloadLibraries(e *Ext, byName map[string]*Ext) []string {
	if e == nil || !e.NeedLoad || e.Kind != "preload" {
		return nil
	}
	seen := map[string]bool{}
	libs := []string{}
	add := func(values []string, fallback string) {
		if len(values) == 0 && fallback != "" {
			values = []string{fallback}
		}
		for _, value := range values {
			for _, lib := range strings.Split(value, ",") {
				lib = strings.TrimSpace(lib)
				if lib != "" && !seen[lib] {
					seen[lib] = true
					libs = append(libs, lib)
				}
			}
		}
	}
	for _, name := range e.Requires {
		if dep := byName[name]; dep != nil && dep.NeedLoad && dep.Kind == "preload" {
			add(dep.Libs, dep.Name)
		}
	}
	add(e.Libs, e.Name)
	return libs
}

func loadTargets(ctx context.Context, pool *pgxpool.Pool, snap *Snapshot) error {
	pgIdx := make(map[int]int, len(snap.PGs))
	osIdx := make(map[string]int, len(snap.OSs))
	for i, pg := range snap.PGs {
		pgIdx[pg] = i
	}
	for i, os := range snap.OSs {
		osIdx[os] = i
	}
	if err := pool.QueryRow(ctx, `
		SELECT count(DISTINCT pkg), count(*) FROM pgext.pkg
		WHERE pg = ANY($1::integer[]) AND os = ANY($2::text[])`, snap.PGs, snap.OSs,
	).Scan(&snap.CountPackages, &snap.CountBuildSlots); err != nil {
		return fmt.Errorf("count pgext.pkg: %w", err)
	}
	rows, err := pool.Query(ctx, `SELECT ext, pg, os FROM (`+db.MemberTargetsSQL+`) m
		WHERE state = 'AVAIL' AND pg = ANY($1::integer[]) AND os = ANY($2::text[])`, snap.PGs, snap.OSs)
	if err != nil {
		return fmt.Errorf("query member targets: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var name, os string
		var pg int
		if err := rows.Scan(&name, &pg, &os); err != nil {
			return err
		}
		if e := snap.ByName[name]; e != nil {
			e.TargetIdx = append(e.TargetIdx, pgIdx[pg]*len(snap.OSs)+osIdx[os])
		}
	}
	if err := rows.Err(); err != nil {
		return err
	}
	for _, e := range snap.Exts {
		sort.Ints(e.TargetIdx)
	}
	return nil
}

// sortOS orders OS targets canonically: EL before Debian before Ubuntu,
// then by release number, with x86_64 ahead of aarch64.
func sortOS(oss []string) {
	rank := func(os string) (int, int, int) {
		family, num := 0, 0
		s := os
		switch {
		case strings.HasPrefix(os, "el"):
			family, s = 0, strings.TrimPrefix(os, "el")
		case strings.HasPrefix(os, "d"):
			family, s = 1, strings.TrimPrefix(os, "d")
		case strings.HasPrefix(os, "u"):
			family, s = 2, strings.TrimPrefix(os, "u")
		}
		numStr, arch, _ := strings.Cut(s, ".")
		num, _ = strconv.Atoi(numStr)
		archRank := 0
		if arch == "aarch64" {
			archRank = 1
		}
		return family, num, archRank
	}
	sort.SliceStable(oss, func(i, j int) bool {
		fi, ni, ai := rank(oss[i])
		fj, nj, aj := rank(oss[j])
		if fi != fj {
			return fi < fj
		}
		if ni != nj {
			return ni < nj
		}
		return ai < aj
	})
}

func sortDesc(xs []int) { sort.Sort(sort.Reverse(sort.IntSlice(xs))) }

func ints16(ss []int16) []int {
	if len(ss) == 0 {
		return nil
	}
	out := make([]int, len(ss))
	for i, n := range ss {
		out[i] = int(n)
	}
	sortDesc(out)
	return out
}

func starOf(e *Ext) int {
	if e.Stars == nil {
		return -1
	}
	return *e.Stars
}
