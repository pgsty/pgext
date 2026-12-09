## Usage

Sources:

- [edb_stat_statements--1.0.sql](https://github.com/geldata/gel/blob/9fddca7ed6740df98444fb57d16e9eb46bd66774/edb_stat_statements/edb_stat_statements--1.0.sql)
- [edb_stat_statements.control](https://github.com/geldata/gel/blob/9fddca7ed6740df98444fb57d16e9eb46bd66774/edb_stat_statements/edb_stat_statements.control)
- [Makefile](https://github.com/geldata/gel/blob/9fddca7ed6740df98444fb57d16e9eb46bd66774/edb_stat_statements/Makefile)
- [edb_stat_statements.c](https://github.com/geldata/gel/blob/9fddca7ed6740df98444fb57d16e9eb46bd66774/edb_stat_statements/edb_stat_statements.c)
- [LICENSE](https://github.com/geldata/gel/blob/9fddca7ed6740df98444fb57d16e9eb46bd66774/LICENSE)

Tracks planning and execution statistics for Gel (EdgeDB) queries.

### Enable and Use

```sql
CREATE EXTENSION edb_stat_statements;
SELECT * FROM edb_stat_statements_info;
```

Use the module built for the Gel PostgreSQL backend, add `edb_stat_statements` to `shared_preload_libraries` and restart. Create the SQL objects as a superuser. `edb_stat_statements` shows tracked statements and their resource counters. Restrict access to query text and retain the reset function's restricted privileges.
