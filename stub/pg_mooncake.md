## Usage

Sources:

- [PGSTY 0.3.5 source archive](https://repo.pigsty.io/ext/src/pg_mooncake-0.3.5-source.tar.gz)
- [PGSTY pg_mooncake](https://github.com/pgsty/pg_mooncake)
- [pg_duckdb 1.2.3](https://github.com/duckdb/pg_duckdb/blob/v1.2.3/sql/pg_duckdb--1.2.2--1.2.3.sql)
- [0.3.4 setup and upgrades](https://github.com/pgsty/pg_mooncake/blob/v0.3.4/README.md)
- [0.3.4 SQL procedures](https://github.com/pgsty/pg_mooncake/blob/v0.3.4/src/functions.rs)
- [0.3.4 dependency guard](https://github.com/pgsty/pg_mooncake/blob/v0.3.4/src/sql/bootstrap.sql)
- [0.3.4 release](https://github.com/pgsty/pg_mooncake/releases/tag/v0.3.4)

`pg_mooncake` maintains read-only columnstore mirrors of PostgreSQL tables through logical replication into Arrow and Parquet/Iceberg storage. The PGSTY 0.3.5 package for EL9/10, Debian and Ubuntu supports PostgreSQL 15–19 and requires `pg_duckdb` 1.2.3 or later with scanner 0.0.6. Match the scanner to the platform and embedded DuckDB version. The reference build uses DuckDB 2.0.1. The 0.3.5 source archive labels the build a release candidate. The linked GitHub release covers 0.3.4.

### Configure and Enable

An administrator must retain existing preload entries, add both libraries in this order and restart PostgreSQL:

```ini
shared_preload_libraries = 'pg_duckdb,pg_mooncake'
wal_level = logical
duckdb.allow_unsigned_extensions = true
mooncake.extension_repository = '/usr/pgsql-17/share/extension/pg_mooncake'
```

Use the absolute directory from the target server's `pg_config --sharedir`, followed by `/extension/pg_mooncake`; the example is an EL PostgreSQL 17 path. The local scanner works with community extensions disabled. Install using a superuser in a fresh session:

```sql
CREATE EXTENSION pg_mooncake CASCADE;
```

The dependency version is checked. Configure enough replication slots, WAL senders and workers. Source connections need authentication, table access and replication/publication privileges.

### Mirror and Inspect

Run mirror creation as a standalone command in a writable session, after source DDL commits:

```sql
CREATE TABLE trades (id bigint PRIMARY KEY, symbol text, price real);
CALL mooncake.create_table('trades_analytics', 'trades');
INSERT INTO trades VALUES (1, 'AMZN', 207), (2, 'AMZN', 210);
SELECT symbol, avg(price) FROM trades_analytics GROUP BY symbol;
SELECT * FROM mooncake.list_tables();
CALL mooncake.create_snapshot('trades_analytics');
CALL mooncake.optimize_table('trades_analytics', 'full');
```

Write to the source table; the mirror is not writable. Use the `src_uri` argument for a remote source. Fresh reads and snapshots use the source server's WAL position. External Iceberg readers see published snapshots, while local queries can also see buffered data.

### Durability and Upgrades

The 0.3.5 package includes direct upgrades from 0.3.0 through 0.3.4. Complete the 0.3.0 WAL precautions below before switching binaries. Back up the databases and mirror storage. Install the matching packages, check `mooncake.extension_repository` and restart PostgreSQL. Update older `pg_duckdb` installations in each database, then refresh scanner 0.0.6 in each cache once sessions using the old scanner have exited. Skip the first statement when the dependency is already at 1.2.3 or a newer compatible version.

```sql
ALTER EXTENSION pg_duckdb UPDATE TO '1.2.3';
SELECT duckdb.raw_query(format('FORCE INSTALL mooncake FROM %L', current_setting('mooncake.extension_repository')));
```

Reconnect before updating the mirror extension and checking both SQL versions.

```sql
ALTER EXTENSION pg_mooncake UPDATE TO '0.3.5';
SELECT extname, extversion FROM pg_extension WHERE extname IN ('pg_mooncake', 'pg_duckdb');
```

Take a fresh snapshot of every mirror before using it for backup or migration. From the WAL-based 0.3.0, first stop source writers, compare every mirror against its source, and verify snapshots under the old binaries. Stop PostgreSQL cleanly and preserve complete storage backups and the old `_wal` offline before starting the new worker. Follow the tagged per-database procedure; a new snapshot cannot recover old WAL already lost. Rebuild unverifiable mirrors from authoritative sources.

### Storage and Lifecycle

For physical backups or streaming standbys, set `mooncake.data_directory` outside `PGDATA` before creating mirrors, give each instance private storage and back it up separately. Logical dumps do not preserve Moonlink data or replication state. Protect source connection strings and metadata files.

Before renaming or dropping a database with mirrors, drop its mirrors, commit and run `SELECT mooncake._reconcile_drops()` while the worker is available. Existing leaf partitions receive full replica identity during setup; later partition changes require separate handling. Monitor slot lag and retained WAL, and verify cleanup before discarding source data.

### Exporting rows in 0.3.5

Version 0.3.5 supports direct `COPY TO` from a mirror and checks column privileges. It rejects exports that require row-level filtering or could include rows from inheritance children. Load the exported data into a writable table with compatible columns. Mirrors reject `COPY FROM`. For disaster recovery, restore the sources and recreate the mirrors.

```sql
COPY trades_analytics (id, symbol, price) TO STDOUT WITH (FORMAT csv, HEADER);
```
