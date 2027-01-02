## 用法

来源：

- [README.md](https://github.com/apjapj/pg_bloat_cause/blob/e0e7691337a575f5d5381721db0582454bd47176/README.md)
- [pg_bloat_cause.control](https://github.com/apjapj/pg_bloat_cause/blob/e0e7691337a575f5d5381721db0582454bd47176/pg_bloat_cause.control)
- [INSTALL.md](https://github.com/apjapj/pg_bloat_cause/blob/e0e7691337a575f5d5381721db0582454bd47176/INSTALL.md)
- [CHANGELOG.md](https://github.com/apjapj/pg_bloat_cause/blob/e0e7691337a575f5d5381721db0582454bd47176/CHANGELOG.md)
- [pg_bloat_cause--0.8.0.sql](https://github.com/apjapj/pg_bloat_cause/blob/e0e7691337a575f5d5381721db0582454bd47176/pg_bloat_cause--0.8.0.sql)
- [pg_bloat_cause--0.7.2--0.8.0.sql](https://github.com/apjapj/pg_bloat_cause/blob/e0e7691337a575f5d5381721db0582454bd47176/pg_bloat_cause--0.7.2--0.8.0.sql)

`pg_bloat_cause` 0.8.0 根据 PostgreSQL 目录和统计信息，诊断死亡行未被清理的原因。它是纯 SQL 扩展，测试覆盖 PostgreSQL 14–19，需要超级用户安装，不要求预加载或重启。

### 读取诊断

```sql
CREATE EXTENSION pg_bloat_cause;
SELECT * FROM bloat_cause_text();
```

诊断区分被固定的清理边界、无效的 autovacuum 和非 HOT 更新压力。结果属于估计和观察，不是精确的物理膨胀测量。逻辑槽的 catalog_xmin 阻碍目录清理，并不自动固定普通用户表行。操作辅助函数只展示供审阅的命令，不执行修复。

### 权限、历史与告警

读取器需要显式视图、函数授权及 pg_read_all_stats 才能查看其他会话。采样、修剪和 NOTIFY 函数还需历史与告警表的写权限。这些函数由外部调度调用，扩展不安装 worker。记录持有者查询文本需要显式启用，可能保留敏感信息；恢复历史应用数据时应同时恢复相关角色和授权。

### 升级与操作风险

安装新文件后，从 0.7.2 执行 `ALTER EXTENSION pg_bloat_cause UPDATE TO '0.8.0'`。`bloat_cause_command()` 只生成建议。对于仍在执行查询的会话，它建议 `pg_cancel_backend()`。对于事务中空闲的会话，它可能建议 `pg_terminate_backend()`，执行后会断开连接并回滚未提交事务。先核对会话状态并阅读 `loses` 列。

### 回收空间

排除膨胀原因后，用 `bloat_cause_reclaim(schema, table)` 获取待审核的命令。在 PostgreSQL 19 上，并发 `REPACK` 完成后，持有旧快照的事务可能看到空表。请先阅读 `loses` 再决定执行时机。
