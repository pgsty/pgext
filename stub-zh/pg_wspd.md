## 用法

来源：

- [docs/README.md](https://github.com/youyuanwu/pg_wspd/blob/bc474ec949720abe3e6ca3b355792071d123bfde/docs/README.md)
- [crates/core/pg_wspd.control](https://github.com/youyuanwu/pg_wspd/blob/bc474ec949720abe3e6ca3b355792071d123bfde/crates/core/pg_wspd.control)
- [Cargo.toml](https://github.com/youyuanwu/pg_wspd/blob/bc474ec949720abe3e6ca3b355792071d123bfde/Cargo.toml)
- [crates/core/Cargo.toml](https://github.com/youyuanwu/pg_wspd/blob/bc474ec949720abe3e6ca3b355792071d123bfde/crates/core/Cargo.toml)
- [crates/core/src/lib.rs](https://github.com/youyuanwu/pg_wspd/blob/bc474ec949720abe3e6ca3b355792071d123bfde/crates/core/src/lib.rs)

`pg_wspd` 统计 WAL 写入、刷盘与恢复读取。仅在可丢弃的测试集群上使用项目的 PostgreSQL 19 分支及匹配模块。将 `pg_wspd` 加入 `shared_preload_libraries` 并重启，避免同时加载 C 测试提供程序。预加载会在整个集群注册提供程序，超级用户可在各数据库启用 SQL 诊断函数。

```sql
CREATE EXTENSION pg_wspd;
SELECT * FROM pg_wspd_wal_stats();
SELECT * FROM pg_wspd_recovery_stats();
```

对比 `logical_bytes` 和 `physical_bytes` 可看出整页重写带来的额外写入量。重建共享内存后计数器清零。恢复统计中的 `insert_lsn` 记录启动时选定的重启位置。在线写入和崩溃恢复仍走原生 WAL，这些统计无法证明外部存储已持久化。
