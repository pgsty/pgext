## Usage

Sources:

- [pg_extension_base.control (3.7.4)](https://github.com/Snowflake-Labs/pg_lake/blob/v3.7.4/pg_extension_base/pg_extension_base.control)
- [pg_lake 3.7.4](https://github.com/Snowflake-Labs/pg_lake/releases/tag/v3.7.4)
- [3.7.0 pg_extension_base.control](https://github.com/Snowflake-Labs/pg_lake/blob/v3.7.0/pg_extension_base/pg_extension_base.control)
- [3.7.0 v3.7.0](https://github.com/Snowflake-Labs/pg_lake/releases/tag/v3.7.0)

- [Official pg_extension_base README](https://github.com/Snowflake-Labs/pg_lake/blob/v3.6.0/pg_extension_base/README.md)
- [Version 3.6 control file](https://github.com/Snowflake-Labs/pg_lake/blob/v3.6.0/pg_extension_base/pg_extension_base.control)
- [SQL API definition](https://github.com/Snowflake-Labs/pg_lake/blob/v3.6.0/pg_extension_base/pg_extension_base--1.6.sql)
- [3.4 to 3.5 worker-state upgrade](https://github.com/Snowflake-Labs/pg_lake/blob/v3.6.0/pg_extension_base/pg_extension_base--3.4--3.5.sql)
- [pg_lake build and preload guide](https://github.com/Snowflake-Labs/pg_lake/blob/v3.6.0/docs/building-from-source.md)

- [Upstream 3.6.0](https://github.com/Snowflake-Labs/pg_lake/releases/tag/v3.6.0)
- [3.5 to 3.6 SQL](https://github.com/Snowflake-Labs/pg_lake/blob/v3.6.0/pg_extension_base/pg_extension_base--3.5--3.6.sql)

`pg_extension_base` is Snowflake's infrastructure extension for other PostgreSQL extensions. It provides control-file-driven library preloading, database-scoped lifecycle workers, dependency-aware updates, and short-lived attached workers. Application users normally install it as a dependency of `pg_lake`; extension developers use its C and SQL APIs directly.

Release `3.7.4` supports PostgreSQL 16–19. This component uses SQL version `3.7`.

### Enable the Infrastructure

`pg_extension_base` must be preloaded before extensions can use its startup machinery:

```ini
shared_preload_libraries = 'pg_extension_base'
```

Restart PostgreSQL, then create it in a database that hosts dependent extensions:

```sql
CREATE EXTENSION pg_extension_base;

SELECT * FROM extension_base.list_preload_libraries();
SELECT * FROM extension_base.list_base_workers();
```

### Extension-Developer Workflow

A dependent extension can request startup loading with a control-file directive:

```text
requires = 'pg_extension_base'
module_pathname = '$libdir/my_extension'
#!shared_preload_libraries
```

To attach a database lifecycle worker, define an internal C function and register it during extension installation:

```sql
CREATE FUNCTION my_extension.main_worker(internal)
RETURNS internal
LANGUAGE C
AS 'MODULE_PATHNAME', 'my_extension_main_worker';

SELECT extension_base.register_worker(
    'my_extension_main',
    'my_extension.main_worker'
);
```

The base infrastructure starts the worker after server startup, `CREATE EXTENSION`, or creation of a database from a template, and attempts to stop it for `DROP EXTENSION` or `DROP DATABASE`.

### SQL API Index

- `extension_base.list_preload_libraries()`: reports extension/library pairs discovered for startup loading.
- `extension_base.register_worker(name, regproc)` and `deregister_worker(name)`: manage lifecycle-worker registrations; public execution is revoked.
- `extension_base.list_base_workers()`: reports database, extension, PID, and restart state for base workers.
- `extension_base.list_database_starters()`: reports per-database starter processes.
- `extension_base.run_attached(command, dbname)`: runs a command in a short-lived worker, optionally in another database, and returns command IDs and tags.

### Operational Boundaries

- Lifecycle worker functions run as superuser and outside a transaction. They must start their own transactions, check interrupts, and avoid trusting user-controlled SQL.
- Worker termination around failed `DROP` operations is best effort; worker code must tolerate the extension briefly disappearing or a stop being reversed.
- `run_attached` is for bounded work that may commit independently of the caller. It is not a detached job queue for long-running tasks.
- Version `3.5` adds `failure_count` to `extension_base.list_base_workers()` so worker restart backoff can be observed. Its upgrade drops and recreates that function; review dependent database objects and explicit grants before migration.

### Upstream 3.6.0

Upstream 3.6.0 adds PostgreSQL 19 support and uses DuckDB 1.5.6. Deploy matching libraries and `pgduck_server`, keep `pg_extension_base` preloaded, restart loaded processes and apply the supplied SQL updates to version 3.6. This component's 3.5-to-3.6 SQL migration is empty; the matching runtime and its dependencies still need the coordinated release upgrade.

### Upgrading to 3.7.4

3.7.0 introduced SQL version 3.7. When upgrading from 3.7.3, replace the family libraries and `pgduck_server` together and restart processes holding the old code. Databases already on SQL 3.7 keep that revision. For older installations, apply the supplied SQL scripts in dependency order and check each component’s `extversion`.
