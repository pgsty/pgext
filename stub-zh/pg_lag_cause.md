## 用法

来源：

- [README.md](https://github.com/apjapj/pg_lag_cause/blob/c8d030846830e72e7a7c4b3c09a6d8f7d277bc61/README.md)
- [pg_lag_cause.control](https://github.com/apjapj/pg_lag_cause/blob/c8d030846830e72e7a7c4b3c09a6d8f7d277bc61/pg_lag_cause.control)
- [INSTALL.md](https://github.com/apjapj/pg_lag_cause/blob/c8d030846830e72e7a7c4b3c09a6d8f7d277bc61/INSTALL.md)
- [CHANGELOG.md](https://github.com/apjapj/pg_lag_cause/blob/c8d030846830e72e7a7c4b3c09a6d8f7d277bc61/CHANGELOG.md)
- [pg_lag_cause--0.2.0.sql](https://github.com/apjapj/pg_lag_cause/blob/c8d030846830e72e7a7c4b3c09a6d8f7d277bc61/pg_lag_cause--0.2.0.sql)
- [pg_lag_cause--0.1.0--0.2.0.sql](https://github.com/apjapj/pg_lag_cause/blob/c8d030846830e72e7a7c4b3c09a6d8f7d277bc61/pg_lag_cause--0.1.0--0.2.0.sql)

`pg_lag_cause` 根据当前节点的观测结果，按优先级列出物理复制延迟的可能原因。安装适用于 PostgreSQL 14 及以上版本的 SQL 文件，以超级用户身份在主库执行示例。扩展本身无需预加载或重启。

```sql
CREATE EXTENSION pg_lag_cause;
SELECT * FROM lag_cause_text();
```

安装操作重放后，在备库执行同一条查询。主库可查看发送进程和复制槽，备库可查看回放暂停、恢复冲突和阻塞锁。给读取者授予文档所列函数的 `EXECUTE` 权限。可选的 `pg_read_all_stats` 能显示更多会话细节。采用 `lag_cause_command()` 的建议前，先核对结论来自哪个节点及其可信度。

### 0.2.0 的回放状态

安装新脚本后，在主库执行 `ALTER EXTENSION pg_lag_cause UPDATE TO '0.2.0'`。已有授权保留。报告可区分归档回放、恢复暂停和恢复冲突。设置了恢复目标时，`lag_cause_command()` 会省略恢复回放命令，因为在目标位置继续回放可能结束恢复并将备库提升为主库。
