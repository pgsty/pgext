## 用法

来源：

- [README.md](https://github.com/lakekeeper/pg_lakekeeper/blob/6644ffaedebfc7f9872c19b343bacd3a9664d228/README.md)
- [pg_lakekeeper.control](https://github.com/lakekeeper/pg_lakekeeper/blob/6644ffaedebfc7f9872c19b343bacd3a9664d228/pg_lakekeeper.control)
- [Makefile](https://github.com/lakekeeper/pg_lakekeeper/blob/6644ffaedebfc7f9872c19b343bacd3a9664d228/Makefile)
- [010_bind.sql](https://github.com/lakekeeper/pg_lakekeeper/blob/6644ffaedebfc7f9872c19b343bacd3a9664d228/sql/010_bind.sql)
- [020_meta.sql](https://github.com/lakekeeper/pg_lakekeeper/blob/6644ffaedebfc7f9872c19b343bacd3a9664d228/sql/020_meta.sql)
- [LICENSE](https://github.com/lakekeeper/pg_lakekeeper/blob/6644ffaedebfc7f9872c19b343bacd3a9664d228/LICENSE)

为 Lakekeeper 的 Iceberg 目录提供只读 SQL 视图。

### 启用与使用

```sql
CREATE EXTENSION pg_lakekeeper;
SELECT * FROM pglakekeeper.check_schema();
SELECT * FROM pglakekeeper.tabular LIMIT 10;
```

将生成的扩展文件安装到 Lakekeeper 使用的 PostgreSQL 15–18 数据库。源码对应 Lakekeeper 0.14.0。`security_invoker` 视图沿用调用者对底层表的权限。恢复到空数据库时设置 `pg_lakekeeper.lakekeeper_schema`，升级后检查绑定。
