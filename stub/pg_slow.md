## Usage

Sources:

- [Official source](https://github.com/hghukasyan/pg_slow/blob/v1.0.0/README.md)
- [Official source](https://github.com/hghukasyan/pg_slow/blob/v1.0.0/pg_slow.control)
- [Official source](https://github.com/hghukasyan/pg_slow/blob/v1.0.0/sql/pg_slow--1.0.0.sql)
- [Official source](https://github.com/hghukasyan/pg_slow/blob/v1.0.0/docs/SECURITY_MODEL.md)

`pg_slow` 1.0.0 is a SQL/PLpgSQL toolkit for investigating PostgreSQL performance. It supports PostgreSQL 14–18 and requires `pg_stat_statements`. Its own code needs no shared library or preload setting; enabling the prerequisite requires adding it to `shared_preload_libraries` and restarting PostgreSQL. Preserve other preload entries.

### Enable and Investigate

An administrator enables the prerequisite. The `pg_slow` control file allows installation without superuser privileges, subject to database/schema privileges and access to its prerequisite. Keep `pg_stat_statements` resolvable through `search_path` when installing in another schema.

```sql
CREATE EXTENSION pg_stat_statements;
CREATE EXTENSION pg_slow;
SELECT * FROM pg_slow_investigate();
SELECT * FROM pg_slow_investigate(mode => 'workload');
SELECT jsonb_pretty(pg_slow_report());
SELECT * FROM pg_slow();
```

The default investigation mode is `incident`. Other modes are `workload`, `maintenance`, `configuration` and the more expensive `full`. Findings combine statement statistics, locks, transactions, indexes, vacuum and allowlisted configuration. Calls do not tune settings, create indexes or terminate sessions.

### Compare Intervals

Snapshots are manual and do not reset statement statistics. Compare additive counter differences across two workload intervals; cumulative averages cannot be subtracted to derive interval latency.

```sql
SELECT pg_slow_snapshot('base_start');
-- Run the baseline workload.
SELECT pg_slow_snapshot('base_end');
SELECT pg_slow_snapshot('curr_start');
-- Run the current workload.
SELECT pg_slow_snapshot('curr_end');
SELECT * FROM pg_slow_regressions(
    'base_start', 'base_end', 'curr_start', 'curr_end'
);
SELECT * FROM pg_slow_prune_snapshots(10, true);
```

The final call previews pruning. Review it before using `false` to remove older snapshots. Reset, eviction and incompatible identities can make comparisons uncertain or invalid; comparisons across PostgreSQL majors after an upgrade should be treated as incomparable.

### Privileges and Limits

Functions run as `SECURITY INVOKER`. Snapshot tables have no public grants; deleting or pruning snapshots is limited to the creator, table owner or superuser. The historical API applies PostgreSQL query-text visibility checks. Direct read access to the snapshot tables exposes the stored query text. Reports can contain sensitive information and are not anonymous.

An investigation observes a moment or statistics window, not continuous monitoring or proof of causation. No findings do not guarantee health. Avoid frequent `full` calls. Supplied update scripts preserve snapshots from versions 0.3.0–0.9.0; after installing matching files, use `ALTER EXTENSION pg_slow UPDATE TO '1.0.0'` and verify retained snapshots.
