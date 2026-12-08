## Usage

Sources:

- [polar_monitor.control](https://github.com/polardb/PolarDB-for-PostgreSQL/blob/479fdbb0983a8a53bc6c63247d6dfd266c9794db/external/polar_monitor/polar_monitor.control)
- [polar_monitor--1.1--1.2.sql](https://github.com/polardb/PolarDB-for-PostgreSQL/blob/479fdbb0983a8a53bc6c63247d6dfd266c9794db/external/polar_monitor/polar_monitor--1.1--1.2.sql)

`polar_monitor` is included in `polardb-17`. It exposes PolarDB buffer, storage and WAL statistics to SQL.

### Usage on PolarDB 17

Use `polar_wal_buffer_stat` for WAL buffer counters. The 1.3 SQL interface also exposes `polar_rsc_stat_counters` for replica storage-cache statistics.

```sql
CREATE EXTENSION IF NOT EXISTS polar_monitor;
SELECT * FROM polar_wal_buffer_stat;
```
