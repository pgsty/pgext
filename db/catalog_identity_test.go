package db

import (
	"encoding/csv"
	"fmt"
	"io"
	"strings"
	"testing"
)

type catalogIdentityRow struct {
	ID       string
	Name     string
	Pkg      string
	LeadExt  string
	Packaged bool
	Lead     bool
}

func readCatalogIdentityRows(t *testing.T, table string) []catalogIdentityRow {
	t.Helper()
	file, err := GetCSVFile(table)
	if err != nil {
		t.Fatal(err)
	}
	r := csv.NewReader(strings.NewReader(string(file.Content)))
	header, err := r.Read()
	if err != nil {
		t.Fatal(err)
	}
	cols := map[string]int{}
	for i, name := range header {
		cols[name] = i
	}
	for _, name := range []string{"id", "name", "pkg", "lead_ext"} {
		if _, ok := cols[name]; !ok {
			t.Fatalf("%s.csv is missing %s", table, name)
		}
	}
	packagedIdx, hasPackaged := cols["packaged"]
	leadIdx, hasLead := cols["lead"]
	var rows []catalogIdentityRow
	for {
		record, err := r.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		rows = append(rows, catalogIdentityRow{
			ID:       record[cols["id"]],
			Name:     record[cols["name"]],
			Pkg:      record[cols["pkg"]],
			LeadExt:  record[cols["lead_ext"]],
			Packaged: hasPackaged && record[packagedIdx] == "t",
			Lead:     hasLead && record[leadIdx] == "t",
		})
	}
	return rows
}

func validatePackageIdentities(rows []catalogIdentityRow, leadFlag bool) error {
	byName := make(map[string]catalogIdentityRow, len(rows))
	byPkg := make(map[string][]catalogIdentityRow)
	for _, row := range rows {
		if row.Name == "" || row.Pkg == "" || row.LeadExt == "" {
			return fmt.Errorf("%q has an empty package identity", row.Name)
		}
		if _, exists := byName[row.Name]; exists {
			return fmt.Errorf("duplicate extension name %q", row.Name)
		}
		byName[row.Name] = row
		byPkg[row.Pkg] = append(byPkg[row.Pkg], row)
	}
	for pkg, members := range byPkg {
		leadName := members[0].LeadExt
		leads := 0
		self := 0
		for _, member := range members {
			if member.LeadExt != leadName {
				return fmt.Errorf("package %q has conflicting lead_ext values", pkg)
			}
			if member.Name == member.LeadExt {
				self++
			}
			if member.Lead {
				leads++
			}
		}
		lead, ok := byName[leadName]
		if !ok || lead.Pkg != pkg || lead.Name != lead.LeadExt {
			return fmt.Errorf("package %q points to invalid lead %q", pkg, leadName)
		}
		if self != 1 {
			return fmt.Errorf("package %q has %d self-leads", pkg, self)
		}
		if leadFlag && leads != 1 {
			return fmt.Errorf("package %q has %d lead flags", pkg, leads)
		}
	}
	return nil
}

func TestCatalogPackageIdentityInvariant(t *testing.T) {
	extension := readCatalogIdentityRows(t, "extension")
	universe := readCatalogIdentityRows(t, "universe")
	if err := validatePackageIdentities(extension, true); err != nil {
		t.Fatal("extension.csv:", err)
	}
	if err := validatePackageIdentities(universe, false); err != nil {
		t.Fatal("universe.csv:", err)
	}

	const wantPackages = 2691
	if got := len(uniquePackages(universe)); got != wantPackages {
		t.Fatalf("universe package count = %d, want %d", got, wantPackages)
	}
	for id, want := range map[string]string{
		"101699": "rxpgvector", "101512": "pg_acl_decibel", "101517": "pg_base62_bkircher",
		"101618": "pg_semver_eendroroy", "100173": "pg_audit_ttfkam", "101567": "pg_kafka_ivanyu",
		"102216": "pulse_core", "102131": "snowid", "101655": "pgai_forecast", "101519": "pg_biscuit_legacy",
	} {
		var found *catalogIdentityRow
		for i := range universe {
			if universe[i].ID == id {
				found = &universe[i]
				break
			}
		}
		if found == nil || found.Pkg != want {
			t.Fatalf("universe id %s pkg = %v, want %s", id, found, want)
		}
	}
	for pkg, want := range map[string]string{
		"alohadb": "alohadb_jsonschema", "polardb": "polar_vfs", "fuzzy_logic": "godel_logic",
		"json_enhancements": "json_enhancements_no_hstore", "test_factory": "test_factory",
		"tg_sanity": "tg_sanity", "veil2": "veil2",
	} {
		for _, row := range universe {
			if row.Pkg == pkg && row.LeadExt != want {
				t.Fatalf("universe %s member %s lead_ext = %s, want %s", pkg, row.Name, row.LeadExt, want)
			}
		}
	}

	extByName := make(map[string]catalogIdentityRow, len(extension))
	for _, row := range extension {
		extByName[row.Name] = row
	}
	for _, row := range universe {
		packaged, ok := extByName[row.Name]
		if row.Packaged != ok {
			t.Fatalf("packaged membership mismatch for %s", row.Name)
		}
		if ok && (packaged.ID != row.ID || packaged.Pkg != row.Pkg || packaged.LeadExt != row.LeadExt) {
			t.Fatalf("identity mismatch for packaged extension %s", row.Name)
		}
	}
}

func uniquePackages(rows []catalogIdentityRow) map[string]struct{} {
	packages := make(map[string]struct{})
	for _, row := range rows {
		packages[row.Pkg] = struct{}{}
	}
	return packages
}

func TestPackageIdentityValidatorRejectsAmbiguity(t *testing.T) {
	base := []catalogIdentityRow{
		{Name: "alpha", Pkg: "shared", LeadExt: "alpha", Lead: true},
		{Name: "beta", Pkg: "shared", LeadExt: "alpha"},
	}
	if err := validatePackageIdentities(base, true); err != nil {
		t.Fatal(err)
	}
	for _, mutate := range []func([]catalogIdentityRow){
		func(rows []catalogIdentityRow) { rows[1].LeadExt = "beta" },
		func(rows []catalogIdentityRow) { rows[0].LeadExt = "missing"; rows[1].LeadExt = "missing" },
		func(rows []catalogIdentityRow) { rows[1].Lead = true },
		func(rows []catalogIdentityRow) { rows[0].LeadExt = "beta"; rows[1].LeadExt = "alpha" },
	} {
		rows := append([]catalogIdentityRow(nil), base...)
		mutate(rows)
		if err := validatePackageIdentities(rows, true); err == nil {
			t.Fatal("accepted invalid package identity")
		}
	}
}

func TestSchemaDeclaresPackageIdentityConstraints(t *testing.T) {
	schema, err := GetSchema()
	if err != nil {
		t.Fatal(err)
	}
	for _, fragment := range []string{
		"CONSTRAINT extension_lead_self_check CHECK (lead = (name = lead_ext))",
		"CONSTRAINT extension_pkg_lead_fk FOREIGN KEY (pkg, lead_ext)",
		"CREATE UNIQUE INDEX IF NOT EXISTS extension_pkg_lead_uidx ON pgext.extension (pkg) WHERE lead",
		"CONSTRAINT universe_pkg_lead_fk FOREIGN KEY (pkg, lead_ext)",
		"CREATE UNIQUE INDEX IF NOT EXISTS universe_pkg_lead_uidx ON pgext.universe (pkg) WHERE name = lead_ext",
		"CREATE CONSTRAINT TRIGGER extension_package_identity_ct",
		"CREATE CONSTRAINT TRIGGER universe_package_identity_ct",
	} {
		if !strings.Contains(schema, fragment) {
			t.Fatalf("schema is missing package identity constraint %q", fragment)
		}
	}
}
