/*
Copyright 2018-2025 Ruohang Feng <rh@vonng.com>
*/
package cli

import (
	"context"
	"fmt"

	"pgext/db"

	"github.com/jackc/pgx/v5"
	"github.com/sirupsen/logrus"
)

// InitSchema initializes the pgext schema and loads initial data.
// If force is true, it will drop and recreate the schema.
func InitSchema(force bool) error {
	ctx := context.Background()

	// Check if schema already exists
	var exists bool
	err := QueryRowContext(ctx, "SELECT EXISTS (SELECT 1 FROM pg_namespace WHERE nspname = 'pgext')").Scan(&exists)
	if err != nil {
		return fmt.Errorf("failed to check schema existence: %w", err)
	}

	if exists && !force {
		universeDDL, err := db.GetUniverseSchema()
		if err != nil {
			return fmt.Errorf("failed to get embedded universe schema: %w", err)
		}
		universeCSV, err := db.GetCSVFile("universe")
		if err != nil {
			return fmt.Errorf("failed to get embedded universe CSV: %w", err)
		}

		universeCreated, universeRows, err := ensureCatalogSchema(ctx, universeDDL, universeCSV)
		if err != nil {
			return fmt.Errorf("failed to upgrade pgext schema: %w", err)
		}
		if !universeCreated {
			logrus.Info("existing pgext.universe verified")
			return nil
		}

		logrus.Infof("added pgext.universe to existing schema with %d rows", universeRows)
		return nil
	}

	// Read assets before opening the transaction so asset failures cannot leave
	// a transaction (or, with --force, a dropped schema) behind.
	schemaSQL, err := db.GetSchema()
	if err != nil {
		return fmt.Errorf("failed to get embedded schema: %w", err)
	}
	csvFiles, err := db.GetCSVFiles()
	if err != nil {
		return fmt.Errorf("failed to get embedded CSV files: %w", err)
	}

	// DROP is transactional in PostgreSQL. Keeping it in the same transaction
	// as DDL and COPY restores the old schema if any initialization step fails.
	if exists && force {
		logrus.Warn("dropping existing pgext schema...")
	}

	logrus.Info("creating pgext schema...")
	results, err := initializeSchema(ctx, exists && force, schemaSQL, csvFiles)
	if err != nil {
		return err
	}

	if exists && force {
		logrus.Info("existing pgext schema replaced")
	} else {
		logrus.Info("pgext schema created")
	}
	for _, result := range results {
		logrus.Infof("  loaded %d rows into pgext.%s", result.rows, result.name)
	}
	logrus.Info("pgext schema initialized successfully")
	return nil
}

type csvLoadResult struct {
	name string
	rows int64
}

// ensureCatalogSchema adds Universe, repairs its sequence and upgrades package ordering.
func ensureCatalogSchema(ctx context.Context, ddl string, csv db.CSVFile) (bool, int64, error) {
	tx, err := Begin(ctx)
	if err != nil {
		return false, 0, err
	}
	defer tx.Rollback(ctx)
	if _, err := tx.Exec(ctx, "SELECT pg_advisory_xact_lock(hashtext('pgext'), hashtext('schema'))"); err != nil {
		return false, 0, err
	}
	var exists bool
	if err := tx.QueryRow(ctx, "SELECT to_regclass('pgext.universe') IS NOT NULL").Scan(&exists); err != nil {
		return false, 0, err
	}
	var rows int64
	if exists {
		_, err = tx.Exec(ctx, db.UniverseSequenceSQL)
	} else {
		if _, err = tx.Exec(ctx, ddl); err == nil {
			rows, err = copyCSVToTable(ctx, tx, csv.Name, csv.Content)
			if err == nil {
				// The Universe DDL installs a deferred package-identity trigger.
				// Fire it before the upgrade path adds or replaces constraints on
				// the newly populated table. PostgreSQL rejects that DDL while
				// deferred trigger events are still pending.
				_, err = tx.Exec(ctx, "SET CONSTRAINTS ALL IMMEDIATE")
			}
		}
	}
	if err != nil {
		return false, 0, err
	}
	if err := ensurePackageIdentityConstraints(ctx, tx); err != nil {
		return false, 0, fmt.Errorf("upgrade package identity constraints: %w", err)
	}
	// Upgrade the comparator and dependent views as one operation. Avoid
	// repeated DDL (and view locks) when all required objects are present.
	var upgrade bool
	if err := tx.QueryRow(ctx, `SELECT to_regprocedure('pgext.package_version_key(text,text)') IS NULL
		OR to_regprocedure('pgext.version_segment_key(text,boolean)') IS NULL
		OR to_regclass('pgext.pkg_pgdg') IS NULL
		OR to_regclass('pgext.pkg_pigsty') IS NULL`).Scan(&upgrade); err != nil {
		return false, 0, err
	}
	if upgrade {
		functions, err := db.GetVersionFunctions()
		if err != nil {
			return false, 0, err
		}
		views, err := db.GetVersionViews()
		if err != nil {
			return false, 0, err
		}
		if _, err = tx.Exec(ctx, functions+views); err != nil {
			return false, 0, fmt.Errorf("upgrade native package ordering: %w", err)
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return false, 0, err
	}
	return !exists, rows, nil
}

// Repair only the published legacy identities. The constraints below still
// reject unknown ambiguities and roll back the entire schema upgrade.
func ensurePackageIdentityConstraints(ctx context.Context, tx pgx.Tx) error {
	if _, err := tx.Exec(ctx, db.UpgradePackageIdentitySQL); err != nil {
		return fmt.Errorf("migrate legacy package identities: %w", err)
	}
	if _, err := tx.Exec(ctx, `
		ALTER TABLE pgext.extension
			ALTER COLUMN lead_ext SET NOT NULL,
			ALTER COLUMN lead SET NOT NULL`); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `
		DO $$
		BEGIN
			IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conrelid = 'pgext.extension'::regclass AND conname = 'extension_lead_self_check') THEN
				ALTER TABLE pgext.extension ADD CONSTRAINT extension_lead_self_check CHECK (lead = (name = lead_ext));
			END IF;
			IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conrelid = 'pgext.extension'::regclass AND conname = 'extension_pkg_name_key') THEN
				ALTER TABLE pgext.extension ADD CONSTRAINT extension_pkg_name_key UNIQUE (pkg, name);
			END IF;
			IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conrelid = 'pgext.extension'::regclass AND conname = 'extension_pkg_lead_fk') THEN
				ALTER TABLE pgext.extension ADD CONSTRAINT extension_pkg_lead_fk
					FOREIGN KEY (pkg, lead_ext) REFERENCES pgext.extension (pkg, name)
					DEFERRABLE INITIALLY DEFERRED;
			END IF;
		END $$`); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `
		CREATE UNIQUE INDEX IF NOT EXISTS extension_pkg_lead_uidx
			ON pgext.extension (pkg) WHERE lead;
		ALTER TABLE pgext.universe DROP CONSTRAINT IF EXISTS universe_lead_ext_fkey`); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `
		DO $$
		BEGIN
			IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conrelid = 'pgext.universe'::regclass AND conname = 'universe_pkg_name_key') THEN
				ALTER TABLE pgext.universe ADD CONSTRAINT universe_pkg_name_key UNIQUE (pkg, name);
			END IF;
			IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conrelid = 'pgext.universe'::regclass AND conname = 'universe_pkg_lead_fk') THEN
				ALTER TABLE pgext.universe ADD CONSTRAINT universe_pkg_lead_fk
					FOREIGN KEY (pkg, lead_ext) REFERENCES pgext.universe (pkg, name)
					DEFERRABLE INITIALLY DEFERRED;
			END IF;
		END $$;
		CREATE UNIQUE INDEX IF NOT EXISTS universe_pkg_lead_uidx
			ON pgext.universe (pkg) WHERE name = lead_ext;

		CREATE OR REPLACE FUNCTION pgext.validate_extension_package_identity(package_name TEXT)
		RETURNS VOID LANGUAGE plpgsql AS $$
		DECLARE member_count BIGINT; lead_count BIGINT; lead_name_count BIGINT;
		BEGIN
			SELECT count(*), count(*) FILTER (WHERE lead), count(DISTINCT lead_ext)
			  INTO member_count, lead_count, lead_name_count
			  FROM pgext.extension WHERE pkg = package_name;
			IF member_count > 0 AND (lead_count <> 1 OR lead_name_count <> 1) THEN
				RAISE EXCEPTION 'pgext.extension package % has an invalid lead identity', package_name
					USING ERRCODE = 'check_violation';
			END IF;
		END $$;

		CREATE OR REPLACE FUNCTION pgext.validate_extension_package_identity_trigger()
		RETURNS TRIGGER LANGUAGE plpgsql AS $$
		BEGIN
			IF TG_OP <> 'DELETE' THEN
				PERFORM pgext.validate_extension_package_identity(NEW.pkg);
			END IF;
			IF TG_OP = 'DELETE' OR (TG_OP = 'UPDATE' AND OLD.pkg IS DISTINCT FROM NEW.pkg) THEN
				PERFORM pgext.validate_extension_package_identity(OLD.pkg);
			END IF;
			RETURN NULL;
		END $$;
		DROP TRIGGER IF EXISTS extension_package_identity_ct ON pgext.extension;
		CREATE CONSTRAINT TRIGGER extension_package_identity_ct
		AFTER INSERT OR UPDATE OR DELETE ON pgext.extension
		DEFERRABLE INITIALLY DEFERRED FOR EACH ROW
		EXECUTE FUNCTION pgext.validate_extension_package_identity_trigger();

		CREATE OR REPLACE FUNCTION pgext.validate_universe_package_identity(package_name TEXT)
		RETURNS VOID LANGUAGE plpgsql AS $$
		DECLARE member_count BIGINT; lead_count BIGINT; lead_name_count BIGINT;
		BEGIN
			SELECT count(*), count(*) FILTER (WHERE name = lead_ext), count(DISTINCT lead_ext)
			  INTO member_count, lead_count, lead_name_count
			  FROM pgext.universe WHERE pkg = package_name;
			IF member_count > 0 AND (lead_count <> 1 OR lead_name_count <> 1) THEN
				RAISE EXCEPTION 'pgext.universe package % has an invalid lead identity', package_name
					USING ERRCODE = 'check_violation';
			END IF;
		END $$;

		CREATE OR REPLACE FUNCTION pgext.validate_universe_package_identity_trigger()
		RETURNS TRIGGER LANGUAGE plpgsql AS $$
		BEGIN
			IF TG_OP <> 'DELETE' THEN
				PERFORM pgext.validate_universe_package_identity(NEW.pkg);
			END IF;
			IF TG_OP = 'DELETE' OR (TG_OP = 'UPDATE' AND OLD.pkg IS DISTINCT FROM NEW.pkg) THEN
				PERFORM pgext.validate_universe_package_identity(OLD.pkg);
			END IF;
			RETURN NULL;
		END $$;
		DROP TRIGGER IF EXISTS universe_package_identity_ct ON pgext.universe;
		CREATE CONSTRAINT TRIGGER universe_package_identity_ct
		AFTER INSERT OR UPDATE OR DELETE ON pgext.universe
		DEFERRABLE INITIALLY DEFERRED FOR EACH ROW
		EXECUTE FUNCTION pgext.validate_universe_package_identity_trigger();

		DO $validate$
		BEGIN
			PERFORM pgext.validate_extension_package_identity(pkg)
			FROM (SELECT DISTINCT pkg FROM pgext.extension) AS packages;
			PERFORM pgext.validate_universe_package_identity(pkg)
			FROM (SELECT DISTINCT pkg FROM pgext.universe) AS packages;
		END
		$validate$`); err != nil {
		return err
	}
	return nil
}

func initializeSchema(ctx context.Context, replace bool, schemaSQL string, csvFiles []db.CSVFile) ([]csvLoadResult, error) {
	tx, err := Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to begin schema transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	if replace {
		if _, err := tx.Exec(ctx, "DROP SCHEMA pgext CASCADE"); err != nil {
			return nil, fmt.Errorf("failed to drop schema: %w", err)
		}
	}
	if _, err := tx.Exec(ctx, schemaSQL); err != nil {
		return nil, fmt.Errorf("failed to create schema: %w", err)
	}

	results, err := loadEmbeddedCSVData(ctx, tx, csvFiles)
	if err != nil {
		return nil, fmt.Errorf("failed to load CSV data: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("failed to commit schema transaction: %w", err)
	}
	return results, nil
}

// loadEmbeddedCSVData loads all embedded CSV files using the caller's transaction.
func loadEmbeddedCSVData(ctx context.Context, tx pgx.Tx, csvFiles []db.CSVFile) ([]csvLoadResult, error) {
	logrus.Infof("loading %d CSV files...", len(csvFiles))
	results := make([]csvLoadResult, 0, len(csvFiles))
	for _, csvFile := range csvFiles {
		rowCount, err := copyCSVToTable(ctx, tx, csvFile.Name, csvFile.Content)
		if err != nil {
			return nil, fmt.Errorf("failed to load pgext.%s: %w", csvFile.Name, err)
		}
		results = append(results, csvLoadResult{name: csvFile.Name, rows: rowCount})
	}
	return results, nil
}

// PurgeSchema drops the pgext schema and all its objects.
func PurgeSchema() error {
	ctx := context.Background()

	logrus.Warn("dropping pgext schema...")
	_, err := ExecContext(ctx, "DROP SCHEMA IF EXISTS pgext CASCADE")
	if err != nil {
		return fmt.Errorf("failed to drop schema: %w", err)
	}

	logrus.Info("pgext schema dropped")
	return nil
}
