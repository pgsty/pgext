-- PolarDB components keep their new Universe IDs and remain outside the packaged baseline.
BEGIN;
SET LOCAL lock_timeout = '5s';
SET LOCAL search_path = pg_catalog, pg_temp;
LOCK TABLE pgext.universe IN SHARE ROW EXCLUSIVE MODE;

CREATE TEMP TABLE pgext_id_promotion (
    name text PRIMARY KEY, old_id integer UNIQUE NOT NULL, new_id integer UNIQUE NOT NULL,
    universe_only boolean NOT NULL DEFAULT false
) ON COMMIT DROP;
INSERT INTO pgext_id_promotion VALUES
    ('pase',            101039, 1985, true),
    ('polar_vfs',       101726, 2911, true),
    ('varbitx',         101197, 4685, true),
    ('pg_cron_preload', 102133, 5816, true);

\ir apply-universe-ids.sql
COMMENT ON COLUMN pgext.universe.packaged IS 'Whether this extension belongs to the curated pgext.extension packaged catalog.';
COMMIT;
