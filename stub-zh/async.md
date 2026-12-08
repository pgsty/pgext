## 用法

来源：

- [README.md](https://api.pgxn.org/src/async/async-5.0.0/README.md)
- [META.json](https://api.pgxn.org/src/async/async-5.0.0/META.json)
- [LICENSE](https://api.pgxn.org/src/async/async-5.0.0/LICENSE)
- [async.control](https://api.pgxn.org/src/async/async-5.0.0/dist/extension/server/async.control)
- [async--5.0.sql](https://api.pgxn.org/src/async/async-5.0.0/dist/extension/server/async--5.0.sql)

`async` 将 SQL 放入队列，再通过异步 `dblink` 连接执行。将其安装在编排数据库中。PGXN 发行版 5.0.0 安装的 SQL 扩展版本为 5.0。脚本要求 PostgreSQL 16 或更高版本，上游测试了 16 和 19。

### 提交并执行任务

```sql
CREATE EXTENSION async CASCADE;
SELECT async.push_tasks(ARRAY[async.task('SELECT 1', 'SELF')]);
```

确认 `SELF` 连接可用后，从另一个会话启动 `CALL async.main()`。该过程持续运行，并通过锁确保只有一个编排器。可由外部进程管理器或可选的 `pg_cron` 保持运行。无需预加载或重启 PostgreSQL。

### 连接与持久性

编排数据库保存队列、任务历史和目标配置。若默认的自连接无法认证，在安装会话中设置 `async.self_connection_string`。不要将密码存入永久数据库配置。为目标连接分配专用角色，并限制可提交 SQL 的用户。

安装需要超级用户，`async` 模式不可移动。常规 `pg_dump` 默认不导出扩展拥有的队列数据，应单独导出配置和历史。其他数据库可通过 `async_client` 提交任务。
