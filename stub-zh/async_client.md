## 用法

来源：

- [README.md](https://api.pgxn.org/src/async/async-5.0.0/README.md)
- [META.json](https://api.pgxn.org/src/async/async-5.0.0/META.json)
- [LICENSE](https://api.pgxn.org/src/async/async-5.0.0/LICENSE)
- [async_client.control](https://api.pgxn.org/src/async/async-5.0.0/dist/extension/client/async_client.control)
- [async_client--5.0.sql](https://api.pgxn.org/src/async/async-5.0.0/dist/extension/client/async_client--5.0.sql)

`async_client` 是 PGXN 发行包 `async` 的客户端扩展。应用数据库仅安装 SQL 客户端，队列保存在中央编排数据库。发行版 5.0.0 安装的 SQL 版本为 5.0。

### 连接客户端

```sql
CREATE EXTENSION async_client CASCADE;
```

### 事务边界

在与服务端分开的 PostgreSQL 16 或更高版本数据库中，以超级用户安装。它依赖 `dblink`，使用固定的 `async` 模式。通过 `async.server()` 配置编排数据库连接，再通过 `async.push_tasks()` 提交任务，或通过 `async.finish()` 完成任务。限制对连接配置的访问，并为远端连接分配专用角色。

转发的提交在编排数据库独立提交，客户端事务回滚不会撤销它。客户端无需预加载或重启，也不在本地运行 `async.main()`。
