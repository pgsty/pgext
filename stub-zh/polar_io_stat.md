## 用法

来源：

- [polar_io_stat.control](https://github.com/polardb/PolarDB-for-PostgreSQL/blob/479fdbb0983a8a53bc6c63247d6dfd266c9794db/external/polar_io_stat/polar_io_stat.control)
- [polar_io_stat.c](https://github.com/polardb/PolarDB-for-PostgreSQL/blob/479fdbb0983a8a53bc6c63247d6dfd266c9794db/external/polar_io_stat/polar_io_stat.c)

`polar_io_stat` 随 `polardb-17` 提供，用于通过 PolarDB 文件系统钩子采集 I/O 耗时。

### 使用方法

将 `polar_io_stat` 加入现有的 `shared_preload_libraries` 配置并重启。下面的参数可确认 I/O 耗时统计钩子已加载。

```sql
SHOW polar_io_stat.enable_track_io_timing;
```
