## 用法

来源：

- [README.md](https://github.com/plexari/plexaridb/blob/eaea2d6787621033dbed68ed3005a1cd0c1c1a89/README.md)
- [docs/src/content/docs/getting-started/installation.md](https://github.com/plexari/plexaridb/blob/eaea2d6787621033dbed68ed3005a1cd0c1c1a89/docs/src/content/docs/getting-started/installation.md)
- [plexaridb.control](https://github.com/plexari/plexaridb/blob/eaea2d6787621033dbed68ed3005a1cd0c1c1a89/plexaridb.control)
- [Makefile](https://github.com/plexari/plexaridb/blob/eaea2d6787621033dbed68ed3005a1cd0c1c1a89/Makefile)
- [sql/extension/versions/plexaridb--0.3.1.sql](https://github.com/plexari/plexaridb/blob/eaea2d6787621033dbed68ed3005a1cd0c1c1a89/sql/extension/versions/plexaridb--0.3.1.sql)

`plexaridb` 为 PostgreSQL 15–18 提供图存储、Cypher 查询和混合搜索。安装服务端动态库及 SQL 脚本，由有权创建扩展和原生函数的数据库管理员执行安装，并在扩展模式中检查版本。

```sql
CREATE EXTENSION plexaridb;
SELECT plexaridb.pdb_version();
```

使用共享图存储、已保存的投影和后台维护时，需要将 `plexaridb` 加入 `shared_preload_libraries` 并重启 PostgreSQL。基础安装可省略预加载。需要可选的向量集成时单独启用 `vector`。外部 Bolt 服务需要独立配置连接与身份验证。
