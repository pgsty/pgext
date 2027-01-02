## Usage

Sources:

- [README.md](https://api.pgxn.org/src/pg_wal_pressure/pg_wal_pressure-0.3.0/README.md)
- [CHANGELOG.md](https://api.pgxn.org/src/pg_wal_pressure/pg_wal_pressure-0.3.0/CHANGELOG.md)
- [pg_wal_pressure.control](https://api.pgxn.org/src/pg_wal_pressure/pg_wal_pressure-0.3.0/pg_wal_pressure.control)
- [pg_wal_pressure--0.2.0--0.3.0.sql](https://api.pgxn.org/src/pg_wal_pressure/pg_wal_pressure-0.3.0/pg_wal_pressure--0.2.0--0.3.0.sql)
- [pg_wal_pressure--0.3.0.sql](https://api.pgxn.org/src/pg_wal_pressure/pg_wal_pressure-0.3.0/pg_wal_pressure--0.3.0.sql)
- [README.md](https://github.com/apjapj/pg_wal_pressure/blob/3d4e6cb0251e9665d2dcc9001263c1d1c6a95817/README.md)
- [pg_wal_pressure.control](https://github.com/apjapj/pg_wal_pressure/blob/3d4e6cb0251e9665d2dcc9001263c1d1c6a95817/pg_wal_pressure.control)
- [INSTALL.md](https://github.com/apjapj/pg_wal_pressure/blob/3d4e6cb0251e9665d2dcc9001263c1d1c6a95817/INSTALL.md)
- [CHANGELOG.md](https://github.com/apjapj/pg_wal_pressure/blob/3d4e6cb0251e9665d2dcc9001263c1d1c6a95817/CHANGELOG.md)
- [pg_wal_pressure--0.2.0.sql](https://github.com/apjapj/pg_wal_pressure/blob/3d4e6cb0251e9665d2dcc9001263c1d1c6a95817/pg_wal_pressure--0.2.0.sql)
- [pg_wal_pressure--0.1.0--0.2.0.sql](https://github.com/apjapj/pg_wal_pressure/blob/3d4e6cb0251e9665d2dcc9001263c1d1c6a95817/pg_wal_pressure--0.1.0--0.2.0.sql)

`pg_wal_pressure` identifies WAL retention caused by slots, failing archives or slow consumers. Install the SQL files for PostgreSQL 14 or later and run the example as a superuser on the primary. The extension itself needs no preload or restart.

```sql
CREATE EXTENSION pg_wal_pressure;
SELECT * FROM wal_pressure_text();
```

Compare retained bytes and sender progress with the last successful archive. The report does not estimate free disk space. Grant `EXECUTE` on the reader functions and use `pg_read_all_stats` only if session details are necessary. `wal_pressure_command()` prints possible actions. Dropping an inactive slot can force a consumer to resynchronize. Confirm its owner and recovery plan first.

### Upgrade to 0.2.0

After installing the new files, upgrade from 0.1.0 with `ALTER EXTENSION pg_wal_pressure UPDATE TO '0.2.0'`. Use `wal_pressure_archive()` to check the last archive success and the age of the oldest waiting file. Without `pg_monitor`, the queue length is `NULL`. Sample periodically with `wal_pressure_sample()` before comparing checkpoint pressure over time with `wal_pressure_checkpoints(interval)`.

### Changes in 0.3.0

Use `wal_pressure_generation(window, baseline)` to compare the recent WAL rate with earlier samples. With `pg_stat_statements` available, `wal_pressure_writers(window, limit)` ranks statements by WAL volume. A replay delay alone no longer triggers a standby finding. Check whether sent WAL is waiting to be flushed and when the standby last replied.
