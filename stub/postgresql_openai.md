## Usage

Sources:

- [README.md](https://github.com/alexsis71/postgresql-openai-release/blob/bbd68cfcd03381b9d093792f265814f7cf85016b/README.md)
- [extension/postgresql_openai.control](https://github.com/alexsis71/postgresql-openai-release/blob/bbd68cfcd03381b9d093792f265814f7cf85016b/extension/postgresql_openai.control)
- [LICENSE](https://github.com/alexsis71/postgresql-openai-release/blob/bbd68cfcd03381b9d093792f265814f7cf85016b/LICENSE)
- [extension/ai_fdw--0.2.0.sql](https://github.com/alexsis71/postgresql-openai-release/blob/bbd68cfcd03381b9d093792f265814f7cf85016b/extension/ai_fdw--0.2.0.sql)
- [extension/postgresql_openai--0.4.7.sql](https://github.com/alexsis71/postgresql-openai-release/blob/bbd68cfcd03381b9d093792f265814f7cf85016b/extension/postgresql_openai--0.4.7.sql)
- [docs/compatibility.md](https://github.com/alexsis71/postgresql-openai-release/blob/bbd68cfcd03381b9d093792f265814f7cf85016b/docs/compatibility.md)
- [docs/security_model.md](https://github.com/alexsis71/postgresql-openai-release/blob/bbd68cfcd03381b9d093792f265814f7cf85016b/docs/security_model.md)
- [docs/structured_query.md](https://github.com/alexsis71/postgresql-openai-release/blob/bbd68cfcd03381b9d093792f265814f7cf85016b/docs/structured_query.md)

`postgresql_openai` 0.4.7 provides model profiles, document knowledge and Structured Query interfaces in the fixed `ai` schema. It relies on `ai_fdw` 0.2.0 for transport.

### Enable and Configure

The reviewed source builds cover PostgreSQL 17–19 on Linux. Install matching native libraries and SQL files as an administrator. The family depends on `http`; `ai_fdw.so` and libcurl are mandatory. No preload is documented.

```sql
CREATE EXTENSION ai_fdw CASCADE;
CREATE EXTENSION postgresql_openai;
SELECT extname, extversion FROM pg_extension
WHERE extname IN ('ai_fdw', 'postgresql_openai') ORDER BY extname;
```

Configure FOREIGN SERVER destinations and USER MAPPING credentials before model calls. Callers require server USAGE, an authorized mapping and the SQL interface privileges. Secret bindings also restrict endpoints and allowed roles; redirects are rejected.

### Extract Structured Rows

After loading authorized documents and configuring a profile, call `ai.llm_query_cursor(p_instruction,p_document_ids,p_profile,p_skill)` within a transaction and fetch the returned cursor. `ai.llm_query` instead returns records and requires a JSON schema plus an exactly matching SQL column definition list. Semantic foreign tables expose the same engine as a relation.

Document access follows ownership or reader membership plus column SELECT privileges. Structured Query needs a read-write transaction and returns SQLSTATE `25006` before an external call in read-only mode. The journal in `ai.llm_query_run` commits or rolls back with the transaction; external requests do not.

Model output is checked for structure and types, not factual truth. Limits include 32 columns, 1,000 rows and 1 MiB of structured response. Separate Foreign Scan nodes may issue separate requests. Review generated SQL and independent verification evidence before applying managed changes.
