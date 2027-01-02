## 用法

来源：

- [README.md](https://github.com/apjapj/pg_lock_tree/blob/e6704ba16fcaa10c26db84859be9744f895a3a7d/README.md)
- [pg_lock_tree.control](https://github.com/apjapj/pg_lock_tree/blob/e6704ba16fcaa10c26db84859be9744f895a3a7d/pg_lock_tree.control)
- [INSTALL.md](https://github.com/apjapj/pg_lock_tree/blob/e6704ba16fcaa10c26db84859be9744f895a3a7d/INSTALL.md)
- [CHANGELOG.md](https://github.com/apjapj/pg_lock_tree/blob/e6704ba16fcaa10c26db84859be9744f895a3a7d/CHANGELOG.md)
- [pg_lock_tree--1.7.0.sql](https://github.com/apjapj/pg_lock_tree/blob/e6704ba16fcaa10c26db84859be9744f895a3a7d/pg_lock_tree--1.7.0.sql)
- [pg_lock_tree--1.6.0--1.7.0.sql](https://github.com/apjapj/pg_lock_tree/blob/e6704ba16fcaa10c26db84859be9744f895a3a7d/pg_lock_tree--1.6.0--1.7.0.sql)

`pg_lock_tree` 1.7.0 是展示锁等待树和根阻塞者的纯 SQL 扩展，上游测试 PostgreSQL 14–19。需要超级用户安装，不含动态库，不要求预加载或重启。

### 查看等待队列

```sql
CREATE EXTENSION pg_lock_tree;
SELECT * FROM lock_tree_text();
SELECT * FROM lock_tree_roots();
SELECT command FROM lock_tree_command();
```

命令辅助函数只返回待审阅 SQL，不执行它们，不应将完整输出交给自动执行命令。预备事务可能在没有活动后端的情况下阻塞会话，无法靠终止后端解决。wide 与 summary 读取器适用于宽队列，采样历史与 NOTIFY 告警为可选功能。

### 权限与维护

监控角色同时需要扩展的对象、函数授权和 pg_read_all_stats；单独 pg_monitor 不够。历史读取还需额外授权。采样、告警、保留和归档维护需要外部调度，扩展没有内置 worker。历史中的查询文本可能包含敏感字面量，更新已有安装前应审阅升级 SQL 和安装授权矩阵。

### 升级到 1.5.3

1.5.3 修正了预备事务作为根阻塞者时等待链被拆分的问题。清理与归档函数收到空值或负数的 `older_than` 时会返回 SQLSTATE `22023`。安装新文件后，执行 `ALTER EXTENSION pg_lock_tree UPDATE TO '1.5.3'`。

### 1.6.0 的累计锁等待

在已安装 1.5.3 的数据库中部署新文件后，执行 `ALTER EXTENSION pg_lock_tree UPDATE TO '1.6.0'`。下列查询按锁类型显示集群自上次重置以来的累计值。

```sql
SELECT locktype, waits, wait_time_ms, fastpath_exceeded, stats_reset
FROM lock_tree_wait_totals()
ORDER BY wait_time_ms DESC;
```

在 PostgreSQL 19 上，`pg_stat_lock` 统计超过 `deadlock_timeout` 且最终取得锁的等待。要定位仍在阻塞的会话，请使用 `lock_tree_roots()`。在 PostgreSQL 14–18 上，累计统计函数发出 `NOTICE` 并返回空集。

### 升级到 1.7.0

安装新文件后，从 1.6.0 升级时执行 `ALTER EXTENSION pg_lock_tree UPDATE TO '1.7.0'`。此次升级修正函数查找路径和 `lock_tree_history_size()` 报告的速率。用 `lock_tree_relation_blockers(rel, wanted_mode)` 查找与指定锁模式冲突的持锁者及排队请求。`lock_tree_query_waits(window_start, window_end, query_ids)` 根据样本估算等待时间下限。
