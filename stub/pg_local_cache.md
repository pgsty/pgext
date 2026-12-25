## Usage

Sources:

- [README.md](https://github.com/profundium/pg_local_cache/blob/d49efa0ade3ea083c8e4c8078b8b079e1e2442a9/README.md)
- [pg_local_cache.control](https://github.com/profundium/pg_local_cache/blob/d49efa0ade3ea083c8e4c8078b8b079e1e2442a9/pg_local_cache.control)
- [UPGRADING.md](https://github.com/profundium/pg_local_cache/blob/d49efa0ade3ea083c8e4c8078b8b079e1e2442a9/docs/UPGRADING.md)
- [resp.md](https://github.com/profundium/pg_local_cache/blob/d49efa0ade3ea083c8e4c8078b8b079e1e2442a9/docs/resp.md)
- [pg_local_cache--3.1.1--3.2.0.sql](https://github.com/profundium/pg_local_cache/blob/d49efa0ade3ea083c8e4c8078b8b079e1e2442a9/sql/pg_local_cache--3.1.1--3.2.0.sql)
- [pg_local_cache--3.2.0.sql](https://github.com/profundium/pg_local_cache/blob/d49efa0ade3ea083c8e4c8078b8b079e1e2442a9/sql/pg_local_cache--3.2.0.sql)
- [CHANGELOG.md](https://api.pgxn.org/src/pg_local_cache/pg_local_cache-3.1.1/CHANGELOG.md)
- [pg_local_cache.control](https://api.pgxn.org/src/pg_local_cache/pg_local_cache-3.1.1/pg_local_cache.control)
- [pg_local_cache--3.1.0--3.1.1.sql](https://api.pgxn.org/src/pg_local_cache/pg_local_cache-3.1.1/sql/pg_local_cache--3.1.0--3.1.1.sql)
- [README.md](https://api.pgxn.org/src/pg_local_cache/pg_local_cache-3.1.0/README.md)
- [pg_local_cache.control](https://api.pgxn.org/src/pg_local_cache/pg_local_cache-3.1.0/pg_local_cache.control)
- [sql/pg_local_cache--3.1.0.sql](https://api.pgxn.org/src/pg_local_cache/pg_local_cache-3.1.0/sql/pg_local_cache--3.1.0.sql)
- [sql/pg_local_cache--2.0.4--3.0.0.sql](https://api.pgxn.org/src/pg_local_cache/pg_local_cache-3.1.0/sql/pg_local_cache--2.0.4--3.0.0.sql)
- [docs/UPGRADING.md](https://api.pgxn.org/src/pg_local_cache/pg_local_cache-3.1.0/docs/UPGRADING.md)
- [CHANGELOG.md](https://api.pgxn.org/src/pg_local_cache/pg_local_cache-3.1.0/CHANGELOG.md)
- [3.0.0 to 3.1.0 upgrade](https://api.pgxn.org/src/pg_local_cache/pg_local_cache-3.1.0/sql/pg_local_cache--3.0.0--3.1.0.sql)

`pg_local_cache` 3.2.0 caches whole rows by their complete primary key in bounded shared memory. Cached reads now use authenticated RESP GET or MGET; SQL `local_cache.mget` is removed and ordinary SELECT queries are not rewritten. PostgreSQL remains the durable source of truth.

### Core Workflow

```ini
shared_preload_libraries = 'pg_local_cache'
pg_local_cache.database = 'app'
pg_local_cache.role = 'local_cache_worker'
pg_local_cache.bind_address = '127.0.0.1'
pg_local_cache.port = 6380
pg_local_cache.auth_token_file = '/secure/path/token'
```

```sql
CREATE EXTENSION pg_local_cache;
CREATE TABLE public.items (id bigint PRIMARY KEY, value text);
INSERT INTO public.items VALUES (42, 'example');
SELECT local_cache.attach_table('public.items'::regclass);
SELECT local_cache.health();
```

After authenticating the RESP connection:

```text
GET CRUD:app.public.items:{"id":42}
MGET CRUD:app.public.items:{"id":42} CRUD:app.public.items:{"id":7}
```

### Operational Boundaries

Append the library to existing preload entries, provision a dedicated worker role and its documented metadata/table grants, secure the token file, and restart. A superuser creates the extension in fixed schema `local_cache`. Attach only supported permanent primary-key tables. RESP MGET preserves order and duplicate keys and returns null for missing rows. Workers use the configured database role, not the client’s SQL privileges, transaction or snapshot. Keep joins, projections, row locks and session-sensitive reads in ordinary SQL.

`local_cache.attach_table` installs invalidation triggers; `local_cache.detach_table` removes a mapping; `local_cache.reconcile_table` revalidates it after DDL or privilege changes. `local_cache.health`, `local_cache.stats` and `local_cache.metrics` report readiness and resource use. Normal PostgreSQL writes invalidate affected cache entries. RLS, partitioned and inherited tables are outside the documented workload. There is no TTL or distributed cache coordination.

Supports PostgreSQL 14–19 on one writable primary. Non-loopback listeners require `pg_local_cache.tls` or explicit `pg_local_cache.allow_plaintext_network` opt-in. TLS uses separate certificate/key settings; a CA setting enables mutual TLS. The reloadable `pg_local_cache.enabled` switch disables caching.

Before upgrading from 2.x, move SQL MGET callers to the RESP authorization model. Install matching 3.1.0 files, configure listener security, restart, confirm the library version and listener readiness, then run `ALTER EXTENSION pg_local_cache UPDATE` in each affected database. Dependencies on removed functions or the replaced metrics return type can block migration; the script deliberately avoids CASCADE. No downgrade script is supplied.

### Upgrade from 3.0.0 to 3.1.0

Version 3.1.0 changes the shared-memory layout and fixes stale-read races and worker memory leaks. Restart PostgreSQL after installing the matching library, then update the extension in each database; the SQL migration itself changes no objects or attached-table mappings. Verify `pg_local_cache.binary_version` and `local_cache.health()` afterward.

`pg_local_cache.cache_entries` now counts descriptors, while byte capacity comes from slab storage. Review `pg_local_cache.lock_partitions`, dirty-marker limits, the new `pg_local_cache.max_deferred_misses`, client slots and the process file-descriptor limit before restarting. MGET deduplicates misses, but single-flight waiters can use later transactions; a complete response is not guaranteed to share one snapshot.

### Upgrade to 3.1.1

The 3.1.1 source and CI cover PostgreSQL 14–19. Install the matching shared library and SQL, restart PostgreSQL to load the new library, and run `ALTER EXTENSION pg_local_cache UPDATE TO '3.1.1'` in each database using it. The update script does not change SQL objects or attached mappings.

### Upgrade to 3.2.0

`GET` returns a single bulk string or a nil reply for a missing row. `MGET` always returns an array, even for one key. Check that the server can read the token file and that its mode is `0400` or `0600`.

From 3.1.1, install the new library and SQL files, restart PostgreSQL and run the following in each database as a superuser. The script preserves SQL objects and mappings. Check for binary version 3.2.0 and equal running and configured worker counts.

```sql
ALTER EXTENSION pg_local_cache UPDATE TO '3.2.0';
SELECT current_setting('pg_local_cache.binary_version');
SELECT local_cache.health();
```
