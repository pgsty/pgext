## Usage

Sources:

- [README.md](https://api.pgxn.org/src/pg_limit_runway/pg_limit_runway-0.10.0/README.md)
- [CHANGELOG.md](https://api.pgxn.org/src/pg_limit_runway/pg_limit_runway-0.10.0/CHANGELOG.md)
- [pg_limit_runway.control](https://api.pgxn.org/src/pg_limit_runway/pg_limit_runway-0.10.0/pg_limit_runway.control)
- [pg_limit_runway--0.10.0.sql](https://api.pgxn.org/src/pg_limit_runway/pg_limit_runway-0.10.0/pg_limit_runway--0.10.0.sql)
- [pg_limit_runway--0.9.0--0.9.1.sql](https://api.pgxn.org/src/pg_limit_runway/pg_limit_runway-0.10.0/pg_limit_runway--0.9.0--0.9.1.sql)
- [pg_limit_runway--0.9.1--0.10.0.sql](https://api.pgxn.org/src/pg_limit_runway/pg_limit_runway-0.10.0/pg_limit_runway--0.9.1--0.10.0.sql)
- [README.md](https://github.com/apjapj/pg_limit_runway/blob/1a691f34a002a09a123085d6adcbd133a98566ac/README.md)
- [pg_limit_runway.control](https://github.com/apjapj/pg_limit_runway/blob/1a691f34a002a09a123085d6adcbd133a98566ac/pg_limit_runway.control)
- [INSTALL.md](https://github.com/apjapj/pg_limit_runway/blob/1a691f34a002a09a123085d6adcbd133a98566ac/INSTALL.md)
- [CHANGELOG.md](https://github.com/apjapj/pg_limit_runway/blob/1a691f34a002a09a123085d6adcbd133a98566ac/CHANGELOG.md)
- [pg_limit_runway--0.9.0.sql](https://github.com/apjapj/pg_limit_runway/blob/1a691f34a002a09a123085d6adcbd133a98566ac/pg_limit_runway--0.9.0.sql)
- [pg_limit_runway--0.8.0--0.9.0.sql](https://github.com/apjapj/pg_limit_runway/blob/1a691f34a002a09a123085d6adcbd133a98566ac/pg_limit_runway--0.8.0--0.9.0.sql)

`pg_limit_runway` 0.10.0 tracks database limits and estimates time to exhaustion from sampled rates. It is a pure SQL extension for PostgreSQL 14–19. Installation requires a superuser. No preload or restart is required.

### Inspect Headroom

```sql
CREATE EXTENSION pg_limit_runway;
SELECT * FROM limit_runway_findings();
SELECT * FROM limit_runway_unwatched();
```

The catalog readers cover sequence/identity ranges, narrow foreign-key columns, transaction and MultiXact age, partition runway, replication-slot retention, connection headroom and role-password expiry. Unwatched objects and missing rates are explicit; a lack of findings is not proof that all resource limits are safe. Rate-based dates require repeated scheduled samples and can disagree across time windows.

### Access and Scheduling

Grant the documented object/function permissions, statistics access and sequence permissions deliberately. Sampling, pruning and alerts need their additional write grants and an external scheduler. Action helpers return commands for review, not automatic remediation. The generated script-install route is an alternative for environments without extension-file installation; do not combine it with CREATE EXTENSION in the same database.

### Lock pressure on PostgreSQL 19

On PostgreSQL 19, `limit_runway_findings()` reports `fast-path overflow` when `pg_stat_lock.fastpath_exceeded` has been positive since `stats_reset`. Review the workload and `max_locks_per_transaction`. The finding reflects observed pressure and supplies neither an automatic command nor a notification. PostgreSQL 14–18 skip this check.

### Connection peaks

Schedule `limit_runway_sample_connections()` every minute with `pg_read_all_stats` to capture brief peaks. The report uses a seven-day window by default. Without samples it shows only the current count. PostgreSQL 18 and later can also project the invalidation date of an idle slot when `idle_replication_slot_timeout` is set.

### Upgrading to 0.9.0

After installing the files, upgrade from 0.8.0 with `ALTER EXTENSION pg_limit_runway UPDATE TO '0.9.0'`. The upgrade recreates `limit_runway_findings()`, the `limit_runway` view and `limit_runway_text()`. Review the warnings and reapply the listed grants.

The default `limit_runway.min_span` requires samples at least one day apart before projecting an exhaustion date. Until then, `no rate yet` means the ranking uses the fraction consumed. The report also covers application-assigned integer keys, relation size and cluster limits such as replication slots.

### Changes in 0.10.0

The report now covers the shared lock table, the `NOTIFY` queue, out-of-line values in TOAST and the column count including dropped columns. Run `limit_runway_sample_connections()` every minute to capture lock and notification peaks. From 0.9.0, `ALTER EXTENSION pg_limit_runway UPDATE` applies both migration steps automatically and preserves grants.
