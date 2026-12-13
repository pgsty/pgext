## Usage

Sources:

- [README.md](https://github.com/craton-co/pg-bolt/blob/1befa53f953cd388a52a0b48bf0b5e3308b1b04d/README.md)
- [pg_bolt.control](https://github.com/craton-co/pg-bolt/blob/1befa53f953cd388a52a0b48bf0b5e3308b1b04d/pg_bolt.control)
- [LICENSE](https://github.com/craton-co/pg-bolt/blob/1befa53f953cd388a52a0b48bf0b5e3308b1b04d/LICENSE)
- [pg_bolt--0.3.0.sql](https://github.com/craton-co/pg-bolt/blob/1befa53f953cd388a52a0b48bf0b5e3308b1b04d/sql/pg_bolt--0.3.0.sql)
- [pg_bolt--0.2.2--0.3.0.sql](https://github.com/craton-co/pg-bolt/blob/1befa53f953cd388a52a0b48bf0b5e3308b1b04d/sql/pg_bolt--0.2.2--0.3.0.sql)
- [CHANGELOG.md](https://github.com/craton-co/pg-bolt/blob/1befa53f953cd388a52a0b48bf0b5e3308b1b04d/CHANGELOG.md)

`pg_bolt` 0.3.0 is an experimental GPU analytical-query extension over explicitly cached Arrow tables. Its source targets PostgreSQL 15–18 through pgrx 0.19. The upstream README reports host and CUDA testing but says live PostgreSQL pgrx tests were not run on the author's Windows host; treat compatibility as a declared source target, not validated production readiness.

### Load and Query a Snapshot

The default background-worker mode requires preload and a server restart. Preserve other preload entries. Create the extension as a superuser; it creates the non-relocatable `bolt` schema. GPU execution needs an NVIDIA driver and CUDA Toolkit 12 or later. The `cuda-stub` mode is for GPU-less tests.

For an existing table with a region_id column, start with explicit queries and disable automatic planner offload:

```ini
shared_preload_libraries = 'pg_bolt'
pg_bolt.max_vram_mb = 4096
```

```sql
CREATE EXTENSION pg_bolt;
SET pg_bolt.enable_custom_scan = off;
SELECT * FROM bolt.load_table('public.sales', 'sales');
SELECT bolt.explain_tier('SELECT region_id, count(*) FROM sales GROUP BY region_id');
SELECT bolt.query_json('SELECT region_id, count(*) FROM sales GROUP BY region_id');
SELECT * FROM bolt.tables();
SELECT bolt.status();
```

`bolt.load_table` replaces the named cached snapshot, `bolt.cache_table` reuses a clean cached entry, and `bolt.sync_table` refreshes it. `bolt.evict_table` removes a cached table; `bolt.reset_vram` releases runtime/cache state. `bolt.query` streams JSONB rows, whereas `bolt.query_json` returns one JSONB array. `bolt.explain_sql` exposes the full Bolt plan.

### Configuration and Boundaries

`pg_bolt.enabled` controls execution, and `pg_bolt.enable_custom_scan` enables planner integration. `pg_bolt.min_offload_rows` defaults to 50000. `pg_bolt.max_vram_mb` defaults to zero, meaning no configured budget; a positive budget uses LRU eviction and rejects a single table exceeding it. `pg_bolt.statement_timeout_ms` provides cooperative cancellation. `pg_bolt.use_bgworker` defaults on and requires the worker initialized by preload; single-backend development is a separate mode.

Cached Arrow data is a snapshot. The upstream design tracks DML, DDL and transaction invalidation, but still lists cross-backend catalog/snapshot synchronization as follow-up work. Validate freshness, transaction visibility, permissions, RLS and fallback behavior against ordinary PostgreSQL queries before granting application access. The installation SQL does not revoke PUBLIC execution, so an administrator should review and restrict the SQL entry points for the intended roles.

The extension source and compiled distributions use AGPL-3.0-only.

### Version 0.2.0

The release adds multi-column GROUP BY with preaggregation. `bolt.sync_delta(bolt_name, delta_sql)` still executes an explicit query and appends its rows to the cached table; it is not automatic change-data capture. The tag now supplies matching 0.2.0 installation SQL and an empty 0.1.0-to-0.2.0 update. It does not supply a reviewed 0.1.1-to-0.2.0 script. Check the installed version and available update paths before deployment; do not assume every 0.1.x installation has a direct migration.

### 0.2.2 Worker and Loading Fixes

Version 0.2.2 fixes the shared-memory client and chunked streaming load path. Keep the snapshot, permissions and experimental-runtime boundaries above. Deploy matching library and SQL files and restart preloaded workers. Empty 0.2.0-to-0.2.1 and 0.2.1-to-0.2.2 scripts provide the chained update path without changing SQL objects.

```sql
ALTER EXTENSION pg_bolt UPDATE TO '0.2.2';
```


### Version 0.3.0

Version 0.3.0 changes the worker IPC codec, large-load batching and rewritten-query cache; the SQL upgrade from 0.2.2 adds no objects. Install matching files, restart preloaded workers and run `ALTER EXTENSION pg_bolt UPDATE TO '0.3.0'`. This does not remove the explicit-cache and workload-validation requirements above. The current extension source and compiled distribution now use AGPL-3.0-only, as does the linked engine; the older Apache-only description no longer applies to this release.
