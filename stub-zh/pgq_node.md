## 用法

来源：

- [上游 README](https://github.com/pgq/pgq-node/blob/f06df0f82f026b4067e2d0252dd02ff60f193c2a/README.rst)
- [扩展控制文件](https://github.com/pgq/pgq-node/blob/f06df0f82f026b4067e2d0252dd02ff60f193c2a/pgq_node.control)
- [安装 SQL](https://github.com/pgq/pgq-node/blob/f06df0f82f026b4067e2d0252dd02ff60f193c2a/structure/install.sql)
- [节点表](https://github.com/pgq/pgq-node/blob/f06df0f82f026b4067e2d0252dd02ff60f193c2a/structure/tables.sql)
- [节点信息函数](https://github.com/pgq/pgq-node/blob/f06df0f82f026b4067e2d0252dd02ff60f193c2a/functions/pgq_node.get_node_info.sql)

`pgq_node` 管理级联 PgQ 队列的拓扑。`pgq` 管理队列、事件和消费者，`pgq_node` 记录根节点、分支节点、叶节点及其上游，并用 tick 跟踪订阅者处理事件的进度。

### 安装与查询节点

两个软件包须对应同一 PostgreSQL 主版本。超级用户可以用 `CASCADE` 一次启用两个扩展。对于已经配置的队列（例如 `orders`），可以查询节点类型、上游节点和消费进度。

```sql
CREATE EXTENSION pgq_node CASCADE;

SELECT extname, extversion FROM pg_extension
WHERE extname IN ('pgq', 'pgq_node');

SELECT node_name, node_type, provider_node, global_watermark
FROM pgq_node.get_node_info('orders');
```

控制文件将安装模式固定为 `pg_catalog`，节点表和函数位于 `pgq_node` 模式。核心与节点扩展独立发布。节点包依赖 `pgq`，对核心发行版本号没有限制。节点版 3.5 已与核心 3.5、3.5.1、3.5.2 验证，打包覆盖 PostgreSQL 15–19。
