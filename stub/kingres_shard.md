## Usage

Sources:

- [README.md](https://github.com/KingresDB/Kingres/blob/kingres-0.4.0-pg19/contrib/kingres_shard/README.md)
- [kingres_shard.control](https://github.com/KingresDB/Kingres/blob/kingres-0.4.0-pg19/contrib/kingres_shard/kingres_shard.control)
- [kingres_shard--0.12.sql](https://github.com/KingresDB/Kingres/blob/kingres-0.4.0-pg19/contrib/kingres_shard/kingres_shard--0.12.sql)
- [upgrade.md](https://github.com/KingresDB/Kingres/blob/kingres-0.4.0-pg19/kingres/docs/guide/upgrade.md)
- [limitations.md](https://github.com/KingresDB/Kingres/blob/kingres-0.4.0-pg19/kingres/docs/guide/limitations.md)
- [kingres_shard--0.8--0.9.sql](https://github.com/KingresDB/Kingres/blob/kingres-0.4.0-pg19/contrib/kingres_shard/kingres_shard--0.8--0.9.sql)
- [Release 0.4.0](https://github.com/KingresDB/Kingres/releases/tag/kingres-0.4.0-pg19)
- [kingres_shard--0.9--0.10.sql](https://github.com/KingresDB/Kingres/blob/kingres-0.4.0-pg19/contrib/kingres_shard/kingres_shard--0.9--0.10.sql)
- [CHANGELOG.md](https://github.com/KingresDB/Kingres/blob/kingres-0.4.0-pg19/kingres/CHANGELOG.md)
- [kingres_shard--0.10--0.11.sql](https://github.com/KingresDB/Kingres/blob/kingres-0.4.0-pg19/contrib/kingres_shard/kingres_shard--0.10--0.11.sql)
- [kingres_shard--0.11--0.12.sql](https://github.com/KingresDB/Kingres/blob/kingres-0.4.0-pg19/contrib/kingres_shard/kingres_shard--0.11--0.12.sql)

`kingres_shard` 0.12 provides hash-bucket distribution, reference tables, distributed schemas, statement routing and two-phase commit for KingresDB. It requires the KingresDB kernel hooks and cannot be built against stock PostgreSQL. The reviewed release supports PostgreSQL 18.7 and 19.0; its distribution version 0.4.0 is separate from this extension version.

### Configure a Cluster

Preload on every node and restart. All nodes need one PostgreSQL major and extension version, libpq connectivity and matching roles/databases. Size prepared-transaction capacity for concurrent distributed work; bucket moves require logical WAL. Administrative APIs require superuser access.

```ini
shared_preload_libraries = 'kingres_shard'
max_prepared_transactions = 100
wal_level = logical
```

```sql
CREATE EXTENSION kingres_shard;
SELECT kingres.init_cluster('host1', 5432);
SELECT kingres.add_node('host2', 5432);
CREATE TABLE public.users (id int PRIMARY KEY, name text);
SELECT kingres.create_distributed_table('public.users', 'id');
SELECT * FROM kingres.check_cluster();
```

### Routing and Maintenance

`kingres.create_reference_table` replicates a small table; `kingres.move_bucket` and `kingres.rebalance_plan` manage placement, and `kingres.recover_prepared_transactions` resolves recorded decisions. DDL is coordinated through the map-group primary. Table lifecycle operations now include distributing populated tables, changing distribution and returning to ordinary tables; inspect the operation-specific restrictions before running them.

The extension supports distributed schemas, query pushdown, repartitioned joins and distributed columnar tables. Columnar distribution needs `kingres_columnar` 0.2, and does not support every online table operation or bucket splitting. Reference tables remain row storage. The shared `kingres` schema can coexist with the other family extensions.

### Upgrade and Correctness Boundaries

Distribution 0.1.1 fixes wrong answers when an outer-join arm contains multiple distributed tables and outer ON equalities incorrectly pair their buckets. Version 0.1.0 can hit this through default pushdown. Until every server is updated, use `SET kingres_shard.enable_pushdown = off`; disabling only a join-specific switch is insufficient. Replace the matching same-major binaries on every server and restart. The 0.1.0-to-0.1.1 distribution update keeps SQL version 0.9 and requires no ALTER EXTENSION step.

For an upgrade from an older extension SQL version, update matching libraries on every node, restart, then promptly apply the supplied SQL chain in each database on every node. Distributed scans/fan-out writes can fail while SQL objects lag behind libraries; bucket moves require the current version on all active primaries. During a mixed-version upgrade disable `kingres_shard.enable_pushdown`, `kingres_shard.enable_bulk_routing`, `kingres_shard.enable_copy_routing` and `kingres_shard.enable_colocated_insert_select`, restoring them only after all nodes match. Early development 0.5 scripts changed in place; inspect their documented catalog repair before relying on the ordinary update chain.

Without the opt-in protocol described below, two-phase commit alone does not provide a global snapshot. Groups, and even scans within one statement, can see different snapshots; SERIALIZABLE applies per node. The control plane now implements failover and switchover, but automatic failover defaults off, and simultaneous failures or failure during rebalance lack cluster-level testing. Test recovery and possible data loss on the intended topology. Cross-major rolling upgrades and downgrade rollback are unsupported.

### 0.10: Extension Registry and Feature Locks

`kingres.supported_extensions` exposes the registry compiled into the library. Managed extension CREATE, UPDATE and DROP operations are coordinated across nodes, which must agree on versions, libraries, preload and schema trust. `kingres.extension_registry` records installation state and `kingres.feature_set` reports features in use or locked. Query the actual registry rather than inferring today's allowlist from an older abbreviated README list.

Unlisted or explicitly refused extensions fail. A superuser enabling `kingres_shard.allow_unlisted_extensions` permits only an unlisted extension installed as unmanaged on this node; it neither bypasses an explicit refusal nor supplies distributed support. Locked sharding, moves, partitioning and other operations are refused. Class `KE` errors require changed configuration or state, not unchanged retries.

Distribution 0.2.0 also extends repartitioned joins and UPDATE FROM/DELETE USING on shard groups. After installing new libraries, apply the 0.9-to-0.10 SQL upgrade on every node. Disable `kingres_shard.enable_repartition_join` and `kingres_shard.enable_write_from` while versions differ, together with the existing routing-switch and traffic-stop requirements. Two-phase commit still does not provide a cross-group atomic snapshot.

### Distribution 0.2.1

SQL version remains 0.10. The distribution fixes losing a changed preload list while copying a standby and restores bundled pg_cron. Upgrade every server before enabling that scheduler; its managed configuration, target database and required restart sequence are checked by the extension registry. A library cannot be removed while one of its settings remains stored. This does not remove the existing mixed-version or global-snapshot limits.

### 0.12: Atomic Visibility

Distribution 0.4.0 updates this extension through SQL 0.11 to 0.12. Version 0.11 adds `kingres.lock_table_everywhere` and `kingres.copy_table_cut` for coordinated maintenance and distributed table snapshots. Apply the supplied SQL chain on every node after installing the matching kernel/libraries.

Version 0.12 adds opt-in `kingres_shard.atomic_visibility`, with modes `off`, `record`, `observe` and `enforce`, controlled through `kingres.av_set_mode`. The default remains off. Recording supplies transaction-member evidence; observation measures violations without enforcing the read result. Enforcement validates snapshots for covered multi-group, top-level, read-only `READ COMMITTED` SELECT statements. It has specific restrictions on cursors, functions, repartitioned joins and transactions that already wrote; it is not a general global serializable snapshot.

Review the complete protocol settings and all-node readiness before enabling enforcement. Missing evidence, timeout or an uncovered strict-mode statement can fail with `KS024`, `KS023` or `KS025`. The new mode does not remove the earlier mixed-version, recovery and downgrade restrictions.
