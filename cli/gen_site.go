package cli

import (
	"bytes"
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/jackc/pgx/v5"
)

//go:embed assets/site_galaxy.sql
var galaxyQuery string

//go:embed assets/galaxy_dimensions.json
var galaxyDimensions string

// ExportSiteData produces the inputs consumed by Hugo's resources.Get.
// Keep their order and PostgreSQL CSV representation aligned with make dump.
func ExportSiteData(ctx context.Context, site string) error {
	dir := filepath.Join(site, "assets", "db")
	galaxy := filepath.Join(site, "static", "galaxy", "data")
	if err := os.MkdirAll(galaxy, 0755); err != nil {
		return err
	}
	tx, err := DB.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	for _, table := range []struct{ name, order string }{
		{"universe", "id"},
		{"pg", "pg DESC"},
		{"os", "os_major, CASE WHEN os_code IN ('el10','d11','u22') THEN CASE os_arch WHEN 'aarch64' THEN 0 ELSE 1 END ELSE CASE os_arch WHEN 'x86_64' THEN 0 ELSE 1 END END"},
	} {
		var csv bytes.Buffer
		query := fmt.Sprintf("COPY (SELECT * FROM pgext.%s ORDER BY %s) TO STDOUT WITH (FORMAT CSV, HEADER)", table.name, table.order)
		if _, err := tx.Conn().PgConn().CopyTo(ctx, &csv, query); err != nil {
			return fmt.Errorf("export pgext.%s: %w", table.name, err)
		}
		if err := os.WriteFile(filepath.Join(dir, table.name+".csv"), csv.Bytes(), 0644); err != nil {
			return err
		}
		if table.name == "universe" {
			if err := os.WriteFile(filepath.Join(galaxy, "pgext-universe.csv"), csv.Bytes(), 0644); err != nil {
				return err
			}
		}
	}
	var raw []byte
	if err := tx.QueryRow(ctx, galaxyQuery, galaxyDimensions).Scan(&raw); err != nil {
		return fmt.Errorf("export Galaxy: %w", err)
	}
	var compact bytes.Buffer
	if err := json.Compact(&compact, raw); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(galaxy, "pgext-universe-data.json"), compact.Bytes(), 0644); err != nil {
		return err
	}
	wrapper := append([]byte("window.PGEXT_UNIVERSE_DATA = "), compact.Bytes()...)
	if err := os.WriteFile(filepath.Join(galaxy, "pgext-universe-data.js"), append(wrapper, ';', '\n'), 0644); err != nil {
		return err
	}
	return tx.Commit(ctx)
}
