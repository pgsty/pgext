## 用法

来源：

- [polar_monitor.control](https://github.com/polardb/PolarDB-for-PostgreSQL/blob/479fdbb0983a8a53bc6c63247d6dfd266c9794db/external/polar_monitor/polar_monitor.control)
- [polar_monitor--1.1--1.2.sql](https://github.com/polardb/PolarDB-for-PostgreSQL/blob/479fdbb0983a8a53bc6c63247d6dfd266c9794db/external/polar_monitor/polar_monitor--1.1--1.2.sql)

`polar_monitor` 随 `polardb-17` 提供，用于通过 SQL 查询 PolarDB 缓冲区、存储与 WAL 统计。

### 使用方法

通过 `polar_wal_buffer_stat` 查看 WAL 缓冲区计数。1.3 版 SQL 接口还提供 `polar_rsc_stat_counters`，用于查询副本存储缓存统计。

```sql
CREATE EXTENSION IF NOT EXISTS polar_monitor;
SELECT * FROM polar_wal_buffer_stat;
```
