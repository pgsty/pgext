## 用法

来源：

- [DocumentDB 1.3 发布说明](https://github.com/documentdb/documentdb/releases/tag/v1.3-0)
- [1.3 control](https://github.com/documentdb/documentdb/blob/v1.3-0/internal/pg_documentdb_distributed/documentdb_distributed.control)
- [1.2 → 1.3 SQL](https://github.com/documentdb/documentdb/blob/v1.3-0/internal/pg_documentdb_distributed/sql/documentdb_distributed--1.2-0--1.3-0.sql)
- [`documentdb_distributed` v1.0-0 控制文件](https://github.com/documentdb/documentdb/blob/v1.0-0/internal/pg_documentdb_distributed/documentdb_distributed.control)
- [DocumentDB 包范围](https://github.com/documentdb/documentdb/blob/v1.0-0/packaging/README.md)
- [官方预加载助手](https://github.com/documentdb/documentdb/blob/v1.0-0/scripts/preload_libraries.sh)
- [DocumentDB v1.0-0 更新日志](https://github.com/documentdb/documentdb/blob/v1.0-0/CHANGELOG.md)
- [DocumentDB 1.2 release](https://github.com/documentdb/documentdb/releases/tag/v1.2-0)
- [1.2 control](https://github.com/documentdb/documentdb/blob/v1.2-0/internal/pg_documentdb_distributed/documentdb_distributed.control)
- [1.1 to 1.2 SQL](https://github.com/documentdb/documentdb/blob/v1.2-0/internal/pg_documentdb_distributed/sql/documentdb_distributed--1.1-0--1.2-0.sql)
- [Official upgrade procedure](https://github.com/documentdb/documentdb/blob/v1.2-0/packaging/README.md)

`documentdb_distributed` 是 DocumentDB 的内部多节点执行层。它将公共 `documentdb` API 与 Citus 集成；它不是一个独立的文档 API，并不会增加单独的客户端工作流程。

### 先决条件和安装

所有节点需要匹配版本的 Citus、`documentdb_core`、`documentdb` 和 `documentdb_distributed`。官方助手会将库按预加载顺序放置；在更改后，请重启每个节点：

```ini
shared_preload_libraries = 'pg_cron, citus, pg_documentdb_core, pg_documentdb, pg_documentdb_distributed, pg_documentdb_extended_rum'
```

配置好 Citus 拓扑和基础 DocumentDB 堆栈之后，以超级用户身份安装分布式组件：

```sql
CREATE EXTENSION documentdb CASCADE;
CREATE EXTENSION documentdb_extended_rum;
CREATE EXTENSION documentdb_distributed;

SELECT extname, extversion
FROM pg_extension
WHERE extname IN ('citus', 'documentdb_core', 'documentdb', 'documentdb_distributed');
```

安装完成后可以使用正常的 DocumentDB 网关或 `documentdb_api` 函数。分布式的集合放置、分片拓扑、工作进程可用性以及元数据一致性必须作为集群部署的一部分进行管理。

### 重要边界

- 控制文件需要 `citus`、`documentdb_core` 和 `documentdb`，并标记该扩展为超级用户专用且不可重定位。
- `documentdb_distributed` 向现有的 DocumentDB 命令提供分布式规划和执行支持；它不是公共 API 扩展的替代品。
- 在尝试升级扩展之前，发布版本应在协调器和工作进程之间保持同步。
- 备份、恢复、故障转移以及滚动升级流程必须包括 Citus 元数据和 DocumentDB 数据。

该组件位于上游 internal 目录中。启用前须确认所用发行包确实包含它的控制文件、SQL 和库；存在基础 DocumentDB 软件包不能证明分布式组件可用。Citus 与所有 DocumentDB 组件须使用兼容的构建。

### DocumentDB 1.3 变化

SQL 版本为 `1.3-0`。升级前备份数据库，并同步升级已安装的 DocumentDB 组件。该内部组件依赖 Citus，PGSTY 包未收录。

### DocumentDB 1.2 变化

1.2 源码中，此内部组件自己的控制文件与升级 SQL 声明版本 `1.2-0`，这不意味着它进入公共打包基线。所有节点与 API/core 库必须使用兼容版本，并按经过审查的分布式升级方案执行。公开的单节点包和容器说明不能证明某个 Citus 集群升级流程受支持。升级前应备份，不能把已升级的 DocumentDB 数据降回 1.0。
