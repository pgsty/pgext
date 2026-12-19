## 用法

来源：

- [IvorySQL 6.0](https://github.com/IvorySQL/IvorySQL/releases/tag/IvorySQL_6.0)
- [IvorySQL 5.7 · aa3bf9e36825](https://github.com/IvorySQL/IvorySQL/commit/aa3bf9e36825659d45260a28dfc614da0008c090)
- [ora_btree_gin.control](https://github.com/IvorySQL/IvorySQL/blob/IvorySQL_6.0/contrib/ora_btree_gin/ora_btree_gin.control)
- [ora_btree_gin--1.0.sql](https://github.com/IvorySQL/IvorySQL/blob/IvorySQL_6.0/contrib/ora_btree_gin/ora_btree_gin--1.0.sql)
- [number.sql](https://github.com/IvorySQL/IvorySQL/blob/IvorySQL_6.0/contrib/ora_btree_gin/sql/number.sql)

该扩展为 `sys.number` 等 IvorySQL 类型提供 GIN 运算符类。这些运算符类支持对标量值做索引比较，还可以和其他 GIN 运算符类一起构建多列索引。

IvorySQL 6.0 基于 PostgreSQL 19.0，随包的 `ora_btree_gin` SQL 版本为 `1.0`。PostgreSQL 18.7 对应的软件包使用 IvorySQL 5.7 稳定分支快照。

先在目标数据库安装 `ivorysql_ora`。下例使用 `sys.gin_number_ops` 为数值列创建索引。

```sql
CREATE EXTENSION IF NOT EXISTS ora_btree_gin;
CREATE TEMP TABLE gin_amounts (amount sys.number);
CREATE INDEX ON gin_amounts USING gin (amount sys.gin_number_ops);
SELECT amount FROM gin_amounts WHERE amount >= 100;
```

control 将该扩展标记为可信，并将运算符类固定在 `sys` 中。建立索引需要表的所有权。
