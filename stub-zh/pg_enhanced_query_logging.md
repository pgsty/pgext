## 用法

来源：

- [README.md](https://github.com/guriandoro/pg_enhanced_query_logging/blob/a5d93a3c01b4985b64bfbe1bdf5535309c991f98/README.md)
- [pg_enhanced_query_logging.control](https://github.com/guriandoro/pg_enhanced_query_logging/blob/a5d93a3c01b4985b64bfbe1bdf5535309c991f98/pg_enhanced_query_logging.control)
- [pg_enhanced_query_logging--1.3.sql](https://github.com/guriandoro/pg_enhanced_query_logging/blob/a5d93a3c01b4985b64bfbe1bdf5535309c991f98/pg_enhanced_query_logging--1.3.sql)
- [doc/configuration.md](https://github.com/guriandoro/pg_enhanced_query_logging/blob/a5d93a3c01b4985b64bfbe1bdf5535309c991f98/doc/configuration.md)
- [doc/sql-functions.md](https://github.com/guriandoro/pg_enhanced_query_logging/blob/a5d93a3c01b4985b64bfbe1bdf5535309c991f98/doc/sql-functions.md)
- [doc/disk-space-protection.md](https://github.com/guriandoro/pg_enhanced_query_logging/blob/a5d93a3c01b4985b64bfbe1bdf5535309c991f98/doc/disk-space-protection.md)
- [doc/compatibility.md](https://github.com/guriandoro/pg_enhanced_query_logging/blob/a5d93a3c01b4985b64bfbe1bdf5535309c991f98/doc/compatibility.md)
- [LICENSE](https://github.com/guriandoro/pg_enhanced_query_logging/blob/a5d93a3c01b4985b64bfbe1bdf5535309c991f98/LICENSE)

`pg_enhanced_query_logging` 1.3 以 `pt-query-digest` 可解析的慢日志格式记录 PostgreSQL 查询指标。上游要求 PostgreSQL 17 或更高版本，说明已在 18 上测试，并明确将当前开发版本限定于开发和测试场景。

### 启用日志

将模块加入现有预加载列表，选择可写日志目录，然后重启 PostgreSQL。预加载后日志钩子在整个集群生效；SQL 辅助函数则由超级用户在各数据库中安装。

```ini
shared_preload_libraries = 'pg_enhanced_query_logging'
peql.log_min_duration = 500
peql.log_verbosity = 'standard'
```

```sql
CREATE EXTENSION pg_enhanced_query_logging;
SELECT * FROM pg_enhanced_query_logging_stats();
SET peql.rate_limit = 10;
SET peql.rate_limit_type = 'query';
```

保留 `shared_preload_libraries` 中的其他项。仅执行 `CREATE EXTENSION`、`LOAD` 或设置 `session_preload_libraries` 不会初始化所需共享内存。尽管 `peql.enabled` 默认为 `on`，默认的 `peql.log_min_duration = -1` 仍会禁用日志；设为 `0` 时记录所有符合条件的查询。

### 输出与控制

默认文件名为 `peql-slow.log`；`peql.log_directory` 为空时使用 PostgreSQL 的日志目录。目录和文件名变更需要重载配置。其他多数 `peql.*` 参数可由超级用户在运行时设置。使用实际文件路径分析日志，例如 `pt-query-digest --type slowlog /path/to/peql-slow.log`。

`peql.log_verbosity` 支持 `minimal`、`standard` 和 `full`。可记录缓冲区、WAL、JIT 细节及从计划获得的扫描、排序标记；I/O 耗时还要求 PostgreSQL 设置 `track_io_timing = on`。`Lock_time` 始终为零。内存和等待事件跟踪仍属实验功能。

采样可按查询或会话进行。`peql.rate_limit_always_log_duration` 默认为 10000 毫秒，极慢查询可绕过采样。工具语句、嵌套语句及事务日志需单独开启。嵌套查询耗时包含在外层调用中，汇总时可能重复计时。

### 运维与边界

`pg_enhanced_query_logging_stats()` 返回 `queries_logged`、`queries_skipped`、`bytes_written`、`disk_paused` 和 `disk_skipped`。`pg_enhanced_query_logging_reset()` 将日志轮转为 `.old` 文件并重置计数器；两个辅助函数都要求超级用户权限。

磁盘保护默认在剩余空间低于 5% 时暂停日志，并在查询活动期间按 5000 毫秒间隔检查。只有开启 `peql.disk_auto_purge` 才会自动删除轮转文件。仍需独立的保留策略并监控跳过记录；该保护无法保证磁盘永不写满，且 Windows 不支持此检查。

查询文本可能包含敏感数据。绑定参数值默认不记录；启用 `peql.log_parameter_values` 后也会暴露这些值。`peql.log_query_plan` 为每个查询增加节点计时开销，包括最终未写入日志的查询。开启前应测试开销并保护日志权限。现有 1.0–1.2 SQL 安装提供逐级升级到 1.3 的脚本。
