## 用法

来源：

- [polar_monitor_preload.control](https://github.com/polardb/PolarDB-for-PostgreSQL/blob/479fdbb0983a8a53bc6c63247d6dfd266c9794db/external/polar_monitor_preload/polar_monitor_preload.control)
- [polar_monitor_preload--1.0.sql](https://github.com/polardb/PolarDB-for-PostgreSQL/blob/479fdbb0983a8a53bc6c63247d6dfd266c9794db/external/polar_monitor_preload/polar_monitor_preload--1.0.sql)
- [polar_monitor_preload.c](https://github.com/polardb/PolarDB-for-PostgreSQL/blob/479fdbb0983a8a53bc6c63247d6dfd266c9794db/external/polar_monitor_preload/polar_monitor_preload.c)

`polar_monitor_preload` 随 `polardb-17` 提供，用于采集 PolarDB 后端内存、锁和网络统计。

### 使用方法

将 `polar_monitor_preload` 加入 `shared_preload_libraries` 并重启，再查询共享计数。视图 `polar_stat_lwlock` 和 `polar_backends_mcxt` 分别展示锁和内存上下文数据。

```sql
CREATE EXTENSION IF NOT EXISTS polar_monitor_preload;
SELECT * FROM polar_stat_lwlock LIMIT 10;
```
