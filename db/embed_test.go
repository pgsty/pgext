package db

import (
	"encoding/csv"
	"io"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"
)

func TestCSVTableRegistry(t *testing.T) {
	want := []string{"pg", "os", "category", "repository", "extension", "universe", "changelog"}
	if got := CSVTableNames(); !reflect.DeepEqual(got, want) {
		t.Fatalf("CSVTableNames() = %v, want %v", got, want)
	}

	if !IsCSVTable("ext") || !IsCSVTable(" repo ") || !IsCSVTable("CAT") {
		t.Fatal("expected documented aliases to resolve")
	}
	if IsCSVTable("all_extensions") || IsCSVTable("apt") {
		t.Fatal("unregistered tables must not be accepted as embedded CSV tables")
	}

	extension, err := GetCSVFile("ext")
	if err != nil {
		t.Fatalf("GetCSVFile(ext): %v", err)
	}
	if extension.Name != "extension" || len(extension.Content) == 0 {
		t.Fatalf("GetCSVFile(ext) = name %q, %d bytes", extension.Name, len(extension.Content))
	}
}

func TestCSVTableRegistryCoversEmbeddedAssets(t *testing.T) {
	entries, err := embeddedFS.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}

	assets := make(map[string]bool)
	for _, entry := range entries {
		if !entry.IsDir() && strings.HasSuffix(entry.Name(), ".csv") {
			assets[entry.Name()] = true
		}
	}
	for _, table := range csvTables {
		if !assets[table.Asset] {
			t.Errorf("registered CSV asset %q is not embedded", table.Asset)
		}
		delete(assets, table.Asset)
	}
	for asset := range assets {
		t.Errorf("embedded CSV asset %q is missing from the table registry", asset)
	}
}

func TestPGDGRepositoryChinaMirrorsUseTencent(t *testing.T) {
	repository, err := GetCSVFile("repository")
	if err != nil {
		t.Fatal(err)
	}

	reader := csv.NewReader(strings.NewReader(string(repository.Content)))
	header, err := reader.Read()
	if err != nil {
		t.Fatal(err)
	}
	columns := make(map[string]int, len(header))
	for i, name := range header {
		columns[name] = i
	}
	for _, name := range []string{"id", "org", "type", "default_url", "default_meta", "mirror_url", "mirror_meta"} {
		if _, ok := columns[name]; !ok {
			t.Fatalf("repository.csv column %q not found", name)
		}
	}

	const aptDefault = "https://apt.postgresql.org/pub/repos/apt"
	const aptMirror = "https://mirrors.cloud.tencent.com/postgresql/repos/apt"
	const yumDefault = "https://download.postgresql.org/pub/repos/yum/"
	const yumMirror = "https://mirrors.cloud.tencent.com/postgresql/repos/yum/"
	var count int
	for {
		record, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		if record[columns["org"]] != "pgdg" {
			continue
		}
		count++
		defaultPrefix, mirrorPrefix := yumDefault, yumMirror
		if record[columns["type"]] == "deb" {
			defaultPrefix, mirrorPrefix = aptDefault, aptMirror
		}
		for _, pair := range [][2]string{{"default_url", "mirror_url"}, {"default_meta", "mirror_meta"}} {
			upstream := record[columns[pair[0]]]
			got := record[columns[pair[1]]]
			if !strings.HasPrefix(upstream, defaultPrefix) {
				t.Errorf("%s %s = %q, want PGDG prefix %q", record[columns["id"]], pair[0], upstream, defaultPrefix)
				continue
			}
			want := mirrorPrefix + strings.TrimPrefix(upstream, defaultPrefix)
			if got != want {
				t.Errorf("%s %s = %q, want %q", record[columns["id"]], pair[1], got, want)
			}
		}
	}
	if count == 0 {
		t.Fatal("repository.csv contains no PGDG rows")
	}
}

func TestPackageStateIsTriState(t *testing.T) {
	schema, err := GetSchema()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(schema, "CREATE TYPE pgext.pkg_state AS ENUM ('AVAIL', 'MISS', 'N/A')") {
		t.Fatal("pgext.pkg schema does not define the AVAIL/MISS/N/A state machine")
	}
	for _, retired := range []string{"'HIDE'", "'BREAK'", "'THROW'", "'FORK'"} {
		if strings.Contains(schema, retired) {
			t.Fatalf("pgext.pkg schema still defines retired state %s", retired)
		}
	}

	reload, err := embeddedFS.ReadFile("reload.sql")
	if err != nil {
		t.Fatal(err)
	}
	reloadSQL := string(reload)
	for _, retired := range []string{"state = 'HIDE'", "state = 'BREAK'", "state = 'THROW'", "state = 'FORK'"} {
		if strings.Contains(reloadSQL, retired) {
			t.Fatalf("package recap still assigns retired state in %q", retired)
		}
	}
	baseline := strings.Index(reloadSQL, "END::pgext.pkg_state AS state")
	available := strings.Index(reloadSQL, "CASE WHEN b.name IS NULL THEN s.state ELSE 'AVAIL' END")
	if baseline < 0 || available < 0 || baseline >= available {
		t.Fatal("package recap must establish the N/A baseline before real packages override it to AVAIL")
	}
	if strings.Contains(reloadSQL, "DISTINCT ON (pkg)") {
		t.Fatal("package recap must rely on the package lead constraint instead of silently selecting a row")
	}
}

func TestUniverseSchemaMatchesCSV(t *testing.T) {
	schema, err := GetSchema()
	if err != nil {
		t.Fatal(err)
	}
	universeDDL, err := GetUniverseSchema()
	if err != nil {
		t.Fatal(err)
	}
	universe, err := GetCSVFile("universe")
	if err != nil {
		t.Fatal(err)
	}

	header := csvHeader(t, universe.Content)
	columns := schemaTableColumns(t, schema, "universe")
	if !reflect.DeepEqual(columns, header) {
		t.Fatalf("pgext.universe schema columns do not match universe.csv\nschema: %v\nCSV:    %v", columns, header)
	}
	migrationColumns := schemaTableColumns(t, universeDDL, "universe")
	if !reflect.DeepEqual(migrationColumns, header) {
		t.Fatalf("pgext.universe migration columns do not match universe.csv\nDDL: %v\nCSV: %v", migrationColumns, header)
	}
	if strings.Contains(universeDDL, "CREATE TABLE IF NOT EXISTS pgext.doc") {
		t.Fatal("universe migration DDL must not include the following doc table")
	}
	legacyCatalog := "extension" + "_" + "all"
	if strings.Contains(schema, legacyCatalog) || strings.Contains(string(universe.Content), legacyCatalog) {
		t.Fatalf("legacy catalog name %q must not appear in the schema or universe.csv", legacyCatalog)
	}

	extensionPos := strings.Index(schema, "CREATE TABLE IF NOT EXISTS pgext.extension")
	universePos := strings.Index(schema, "CREATE TABLE pgext.universe")
	if extensionPos < 0 || universePos < 0 || extensionPos >= universePos {
		t.Fatalf("extension DDL must precede universe DDL: extension=%d universe=%d", extensionPos, universePos)
	}
	for _, fragment := range []string{
		"CREATE INDEX universe_pkg_idx ON pgext.universe (pkg)",
		"COMMENT ON TABLE pgext.universe",
		"COMMENT ON COLUMN pgext.universe.kind",
		"COMMENT ON COLUMN pgext.universe.required_by",
		"CREATE OR REPLACE VIEW pgext.ext",
		"COMMENT ON COLUMN pgext.universe.mtime",
	} {
		if !strings.Contains(schema, fragment) {
			t.Errorf("schema is missing %q", fragment)
		}
	}
}

func TestUniverseContainsPackagedExtensionCatalog(t *testing.T) {
	extension, err := GetCSVFile("extension")
	if err != nil {
		t.Fatal(err)
	}
	universe, err := GetCSVFile("universe")
	if err != nil {
		t.Fatal(err)
	}

	packaged := csvColumnByName(t, extension.Content, "id")
	all := csvColumnByName(t, universe.Content, "id")
	for name, want := range packaged {
		if id, ok := all[name]; !ok {
			t.Errorf("packaged extension %q is missing from universe.csv", name)
		} else if id != want {
			t.Errorf("%q has universe.id=%s, want extension.id=%s", name, id, want)
		}
	}
	for name, flag := range csvColumnByName(t, universe.Content, "packaged") {
		if _, exists := packaged[name]; (flag == "t") != exists {
			t.Errorf("%q has universe.packaged=%s, present in extension.csv=%t", name, flag, exists)
		}
	}
	if len(all) <= len(packaged) {
		t.Fatalf("universe must be a strict superset: extension=%d universe=%d", len(packaged), len(all))
	}
}

func TestCatalogCSVUsesSinglePrimaryLicense(t *testing.T) {
	operator := regexp.MustCompile(`(?i)(^|[[:space:]()])(and|or)($|[[:space:]()])`)
	for _, table := range []string{"extension", "universe"} {
		file, err := GetCSVFile(table)
		if err != nil {
			t.Fatal(err)
		}
		for _, license := range csvColumnByName(t, file.Content, "license") {
			if operator.MatchString(license) {
				t.Errorf("%s.csv contains compound license %q", table, license)
			}
		}
	}
}

func csvHeader(t *testing.T, data []byte) []string {
	t.Helper()
	record, err := csv.NewReader(strings.NewReader(string(data))).Read()
	if err != nil {
		t.Fatalf("read CSV header: %v", err)
	}
	return record
}

func csvColumnByName(t *testing.T, data []byte, column string) map[string]string {
	t.Helper()
	reader := csv.NewReader(strings.NewReader(string(data)))
	header, err := reader.Read()
	if err != nil {
		t.Fatalf("read CSV header: %v", err)
	}
	nameIndex, columnIndex := slices.Index(header, "name"), slices.Index(header, column)
	if nameIndex < 0 || columnIndex < 0 {
		t.Fatalf("CSV requires columns name and %q", column)
	}

	values := make(map[string]string)
	for {
		record, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatalf("read CSV record: %v", err)
		}
		name := record[nameIndex]
		if _, exists := values[name]; exists {
			t.Fatalf("duplicate CSV name %q", name)
		}
		values[name] = record[columnIndex]
	}
	return values
}

func schemaTableColumns(t *testing.T, schema, table string) []string {
	t.Helper()
	marker := "CREATE TABLE IF NOT EXISTS pgext." + table
	start := strings.Index(schema, marker)
	if start < 0 {
		marker = "CREATE TABLE pgext." + table
		start = strings.Index(schema, marker)
	}
	if start < 0 {
		t.Fatalf("schema table %s not found", table)
	}
	start = strings.Index(schema[start:], "(") + start + 1
	end := strings.Index(schema[start:], "\n);")
	if end < 0 {
		t.Fatalf("schema table %s terminator not found", table)
	}

	var columns []string
	for _, line := range strings.Split(schema[start:start+end], "\n") {
		fields := strings.Fields(strings.TrimSpace(line))
		if len(fields) == 0 || strings.HasPrefix(fields[0], "--") || fields[0] == "CONSTRAINT" || fields[0] == "REFERENCES" {
			continue
		}
		columns = append(columns, strings.TrimSuffix(fields[0], ","))
	}
	return columns
}
