## 用法

来源：

- [PostgreSQL 集成文档](https://docs.ladybugdb.com/integrations/postgres/)
- [v0.21.2 安装与查询示例](https://github.com/LadybugDB/pg_ladybug/blob/v0.21.2/README.md)
- [扩展控制文件](https://github.com/LadybugDB/pg_ladybug/blob/v0.21.2/pg_ladybug.control)
- [发布说明](https://github.com/LadybugDB/pg_ladybug/releases/tag/v0.21.2)
- [Ladybug 引擎 v0.21.2](https://github.com/LadybugDB/ladybug/releases/tag/v0.21.2)
- [PostgreSQL 连接器源码](https://github.com/LadybugDB/extensions/tree/bf74ab654af6bd40a0e3208ac4e8bcf5cb45a7a0/pg_client)

`pg_ladybug` 通过嵌入式 Ladybug 引擎为 PostgreSQL 表上的 Cypher 查询生成执行计划。PostgreSQL 通过 SPI 执行下推的 SQL。0.21.2 是实验性版本，安装后的 SQL 扩展版本为 `1.0`，固定使用 `ladybug` 模式。

### 安装与检查

按 PostgreSQL 主版本选包。将 RPM 包名 `pg_ladybug_<PG>` 或 DEB 包名 `postgresql-<PG>-pg-ladybug` 中的 `<PG>` 替换为 `17` 或 `18`。每个包都自带独立的 `liblbug` 0.21.2 和使用目标平台 `libpq` 编译的 `pg_client` 0.21.0 连接器。无需另装 Ladybug，也无需预加载或重启。

以超级用户连接空测试库。下面的查询应返回版本 `1.0` 和模式名 `ladybug`。

```sql
CREATE EXTENSION pg_ladybug;
SELECT extversion, extnamespace::regnamespace
FROM pg_extension WHERE extname = 'pg_ladybug';
```

### 查询节点表

在首次调用引擎前设置 `ladybug.storage_path`。本例将其设为空字符串，仅使用内存。将 `ladybug.pg_connstr` 设为回连当前数据库的连接串，按实际环境调整套接字目录、端口、数据库和角色。这两个参数默认需要超级用户权限才能设置。请开启自动提交，确保回连会话能看到新建的表。

```sql
SET ladybug.storage_path = '';
SET ladybug.pg_connstr = 'host=/var/run/postgresql port=5432 dbname=postgres user=postgres';

CREATE TABLE node_person (id int PRIMARY KEY, name text, age int);
INSERT INTO node_person VALUES (1, 'Ada', 34), (2, 'Lin', 25);
SELECT ladybug.register_node('Person', 'node_person', 'id');
SELECT * FROM ladybug.list_labels();

SELECT ladybug.pushed_sql(
  'MATCH (n:node_person) RETURN n.name, n.age ORDER BY n.age'
);
SELECT * FROM ladybug.cypher(
  'MATCH (n:node_person) RETURN n.name, n.age ORDER BY n.age'
) AS t(name text, age int);
```

即使注册的标签叫 `Person`，Cypher 模式中也要使用表名 `node_person`。用 `ladybug.pushed_sql` 查看下推给 PostgreSQL 的 SQL。按年龄排序后，第一行是 Lin（25 岁），第二行是 Ada（34 岁）。`ladybug.cypher` 返回记录集，调用时要声明输出列。

在同一会话中执行以下两条查询，分别检查嵌入式引擎和 PostgreSQL 的执行路径。第一条应返回 42，第二条应返回 2。

```sql
SELECT * FROM ladybug.cypher('RETURN 42') AS t(n bigint);
SELECT * FROM ladybug.sql_query('SELECT count(*) AS n FROM node_person') AS t(n bigint);
```

### 存储与结果正确性

- Ladybug 原生表默认存放在 `$PGDATA/storage.lbdb`。PostgreSQL WAL 不覆盖这个文件，需单独备份。此版本不支持在同一条查询中混用原生表和 PostgreSQL 表。
- 关系查询可能[返回错误的行且不报错](https://github.com/LadybugDB/pg_ladybug/issues/3)。使用结果前，请用等价 SQL 核对。
- 不建议用复制功能处理生产数据。上游已报告[关系行生成的语句有误](https://github.com/LadybugDB/pg_ladybug/issues/4)、[文本中的单引号会导致复制失败](https://github.com/LadybugDB/pg_ladybug/issues/5)和[回放缺少增量检查点](https://github.com/LadybugDB/pg_ladybug/issues/7)。
