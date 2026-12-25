-- Used by pgext schema inside its upgrade transaction. These 59 unpackaged
-- entries shared 17 ambiguous package names in v1.9.2 through v1.11.2.
-- Only migrate exact legacy identities in groups that still have multiple
-- leads. Local edits to other fields, IDs and document bodies are preserved.
DO $upgrade$
DECLARE
    mapping record;
BEGIN
    IF NOT EXISTS (SELECT FROM pg_constraint
                   WHERE conrelid = 'pgext.universe'::regclass
                     AND conname = 'universe_lead_ext_fkey') THEN
        RETURN;
    END IF;
    IF to_regclass('pgext.doc') IS NOT NULL THEN
        LOCK TABLE pgext.doc IN SHARE ROW EXCLUSIVE MODE;
    END IF;

    FOR mapping IN
        WITH legacy(id, name, pkg, lead_ext, new_pkg, new_lead) AS (
            VALUES
                (100173, 'audit', 'pg_audit', 'audit', 'pg_audit_ttfkam', 'audit'),
                (101418, 'json_enhancements_with_hstore', 'json_enhancements', 'json_enhancements_with_hstore', 'json_enhancements', 'json_enhancements_no_hstore'),
                (101446, 'lukasiewicz_logic', 'fuzzy_logic', 'lukasiewicz_logic', 'fuzzy_logic', 'godel_logic'),
                (101512, 'pg_acl', 'pg_acl', 'pg_acl', 'pg_acl_decibel', 'pg_acl'),
                (101517, 'pg_base62', 'pg_base62', 'pg_base62', 'pg_base62_bkircher', 'pg_base62'),
                (101519, 'pg_biscuit', 'pg_biscuit', 'pg_biscuit', 'pg_biscuit_legacy', 'pg_biscuit'),
                (101567, 'pg_kafka', 'pg_kafka', 'pg_kafka', 'pg_kafka_ivanyu', 'pg_kafka'),
                (101618, 'pg_semver', 'pg_semver', 'pg_semver', 'pg_semver_eendroroy', 'pg_semver'),
                (101655, 'pgai', 'pgai', 'pgai', 'pgai_forecast', 'pgai'),
                (101699, 'pgvector', 'pgvector', 'pgvector', 'rxpgvector', 'pgvector'),
                (101732, 'product_logic', 'fuzzy_logic', 'product_logic', 'fuzzy_logic', 'godel_logic'),
                (101806, 'test_factory_pgtap', 'test_factory', 'test_factory_pgtap', 'test_factory', 'test_factory'),
                (101809, 'tg_sanity_tap', 'tg_sanity', 'tg_sanity_tap', 'tg_sanity', 'tg_sanity'),
                (101828, 'veil2_demo', 'veil2', 'veil2_demo', 'veil2', 'veil2'),
                (101829, 'veil2_minimal_demo', 'veil2', 'veil2_minimal_demo', 'veil2', 'veil2'),
                (102050, 'polar_audit', 'polardb', 'polar_audit', 'polardb', 'polar_vfs'),
                (102060, 'alohadb_columnar', 'alohadb', 'alohadb_columnar', 'alohadb', 'alohadb_jsonschema'),
                (102064, 'alohadb_cache', 'alohadb', 'alohadb_cache', 'alohadb', 'alohadb_jsonschema'),
                (102131, 'snowid', 'pg_snowid', 'snowid', 'snowid', 'snowid'),
                (102203, 'alohadb_search', 'alohadb', 'alohadb_search', 'alohadb', 'alohadb_jsonschema'),
                (102209, 'alohadb_temporal', 'alohadb', 'alohadb_temporal', 'alohadb', 'alohadb_jsonschema'),
                (102216, 'pulse_core', 'pg_pulse', 'pulse_core', 'pulse_core', 'pulse_core'),
                (102330, 'alohadb_graphql', 'alohadb', 'alohadb_graphql', 'alohadb', 'alohadb_jsonschema'),
                (102379, 'pg_contagg', 'alohadb', 'pg_vector', 'alohadb', 'alohadb_jsonschema'),
                (102380, 'pg_cdc_arrow', 'alohadb', 'pg_vector', 'alohadb', 'alohadb_jsonschema'),
                (102381, 'pg_chart', 'alohadb', 'pg_vector', 'alohadb', 'alohadb_jsonschema'),
                (102382, 'pg_codefs', 'alohadb', 'pg_vector', 'alohadb', 'alohadb_jsonschema'),
                (102383, 'pg_context', 'alohadb', 'pg_vector', 'alohadb', 'alohadb_jsonschema'),
                (102384, 'pg_embeddings', 'alohadb', 'pg_vector', 'alohadb', 'alohadb_jsonschema'),
                (102385, 'pg_geo', 'alohadb', 'pg_vector', 'alohadb', 'alohadb_jsonschema'),
                (102386, 'pg_graph', 'alohadb', 'pg_vector', 'alohadb', 'alohadb_jsonschema'),
                (102387, 'pg_inference', 'alohadb', 'pg_vector', 'alohadb', 'alohadb_jsonschema'),
                (102388, 'pg_intent', 'alohadb', 'pg_vector', 'alohadb', 'alohadb_jsonschema'),
                (102389, 'pg_learned_stats', 'alohadb', 'pg_vector', 'alohadb', 'alohadb_jsonschema'),
                (102390, 'pg_measure', 'alohadb', 'pg_vector', 'alohadb', 'alohadb_jsonschema'),
                (102391, 'pg_model_registry', 'alohadb', 'pg_vector', 'alohadb', 'alohadb_jsonschema'),
                (102392, 'pg_ndarray', 'alohadb', 'pg_vector', 'alohadb', 'alohadb_jsonschema'),
                (102393, 'pg_nosql', 'alohadb', 'pg_vector', 'alohadb', 'alohadb_jsonschema'),
                (102394, 'pg_objectstore', 'alohadb', 'pg_vector', 'alohadb', 'alohadb_jsonschema'),
                (102395, 'pg_ontology', 'alohadb', 'pg_vector', 'alohadb', 'alohadb_jsonschema'),
                (102396, 'pg_compat19', 'alohadb', 'pg_vector', 'alohadb', 'alohadb_jsonschema'),
                (102397, 'pg_pipeline', 'alohadb', 'pg_vector', 'alohadb', 'alohadb_jsonschema'),
                (102398, 'pg_python', 'alohadb', 'pg_vector', 'alohadb', 'alohadb_jsonschema'),
                (102399, 'pg_ratelimit', 'alohadb', 'pg_vector', 'alohadb', 'alohadb_jsonschema'),
                (102400, 'pg_realtime', 'alohadb', 'pg_vector', 'alohadb', 'alohadb_jsonschema'),
                (102401, 'pg_remote_config', 'alohadb', 'pg_vector', 'alohadb', 'alohadb_jsonschema'),
                (102402, 'pg_restapi', 'alohadb', 'pg_vector', 'alohadb', 'alohadb_jsonschema'),
                (102403, 'pg_tiering', 'alohadb', 'pg_vector', 'alohadb', 'alohadb_jsonschema'),
                (102404, 'pg_tsfunc', 'alohadb', 'pg_vector', 'alohadb', 'alohadb_jsonschema'),
                (102405, 'pg_unified', 'alohadb', 'pg_vector', 'alohadb', 'alohadb_jsonschema'),
                (102406, 'pg_vector', 'alohadb', 'pg_vector', 'alohadb', 'alohadb_jsonschema'),
                (102460, 'pg_agenttrace', 'alohadb', 'pg_vector', 'alohadb', 'alohadb_jsonschema'),
                (102461, 'pg_agentmem', 'alohadb', 'pg_vector', 'alohadb', 'alohadb_jsonschema'),
                (102462, 'pg_lineage', 'alohadb', 'pg_vector', 'alohadb', 'alohadb_jsonschema'),
                (102463, 'pg_http', 'alohadb', 'pg_vector', 'alohadb', 'alohadb_jsonschema'),
                (102470, 'pg_auth', 'alohadb', 'pg_vector', 'alohadb', 'alohadb_jsonschema'),
                (102471, 'pg_storage', 'alohadb', 'pg_vector', 'alohadb', 'alohadb_jsonschema'),
                (102491, 'pg_js', 'alohadb', 'pg_vector', 'alohadb', 'alohadb_jsonschema'),
                (102492, 'pg_postquantum', 'alohadb', 'pg_vector', 'alohadb', 'alohadb_jsonschema')
        )
        SELECT l.*
        FROM legacy l
        JOIN pgext.universe u USING (id, name, pkg, lead_ext)
        WHERE NOT u.packaged AND EXISTS (
            SELECT FROM pgext.universe sibling
            WHERE sibling.pkg = u.pkg AND sibling.lead_ext <> u.lead_ext
        )
    LOOP
        UPDATE pgext.universe
        SET pkg = mapping.new_pkg, lead_ext = mapping.new_lead
        WHERE id = mapping.id;

        IF mapping.pkg <> mapping.new_pkg AND to_regclass('pgext.doc') IS NOT NULL THEN
            IF EXISTS (SELECT FROM pgext.doc d
                       WHERE (d.id = mapping.id OR d.ext = mapping.name)
                         AND (d.id <> mapping.id OR d.ext <> mapping.name
                              OR d.pkg NOT IN (mapping.pkg, mapping.new_pkg))) THEN
                RAISE EXCEPTION 'Unexpected document identity for %', mapping.name;
            END IF;
            UPDATE pgext.doc SET pkg = mapping.new_pkg
            WHERE id = mapping.id AND ext = mapping.name AND pkg = mapping.pkg;
        END IF;
    END LOOP;
END
$upgrade$;

-- Drain deferred self-references before replacing the legacy foreign key.
SET CONSTRAINTS ALL IMMEDIATE;
