## 用法

来源：

- [IvorySQL 6.0](https://github.com/IvorySQL/IvorySQL/releases/tag/IvorySQL_6.0)
- [IvorySQL 5.7 · aa3bf9e36825](https://github.com/IvorySQL/IvorySQL/commit/aa3bf9e36825659d45260a28dfc614da0008c090)
- [ora_btree_gist.control](https://github.com/IvorySQL/IvorySQL/blob/IvorySQL_6.0/contrib/ora_btree_gist/ora_btree_gist.control)
- [ora_btree_gist--1.0.sql](https://github.com/IvorySQL/IvorySQL/blob/IvorySQL_6.0/contrib/ora_btree_gist/ora_btree_gist--1.0.sql)
- [number.sql](https://github.com/IvorySQL/IvorySQL/blob/IvorySQL_6.0/contrib/ora_btree_gist/sql/number.sql)

该扩展为 `sys.number` 等 IvorySQL 类型提供 GiST 运算符类。数值运算符类支持范围与等值查询，也可以与其他类型的运算符类一起用于 GiST 排斥约束。

IvorySQL 6.0 基于 PostgreSQL 19.0，随包的 `ora_btree_gist` SQL 版本为 `1.0`。PostgreSQL 18.7 对应的软件包使用 IvorySQL 5.7 稳定分支快照。

先在目标数据库安装 `ivorysql_ora`。下例使用 `sys.gist_number_ops` 为数值列创建索引。

```sql
CREATE EXTENSION IF NOT EXISTS ora_btree_gist;
CREATE TEMP TABLE gist_amounts (amount sys.number);
CREATE INDEX ON gist_amounts USING gist (amount sys.gist_number_ops);
SELECT amount FROM gist_amounts WHERE amount >= 100;
```

control 将该扩展标记为可信，并将运算符类固定在 `sys` 中。建立索引需要表的所有权。
