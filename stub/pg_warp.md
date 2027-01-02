## Usage

Sources:

- [README.md](https://github.com/CharlesScottBradley/pg_warp/blob/3fd6eebc48ed99d164481a6ad763187861a4d953/README.md)
- [pg_warp.control](https://github.com/CharlesScottBradley/pg_warp/blob/3fd6eebc48ed99d164481a6ad763187861a4d953/pg_warp.control)
- [Makefile](https://github.com/CharlesScottBradley/pg_warp/blob/3fd6eebc48ed99d164481a6ad763187861a4d953/Makefile)
- [sql/pg_warp--0.7.1.sql](https://github.com/CharlesScottBradley/pg_warp/blob/3fd6eebc48ed99d164481a6ad763187861a4d953/sql/pg_warp--0.7.1.sql)

`pg_warp` maintains WarpDB mirrors for analytical workloads on PostgreSQL 16–18. Install the matching library and SQL scripts, append `pg_warp` to `shared_preload_libraries` and restart. In a test database, a superuser can create the extension and inspect synchronization state.

```sql
CREATE EXTENSION pg_warp;
SELECT * FROM warp.warpdb_sync_status();
```

Use `warp.warpdb_sync` with a table identifier for the initial snapshot. Verify freshness before enabling query acceleration. Continuous logical streaming requires `wal_level = logical` and replication slots. Monitor retained WAL. The `warpjit` JIT provider is configured separately. Review the upstream MITNC-1.0 terms before deployment.
