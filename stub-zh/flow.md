## 用法

来源：

- [README.md](https://api.pgxn.org/src/flow/flow-3.2.0/README.md)
- [META.json](https://api.pgxn.org/src/flow/flow-3.2.0/META.json)
- [LICENSE](https://api.pgxn.org/src/flow/flow-3.2.0/LICENSE)
- [flow.control](https://api.pgxn.org/src/flow/flow-3.2.0/dist/extension/server/flow.control)
- [flow--3.2.sql](https://api.pgxn.org/src/flow/flow-3.2.0/dist/extension/server/flow--3.2.sql)

`flow` 将存储过程作为依赖图的节点启动。它通过 `async` 执行已满足依赖的任务，也可向其他已配置目标分发任务。发行版 3.2.0 安装 SQL 扩展版本 3.2，并要求 PGXN 的 async 5.0.0 发行版。

### 定义并启动流程

```sql
CREATE EXTENSION flow CASCADE;

CREATE PROCEDURE sample_callback(a flow.callback_arguments_t)
LANGUAGE plpgsql AS $$
BEGIN
  RAISE NOTICE 'workflow callback';
END
$$;

SELECT flow.configure_flow('sample_flow', '{
  "nodes": [{"node": "sample_callback", "target": "SELF"}]
}'::jsonb);
SELECT flow.create_flow('sample_flow', '{}'::jsonb);
SELECT flow_id, flow, complete FROM flow.v_flow_status;
```

### 执行与维护

使用 PostgreSQL 16 或更高版本的编排数据库，以超级用户安装。确认 `SELF` 目标可用后，在独立会话中启动 `CALL async.main()`。无需预加载或重启 PostgreSQL。`flow` 模式不可移动。

`flow.configure_flow()` 保存定义，`flow.create_flow()` 用本次参数创建运行实例。通过 `flow.v_flow_node_status` 查看节点状态。依赖失败时默认取消下游任务。限制可定义流程或配置目标的角色。使用常规 `pg_dump` 时，应另行备份扩展拥有的配置和历史。
