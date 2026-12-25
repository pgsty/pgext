## Usage

Sources:

- [MIGRATION.md](https://github.com/Murat7Ay/pg_kv/blob/v1.0.0/docs/MIGRATION.md)
- [Official source](https://github.com/Murat7Ay/pg_kv/blob/v1.0.0/README.md)
- [Official source](https://github.com/Murat7Ay/pg_kv/blob/v1.0.0/pg_kv.control)
- [Official source](https://github.com/Murat7Ay/pg_kv/blob/v1.0.0/Cargo.toml)
- [Official source](https://github.com/Murat7Ay/pg_kv/blob/v1.0.0/src/lib.rs)

`pg_kv` 1.0.0 provides a shared-memory cache, counters, hashes, sets, sorted sets and token-bucket rate limiting on PostgreSQL 15–19.

### Core Workflow

Add the library to the existing preload list and restart PostgreSQL before installing the extension as a superuser:

```ini
shared_preload_libraries = 'pg_kv'
```

```sql
CREATE EXTENSION pg_kv;
SELECT kv.set('app:session:42', '{"user":1}', interval '30 minutes');
SELECT kv.get('app:session:42');
SELECT kv.ttl('app:session:42');
SELECT kv.incr('app:views:7');
SELECT kv.rate_limit('app:api:42', 100, interval '1 minute');
SELECT kv.zadd('app:leaderboard', 'player:9', 1520);
SELECT * FROM kv.zrange('app:leaderboard', 0, 9, reverse => true);
SELECT * FROM kv.stats();
```

Installation fails if the library was not preloaded. Grant schema `kv` usage only to intended callers. The keyspace is shared across every database in the cluster; prefixes organize keys but do not enforce tenant isolation.

### Operations and Capacity

`kv.ttl` returns milliseconds, -1 for a permanent key and -2 for a missing key. `kv.expire` changes expiry, `kv.del` removes a key, and `kv.rate_limit_info` reports allowance and retry timing. Sorted sets also support `kv.zscore`, `kv.zrank`, `kv.zrevrank`, `kv.zincrby`, `kv.zcard` and `kv.zrem`.

Restart settings include `pg_kv.max_entries`, `pg_kv.max_key_bytes`, `pg_kv.max_value_bytes`, `pg_kv.shards`, `pg_kv.sweep_interval_ms`, `pg_kv.max_zset_members` and `pg_kv.max_member_bytes`. Storage is bounded; oversize values fail, and pressure can evict cached keys. `kv.flush` is an administrative operation unavailable to the public role by default.

### Durability Boundary

Cache changes survive transaction rollback but disappear on a server restart or crash. They are not WAL logged or replicated; a standby has its own cache. Use this for disposable state, not authoritative records or a globally coordinated limiter across independent servers.

### Upgrade from 0.1.0

Check dependencies on `kv.stats()` before upgrading. Save the definitions of dependent views, drop those views and allow for the larger default shared-memory allocation. Install the new files and restart PostgreSQL. **The restart empties the cache.** Run `ALTER EXTENSION pg_kv UPDATE TO '1.0.0'` in each affected database and recreate the views against the new result columns.
