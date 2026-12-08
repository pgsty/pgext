package cli

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"pgext/db"
)

func TestMakeDumpIntegration(t *testing.T) {
	setupDisposableIntegrationDB(t)
	dir := t.TempDir()
	root, err := filepath.Abs("..")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(root, "bin"), filepath.Join(dir, "bin")); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(dir, "db"), 0755); err != nil {
		t.Fatal(err)
	}
	dump := func(wantSuccess bool) {
		t.Helper()
		cmd := exec.Command("make", "-f", filepath.Join(root, "Makefile"), "dump")
		cmd.Dir = dir
		cmd.Env = append(os.Environ(), "PGURL="+os.Getenv("PGEXT_TEST_PGURL"))
		out, err := cmd.CombinedOutput()
		if (err == nil) != wantSuccess {
			t.Fatalf("make dump: %v: %s", err, out)
		}
		for _, table := range db.CSVTableNames() {
			want, err := db.GetCSVFile(table)
			if err != nil {
				t.Fatal(err)
			}
			got, err := os.ReadFile(filepath.Join(dir, "db", table+".csv"))
			if err != nil || !bytes.Equal(got, want.Content) {
				t.Errorf("%s.csv differs from the catalog: %v", table, err)
			}
		}
	}
	dump(true)
	// A change in the first table and a failure exporting the last one must
	// leave every existing CSV byte-identical to the successful snapshot.
	_, err = ExecSQLContext(context.Background(), `UPDATE pgext.pg SET minor = minor + 1;
		ALTER TABLE pgext.changelog RENAME TO disabled_changelog`)
	if err != nil {
		t.Fatal(err)
	}
	dump(false)
}
