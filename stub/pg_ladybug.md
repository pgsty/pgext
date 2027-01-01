## Usage

Sources:

- [PostgreSQL integration](https://docs.ladybugdb.com/integrations/postgres/)
- [Setup and query examples for v0.21.2](https://github.com/LadybugDB/pg_ladybug/blob/v0.21.2/README.md)
- [Extension control file](https://github.com/LadybugDB/pg_ladybug/blob/v0.21.2/pg_ladybug.control)
- [Release notes](https://github.com/LadybugDB/pg_ladybug/releases/tag/v0.21.2)
- [Ladybug engine v0.21.2](https://github.com/LadybugDB/ladybug/releases/tag/v0.21.2)
- [PostgreSQL connector source](https://github.com/LadybugDB/extensions/tree/bf74ab654af6bd40a0e3208ac4e8bcf5cb45a7a0/pg_client)

`pg_ladybug` uses the embedded Ladybug engine to plan Cypher queries over PostgreSQL tables. PostgreSQL executes the generated SQL through SPI. Release 0.21.2 is experimental and installs SQL version `1.0` in the fixed `ladybug` schema.

### Install and check the extension

Use the package for your PostgreSQL major version. For PG17 and PG18, replace `<PG>` with `17` or `18` in the RPM name `pg_ladybug_<PG>` or the DEB name `postgresql-<PG>-pg-ladybug`. Each package includes a private copy of `liblbug` 0.21.2 and the `pg_client` 0.21.0 connector built against the platform's `libpq`. No separate Ladybug installation, preload or restart is required.

Connect as a superuser to an empty test database. The query should return version `1.0` and schema `ladybug`.

```sql
CREATE EXTENSION pg_ladybug;
SELECT extversion, extnamespace::regnamespace
FROM pg_extension WHERE extname = 'pg_ladybug';
```

### Query a node table

Set `ladybug.storage_path` before the first engine call. An empty value keeps this example in memory. Set `ladybug.pg_connstr` to a connection back to the same database. Adjust the socket, port, database and role to match your server. Both settings require superuser privileges by default. Run the statements with autocommit enabled so the separate connection can see the table.

```sql
SET ladybug.storage_path = '';
SET ladybug.pg_connstr = 'host=/var/run/postgresql port=5432 dbname=postgres user=postgres';

CREATE TABLE node_person (id int PRIMARY KEY, name text, age int);
INSERT INTO node_person VALUES (1, 'Ada', 34), (2, 'Lin', 25);
SELECT ladybug.register_node('Person', 'node_person', 'id');
SELECT * FROM ladybug.list_labels();

SELECT ladybug.pushed_sql(
  'MATCH (n:node_person) RETURN n.name, n.age ORDER BY n.age'
);
SELECT * FROM ladybug.cypher(
  'MATCH (n:node_person) RETURN n.name, n.age ORDER BY n.age'
) AS t(name text, age int);
```

Use the table name `node_person` in the pattern, even though the registered label is `Person`. Inspect the SQL with `ladybug.pushed_sql`. The final query returns Lin (25) followed by Ada (34). Declare the output columns because `ladybug.cypher` returns a set of records.

To check the embedded engine and the PostgreSQL execution path separately, run these queries in the same session. The first should return 42 and the second should return 2.

```sql
SELECT * FROM ladybug.cypher('RETURN 42') AS t(n bigint);
SELECT * FROM ladybug.sql_query('SELECT count(*) AS n FROM node_person') AS t(n bigint);
```

### Storage and correctness

- Native Ladybug tables default to `$PGDATA/storage.lbdb`. PostgreSQL WAL does not cover this file. Back it up separately. A single query cannot mix native and PostgreSQL tables in this release.
- Relationship queries can [silently return incorrect rows](https://github.com/LadybugDB/pg_ladybug/issues/3). Check results against SQL before relying on them.
- Avoid using replication for production data. Upstream reports [malformed relationship statements](https://github.com/LadybugDB/pg_ladybug/issues/4), [failures on apostrophes in text](https://github.com/LadybugDB/pg_ladybug/issues/5) and [no incremental replay checkpoint](https://github.com/LadybugDB/pg_ladybug/issues/7).
