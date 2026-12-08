## Usage

Sources:

- [README.md](https://github.com/mamonaco1973/gcp-postgres-duckdb/blob/edd242e2edead05ddd89f077dcc431a89b3c9cd7/README.md)
- [sas_fdw.control](https://github.com/mamonaco1973/gcp-postgres-duckdb/blob/edd242e2edead05ddd89f077dcc431a89b3c9cd7/sas_fdw/sas_fdw.control)
- [sas_fdw--1.0.sql](https://github.com/mamonaco1973/gcp-postgres-duckdb/blob/edd242e2edead05ddd89f077dcc431a89b3c9cd7/sas_fdw/sas_fdw--1.0.sql)
- [Makefile](https://github.com/mamonaco1973/gcp-postgres-duckdb/blob/edd242e2edead05ddd89f077dcc431a89b3c9cd7/sas_fdw/Makefile)
- [sas_fdw.c](https://github.com/mamonaco1973/gcp-postgres-duckdb/blob/edd242e2edead05ddd89f077dcc431a89b3c9cd7/sas_fdw/src/sas_fdw.c)

`sas_fdw` 1.0 exposes local SAS datasets as read-only foreign tables. It parses `.sas7bdat` and single-dataset `.xpt` files through ReadStat. The upstream environment demonstrates PostgreSQL 18.

### Import a Directory

```sql
CREATE EXTENSION sas_fdw;
CREATE SCHEMA sas_data;
CREATE SERVER sas_files FOREIGN DATA WRAPPER sas_fdw
  OPTIONS (directory '/data/sas7bdat');
IMPORT FOREIGN SCHEMA sas FROM SERVER sas_files INTO sas_data;
```

### Files, Types and Privileges

Run installation as a superuser after installing the matching shared library. No shared preload is documented. `IMPORT FOREIGN SCHEMA` creates one table per readable file; it skips unsupported files with a warning. Query the imported tables with ordinary `SELECT` privileges. Setting `directory` or `filename` requires a superuser or `pg_read_server_files`, and the database server process needs filesystem read access.

SAS formats drive conversion to dates, timestamps, intervals, numbers or text. Special missing values map to `NULL`. Transport files lack a stored row count, so counting them requires parsing the data. Keep input files stable while they are queried.
