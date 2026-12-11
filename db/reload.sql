-- update pgext.pkg with state/hide mark
SET search_path TO pgext,public;

-- 'step 1/5: truncate pgext.pkg ...';
TRUNCATE pgext.pkg;

-- 'step 2/5: init pgext.pkg combinations ...';
-- Invalid extension/PG/OS combinations start as N/A. A real package found in
-- the repository metadata is authoritative and is promoted to AVAIL in step 5.
INSERT INTO pgext.pkg (pg,os,name,pkg,ext,state)
SELECT pg,os,CASE os.os_type
                 WHEN 'rpm' THEN replace(replace(ext.rpm_pkg, '*', ''), '$v', pg::text)
                 WHEN 'deb' THEN replace(replace(ext.deb_pkg, '*', ''), '$v', pg::text) ELSE NULL END AS name,
       ext.pkg,ext.name,
       CASE
           WHEN os.os_code = 'el8' AND pg.pg >= 19 THEN 'N/A'
           WHEN NOT coalesce(ext.pg_ver, ARRAY[]::text[]) @> ARRAY[pg.pg::text] THEN 'N/A'
           WHEN os.os_type = 'rpm' AND coalesce(ext.rpm_repo, '') = '' THEN 'N/A'
           WHEN os.os_type = 'deb' AND coalesce(ext.deb_repo, '') = '' THEN 'N/A'
           WHEN coalesce(ext.extra->'os_exclude', '[]'::jsonb) ? os.os THEN 'N/A'
           WHEN coalesce(ext.tags, ARRAY[]::text[]) @> ARRAY['fork'] THEN 'N/A'
           ELSE 'MISS'
       END::pgext.pkg_state AS state
FROM (SELECT DISTINCT ON (pkg) * FROM pgext.extension WHERE lead AND NOT contrib ORDER BY pkg,id) ext,
     (SELECT * FROM pgext.os WHERE active) os,
     (SELECT * FROM pgext.pg WHERE active) pg;
-- special case handling
UPDATE pgext.pkg SET name = (regexp_split_to_array(name, ' '))[1] WHERE pkg = 'postgis' AND position(' ' in name) > 0;
UPDATE pgext.pkg SET name = (regexp_split_to_array(name, ' '))[1] WHERE pkg = 'pgrouting' AND position(' ' in name) > 0;

-- 'step 3/5: update pgext.pkg package count';
UPDATE pgext.pkg SET count = (SELECT COUNT(*) FROM pgext.bin b WHERE b.pg = pkg.pg AND b.os = pkg.os AND b.name = pkg.name);

-- 'step 4/5: update pgext.pkg org and version ...';
-- PGDG non-free packages are hidden by default, but TimescaleDB remains in the
-- default extension groups even when its newest RPM comes from PGNF.
-- Multiple repositories can carry the same version and revision. Prefer the
-- catalog supplier for that format when raw package versions compare equal.
ANALYZE pgext.pkg;
WITH selected AS (
    SELECT DISTINCT ON (s.pg, s.os, s.pkg)
           s.pg, s.os, s.pkg, r.org, b.version, position('pgnf' in r.id) > 0 AS hide
    FROM pgext.pkg AS s
    JOIN pgext.extension e ON e.name = s.ext
    JOIN pgext.bin b ON (b.pg, b.os, b.name) = (s.pg, s.os, s.name)
    JOIN pgext.repository r ON r.id = b.repo
    ORDER BY s.pg, s.os, s.pkg, b.ver::pgext.version USING OPERATOR (pgext.>) NULLS LAST,
             (upper(r.org) = CASE r.type WHEN 'rpm' THEN e.rpm_repo WHEN 'deb' THEN e.deb_repo END) DESC NULLS LAST,
             hide, r.id COLLATE "C", b.version COLLATE "C"
)
UPDATE pgext.pkg AS p SET org = sub.org, version = sub.version,
    hide = (sub.hide AND p.pkg <> 'timescaledb')
FROM selected AS sub
WHERE (p.pg, p.os, p.pkg) = (sub.pg, sub.os, sub.pkg);

-- 'step 5/5: update pgext.pkg state ...';
UPDATE pgext.pkg SET state = 'AVAIL' WHERE count > 0;

-- conflict with other extension, hide in list
UPDATE pgext.pkg SET hide = true WHERE pkg IN ('hydra', 'duckdb_fdw');

-- too big, non-free, heavy extensions
UPDATE pgext.pkg SET hide = true WHERE pkg IN ('plr', 'fbsql', 'informix_fdw', 'oracle_fdw', 'db2_fdw', 'pg_utl_smtp', 'pg_strom', 'repmgr', 'pgpool', 'pgagent', 'dbt2', 'pgml', 'pljava', 'rdkit', 'jdbc_fdw', 'odbc_fdw', 'db_fdw', 'pg_statviz');

-- HDFS needs Java; OneSparse pulls in GraphBLAS and its runtime compiler.
-- Keep individual aliases available, but leave both out of default groups.
UPDATE pgext.pkg SET hide = true WHERE pkg IN ('hdfs_fdw', 'one_sparse');

-- Keep these packages with third-party dependencies opt-in on every platform.
UPDATE pgext.pkg SET hide = true WHERE pkg IN (
    'faker', 'firebird_fdw', 'mysql_fdw', 'omnigres', 'pg_snakeoil',
    'pgbson', 'pgpdf', 'pgroonga', 'pgrouting', 'plphp', 'plruby'
);

-- exclude due to no license
UPDATE pgext.pkg SET hide = true WHERE pkg in (SELECT pkg FROM pgext.extension WHERE license = 'Unknown');

-- temporary unavailable
UPDATE pgext.pkg SET hide = true WHERE pkg = 'ogr_fdw' and os in ('d12.x86_64', 'd12.aarch64', 'd13.x86_64', 'd13.aarch64', 'u24.x86_64', 'u24.aarch64', 'u26.x86_64', 'u26.aarch64');

-- kernel-specific packages stay out of vanilla PostgreSQL package groups
UPDATE pgext.pkg SET hide = true WHERE pkg IN (SELECT distinct pkg FROM pgext.extension WHERE tags @> '{fork}');

-- 'pgext.refresh_pkg complete';
UPDATE pgext.status SET recap_time = now();
