## 用法

来源：

- [Release](https://github.com/jonatas/spiral/releases/tag/v0.0.1)
- [README.md](https://github.com/jonatas/spiral/blob/v0.0.1/README.md)
- [spiral.control](https://github.com/jonatas/spiral/blob/v0.0.1/spiral.control)
- [Cargo.toml](https://github.com/jonatas/spiral/blob/v0.0.1/Cargo.toml)
- [sql/spiral.sql](https://github.com/jonatas/spiral/blob/v0.0.1/sql/spiral.sql)
- [src/lib.rs](https://github.com/jonatas/spiral/blob/v0.0.1/src/lib.rs)

`spiral` 0.0.1 是用于增量汇总的实验性时间序列扩展。该标签的构建目标是 PostgreSQL 18。扩展在 `spiral` 模式中存储汇总定义和变更时间区间，可以只刷新受影响的区间。

### 启用钩子

使用钩子或自动刷新前，将 `spiral` 加入 `shared_preload_libraries` 并重启服务器。以超级用户安装扩展。

```sql
CREATE EXTENSION spiral;
SHOW spiral.worker_enabled;
```

按上游流程，使用 `spiral.frames` 和 `spiral.tenant` 定义时序表，通过列注释选择聚合策略。检查生成的汇总结果，可用 `spiral_refresh` 显式刷新。`spiral.worker_enabled` 控制自动刷新，`spiral.max_workers` 限制刷新并发数。

### 存储和恢复

元数据和汇总结果依赖所配置的数据布局。启用可选的外部二进制存储时，应单独备份相关文件，或在 `pg_dump` 前将数据物化到普通表。在相同版本中测试汇总结果及其依赖对象的恢复。
