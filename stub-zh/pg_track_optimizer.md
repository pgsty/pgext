## 用法

来源：

- [README.md](https://github.com/danolivo/pg_track_optimizer/blob/9db1abae89bd7ac238d04b6cf5774b8a58f47384/README.md)
- [pg_track_optimizer.control](https://github.com/danolivo/pg_track_optimizer/blob/9db1abae89bd7ac238d04b6cf5774b8a58f47384/pg_track_optimizer.control)
- [pg_track_optimizer--0.9.2.sql](https://github.com/danolivo/pg_track_optimizer/blob/9db1abae89bd7ac238d04b6cf5774b8a58f47384/pg_track_optimizer--0.9.2.sql)
- [0.9.3](https://github.com/danolivo/pg_track_optimizer/blob/d697db76e6ca6f232f7b53da31313b36a5d26cac/README.md)
- [0.9.3 release](https://github.com/danolivo/pg_track_optimizer/releases/tag/v0.9.3)

`pg_track_optimizer` 比较计划估算行数和实际执行行数。使用 0.9.2 时，将 `pg_track_optimizer` 追加到 `shared_preload_libraries` 并重启。以超级用户在目标库中安装扩展，运行代表性负载后再按平均估算误差查看查询。

```sql
CREATE EXTENSION pg_track_optimizer;
SET pg_track_optimizer.mode = 'forced';
SELECT count(*) FROM pg_class WHERE relkind = 'r';
SELECT * FROM pg_track_optimizer_status;
SELECT queryid, avg_avg, nexecs
FROM pg_track_optimizer
ORDER BY avg_avg DESC NULLS LAST
LIMIT 10;
RESET pg_track_optimizer.mode;
```

`nexecs` 表示观测次数。估算偏差大时，还要结合计划和负载判断是否存在性能问题。查询文本可能包含敏感信息，应限制统计数据的访问权限。

### 0.9.2 的跟踪与保留策略

默认模式为 `disabled`。短时诊断可用 `forced` 跟踪所有查询。在 `normal` 模式下，`pg_track_optimizer.log_min_error` 设置计划误差阈值。扩大使用范围前应评估日志开销和执行计划的可见范围。

开启 `pg_track_optimizer.auto_flush` 后，后端正常退出时会保存统计。超级用户也可用 `pg_track_optimizer_flush()` 手动保存。用 `pg_track_optimizer_reset()` 清空累计统计前，先导出要保留的历史记录。

### 测试版 0.9.3

该版本要求 PostgreSQL 17 或更高版本。从 0.9.2 无法原地升级。替换库文件前先导出需要保留的历史记录，按上游流程重建扩展，统计将重新开始。对象现在位于 `pgto` 模式，请使用 `pgto.pg_track_optimizer_status` 等限定名称，并复核监控角色的授权。
