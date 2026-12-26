package cli

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestNormalizeGitHubRepo(t *testing.T) {
	cases := []struct {
		raw   string
		owner string
		repo  string
		norm  string
		bad   bool
	}{
		{"https://github.com/pgvector/pgvector", "pgvector", "pgvector", "https://github.com/pgvector/pgvector", false},
		{"https://www.github.com/Timescale/TimescaleDB.git", "Timescale", "TimescaleDB", "https://github.com/timescale/timescaledb", false},
		{"github.com/PgSty/PGExt/tree/main", "PgSty", "PGExt", "https://github.com/pgsty/pgext", false},
		{"git@github.com:citusdata/pg_cron.git", "citusdata", "pg_cron", "https://github.com/citusdata/pg_cron", false},
		{"https://gitlab.com/foo/bar", "", "", "", true},
		{"ftp://github.com/foo/bar", "", "", "", true},
		{"https://github.com/onlyowner", "", "", "", true},
		{"", "", "", "", true},
	}
	for _, tc := range cases {
		o, r, n, err := NormalizeGitHubRepo(tc.raw)
		if tc.bad {
			if err == nil {
				t.Errorf("NormalizeGitHubRepo(%q) expected error", tc.raw)
			}
			continue
		}
		if err != nil || o != tc.owner || r != tc.repo || n != tc.norm {
			t.Errorf("NormalizeGitHubRepo(%q) = (%q, %q, %q, %v), want (%q, %q, %q, nil)",
				tc.raw, o, r, n, err, tc.owner, tc.repo, tc.norm)
		}
	}
}

func TestGitHubSyncRejectsInvalidURLBeforeSelection(t *testing.T) {
	for _, urls := range [][]string{
		{"https://example.invalid/owner/repo"},
		{"https://github.com/pgvector/pgvector", ""},
	} {
		_, err := SyncGitHub(context.Background(), nil, GitHubSyncOptions{URLs: urls, DryRun: true})
		if err == nil || !strings.Contains(err.Error(), "--url") {
			t.Fatalf("invalid URL filters %v: %v", urls, err)
		}
	}
	if _, err := SyncGitHub(context.Background(), nil, GitHubSyncOptions{BackfillOnly: true}); err == nil {
		t.Fatal("a cache-only backfill requires a freshness boundary")
	}
	if _, err := SyncGitHub(context.Background(), nil, GitHubSyncOptions{Statuses: []string{"typo"}, DryRun: true}); err == nil || !strings.Contains(err.Error(), "--status") {
		t.Fatalf("expected invalid --status error, got: %v", err)
	}
}

func TestGitHubSyncDoesNotAttributePostgresCoreRepositoryIntegration(t *testing.T) {
	setupDisposableIntegrationDB(t)
	ctx := context.Background()
	names := []string{"jsonb_plpython2u", "pg_plan_advice", "pg_stash_advice", "plpython2u", "plpythonu", "tsearch2"}
	if _, err := DB.Exec(ctx, `
		UPDATE pgext.universe
		SET stars = 23008, watchers = 590, forks = 6089,
		    repo_created_at = DATE '2010-09-21', last_commit = DATE '2026-11-30',
		    last_release = DATE '2026-11-19', last_active = DATE '2026-11-30',
		    checked_at = DATE '2026-11-30'
		WHERE name = ANY($1)`, names); err != nil {
		t.Fatal(err)
	}
	if _, err := DB.Exec(ctx, `
		UPDATE pgext.extension
		SET extra = jsonb_set(coalesce(extra, '{}'::jsonb), '{star}', '23008')
		WHERE name = ANY($1)`, names); err != nil {
		t.Fatal(err)
	}
	if _, err := DB.Exec(ctx, `
		INSERT INTO pgext.gh_repo (
			url_norm, repo_owner, repo_name, api_url, extension_ids, extension_names,
			extension_count, status, stargazers_count, subscribers_count, forks_count,
			watchers_count, api_json, activity_json, fetched_at
		) VALUES ($1, 'postgres', 'postgres', 'https://api.github.com/repos/postgres/postgres',
		          $2, $3, 6, 'fetched', 23008, 590, 6089, 590,
		          jsonb_build_object('created_at', '2010-09-21T00:00:00Z',
		              'stargazers_count', 23008, 'subscribers_count', 590,
		              'forks_count', 6089, 'watchers_count', 590), '{}', $4)`, postgresCoreRepo,
		[]int32{2988, 2989, 101192, 101420, 101721, 101722}, names,
		time.Date(2026, 11, 30, 13, 0, 0, 0, time.UTC)); err != nil {
		t.Fatal(err)
	}

	targets, err := loadGitHubTargets(ctx, DB, GitHubSyncOptions{Extensions: []string{"pg_plan_advice"}})
	if err != nil {
		t.Fatal(err)
	}
	if len(targets) != 1 || targets[0].URLNorm != postgresCoreRepo {
		t.Fatalf("PostgreSQL core repository was not retained as an audit target: %+v", targets)
	}
	if universe, extension, err := backfillGitHubUniverse(ctx, DB, []string{postgresCoreRepo}, time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC)); err != nil || universe != 0 || extension != 0 {
		t.Fatalf("PostgreSQL core repository bypassed backfill exclusion: universe=%d extension=%d err=%v", universe, extension, err)
	}

	summary, err := SyncGitHub(ctx, DB, GitHubSyncOptions{
		BackfillOnly: true,
		RefreshAfter: time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC),
	})
	if err != nil || summary.UniverseUpdated != 0 || summary.ExtensionUpdated != 0 {
		t.Fatalf("core repository repair/backfill: %+v, %v", summary, err)
	}

	var dirty int
	if err := DB.QueryRow(ctx, `SELECT count(*) FROM pgext.universe
		WHERE name = ANY($1) AND (stars IS NOT NULL OR watchers IS NOT NULL OR forks IS NOT NULL
			OR repo_created_at IS NOT NULL OR last_commit IS NOT NULL OR last_release IS NOT NULL
			OR last_active IS NOT NULL OR checked_at IS NOT NULL)`, names).Scan(&dirty); err != nil {
		t.Fatal(err)
	}
	if dirty != 0 {
		t.Fatalf("PostgreSQL core metrics remain on %d catalog rows", dirty)
	}
	if err := DB.QueryRow(ctx, `SELECT count(*) FROM pgext.extension
		WHERE name = ANY($1) AND extra ? 'star'`, names).Scan(&dirty); err != nil {
		t.Fatal(err)
	}
	if dirty != 0 {
		t.Fatalf("PostgreSQL core star attributes remain on %d packaged rows", dirty)
	}
	if err := DB.QueryRow(ctx, `SELECT count(*) FROM pgext.gh_repo WHERE url_norm = $1`, postgresCoreRepo).Scan(&dirty); err != nil {
		t.Fatal(err)
	}
	if dirty != 1 {
		t.Fatal("PostgreSQL core repository was removed from the GitHub cache")
	}
}

func TestGitHubSyncAttributesSharedRepositoryMetricsToOneRepresentativeIntegration(t *testing.T) {
	setupDisposableIntegrationDB(t)
	ctx := context.Background()
	refreshAfter := time.Date(2026, 12, 20, 12, 0, 0, 0, time.UTC)
	fetchedAt := refreshAfter.Add(time.Minute)
	names := []string{"citus", "citus_columnar"}
	if _, err := DB.Exec(ctx, `
		UPDATE pgext.universe
		SET stars = 1, watchers = 1, forks = 1,
		    repo_created_at = DATE '2020-01-01', last_commit = DATE '2026-12-18',
		    last_release = DATE '2026-12-17', last_active = DATE '2026-12-18',
		    checked_at = DATE '2026-12-19'
		WHERE name = ANY($1)`, names); err != nil {
		t.Fatal(err)
	}
	if _, err := DB.Exec(ctx, `
		UPDATE pgext.extension
		SET extra = jsonb_set(coalesce(extra, '{}'::jsonb), '{star}', '1')
		WHERE name = ANY($1)`, names); err != nil {
		t.Fatal(err)
	}
	if _, err := DB.Exec(ctx, `
		INSERT INTO pgext.gh_repo (
			url_norm, repo_owner, repo_name, api_url, status,
			stargazers_count, subscribers_count, forks_count, watchers_count,
			api_json, activity_json, fetched_at
		) VALUES (
			'https://github.com/citusdata/citus', 'citusdata', 'citus',
			'https://api.github.com/repos/citusdata/citus', 'fetched',
			42, 3, 4, 42,
			jsonb_build_object('created_at', '2020-01-01T00:00:00Z',
			                   'stargazers_count', 42, 'subscribers_count', 3,
			                   'forks_count', 4, 'watchers_count', 42),
			'{}', $1
		)`, fetchedAt); err != nil {
		t.Fatal(err)
	}

	summary, err := SyncGitHub(ctx, DB, GitHubSyncOptions{
		BackfillOnly: true,
		RefreshAfter: refreshAfter,
	})
	if err != nil || summary.UniverseUpdated != 1 || summary.ExtensionUpdated != 1 {
		t.Fatalf("shared repository representative backfill: %+v, %v", summary, err)
	}

	rows, err := DB.Query(ctx, `
		SELECT u.name, u.stars, u.watchers, u.forks, u.repo_created_at, u.checked_at,
		       e.extra ? 'star'
		FROM pgext.universe u
		LEFT JOIN pgext.extension e ON e.id = u.id
		WHERE u.name = ANY($1)
		ORDER BY u.name`, names)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var got []struct {
		name                   string
		stars, watchers, forks *int
		repoCreated, checked   *time.Time
		hasStar                bool
	}
	for rows.Next() {
		var row struct {
			name                   string
			stars, watchers, forks *int
			repoCreated, checked   *time.Time
			hasStar                bool
		}
		if err := rows.Scan(&row.name, &row.stars, &row.watchers, &row.forks,
			&row.repoCreated, &row.checked, &row.hasStar); err != nil {
			t.Fatal(err)
		}
		got = append(got, row)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Fatalf("shared repository rows = %d, want 2", len(got))
	}
	if got[0].name != "citus" || got[0].stars == nil || *got[0].stars != 42 ||
		got[0].watchers == nil || *got[0].watchers != 3 || got[0].forks == nil || *got[0].forks != 4 || !got[0].hasStar {
		t.Fatalf("repository metrics were not kept on the package lead: %+v", got[0])
	}
	if got[1].name != "citus_columnar" || got[1].stars != nil || got[1].watchers != nil || got[1].forks != nil ||
		got[1].repoCreated != nil || got[1].checked != nil || got[1].hasStar {
		t.Fatalf("repository metrics leaked to a sibling extension: %+v", got[1])
	}
	var activityCount int
	if err := DB.QueryRow(ctx, `SELECT count(*) FROM pgext.universe
		WHERE name = 'citus_columnar' AND (last_commit IS NOT NULL OR last_release IS NOT NULL OR last_active IS NOT NULL)`).Scan(&activityCount); err != nil {
		t.Fatal(err)
	}
	if activityCount != 0 {
		t.Fatal("repository activity leaked to a sibling extension")
	}
}

func TestGitHubSyncDoesNotAttributeParentRepositoryComponentsIntegration(t *testing.T) {
	setupDisposableIntegrationDB(t)
	ctx := context.Background()
	refreshAfter := time.Date(2026, 12, 20, 12, 0, 0, 0, time.UTC)
	fetchedAt := refreshAfter.Add(time.Minute)
	fixtures := []struct {
		name  string
		owner string
		repo  string
	}{
		{"neon", "neondatabase", "neon"},
		{"edb_stat_statements", "geldata", "gel"},
		{"pg_hydradb", "hydra-db", "hydradb"},
	}
	for _, fixture := range fixtures {
		if _, err := DB.Exec(ctx, `
		UPDATE pgext.universe
		SET stars = 23000, watchers = 100, forks = 500,
		    repo_created_at = DATE '2020-01-01', last_commit = DATE '2026-12-18',
		    last_release = DATE '2026-12-17', last_active = DATE '2026-12-18',
		    checked_at = DATE '2026-12-19'
			WHERE name = $1`, fixture.name); err != nil {
			t.Fatal(err)
		}
		urlNorm := "https://github.com/" + fixture.owner + "/" + fixture.repo
		if _, err := DB.Exec(ctx, `
			INSERT INTO pgext.gh_repo (
				url_norm, repo_owner, repo_name, api_url, status,
				stargazers_count, subscribers_count, forks_count, watchers_count,
				api_json, activity_json, fetched_at
			) VALUES ($1, $2, $3, $4, 'fetched', 23000, 100, 500, 23000,
			          jsonb_build_object('created_at', '2020-01-01T00:00:00Z',
			              'stargazers_count', 23000, 'subscribers_count', 100,
			              'forks_count', 500, 'watchers_count', 23000), '{}', $5
			)`, urlNorm, fixture.owner, fixture.repo,
			"https://api.github.com/repos/"+fixture.owner+"/"+fixture.repo, fetchedAt); err != nil {
			t.Fatal(err)
		}
	}

	if _, err := SyncGitHub(ctx, DB, GitHubSyncOptions{
		BackfillOnly: true,
		RefreshAfter: refreshAfter,
	}); err != nil {
		t.Fatal(err)
	}
	var dirty int
	if err := DB.QueryRow(ctx, `
		SELECT count(*) FROM pgext.universe
		WHERE name = ANY($1) AND (stars IS NOT NULL OR watchers IS NOT NULL OR forks IS NOT NULL
			OR repo_created_at IS NOT NULL OR last_commit IS NOT NULL OR last_release IS NOT NULL
			OR last_active IS NOT NULL OR checked_at IS NOT NULL)`,
		[]string{"neon", "edb_stat_statements", "pg_hydradb"}).Scan(&dirty); err != nil {
		t.Fatal(err)
	}
	if dirty != 0 {
		t.Fatalf("parent repository metrics remain on %d component rows", dirty)
	}
	if err := DB.QueryRow(ctx, `
		SELECT count(*) FROM pgext.gh_repo
		WHERE url_norm = ANY($1)`,
		[]string{
			"https://github.com/neondatabase/neon",
			"https://github.com/geldata/gel",
			"https://github.com/hydra-db/hydradb",
		}).Scan(&dirty); err != nil {
		t.Fatal(err)
	}
	if dirty != 3 {
		t.Fatalf("parent repository audit caches changed unexpectedly: %d", dirty)
	}
}

func TestGitHubSyncDoesNotAttributeLargeProjectRepositoryMetricsIntegration(t *testing.T) {
	setupDisposableIntegrationDB(t)
	ctx := context.Background()
	refreshAfter := time.Date(2026, 12, 20, 12, 0, 0, 0, time.UTC)
	fetchedAt := refreshAfter.Add(time.Minute)
	fixtures := []struct {
		url   string
		owner string
		repo  string
		names []string
	}{
		{
			url:   "https://github.com/yugabyte/yugabyte-db",
			owner: "yugabyte",
			repo:  "yugabyte-db",
			names: []string{"mage", "yb_xcluster_ddl_replication", "pg_dist_rag"},
		},
		{
			url:   "https://github.com/paradedb/paradedb",
			owner: "paradedb",
			repo:  "paradedb",
			names: []string{"pg_search", "pg_lakehouse"},
		},
		{
			url:   "https://github.com/omnigres/omnigres",
			owner: "omnigres",
			repo:  "omnigres",
			names: []string{"omni", "omni_auth"},
		},
		{
			url:   "https://github.com/orioledb/orioledb",
			owner: "orioledb",
			repo:  "orioledb",
			names: []string{"orioledb"},
		},
		{
			url:   "https://github.com/pgsty/openhalo",
			owner: "pgsty",
			repo:  "openhalo",
			names: []string{"aux_mysql"},
		},
		{
			url:   "https://github.com/cartodb/data-services",
			owner: "CartoDB",
			repo:  "data-services",
			names: []string{"cdb_geocoder"},
		},
		{
			url:   "https://github.com/xataio/pgzx",
			owner: "xataio",
			repo:  "pgzx",
			names: []string{"pgaudit_zig"},
		},
		{
			url:   "https://github.com/lanterndata/lantern",
			owner: "lanterndata",
			repo:  "lantern",
			names: []string{"lantern_extras"},
		},
		{
			url:   "https://github.com/vexdb-thu/vexdb-lite",
			owner: "VexDB-THU",
			repo:  "VexDB-Lite",
			names: []string{"vexdb_lite"},
		},
		{
			url:   "https://github.com/boringsql/regresql",
			owner: "boringsql",
			repo:  "regresql",
			names: []string{"pg_regresql"},
		},
	}
	var urls []string
	for _, fixture := range fixtures {
		urls = append(urls, fixture.url)
		if _, err := DB.Exec(ctx, `
			UPDATE pgext.universe
			SET stars = 23000, watchers = 100, forks = 500,
			    repo_created_at = DATE '2020-01-01', last_commit = DATE '2026-12-18',
			    last_release = DATE '2026-12-17', last_active = DATE '2026-12-18',
			    checked_at = DATE '2026-12-19'
			WHERE name = ANY($1)`, fixture.names); err != nil {
			t.Fatal(err)
		}
		if _, err := DB.Exec(ctx, `
			INSERT INTO pgext.gh_repo (
				url_norm, repo_owner, repo_name, api_url, status,
				stargazers_count, subscribers_count, forks_count, watchers_count,
				api_json, activity_json, fetched_at
			) VALUES ($1, $2, $3, $4, 'fetched', 23000, 100, 500, 23000,
			          jsonb_build_object('created_at', '2020-01-01T00:00:00Z',
			              'stargazers_count', 23000, 'subscribers_count', 100,
			              'forks_count', 500, 'watchers_count', 23000), '{}', $5
			)`, fixture.url, fixture.owner, fixture.repo,
			"https://api.github.com/repos/"+fixture.owner+"/"+fixture.repo, fetchedAt); err != nil {
			t.Fatal(err)
		}
	}

	if _, err := DB.Exec(ctx, `
		UPDATE pgext.extension SET extra = '{"star":23000,"rpm":true}' WHERE name = 'pg_regresql'`); err != nil {
		t.Fatal(err)
	}

	summary, err := SyncGitHub(ctx, DB, GitHubSyncOptions{
		BackfillOnly: true,
		RefreshAfter: refreshAfter,
	})
	if err != nil || summary.UniverseUpdated != 0 || summary.ExtensionUpdated != 0 {
		t.Fatalf("large project repository repair/backfill: %+v, %v", summary, err)
	}
	for _, fixture := range fixtures {
		var dirty int
		if err := DB.QueryRow(ctx, `
			SELECT count(*) FROM pgext.universe
			WHERE name = ANY($1) AND (stars IS NOT NULL OR watchers IS NOT NULL OR forks IS NOT NULL
				OR repo_created_at IS NOT NULL OR last_commit IS NOT NULL OR last_release IS NOT NULL
				OR last_active IS NOT NULL OR checked_at IS NOT NULL)`, fixture.names).Scan(&dirty); err != nil {
			t.Fatal(err)
		}
		if dirty != 0 {
			t.Fatalf("large project metrics remain for %s: %d", fixture.url, dirty)
		}
	}
	var preserved bool
	if err := DB.QueryRow(ctx, `
		SELECT extra = '{"rpm":true}'::jsonb FROM pgext.extension WHERE name = 'pg_regresql'`).Scan(&preserved); err != nil || !preserved {
		t.Fatalf("expected only the star key to be removed: preserved=%v err=%v", preserved, err)
	}
	var caches int
	if err := DB.QueryRow(ctx, `SELECT count(*) FROM pgext.gh_repo WHERE url_norm = ANY($1) AND stargazers_count = 23000`, urls).Scan(&caches); err != nil {
		t.Fatal(err)
	}
	if caches != len(urls) {
		t.Fatalf("large project audit caches = %d, want %d", caches, len(urls))
	}
}

func TestRepositoryMetricOwnerControlPathsIntegration(t *testing.T) {
	setupDisposableIntegrationDB(t)
	ctx := context.Background()
	// A root repository URL alone cannot distinguish these examples from
	// standalone extensions that happen to use a nested source directory.
	examples := []string{"pgaudit_zig", "traceheap", "tagext", "db_assist"}
	primary := []string{"citus", "vectorscale", "vector"}
	var correctExamples, correctPrimary int
	err := DB.QueryRow(ctx, repositoryMetricOwnerCTE+`
		SELECT count(*) FILTER (WHERE u.name = ANY($2) AND o.id IS NULL),
		       count(*) FILTER (WHERE u.name = ANY($3) AND o.id IS NOT NULL)
		FROM pgext.universe u LEFT JOIN metric_owner o USING (id)`,
		repositoryMetricExcludedRepos, examples, primary).Scan(&correctExamples, &correctPrimary)
	if err != nil {
		t.Fatal(err)
	}
	if correctExamples != len(examples) || correctPrimary != len(primary) {
		t.Fatalf("excluded %d/%d examples, retained %d/%d primary extensions",
			correctExamples, len(examples), correctPrimary, len(primary))
	}
}

func TestRepositoryMetricRepairKeepsStandaloneKernelExtensionMetricsIntegration(t *testing.T) {
	setupDisposableIntegrationDB(t)
	ctx := context.Background()
	names := []string{"pg_tde", "spock"}
	if _, err := DB.Exec(ctx, `
		UPDATE pgext.universe
		SET stars = 77, watchers = 7, forks = 3,
		    repo_created_at = DATE '2020-01-01', last_commit = DATE '2026-12-18',
		    last_release = DATE '2026-12-17', last_active = DATE '2026-12-18',
		    checked_at = DATE '2026-12-19'
		WHERE name = ANY($1)`, names); err != nil {
		t.Fatal(err)
	}
	if _, err := DB.Exec(ctx, `
		UPDATE pgext.extension
		SET extra = jsonb_set(coalesce(extra, '{}'::jsonb), '{star}', '77')
		WHERE name = ANY($1)`, names); err != nil {
		t.Fatal(err)
	}

	if _, _, err := repairRepositoryMetricAttribution(ctx, DB); err != nil {
		t.Fatal(err)
	}
	var missing int
	if err := DB.QueryRow(ctx, `
		SELECT count(*) FROM pgext.universe
		WHERE name = ANY($1) AND (stars IS NULL OR watchers IS NULL OR forks IS NULL
			OR repo_created_at IS NULL OR last_commit IS NULL OR last_release IS NULL
			OR last_active IS NULL OR checked_at IS NULL)`, names).Scan(&missing); err != nil {
		t.Fatal(err)
	}
	if missing != 0 {
		t.Fatalf("standalone kernel extension metrics were cleared on %d rows", missing)
	}
	if err := DB.QueryRow(ctx, `
		SELECT count(*) FROM pgext.extension
		WHERE name = ANY($1) AND (extra->>'star')::int = 77`, names).Scan(&missing); err != nil {
		t.Fatal(err)
	}
	if missing != len(names) {
		t.Fatalf("standalone kernel extension stars retained on %d rows, want %d", missing, len(names))
	}
}

func TestRepositoryMetricRepairHandlesNonGitHubSharedRepositoriesIntegration(t *testing.T) {
	setupDisposableIntegrationDB(t)
	ctx := context.Background()
	postgisNames := []string{"postgis", "postgis_topology", "postgis_raster", "postgis_sfcgal"}
	tutorialNames := []string{"pg_luhn", "pg_parapet", "pg_siren", "pg_smaz", "pg_zxcvbn", "world"}
	allNames := append(append([]string{}, postgisNames...), tutorialNames...)
	if _, err := DB.Exec(ctx, `
		UPDATE pgext.universe
		SET stars = 99, watchers = 9, forks = 3,
		    repo_created_at = DATE '2020-01-01', last_commit = DATE '2026-12-18',
		    last_release = DATE '2026-12-17', last_active = DATE '2026-12-18',
		    checked_at = DATE '2026-12-19'
		WHERE name = ANY($1)`, allNames); err != nil {
		t.Fatal(err)
	}
	if _, err := DB.Exec(ctx, `
		UPDATE pgext.extension
		SET extra = jsonb_set(coalesce(extra, '{}'::jsonb), '{star}', '99')
		WHERE name = ANY($1)`, allNames); err != nil {
		t.Fatal(err)
	}

	if _, _, err := repairRepositoryMetricAttribution(ctx, DB); err != nil {
		t.Fatal(err)
	}
	var dirty int
	if err := DB.QueryRow(ctx, `
		SELECT count(*) FROM pgext.universe
		WHERE name = ANY($1) AND (stars IS NOT NULL OR watchers IS NOT NULL OR forks IS NOT NULL
			OR repo_created_at IS NOT NULL OR last_commit IS NOT NULL OR last_release IS NOT NULL
			OR last_active IS NOT NULL OR checked_at IS NOT NULL)`, tutorialNames).Scan(&dirty); err != nil {
		t.Fatal(err)
	}
	if dirty != 0 {
		t.Fatalf("GitLab tutorial metrics remain on %d component rows", dirty)
	}
	if err := DB.QueryRow(ctx, `
		SELECT count(*) FROM pgext.universe
		WHERE name = ANY($1) AND (stars IS NULL OR watchers IS NULL OR forks IS NULL
			OR last_active IS NULL)`, []string{"postgis"}).Scan(&dirty); err != nil {
		t.Fatal(err)
	}
	if dirty != 0 {
		t.Fatal("the PostGIS repository representative lost its metrics")
	}
	if err := DB.QueryRow(ctx, `
		SELECT count(*) FROM pgext.universe
		WHERE name = ANY($1) AND (stars IS NOT NULL OR watchers IS NOT NULL OR forks IS NOT NULL
			OR last_active IS NOT NULL)`, postgisNames[1:]).Scan(&dirty); err != nil {
		t.Fatal(err)
	}
	if dirty != 0 {
		t.Fatalf("PostGIS repository metrics remain on %d component rows", dirty)
	}
	var star int
	if err := DB.QueryRow(ctx, `SELECT (extra->>'star')::int FROM pgext.extension WHERE name = 'postgis'`).Scan(&star); err != nil {
		t.Fatal(err)
	}
	if star != 99 {
		t.Fatalf("PostGIS representative extension star = %d, want 99", star)
	}
}

func TestGitHubClientFailsOnGraphQLNon200(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/repos/pgvector/pgvector":
			_, _ = w.Write([]byte(`{"full_name":"pgvector/pgvector","created_at":"2021-04-01T00:00:00Z","stargazers_count":10,"forks_count":1,"watchers_count":10,"subscribers_count":2,"default_branch":"master","archived":false}`))
		case "/repos/pgvector/pgvector/commits":
			_, _ = w.Write([]byte(`[{"sha":"abc","html_url":"https://github.com/pgvector/pgvector/commit/abc","commit":{"committer":{"date":"2026-08-01T12:00:00Z"}}}]`))
		case "/graphql":
			http.Error(w, `{"message":"Bad credentials"}`, http.StatusUnauthorized)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	client, err := newGitHubClientWithBases(srv.URL, srv.URL+"/graphql", "bad-token", "", 200)
	if err != nil {
		t.Fatal(err)
	}
	act := client.FetchRepoActivity(context.Background(), "pgvector", "pgvector", "https://github.com/pgvector/pgvector")
	if act.Status != "error" || !strings.Contains(act.Error, "graphql HTTP 401") {
		t.Fatalf("expected graphql HTTP 401 error, got status=%q err=%q", act.Status, act.Error)
	}
}

func TestGitHubClientRejectsIncompleteMetrics(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/repos/pgvector/pgvector" {
			t.Errorf("unexpected activity request %s", r.URL.Path)
		}
		_, _ = w.Write([]byte(`{"created_at":"2021-04-01T00:00:00Z","stargazers_count":42,"forks_count":0,"watchers_count":42}`))
	}))
	defer srv.Close()
	client, err := newGitHubClientWithBases(srv.URL, srv.URL+"/graphql", "", "", 200)
	if err != nil {
		t.Fatal(err)
	}
	act := client.FetchRepoActivity(context.Background(), "pgvector", "pgvector", "https://github.com/pgvector/pgvector")
	if act.Status != "error" || !strings.Contains(act.Error, "incomplete") || act.Subscribers != nil {
		t.Fatalf("accepted incomplete GitHub metrics: %+v", act)
	}
}

func TestGitHubBackfillScopeAndFreshnessIntegration(t *testing.T) {
	setupDisposableIntegrationDB(t)
	ctx := context.Background()
	refreshAfter := time.Date(2026, 1, 20, 12, 0, 0, 0, time.UTC)
	fresh := refreshAfter.Add(time.Minute)
	for _, fixture := range []struct {
		name      string
		fetchedAt time.Time
		checkedAt time.Time
		complete  bool
	}{
		{"vector", fresh, refreshAfter.AddDate(0, 0, -1), true},
		{"pg_cron", fresh, refreshAfter.AddDate(0, 0, -1), true},
		{"pg_hint_plan", refreshAfter.Add(-time.Minute), refreshAfter.AddDate(0, 0, -1), true},
		{"rum", fresh, refreshAfter.AddDate(0, 0, 1), true},
		{"pgaudit", fresh, refreshAfter.AddDate(0, 0, -1), false},
	} {
		url := "https://github.com/pgext-review/" + fixture.name
		if _, err := DB.Exec(ctx, `UPDATE pgext.universe SET repo_url = $2, stars = 11, watchers = 5, checked_at = $3 WHERE name = $1`,
			fixture.name, url, fixture.checkedAt); err != nil {
			t.Fatal(err)
		}
		if _, err := DB.Exec(ctx, `UPDATE pgext.extension SET extra = jsonb_set(coalesce(extra, '{}'::jsonb), '{star}', '11') WHERE name = $1`,
			fixture.name); err != nil {
			t.Fatal(err)
		}
		var subscribers *int
		if fixture.complete {
			count := 3
			subscribers = &count
		}
		if _, err := DB.Exec(ctx, `
			INSERT INTO pgext.gh_repo (
				url_norm, repo_owner, repo_name, api_url, status, api_json, activity_json, fetched_at,
				stargazers_count, forks_count, subscribers_count, watchers_count
			) VALUES (
				$1, 'pgext-review', $2, '', 'fetched',
				jsonb_build_object('created_at', '2021-04-01T00:00:00Z', 'stargazers_count', 42, 'forks_count', 0, 'subscribers_count', 3, 'watchers_count', 42),
				'{}', $3, 42, 0, $4, 42
			)`, url, fixture.name, fixture.fetchedAt, subscribers); err != nil {
			t.Fatal(err)
		}
	}
	summary, err := SyncGitHub(ctx, DB, GitHubSyncOptions{Extensions: []string{"no-such-fixture"}, Backfill: true})
	if err != nil || summary.Targets != 0 || summary.UniverseUpdated != 0 || summary.ExtensionUpdated != 0 {
		t.Fatalf("empty fetch scope: %+v, %v", summary, err)
	}

	scoped := []string{
		"https://github.com/pgext-review/vector",
		"https://github.com/pgext-review/pg_hint_plan",
		"https://github.com/pgext-review/rum",
		"https://github.com/pgext-review/pgaudit",
	}
	// A PGXN release can postdate the last activity visible on GitHub.
	if _, err := DB.Exec(ctx, `UPDATE pgext.universe
		SET last_active = DATE '2026-01-15', last_commit = DATE '2026-01-16',
		    last_release = DATE '2026-01-19' WHERE name = 'vector'`); err != nil {
		t.Fatal(err)
	}
	universe, extensions, err := backfillGitHubUniverse(ctx, DB, scoped, refreshAfter)
	if err != nil || universe != 1 || extensions != 1 {
		t.Fatalf("scoped backfill updated %d Universe and %d Extension rows: %v", universe, extensions, err)
	}
	var activeDate string
	if err := DB.QueryRow(ctx, `SELECT last_active::text FROM pgext.universe WHERE name = 'vector'`).Scan(&activeDate); err != nil {
		t.Fatal(err)
	}
	if activeDate != "2026-01-19" {
		t.Fatalf("last_active = %s, want preserved release date 2026-01-19", activeDate)
	}
	for _, name := range []string{"vector", "pg_cron", "pg_hint_plan", "rum", "pgaudit"} {
		var stars, watchers, packagedStars int
		if err := DB.QueryRow(ctx, `SELECT u.stars, u.watchers, (e.extra->>'star')::int
			FROM pgext.universe u JOIN pgext.extension e USING (name) WHERE name = $1`, name).Scan(&stars, &watchers, &packagedStars); err != nil {
			t.Fatal(err)
		}
		wantStars, wantWatchers := 11, 5
		if name == "vector" {
			wantStars, wantWatchers = 42, 3
		}
		if stars != wantStars || packagedStars != wantStars || watchers != wantWatchers {
			t.Fatalf("%s stats = (%d, %d, %d), want (%d, %d, %d)", name, stars, watchers, packagedStars, wantStars, wantWatchers, wantStars)
		}
	}

	summary, err = SyncGitHub(ctx, DB, GitHubSyncOptions{BackfillOnly: true, RefreshAfter: refreshAfter})
	if err != nil || summary.UniverseUpdated != 1 || summary.ExtensionUpdated != 1 {
		t.Fatalf("explicit cache-only backfill: %+v, %v", summary, err)
	}
}

func TestGitHubClientFetchActivity(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("X-RateLimit-Remaining", "4800")
		w.Header().Set("X-RateLimit-Reset", "1900000000")
		switch r.URL.Path {
		case "/repos/pgvector/pgvector":
			w.Header().Set("ETag", `"abc"`)
			_, _ = w.Write([]byte(`{
				"full_name": "pgvector/pgvector",
				"stargazers_count": 20000,
				"forks_count": 1000,
				"watchers_count": 20000,
				"subscribers_count": 120,
				"default_branch": "master",
				"archived": false,
				"created_at": "2021-04-01T00:00:00Z",
				"pushed_at": "2026-08-01T12:00:00Z",
				"updated_at": "2026-08-02T00:00:00Z"
			}`))
		case "/repos/pgvector/pgvector/commits":
			_, _ = w.Write([]byte(`[{
				"sha": "deadbeef",
				"html_url": "https://github.com/pgvector/pgvector/commit/deadbeef",
				"commit": {"committer": {"date": "2026-08-01T12:00:00Z"}}
			}]`))
		case "/graphql":
			_, _ = w.Write([]byte(`{
				"data": {
					"repository": {
						"releases": {"nodes": [{"tagName": "v0.8.0", "publishedAt": "2026-07-15T10:00:00Z", "createdAt": "2026-07-15T09:00:00Z"}]},
						"refs": {"nodes": [{"name": "v0.8.1", "target": {"__typename": "Tag", "oid": "111", "tagger": {"date": "2026-08-05T00:00:00Z"}, "target": {"__typename": "Commit", "oid": "222", "committedDate": "2026-08-04T00:00:00Z"}}}]}
					},
					"rateLimit": {"remaining": 4900, "resetAt": "2026-08-06T00:00:00Z"}
				}
			}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	client, err := newGitHubClientWithBases(srv.URL, srv.URL+"/graphql", "test-token", "", 200)
	if err != nil {
		t.Fatal(err)
	}
	act := client.FetchRepoActivity(context.Background(), "pgvector", "pgvector", "https://github.com/pgvector/pgvector")
	if act.Status != "fetched" {
		t.Fatalf("status = %q, err = %q", act.Status, act.Error)
	}
	if act.Stars == nil || *act.Stars != 20000 || act.Subscribers == nil || *act.Subscribers != 120 {
		t.Fatalf("unexpected counts: stars=%v subscribers=%v", act.Stars, act.Subscribers)
	}
	if act.LastCommitSHA != "deadbeef" || act.LatestReleaseTag != "v0.8.0" || act.LatestTagName != "v0.8.1" {
		t.Fatalf("unexpected activity metadata: %+v", act)
	}
	if act.LastReleaseOrTagSource != "tag" || act.LastUpdateSource != "tag" {
		t.Fatalf("sources = (%q, %q), want (tag, tag)", act.LastReleaseOrTagSource, act.LastUpdateSource)
	}
	if client.CoreRemaining != 4800 || client.GraphQLRemaining != 4900 || client.ReserveReached() {
		t.Fatalf("unexpected rate limit state: core=%d gql=%d", client.CoreRemaining, client.GraphQLRemaining)
	}

	// Verify 404 maps to blocked
	blocked := client.FetchRepoActivity(context.Background(), "pgvector", "missing", "https://github.com/pgvector/missing")
	if blocked.Status != "blocked" || blocked.HTTPStatus != 404 {
		t.Fatalf("404 mapped to status=%q http=%d, want blocked/404", blocked.Status, blocked.HTTPStatus)
	}
}

func TestGitHubClientRefusesCrossOriginRedirect(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "https://evil.example.com/steal", http.StatusMovedPermanently)
	}))
	defer srv.Close()

	client, err := newGitHubClientWithBases(srv.URL, srv.URL+"/graphql", "secret-token", "", 200)
	if err != nil {
		t.Fatal(err)
	}
	act := client.FetchRepoActivity(context.Background(), "a", "b", "https://github.com/a/b")
	if act.Status != "error" || !strings.Contains(act.Error, "refusing cross-origin") {
		t.Fatalf("expected cross-origin refusal, got status=%q err=%q", act.Status, act.Error)
	}

	// Ensure ReserveReached triggers when remaining <= reserve.
	client.CoreRemaining = 150
	if !client.ReserveReached() {
		t.Fatal("expected ReserveReached() == true when CoreRemaining <= Reserve")
	}
	var raw map[string]any
	_ = json.Unmarshal([]byte(`{}`), &raw)
}
