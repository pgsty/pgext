## 用法

来源：

- [IvorySQL 6.0](https://github.com/IvorySQL/IvorySQL/releases/tag/IvorySQL_6.0)
- [IvorySQL 5.7 · aa3bf9e36825](https://github.com/IvorySQL/IvorySQL/commit/aa3bf9e36825659d45260a28dfc614da0008c090)
- [pg_get_functiondef.control](https://github.com/IvorySQL/IvorySQL/blob/IvorySQL_6.0/contrib/pg_get_functiondef/pg_get_functiondef.control)
- [pg_get_functiondef--1.0.sql](https://github.com/IvorySQL/IvorySQL/blob/IvorySQL_6.0/contrib/pg_get_functiondef/pg_get_functiondef--1.0.sql)
- [pg_get_functiondef.sql](https://github.com/IvorySQL/IvorySQL/blob/IvorySQL_6.0/contrib/pg_get_functiondef/sql/pg_get_functiondef.sql)

该扩展为 `pg_get_functiondef` 增加重载，支持一次查询多个函数名或 OID。文本重载逐行返回函数名及定义。

IvorySQL 6.0 基于 PostgreSQL 19.0，随包的 `pg_get_functiondef` SQL 版本为 `1.0`。PostgreSQL 18.7 对应的软件包使用 IvorySQL 5.7 稳定分支快照。

下面的查询调用扩展安装的可变参数文本重载。

```sql
CREATE EXTENSION IF NOT EXISTS pg_get_functiondef;
SELECT * FROM pg_get_functiondef('char_length', 'substring');
```

按 OID 批量查询可调用 `pg_get_functiondef(oid, VARIADIC oid[])`。零参数重载会报错并提示提供名称或 OID。PostgreSQL 自身也提供接受单个 OID 的函数。
