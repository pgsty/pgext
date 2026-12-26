## Usage

Sources:

- [Upstream reference manual](https://github.com/bigsql/cassandra_fdw/blob/7bcc00833ffea40352494547ac7af85d001acfd3/doc.pdf)
- [Extension control file](https://github.com/bigsql/cassandra_fdw/blob/7bcc00833ffea40352494547ac7af85d001acfd3/cassandra_fdw.control)
- [Source tree for release 3.1.5](https://github.com/bigsql/cassandra_fdw/tree/7bcc00833ffea40352494547ac7af85d001acfd3)

The original repository is unavailable. The linked BigSQL 3.1.5 snapshot has the same source tree as the original release.

`cassandra_fdw` exposes Cassandra 3+ data as PostgreSQL foreign tables through the Cassandra C/C++ driver. The authoritative server options are `host` (required, optionally comma-separated), `port` (default 9042), and `protocol` (documented default 4).

```sql
CREATE EXTENSION cassandra_fdw;
CREATE SERVER cassandra_server
  FOREIGN DATA WRAPPER cassandra_fdw
  OPTIONS (host '10.0.0.10,10.0.0.11', port '9042', protocol '4');

CREATE USER MAPPING FOR app_user SERVER cassandra_server;
```

Define foreign tables with exact Cassandra keyspace, table, column, and type mappings from the installed version. Pushdown, writes, authentication, TLS, consistency level, paging, and timeout support are not described by the reviewed 2016 reference, so verify each capability from the exact SQL and C driver build rather than assuming normal PostgreSQL semantics.

Remote reads do not participate in PostgreSQL MVCC snapshots or atomic cross-system transactions. Plan for Cassandra consistency, schema changes, partial failures, retries, duplicate effects, driver ABI, node discovery, and network latency. Store credentials in restricted user mappings when the build supports them, restrict server usage, and benchmark predicate pushdown with `EXPLAIN` before production use.
