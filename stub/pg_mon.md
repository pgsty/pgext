## Usage

Sources:

- [CHANGELOG.md](https://api.pgxn.org/src/pg_mon/pg_mon-1.1.0/CHANGELOG.md)
- [pg_mon.control](https://api.pgxn.org/src/pg_mon/pg_mon-1.1.0/pg_mon.control)
- [pg_mon--1.0--1.1.sql](https://api.pgxn.org/src/pg_mon/pg_mon-1.1.0/pg_mon--1.0--1.1.sql)
- [README.md](https://api.pgxn.org/src/pg_mon/pg_mon-1.1.0/README.md)

`pg_mon` collects execution-time and row-count histograms by database, user and query on PostgreSQL 15–19. Append `pg_mon` to `shared_preload_libraries` and restart PostgreSQL. For a fresh installation, run the following as a superuser.

```sql
CREATE EXTENSION pg_mon;
SELECT dbid, userid, queryid, total_time, hist_time_ubounds, hist_time_freq
FROM pg_mon
ORDER BY total_time DESC LIMIT 10;
```

Release 1.1.0 installs SQL version 1.1. By default, only superusers and members of `pg_read_all_stats` can read the view. Only superusers can call `pg_mon_reset()`.

When upgrading from 1.0, save and drop dependent views first. Install the files, restart and run `ALTER EXTENSION pg_mon UPDATE` in each database. Recreate dependent views for the new `userid` and `dbid` columns and `bigint[]` histograms.
