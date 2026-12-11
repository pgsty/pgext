package db

import (
	"strings"
	"testing"
)

func TestPGNFHideExemptsTimescaleDB(t *testing.T) {
	reload, err := embeddedFS.ReadFile("reload.sql")
	if err != nil {
		t.Fatal(err)
	}
	reloadSQL := string(reload)

	if !strings.Contains(reloadSQL, "position('pgnf' in r.id) > 0 AS hide") {
		t.Fatal("package recap no longer derives the default hide flag from PGDG non-free repositories")
	}
	if !strings.Contains(reloadSQL, "sub.hide AND p.pkg <> 'timescaledb'") {
		t.Fatal("TimescaleDB must remain visible when the selected RPM comes from PGDG non-free")
	}
	if !strings.Contains(reloadSQL, "WHEN os.os_code = 'el8' AND pg.pg >= 19 THEN 'N/A'") {
		t.Fatal("EL8 PG19+ matrix slots must initialize to N/A rather than MISS")
	}
}

func TestThirdPartyDependencyPackagesAreOptIn(t *testing.T) {
	reload, err := embeddedFS.ReadFile("reload.sql")
	if err != nil {
		t.Fatal(err)
	}
	reloadSQL := string(reload)

	optInPkgs := []string{
		"faker", "firebird_fdw", "mysql_fdw", "omnigres", "pg_snakeoil",
		"pgbson", "pgpdf", "pgroonga", "pgrouting", "plphp", "plruby",
	}
	for _, pkg := range optInPkgs {
		if !strings.Contains(reloadSQL, "'"+pkg+"'") {
			t.Fatalf("reload.sql missing opt-in hide entry for %q", pkg)
		}
	}
}
