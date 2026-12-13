## 用法

来源：

- [gms_stats.control](https://github.com/opengauss-mirror/openGauss-server/blob/1bd6e6cb9e22da001397723c9e197099d0c7a091/contrib/gms_stats/gms_stats.control)
- [gms_stats--1.1.sql](https://github.com/opengauss-mirror/openGauss-server/blob/1bd6e6cb9e22da001397723c9e197099d0c7a091/contrib/gms_stats/gms_stats--1.1.sql)
- [gms_stats.html](https://docs.opengauss.org/en/docs/7.0.0/extension_reference/extension_reference/server/gms_stats.html)
- [License](https://github.com/opengauss-mirror/openGauss-server/blob/1bd6e6cb9e22da001397723c9e197099d0c7a091/License)
- [gms_stats--1.0--1.1.sql](https://github.com/opengauss-mirror/openGauss-server/blob/1bd6e6cb9e22da001397723c9e197099d0c7a091/contrib/gms_stats/gms_stats--1.0--1.1.sql)

`gms_stats` 为 openGauss 提供统计信息收集、导出导入、恢复和锁定接口。核对的 control 选择 SQL 版本 1.1。这些接口依赖 openGauss 内核，并不代表支持上游 PostgreSQL。

### 收集统计

由管理员安装后，可为拥有相应 schema 和权限的表收集统计：

```sql
CREATE EXTENSION gms_stats;
CREATE SCHEMA stats_demo;
CREATE TABLE stats_demo.events(id integer, label text);
INSERT INTO stats_demo.events VALUES (1, 'first'), (2, 'second');
CALL gms_stats.gather_table_stats('stats_demo', 'events');
```

`gms_stats.gather_schema_stats`、`gms_stats.gather_database_stats` 和 `gms_stats.gather_index_stats` 将收集范围扩展到 schema、数据库或索引。用 `gms_stats.create_stat_table` 创建的统计表可以保存导出数据；导入导出接口覆盖 schema、表、列和索引。

### 管理与限制

设置和删除接口会替换优化器统计信息，可能改变查询计划。锁定和解锁接口控制 schema、表与分区的统计收集。历史可用时间、保留时间、清理和恢复函数管理已记录的统计历史。替换或删除前应导出所需统计，并评估操作范围。

兼容性签名包含文档明确标记为不支持的参数，包括若干采样、方法和并行选项。不能仅凭函数签名推断 Oracle 行为。在 schema 中创建统计表需要 CREATE 权限，统计收集和修改仍受内核对象权限约束。扩展使用固定的 `gms_stats` schema。配合匹配的内核文件，附带的 1.0 到 1.1 脚本提供 SQL 更新路径；升级前应检查接口变化。
