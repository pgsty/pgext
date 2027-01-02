## 用法

来源：

- [README.md](https://github.com/CharlesScottBradley/pg_warp/blob/3fd6eebc48ed99d164481a6ad763187861a4d953/README.md)
- [pg_warp.control](https://github.com/CharlesScottBradley/pg_warp/blob/3fd6eebc48ed99d164481a6ad763187861a4d953/pg_warp.control)
- [Makefile](https://github.com/CharlesScottBradley/pg_warp/blob/3fd6eebc48ed99d164481a6ad763187861a4d953/Makefile)
- [sql/pg_warp--0.7.1.sql](https://github.com/CharlesScottBradley/pg_warp/blob/3fd6eebc48ed99d164481a6ad763187861a4d953/sql/pg_warp--0.7.1.sql)

`pg_warp` 在 PostgreSQL 16–18 上维护供分析查询使用的 WarpDB 镜像。安装匹配的动态库和 SQL 脚本，将 `pg_warp` 加入 `shared_preload_libraries` 并重启。由超级用户在测试库中创建扩展并检查同步状态。

```sql
CREATE EXTENSION pg_warp;
SELECT * FROM warp.warpdb_sync_status();
```

将表标识传给 `warp.warpdb_sync` 以建立初始快照。开启查询加速前先核实镜像新鲜度。持续逻辑流需要 `wal_level = logical` 和复制槽，应监控 WAL 保留量。`warpjit` 即时编译提供程序需要单独配置。部署前请核对上游 MITNC-1.0 许可条款。
