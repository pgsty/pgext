## 用法

来源：

- [README.md](https://github.com/Prashansa-Technologies/pt.live/blob/7e83da32f8722773083447e7348227fce0fcc890/README.md)
- [ptlive.control](https://github.com/Prashansa-Technologies/pt.live/blob/7e83da32f8722773083447e7348227fce0fcc890/ptlive.control)
- [ptlive--1.0.1.sql](https://github.com/Prashansa-Technologies/pt.live/blob/7e83da32f8722773083447e7348227fce0fcc890/sql/ptlive--1.0.1.sql)
- [ptlive.c](https://github.com/Prashansa-Technologies/pt.live/blob/7e83da32f8722773083447e7348227fce0fcc890/src/ptlive.c)
- [LICENSE](https://github.com/Prashansa-Technologies/pt.live/blob/7e83da32f8722773083447e7348227fce0fcc890/LICENSE)

`ptlive` 是共享内存表访问方法，集成 MVCC、PostgreSQL WAL 与自身快照。源码版本 1.0.1 以 PostgreSQL 18 为目标；虽包含 17 和 19 的适配器，但尚未完成独立验证。应作为预览扩展使用，并验证实际负载及恢复能力。

### 启用运行时

安装与服务器匹配的文件，保留已有预加载条目，配置内存后重启 PostgreSQL。源码默认内存预算为 6144 MiB，需按主机资源调整。

```ini
shared_preload_libraries = 'ptlive'
ptlive.memory_mb = 6144
```

由超级用户在各数据库中安装扩展。创建表之前先等待运行时就绪。

```sql
CREATE EXTENSION ptlive;
SELECT ptlive_version(), ptlive_runtime_state(), ptlive_runtime_ready();
CREATE TABLE sample_memory (id bigint PRIMARY KEY, payload text) USING ptlive;
INSERT INTO sample_memory VALUES (1, 'example');
SELECT * FROM sample_memory;
```

### 配置与监控

`ptlive.enabled`、`ptlive.memory_mb`、`ptlive.max_relations` 和 `ptlive.advisor_enabled` 是启动参数。可选查询建议器默认启用。通过 `pg_settings` 查看实际设置及重载、重启要求。

```sql
SELECT name, setting, context FROM pg_settings WHERE name LIKE 'ptlive.%';
SELECT ptlive_storage_allocated_bytes(), ptlive_snapshot_generation();
SELECT ptlive_gc_cycles(), ptlive_gc_reclaimed_versions();
SELECT slot_name, restart_lsn, wal_status
FROM pg_replication_slots WHERE slot_name = 'ptlive_snapshot_retention';
```

### 恢复边界

持久性同时依赖快照和保留的 WAL。应监控内存耗尽、快照进度及 WAL 保留情况，不要删除恢复所需的快照或 WAL 文件。使用实际部署的二进制和拓扑，独立验证备份、重启、磁盘满恢复与故障切换。

提前释放锁会改变符合条件事务的内部锁释放与刷盘顺序，需要崩溃测试。`ptlive.elr_test_fault` 可主动触发服务器 panic，仅适用于一次性测试环境。支持普通 SQL 或索引并不证明支持所有 PostgreSQL 功能或复制拓扑。维护时应保持库、SQL 与快照格式相互匹配。
