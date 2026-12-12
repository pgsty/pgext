package cli

import (
	"context"
	"slices"
	"strconv"
	"strings"
	"testing"

	"pgext/db"
	"pgext/server"
)

// Uses only the explicitly disposable integration database, never data.pgext.
func TestPG19PackageCatalogIntegration(t *testing.T) {
	setupDisposableIntegrationDB(t)
	ctx := context.Background()
	if _, err := ExecSQLContext(ctx, `
		-- Retired repositories need not be present in the bundled catalog.
		INSERT INTO pgext.repository (id, os, org, type)
		VALUES ('el7.x86_64.pigsty', 'el7.x86_64', 'pigsty', 'rpm');
		INSERT INTO pgext.apt (repo,package,version,architecture,filename,sha256)
		VALUES ('d13.aarch64.pgdg','postgresql-19-pgvector','0.8.7-1.pgdg13+1','arm64','pgvector19.deb',repeat('a',64)),
		       ('d13.aarch64.pgdg','postgresql-14-pgvector','0.8.7-1.pgdg13+1','arm64','pgvector14.deb',repeat('b',64));
		INSERT INTO pgext.dnf (repo,pkg_key,pkg_id,name,version,release,location_href)
		VALUES ('el9.x86_64.pigsty',1,'test-pg19','pgvector_19','0.8.7','1PGSTY.el9','pgvector19.rpm'),
		       ('el8.x86_64.pigsty',2,'el8-pg18','pgvector_18','0.8.7','1PGSTY.el8','pgvector18.rpm'),
		       ('el7.x86_64.pigsty',3,'retired-os','pgvector_15','0.8.7','1PGSTY.el7','retired.rpm');
	`); err != nil {
		t.Fatal(err)
	}
	g := NewBinGenerator(ctx)
	if _, err := g.Generate(); err != nil {
		t.Fatal(err)
	}
	if err := RecapMatrixContext(ctx); err != nil {
		t.Fatal(err)
	}
	for _, target := range []struct {
		pg   int
		os   string
		want string
	}{
		{19, "d13.aarch64", "AVAIL"},
		{19, "el9.x86_64", "AVAIL"},
		{18, "el8.x86_64", "AVAIL"},
		{19, "el8.x86_64", "N/A"},
	} {
		var state string
		if err := QueryRowContext(ctx, `SELECT state FROM pgext.pkg WHERE pkg='pgvector' AND pg=$1 AND os=$2`, target.pg, target.os).Scan(&state); err != nil {
			t.Fatal(err)
		}
		if state != target.want {
			t.Fatalf("PG%d %s: %s, want %s", target.pg, target.os, state, target.want)
		}
	}
	var count int
	for _, table := range []string{"bin", "pkg"} {
		if err := QueryRowContext(ctx, "SELECT count(*) FROM pgext."+table+" WHERE pg=14 OR os LIKE 'el7.%'").Scan(&count); err != nil || count != 0 {
			t.Fatalf("retired targets in %s: %d rows, %v", table, count, err)
		}
	}
	var majors, platforms int
	if err := QueryRowContext(ctx, "SELECT (SELECT count(*) FROM pgext.active_pg), (SELECT count(*) FROM pgext.active_os)").Scan(&majors, &platforms); err != nil || majors != 5 || platforms != 16 {
		t.Fatalf("active matrix dimensions: %d x %d, %v", majors, platforms, err)
	}
	if err := QueryRowContext(ctx, "SELECT count(*) FROM pgext.summary WHERE pg19 IS NOT NULL AND pg14 IS NOT NULL").Scan(&count); err != nil || count != 6 {
		t.Fatalf("compatibility summary: %d rows, %v", count, err)
	}
	// Historical repository rows stay present but must not be fetched/scanned.
	f := &Fetcher{}
	repos, err := f.loadRepositories(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(repos) == 0 {
		t.Fatal("no active repositories")
	}
	for _, r := range repos {
		if strings.HasPrefix(r.ID, "el7.") || strings.HasSuffix(r.ID, "pgdg14") || strings.HasSuffix(r.ID, "pgnf14") {
			t.Fatalf("retired repository scheduled: %s", r.ID)
		}
	}
	if _, err := ExecSQLContext(ctx, `INSERT INTO pgext.repo_data(id,data)
		VALUES ('el9.x86_64.pgdg15','active'), ('el8.x86_64.pigsty','active'), ('el9.x86_64.pgdg14','retired'), ('el7.x86_64.pigsty','retired')`); err != nil {
		t.Fatal(err)
	}
	parser := &Parser{ctx: ctx}
	cached, err := parser.loadRepositories()
	if err != nil || len(cached) != 2 || cached[0].ID != "el8.x86_64.pigsty" || cached[1].ID != "el9.x86_64.pgdg15" {
		t.Fatalf("parser selected retired caches: %+v, %v", cached, err)
	}
	scanner := &Scanner{}
	local, err := scanner.loadPigstyRepositories(ctx)
	if err != nil || len(local) == 0 {
		t.Fatalf("local repository selection: %v", err)
	}
	for _, r := range local {
		if strings.HasPrefix(r.ID, "el7.") {
			t.Fatalf("scanner selected retired platform: %s", r.ID)
		}
	}
}

func TestNativeBinaryVersionsIntegration(t *testing.T) {
	setupDisposableIntegrationDB(t)
	ctx := context.Background()
	if _, err := ExecContext(ctx, `INSERT INTO pgext.dnf(repo,pkg_key,pkg_id,name,epoch,version,release,location_href) VALUES
	('el9.x86_64.pigsty',1,'a','pgaudit17_15','0','1','1','audit.rpm'),
	('el9.x86_64.pigsty',2,'b','pg_crash_17','1','0.3','1','old.rpm'),
	('el9.x86_64.pigsty',3,'c','pg_crash_17','0','0.4','1','new.rpm'),
	('el9.x86_64.pigsty',4,'d','pgvector_170','0','1','1','other.rpm');
	INSERT INTO pgext.apt(repo,package,version,architecture,filename,sha256) VALUES
	('d12.x86_64.pgdg','postgresql-17-age','1.7.0~rc0-1.pgdg12+2','amd64','rc.deb','rc'),
	('d12.x86_64.pigsty','postgresql-17-age','1.7.0-1PGSTY~bookworm','amd64','ga.deb','ga');`); err != nil {
		t.Fatal(err)
	}
	if _, err := NewBinGenerator(ctx).Generate(); err != nil {
		t.Fatal(err)
	}
	if err := RecapMatrixContext(ctx); err != nil {
		t.Fatal(err)
	}
	rows, err := QueryContext(ctx, `SELECT b.pg,b.name,b.ver,b.version FROM pgext.bin b
		JOIN pgext.repository r ON r.id=b.repo
		LEFT JOIN pgext.pkg p ON (p.pg,p.os,p.name) = (b.pg,b.os,b.name)
		ORDER BY `+db.BinaryOrderSQL)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var got []string
	for rows.Next() {
		var name, ver, version string
		var major int
		if err := rows.Scan(&major, &name, &ver, &version); err != nil {
			t.Fatal(err)
		}
		got = append(got, strings.Join([]string{strconv.Itoa(major), name, ver, version}, " "))
	}
	want := []string{
		"17 postgresql-17-age 1.7.0-1PGSTY~bookworm 1.7.0",
		"17 postgresql-17-age 1.7.0~rc0-1.pgdg12+2 1.7.0",
		"17 pg_crash_17 1:0.3-1 0.3",
		"17 pg_crash_17 0.4-1 0.4",
		"15 pgaudit17_15 1-1 1",
	}
	if rows.Err() != nil || !slices.Equal(got, want) {
		t.Fatalf("unexpected binary order: %v, %v", got, rows.Err())
	}
	// The matrix must choose the same winners as the CLI and file API.
	for _, tc := range []struct{ pkg, os, version string }{
		{"age", "d12.x86_64", "1.7.0"},
		{"pg_crash", "el9.x86_64", "0.3"},
	} {
		var version string
		err := QueryRowContext(ctx, `SELECT version FROM pgext.pkg
			WHERE pg=17 AND pkg=$1 AND os=$2 AND org='pigsty' AND state='AVAIL' AND count=2`,
			tc.pkg, tc.os).Scan(&version)
		if err != nil || version != tc.version {
			t.Errorf("%s matrix version = %q, want %q (%v)", tc.pkg, version, tc.version, err)
		}
	}
}

func TestBuildTargetMigrationPreservesHistoryIntegration(t *testing.T) {
	setupDisposableIntegrationDB(t)
	ctx := context.Background()
	if _, err := ExecSQLContext(ctx, `
		UPDATE pgext.pg SET active=true WHERE pg=14;
		UPDATE pgext.pg SET active=false WHERE pg=19;
		UPDATE pgext.os SET active=false WHERE os_code='el8';
		INSERT INTO pgext.pkg (pg,os,name,pkg,ext,state,version)
		VALUES (14,'el8.x86_64','pgvector_14','pgvector','vector','AVAIL','0.8.7');
	`); err != nil {
		t.Fatal(err)
	}
	var before string
	query := `SELECT md5(jsonb_agg(to_jsonb(p) ORDER BY pg,os,name)::text) FROM pgext.pkg p`
	if err := QueryRowContext(ctx, query).Scan(&before); err != nil {
		t.Fatal(err)
	}
	migration, err := db.ReadFile("build-targets.sql")
	if err != nil {
		t.Fatal(err)
	}
	var firstTime string
	for run := 0; run < 2; run++ {
		if _, err := ExecSQLContext(ctx, string(migration)); err != nil {
			t.Fatal(err)
		}
		var after, recapTime string
		if err := QueryRowContext(ctx, query).Scan(&after); err != nil || after != before {
			t.Fatalf("historical packages changed: %s != %s, %v", after, before, err)
		}
		if err := QueryRowContext(ctx, `SELECT recap_time::text FROM pgext.status WHERE id=0`).Scan(&recapTime); err != nil {
			t.Fatal(err)
		}
		if run == 0 {
			firstTime = recapTime
		} else if recapTime != firstTime {
			t.Fatal("no-op migration invalidated caches again")
		}
	}
}

func TestMemberPackageTargetsIntegration(t *testing.T) {
	setupDisposableIntegrationDB(t)
	ctx := context.Background()
	if _, err := ExecSQLContext(ctx, `
		UPDATE pgext.universe SET deb_pg='{19}' WHERE name='gb18030_2022';
		INSERT INTO pgext.bin(pg,os,name,repo,version,ver,file,href,size)
		SELECT pg,os,name,os||'.pigsty','1','1-1',name,name,100 FROM (VALUES
			(15,'el9.x86_64','ivorysql-15'), (18,'el9.x86_64','ivorysql-18'),
			(18,'d12.x86_64','ivorysql-18'), (17,'d12.x86_64','polardb-17')
		) f(pg,os,name)`); err != nil {
		t.Fatal(err)
	}
	if err := RecapMatrixContext(ctx); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ name, slot, want string }{
		{"gb18030_2022", "15-el9.x86_64", "N/A"},
		{"gb18030_2022", "18-el9.x86_64", "AVAIL"},
		{"gb18030_2022", "18-d12.x86_64", "N/A"},
		{"plisql", "15-el9.x86_64", "AVAIL"},
		{"ivorysql", "15-el9.x86_64", "AVAIL"},
		{"pase", "17-d12.x86_64", "AVAIL"},
		{"polardb", "17-d12.x86_64", "AVAIL"},
	} {
		m, err := getPackageData(ctx, tc.name)
		if err != nil || m[tc.slot].State != tc.want {
			t.Errorf("%s %s: %s, want %s, %v", tc.name, tc.slot, m[tc.slot].State, tc.want, err)
		}
	}
	for _, tc := range []struct{ name, file string }{
		{"gb18030_2022", "ivorysql-18"}, {"pase", "polardb-17"},
	} {
		files, err := LoadBinaries(ctx, tc.name)
		if err != nil || len(files) != 1 || files[0].File != tc.file {
			t.Errorf("%s files: %v, %v", tc.name, files, err)
		}
	}
	snap, err := server.NewStore(DB).Reload(ctx)
	if err != nil {
		t.Fatal(err)
	}
	for name, count := range map[string]int{"gb18030_2022": 1, "plisql": 3, "pase": 1} {
		if got := len(snap.ByName[name].TargetIdx); got != count {
			t.Errorf("bootstrap %s has %d targets, want %d", name, got, count)
		}
	}
}
