## 用法

来源：

- [PGSTY 4.1.1-2 RPM（PG18，EL9）](https://repo.pigsty.io/yum/pgsql/el9.x86_64/pgroonga_18-4.1.1-2PGSTY.el9.x86_64.rpm)
- [PGroonga 4.1.1 发布说明](https://github.com/pgroonga/pgroonga/releases/tag/4.1.1)
- [扩展控制文件](https://github.com/pgroonga/pgroonga/blob/4.1.1/pgroonga.control)
- [SQL 运算符与函数](https://github.com/pgroonga/pgroonga/blob/4.1.1/data/pgroonga.sql)
- [检索教程](https://pgroonga.github.io/tutorial/)
- [升级指南](https://pgroonga.github.io/upgrade/)
- [4.1.0 维护修复](https://github.com/pgroonga/pgroonga/releases/tag/4.1.0)
- [Groonga 16.1.9](https://github.com/groonga/groonga/commit/de887589c276211128648c84a67d54fa43f92c6e)
- [Bookworm 运行库](https://repo.pigsty.io/apt/pgsql/bookworm/pool/main/g/groonga/libgroonga0_16.0.5-1_amd64.deb)
- [Noble 运行库](https://repo.pigsty.io/apt/pgsql/noble/pool/main/g/groonga/libgroonga0_16.1.8-1_amd64.deb)

`pgroonga` 4.1.1 使用 Groonga 索引实现多语言全文检索，安装 `pgroonga` 访问方法及 SQL 操作符，普通使用不需要共享预加载。

### 核心流程

安装兼容的 PGroonga 与 Groonga 库后，由管理员创建扩展：

```sql
CREATE EXTENSION pgroonga;
CREATE TABLE search_notes (id bigint PRIMARY KEY, body text);
CREATE INDEX search_notes_body_idx ON search_notes USING pgroonga (body);
INSERT INTO search_notes VALUES (1, 'PostgreSQL supports full text search');
SELECT id, body FROM search_notes WHERE body &@ 'PostgreSQL';
SELECT id, body, pgroonga_score(tableoid, ctid) AS score
FROM search_notes WHERE body &@~ 'PostgreSQL OR Groonga'
ORDER BY score DESC;
```

### 主要对象

- `&@` 匹配关键词；`&@~` 接受 Groonga 查询语法。受支持的 LIKE/ILIKE 查询也可使用索引，并在需要时复查结果。
- `pgroonga_score(tableoid, ctid)` 取得搜索得分；按得分排序时，应确认实际执行了预期索引计划。
- `pgroonga_highlight_html()` 与 `pgroonga_query_extract_keywords()` 生成高亮结果；`pgroonga_snippet_html()` 提供关键词附近的文本。
- 4.0.9 新增 `pgroonga_physical_table_names(partitioned_index, prefix)`，以文本数组返回 Groonga 命令参数，标识各分区索引背后的物理表。该版本也开始为 PGroonga 扫描累加 `pg_stat_user_indexes.idx_scan`。

### 维护与权限

4.1.1 控制文件未声明受信任安装或可迁移模式，不应假定普通用户能安装扩展或将其移到其他模式。索引创建和查询仍需相应的表权限。应使扩展及 Groonga 库与目标 PostgreSQL 构建匹配，并在替换二进制前遵循上游升级说明。

PGroonga 除表数据外还管理派生索引文件，应据此规划磁盘容量和备份恢复流程。适用时使用 REINDEX 修复索引。独立的 `pgroonga_database` 模块用于恢复损坏的内部 Groonga 数据库，正常搜索并不需要它。在生产环境中，不要为了强制使用索引而全局关闭顺序扫描。

### Groonga 与 PostGIS Raster

在 EL9 和 EL10 上，PGSTY 的 4.1.1-2 RPM 要求 Groonga 16.1.9 或更高版本。Groonga 16.1.9 运行库使用 Arrow 和 Arrow Compute 26.0.1。Ubuntu Noble 的运行库也使用 Arrow 26，Debian 12 则使用 Groonga 16.0.5 和 Arrow 24。在同一后端使用 PGroonga 与 PostGIS Raster 时，应核对 Groonga 和 GDAL 实际加载的依赖。较早的 EL 8/9 组合曾因 Arrow 库不匹配在后端退出时崩溃。验证本机组合时，除了测试查询，还应检查会话能否正常退出。

MeCab 分词还需要匹配的 Groonga 分词插件和词典。仅安装 PostgreSQL 扩展并不会提供全部可选分词器；在建立指定分词器的索引前，应确认它可用。

### 4.1.0 版本

4.1.0 修复其他会话在 CREATE INDEX 提交前执行 VACUUM/ANALYZE 导致索引数据被移除的问题，已经受影响的索引可能需要 REINDEX。直接调用 Groonga 时，搭配 Groonga 16.1.5 或更新版本可在 `post_filter` 中使用 `pgroonga_tuple_is_alive`。

### 4.1.1 管理事项

此版本支持 PostgreSQL 19。仅超级用户可修改的 `pgroonga.enable_plugins` 默认开启，关闭后会拒绝在新建或修改索引时指定 Groonga 插件。已有插件索引及 REINDEX 仍可使用。该设置不限制 `pgroonga_command`，其执行权限须单独控制。此版本还支持配合 WAL 资源管理器使用 `pg_rewind`，并允许备库同时使用崩溃保护器与该资源管理器。
