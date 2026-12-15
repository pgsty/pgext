## Usage

Sources:

- [README](https://github.com/relytcloud/pg_ducklake/blob/v1.1.0/README.md)
- [Release 1.1.0](https://github.com/relytcloud/pg_ducklake/releases/tag/v1.1.0)
- [Documentation](https://github.com/relytcloud/pg_ducklake/tree/v1.1.0/pg_ducklake/docs)
- [pg_ducklake.control](https://github.com/relytcloud/pg_ducklake/blob/v1.1.0/pg_ducklake/pg_ducklake.control)
- [pg_ducklake--1.0.3--1.1.0.sql](https://github.com/relytcloud/pg_ducklake/blob/v1.1.0/pg_ducklake/sql/pg_ducklake--1.0.3--1.1.0.sql)
- [settings.md](https://github.com/relytcloud/pg_ducklake/blob/v1.1.0/pg_ducklake/docs/settings.md)

`pg_ducklake` adds DuckLake tables to PostgreSQL. DuckLake metadata lives in PostgreSQL while table data is stored in Parquet and queried through DuckDB, giving PostgreSQL SQL clients access to lakehouse features such as snapshots, time travel, partitioning, sort keys, and external object storage.

Version 1.1.0 adds PostgreSQL 19 support. PGSTY packages cover PostgreSQL 15–19. Add `pg_ducklake` to `shared_preload_libraries` and restart PostgreSQL before creating the extension.

On PostgreSQL 19, preloading both `pg_duckdb` 1.2.3 and `pg_ducklake` 1.1.0 caused intermittent catalog initialization failures in PGSTY tests. Prefer separate instances. If both must run in one instance, test `ducklake.threads = 1` before deployment. All 40 single-thread trials passed.

### Create A DuckLake Table

```sql
CREATE EXTENSION pg_ducklake;

CREATE TABLE events (
  id int,
  kind text,
  ts timestamptz
) USING ducklake;

INSERT INTO events VALUES
  (1, 'login', now()),
  (2, 'click', now());

SELECT * FROM events ORDER BY id;
```

Set a table path explicitly when data should live outside the default path:

```sql
CREATE TABLE lake_events (
  id int,
  payload jsonb
) USING ducklake WITH (
  ducklake.table_path = 's3://my-bucket/prefix/'
);
```

### Time Travel

In `psql` with autocommit enabled, capture the snapshot before deleting a row. For the two rows above the historical count is 2 and the sum is 3.

```sql
SELECT max(snapshot_id) AS before_delete
FROM ducklake.ducklake_snapshot \gset

DELETE FROM events WHERE id = 1;

SELECT count(*), sum(r['id']::integer)
FROM ducklake.time_travel('events', :before_delete::bigint) AS r;
```

### Convert And Load Data

Create DuckLake tables from existing PostgreSQL heap tables or external data readers:

```sql
CREATE TABLE row_store AS
SELECT i AS id, 'hello pg_ducklake' AS msg
FROM generate_series(1, 10000) AS i;

CREATE TABLE col_store USING ducklake AS
SELECT * FROM row_store;

CREATE TABLE titanic USING ducklake AS
SELECT * FROM ducklake.read_csv('https://raw.githubusercontent.com/datasciencedojo/datasets/master/titanic.csv');
```

### Inlining, Partitioning, And Maintenance

Small writes are inlined in metadata by default to avoid creating many tiny Parquet files. Tune the row limit or flush explicitly:

```sql
CALL ducklake.set_option('data_inlining_row_limit', 100);
SELECT * FROM ducklake.flush_inlined_data('events'::regclass);
```

Partition and sort tables for pruning and analytics:

```sql
CALL ducklake.set_partition('events'::regclass, 'bucket(4, id)', 'month(ts)');
CREATE INDEX ON events USING ducklake_sorted (id, ts);
```

Run maintenance on demand when automatic background maintenance is not enough:

```sql
SELECT * FROM ducklake.merge_adjacent_files('events'::regclass);
CALL ducklake.set_option('expire_older_than', '7 days');
SELECT * FROM ducklake.expire_snapshots();
SELECT * FROM ducklake.cleanup_old_files();
```

### External DuckDB Access

DuckDB clients can attach the same DuckLake metadata:

```sql
INSTALL ducklake;
LOAD ducklake;
ATTACH 'ducklake:postgres:dbname=postgres host=localhost' AS my_ducklake
  (METADATA_SCHEMA 'ducklake');

SELECT * FROM my_ducklake.public.events;
```

### Caveats

- Cloud credentials are stored through a `ducklake_secret` foreign server and per-user mappings; protect those catalog objects like other database secrets.
- For incremental heap-to-DuckLake conversion, upstream points to the separate `pg_duckpipe` project.

### 1.0.3 Correctness and Snapshot Fixes

Version 1.0.3 fixes auto_explain interactions that could fail queries, execute INSERT twice or crash, and fixes filtering and joins on non-C text collations plus pruning of real columns. Background maintenance retains replaced files until delete_older_than permits deletion, protecting older readers. Direct inserts and COPY FROM STDIN now preserve numeric/array values and update column statistics correctly. Re-running a secret helper replaces a secret of the same type and scope, rather than leaving a duplicate that shadows new credentials.

### Upgrade to 1.1.0

After installing the matching binaries and restarting PostgreSQL, run `ALTER EXTENSION pg_ducklake UPDATE TO '1.1.0'` in each database running 1.0.3. Verify existing rows and snapshot reads. The upgrade adds operators for expressions using fields such as `r['id']` and the new release supports `TRUNCATE` on DuckLake tables.
