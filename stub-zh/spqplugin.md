## 用法

来源：

- [spqplugin.html](https://docs.opengauss.org/en/docs/7.0.0/extension_reference/extension_reference/plugin/spqplugin.html)
- [spqplugin_guc_parameters.html](https://docs.opengauss.org/en/docs/7.0.0/extension_reference/extension_reference/plugin/spqplugin_guc_parameters.html)
- [spqplugin.control](https://github.com/opengauss-mirror/Plugin/blob/cb21dc2b694f30908f8f9399cef4727cbef0f456/contrib/spq_plugin/spqplugin.control)
- [spqplugin--1.0.sql](https://github.com/opengauss-mirror/Plugin/blob/cb21dc2b694f30908f8f9399cef4727cbef0f456/contrib/spq_plugin/spqplugin--1.0.sql)
- [spqplugin.cpp](https://github.com/opengauss-mirror/Plugin/blob/cb21dc2b694f30908f8f9399cef4727cbef0f456/contrib/spq_plugin/src/spqplugin.cpp)
- [guc_spq.cpp](https://github.com/opengauss-mirror/Plugin/blob/cb21dc2b694f30908f8f9399cef4727cbef0f456/contrib/spq_plugin/src/guc_spq.cpp)

`spqplugin` 1.0 为 openGauss 资源池提供 SharedEverything Parallel Query，将查询计划分配给共享存储的节点，再汇总结果。它要求匹配的 openGauss 内核、受支持的资源池拓扑以及 xerces-c 3.0 或更高版本；它与采用分片存储的 `spq` 扩展不同。

### 启用

openGauss 7.0 指南描述的是自动安装、通过 `shared_preload_libraries` 启用的模块。保留已有预加载项，在参与节点上加入 `spqplugin` 并重启。为每个节点配置唯一的 `pgxc_node_name`、数据库端口和通信端口，并使用一致的 `spqplugin.cluster_map`。

映射条目的格式为 `pgxc_node_name|ip|port`，多个条目以逗号分隔。名称必须与各节点配置一致；文档中的端口指数据库端口。先准备好网络与共享存储拓扑，再启用查询。映射默认为空，`spqplugin.enable_spq` 默认关闭。

管理员完成这些设置后，可检查会话配置：

```sql
SHOW spqplugin.cluster_map;
SET spqplugin.enable_spq = on;
SHOW spqplugin.enable_spq;
```

对有代表性的查询使用 EXPLAIN，检查是否选择并行计划。仅打开开关并不会建立可用集群。

### 范围与限制

该扩展支持部分查询、索引构建和数据修改操作。`spqplugin.spq_optimizer_enable_dml`、`spqplugin.spq_enable_btbuild` 等参数控制其他执行路径；启用前应检查各操作的文档限制。

control 与 SQL 文件保留了扩展身份，以及加载入口 `pg_catalog.spqplugin_invoke()`。应按文档使用预加载方式：指南警告，手工创建的扩展无法删除。创建 SQL 对象本身并不代表资源池已配置完成。

预留磁盘空间不足会导致语句失败。应监控所有参与节点的计划与资源。本条目不声明支持上游 PostgreSQL。模块自身源码使用 MulanPSL-2.0；随附优化器的声明需要单独保留。
