## 用法

来源：

- [README.md](https://api.pgxn.org/src/pg_connection_cause/pg_connection_cause-0.2.0/README.md)
- [CHANGELOG.md](https://api.pgxn.org/src/pg_connection_cause/pg_connection_cause-0.2.0/CHANGELOG.md)
- [pg_connection_cause.control](https://api.pgxn.org/src/pg_connection_cause/pg_connection_cause-0.2.0/pg_connection_cause.control)
- [pg_connection_cause--0.1.0--0.2.0.sql](https://api.pgxn.org/src/pg_connection_cause/pg_connection_cause-0.2.0/pg_connection_cause--0.1.0--0.2.0.sql)
- [pg_connection_cause--0.2.0.sql](https://api.pgxn.org/src/pg_connection_cause/pg_connection_cause-0.2.0/pg_connection_cause--0.2.0.sql)
- [README.md](https://github.com/apjapj/pg_connection_cause/blob/886f20b3738124aaee76cdc17e9383ea7946c6bf/README.md)
- [pg_connection_cause.control](https://github.com/apjapj/pg_connection_cause/blob/886f20b3738124aaee76cdc17e9383ea7946c6bf/pg_connection_cause.control)
- [INSTALL.md](https://github.com/apjapj/pg_connection_cause/blob/886f20b3738124aaee76cdc17e9383ea7946c6bf/INSTALL.md)
- [CHANGELOG.md](https://github.com/apjapj/pg_connection_cause/blob/886f20b3738124aaee76cdc17e9383ea7946c6bf/CHANGELOG.md)
- [pg_connection_cause--0.1.0.sql](https://github.com/apjapj/pg_connection_cause/blob/886f20b3738124aaee76cdc17e9383ea7946c6bf/pg_connection_cause--0.1.0.sql)

`pg_connection_cause` 按角色、应用和状态汇总客户端会话，用于排查连接紧张的原因。在 PostgreSQL 14 或以上版本安装 SQL 文件，由超级用户启用，无需预加载动态库或重启。

```sql
CREATE EXTENSION pg_connection_cause;
SELECT role_name, application_name, state, connections, release_timeout
FROM connection_cause()
WHERE rank IS NOT NULL
ORDER BY rank;
```

读取者需要报告函数的 `EXECUTE` 权限。识别其他角色的会话还需 `pg_read_all_stats`。判断前查看未过滤报告中的 `unattributed_rows`，确认有多少会话无法归属。`connection_cause_command` 会针对单个会话给出建议。执行前先核实会话和事务，断开客户端可能使事务回滚。

### 0.2.0 的变化

在主库定期执行 `connection_cause_sample()`，按角色、数据库、应用和状态记录连接占用。用 `connection_cause_at(moment, max_gap)` 查找故障发生时或之前的最近一次采样，默认最多回溯 15 分钟。另行调度 `connection_cause_prune()` 清理旧数据，默认保留七天。采样不保存查询文本或客户端地址。
