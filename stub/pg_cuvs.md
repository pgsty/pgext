## Usage

Sources:

- [README.md](https://github.com/pg-cuvs/pg_cuvs/blob/20a80ed1ad7f18653fd35b912f233e85555e28d3/README.md)
- [pg_cuvs.control](https://github.com/pg-cuvs/pg_cuvs/blob/20a80ed1ad7f18653fd35b912f233e85555e28d3/pg_cuvs.control)
- [pg_cuvs--0.9.4--0.9.5.sql](https://github.com/pg-cuvs/pg_cuvs/blob/20a80ed1ad7f18653fd35b912f233e85555e28d3/sql/pg_cuvs--0.9.4--0.9.5.sql)
- [v0.9.5 release](https://github.com/pg-cuvs/pg_cuvs/releases/tag/v0.9.5)
- [README.md](https://github.com/pg-cuvs/pg_cuvs/blob/b5244bfac791ada4e94cf9bc9e83ac8450d59ae7/README.md)
- [pg_cuvs.control](https://github.com/pg-cuvs/pg_cuvs/blob/b5244bfac791ada4e94cf9bc9e83ac8450d59ae7/pg_cuvs.control)
- [CHANGELOG.md](https://github.com/pg-cuvs/pg_cuvs/blob/b5244bfac791ada4e94cf9bc9e83ac8450d59ae7/CHANGELOG.md)

`pg_cuvs` 0.9.5 integrates NVIDIA cuVS GPU vector search and GPU-assisted pgvector HNSW construction. The documented runtime is Linux/PostgreSQL16 with a matching GPU daemon, CUDA/cuVS stack and vector extension. Validate device memory and recall for the actual workload.

### Enable and Query

Install matching module and daemon binaries, append pg_cuvs to the preload list and restart PostgreSQL. Create the extensions, then build an index on an existing vector column:

```sql
CREATE EXTENSION IF NOT EXISTS vector;
CREATE EXTENSION pg_cuvs;
CREATE TABLE cuvs_items (id bigint PRIMARY KEY, embedding vector(3));
INSERT INTO cuvs_items VALUES (1, '[1,0,0]'), (2, '[0,1,0]');
CREATE INDEX cuvs_items_idx ON cuvs_items USING cagra (embedding vector_l2_ops);
EXPLAIN SELECT id FROM cuvs_items ORDER BY embedding <-> '[1,0,0]' LIMIT 2;
```

The cagra and ivfpq methods are approximate; flat is exhaustive GPU search. pg_cuvs_hnsw builds on GPU and serves pgvector HNSW pages on CPU. `cuvs.k` controls candidate count separately from SQL LIMIT. `pg_stat_gpu_search` and index-identity helpers support diagnosis; an EXPLAIN plan proves the route selected, not recall.

### Storage and Write Boundaries

New single-GPU CAGRA indexes now default to PostgreSQL page storage and WAL. Existing legacy indexes keep their original sidecars until rebuilt. A legacy-only CUVS_PAGE_FORMAT=0 build can create sharded indexes but cannot open page-format indexes; merely downgrading binaries does not convert storage.

Sharded CAGRA and IVF-PQ reject INSERT, COPY and updates that add index entries with SQLSTATE0A000. Load the data first or rebuild as a supported single-GPU CAGRA index for continued writes. Legacy sidecars and journals need separate backup/recovery; do not extend page-format WAL guarantees to them. Review the release's custom index-directory and old compaction caveats before trusting an existing legacy graph.

### Upgrade, Privileges and Errors

```sql
ALTER EXTENSION pg_cuvs UPDATE TO '0.9.4';
```

Install both matching binaries and restart PostgreSQL and the daemon before applying the SQL upgrade. Plan storage downgrades before creating page-format indexes, and retain a page-capable binary for recovery. The release includes row-level-security enforcement for batch/filtered search, filters statistics by privileges and requires index ownership or superuser privilege for circuit reset.

Daemon failure after planning raises an error rather than silently changing an executing statement to CPU. Roll back and inspect the retry plan. `enable_cuvs=off` disables GPU planning. GPU allocation and SDK/device behavior remain environment-specific; successful tests on one GPU do not establish universal compatibility.

### Upgrade to 0.9.5

Install matching server and extension binaries, restart the daemon and PostgreSQL, then run `ALTER EXTENSION pg_cuvs UPDATE TO '0.9.5'`. Existing indexes do not need `REINDEX` for this patch. The release adds `pg_cuvs_build_ivfflat` for GPU-trained IVF-Flat builds.
