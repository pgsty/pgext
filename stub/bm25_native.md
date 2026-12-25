## Usage

Sources:

- [1.1.0 upgrade notes](https://github.com/pgexperts/pgx-bm25/releases/tag/v1.1.0)
- [README.md](https://github.com/pgexperts/pgx-bm25/blob/v1.1.0/README.md)
- [bm25_native--1.0.sql](https://github.com/pgexperts/pgx-bm25/blob/v1.1.0/bm25_native--1.0.sql)
- [Makefile](https://github.com/pgexperts/pgx-bm25/blob/v1.1.0/Makefile)
- [bm25_native.control](https://github.com/pgexperts/pgx-bm25/blob/v1.1.0/bm25_native.control)

`bm25_native` supplies a native full-text index with BM25 ranking, stored in PostgreSQL index pages and maintained through normal WAL and vacuum machinery. Release v1.1.0 installs SQL extension version 1.0 on PostgreSQL 17–19.

Version 1.1.0 adds `tokenizer = 'cjk'` for Chinese, Japanese and Korean bigrams. It changes the on-disk format and the standard tokenizer. Install the new library on every node, then run `REINDEX` on **every existing** `bm25_native` index before resuming normal reads and writes. The SQL version stays at 1.0.

### Core Workflow

```sql
CREATE EXTENSION bm25_native;
CREATE TABLE bm25_demo (id integer PRIMARY KEY, body text);
INSERT INTO bm25_demo VALUES (1, 'quick fox'), (2, 'quiet database');
CREATE INDEX ON bm25_demo USING bm25_native (body);
SELECT id, bm25_score(ctid) AS score
FROM bm25_demo
WHERE body @@@ 'quick fox'
ORDER BY body &@@ 'quick fox'
LIMIT 10;
```

### Operational Boundaries

Pair `@@@` matching with `&@@` ordering for indexed top-k search. Ordering alone does not produce a useful ranked index scan. `bm25_score` reads the current ranked scan; use its query-qualified form, and table identity when required, if several ranked scans or partition children can be involved. The JSONB query builders include `bm25_term`, `bm25_boolean`, `bm25_phrase`, `bm25_wildcard` and `bm25_boost`. Multi-column index matching can differ from applying the operator as a scalar filter, including under row security; unsupported scoped or phrase filters raise an error. Installation requires a superuser and the extension cannot be relocated. Follow the versioned format-compatibility and maintenance instructions before upgrading indexes.
