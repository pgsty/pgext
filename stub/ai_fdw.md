## Usage

Sources:

- [README.md](https://github.com/alexsis71/postgresql-openai-release/blob/bbd68cfcd03381b9d093792f265814f7cf85016b/README.md)
- [extension/ai_fdw.control](https://github.com/alexsis71/postgresql-openai-release/blob/bbd68cfcd03381b9d093792f265814f7cf85016b/extension/ai_fdw.control)
- [LICENSE](https://github.com/alexsis71/postgresql-openai-release/blob/bbd68cfcd03381b9d093792f265814f7cf85016b/LICENSE)
- [extension/ai_fdw--0.2.0.sql](https://github.com/alexsis71/postgresql-openai-release/blob/bbd68cfcd03381b9d093792f265814f7cf85016b/extension/ai_fdw--0.2.0.sql)
- [extension/postgresql_openai--0.4.7.sql](https://github.com/alexsis71/postgresql-openai-release/blob/bbd68cfcd03381b9d093792f265814f7cf85016b/extension/postgresql_openai--0.4.7.sql)
- [docs/compatibility.md](https://github.com/alexsis71/postgresql-openai-release/blob/bbd68cfcd03381b9d093792f265814f7cf85016b/docs/compatibility.md)
- [docs/security_model.md](https://github.com/alexsis71/postgresql-openai-release/blob/bbd68cfcd03381b9d093792f265814f7cf85016b/docs/security_model.md)
- [docs/structured_query.md](https://github.com/alexsis71/postgresql-openai-release/blob/bbd68cfcd03381b9d093792f265814f7cf85016b/docs/structured_query.md)

`ai_fdw` 0.2.0 supplies the native transport and foreign-data interfaces used by `postgresql_openai`. Objects use the fixed `ai_fdw` schema. Foreign tables are read-only and scan serially.

### Enable and Authorize

The reviewed source builds cover PostgreSQL 17–19 on Linux. Install matching native libraries and SQL files as an administrator. The family depends on `http`; `ai_fdw.so` and libcurl are mandatory. No preload is documented.

```sql
CREATE EXTENSION ai_fdw CASCADE;
CREATE EXTENSION postgresql_openai;
SELECT extname, extversion FROM pg_extension
WHERE extname IN ('ai_fdw', 'postgresql_openai') ORDER BY extname;
```

Configure FOREIGN SERVER destinations and USER MAPPING credentials before model calls. Callers require server USAGE, an authorized mapping and the SQL interface privileges. Secret bindings also restrict endpoints and allowed roles; redirects are rejected.

### Transport and Query Boundaries

The declared server fixes `base_url`; request parameters cannot replace the destination. `ai_fdw.bind_secret` binds a stored secret to its server and endpoint. An empty role allowlist grants no access. A failed personal mapping does not fall back to public credentials; public mappings need `allow_public_mapping=true`.

Model extraction is materialized per Foreign Scan node. Reusing a relation in separate nodes may make independent requests and return different results. Semantic extraction requires the companion extension, authorized source documents and a read-write transaction. Transaction rollback cannot undo external calls. Network egress policy remains an operator responsibility.
