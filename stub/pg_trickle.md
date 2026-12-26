## Usage

Sources:

- [README.md](https://github.com/trickle-labs/pg-trickle/blob/ec724ccff321db9487e401afcbbb2fe47c650443/README.md)
- [pg_trickle.control](https://github.com/trickle-labs/pg-trickle/blob/ec724ccff321db9487e401afcbbb2fe47c650443/pg_trickle.control)
- [CHANGELOG.md](https://github.com/trickle-labs/pg-trickle/blob/ec724ccff321db9487e401afcbbb2fe47c650443/CHANGELOG.md)
- [UPGRADING.md](https://github.com/trickle-labs/pg-trickle/blob/ec724ccff321db9487e401afcbbb2fe47c650443/docs/UPGRADING.md)
- [pg_trickle--0.108.3--0.109.0.sql](https://github.com/trickle-labs/pg-trickle/blob/ec724ccff321db9487e401afcbbb2fe47c650443/sql/pg_trickle--0.108.3--0.109.0.sql)
- [pg_trickle--0.109.0--0.110.0.sql](https://github.com/trickle-labs/pg-trickle/blob/ec724ccff321db9487e401afcbbb2fe47c650443/sql/pg_trickle--0.109.0--0.110.0.sql)
- [sql/pg_trickle--0.110.0--0.111.0.sql](https://github.com/trickle-labs/pg-trickle/blob/ec724ccff321db9487e401afcbbb2fe47c650443/sql/pg_trickle--0.110.0--0.111.0.sql)
- [Cargo.toml](https://github.com/trickle-labs/pg-trickle/blob/ec724ccff321db9487e401afcbbb2fe47c650443/Cargo.toml)
- [0.108.3 migration](https://github.com/trickle-labs/pg-trickle/blob/ce709f06327b4801f79fc48934bc96107b450907/sql/pg_trickle--0.108.2--0.108.3.sql)
- [0.108.2 migration](https://github.com/trickle-labs/pg-trickle/blob/ce709f06327b4801f79fc48934bc96107b450907/sql/pg_trickle--0.108.1--0.108.2.sql)
- [sql/pg_trickle--0.108.0--0.108.1.sql](https://github.com/trickle-labs/pg-trickle/blob/ce709f06327b4801f79fc48934bc96107b450907/sql/pg_trickle--0.108.0--0.108.1.sql)
- [Version 0.108.2 README](https://github.com/trickle-labs/pg-trickle/blob/ce709f06327b4801f79fc48934bc96107b450907/README.md)
- [SQL reference](https://github.com/trickle-labs/pg-trickle/blob/ce709f06327b4801f79fc48934bc96107b450907/docs/SQL_REFERENCE.md)
- [Configuration](https://github.com/trickle-labs/pg-trickle/blob/ce709f06327b4801f79fc48934bc96107b450907/docs/CONFIGURATION.md)
- [GUC catalog](https://github.com/trickle-labs/pg-trickle/blob/ce709f06327b4801f79fc48934bc96107b450907/docs/GUC_CATALOG.md)
- [Upgrade guide](https://github.com/trickle-labs/pg-trickle/blob/ce709f06327b4801f79fc48934bc96107b450907/docs/UPGRADING.md)
- [Control file](https://github.com/trickle-labs/pg-trickle/blob/ce709f06327b4801f79fc48934bc96107b450907/pg_trickle.control)
- [0.107.0 to 0.108.0 migration](https://github.com/trickle-labs/pg-trickle/blob/ce709f06327b4801f79fc48934bc96107b450907/sql/pg_trickle--0.107.0--0.108.0.sql)

`pg_trickle` 0.111.0 maintains stream tables on PostgreSQL 18: ordinary queryable tables derived from a SQL query, refreshed incrementally when supported or recomputed in full. Tables may depend on other stream tables, forming a dependency graph. Same-transaction maintenance is also available.

### Enable the Extension

Append `pg_trickle` to `shared_preload_libraries` and restart PostgreSQL, then install as a superuser. Size the background-worker pool for the deployment; the upstream example uses eight workers.

```ini
shared_preload_libraries = 'pg_trickle'
max_worker_processes = 8
```

```sql
CREATE EXTENSION pg_trickle;
```

The default `pg_trickle.cdc_mode` is `trigger`: transactional change capture needs neither logical WAL nor replication slots. Opt-in `auto` starts with triggers and can move eligible sources to receipt-backed WAL capture. Explicit `wal` also falls back to triggers when admission or logical-decoding prerequisites fail. These choices have different write overhead and operational requirements.

### Create and Refresh a Stream Table

```sql
CREATE TABLE orders (id bigint PRIMARY KEY, region text, amount numeric);
SELECT pgtrickle.create_stream_table(
    name => 'regional_totals',
    query => 'SELECT region, SUM(amount) AS total, COUNT(*) AS cnt FROM orders GROUP BY region',
    schedule => '30s',
    refresh_mode => 'AUTO'
);
INSERT INTO orders VALUES (1, 'east', 10);
SELECT pgtrickle.refresh_stream_table('regional_totals');
SELECT * FROM regional_totals;
```

`initialize` defaults to true, so creation populates the result. `schedule` accepts durations, cron expressions such as `@hourly`, or the default `calculated` schedule inherited from downstream dependents. `AUTO` selects differential maintenance where possible and can fall back to full refresh. `DIFFERENTIAL` rejects queries it cannot maintain incrementally; `FULL` truncates and reloads the result.

`IMMEDIATE` uses statement-level triggers inside the base-table write transaction. It does not use WAL capture and rejects an effective explicit WAL request. Use the documented query-admission rules for joins, aggregates, subqueries, recursive queries, and other supported shapes; support is not a promise that every SQL expression is differentiable.

### Lifecycle and Monitoring

`pgtrickle.alter_stream_table` changes definitions or refresh policy, and `pgtrickle.drop_stream_table` removes managed tables. `pgtrickle.repair_stream_table` repairs missing capture infrastructure and resets maintenance state after events such as restore or operator DDL. Use lifecycle APIs instead of direct writes or foreign keys against managed stream tables.

```sql
SELECT * FROM pgtrickle.pgt_status();
SELECT * FROM pgtrickle.health_check();
SELECT * FROM pgtrickle.dependency_tree();
SELECT * FROM pgtrickle.explain_st('regional_totals');
```

Lifecycle functions require explicit execution grants and ownership checks; administrator-wide operations are restricted to the extension owner or superuser. Arbitrary-SQL helpers preserve caller privileges. Capture triggers add work to source writes, and refresh failures can accumulate change buffers, so monitor health and storage instead of treating a schedule as a hard freshness guarantee.

### External Coordination and Output Deltas

`orchestration_mode` selects `MANAGED` scheduling or `EXTERNAL` coordination. External coordination cannot be combined with immediate maintenance. `pgtrickle.integration_capabilities` advertises the available contracts; version 0.108.0 exposes Graph V1 1.2 and Delta V1 1.1.

`pgtrickle.output_delta_consumer_status` reports consumers, while `pgtrickle.validate_output_delta_consumer` checks whether a consumer can resume. `pgtrickle.request_output_delta_resnapshot`, `pgtrickle.begin_output_delta_resnapshot`, and `pgtrickle.ack_output_delta_resnapshot` manage rebuilding a baseline. A resnapshot is fenced by database-instance identity, output-contract digest, and row-identity version. Follow the exact SQL reference signatures and acknowledgement protocol before advancing external delivery.

### Upgrade to 0.108.2

Install the new library and extension files before applying the packaged migration:

```sql
ALTER EXTENSION pg_trickle UPDATE TO '0.108.2';
SELECT * FROM pgtrickle.output_delta_consumer_status();
```

The upgrade preserves consumers, cursors, batches, and typed payload while adding resnapshot fences. A 0.106.1 installation can traverse the packaged 0.107.0 migration. Validate every consumer before resuming delivery; `INVALIDATED` or `RESNAPSHOT_REQUIRED` requires a new acknowledged baseline. Older releases through 0.105.2 had documented differential-result bugs for certain query shapes; upgrading does not automatically repair previously materialized rows. Use the upgrade guide’s comparison and repair procedure where applicable.

### Version 0.108.1

This patch keeps downstream `IMMEDIATE` tables current after upstream FULL refresh or truncation, recovers missing change buffers, and fixes unintended suspension after source schema changes and scalar-subquery differential refresh. PostgreSQL 18.6 support is added. After installing matching files run `ALTER EXTENSION pg_trickle UPDATE TO '0.108.2'` and verify dependent stream-table results and capture health.

### Version 0.108.2 and Row Identity V3

The 0.108.2 migration fixes blank-padded character identity encoding through `pgtrickle.encode_row_id_v3`. It marks existing stream tables for reinitialization and blocks differential maintenance until a protected FULL rebuild. Existing output-delta consumers and durable cursors remain, but consumers move to `RESNAPSHOT_REQUIRED`; old resnapshot tokens are removed. Establish and acknowledge a new baseline before resuming external consumption. External refresh clients must fetch the new graph-contract digest. Budget for full recomputation and verify maintained results after upgrading. Queued change rows are retained while capture sentinels are replaced.

### Version 0.108.3

0.108.3 aligns FULL and DIFFERENTIAL row identity when a projection omits its source primary key, including duplicate visible rows. The UNION ALL fast path is restricted to a complete UNION ALL query. After `ALTER EXTENSION pg_trickle UPDATE TO '0.108.3'`, run a protected FULL refresh for every stream table marked for reinitialization, using `pgtrickle.refresh_stream_table`. Differential maintenance waits for that rebuild; queued CDC changes are retained. Verify output-delta consumer status and any required baseline before resuming delivery.

### Upgrade to 0.110.0

The 0.110.0 refresh path avoids unnecessary writes when a source is unchanged. Upgrading a database originally installed on 0.108.3 or earlier can replace oversized covering indexes on `__pgt_row_id`, even after an intermediate upgrade to 0.109.0. Allow time for an exclusive lock on each affected stream table.

Use a maintenance window. Install the matching library and SQL files, including the migration through 0.109.0, and restart PostgreSQL to reload the preloaded library. Pause competing writes. On a preloaded installation run `SELECT pgtrickle.quiesce(60)` and verify that refreshes have stopped. Run `ALTER EXTENSION pg_trickle UPDATE TO '0.110.0'`. The migration calls `pgtrickle.rebuild_row_id_indexes()` automatically. After commit, run `SELECT pgtrickle.resume_all()` and verify refreshes.

### Upgrade from 0.110.0 to 0.111.0

Version 0.111.0 reduces scheduling work for idle stream tables and improves incremental refresh of keyed joins during concurrent writes. This migration has an empty SQL body and leaves the catalog structure unchanged. Install the matching library and migration files. Restart PostgreSQL if the library is loaded through `shared_preload_libraries`. Once the workers have loaded the new library, run `ALTER EXTENSION pg_trickle UPDATE TO '0.111.0'` in each target database and check refresh status. Earlier versions still require their respective migration steps.
