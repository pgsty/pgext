## Usage

Sources:

- [README.md](https://github.com/masajiro/pg-ngt/blob/256a9d609e7811355036aa2d9d09da122619a7fc/README.md)
- [pg_ngt.control](https://github.com/masajiro/pg-ngt/blob/256a9d609e7811355036aa2d9d09da122619a7fc/pg_ngt.control)
- [LICENSE](https://github.com/masajiro/pg-ngt/blob/256a9d609e7811355036aa2d9d09da122619a7fc/LICENSE)
- [sql/pg_ngt--0.1.0.sql](https://github.com/masajiro/pg-ngt/blob/256a9d609e7811355036aa2d9d09da122619a7fc/sql/pg_ngt--0.1.0.sql)

`pg_ngt` 0.1.0 adds NGT indexes to the `vector` type on PostgreSQL 18. It is experimental and has no comprehensive crash, replication or backup guarantee.

### Enable and Search

An administrator installs the native library and required extension. No preload is needed.

```sql
CREATE EXTENSION vector;
CREATE EXTENSION pg_ngt;
CREATE TABLE ngt_items (id bigint PRIMARY KEY, embedding vector(3));
INSERT INTO ngt_items VALUES (1, '[1,2,3]'), (2, '[1,2,4]');
CREATE INDEX ON ngt_items USING ngt (embedding vector_l2_ops);
SELECT id FROM ngt_items ORDER BY embedding <-> '[1,2,3]' LIMIT 2;
```

Use `vector_l2_ops` with `<->`, `vector_cosine_ops` with `<=>`, or `vector_l1_ops` with `<+>`. The index accepts 1–2,000 dimensions. Candidate limits and filters can return fewer rows than requested. Zero-norm vectors are unsuitable for cosine search.

### Settings and Maintenance

`ngt.search_candidates`, `ngt.epsilon` and `ngt.max_candidates` control the search. `ngt.cache_entries` limits cached graphs, but graph memory is per connection and is not bounded by `work_mem`.

`ngt_publish_snapshot(regclass)` lets an authorized index owner persist a graph for later sessions. `ngt_cache_stats()` is restricted by default; `ngt_clear_cache()` clears the current session. Only persistent heap tables are supported. Concurrent or parallel builds, standby scans and temporary or unlogged tables are unsupported. VACUUM does not reclaim index space; use REINDEX.
