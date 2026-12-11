## Usage

Sources:

- [ColdFront v1.0.0 release](https://github.com/pgEdge/coldfront/releases/tag/v1.0.0)
- [Runtime and installation](https://github.com/pgEdge/coldfront/blob/v1.0.0/README.md)
- [Control](https://github.com/pgEdge/coldfront/blob/v1.0.0/extension/coldfront/coldfront.control)
- [SQL definitions](https://github.com/pgEdge/coldfront/blob/v1.0.0/extension/coldfront/coldfront--1.0.sql)
- [Tiered usage](https://github.com/pgEdge/coldfront/blob/v1.0.0/docs/usage_tiered.md)
- [Decoupled usage](https://github.com/pgEdge/coldfront/blob/v1.0.0/docs/usage_decoupled.md)
- [Application privileges](https://github.com/pgEdge/coldfront/blob/v1.0.0/docs/connecting.md)
- [Caveats](https://github.com/pgEdge/coldfront/blob/v1.0.0/docs/caveats.md)
- [Column types](https://github.com/pgEdge/coldfront/blob/v1.0.0/docs/supported_types.md)
- [Compaction](https://github.com/pgEdge/coldfront/blob/v1.0.0/docs/compaction.md)

`coldfront` presents hot PostgreSQL partitions and writable Apache Iceberg data through one SQL relation. Release v1.0.0 is the first production release; its SQL/control version remains `1.0`. It supports PostgreSQL 16–18. Tiered mode archives older partitions; decoupled mode stores all rows in Iceberg; the separate partitioner can manage native PostgreSQL partitions without a cold tier.

### Enable the Runtime

Use the release's matching dependencies: patched `pg_duckdb` on DuckDB 1.5.4 and patched `duckdb-iceberg`. An arbitrary upstream DuckDB build is not the supported combination. Configure PostgreSQL and restart it:

```conf
shared_preload_libraries = 'pg_duckdb,coldfront'
duckdb.allow_unsigned_extensions = true
duckdb.autoinstall_known_extensions = false
duckdb.postgres_role = 'coldfront_duckdb'
coldfront.warehouse = 'wh'
coldfront.lakekeeper_endpoint = 'http://lakekeeper:8181/catalog'
```

The unsigned setting permits the release's locally built Iceberg component; disabling automatic installation prevents replacement with an unpatched component. As a superuser, create the role once per cluster and the extensions in each database:

```sql
CREATE ROLE coldfront_duckdb NOLOGIN;
CREATE EXTENSION pg_duckdb;
CREATE EXTENSION coldfront;
```

Bootstrap the Lakekeeper catalog, warehouse and object store separately. Configure the documented S3/Azure storage secret or vended-credential path; credentials are not supplied by installing the extension. The control file fixes schema `coldfront` and disallows relocation.

### Archive a Partitioned Table

```sql
CREATE TABLE events (
    id bigint GENERATED ALWAYS AS IDENTITY,
    ts timestamptz NOT NULL,
    status text,
    data jsonb,
    PRIMARY KEY (id, ts)
) PARTITION BY RANGE (ts);

CREATE TABLE events_2026_12 PARTITION OF events
    FOR VALUES FROM ('2026-12-01') TO ('2027-01-01');
```

Register the table with the separate executable, then schedule the archiver:

```bash
archiver register --table events --period monthly --hot-period "1 month"
archiver
```

Until a partition ages beyond the hot period, it remains a normal partitioned table. The first archive renames the heap to `_events`, installs the `events` view, exports cold partitions and advances the watermark. An optional retention period permanently removes old cold rows and must exceed the hot period; omitting it retains cold data indefinitely. An enforced inbound foreign key over archivable rows blocks partition detachment: redesign that relationship before tiering.

```sql
SELECT id, ts, status FROM events ORDER BY ts DESC LIMIT 20;
SET coldfront.allow_mixed_writes = off;
UPDATE events SET status = 'reviewed'
WHERE ts >= '2026-12-01' AND id = 42;
```

Strict mode rejects ambiguous cross-tier writes. The default permits them, but a commit spanning PostgreSQL and Iceberg is not crash-atomic.

### Create an Iceberg-Only Table

Create the namespace in its own committed transaction, without PostgreSQL writes in that transaction. In ordinary autocommit mode, execute:

```sql
SELECT coldfront.create_iceberg_namespace('public');

SELECT coldfront.create_iceberg_table(
    p_schema => 'public',
    p_table => 'events_archive',
    p_columns => '[
      {"name":"id","type":"bigint"},
      {"name":"ts","type":"timestamptz"},
      {"name":"status","type":"text"},
      {"name":"data","type":"jsonb"}
    ]'::jsonb,
    p_partition_cols => '{month(ts)}'
);

INSERT INTO events_archive VALUES (1, now(), 'new', '{"source":"demo"}');
SELECT * FROM events_archive;
```

The call creates an external Iceberg table, a PostgreSQL wrapper view and a registry entry. DML goes to Iceberg. Existing external tables can instead be adopted with `coldfront.adopt_iceberg_table()`; consult its type and ownership restrictions before adoption.

### Privileges and Maintenance

For an existing application role, an administrator calls `coldfront.grant_app_access(regrole)` after registering its relations. The helper grants the documented DuckDB role, selected function/configuration privileges and access derived from the registry; it grants neither superuser nor server-file access. It is not callable by PUBLIC. Installing ColdFront does not schedule `archiver`, `partitioner`, or `compactor`.

Run the compactor to rewrite small files and position-delete files after cold updates/deletes. Snapshot expiry and orphan deletion are opt-in destructive operations; their age windows must exceed active readers and uploads. Shortening retention or removing Iceberg data requires a recovery plan for the external catalog and object store.

### Transaction and Type Boundaries

The cold tier holds one Iceberg snapshot for the entire transaction, even at READ COMMITTED; the hot tier follows PostgreSQL isolation. Both tiers expose the transaction's own writes. Mixed writes require `duckdb.unsafe_allow_mixed_transactions`, which some cross-tier statements enable locally. A crash after Iceberg PRE_COMMIT but before PostgreSQL's commit record can leave only the cold write committed. Uploaded files can also remain orphaned before the catalog commit.

Cold DML has restrictions on `RETURNING`, statement composition and DDL. Use the tagged caveats before migrating application SQL. Supported types include bounded numeric, JSON, many one-dimensional arrays and pgvector dense vectors, but not arbitrary enums/composites/ranges or unbounded numeric. A `jsonb` column now remains `jsonb`; cold-side ordering and several comparisons, grouping expressions and computed writes still differ from PostgreSQL or are refused. Hot-only PostgreSQL execution retains its own semantics.

### Backup and Recovery

Extension configuration dumping includes the relation registry, watermark, partition configuration and vector configuration/centroids. It excludes storage credentials and transient bakery claims. A PostgreSQL dump does not copy the Iceberg data or Lakekeeper database. Preserve compatible backups of PostgreSQL, the external catalog and the object store, then reconfigure credentials after restore. A restored registry alone is not a cold-data restore.
