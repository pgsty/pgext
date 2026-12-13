-- Promote three existing Universe identities before loading the v1.11.0 catalog.
-- Run with psql -X -v ON_ERROR_STOP=1 against the verified standalone database.
BEGIN;
SET LOCAL lock_timeout = '5s';
SET LOCAL search_path = pg_catalog, pg_temp;
LOCK TABLE pgext.universe IN SHARE ROW EXCLUSIVE MODE;

CREATE TEMP TABLE pgext_id_promotion (
    name text PRIMARY KEY, old_id integer UNIQUE NOT NULL, new_id integer UNIQUE NOT NULL,
    universe_only boolean NOT NULL DEFAULT false
) ON COMMIT DROP;
INSERT INTO pgext_id_promotion (name, old_id, new_id) VALUES
    ('bm25_native',  102155, 2195),
    ('pg_lock_tree', 102286, 5320),
    ('aiven_extras', 100950, 7015);

\ir apply-universe-ids.sql
COMMIT;
