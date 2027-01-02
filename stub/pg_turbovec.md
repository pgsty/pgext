## Usage

Sources:

- [pg_turbovec--2.20.1--2.21.0.sql](https://api.pgxn.org/src/pg_turbovec/pg_turbovec-2.21.0/sql/pg_turbovec--2.20.1--2.21.0.sql)
- [README.md](https://api.pgxn.org/src/pg_turbovec/pg_turbovec-2.21.0/README.md)
- [CHANGELOG.md](https://api.pgxn.org/src/pg_turbovec/pg_turbovec-2.21.0/CHANGELOG.md)
- [pg_turbovec.control](https://api.pgxn.org/src/pg_turbovec/pg_turbovec-2.21.0/pg_turbovec.control)
- [Cargo.toml](https://api.pgxn.org/src/pg_turbovec/pg_turbovec-2.21.0/Cargo.toml)
- [sql/pg_turbovec--2.20.0.sql](https://api.pgxn.org/src/pg_turbovec/pg_turbovec-2.20.0/sql/pg_turbovec--2.20.0.sql)
- [sql/pg_turbovec--2.19.0--2.20.0.sql](https://api.pgxn.org/src/pg_turbovec/pg_turbovec-2.20.0/sql/pg_turbovec--2.19.0--2.20.0.sql)
- [CHANGELOG.md](https://api.pgxn.org/src/pg_turbovec/pg_turbovec-2.21.0/CHANGELOG.md)
- [pg_turbovec.control](https://api.pgxn.org/src/pg_turbovec/pg_turbovec-2.21.0/pg_turbovec.control)
- [Cargo.toml](https://api.pgxn.org/src/pg_turbovec/pg_turbovec-2.21.0/Cargo.toml)
- [2.17.0 filtering](https://api.pgxn.org/src/pg_turbovec/pg_turbovec-2.17.0/docs/FILTERING.md)


- [2.17.0 changelog](https://api.pgxn.org/src/pg_turbovec/pg_turbovec-2.17.0/CHANGELOG.md)
- [2.17.0 control](https://api.pgxn.org/src/pg_turbovec/pg_turbovec-2.17.0/pg_turbovec.control)
- [2.17.0 README](https://api.pgxn.org/src/pg_turbovec/pg_turbovec-2.17.0/README.md)
- [Threads per query](https://api.pgxn.org/src/pg_turbovec/pg_turbovec-2.21.0/docs/PRODUCTION.md)
- [v2.16.0 README](https://api.pgxn.org/src/pg_turbovec/pg_turbovec-2.16.0/README.md)
- [v2.16.0 changelog](https://api.pgxn.org/src/pg_turbovec/pg_turbovec-2.16.0/CHANGELOG.md)
- [Upgrade matrix](https://api.pgxn.org/src/pg_turbovec/pg_turbovec-2.21.0/docs/UPGRADING.md)
- [Control file](https://api.pgxn.org/src/pg_turbovec/pg_turbovec-2.21.0/pg_turbovec.control)
- [Filtering guide](https://api.pgxn.org/src/pg_turbovec/pg_turbovec-2.21.0/docs/FILTERING.md)

`pg_turbovec` 2.21.0 provides the `turbovec.vector` type and compact vector indexes with candidate reranking against the original heap vectors. Flat search scans quantized codes; IVF additionally searches selected cells. Both are approximate unless the candidate set contains every true neighbour. **Upgrading any 1.x index to 2.x requires rebuilding it.**

### Create and Query Vectors

```sql
CREATE EXTENSION pg_turbovec;
SET search_path = public, turbovec;

CREATE TABLE items (
  id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  embedding turbovec.vector CHECK (turbovec.vector_dims(embedding) = 8)
);
INSERT INTO items (embedding) VALUES
  ('[1,2,3,4,5,6,7,8]'),
  ('[2,1,3,5,4,7,6,8]'),
  ('[8,7,6,5,4,3,2,1]');
CREATE INDEX items_embedding_idx ON items
USING turbovec (embedding turbovec.vec_cosine_ops)
WITH (bit_width = 4);

SELECT id, embedding <=> '[1,2,3,4,5,6,7,8]'::turbovec.vector AS distance
FROM items
ORDER BY embedding <=> '[1,2,3,4,5,6,7,8]'::turbovec.vector
LIMIT 3;
```

Indexed vectors must have a consistent dimension that is a multiple of 8; the type accepts up to 16,000 coordinates. The example uses eight-dimensional vectors so it is valid for indexing. Use `turbovec.vec_cosine_ops` with `<=>` and `turbovec.vec_ip_ops` with `<#>`; `<->` and `<+>` also provide exact distance operators.

### Choose an Index and Tune Queries

- `lists = 0` is the default flat quantized scan. Candidate reranking does not guarantee exact recall for every dataset.
- `WITH (lists = N)` enables IVF. Train on enough representative rows, choose the cell count for the corpus, and measure recall against an exact baseline; increasing the cell count alone does not ensure faster queries.
- `bit_width = 4` is the default. Two- and three-bit quantization are also available. `bit_width = 1` uses centered sign binary quantization, supports IVF, and reranks from the heap; it is a different scheme from TurboQuant.
- `WITH (graph = true)` is deprecated. Prefer flat or IVF for new indexes and consult the upstream migration guide for an existing graph index.

Indexes and queries can run without preload, but upstream recommends adding the library to `shared_preload_libraries` for its tuning GUCs. Merge it with existing entries and restart PostgreSQL; do not replace other required libraries:

```ini
shared_preload_libraries = 'pg_turbovec'
```

```sql
SELECT count(*) FROM pg_settings WHERE name LIKE 'turbovec.%';
SET turbovec.probes = 16;
SET turbovec.search_k = 64;
```

The settings query must return a nonzero count. A custom dotted parameter accepted by SET is not proof that the extension's GUC registered. Important controls are `turbovec.probes`, `turbovec.search_k`, `turbovec.oversample`, `turbovec.iterative_scan` and `turbovec.cache_size_mb`. Use partial indexes for stable filters or the documented allowlist/iterative-scan paths; compare filtered results with an exact baseline. Native partitions have separate indexes that must each be maintained.

### Upgrade from 1.x to 2.12.1

Schedule a maintenance window and retain the heap vectors plus a verified backup. Install the matching new binaries, update the SQL extension, and restart PostgreSQL so every backend uses the new library:

```sql
ALTER EXTENSION pg_turbovec UPDATE TO '2.12.1';
```

The index format changed from 7 to 8 in 2.0.0. Old indexes cannot be read in place: **rebuild every TurboVec index from the heap before resuming queries**, including every partition's index. In psql, generate and run the rebuild statements:

```sql
SELECT format('REINDEX INDEX %I.%I;', n.nspname, c.relname)
FROM pg_class c
JOIN pg_am a ON a.oid = c.relam
JOIN pg_namespace n ON n.oid = c.relnamespace
WHERE a.amname = 'turbovec';
\gexec
```

This is ordinary blocking REINDEX. If choosing concurrent rebuilding, issue each command as a separate top-level statement, outside a transaction block or DO function, and plan for old-format scans to fail until the rebuilt index is available. Do not treat the SQL extension update alone as a completed 1.x migration.

The 2.10.2-to-2.10.3 patch preserves format 8 and does not itself require reindexing. Earlier transitions still need the actions in the upstream upgrade matrix. An already corrupted index needs repair even when a patch preserves its format; `turbovec.turbovec_check(regclass)` reports detected corruption and a reason.

### Compatibility and Maintenance

The control file fixes objects in schema `turbovec`, sets `superuser = false`, and is not relocatable. Upstream 2.17.0 supports PostgreSQL 13–19; package availability must be checked separately. Binary replacement, tuning preload and major-format migration have separate restart/rebuild requirements. Version 2.10.3 parallelizes cold-backend code repacking; it does not change existing index bytes. Budget index-build memory, temporary space, WAL and vacuum work from the actual corpus, rather than treating upstream benchmark numbers as guarantees.

### 2.11.0 Upgrade

Version 2.11.0 adopts staged 2/4-bit search on eligible hardware and large indexes; the approximate candidate set can change. It also fixes concurrent-write index corruption and per-scan memory leaks present in 2.10.3 and earlier. When upgrading a healthy format-8 index from 2.x, install matching files, update the extension and restart: the release changes neither SQL surface nor wire format and does not require routine REINDEX. Existing corruption still requires repair; this does not change the mandatory rebuild for 1.x indexes.

### Distance Rounding in 2.12.0

Vectorized exact-distance kernels change rounding for vector and halfvec inputs with eight or more dimensions. Very close neighbors can change order or cross a distance threshold; sparsevec operators are unchanged. Format 8 and existing index bytes are unchanged: update the SQL extension and reconnect or restart to load the new library, without a routine index rebuild.

Expression indexes, partial-index predicates, stored generated columns and materialized views may retain older rounded results. Rebuild indexes, refresh views and recompute stored derived values if exact agreement with new calculations matters. Existing corruption still needs repair, and all 1.x indexes still require rebuilding. IVF indexes created empty or truncated do not train cells; load data and follow the upstream rebuild procedure.

### 2.12.1 Recall Fix

Version 2.12.1 updates turbovec to 1.1.2, correcting staged-search recall loss on corpora with a strong common vector direction. Candidate selection can change on eligible hardware; exact reranking scores are unchanged. It also fixes Nix builds and updates upstream pgrx to 0.19.3, including PostgreSQL 19beta4 CI. SQL objects, GUCs and format 8 are unchanged. Update the extension and reconnect to load the library; healthy 2.x indexes do not need REINDEX. The 1.x rebuild and existing-corruption requirements above still apply.

### Bounded Scan Threads in 2.13.0

`turbovec.scan_parallelism` now bounds flat, IVF, ColBERT ANN and 1-bit scans, `turbovec.knn()`, and first-open repacking. The deprecated graph path is unchanged. In 2.13.0, the default 0 meant up to four cores; reducing the setting takes effect in the session. Review this tradeoff when tuning concurrent throughput versus latency for a single query.

The inert `turbovec.search_concurrency` setting was removed. A successful SET of that dotted name can be an unregistered PostgreSQL custom parameter and does not mean it is active. Version 2.13.0 also fixes contention in the out-of-core IVF codebook cache. Install matching files, run `ALTER EXTENSION pg_turbovec UPDATE TO '2.13.0'`, and reconnect or restart. Healthy format-8 indexes do not require REINDEX; the earlier 1.x rebuild requirement still applies.

### Concurrency Defaults and Reranking in 2.14.0

`turbovec.scan_parallelism = 0` now defaults to one thread to reduce CPU oversubscription under concurrency. This does not remove the memory cost of private decoded caches in each backend. Explicitly increasing the thread count remains a low-concurrency latency option; measure the throughput tradeoff.

New `turbovec.rerank_multiplier` defaults to 16.0, with a range of 1.0–1024.0. The exact-rerank candidate window now scales with the requested count and oversample instead of using a dimension-based floor. Candidate selection can change, so validate recall. Install matching files, run `ALTER EXTENSION pg_turbovec UPDATE TO '2.14.0'`, and reconnect to load the library and new defaults. Format 8 is unchanged: healthy 2.x indexes need no routine REINDEX, while the earlier 1.x migration and corruption-repair requirements remain.

### 2.14.1 Write and VACUUM Correctness

Version 2.14.1 fixes stale backend caches after overlapping commits, loss of IVF tombstones during insert flushes, resurrection of rows when VACUUM empties an index while a writer is open, and tombstone handling in degraded IVF scans. Exact scores and format 8 are unchanged. Install matching files, run `ALTER EXTENSION pg_turbovec UPDATE TO '2.14.1'`, and recycle long-lived database connections so their libraries and cached copies are replaced.

Two histories require a one-time REINDEX: an IVF index that received inserts after VACUUM on an earlier release, and any index emptied by VACUUM while a writer transaction remained open. On a quiet table, `VACUUM (INDEX_CLEANUP ON)` followed by `turbovec.turbovec_check(regclass)` can help compare the estimated live index entries with the covered heap rows. Include the non-null vector condition and any partial-index predicate; excess index entries require REINDEX. Other healthy 2.x indexes need no routine rebuild. This does not remove the mandatory 1.x rebuild or repair of existing corruption.

### 2.15.2 REINDEX and VACUUM Fixes

Version 2.15.2 drops a dirty per-backend mutation cache entry when a `REINDEX` keeps the relation OID but changes its relfilenode, then reloads the rebuilt file. It also keeps the flat-index vector count and moved slot in one WAL record, so a cancelled VACUUM cannot leave duplicate IDs. The wire format, SQL surface and scores remain unchanged; healthy 2.x indexes need no REINDEX. Reconnect long-lived writers after replacing the library; repair an index already corrupted by the older VACUUM bug with a plain `REINDEX INDEX`.

### 2.15.0 Empty IVF and Scan Caches

An IVF index built empty is now reported as degraded, and scanning it after loading rows correctly falls back to a flat scan instead of failing when the rotation dimension is uninitialized. Query vectors stored out of line are decoded once per expression, and IVF rotation matrices are cached. Format 8, scoring and SQL objects remain unchanged. Install matching files, update to 2.15.0 and recycle old-library connections; healthy 2.x indexes need no routine REINDEX. Rebuild an empty-built IVF after loading if trained cells are wanted; adding only the new degraded-report flag to an existing empty build is optional. Earlier 1.x migration and corruption-repair requirements remain.

### 2.16.0 IVF E-means Trainer

Version 2.16.0 trains IVF coarse centroids with e-means by default, replacing the previous Lloyd trainer. The new `turbovec.ivf_use_emeans` boolean GUC defaults to `on`; set it to `off` before `CREATE INDEX` or `REINDEX` to retain Lloyd. `turbovec.ivf_emeans_epochs` defaults to 4 and accepts 1 through 64. This is a build-time choice: the SQL surface and wire format remain unchanged, existing indexes continue to read, and no forced REINDEX is required. Reindex an IVF index only when adopting centroids trained by the new method, and reconnect long-lived sessions after replacing the library.

### 2.16.1 Locked Build Fix

Version 2.16.1 commits the `Cargo.lock` matching the turbovec dependency required by 2.16.0, so locked, offline and Nix builds work from the release tag. Runtime behavior, wire format, SQL surface and scores are unchanged; healthy 2.x indexes do not need REINDEX. The normal update is `ALTER EXTENSION pg_turbovec UPDATE TO '2.16.1';`, followed by reconnecting sessions so they load the replacement library.

### Version 2.16.2

Version 2.16.2 promotes PostgreSQL 19 to supported status and updates the upstream pgrx dependency to 0.19.4. It preserves the SQL surface and index format, so this upgrade introduces no REINDEX requirement. Install matching library files and apply `ALTER EXTENSION pg_turbovec UPDATE TO '2.16.2';`. Earlier repair requirements still apply to indexes written by affected older versions.

### Transaction Correctness in 2.16.4

Version 2.16.4 fixes missing index rows after savepoint rollback, stale index reads after another session commits, and unlogged-index crash initialization. No format rebuild is required for this upgrade. It does not repair rows already lost from an affected index: after relevant savepoint rollbacks or caught PL/pgSQL exceptions, follow the upstream count check after VACUUM and use REINDEX if rows are missing.

### 2.17.0: Filter Columns and Cancellable Builds

A new index may place one ordinary filter column after the vector column. Equality filters can use a valid, nonpartial, nonexpression B-tree on that column with matching collation/operator family. The value is not stored in the vector index. Up to `turbovec.filter_exact_max` matches (default 1024), every match is scored and exactly reranked; larger sets mask the approximate search. Without a suitable B-tree, or beyond `turbovec.filter_max_matches` (default 1000000), the scan post-filters and may return fewer rows. `turbovec.last_filter_mode()` reports the chosen route. Supported filters include integer, text, UUID, boolean and date types; this is equality support, not a general predicate index.

IVF training now responds promptly to cancellation. This release adds SQL objects but keeps format 8 and does not require routine REINDEX. Install matching files, replace old-library sessions and run `ALTER EXTENSION pg_turbovec UPDATE TO '2.17.0'`. Earlier mandatory repairs and the 1.x rebuild remain applicable.

### Upgrade to 2.17.1

This patch fixes commit-time index writes when DDL follows an insert in the same transaction. It also fixes PostgreSQL 19 `REPACK (CONCURRENTLY)` under concurrent writes. The index format and SQL surface are unchanged from 2.17.0. The patch does not require `REINDEX`.

### Changes in 2.20.0

After installing the new library, run `ALTER EXTENSION pg_turbovec UPDATE TO '2.20.0'`. Reconnect pooled sessions and restart if the library is preloaded. For a column of type `vector` from pgvector, a superuser can run `SELECT turbovec.enable_pgvector()` once per database after enabling pgvector. This registers operator classes for direct indexing without converting the column. Remove these indexes before downgrading. The older library cannot read them.

### IVF scans in 2.21.0

Large IVF indexes using `turbovec.out_of_core` spend less time reading candidates. The release also improves candidate selection on ARM. The index format is unchanged from 2.20.0, so this update alone does not require `REINDEX`.
