## Usage

Sources:

- [polar_monitor_preload.control](https://github.com/polardb/PolarDB-for-PostgreSQL/blob/479fdbb0983a8a53bc6c63247d6dfd266c9794db/external/polar_monitor_preload/polar_monitor_preload.control)
- [polar_monitor_preload--1.0.sql](https://github.com/polardb/PolarDB-for-PostgreSQL/blob/479fdbb0983a8a53bc6c63247d6dfd266c9794db/external/polar_monitor_preload/polar_monitor_preload--1.0.sql)
- [polar_monitor_preload.c](https://github.com/polardb/PolarDB-for-PostgreSQL/blob/479fdbb0983a8a53bc6c63247d6dfd266c9794db/external/polar_monitor_preload/polar_monitor_preload.c)

`polar_monitor_preload` is included in `polardb-17`. It collects PolarDB backend memory, lock and network statistics.

### Usage on PolarDB 17

Include `polar_monitor_preload` in `shared_preload_libraries` and restart before querying shared counters. The views `polar_stat_lwlock` and `polar_backends_mcxt` expose lock and memory-context data.

```sql
CREATE EXTENSION IF NOT EXISTS polar_monitor_preload;
SELECT * FROM polar_stat_lwlock LIMIT 10;
```
