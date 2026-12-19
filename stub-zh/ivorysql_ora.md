## 用法

来源：

- [IvorySQL 6.0](https://github.com/IvorySQL/IvorySQL/releases/tag/IvorySQL_6.0)
- [IvorySQL 5.7 · aa3bf9e36825](https://github.com/IvorySQL/IvorySQL/commit/aa3bf9e36825659d45260a28dfc614da0008c090)
- [ivorysql_ora.control](https://github.com/IvorySQL/IvorySQL/blob/IvorySQL_6.0/contrib/ivorysql_ora/ivorysql_ora.control)
- [README.md](https://github.com/IvorySQL/IvorySQL/blob/IvorySQL_6.0/README.md)
- [ivorysql_ora_merge_sqls](https://github.com/IvorySQL/IvorySQL/blob/IvorySQL_6.0/contrib/ivorysql_ora/ivorysql_ora_merge_sqls)
- [initdb.c](https://github.com/IvorySQL/IvorySQL/blob/IvorySQL_6.0/src/bin/initdb/initdb.c)

这个扩展在 `sys` 中安装 Oracle 兼容类型、内置函数和包，包括 `NUMBER`、`VARCHAR2`、Oracle 风格的日期和时间戳类型，以及 `DBMS_OUTPUT` 等包。

IvorySQL 6.0 基于 PostgreSQL 19.0，随包的 `ivorysql_ora` SQL 版本为 `1.1`。PostgreSQL 18.7 对应的软件包使用 IvorySQL 5.7 稳定分支快照。

内核包已包含 `ivorysql_ora`。如需 PostGIS、PGroonga 等第三方扩展，5.7 的 `ivorysql-18` 配套安装 `ivorysql-18-contrib`，6.0 的 `ivorysql-19` 配套安装 `ivorysql-19-contrib`。安装后在目标数据库中按需启用扩展。

IvorySQL 初始化时会在模板库创建该扩展。要在当前会话中使用 Oracle 的序列语法，可按下例切换解析器。

```sql
CREATE EXTENSION IF NOT EXISTS ivorysql_ora;
CREATE SEQUENCE demo_seq;
SET ivorysql.compatible_mode = oracle;
SELECT demo_seq.nextval;
SET ivorysql.compatible_mode = pg;
```

新建序列首次取值得到 1。将 `ivorysql.compatible_mode` 切回 `pg` 后，后续语句使用 PostgreSQL 语法。此参数由 IvorySQL 内核提供。
