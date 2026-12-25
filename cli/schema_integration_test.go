package cli

import (
	"bytes"
	"context"
	"encoding/csv"
	"os"
	"os/exec"
	"strings"
	"testing"

	"pgext/db"
)

// TestInitSchemaAtomicIntegration requires an explicitly disposable database.
// Example:
//
//	PGEXT_TEST_ALLOW_DESTRUCTIVE=yes PGEXT_TEST_PGURL='postgresql://postgres@/pgext_test?host=/tmp' go test ./cli -run TestInitSchemaAtomicIntegration -v
func TestInitSchemaAtomicIntegration(t *testing.T) {
	pgurl := os.Getenv("PGEXT_TEST_PGURL")
	if pgurl == "" {
		t.Skip("set PGEXT_TEST_PGURL to an explicitly disposable database")
	}
	openDisposableIntegrationDB(t, pgurl)

	if err := InitSchema(true); err != nil {
		t.Fatalf("fresh InitSchema: %v", err)
	}
	extensionRows := embeddedCSVRowCount(t, "extension")
	universeRows := embeddedCSVRowCount(t, "universe")
	assertCatalogCounts(t, extensionRows, universeRows, 0)

	ctx := context.Background()
	if _, err := ExecContext(ctx, `UPDATE pgext.status SET extra = '{"atomic_test": true}' WHERE id = 0`); err != nil {
		t.Fatalf("set rollback sentinel: %v", err)
	}

	schemaSQL, err := db.GetSchema()
	if err != nil {
		t.Fatal(err)
	}
	files, err := db.GetCSVFiles()
	if err != nil {
		t.Fatal(err)
	}
	for i := range files {
		if files[i].Name == "universe" {
			files[i].Content = []byte("id,name\ninvalid,invalid\n")
		}
	}
	if _, err := initializeSchema(ctx, true, schemaSQL, files); err == nil {
		t.Fatal("expected invalid universe CSV to fail initialization")
	}

	var sentinel bool
	if err := QueryRowContext(ctx, "SELECT (extra->>'atomic_test')::boolean FROM pgext.status WHERE id = 0").Scan(&sentinel); err != nil {
		t.Fatalf("read rollback sentinel: %v", err)
	}
	if !sentinel {
		t.Fatal("failed force initialization did not restore the previous schema")
	}
	assertCatalogCounts(t, extensionRows, universeRows, 0)

	if err := LoadTable("universe", "", RegionChina); err != nil {
		t.Fatalf("LoadTable(universe) from embedded CSV: %v", err)
	}
	assertCatalogCounts(t, extensionRows, universeRows, 0)
}

// TestEnsureUniverseMigrationIntegration requires an explicitly disposable database.
// It verifies the non-destructive upgrade path for schemas created before the
// universe catalog was embedded.
func TestEnsureUniverseMigrationIntegration(t *testing.T) {
	pgurl := os.Getenv("PGEXT_TEST_PGURL")
	if pgurl == "" {
		t.Skip("set PGEXT_TEST_PGURL to an explicitly disposable database")
	}
	openDisposableIntegrationDB(t, pgurl)

	if err := InitSchema(true); err != nil {
		t.Fatalf("fresh InitSchema: %v", err)
	}
	extensionRows := embeddedCSVRowCount(t, "extension")
	universeRows := embeddedCSVRowCount(t, "universe")
	ctx := context.Background()

	if _, err := ExecContext(ctx, "DROP TABLE pgext.universe CASCADE; DROP FUNCTION pgext.package_version_key(text,text) CASCADE"); err != nil {
		t.Fatalf("drop universe to simulate old schema: %v", err)
	}
	universeDDL, err := db.GetUniverseSchema()
	if err != nil {
		t.Fatal(err)
	}
	invalidCSV := db.CSVFile{Name: "universe", Content: []byte("id,name\ninvalid,invalid\n")}
	if _, _, err := ensureCatalogSchema(ctx, universeDDL, invalidCSV); err == nil {
		t.Fatal("expected invalid universe CSV to fail migration")
	}

	var exists bool
	if err := QueryRowContext(ctx, "SELECT to_regclass('pgext.universe') IS NOT NULL").Scan(&exists); err != nil {
		t.Fatalf("check failed migration: %v", err)
	}
	if exists {
		t.Fatal("failed universe migration left a partial table behind")
	}

	if err := InitSchema(false); err != nil {
		t.Fatalf("upgrade existing schema: %v", err)
	}
	assertCatalogCounts(t, extensionRows, universeRows, 0)

	var upgraded bool
	if err := QueryRowContext(ctx, `SELECT pgext.package_version_key('1.0+2-1','deb') < pgext.package_version_key('1.0.1-1','deb')
		AND to_regclass('pgext.pkg_pgdg') IS NOT NULL AND to_regclass('pgext.pkg_pigsty') IS NOT NULL`).Scan(&upgraded); err != nil || !upgraded {
		t.Fatalf("native package ordering migration failed: %v", err)
	}
	if _, err := ExecContext(ctx, "DROP VIEW pgext.pkg_pgdg"); err != nil {
		t.Fatal(err)
	}
	if err := InitSchema(false); err != nil {
		t.Fatal(err)
	}
	if err := QueryRowContext(ctx, "SELECT to_regclass('pgext.pkg_pgdg') IS NOT NULL").Scan(&upgraded); err != nil || !upgraded {
		t.Fatalf("missing repository view was not restored: %v", err)
	}
	const sentinel = "universe migration no-op sentinel"
	if _, err := ExecContext(ctx, `
UPDATE pgext.universe SET comment = $1
WHERE id = (SELECT min(id) FROM pgext.universe)`, sentinel); err != nil {
		t.Fatalf("set universe sentinel: %v", err)
	}
	if err := InitSchema(false); err != nil {
		t.Fatalf("repeat existing schema initialization: %v", err)
	}
	var sentinelCount int
	if err := QueryRowContext(ctx, "SELECT count(*) FROM pgext.universe WHERE comment = $1", sentinel).Scan(&sentinelCount); err != nil {
		t.Fatalf("read universe sentinel: %v", err)
	}
	if sentinelCount != 1 {
		t.Fatalf("existing universe was reloaded: sentinel count = %d, want 1", sentinelCount)
	}
}

func TestUpgradeLegacyPackageIdentitiesIntegration(t *testing.T) {
	setupDisposableIntegrationDB(t)
	ctx := context.Background()
	// Restore the earlier FK and two published collisions, plus a local one.
	if _, err := DB.Exec(ctx, `
		DROP TRIGGER universe_package_identity_ct ON pgext.universe;
		DROP INDEX pgext.universe_pkg_lead_uidx;
		ALTER TABLE pgext.universe DROP CONSTRAINT universe_pkg_lead_fk,
			ADD CONSTRAINT universe_lead_ext_fkey FOREIGN KEY (lead_ext)
			REFERENCES pgext.universe(name) DEFERRABLE INITIALLY DEFERRED;
		UPDATE pgext.universe SET pkg = 'pgvector', comment = 'local' WHERE name = 'pgvector';
		UPDATE pgext.universe SET lead_ext = name WHERE name IN ('polar_audit', 'postgis_topology');
		INSERT INTO pgext.doc (id, ext, pkg, en_doc, zh_doc)
			SELECT id, name, pkg, 'EN', 'ZH' FROM pgext.universe WHERE name = 'pgvector'`); err != nil {
		t.Fatal(err)
	}
	assertIdentity := func(pkg, polarLead string) {
		t.Helper()
		var ok bool
		if err := DB.QueryRow(ctx, `
			SELECT u.id = 101699 AND u.pkg = $1 AND u.comment = 'local'
				AND d.pkg = u.pkg AND d.en_doc = 'EN' AND d.zh_doc = 'ZH'
				AND (SELECT lead_ext FROM pgext.universe WHERE name = 'polar_audit') = $2
			FROM pgext.universe u JOIN pgext.doc d USING (id)
			WHERE u.name = 'pgvector' AND d.ext = u.name`, pkg, polarLead).Scan(&ok); err != nil || !ok {
			t.Fatalf("expected package %q and lead %q: %v, %v", pkg, polarLead, ok, err)
		}
	}
	if err := InitSchema(false); err == nil || !strings.Contains(err.Error(), "universe_pkg_lead_uidx") {
		t.Fatalf("expected unknown package conflict to block upgrade, got %v", err)
	}
	assertIdentity("pgvector", "polar_audit")
	if _, err := DB.Exec(ctx, `
		UPDATE pgext.universe SET lead_ext = 'postgis' WHERE name = 'postgis_topology';
		UPDATE pgext.doc SET pkg = 'custom' WHERE ext = 'pgvector'`); err != nil {
		t.Fatal(err)
	}
	if err := InitSchema(false); err == nil || !strings.Contains(err.Error(), "Unexpected document identity") {
		t.Fatalf("expected document conflict to block upgrade, got %v", err)
	}
	if _, err := DB.Exec(ctx, "UPDATE pgext.doc SET pkg = 'pgvector' WHERE ext = 'pgvector' AND pkg = 'custom'"); err != nil {
		t.Fatal(err)
	}
	assertIdentity("pgvector", "polar_audit")
	for range 2 {
		if err := InitSchema(false); err != nil {
			t.Fatal(err)
		}
		assertIdentity("rxpgvector", "polar_vfs")
	}
}

func TestPackageIdentityConstraintsIntegration(t *testing.T) {
	setupDisposableIntegrationDB(t)
	ctx := context.Background()

	reject := func(t *testing.T, statement string) {
		t.Helper()
		tx, err := Begin(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := tx.Exec(ctx, statement); err != nil {
			_ = tx.Rollback(ctx)
			t.Fatal(err)
		}
		if err := tx.Commit(ctx); err == nil {
			t.Fatal("invalid package identity committed")
		}
	}

	// Both updates keep the composite lead foreign key valid while removing
	// every self-lead. The deferred identity trigger must reject the commit.
	reject(t, `UPDATE pgext.universe
		SET lead_ext = CASE WHEN name = 'postgis' THEN 'postgis_topology' ELSE 'postgis' END
		WHERE pkg = 'postgis'`)
	reject(t, `UPDATE pgext.extension
		SET lead_ext = CASE WHEN name = 'postgis' THEN 'postgis_topology' ELSE 'postgis' END,
		    lead = (name = CASE WHEN name = 'postgis' THEN 'postgis_topology' ELSE 'postgis' END)
		WHERE pkg = 'postgis'`)

	var universeLead, extensionLead string
	if err := QueryRowContext(ctx, "SELECT lead_ext FROM pgext.universe WHERE pkg = 'postgis' AND name = 'postgis'").Scan(&universeLead); err != nil {
		t.Fatal(err)
	}
	if err := QueryRowContext(ctx, "SELECT lead_ext FROM pgext.extension WHERE pkg = 'postgis' AND name = 'postgis'").Scan(&extensionLead); err != nil {
		t.Fatal(err)
	}
	if universeLead != "postgis" || extensionLead != "postgis" {
		t.Fatalf("rejected writes changed the catalog: universe=%q extension=%q", universeLead, extensionLead)
	}
}

func embeddedCSVRowCount(t *testing.T, table string) int {
	t.Helper()
	file, err := db.GetCSVFile(table)
	if err != nil {
		t.Fatal(err)
	}
	records, err := csv.NewReader(bytes.NewReader(file.Content)).ReadAll()
	if err != nil {
		t.Fatalf("read embedded %s.csv: %v", table, err)
	}
	return len(records) - 1
}

func assertCatalogCounts(t *testing.T, wantExtension, wantUniverse, wantMissing int) {
	t.Helper()
	var extension, universe, missing, idMismatch int
	err := QueryRowContext(context.Background(), `
SELECT
    (SELECT count(*) FROM pgext.extension),
    (SELECT count(*) FROM pgext.universe),
    (SELECT count(*) FROM pgext.extension e LEFT JOIN pgext.universe u USING (name) WHERE u.name IS NULL),
    (SELECT count(*) FROM pgext.extension e JOIN pgext.universe u USING (name) WHERE e.id <> u.id)`).
		Scan(&extension, &universe, &missing, &idMismatch)
	if err != nil {
		t.Fatalf("query catalog counts: %v", err)
	}
	if extension != wantExtension || universe != wantUniverse || missing != wantMissing || idMismatch != 0 {
		t.Fatalf("catalog counts = (%d, %d, %d, id_mismatch=%d), want (%d, %d, %d, id_mismatch=0)",
			extension, universe, missing, idMismatch, wantExtension, wantUniverse, wantMissing)
	}
}

func TestUniverseSequenceIntegration(t *testing.T) {
	setupDisposableIntegrationDB(t)
	ctx := context.Background()
	var maxID int64
	if err := QueryRowContext(ctx, "SELECT max(id) FROM pgext.universe").Scan(&maxID); err != nil {
		t.Fatal(err)
	}
	next := func(want int64) {
		t.Helper()
		var value int64
		if err := QueryRowContext(ctx, "SELECT nextval(pg_get_serial_sequence('pgext.universe','id'))").Scan(&value); err != nil || value != want {
			t.Fatalf("next ID %d, want %d: %v", value, want, err)
		}
	}
	reset := func(id int64, called bool) {
		t.Helper()
		if _, err := ExecContext(ctx, "SELECT setval(pg_get_serial_sequence('pgext.universe','id'), $1, $2)", id, called); err != nil {
			t.Fatal(err)
		}
	}
	next(maxID + 1)
	reset(maxID+100, false)
	if err := LoadTable("universe", "", RegionDefault); err != nil {
		t.Fatal(err)
	}
	next(maxID + 100)
	if err := InitSchema(false); err != nil {
		t.Fatal(err)
	}
	next(maxID + 101)
	reset(maxID, false)
	tx, err := Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback(ctx)
	if _, err := tx.Exec(ctx, db.UniverseSequenceSQL); err != nil {
		t.Fatal(err)
	}
	if err := tx.Rollback(ctx); err != nil {
		t.Fatal(err)
	}
	next(maxID)
	reset(maxID, false)
	if err := InitSchema(false); err != nil {
		t.Fatal(err)
	}
	next(maxID + 1)

	// A second backend holds unused values that now overlap the imported IDs.
	if _, err := ExecSQLContext(ctx, `ALTER SEQUENCE pgext.universe_id_seq RENAME TO imported_ids;
		ALTER SEQUENCE pgext.imported_ids CACHE 8`); err != nil {
		t.Fatal(err)
	}
	reset(maxID-2, false)
	holder, err := DB.Acquire(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer holder.Release()
	heldNext := func(want int64) {
		t.Helper()
		var n int64
		if err := holder.QueryRow(ctx, "SELECT nextval('pgext.imported_ids')").Scan(&n); err != nil || n != want {
			t.Fatalf("cached nextval %d, want %d: %v", n, want, err)
		}
	}
	heldNext(maxID - 2) // reserves through maxID+5
	if err := InitSchema(false); err != nil {
		t.Fatal(err)
	}
	heldNext(maxID + 6)
}

func TestUniverseIDPromotionIntegration(t *testing.T) {
	setupDisposableIntegrationDB(t)
	ctx := context.Background()
	runSQL := func(sql string) {
		t.Helper()
		if _, err := ExecSQLContext(ctx, sql); err != nil {
			t.Fatal(err)
		}
	}
	migrate := func(wantError string) {
		t.Helper()
		cmd := exec.CommandContext(ctx, "psql", "-X", "-v", "ON_ERROR_STOP=1", "-d", os.Getenv("PGEXT_TEST_PGURL"), "-f", "../db/promote-universe-ids.sql")
		out, err := cmd.CombinedOutput()
		if (err == nil) != (wantError == "") || !strings.Contains(string(out), wantError) {
			t.Fatalf("migration error %v, wanted %q: %s", err, wantError, out)
		}
	}
	runSQL(`UPDATE pgext.universe SET id=100301 WHERE name='iban';
		INSERT INTO pgext.doc(id,ext,pkg,en_doc,zh_doc) VALUES (100301,'iban','iban','English','中文');
		INSERT INTO pgext.gh_repo(url_norm,repo_owner,repo_name,api_url,extension_ids,extension_names,extension_count)
		VALUES ('test/cache','test','cache','test',ARRAY[6100,100301],ARRAY['iban','pg_plan_guard'],2);
		UPDATE pgext.universe SET id=3685 WHERE name='postgis'`)
	migrate("Unexpected or missing Universe identity for iban")
	runSQL(`UPDATE pgext.universe SET id=(SELECT id FROM pgext.extension WHERE name='postgis') WHERE name='postgis';
		CREATE TABLE pgext.promotion_reference (id integer REFERENCES pgext.universe(id) ON UPDATE CASCADE)`)
	migrate("Review ID foreign key")
	runSQL("DROP TABLE pgext.promotion_reference")
	migrate("")
	migrate("")
	var matches bool
	if err := QueryRowContext(ctx, `SELECT EXISTS (
		SELECT FROM pgext.universe u JOIN pgext.doc d ON u.id=d.id AND u.name=d.ext
		WHERE u.id=3685 AND d.en_doc='English' AND d.zh_doc='中文'
	) AND (SELECT extension_ids=ARRAY[3685,6100] AND extension_names=ARRAY['iban','pg_plan_guard']
	       FROM pgext.gh_repo WHERE url_norm='test/cache')`).Scan(&matches); err != nil || !matches {
		t.Fatalf("promoted documents and cache: %v, %v", matches, err)
	}
}

func TestPolarDBUniverseIDMigrationIntegration(t *testing.T) {
	setupDisposableIntegrationDB(t)
	ctx := context.Background()
	run := func(statement string) {
		t.Helper()
		if _, err := ExecSQLContext(ctx, statement); err != nil {
			t.Fatal(err)
		}
	}
	run(`UPDATE pgext.universe u SET id = old_id FROM (VALUES
		('pase',101039),('polar_vfs',101726),('varbitx',101197),('pg_cron_preload',102133)
	) AS m(name,old_id) WHERE u.name = m.name;
	INSERT INTO pgext.doc(id,ext,pkg,en_doc,zh_doc)
		SELECT id,name,pkg,'English:'||name,'中文:'||name FROM pgext.universe WHERE id IN (101039,101726,101197,102133);
	INSERT INTO pgext.gh_repo(url_norm,repo_owner,repo_name,api_url,extension_ids,extension_names,extension_count)
		SELECT 'test/polar','test','polar','test',array_agg(id ORDER BY id),array_agg(ext ORDER BY ext),count(*) FROM pgext.doc`)
	if err := LoadTable("universe", "", RegionDefault); err == nil || !strings.Contains(err.Error(), "identity changed") {
		t.Fatalf("unguarded snapshot load: %v", err)
	}
	migrate := func(wantError string) {
		t.Helper()
		cmd := exec.Command("psql", "-X", "-v", "ON_ERROR_STOP=1", "-d", os.Getenv("PGEXT_TEST_PGURL"), "-f", "../db/migrate-universe-ids-v1.9.1.sql")
		out, err := cmd.CombinedOutput()
		if (err == nil) != (wantError == "") || !strings.Contains(string(out), wantError) {
			t.Fatalf("migration: %v: %s", err, out)
		}
	}
	run("UPDATE pgext.universe SET packaged=true WHERE name='pase'")
	migrate("Unexpected or missing Universe identity for pase")
	run("UPDATE pgext.universe SET packaged=false WHERE name='pase'")
	migrate("")
	migrate("")
	// Replacement of unrelated custom identities retains the existing load contract.
	run("UPDATE pgext.universe SET id=9999999 WHERE name='vector'")
	if err := LoadTable("universe", "", RegionDefault); err != nil {
		t.Fatal(err)
	}
	var ok bool
	err := QueryRowContext(ctx, `SELECT
		(SELECT count(*)=4 FROM pgext.doc d JOIN pgext.universe u ON (u.name,u.id)=(d.ext,d.id)
		 WHERE d.en_doc='English:'||u.name AND d.zh_doc='中文:'||u.name AND NOT u.packaged)
		AND (SELECT extension_ids = ARRAY[1985,2911,4685,5816] FROM pgext.gh_repo WHERE url_norm='test/polar')
		AND NOT EXISTS (SELECT FROM pgext.extension WHERE id IN (1985,2911,4685,5816)
			OR name IN ('pase','polar_vfs','varbitx','pg_cron_preload'))`).Scan(&ok)
	if err != nil || !ok {
		t.Fatalf("PolarDB identity, baseline and documents: %t, %v", ok, err)
	}
}

func TestPackagedIdentityMigrationIntegration(t *testing.T) {
	setupDisposableIntegrationDB(t)
	ctx := context.Background()
	run := func(sql string) {
		t.Helper()
		if _, err := ExecSQLContext(ctx, sql); err != nil {
			t.Fatal(err)
		}
	}
	const script = "db/migrate-universe-ids-v1.11.0.sql"
	migrate := func(want string) {
		t.Helper()
		out, err := exec.CommandContext(ctx, "psql", "-X", "-v", "ON_ERROR_STOP=1", "-d", os.Getenv("PGEXT_TEST_PGURL"), "-f", "../"+script).CombinedOutput()
		if (err == nil) != (want == "") || !strings.Contains(string(out), want) {
			t.Fatalf("migration: %v, expected %q: %s", err, want, out)
		}
	}
	run(`UPDATE pgext.universe u SET id=m.old_id, packaged=false
		FROM (VALUES ('bm25_native',102155),('pg_lock_tree',102286),('aiven_extras',100950)) m(name,old_id)
		WHERE u.name=m.name;
		INSERT INTO pgext.doc(id,ext,pkg,en_doc,zh_doc)
			SELECT id,name,pkg,'EN '||name,'ZH '||name FROM pgext.universe WHERE id IN (102155,102286,100950);
		INSERT INTO pgext.gh_repo(url_norm,repo_owner,repo_name,api_url,extension_ids,extension_names,extension_count)
			VALUES ('test/ids','test','ids','test',ARRAY[6100,100950,102155,102286],
				ARRAY['aiven_extras','bm25_native','pg_lock_tree','pg_plan_guard'],4)`)
	if err := LoadTable("universe", "", RegionDefault); err == nil || !strings.Contains(err.Error(), script) {
		t.Fatalf("expected migration guidance, got %v", err)
	}
	run("UPDATE pgext.universe SET id=5320 WHERE name='vector'")
	migrate("Unexpected or missing Universe identity for pg_lock_tree")
	run("UPDATE pgext.universe SET id=(SELECT id FROM pgext.extension WHERE name='vector') WHERE name='vector'")
	migrate("")
	migrate("")
	if err := LoadTable("universe", "", RegionDefault); err != nil {
		t.Fatal(err)
	}
	var ok bool
	err := QueryRowContext(ctx, `SELECT
		(SELECT count(*)=3 FROM pgext.doc d JOIN pgext.universe u ON (u.name,u.id)=(d.ext,d.id)
		 WHERE d.en_doc='EN '||u.name AND d.zh_doc='ZH '||u.name AND u.packaged)
		AND (SELECT extension_ids=ARRAY[2195,5320,6100,7015] FROM pgext.gh_repo WHERE url_norm='test/ids')`).Scan(&ok)
	if err != nil || !ok {
		t.Fatalf("migrated identities, documents and cache: %t, %v", ok, err)
	}
}
