-- Explicit upgrade for standalone catalogs with v1.8.0 Universe identities.
-- Run with psql -X -v ON_ERROR_STOP=1 against the verified target.
BEGIN;
SET LOCAL lock_timeout = '5s';
SET LOCAL search_path = pg_catalog, pg_temp;
LOCK TABLE pgext.universe IN SHARE ROW EXCLUSIVE MODE;

CREATE TEMP TABLE pgext_id_promotion (
    name text PRIMARY KEY, old_id integer UNIQUE NOT NULL, new_id integer UNIQUE NOT NULL
) ON COMMIT DROP;
INSERT INTO pgext_id_promotion VALUES
    ('pgq_node',         101121, 2655),
    ('iban',             100301, 3685),
    ('postcode',         100275, 3815),
    ('pg_promise_guard', 101855, 5310),
    ('pg_plan_guard',    101863, 6100);

DO $promote$
DECLARE
    mismatch text;
    relation regclass;
    constraint_name text;
BEGIN
    IF to_regclass('pgext.extension') IS NOT NULL THEN
        LOCK TABLE pgext.extension IN SHARE MODE;
        SELECT m.name INTO mismatch FROM pgext_id_promotion m JOIN pgext.extension e
          ON (e.name = m.name OR e.id IN (m.old_id, m.new_id))
         AND (e.name, e.id) <> (m.name, m.new_id) LIMIT 1;
        IF FOUND THEN RAISE EXCEPTION 'Unexpected packaged catalog identity for %', mismatch; END IF;
    END IF;
    IF to_regclass('pgext.doc') IS NOT NULL THEN
        LOCK TABLE pgext.doc IN SHARE ROW EXCLUSIVE MODE;
    END IF;
    IF to_regclass('pgext.gh_repo') IS NOT NULL THEN
        LOCK TABLE pgext.gh_repo IN SHARE ROW EXCLUSIVE MODE;
    END IF;

    SELECT m.name INTO mismatch FROM pgext_id_promotion m
    WHERE NOT EXISTS (SELECT FROM pgext.universe u WHERE u.name = m.name AND u.id IN (m.old_id, m.new_id))
       OR EXISTS (SELECT FROM pgext.universe u WHERE u.id IN (m.old_id, m.new_id) AND u.name <> m.name)
    LIMIT 1;
    IF FOUND THEN RAISE EXCEPTION 'Unexpected or missing Universe identity for %', mismatch; END IF;

    IF to_regclass('pgext.doc') IS NOT NULL THEN
        SELECT m.name INTO mismatch FROM pgext_id_promotion m JOIN pgext.doc d
          ON (d.ext = m.name) <> (d.id IN (m.old_id, m.new_id)) LIMIT 1;
        IF FOUND THEN RAISE EXCEPTION 'Unexpected document identity for %', mismatch; END IF;
    END IF;

    -- Reject ID foreign keys before an ON UPDATE action can alter a consumer.
    -- Name-only references, including the Universe family FK, are unaffected.
    FOREACH relation IN ARRAY ARRAY['pgext.universe'::regclass, to_regclass('pgext.doc')] LOOP
        IF relation IS NULL THEN CONTINUE; END IF;
        SELECT format('%s.%I', c.conrelid::regclass, c.conname) INTO constraint_name
        FROM pg_constraint c JOIN pg_attribute a ON a.attrelid = relation AND a.attname = 'id'
        WHERE c.contype = 'f' AND (
            (c.confrelid = relation AND a.attnum = ANY(c.confkey)) OR
            (c.conrelid = relation AND a.attnum = ANY(c.conkey))) LIMIT 1;
        IF FOUND THEN RAISE EXCEPTION 'Review ID foreign key % before promotion', constraint_name; END IF;
    END LOOP;

    IF to_regclass('pgext.gh_repo') IS NOT NULL THEN
        -- IDs and names are sorted independently in the repository cache.
        SELECT m.name INTO mismatch FROM pgext.gh_repo g CROSS JOIN pgext_id_promotion m
        WHERE (m.name = ANY(g.extension_names) OR g.extension_ids && ARRAY[m.old_id, m.new_id])
          AND (NOT m.name = ANY(g.extension_names) OR
               (SELECT count(*) FROM unnest(g.extension_ids) id WHERE id IN (m.old_id, m.new_id)) <> 1)
        LIMIT 1;
        IF FOUND THEN RAISE EXCEPTION 'Unexpected GitHub cache membership for %', mismatch; END IF;
        UPDATE pgext.gh_repo g SET extension_ids = ARRAY(
            SELECT coalesce(m.new_id, id) FROM unnest(g.extension_ids) id
            LEFT JOIN pgext_id_promotion m ON m.old_id = id ORDER BY 1)
        WHERE EXISTS (SELECT FROM pgext_id_promotion m WHERE m.old_id = ANY(g.extension_ids));
    END IF;

    UPDATE pgext.universe u SET id = m.new_id FROM pgext_id_promotion m WHERE u.id = m.old_id;
    IF to_regclass('pgext.doc') IS NOT NULL THEN
        UPDATE pgext.doc d SET id = m.new_id FROM pgext_id_promotion m WHERE d.id = m.old_id;
    END IF;
END
$promote$;

\ir universe-sequence.sql
COMMIT;
