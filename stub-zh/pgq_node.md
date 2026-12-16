## 用法

来源：

- [pgq_node 3.5.1](https://github.com/pgq/pgq-node/releases/tag/v3.5.1)
- [上游 README](https://github.com/pgq/pgq-node/blob/v3.5.1/README.rst)
- [扩展控制文件](https://github.com/pgq/pgq-node/blob/v3.5.1/pgq_node.control)
- [安装 SQL](https://github.com/pgq/pgq-node/blob/v3.5.1/structure/install.sql)
- [节点表](https://github.com/pgq/pgq-node/blob/v3.5.1/structure/tables.sql)
- [节点信息函数](https://github.com/pgq/pgq-node/blob/v3.5.1/functions/pgq_node.get_node_info.sql)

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

控制文件将安装模式固定为 `pg_catalog`，节点表和函数位于 `pgq_node` 模式。核心与节点扩展独立发布。节点包依赖 `pgq`，对核心发行版本号没有限制。

3.5.1 为 `SECURITY DEFINER` 函数设置了 `search_path`。截至 2026-12-16，PGSTY 在 EL9 和 EL10 上为 PostgreSQL 15–19 提供 3.5.1 版 RPM。EL8 上的 PostgreSQL 15–18 RPM 和 PGDG 的 PostgreSQL 15–19 DEB 仍为 3.5。请分别核对两个扩展的安装版本与发行方修订说明，确认是否包含修复。

### 从 3.5 升级到 3.5.1

从 `3.5` 升级时，请先安装对应 PostgreSQL 主版本的 `3.5.1` 软件包，再逐库更新已安装的扩展。仍提供 3.5 的系统请跳过此步骤。更新 `pgq` 时，`pgq_node` 会保留原版本。

```sql
ALTER EXTENSION pgq_node UPDATE TO '3.5.1';
SELECT extversion FROM pg_extension WHERE extname = 'pgq_node';
```
