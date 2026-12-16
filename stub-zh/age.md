## 用法

来源：

- [PGSTY 1.8.0 RPM（PG18，EL9）](https://repo.pigsty.io/yum/pgsql/el9.x86_64/age_18-1.8.0-2PGSTY.el9.x86_64.rpm)
- [PG18 1.8.0 RC0 控制文件](https://github.com/apache/age/blob/PG18/v1.8.0-rc0/age.control)
- [Apache AGE repository](https://github.com/apache/age)
- [Apache AGE downloads by PostgreSQL version](https://age.apache.org/download/)
- [PG17 v1.7.0 branch](https://github.com/apache/age/tree/PG17/v1.7.0-rc0)
- [PG18 1.8.0 RC0 安装与会话配置](https://github.com/apache/age/blob/PG18/v1.8.0-rc0/README.md)
- [Azure PostgreSQL 19 extension list](https://learn.microsoft.com/en-us/azure/postgresql/extensions/concepts-extensions-by-engine?pivots=postgresql-19)

Apache AGE 为 PostgreSQL 带来了图数据库能力，使用 openCypher 查询语言。它支持 SQL 与 Cypher 的混合查询、顶点和边上的属性索引，以及多图查询。

管理员只需在每个数据库安装一次 `age`。PGSTY 的 PostgreSQL 18 包采用 1.8.0 RC0 源码。请先安装扩展，再向其他角色授予数据库级 `CREATE` 权限。如果已有的 `ag_catalog` 模式属于其他角色，安装会失败。

```sql
CREATE EXTENSION age;
```

每个新会话都需加载库并设置搜索路径。关闭自动提交时，创建图或标签后应先提交事务，其他连接才能看到这些对象。

```sql
LOAD 'age';
SET search_path = ag_catalog, "$user", public;
```

### 图操作

创建图：

```sql
SELECT create_graph('my_graph');
```

创建顶点：

```sql
SELECT * FROM cypher('my_graph', $$
    CREATE (:Person {name: 'Alice', age: 30})
$$) AS (v agtype);

SELECT * FROM cypher('my_graph', $$
    CREATE (:Person {name: 'Bob', age: 25})
$$) AS (v agtype);
```

创建边：

```sql
SELECT * FROM cypher('my_graph', $$
    MATCH (a:Person), (b:Person)
    WHERE a.name = 'Alice' AND b.name = 'Bob'
    CREATE (a)-[e:KNOWS {since: 2020}]->(b)
    RETURN e
$$) AS (e agtype);
```

查询图：

```sql
SELECT * FROM cypher('my_graph', $$
    MATCH (v)-[r]-(v2)
    RETURN v, r, v2
$$) AS (v agtype, r agtype, v2 agtype);
```

### Cypher 查询功能

AGE 支持标准 Cypher 子句，包括 `MATCH`、`CREATE`、`SET`、`DELETE`、`RETURN`、`WITH`、`WHERE`、`ORDER BY`、`SKIP` 和 `LIMIT`。数据使用 `agtype` 数据类型存储，它扩展了 JSON，增加了顶点、边和路径等图特有类型。

可变长度路径模式匹配：

```sql
SELECT * FROM cypher('my_graph', $$
    MATCH (a:Person)-[:KNOWS*1..3]->(b:Person)
    RETURN a.name, b.name
$$) AS (source agtype, target agtype);
```

混合 SQL/Cypher 查询允许将图查询结果与关系表进行关联：

```sql
SELECT t.*, c.* FROM my_table t
JOIN cypher('my_graph', $$
    MATCH (n:Person) RETURN n.name, id(n)
$$) AS c(name agtype, id agtype)
ON t.graph_id = c.id;
```

### PostgreSQL 版本与云厂商支持

Apache 按 PostgreSQL 主版本分别发布 AGE，下载页列出了 PostgreSQL 11–18 的历史版本。不同主版本对应的 AGE 版本可能不同。PGSTY 和 PGDG 的软件包合计覆盖 PostgreSQL 15–18。

Azure 的 PostgreSQL 19 列表提供 `age` 1.8.1，并要求将其库加入 `shared_preload_libraries`。这证明的是 Azure 环境的 PostgreSQL 19 可用性，不代表该主版本已有上游或 Pigsty 软件包。Azure 环境应遵循厂商的扩展允许列表、预加载与重启流程；自建 PostgreSQL 则应选择匹配的上游分支和软件包，上述会话使用流程另行适用。
