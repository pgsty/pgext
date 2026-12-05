## Usage

Sources:

- [Citus 15.0.0](https://github.com/citusdata/citus/blob/v15.0.0/CHANGELOG.md)
- [15.0.0 citus.control](https://github.com/citusdata/citus/blob/v15.0.0/src/backend/distributed/citus.control)
- [13.6.0 citus.control](https://github.com/citusdata/citus/blob/v13.6.0/src/backend/distributed/citus.control)
- [v14.4.1](https://github.com/citusdata/citus/releases/tag/v14.4.1)
- [citus.control](https://github.com/citusdata/citus/blob/v14.4.1/src/backend/distributed/citus.control)
- [citus--14.3-1--14.4-1.sql](https://github.com/citusdata/citus/blob/v14.4.1/src/backend/distributed/sql/citus--14.3-1--14.4-1.sql)

- [Citus v14.3.0 release](https://github.com/citusdata/citus/releases/tag/v14.3.0)
- [Citus v14.3.0 CHANGELOG](https://github.com/citusdata/citus/blob/v14.3.0/CHANGELOG.md)
- [Citus v14.3.0 control file](https://github.com/citusdata/citus/blob/v14.3.0/src/backend/distributed/citus.control)
- [Citus v14.3.0 README](https://github.com/citusdata/citus/blob/v14.3.0/README.md)
- [What is Citus?](https://docs.citusdata.com/en/stable/get_started/what_is_citus.html)
- [Citus Utility Functions](https://docs.citusdata.com/en/stable/develop/api_udf.html)
- [Citus upgrade procedure](https://docs.citusdata.com/en/stable/admin_guide/upgrading_citus.html)

Citus turns PostgreSQL into a distributed database by sharding tables across worker nodes while keeping PostgreSQL SQL, indexes, extensions, transactions, and operational tooling as the user-facing surface. It is commonly used for multi-tenant SaaS databases, real-time analytics, time-series/event workloads, and distributed microservice schemas.

On PG17–19, Citus 15.0.0 uses SQL version `15.0-1`. Preload `citus` on every node before a superuser runs `CREATE EXTENSION`.

| PostgreSQL | Package | `citus` SQL | `citus_columnar` SQL |
| --- | --- | --- | --- |
| 15 | 13.6.0 | 13.6-1 | 13.5-1 |
| 16 | 14.4.1 | 14.4-1 | 14.4-1 |
| 17–19 | 15.0.0 | 15.0-1 | 15.0-1 |

### Enable Citus

```ini
shared_preload_libraries = 'citus'
```

Preserve any other required preload libraries. Restart PostgreSQL on the coordinator and workers, then create the extension in each participating database:

```sql
CREATE EXTENSION IF NOT EXISTS citus;
SELECT citus_version();
```

On a multi-node cluster, register the coordinator and workers from the coordinator:

```sql
SELECT citus_set_coordinator_host('coord-1', 5432);
SELECT * FROM citus_add_node('worker-1', 5432);
SELECT * FROM citus_add_node('worker-2', 5432);

SELECT * FROM citus_get_active_worker_nodes();
```

### Distributed Tables

Distribute a table by a shard key. Rows with the same shard-key value are colocated on the same shard, so tenant-scoped joins and point lookups stay local.

```sql
CREATE TABLE events (
  tenant_id  bigint,
  event_id   bigserial,
  event_at   timestamptz DEFAULT now(),
  kind       text,
  payload    jsonb,
  PRIMARY KEY (tenant_id, event_id)
);
```

Distribute the table and tune the shard count and colocation explicitly:

```sql
SELECT create_distributed_table(
  'events',
  'tenant_id',
  shard_count  := 64,
  colocate_with := 'none'
);
```

When choosing an explicit shard count, start a new colocation group with `colocate_with := 'none'`. To colocate with an existing distributed table, name that table and let its shard count determine the layout.

Queries that filter on the distribution column can route to a single shard:

```sql
SELECT *
FROM events
WHERE tenant_id = 42
ORDER BY event_at DESC
LIMIT 50;
```

Cross-shard queries are planned as distributed tasks and run in parallel on the workers:

```sql
SELECT kind, count(*)
FROM events
WHERE event_at >= now() - interval '1 hour'
GROUP BY kind
ORDER BY count DESC;
```

### Reference Tables

Reference tables are fully replicated to all workers. They are useful for small lookup tables that must join with many distributed tables.

```sql
CREATE TABLE countries (
  code text PRIMARY KEY,
  name text NOT NULL
);

SELECT create_reference_table('countries');
```

### Schema-Based Sharding

Schema-based sharding is useful when each tenant or service owns its own schema. Citus supports running schema-sharding DDLs from any node, including `CREATE SCHEMA`, `DROP SCHEMA`, `ALTER SCHEMA RENAME`, `ALTER SCHEMA OWNER`, and table-level DDL on distributed schemas.

```sql
CREATE SCHEMA tenant_42;
SELECT citus_schema_distribute('tenant_42');

CREATE TABLE tenant_42.orders (
  id bigserial PRIMARY KEY,
  amount numeric,
  created_at timestamptz DEFAULT now()
);
```

Use row-based distribution for shared tables and schema-based sharding for per-tenant schema layouts; do not mix the two models casually without checking colocation and SQL-support implications.

### Node and Shard Operations

```sql
-- Add or disable nodes.
SELECT * FROM citus_add_node('worker-3', 5432);
SELECT * FROM citus_disable_node('worker-2', 5432);
SELECT * FROM citus_activate_node('worker-2', 5432);

-- Drain and remove a node.
SELECT * FROM citus_drain_node('worker-1', 5432);
SELECT * FROM citus_remove_node('worker-1', 5432);

-- Rebalance shards.
SELECT citus_rebalance_start();
SELECT * FROM citus_rebalance_status();
SELECT rebalance_table_shards('events');

-- Inspect tables and shards.
SELECT * FROM citus_tables;
SELECT * FROM citus_shards;
```

### Backup Coordination

Citus v14.1.0 adds UDFs for blocking distributed 2PC commit decisions and schema/topology changes while taking coordinated disk snapshots. Use them only inside a controlled backup workflow, and always unblock the cluster after the snapshot step.

```sql
SELECT citus_cluster_changes_block();
SELECT * FROM citus_cluster_changes_block_status();

-- Take coordinated filesystem or volume snapshots here.

SELECT citus_cluster_changes_unblock();
```

Pair these functions with regular PostgreSQL backup discipline: consistent checkpoints, WAL archiving, snapshot ordering across nodes, and a tested restore procedure.

### Administrative Controls

Citus 14.2 adds the superuser-only `citus_internal.distribute_object()` repair helper for supported database objects whose metadata was not propagated correctly. Treat it as a targeted recovery operation, not as the normal distribution API.

The release also adds `citus.allow_unsafe_insert_select_pushdown` for explicitly opting into batched `INSERT ... SELECT` pushdown on colocated tables, and improves single-shard stored-procedure execution. Keep the unsafe pushdown setting off unless the workload has been checked against the release-note restrictions.

### Caveats

- PG15 and PG16 use the 13.x and 14.x maintenance branches shown above.
- `shared_preload_libraries = 'citus'` must be set before extension creation. A plain `CREATE EXTENSION citus` is not enough on a fresh server.
- Choose the distribution column carefully. Primary keys and unique constraints on distributed tables generally need to include the distribution column.
- Cross-shard joins, repartition joins, distributed DDL, and multi-shard writes are powerful but have different planning and locking behavior from single-node PostgreSQL.
- The distribution also provides `citus_columnar`; its storage and maintenance requirements are separate from distributing row tables.
- The cluster-change blocking functions are operational tools for backups. Do not leave a cluster blocked after a failed backup script.

### 14.3 and 14.4 Maintenance

Release 14.3.0 merges sorted worker results for multi-shard ORDER BY queries and fetches rows in smaller batches where possible. It adds `citus.enable_or_clause_arm_pruning` to prune irrelevant OR-clause arms per shard. It also restricts internal metadata cleanup to superusers, uses an empty search path for internal SPI queries, and replays object definitions under their owner's restricted execution context.

For the PG16 maintenance update from 14.3.0 to 14.4.1, install matching libraries and restart PostgreSQL on every node, then run this in each Citus database.

```sql
ALTER EXTENSION citus UPDATE TO '14.4-1';
SELECT extversion FROM pg_extension WHERE extname = 'citus';
SELECT citus_version();
```

Finish the cluster upgrade on the coordinator:

```sql
CALL citus_finish_citus_upgrade();
```

Use the SQL/control version in ALTER EXTENSION, not the package version. If both Citus and PostgreSQL need upgrading, complete the Citus upgrade first and follow the separate PostgreSQL-major upgrade procedure.

### Release 14.4.1

Release 14.4.1 restricts the `citus_use_authinfo` subscription option to superusers and preserves password verifiers during role propagation. Its maintenance upgrade script advances the SQL revision to `14.4-1`.

### 15.0.0 and Existing Databases

15.0.0 supports distributed `EXPLAIN IO` on PG19. Single-shard fast-path queries can reuse worker plans with `citus.enable_prepared_statement_caching`.

On PG18, the packaged SQL files provide no in-place path from `14.3-1` to `15.0-1` for either extension. Check the installed revision and the available scripts in each existing database. A null `path` means the scripts cannot perform this transition.

```sql
SELECT path FROM pg_extension_update_paths('citus')
WHERE source = '14.3-1' AND target = '15.0-1';
```
