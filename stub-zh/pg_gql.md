## 用法

来源：

- [README.md](https://github.com/rioriost/pggql/blob/3f02ed2dedfa470fad615d978944b616a1cc7363/README.md)
- [pg_gql.control](https://github.com/rioriost/pggql/blob/3f02ed2dedfa470fad615d978944b616a1cc7363/pg_gql.control)
- [pg_gql--0.1.0.sql](https://github.com/rioriost/pggql/blob/3f02ed2dedfa470fad615d978944b616a1cc7363/sql/pg_gql--0.1.0.sql)
- [LICENSE](https://github.com/rioriost/pggql/blob/3f02ed2dedfa470fad615d978944b616a1cc7363/LICENSE)

`pg_gql` 在 PostgreSQL 18、19 中提供属性图与 GQL 查询。核对的发行版是预览版 pggql-1.0.0-rc1；实际 SQL/control 版本为 0.1.0。它提供本机图存储，并将入口安装在固定的 `gql` schema 中。

### 创建和查询图

应在向不可信角色授予数据库级 CREATE 权限之前，由超级用户创建扩展。文档中的工作流无需会话 LOAD 或共享预加载。

```sql
CREATE EXTENSION pg_gql;
SELECT gql.version();
SELECT gql.execute_ddl('CREATE PROPERTY GRAPH social ANY');
SELECT * FROM gql.execute('social', $$
  INSERT (p:Person {name: 'Alice'}) RETURN p.name AS name
$$) AS t(name text);
SELECT * FROM gql.query('social', $$
  MATCH (p:Person) RETURN p.name AS name
$$) AS t(name text);
```

通过 `gql.query` 和 `gql.execute` 的可选 JSONB 参数传递查询参数，并声明返回记录的列名与类型。写入参加外层事务；关闭自动提交的应用必须提交成功的图变更。

### 接口与限制

`gql.execute_ddl` 管理图定义；`gql.query` 负责读取，`gql.execute` 负责修改。`gql.request` 执行 GQL 请求程序，`gql.compile` 返回计划描述。`gql.create_graph`、`gql.drop_graph` 和 `gql.compact` 管理图生命周期与邻接存储。标量 `gql.graphid` 标识图元素，节点、边和路径值也有各自的 SQL 类型。

开放图接受不同标签与属性；封闭图定义节点和边的类型。遍历与修改使用调用者权限和底层表的访问控制。用于生产前，应针对该预览版验证应用角色策略、遍历上限和事务行为。扩展不可重定位；项目自有代码采用 MIT，改编组件保留 PostgreSQL 许可声明。
