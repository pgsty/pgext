## 用法

来源：

- [README.md](https://github.com/anvai-labs/pgdatalake/blob/5c03e201cc3ec769ae075eb47bb0d27ea5a720ac/specs/lakehouse/README.md)
- [lakehouse.control](https://github.com/anvai-labs/pgdatalake/blob/5c03e201cc3ec769ae075eb47bb0d27ea5a720ac/src/backend/access/lakehouse/lakehouse.control)
- [lakehouse--1.1.sql](https://github.com/anvai-labs/pgdatalake/blob/5c03e201cc3ec769ae075eb47bb0d27ea5a720ac/src/backend/access/lakehouse/lakehouse--1.1.sql)
- [version.sql](https://github.com/anvai-labs/pgdatalake/blob/5c03e201cc3ec769ae075eb47bb0d27ea5a720ac/src/test/regress/lakehouse/sql/version.sql)
- [configure.ac](https://github.com/anvai-labs/pgdatalake/blob/5c03e201cc3ec769ae075eb47bb0d27ea5a720ac/configure.ac)
- [COPYRIGHT](https://github.com/anvai-labs/pgdatalake/blob/5c03e201cc3ec769ae075eb47bb0d27ea5a720ac/COPYRIGHT)

在 pgdatalake 内核中提供湖仓存储对象。

### 启用与使用

```sql
CREATE EXTENSION lakehouse;
SELECT extversion FROM pg_extension WHERE extname = 'lakehouse';
```

经源码测试覆盖的安装方式使用基于 PostgreSQL 20devel 的 pgdatalake 分支。请在匹配的内核上启用。1.1 SQL 注册湖仓 schema 和存储选项，部署依赖内核的存储和目录支持。使用设计文档中的功能之前，请核对实际 SQL 与回归用例。
