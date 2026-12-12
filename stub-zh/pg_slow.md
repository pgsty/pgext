## 用法

来源：

- [Official source](https://github.com/hghukasyan/pg_slow/blob/v1.0.0/README.md)
- [Official source](https://github.com/hghukasyan/pg_slow/blob/v1.0.0/pg_slow.control)
- [Official source](https://github.com/hghukasyan/pg_slow/blob/v1.0.0/sql/pg_slow--1.0.0.sql)
- [Official source](https://github.com/hghukasyan/pg_slow/blob/v1.0.0/docs/SECURITY_MODEL.md)

`pg_slow` 1.0.0 是用于排查 PostgreSQL 性能问题的 SQL/PLpgSQL 工具集，支持 PostgreSQL 14–18，依赖 `pg_stat_statements`。扩展自身不需要共享库或预加载设置；启用依赖项需要将其加入 `shared_preload_libraries` 并重启 PostgreSQL，同时保留其他预加载项。

### 启用与排查

依赖项由管理员启用。`pg_slow` 的控制文件允许非超级用户安装，但仍需相应的数据库、模式权限及依赖项访问权限。安装到其他模式时，需确保能通过 `search_path` 解析 `pg_stat_statements`。

```sql
CREATE EXTENSION pg_stat_statements;
CREATE EXTENSION pg_slow;
SELECT * FROM pg_slow_investigate();
SELECT * FROM pg_slow_investigate(mode => 'workload');
SELECT jsonb_pretty(pg_slow_report());
SELECT * FROM pg_slow();
```

默认排查模式为 `incident`，其他模式包括 `workload`、`maintenance`、`configuration` 和开销更高的 `full`。结果综合语句统计、锁、事务、索引、清理状态与白名单配置。调用不会调整参数、创建索引或终止会话。

### 比较时间区间

快照需要手动采集，采集不会重置语句统计。应比较两个工作负载区间内可累加计数器的增量；不能通过相减累计平均值来推导区间延迟。

```sql
SELECT pg_slow_snapshot('base_start');
-- Run the baseline workload.
SELECT pg_slow_snapshot('base_end');
SELECT pg_slow_snapshot('curr_start');
-- Run the current workload.
SELECT pg_slow_snapshot('curr_end');
SELECT * FROM pg_slow_regressions(
    'base_start', 'base_end', 'curr_start', 'curr_end'
);
SELECT * FROM pg_slow_prune_snapshots(10, true);
```

最后一条调用预览快照清理。检查结果后，才可使用 `false` 删除较早的快照。统计重置、条目淘汰或身份不兼容会使比较不确定或无效；跨 PostgreSQL 大版本升级后的比较应视为不可比。

### 权限与限制

函数使用 `SECURITY INVOKER`。快照表未向公众授权；仅快照创建者、表所有者或超级用户可删除或清理快照。历史查询 API 按 PostgreSQL 的权限规则隐藏查询文本。直接授予快照表的读取权限会暴露其中保存的查询文本。报告可能包含敏感信息，并非匿名报告。

排查结果反映某个时点或统计窗口，不是持续监控，也不能证明因果关系。没有发现问题不等于系统健康。避免频繁调用 `full`。提供的升级脚本保留 0.3.0–0.9.0 的快照；安装匹配的文件后，执行 `ALTER EXTENSION pg_slow UPDATE TO '1.0.0'` 并核验保留的快照。
