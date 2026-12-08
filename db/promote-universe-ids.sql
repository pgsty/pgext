-- Explicit upgrade for standalone catalogs with v1.8.0 Universe identities.
-- Run with psql -X -v ON_ERROR_STOP=1 against the verified target.
BEGIN;
SET LOCAL lock_timeout = '5s';
SET LOCAL search_path = pg_catalog, pg_temp;
LOCK TABLE pgext.universe IN SHARE ROW EXCLUSIVE MODE;

CREATE TEMP TABLE pgext_id_promotion (
    name text PRIMARY KEY, old_id integer UNIQUE NOT NULL, new_id integer UNIQUE NOT NULL,
    universe_only boolean NOT NULL DEFAULT false
) ON COMMIT DROP;
INSERT INTO pgext_id_promotion (name, old_id, new_id) VALUES
    ('pgq_node',         101121, 2655),
    ('iban',             100301, 3685),
    ('postcode',         100275, 3815),
    ('pg_promise_guard', 101855, 5310),
    ('pg_plan_guard',    101863, 6100);

\ir apply-universe-ids.sql
COMMIT;
