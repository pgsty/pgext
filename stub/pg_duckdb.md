## Usage

Sources:

- [README.md](https://github.com/duckdb/pg_duckdb/blob/v1.2.3/README.md)
- [pg_duckdb.control](https://github.com/duckdb/pg_duckdb/blob/v1.2.3/pg_duckdb.control)
- [sql/pg_duckdb--1.2.2--1.2.3.sql](https://github.com/duckdb/pg_duckdb/blob/v1.2.3/sql/pg_duckdb--1.2.2--1.2.3.sql)
- [docs/settings.md](https://github.com/duckdb/pg_duckdb/blob/v1.2.3/docs/settings.md)
- [docs/foreign_tables.md](https://github.com/duckdb/pg_duckdb/blob/v1.2.3/docs/foreign_tables.md)
- [docs/transactions.md](https://github.com/duckdb/pg_duckdb/blob/v1.2.3/docs/transactions.md)
- [docs/gotchas_and_syntax.md](https://github.com/duckdb/pg_duckdb/blob/v1.2.3/docs/gotchas_and_syntax.md)

`pg_duckdb` 1.2.3 embeds DuckDB 2.0.1 for analytical queries over PostgreSQL tables and external files. Install files matching the server major; upstream provides PostgreSQL 14–19 support. It requires cluster preload and is not relocatable.

### Enable and Query

Add the library to the existing setting and restart PostgreSQL:

```ini
shared_preload_libraries = 'pg_duckdb'
```

As a superuser, install it and inspect a representative query:

```sql
CREATE EXTENSION pg_duckdb;
CREATE TABLE orders (category text, amount numeric);
INSERT INTO orders VALUES ('a', 10), ('a', 20), ('b', 5);
SET duckdb.force_execution = true;
EXPLAIN SELECT category, sum(amount) FROM orders GROUP BY category;
SELECT category, sum(amount) FROM orders GROUP BY category;
SET duckdb.force_execution = false;
```

DuckDB-only functions and remote operations can select DuckDB automatically. `read_parquet`, `read_csv` and `read_json` read external files; `duckdb.create_simple_secret` configures storage credentials.

### Foreign Tables in 1.2.3

The SQL upgrade creates a `duckdb` foreign server and grants its usage to PUBLIC. Read-only foreign tables support Parquet, CSV and JSON, with a required location and optional format/reader options:

```sql
CREATE FOREIGN TABLE external_orders (
  category text,
  amount double precision
) SERVER duckdb OPTIONS (location 's3://example-bucket/orders.parquet');
SELECT * FROM external_orders;
```

An empty column list requests schema inference and accesses the location during creation; explicitly declared columns avoid that inference access. File access and secrets are resolved for the querying role. SQL table privileges alone do not grant remote credentials. Restrict both database privileges and the external storage permissions.

### Configuration and Boundaries

`duckdb.postgres_role` controls who may execute DuckDB and manage its secrets; by default only superusers may do so. Local filesystem access also depends on PostgreSQL server-file roles and DuckDB settings. Grant membership deliberately and keep secrets out of shared query history.

`duckdb.async_threads` controls asynchronous I/O separately from worker threads: the default is -1 and zero disables its pool. `duckdb.ieee_floating_point_ops` defaults to false. On PostgreSQL 15 and later, the reserved settings prefix rejects unknown DuckDB settings; obsolete startup options can prevent a session from starting.

A transaction must not write both PostgreSQL and DuckDB tables or mix DDL for both engines. Keep `duckdb.unsafe_allow_mixed_transactions` disabled; partial commits can otherwise break consistency. DuckDB execution inside PostgreSQL functions remains disabled by default because its unsafe mode can crash.

### Upgrade

Before upgrading from 1.2.2, check for a foreign server named `duckdb`. Resolve any name conflict before the SQL update. Version 1.2.3 renames `duckdb.json` to `duckdb.any_json`, so review SQL that refers to the old type name. Install the matching libraries, restart PostgreSQL to load them, then run the following in each database that uses the extension.

```sql
ALTER EXTENSION pg_duckdb UPDATE TO '1.2.3';
SELECT extversion FROM pg_extension WHERE extname = 'pg_duckdb';
```
