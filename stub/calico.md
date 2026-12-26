## Usage

Sources:

- [README.md](https://api.pgxn.org/src/pgvectorfast/pgvectorfast-0.3.0/README.md)
- [CHANGELOG.md](https://api.pgxn.org/src/pgvectorfast/pgvectorfast-0.3.0/CHANGELOG.md)
- [calico.control](https://api.pgxn.org/src/pgvectorfast/pgvectorfast-0.3.0/calico.control)
- [sql/calico--0.2.sql](https://api.pgxn.org/src/pgvectorfast/pgvectorfast-0.3.0/sql/calico--0.2.sql)

`calico` replaces the shared buffer manager across the entire cluster, including ordinary relations in every database. Distribution 0.3.0 keeps the `calico` SQL extension at version 0.2. Test the exact server build and a recovery procedure on a separate cluster before deployment.

### Enable and inspect

Use Linux x86-64 and PostgreSQL 18 or 19 with matching non-LTO server symbols or debug symbols. Capstone must remain available at runtime. Add the library to the existing preload list and restart, then run the following as a superuser. The activation call must be outside a transaction block.

```ini
shared_preload_libraries = 'vectorfast'
```

```sql
CREATE EXTENSION calico;
SELECT calico.status();
CALL calico.activate();
SELECT * FROM calico.pool;
```

### Activation and monitoring

`calico.status()` reports the current mode. The superuser calls `calico.activate(timeout_ms)` outside a transaction block. The timeout defaults to 30000 milliseconds and public execution is revoked. Activation lasts until the next server restart. Run the activation step again after a restart. Inspect mappings and statistics with `calico.pool_statistics()` or `calico.pool`.

The distribution supplies a compatible `vector` extension. It is optional for a standalone `calico` installation. The combined `vectorfast` extension depends on both.

### MorphCache in 0.3.0

`calico.optimistic_reads` and `hnsw.enable_prefetch` default to on. For HNSW searches with at least 256 dimensions, `hnsw.enable_morphcache` enables a shared cache of vectors and graph neighbors by default. No index rebuild is needed. The startup setting `hnsw.morph_cache_size` defaults to `-1` for a budget of about 20% of `shared_buffers`. Set it to `0` to disable the cache. Restart and reactivate the buffer pool after changing the budget.
