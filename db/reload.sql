-- Run standalone as psql -X -f db/reload.sql. The DO statement keeps the
-- replacement atomic even under autocommit and respects an outer transaction.
-- The Go publisher renders only the delimited body against its staging tables.
\set ON_ERROR_STOP on
DO $recap$
BEGIN
    PERFORM pg_advisory_xact_lock(hashtext('pgext.package_catalog_publish'));
    IF to_regprocedure('pgext.package_version_key(text,text)') IS NULL THEN
        RAISE EXCEPTION 'Missing package version functions. Run pgext schema and pgext parse first.';
    END IF;
    IF NOT EXISTS (SELECT FROM pgext.bin) THEN
        RAISE EXCEPTION 'Refusing to replace pgext.pkg from an empty pgext.bin';
    END IF;
    EXECUTE replace(replace($matrix$
-- BEGIN PGEXT MATRIX
TRUNCATE :pkg_table;

-- The first binary name represents PostGIS and pgRouting distributions
-- that list several packages. An actual build overrides a nominal N/A.
WITH targets AS (
    SELECT pg.pg, os.os, ext.pkg, ext.name AS ext,
           CASE WHEN ext.pkg IN ('postgis','pgrouting') THEN split_part(resolved.name, ' ', 1)
                ELSE resolved.name END AS name,
           CASE os.os_type WHEN 'rpm' THEN ext.rpm_repo WHEN 'deb' THEN ext.deb_repo END AS supplier,
           CASE
               WHEN os.os_code = 'el8' AND pg.pg >= 19 THEN 'N/A'
               WHEN NOT coalesce(ext.pg_ver, ARRAY[]::text[]) @> ARRAY[pg.pg::text] THEN 'N/A'
               WHEN os.os_type = 'rpm' AND coalesce(ext.rpm_repo, '') = '' THEN 'N/A'
               WHEN os.os_type = 'deb' AND coalesce(ext.deb_repo, '') = '' THEN 'N/A'
               WHEN coalesce(ext.extra->'os_exclude', '[]'::jsonb) ? os.os THEN 'N/A'
               WHEN coalesce(ext.tags, ARRAY[]::text[]) @> ARRAY['fork'] THEN 'N/A'
               ELSE 'MISS'
           END::pgext.pkg_state AS state
    FROM (SELECT DISTINCT ON (pkg) * FROM pgext.extension WHERE lead AND NOT contrib ORDER BY pkg,id) ext
    CROSS JOIN pgext.os os
    CROSS JOIN pgext.pg pg
    CROSS JOIN LATERAL (
        SELECT replace(replace(CASE os.os_type WHEN 'rpm' THEN ext.rpm_pkg WHEN 'deb' THEN ext.deb_pkg END,
                               '*', ''), '$v', pg.pg::text) AS name
    ) resolved
    WHERE os.active AND pg.active
), versions AS MATERIALIZED (
    -- A release is usually shared by many OS, PG and architecture targets.
    SELECT ver, type, pgext.package_version_key(ver, type) AS sort_key
    FROM (SELECT DISTINCT b.ver, r.type FROM :bin_table b
          JOIN pgext.repository r ON r.id = b.repo) raw
)
-- Count all variants before DISTINCT ON selects the newest one. Prefer the
-- catalog supplier on ties. Only TimescaleDB is shown by default from PGNF.
INSERT INTO :pkg_table (pg, os, name, pkg, ext, state, org, version, count, hide)
SELECT DISTINCT ON (s.pg, s.os, s.pkg)
       s.pg, s.os, s.name, s.pkg, s.ext,
       CASE WHEN b.name IS NULL THEN s.state ELSE 'AVAIL' END,
       r.org, b.version, count(b.name) OVER (PARTITION BY s.pg, s.os, s.pkg),
       coalesce(position('pgnf' in r.id) > 0, false) AND s.pkg <> 'timescaledb'
FROM targets s
LEFT JOIN :bin_table b ON (b.pg, b.os, b.name) = (s.pg, s.os, s.name)
LEFT JOIN pgext.repository r ON r.id = b.repo
LEFT JOIN versions v ON v.ver = b.ver AND v.type = r.type
ORDER BY s.pg, s.os, s.pkg, v.sort_key DESC NULLS LAST,
         (upper(r.org) = s.supplier) DESC NULLS LAST,
         position('pgnf' in r.id) > 0, r.id COLLATE "C", b.version COLLATE "C";

-- conflict with other extension, hide in list
UPDATE :pkg_table SET hide = true WHERE pkg IN ('hydra', 'duckdb_fdw');

-- too big, non-free, heavy extensions
UPDATE :pkg_table SET hide = true WHERE pkg IN ('plr', 'fbsql', 'informix_fdw', 'oracle_fdw', 'db2_fdw', 'pg_utl_smtp', 'pg_strom', 'repmgr', 'pgpool', 'pgagent', 'dbt2', 'pgml', 'pljava', 'rdkit', 'jdbc_fdw', 'odbc_fdw', 'db_fdw', 'pg_statviz');

-- HDFS needs Java; OneSparse pulls in GraphBLAS and its runtime compiler.
-- Keep individual aliases available, but leave both out of default groups.
UPDATE :pkg_table SET hide = true WHERE pkg IN ('hdfs_fdw', 'one_sparse');

-- Keep these packages with third-party dependencies opt-in on every platform.
UPDATE :pkg_table SET hide = true WHERE pkg IN (
    'faker', 'firebird_fdw', 'mysql_fdw', 'omnigres', 'pg_snakeoil',
    'pgbson', 'pgpdf', 'pgroonga', 'pgrouting', 'plphp', 'plruby'
);

-- exclude due to no license
UPDATE :pkg_table SET hide = true WHERE pkg in (SELECT pkg FROM pgext.extension WHERE license = 'Unknown');

-- temporary unavailable
UPDATE :pkg_table SET hide = true WHERE pkg = 'ogr_fdw' and os in ('d12.x86_64', 'd12.aarch64', 'd13.x86_64', 'd13.aarch64', 'u24.x86_64', 'u24.aarch64', 'u26.x86_64', 'u26.aarch64');

-- kernel-specific packages stay out of vanilla PostgreSQL package groups
UPDATE :pkg_table SET hide = true WHERE pkg IN (SELECT distinct pkg FROM pgext.extension WHERE tags @> '{fork}');
-- END PGEXT MATRIX
$matrix$, ':pkg_table', 'pgext.pkg'), ':bin_table', 'pgext.bin');
    IF NOT EXISTS (SELECT FROM pgext.pkg) THEN
        RAISE EXCEPTION 'Refusing to publish an empty package matrix';
    END IF;
    UPDATE pgext.status SET recap_time = greatest(clock_timestamp(),
        parse_time + interval '1 microsecond', recap_time + interval '1 microsecond')
    WHERE id = 0;
END
$recap$;
