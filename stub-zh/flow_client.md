## 用法

来源：

- [README.md](https://api.pgxn.org/src/flow/flow-3.2.0/README.md)
- [META.json](https://api.pgxn.org/src/flow/flow-3.2.0/META.json)
- [LICENSE](https://api.pgxn.org/src/flow/flow-3.2.0/LICENSE)
- [flow_client.control](https://api.pgxn.org/src/flow/flow-3.2.0/dist/extension/client/flow_client.control)
- [flow_client--3.2.sql](https://api.pgxn.org/src/flow/flow-3.2.0/dist/extension/client/flow_client--3.2.sql)

`flow_client` 是安装在应用数据库中的 pgflow SQL 客户端。它把请求转发给运行 `flow` 的编排数据库，使回调和流程提交可与流程状态分开。发行版 3.2.0 安装 SQL 版本 3.2。

### 安装客户端

```sql
CREATE EXTENSION flow_client CASCADE;
```

### 回调与事务边界

在 PostgreSQL 16 或更高版本中以超级用户安装。它使用固定的 `flow` 模式，并依赖 async 5.0.0 中的 `async_client`。通过 `async.server()` 配置服务端连接。若回调在客户端数据库运行，还需将该库配置为服务端允许的目标。无需预加载或重启。

用 `flow.create_flow()` 启动服务端已有的流程定义。`flow.push_steps()` 和 `flow.finish()` 可能在转发前提交调用方的事务。有独立事务处理的过程应检查 `_flush_transaction_when_client` 的取值。限制连接凭据和回调的权限。
