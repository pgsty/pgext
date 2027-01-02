## Usage

Sources:

- [README.md](https://github.com/weathership/impala_fdw/blob/32d5041f34b1ef0ea7f909a35ec08ab54e62b6c7/README.md)
- [impala_fdw.control](https://github.com/weathership/impala_fdw/blob/32d5041f34b1ef0ea7f909a35ec08ab54e62b6c7/impala_fdw.control)
- [LICENSE](https://github.com/weathership/impala_fdw/blob/32d5041f34b1ef0ea7f909a35ec08ab54e62b6c7/LICENSE)
- [Makefile](https://github.com/weathership/impala_fdw/blob/32d5041f34b1ef0ea7f909a35ec08ab54e62b6c7/Makefile)
- [sql/impala_fdw--0.1.1.sql](https://github.com/weathership/impala_fdw/blob/32d5041f34b1ef0ea7f909a35ec08ab54e62b6c7/sql/impala_fdw--0.1.1.sql)
- [src/impala_fdw.c](https://github.com/weathership/impala_fdw/blob/32d5041f34b1ef0ea7f909a35ec08ab54e62b6c7/src/impala_fdw.c)
- [src/exec_impala.cpp](https://github.com/weathership/impala_fdw/blob/32d5041f34b1ef0ea7f909a35ec08ab54e62b6c7/src/exec_impala.cpp)
- [src/exec_kudu.cpp](https://github.com/weathership/impala_fdw/blob/32d5041f34b1ef0ea7f909a35ec08ab54e62b6c7/src/exec_kudu.cpp)

`impala_fdw` exposes remote Kudu data as PostgreSQL foreign tables. The project targets PostgreSQL 16. Its README still describes a scaffold, but the source at this commit implements both the HS2 and Kudu scan callbacks. Treat this as a preview.

### Read an existing table

Install the module built with Apache Thrift and Boost, then connect as a superuser for this setup. The example assumes an isolated local Impala HS2 service without authentication and a Kudu-backed `default.events` table with matching columns.

```sql
CREATE EXTENSION impala_fdw;
CREATE SERVER impala_lab FOREIGN DATA WRAPPER impala_fdw
  OPTIONS (host '127.0.0.1', port '21050', auth 'nosasl');
CREATE USER MAPPING FOR CURRENT_USER SERVER impala_lab;
CREATE FOREIGN TABLE kudu_events (id bigint, label text)
  SERVER impala_lab
  OPTIONS (database 'default', table 'events', access 'impala_sql');
SELECT id, label FROM kudu_events WHERE id = 42;
```

### Access and privileges

Use `nosasl` only in an isolated test environment. With Kerberos, configure the principal and credentials in the user mapping. Give readers only the required server `USAGE` and table `SELECT` rights and a suitable mapping.

The `impala_sql` path sends queries through HS2. Direct `kudu_scan` access requires a build linked with `libkudu_client` and reachable Kudu masters. Check the selected path with `EXPLAIN`. Restrict access to `impala_fdw_exec` because it can change remote range partitions.
