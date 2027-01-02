## Usage

Sources:

- [README.md](https://github.com/apjapj/pg_lock_tree/blob/e6704ba16fcaa10c26db84859be9744f895a3a7d/README.md)
- [pg_lock_tree.control](https://github.com/apjapj/pg_lock_tree/blob/e6704ba16fcaa10c26db84859be9744f895a3a7d/pg_lock_tree.control)
- [INSTALL.md](https://github.com/apjapj/pg_lock_tree/blob/e6704ba16fcaa10c26db84859be9744f895a3a7d/INSTALL.md)
- [CHANGELOG.md](https://github.com/apjapj/pg_lock_tree/blob/e6704ba16fcaa10c26db84859be9744f895a3a7d/CHANGELOG.md)
- [pg_lock_tree--1.7.0.sql](https://github.com/apjapj/pg_lock_tree/blob/e6704ba16fcaa10c26db84859be9744f895a3a7d/pg_lock_tree--1.7.0.sql)
- [pg_lock_tree--1.6.0--1.7.0.sql](https://github.com/apjapj/pg_lock_tree/blob/e6704ba16fcaa10c26db84859be9744f895a3a7d/pg_lock_tree--1.6.0--1.7.0.sql)

`pg_lock_tree` 1.7.0 is a pure SQL extension for readable lock-wait trees and root blockers. Upstream tests PostgreSQL 14–19. A superuser installs it; no library, preload or restart is required.

### Inspect a Queue

```sql
CREATE EXTENSION pg_lock_tree;
SELECT * FROM lock_tree_text();
SELECT * FROM lock_tree_roots();
SELECT command FROM lock_tree_command();
```

The command helper returns SQL for review and executes none of it. Do not feed its complete output into an automatic execution command. Prepared transactions can block sessions without a live backend to terminate. The wide and summary readers help with large queues; sampled history and NOTIFY alerts are optional.

### Grants and Maintenance

Monitoring requires both the extension's object/function grants and pg_read_all_stats; pg_monitor alone is insufficient. History readers need their additional grants. Schedule sampling, alerts, retention and archive maintenance outside PostgreSQL's extension; there is no built-in worker. Query text in history may contain sensitive literals. Review the supplied upgrade SQL and installation grant matrix before replacing an existing installation.

### Upgrade to 1.5.3

Version 1.5.3 keeps indirect waiters in the same blocking chain when the root is a prepared transaction. Retention functions now reject a null or negative `older_than` with SQLSTATE `22023`. After installing the new files, run `ALTER EXTENSION pg_lock_tree UPDATE TO '1.5.3'`.

### Cumulative lock waits in 1.6.0

After installing the new files on a 1.5.3 installation, run `ALTER EXTENSION pg_lock_tree UPDATE TO '1.6.0'`. Use the following query for cluster totals since the last reset.

```sql
SELECT locktype, waits, wait_time_ms, fastpath_exceeded, stats_reset
FROM lock_tree_wait_totals()
ORDER BY wait_time_ms DESC;
```

On PostgreSQL 19, `pg_stat_lock` counts waits that exceeded `deadlock_timeout` and ended with the lock acquired. Use `lock_tree_roots()` for blockers that are still active. On PostgreSQL 14–18 the totals function emits a `NOTICE` and returns no rows.

### Upgrade to 1.7.0

After installing the new files, upgrade from 1.6.0 with `ALTER EXTENSION pg_lock_tree UPDATE TO '1.7.0'`. This update fixes function lookup and corrects the rate reported by `lock_tree_history_size()`. Use `lock_tree_relation_blockers(rel, wanted_mode)` to see both holders and queued requests that conflict with a lock. `lock_tree_query_waits(window_start, window_end, query_ids)` estimates wait time from samples and gives a lower bound.
